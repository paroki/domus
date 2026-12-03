package gowa

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	// SignatureHeader is the HTTP header carrying the GOWA HMAC-SHA256 webhook signature.
	SignatureHeader = "X-Hub-Signature-256"
	// DeviceIDHeader is the optional GOWA multi-device header.
	DeviceIDHeader = "X-Device-Id"
)

// ErrInvalidJID indicates that GOWA rejected the target because it is not registered on WhatsApp.
var ErrInvalidJID = errors.New("gowa: phone number is not registered on whatsapp")

// ErrMediaTooLarge indicates that downloaded media exceeded the configured byte ceiling.
var ErrMediaTooLarge = errors.New("gowa: media exceeds maximum size")

var e164Re = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)

// Config configures a GOWA (go-whatsapp-web-multidevice) REST Client.
type Config struct {
	BaseURL       string
	BasicUser     string
	BasicPass     string
	DeviceID      string
	WebhookSecret string
	HTTPClient    *http.Client
}

// Client sends outbound WhatsApp messages via the GOWA REST API.
type Client struct {
	baseURL       string
	basicUser     string
	basicPass     string
	deviceID      string
	webhookSecret string
	httpClient    *http.Client
}

// New validates cfg and constructs a GOWA Client.
func New(cfg Config) (*Client, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil, errors.New("gowa: base URL is required")
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("gowa: invalid base URL %q", cfg.BaseURL)
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	return &Client{
		baseURL:       baseURL,
		basicUser:     strings.TrimSpace(cfg.BasicUser),
		basicPass:     cfg.BasicPass,
		deviceID:      strings.TrimSpace(cfg.DeviceID),
		webhookSecret: strings.TrimSpace(cfg.WebhookSecret),
		httpClient:    httpClient,
	}, nil
}

// HasWebhookSecret reports whether the client has a non-empty webhook signing secret configured.
func (c *Client) HasWebhookSecret() bool {
	return c != nil && c.webhookSecret != ""
}

// VerifyWebhookSignature validates GOWA's X-Hub-Signature-256 header using this client's secret.
func (c *Client) VerifyWebhookSignature(body []byte, signatureHeader string) bool {
	if c == nil {
		return false
	}
	return VerifyWebhookSignature(c.webhookSecret, body, signatureHeader)
}

// FormatTargetJID resolves a personal phone/JID or WhatsApp group JID (@g.us) into a GOWA target JID.
func FormatTargetJID(target string) (string, error) {
	raw := strings.TrimSpace(target)
	if raw == "" {
		return "", errors.New("gowa: target phone or JID is required")
	}
	if at := strings.LastIndex(raw, "@"); at != -1 && strings.EqualFold(raw[at:], "@g.us") {
		local := strings.TrimSpace(raw[:at])
		if local == "" {
			return "", errors.New("gowa: invalid group JID")
		}
		return local + "@g.us", nil
	}
	e164, err := NormalizeJID(raw)
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(e164, "+") + "@s.whatsapp.net", nil
}

// SendMessage sends a WhatsApp text message to target (E.164, personal JID, or @g.us group JID) via GOWA POST /send/message.
func (c *Client) SendMessage(ctx context.Context, target, message string) error {
	return c.SendMessageReply(ctx, target, message, "")
}

// SendMessageReply sends a WhatsApp text message to target, optionally quoting replyMessageID.
func (c *Client) SendMessageReply(ctx context.Context, target, message, replyMessageID string) error {
	if strings.TrimSpace(message) == "" {
		return errors.New("gowa: message text is required")
	}
	jid, err := FormatTargetJID(target)
	if err != nil {
		return err
	}
	payload := map[string]string{
		"phone":   jid,
		"message": message,
	}
	if replyID := strings.TrimSpace(replyMessageID); replyID != "" {
		payload["reply_message_id"] = replyID
	}
	return c.postJSON(ctx, "/send/message", payload)
}

// ChatMessage represents a message returned by GOWA GET /chat/{jid}/messages.
type ChatMessage struct {
	ID         string `json:"id"`
	SenderJID  string `json:"sender_jid"`
	SenderName string `json:"sender_name,omitempty"`
	Content    string `json:"content"`
	Timestamp  string `json:"timestamp,omitempty"`
	IsFromMe   bool   `json:"is_from_me,omitempty"`
}

// GetDeviceInfo fetches the configured device's info via GET /devices/{device_id} and returns its WhatsApp JID.
func (c *Client) GetDeviceInfo(ctx context.Context) (string, error) {
	if c.deviceID == "" {
		return "", errors.New("gowa: device ID is required")
	}
	path := "/devices/" + url.PathEscape(c.deviceID)
	body, err := c.getBytes(ctx, path, 0)
	if err != nil {
		return "", err
	}
	var resp struct {
		Results struct {
			JID string `json:"jid"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", fmt.Errorf("gowa: decode %s response: %w", path, err)
	}
	jid := strings.TrimSpace(resp.Results.JID)
	if jid == "" {
		return "", fmt.Errorf("gowa: %s response missing results.jid", path)
	}
	return jid, nil
}

// GetChatMessages fetches recent messages for groupJID via GET /chat/{jid}/messages?limit={limit}.
// Applies a default 3-second timeout when ctx has no tighter deadline.
func (c *Client) GetChatMessages(ctx context.Context, groupJID string, limit int) ([]ChatMessage, error) {
	jid, err := FormatTargetJID(groupJID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 15
	}
	if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > 3*time.Second {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
	}

	path := fmt.Sprintf("/chat/%s/messages?limit=%d", url.PathEscape(jid), limit)
	body, err := c.getBytes(ctx, path, 0)
	if err != nil {
		return nil, err
	}

	var envelope struct {
		Results json.RawMessage `json:"results"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("gowa: decode %s response: %w", path, err)
	}
	if len(bytes.TrimSpace(envelope.Results)) == 0 {
		return nil, nil
	}

	var rawItems []json.RawMessage
	var wrapped struct {
		Data []json.RawMessage `json:"data"`
	}
	if json.Unmarshal(envelope.Results, &wrapped) == nil && wrapped.Data != nil {
		rawItems = wrapped.Data
	} else if err := json.Unmarshal(envelope.Results, &rawItems); err != nil {
		return nil, fmt.Errorf("gowa: decode %s messages: %w", path, err)
	}

	msgs := make([]ChatMessage, 0, len(rawItems))
	for _, raw := range rawItems {
		var item struct {
			ID         string `json:"id"`
			MessageID  string `json:"message_id"`
			SenderJID  string `json:"sender_jid"`
			From       string `json:"from"`
			Sender     string `json:"sender"`
			SenderName string `json:"sender_name"`
			PushName   string `json:"push_name"`
			Content    string `json:"content"`
			Body       string `json:"body"`
			Message    string `json:"message"`
			Timestamp  string `json:"timestamp"`
			CreatedAt  string `json:"created_at"`
			IsFromMe   *bool  `json:"is_from_me"`
			FromMe     *bool  `json:"from_me"`
		}
		if err := json.Unmarshal(raw, &item); err != nil {
			continue
		}
		msg := ChatMessage{
			ID:         firstNonEmpty(item.ID, item.MessageID),
			SenderJID:  firstNonEmpty(item.SenderJID, item.From, item.Sender),
			SenderName: firstNonEmpty(item.SenderName, item.PushName),
			Content:    firstNonEmpty(item.Content, item.Body, item.Message),
			Timestamp:  firstNonEmpty(item.Timestamp, item.CreatedAt),
		}
		if item.IsFromMe != nil {
			msg.IsFromMe = *item.IsFromMe
		} else if item.FromMe != nil {
			msg.IsFromMe = *item.FromMe
		}
		msgs = append(msgs, msg)
	}
	return msgs, nil
}

// DownloadMedia downloads media from a GOWA URL, relative path, or message ID, enforcing maxBytes.
func (c *Client) DownloadMedia(ctx context.Context, mediaURLOrID string, maxBytes int64) ([]byte, error) {
	target := strings.TrimSpace(mediaURLOrID)
	if target == "" {
		return nil, errors.New("gowa: media URL or ID is required")
	}
	if maxBytes <= 0 {
		return nil, errors.New("gowa: maxBytes must be positive")
	}

	var fullURL string
	attachAuth := true
	switch {
	case strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://"):
		fullURL = target
		attachAuth = strings.HasPrefix(target, c.baseURL)
	case strings.HasPrefix(target, "/"):
		fullURL = c.baseURL + target
	case strings.Contains(target, "/"):
		fullURL = c.baseURL + "/" + target
	default:
		fullURL = c.baseURL + "/message/" + url.PathEscape(target) + "/download"
	}

	req, err := c.newRequest(ctx, http.MethodGet, fullURL, nil, attachAuth)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gowa: download media request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("gowa: download media returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if resp.ContentLength > maxBytes {
		return nil, fmt.Errorf("%w: content-length %d > %d", ErrMediaTooLarge, resp.ContentLength, maxBytes)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("gowa: read media body: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%w: limit %d bytes", ErrMediaTooLarge, maxBytes)
	}
	return data, nil
}

// SendChatPresence sends a transient chat presence indicator (e.g. "composing") via GOWA POST /send/chat-presence.
func (c *Client) SendChatPresence(ctx context.Context, target, action string) error {
	action = strings.TrimSpace(action)
	if action == "" {
		return errors.New("gowa: chat presence action is required")
	}
	jid, err := FormatTargetJID(target)
	if err != nil {
		return err
	}
	return c.postJSON(ctx, "/send/chat-presence", map[string]string{
		"phone":  jid,
		"action": action,
	})
}

func (c *Client) newRequest(ctx context.Context, method, fullURL string, body io.Reader, attachAuth bool) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return nil, fmt.Errorf("gowa: build request: %w", err)
	}
	if attachAuth {
		if c.basicUser != "" || c.basicPass != "" {
			req.SetBasicAuth(c.basicUser, c.basicPass)
		}
		if c.deviceID != "" {
			req.Header.Set(DeviceIDHeader, c.deviceID)
		}
	}
	return req, nil
}

func (c *Client) getBytes(ctx context.Context, path string, maxBytes int64) ([]byte, error) {
	req, err := c.newRequest(ctx, http.MethodGet, c.baseURL+path, nil, true)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gowa: %s request failed: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("gowa: %s returned HTTP %d: %s", path, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if maxBytes <= 0 {
		maxBytes = 2 << 20 // 2 MiB ceiling for JSON API responses
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("gowa: read %s response: %w", path, err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("gowa: %s response exceeds %d bytes", path, maxBytes)
	}
	return data, nil
}

func (c *Client) postJSON(ctx context.Context, path string, payload any) error {
	rawBody, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gowa: marshal %s request: %w", path, err)
	}

	req, err := c.newRequest(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(rawBody), true)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("gowa: %s request failed: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		trimmed := strings.TrimSpace(string(body))
		var errResp struct {
			Code string `json:"code"`
		}
		if json.Unmarshal(body, &errResp) == nil && strings.EqualFold(errResp.Code, "INVALID_JID") {
			return fmt.Errorf("%w: gowa: %s returned HTTP %d: %s", ErrInvalidJID, path, resp.StatusCode, trimmed)
		}
		return fmt.Errorf("gowa: %s returned HTTP %d: %s", path, resp.StatusCode, trimmed)
	}
	return nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// VerifyWebhookSignature validates GOWA's X-Hub-Signature-256 ("sha256=<hex>") header in constant time.
func VerifyWebhookSignature(secret string, body []byte, signatureHeader string) bool {
	if secret == "" {
		return false
	}
	const prefix = "sha256="
	if len(signatureHeader) <= len(prefix) || !strings.EqualFold(signatureHeader[:len(prefix)], prefix) {
		return false
	}
	gotMAC, err := hex.DecodeString(strings.TrimSpace(signatureHeader[len(prefix):]))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expectedMAC := mac.Sum(nil)
	return hmac.Equal(gotMAC, expectedMAC)
}

// NormalizeJID converts a personal WhatsApp JID or phone string into canonical E.164 (+628...).
// Non-personal JIDs (@g.us, @lid, @broadcast) are rejected.
func NormalizeJID(jid string) (string, error) {
	raw := strings.TrimSpace(jid)
	if raw == "" {
		return "", errors.New("gowa: phone or JID is required")
	}

	local := raw
	if at := strings.Index(raw, "@"); at != -1 {
		domain := strings.ToLower(raw[at:])
		switch domain {
		case "@s.whatsapp.net":
			local = raw[:at]
		case "@g.us", "@lid", "@broadcast":
			return "", fmt.Errorf("gowa: unsupported non-personal JID domain %q", domain)
		default:
			return "", fmt.Errorf("gowa: unsupported JID domain %q", domain)
		}
	}

	if colon := strings.Index(local, ":"); colon != -1 {
		local = local[:colon]
	}

	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(local))
	if cleaned == "" {
		return "", errors.New("gowa: invalid phone or JID")
	}
	if strings.HasPrefix(cleaned, "0") {
		cleaned = "+62" + cleaned[1:]
	} else if !strings.HasPrefix(cleaned, "+") {
		cleaned = "+" + cleaned
	}
	if !e164Re.MatchString(cleaned) {
		return "", fmt.Errorf("gowa: invalid E.164 phone %q", jid)
	}
	return cleaned, nil
}
