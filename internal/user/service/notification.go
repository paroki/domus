package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent/userdevicetoken"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/pushx"
	"github.com/paroki/domus/internal/platform/telegram"
	"github.com/paroki/domus/internal/user/domain"
)

const (
	ChannelPush     = "push"
	ChannelWhatsApp = "whatsapp"
	ChannelTelegram = "telegram"
)

type pushTarget struct {
	Platform string `json:"platform"`
	Token    string `json:"token"`
}

// PushNotification delivers native push notifications (FCM/APNs) via *pushx.Sender.
type PushNotification struct {
	sender *pushx.Sender
}

// NewPushNotification constructs a PushNotification backed by sender.
func NewPushNotification(sender *pushx.Sender) *PushNotification {
	return &PushNotification{sender: sender}
}

// SendNotification delivers payload to a JSON-encoded pushTarget (platform + device token).
func (n *PushNotification) SendNotification(ctx context.Context, target string, payload domain.NotificationPayload) error {
	if n.sender == nil {
		return errors.New("push notification: sender not configured")
	}
	var t pushTarget
	if err := json.Unmarshal([]byte(target), &t); err != nil {
		return fmt.Errorf("push notification: invalid device target: %w", err)
	}
	data := map[string]string{}
	if payload.URL != "" {
		data["url"] = payload.URL
	}
	if payload.Tag != "" {
		data["tag"] = payload.Tag
	}
	msg := pushx.Message{
		Title: payload.Title,
		Body:  payload.Body,
		Data:  data,
	}
	switch t.Platform {
	case string(userdevicetoken.PlatformAndroid):
		return n.sender.SendFCM(ctx, t.Token, msg)
	case string(userdevicetoken.PlatformIos):
		return n.sender.SendAPNs(ctx, t.Token, msg)
	case string(userdevicetoken.PlatformWeb):
		return n.sender.SendWebPush(ctx, t.Token, msg)
	default:
		return fmt.Errorf("push notification: unsupported platform %q", t.Platform)
	}
}

// GowaNotification delivers WhatsApp notifications via *gowa.Client.
type GowaNotification struct {
	client *gowa.Client
}

// NewGowaNotification constructs a GowaNotification backed by client.
func NewGowaNotification(client *gowa.Client) *GowaNotification {
	return &GowaNotification{client: client}
}

// SendNotification sends payload as a formatted text message to phone target over WhatsApp.
func (n *GowaNotification) SendNotification(ctx context.Context, target string, payload domain.NotificationPayload) error {
	if n.client == nil {
		return errors.New("gowa notification: client not configured")
	}
	msg := formatTextNotification(payload)
	return n.client.SendMessage(ctx, target, msg)
}

// TelegramNotification delivers Telegram notifications via *telegram.Client.
type TelegramNotification struct {
	client *telegram.Client
}

// NewTelegramNotification constructs a TelegramNotification backed by client.
func NewTelegramNotification(client *telegram.Client) *TelegramNotification {
	return &TelegramNotification{client: client}
}

// SendNotification sends payload as a formatted text message to numeric chatID target over Telegram.
func (n *TelegramNotification) SendNotification(ctx context.Context, target string, payload domain.NotificationPayload) error {
	if n.client == nil {
		return errors.New("telegram notification: client not configured")
	}
	chatID, err := strconv.ParseInt(strings.TrimSpace(target), 10, 64)
	if err != nil || chatID == 0 {
		return fmt.Errorf("telegram notification: invalid chat id %q", target)
	}
	msg := formatTextNotification(payload)
	return n.client.SendMessage(ctx, chatID, msg)
}

func formatTextNotification(payload domain.NotificationPayload) string {
	var b strings.Builder
	if payload.Title != "" {
		b.WriteString(payload.Title)
	}
	if payload.Body != "" {
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(payload.Body)
	}
	if payload.URL != "" {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(payload.URL)
	}
	return b.String()
}

// CompositeNotification is a thread-safe registry routing notifications across push, whatsapp, and telegram.
type CompositeNotification struct {
	mu       sync.RWMutex
	channels map[string]domain.NotificationSender
}

// NewCompositeNotification constructs an empty CompositeNotification registry.
func NewCompositeNotification() *CompositeNotification {
	return &CompositeNotification{
		channels: make(map[string]domain.NotificationSender),
	}
}

// SetChannel registers or overrides a NotificationSender for channel.
func (c *CompositeNotification) SetChannel(channel string, sender domain.NotificationSender) {
	ch := strings.ToLower(strings.TrimSpace(channel))
	if ch == "" || sender == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.channels[ch] = sender
}

// RemoveChannel unregisters the NotificationSender for channel.
func (c *CompositeNotification) RemoveChannel(channel string) {
	ch := strings.ToLower(strings.TrimSpace(channel))
	if ch == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.channels, ch)
}

// GetChannel returns the registered NotificationSender for channel if present.
func (c *CompositeNotification) GetChannel(channel string) (domain.NotificationSender, bool) {
	ch := strings.ToLower(strings.TrimSpace(channel))
	c.mu.RLock()
	defer c.mu.RUnlock()
	s, ok := c.channels[ch]
	return s, ok
}

// SendNotification dispatches payload to target via the named channel.
func (c *CompositeNotification) SendNotification(ctx context.Context, channel, target string, payload domain.NotificationPayload) error {
	s, ok := c.GetChannel(channel)
	if !ok || s == nil {
		return fmt.Errorf("notification: channel %q is not configured", channel)
	}
	return s.SendNotification(ctx, target, payload)
}

// UpsertDeviceToken validates and registers or updates a native push device token for the authenticated user.
func (s *Service) UpsertDeviceToken(ctx context.Context, p authx.Principal, req domain.RegisterDeviceTokenRequest) (domain.DeviceTokenResponse, error) {
	platformStr := strings.ToLower(strings.TrimSpace(req.Platform))
	var platform userdevicetoken.Platform
	switch platformStr {
	case string(userdevicetoken.PlatformAndroid):
		platform = userdevicetoken.PlatformAndroid
	case string(userdevicetoken.PlatformIos):
		platform = userdevicetoken.PlatformIos
	case string(userdevicetoken.PlatformWeb):
		platform = userdevicetoken.PlatformWeb
	default:
		return domain.DeviceTokenResponse{}, domain.ValidationError("platform", "INVALID_PLATFORM", "Platform must be android, ios, or web.")
	}

	token := strings.TrimSpace(req.Token)
	if token == "" {
		return domain.DeviceTokenResponse{}, domain.ValidationError("token", "REQUIRED", "Device token is required.")
	}
	if platform == userdevicetoken.PlatformWeb {
		canonical, err := canonicalizeWebPushSubscription(token)
		if err != nil {
			return domain.DeviceTokenResponse{}, domain.ValidationError("token", "INVALID_WEB_PUSH_SUBSCRIPTION", "Invalid Web Push subscription JSON.")
		}
		token = canonical
	}
	deviceName := strings.TrimSpace(req.DeviceName)

	var sessionID *uuid.UUID
	if p.SessionID != uuid.Nil {
		sid := p.SessionID
		sessionID = &sid
	}
	dt, err := s.repo.UpsertDeviceToken(ctx, p.UserID, sessionID, platform, token, deviceName)
	if err != nil {
		return domain.DeviceTokenResponse{}, err
	}
	return domain.DeviceTokenResponse{
		ID:         dt.ID,
		Platform:   string(dt.Platform),
		DeviceName: dt.DeviceName,
		LastUsedAt: dt.LastUsedAt,
		CreatedAt:  dt.CreatedAt,
		UpdatedAt:  dt.UpdatedAt,
	}, nil
}

// DeleteDeviceToken removes a registered native push device token owned by the authenticated user.
func (s *Service) DeleteDeviceToken(ctx context.Context, p authx.Principal, id uuid.UUID) error {
	n, err := s.repo.DeleteDeviceTokenByUserAndID(ctx, p.UserID, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrDeviceTokenNotFound
	}
	return nil
}

// TestPushNotification sends a test notification across the caller's enabled channels.
func (s *Service) TestPushNotification(ctx context.Context, p authx.Principal) error {
	u, err := guardActiveUser(s.repo.FindUserByID(ctx, p.UserID))
	if err != nil {
		return err
	}

	payload := domain.NotificationPayload{
		Title: "Domus",
		Body:  "Notifikasi uji coba berhasil dikirim.",
		Icon:  "/logo-192.png",
		Badge: "/logo-192.png",
		Tag:   "domus-test",
		URL:   "/me",
	}

	var firstErr error
	if u.NotifyPush {
		if err := s.DispatchPushToUser(ctx, u.ID, payload); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if u.NotifyWhatsapp && u.Phone != nil && *u.Phone != "" {
		if ch, ok := s.getNotificationChannel(ChannelWhatsApp); ok {
			if err := ch.SendNotification(ctx, *u.Phone, payload); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	if u.NotifyTelegram {
		if acc, accErr := s.repo.FindUserAccountByUserAndProvider(ctx, u.ID, domain.ProviderTelegram); accErr == nil && acc != nil {
			if ch, ok := s.getNotificationChannel(ChannelTelegram); ok {
				if err := ch.SendNotification(ctx, acc.Subject, payload); err != nil && firstErr == nil {
					firstErr = err
				}
			}
		}
	}
	return firstErr
}

// DispatchPushToUser delivers payload to all native push device tokens of userID, pruning invalid tokens.
func (s *Service) DispatchPushToUser(ctx context.Context, userID uuid.UUID, payload domain.NotificationPayload) error {
	tokens, err := s.repo.ListDeviceTokensByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if len(tokens) == 0 {
		return nil
	}
	sender, ok := s.getNotificationChannel(ChannelPush)
	if !ok {
		return domain.ErrPushNotConfigured
	}
	var firstErr error
	for _, dt := range tokens {
		targetBytes, err := json.Marshal(pushTarget{
			Platform: string(dt.Platform),
			Token:    dt.Token,
		})
		if err != nil {
			continue
		}
		if sendErr := sender.SendNotification(ctx, string(targetBytes), payload); sendErr != nil {
			if errors.Is(sendErr, pushx.ErrTokenInvalid) {
				_ = s.repo.DeleteDeviceTokenByID(ctx, dt.ID)
				continue
			}
			if firstErr == nil {
				firstErr = sendErr
			}
			continue
		}
		_ = s.repo.TouchDeviceTokenLastUsed(ctx, dt.ID, time.Now().UTC())
	}
	return firstErr
}

// NotifyUser dispatches payload to userID across their enabled channels, deduplicated by (userID, kind, refID, window).
func (s *Service) NotifyUser(
	ctx context.Context,
	userID uuid.UUID,
	parokiID *uuid.UUID,
	kind string,
	refID uuid.UUID,
	window string,
	payload domain.NotificationPayload,
) (bool, error) {
	u, err := guardActiveUser(s.repo.FindUserByID(ctx, userID))
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) || errors.Is(err, domain.ErrUserDisabled) {
			return false, nil
		}
		return false, err
	}
	if !u.NotifyPush && !u.NotifyWhatsapp && !u.NotifyTelegram {
		return false, nil
	}
	recorded, err := s.repo.TryRecordNotificationLog(ctx, userID, parokiID, kind, refID, window, time.Now().UTC())
	if err != nil || !recorded {
		return false, err
	}

	if u.NotifyPush {
		_ = s.DispatchPushToUser(ctx, u.ID, payload)
	}
	if u.NotifyWhatsapp && u.Phone != nil && *u.Phone != "" {
		if ch, ok := s.getNotificationChannel(ChannelWhatsApp); ok {
			_ = ch.SendNotification(ctx, *u.Phone, payload)
		}
	}
	if u.NotifyTelegram {
		if acc, accErr := s.repo.FindUserAccountByUserAndProvider(ctx, u.ID, domain.ProviderTelegram); accErr == nil && acc != nil {
			if ch, ok := s.getNotificationChannel(ChannelTelegram); ok {
				_ = ch.SendNotification(ctx, acc.Subject, payload)
			}
		}
	}
	return true, nil
}

// NotifyUsers dispatches payload to a deduplicated list of userIDs and returns the count notified.
func (s *Service) NotifyUsers(
	ctx context.Context,
	userIDs []uuid.UUID,
	parokiID *uuid.UUID,
	kind string,
	refID uuid.UUID,
	window string,
	payload domain.NotificationPayload,
) (int, error) {
	seen := make(map[uuid.UUID]struct{}, len(userIDs))
	sent := 0
	for _, uid := range userIDs {
		if uid == uuid.Nil {
			continue
		}
		if _, dup := seen[uid]; dup {
			continue
		}
		seen[uid] = struct{}{}
		ok, err := s.NotifyUser(ctx, uid, parokiID, kind, refID, window, payload)
		if err != nil {
			return sent, err
		}
		if ok {
			sent++
		}
	}
	return sent, nil
}

// ResolveUserTimezones returns each user's IANA timezone, falling back to "Asia/Makassar".
func (s *Service) ResolveUserTimezones(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	raw, err := s.repo.ListUserTimezonesByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]string, len(userIDs))
	for _, uid := range userIDs {
		tz := strings.TrimSpace(raw[uid])
		if tz == "" {
			tz = "Asia/Makassar"
		}
		out[uid] = tz
	}
	return out, nil
}

// CleanupExpiredNotificationLogs deletes ephemeral notification logs older than before.
func (s *Service) CleanupExpiredNotificationLogs(ctx context.Context, before time.Time) (int, error) {
	return s.repo.DeleteNotificationLogsBefore(ctx, before)
}

func (s *Service) getNotificationChannel(channel string) (domain.NotificationSender, bool) {
	if s.compositeNotification == nil {
		return nil, false
	}
	return s.compositeNotification.GetChannel(channel)
}

type webPushSubscriptionPayload struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func canonicalizeWebPushSubscription(raw string) (string, error) {
	var sub webPushSubscriptionPayload
	if err := json.Unmarshal([]byte(raw), &sub); err != nil {
		return "", err
	}
	sub.Endpoint = strings.TrimSpace(sub.Endpoint)
	sub.Keys.P256dh = strings.TrimSpace(sub.Keys.P256dh)
	sub.Keys.Auth = strings.TrimSpace(sub.Keys.Auth)
	if sub.Endpoint == "" || sub.Keys.P256dh == "" || sub.Keys.Auth == "" {
		return "", errors.New("incomplete web push subscription")
	}
	b, err := json.Marshal(sub)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
