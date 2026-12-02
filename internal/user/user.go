package user

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/platform/mailx"
	"github.com/paroki/domus/internal/platform/mcpx"
	"github.com/paroki/domus/internal/platform/pushx"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/internal/platform/telegram"
	"github.com/paroki/domus/internal/user/domain"
	"github.com/paroki/domus/internal/user/handler"
	"github.com/paroki/domus/internal/user/repo"
	"github.com/paroki/domus/internal/user/service"
)

// Re-export transport-agnostic principal and notification types for downstream features.
type (
	Principal             = authx.Principal
	NotificationPayload   = domain.NotificationPayload
	IdentityImageInput    = domain.IdentityImageInput
	IdentityExtractInput  = domain.IdentityExtractInput
	ExtractedKTP          = domain.ExtractedKTP
	ExtractedKKMember     = domain.ExtractedKKMember
	ExtractedKK           = domain.ExtractedKK
	IdentityExtraction    = domain.IdentityExtraction
	VerifyPreviewResult   = domain.VerifyPreviewResult
	VerifyConfirmDocument = domain.VerifyConfirmDocument
	VerifyConfirmInput    = domain.VerifyConfirmInput
	VerifyConfirmResult   = domain.VerifyConfirmResult
	SelfDokumenMeta       = domain.SelfDokumenMeta
	SelfUmatInfo          = domain.SelfUmatInfo
	SelfKeluargaInfo      = domain.SelfKeluargaInfo
	SelfUmatProfile       = domain.SelfUmatProfile
	IdentityExtractor     = domain.IdentityExtractor
	CensusVerifier        = domain.CensusVerifier
)

var (
	FromContext   = authx.FromContext
	UserContext   = authx.UserContext
	WithPrincipal = authx.WithPrincipal
	RequireTenant = authx.RequireTenant
)

// Feature-owned Casbin roles and resource permissions.
var (
	RoleSuperAdmin = authz.Role("user", "super-admin")
	RoleUser       = authz.Role("user", "user")
	PermUsers      = authz.Permission("user", "users")
)

// Feature-owned runtime setting keys.
var (
	SettingTelegramBotToken          = setting.Key("user", "telegram.bot_token")
	SettingGowaBaseURL               = setting.Key("user", "gowa.base_url")
	SettingGowaBasicUser             = setting.Key("user", "gowa.basic_user")
	SettingGowaBasicPass             = setting.Key("user", "gowa.basic_pass")
	SettingGowaDeviceID              = setting.Key("user", "gowa.device_id")
	SettingGowaWebhookSecret         = setting.Key("user", "gowa.webhook_secret")
	SettingPushFCMProjectID          = setting.Key("user", "push.fcm_project_id")
	SettingPushFCMServiceAccountJSON = setting.Key("user", "push.fcm_service_account_json")
	SettingPushAPNSTeamID            = setting.Key("user", "push.apns_team_id")
	SettingPushAPNSKeyID             = setting.Key("user", "push.apns_key_id")
	SettingPushAPNSBundleID          = setting.Key("user", "push.apns_bundle_id")
	SettingPushAPNSPrivateKey        = setting.Key("user", "push.apns_private_key")
	SettingPushAPNSSandbox           = setting.Key("user", "push.apns_sandbox")
	SettingPushVAPIDPublicKey        = setting.Key("user", "push.vapid_public_key")
	SettingPushVAPIDPrivateKey       = setting.Key("user", "push.vapid_private_key")
	SettingPushVAPIDSubject          = setting.Key("user", "push.vapid_subject")
)

type options struct {
	otpSender            domain.OTPSender
	channelOTPSenders    map[string]domain.OTPSender
	channelNotifications map[string]domain.NotificationSender
	gowaClient           *gowa.Client
	telegramClient       *telegram.Client
	oauthProviders       []domain.OAuthProvider
}

// Option customizes user Feature initialization.
type Option func(*options)

// WithOTPSender overrides the default email slog OTPSender.
func WithOTPSender(sender domain.OTPSender) Option {
	return func(o *options) {
		o.otpSender = sender
	}
}

// WithGowaClient configures WhatsApp OTP delivery via GOWA.
func WithGowaClient(client *gowa.Client) Option {
	return func(o *options) {
		o.gowaClient = client
	}
}

// WithTelegramClient configures Telegram OTP delivery and bot webhook linking.
func WithTelegramClient(client *telegram.Client) Option {
	return func(o *options) {
		o.telegramClient = client
	}
}

// WithChannelOTPSender registers a custom or test OTPSender for a specific channel.
func WithChannelOTPSender(channel string, sender domain.OTPSender) Option {
	return func(o *options) {
		ch := strings.ToLower(strings.TrimSpace(channel))
		if ch == "" || sender == nil {
			return
		}
		if o.channelOTPSenders == nil {
			o.channelOTPSenders = make(map[string]domain.OTPSender)
		}
		o.channelOTPSenders[ch] = sender
	}
}

// WithChannelNotification registers a custom or test NotificationSender for a specific channel.
func WithChannelNotification(channel string, sender domain.NotificationSender) Option {
	return func(o *options) {
		ch := strings.ToLower(strings.TrimSpace(channel))
		if ch == "" || sender == nil {
			return
		}
		if o.channelNotifications == nil {
			o.channelNotifications = make(map[string]domain.NotificationSender)
		}
		o.channelNotifications[ch] = sender
	}
}

// NewMailOTPSender constructs an email OTPSender backed by mailer.
func NewMailOTPSender(mailer *mailx.Mailer, otpTTL time.Duration) domain.OTPSender {
	return service.NewMailOTPSender(mailer, otpTTL)
}

// WithOAuthProvider registers a custom or test OAuth2 provider driver.
func WithOAuthProvider(p domain.OAuthProvider) Option {
	return func(o *options) {
		if p != nil {
			o.oauthProviders = append(o.oauthProviders, p)
		}
	}
}

// ParokiTenantMemberItem is a minimal paroki member record returned by ParokiTenantDirectory.
type ParokiTenantMemberItem struct {
	ID       string  `json:"id"`
	ParokiID string  `json:"parokiId"`
	UserID   string  `json:"userId"`
	Email    string  `json:"email"`
	Name     string  `json:"name"`
	Phone    *string `json:"phone,omitempty"`
	Role     string  `json:"role"`
}

// ParokiTenantDirectory lists members of an active paroki for authorized MCP callers.
type ParokiTenantDirectory interface {
	ListParokiTenantMembers(ctx context.Context, p Principal, parokiID uuid.UUID, query, role string, limit int) ([]ParokiTenantMemberItem, error)
}

// Feature wires the user and authentication feature.
type Feature struct {
	service               *service.Service
	handler               *handler.Handler
	enforcer              *authz.Enforcer
	compositeSender       *service.CompositeOTPSender
	compositeNotification *service.CompositeNotification
	customNotifyChannels  map[string]bool
	settingStore          *setting.Store
	parokiMembers         ParokiTenantDirectory
	otpTTL                time.Duration
	cookieName            string
	clientMu              sync.RWMutex
	tgClient              *telegram.Client
	gowaClient            *gowa.Client
}

// SetParokiTenantDirectory wires the ParokiTenantDirectory used by user_list_paroki_members MCP tool.
func (f *Feature) SetParokiTenantDirectory(d ParokiTenantDirectory) {
	f.parokiMembers = d
}

// New constructs the user Feature with Ent persistence, Casbin enforcer, config, and options.
func New(db *ent.Client, enforcer *authz.Enforcer, cfg Config, logger *slog.Logger, opts ...Option) *Feature {
	var opt options
	for _, o := range opts {
		if o != nil {
			o(&opt)
		}
	}

	cookieName := cfg.CookieName
	if cookieName == "" {
		cookieName = "domus_session"
	}
	otpTTL := cfg.OTPTTL
	if otpTTL <= 0 {
		otpTTL = 5 * time.Minute
	}
	otpMaxAttempts := cfg.OTPMaxAttempts
	if otpMaxAttempts <= 0 {
		otpMaxAttempts = 5
	}
	sessionTTL := cfg.SessionTTL
	if sessionTTL <= 0 {
		sessionTTL = 720 * time.Hour
	}

	r := repo.New(db)
	compositeSender := service.NewCompositeOTPSender(logger)
	if opt.otpSender != nil {
		compositeSender.SetSender(domain.ProviderEmail, opt.otpSender)
	}
	if opt.gowaClient != nil {
		compositeSender.SetSender(domain.ProviderWhatsApp, service.NewGowaOTPSender(opt.gowaClient, otpTTL))
	}
	if opt.telegramClient != nil {
		compositeSender.SetSender(domain.ProviderTelegram, service.NewTelegramOTPSender(opt.telegramClient, otpTTL))
	}
	for ch, sender := range opt.channelOTPSenders {
		compositeSender.SetSender(ch, sender)
	}

	svcCfg := service.Config{
		SuperAdminEmail: cfg.SuperAdminEmail,
		SuperAdminName:  cfg.SuperAdminName,
		OTPTTL:          otpTTL,
		OTPMaxAttempts:  otpMaxAttempts,
		OTPCooldown:     cfg.OTPCooldown,
		SessionTTL:      sessionTTL,
		GoogleID:        cfg.GoogleID,
		GoogleSecret:    cfg.GoogleSecret,
		GitHubID:        cfg.GitHubID,
		GitHubSecret:    cfg.GitHubSecret,
	}
	compositeNotification := service.NewCompositeNotification()
	if opt.gowaClient != nil {
		compositeNotification.SetChannel(service.ChannelWhatsApp, service.NewGowaNotification(opt.gowaClient))
	}
	if opt.telegramClient != nil {
		compositeNotification.SetChannel(service.ChannelTelegram, service.NewTelegramNotification(opt.telegramClient))
	}
	customNotifyChannels := make(map[string]bool, len(opt.channelNotifications))
	for ch, sender := range opt.channelNotifications {
		compositeNotification.SetChannel(ch, sender)
		customNotifyChannels[ch] = true
	}

	svc := service.New(svcCfg, r, enforcer, compositeSender, logger)
	svc.SetCompositeNotification(compositeNotification)
	if opt.telegramClient != nil {
		svc.SetTelegramClient(opt.telegramClient)
	}
	for _, p := range opt.oauthProviders {
		svc.RegisterOAuthProvider(p)
	}
	h := handler.New(svc, cookieName, sessionTTL)
	if opt.telegramClient != nil {
		h.SetTelegramClient(opt.telegramClient)
	}
	return &Feature{
		service:               svc,
		handler:               h,
		enforcer:              enforcer,
		compositeSender:       compositeSender,
		compositeNotification: compositeNotification,
		customNotifyChannels:  customNotifyChannels,
		otpTTL:                otpTTL,
		cookieName:            cookieName,
		tgClient:              opt.telegramClient,
		gowaClient:            opt.gowaClient,
	}
}

// RegisterSettings registers Telegram, GOWA, and Native Push (FCM/APNs) descriptors and a hot-reload listener on s.
func (f *Feature) RegisterSettings(s *setting.Store) {
	f.settingStore = s
	s.Register(setting.Descriptor{
		Key:          SettingPushFCMProjectID,
		Group:        "Native Push (FCM)",
		Label:        "FCM Project ID",
		Description:  "Firebase Project ID untuk pengiriman push notification Android (FCM HTTP v1).",
		Secret:       false,
		DefaultValue: "",
	})
	s.Register(setting.Descriptor{
		Key:          SettingPushFCMServiceAccountJSON,
		Group:        "Native Push (FCM)",
		Label:        "FCM Service Account JSON",
		Description:  "JSON Service Account Google Cloud dengan izin Firebase Cloud Messaging.",
		Secret:       true,
		DefaultValue: "",
	})
	s.Register(setting.Descriptor{
		Key:          SettingPushAPNSTeamID,
		Group:        "Native Push (APNs)",
		Label:        "APNs Team ID",
		Description:  "Apple Developer Team ID (10 karakter) untuk penandatanganan JWT ES256.",
		Secret:       false,
		DefaultValue: "",
	})
	s.Register(setting.Descriptor{
		Key:          SettingPushAPNSKeyID,
		Group:        "Native Push (APNs)",
		Label:        "APNs Key ID",
		Description:  "Apple Push Notification Key ID (.p8) dari Apple Developer Portal.",
		Secret:       false,
		DefaultValue: "",
	})
	s.Register(setting.Descriptor{
		Key:          SettingPushAPNSBundleID,
		Group:        "Native Push (APNs)",
		Label:        "APNs Bundle ID",
		Description:  "Bundle Identifier aplikasi iOS (digunakan sebagai header apns-topic).",
		Secret:       false,
		DefaultValue: "",
	})
	s.Register(setting.Descriptor{
		Key:          SettingPushAPNSPrivateKey,
		Group:        "Native Push (APNs)",
		Label:        "APNs Private Key (.p8)",
		Description:  "Isi file kunci privat PEM (.p8) dari Apple Developer Portal.",
		Secret:       true,
		DefaultValue: "",
	})
	s.Register(setting.Descriptor{
		Key:          SettingPushAPNSSandbox,
		Group:        "Native Push (APNs)",
		Label:        "APNs Sandbox",
		Description:  "Gunakan endpoint sandbox APNs (api.sandbox.push.apple.com) untuk pengembangan.",
		Secret:       false,
		DefaultValue: "false",
	})
	s.Register(setting.Descriptor{
		Key:          SettingPushVAPIDPublicKey,
		Group:        "Web Push (VAPID)",
		Label:        "VAPID Public Key",
		Description:  "Kunci publik VAPID (Base64URL) untuk langganan W3C Web Push browser/PWA.",
		Secret:       false,
		DefaultValue: "",
	})
	s.Register(setting.Descriptor{
		Key:          SettingPushVAPIDPrivateKey,
		Group:        "Web Push (VAPID)",
		Label:        "VAPID Private Key",
		Description:  "Kunci privat VAPID (Base64URL) untuk menandatangani payload Web Push.",
		Secret:       true,
		DefaultValue: "",
	})
	s.Register(setting.Descriptor{
		Key:          SettingPushVAPIDSubject,
		Group:        "Web Push (VAPID)",
		Label:        "VAPID Subject",
		Description:  "Identitas kontak VAPID (format mailto:... atau https://...).",
		Secret:       false,
		Placeholder:  "mailto:admin@paroki.org",
		DefaultValue: "",
	})
	s.Register(setting.Descriptor{
		Key:         SettingTelegramBotToken,
		Group:       "Telegram Bot",
		Label:       "Bot Token",
		Description: "Token bot dari @BotFather untuk mengirim OTP dan menangani webhook.",
		Secret:      true,
		Placeholder: "123456:ABC-DEF...",
	})
	s.Register(setting.Descriptor{
		Key:         SettingGowaBaseURL,
		Group:       "GOWA (WhatsApp)",
		Label:       "Base URL",
		Description: "URL dasar layanan GOWA untuk pengiriman OTP WhatsApp.",
		Secret:      false,
		Placeholder: "https://gowa.example.com",
	})
	s.Register(setting.Descriptor{
		Key:         SettingGowaBasicUser,
		Group:       "GOWA (WhatsApp)",
		Label:       "Basic Auth Username",
		Description: "Username Basic Auth jika layanan GOWA dilindungi autentikasi.",
		Secret:      false,
		Placeholder: "admin",
	})
	s.Register(setting.Descriptor{
		Key:         SettingGowaBasicPass,
		Group:       "GOWA (WhatsApp)",
		Label:       "Basic Auth Password",
		Description: "Password Basic Auth jika layanan GOWA dilindungi autentikasi.",
		Secret:      true,
		Placeholder: "password",
	})
	s.Register(setting.Descriptor{
		Key:         SettingGowaDeviceID,
		Group:       "GOWA (WhatsApp)",
		Label:       "Device ID",
		Description: "ID device opsional (header X-Device-Id) untuk GOWA multi-device.",
		Secret:      false,
		Placeholder: "default",
	})
	s.Register(setting.Descriptor{
		Key:         SettingGowaWebhookSecret,
		Group:       "GOWA (WhatsApp)",
		Label:       "Webhook Secret",
		Description: "Secret HMAC-SHA256 untuk memverifikasi header X-Hub-Signature-256 dari webhook GOWA.",
		Secret:      true,
		Placeholder: "webhook-secret",
	})

	s.OnChange(func(ctx context.Context, values map[string]string) error {
		botToken := strings.TrimSpace(values[SettingTelegramBotToken])

		var tgClient *telegram.Client
		if botToken != "" {
			c, err := telegram.New(telegram.Config{
				BotToken: botToken,
			})
			if err != nil {
				return err
			}
			if reqBaseURL := setting.RequestBaseURL(ctx); strings.HasPrefix(strings.ToLower(reqBaseURL), "https://") {
				if err := c.SetWebhook(ctx, reqBaseURL+"/api/telegram/hooks"); err != nil {
					return err
				}
			}
			tgClient = c
		}

		baseURL := strings.TrimSpace(values[SettingGowaBaseURL])
		basicUser := strings.TrimSpace(values[SettingGowaBasicUser])
		basicPass := values[SettingGowaBasicPass]
		deviceID := strings.TrimSpace(values[SettingGowaDeviceID])
		gowaWebhookSecret := strings.TrimSpace(values[SettingGowaWebhookSecret])

		var gowaClient *gowa.Client
		if baseURL != "" || basicUser != "" || basicPass != "" || deviceID != "" || gowaWebhookSecret != "" {
			if baseURL == "" {
				return errors.New("GOWA Base URL wajib diisi jika pengaturan GOWA digunakan")
			}
			c, err := gowa.New(gowa.Config{
				BaseURL:       baseURL,
				BasicUser:     basicUser,
				BasicPass:     basicPass,
				DeviceID:      deviceID,
				WebhookSecret: gowaWebhookSecret,
			})
			if err != nil {
				return err
			}
			gowaClient = c
		}

		f.clientMu.Lock()
		f.tgClient = tgClient
		f.gowaClient = gowaClient
		f.clientMu.Unlock()

		if tgClient != nil {
			f.compositeSender.SetSender(domain.ProviderTelegram, service.NewTelegramOTPSender(tgClient, f.otpTTL))
			f.compositeNotification.SetChannel(service.ChannelTelegram, service.NewTelegramNotification(tgClient))
			f.service.SetTelegramClient(tgClient)
			f.handler.SetTelegramClient(tgClient)
		} else {
			f.compositeSender.RemoveSender(domain.ProviderTelegram)
			if !f.customNotifyChannels[service.ChannelTelegram] {
				f.compositeNotification.RemoveChannel(service.ChannelTelegram)
			}
			f.service.SetTelegramClient(nil)
			f.handler.SetTelegramClient(nil)
		}

		if gowaClient != nil {
			f.compositeSender.SetSender(domain.ProviderWhatsApp, service.NewGowaOTPSender(gowaClient, f.otpTTL))
			f.compositeNotification.SetChannel(service.ChannelWhatsApp, service.NewGowaNotification(gowaClient))
		} else {
			f.compositeSender.RemoveSender(domain.ProviderWhatsApp)
			if !f.customNotifyChannels[service.ChannelWhatsApp] {
				f.compositeNotification.RemoveChannel(service.ChannelWhatsApp)
			}
		}

		fcmProjectID := strings.TrimSpace(values[SettingPushFCMProjectID])
		fcmSA := strings.TrimSpace(values[SettingPushFCMServiceAccountJSON])
		apnsTeamID := strings.TrimSpace(values[SettingPushAPNSTeamID])
		apnsKeyID := strings.TrimSpace(values[SettingPushAPNSKeyID])
		apnsBundleID := strings.TrimSpace(values[SettingPushAPNSBundleID])
		apnsPrivKey := strings.TrimSpace(values[SettingPushAPNSPrivateKey])
		apnsSandbox := strings.EqualFold(strings.TrimSpace(values[SettingPushAPNSSandbox]), "true")
		vapidPub := strings.TrimSpace(values[SettingPushVAPIDPublicKey])
		vapidPriv := strings.TrimSpace(values[SettingPushVAPIDPrivateKey])
		vapidSub := strings.TrimSpace(values[SettingPushVAPIDSubject])

		if vapidPub != "" || vapidPriv != "" || vapidSub != "" {
			if vapidPub == "" || vapidPriv == "" || vapidSub == "" {
				return errors.New("VAPID Public Key, Private Key, dan Subject wajib diisi lengkap")
			}
			if !strings.HasPrefix(vapidSub, "mailto:") && !strings.HasPrefix(vapidSub, "https://") {
				return errors.New("VAPID Subject harus diawali mailto: atau https://")
			}
		}

		if fcmSA != "" || apnsPrivKey != "" || vapidPub != "" {
			pushSender, err := pushx.New(pushx.Config{
				FCMProjectID:          fcmProjectID,
				FCMServiceAccountJSON: fcmSA,
				APNSTeamID:            apnsTeamID,
				APNSKeyID:             apnsKeyID,
				APNSBundleID:          apnsBundleID,
				APNSPrivateKey:        apnsPrivKey,
				APNSSandbox:           apnsSandbox,
				VAPIDPublicKey:        vapidPub,
				VAPIDPrivateKey:       vapidPriv,
				VAPIDSubject:          vapidSub,
			})
			if err != nil {
				return err
			}
			f.compositeNotification.SetChannel(service.ChannelPush, service.NewPushNotification(pushSender))
		} else {
			if !f.customNotifyChannels[service.ChannelPush] {
				f.compositeNotification.RemoveChannel(service.ChannelPush)
			}
		}
		f.handler.SetVAPIDPublicKey(vapidPub)
		return nil
	})
}

// TelegramClient returns the active hot-reloaded Telegram Bot client (or nil if unconfigured).
func (f *Feature) TelegramClient() *telegram.Client {
	f.clientMu.RLock()
	defer f.clientMu.RUnlock()
	return f.tgClient
}

// GowaClient returns the active hot-reloaded GOWA WhatsApp client (or nil if unconfigured).
func (f *Feature) GowaClient() *gowa.Client {
	f.clientMu.RLock()
	defer f.clientMu.RUnlock()
	return f.gowaClient
}

// Register mounts user and authentication routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.AuthenticateMiddleware(),
		f.RequireAuth(),
		f.Require(PermUsers, authz.ActionRead),
		f.Require(PermUsers, authz.ActionWrite),
	)
}

// RegisterPermissions registers user feature policies with the Casbin enforcer.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	e.RegisterRole(authz.RoleDescriptor{
		Code:        RoleSuperAdmin,
		Name:        "Super Admin",
		Scope:       authz.RoleScopeGlobal,
		Description: "Mengelola pengguna global, keuskupan, tenant paroki, dan kamus referensi global.",
	})
	e.RegisterRole(authz.RoleDescriptor{
		Code:        RoleUser,
		Name:        "Pengguna",
		Scope:       authz.RoleScopeGlobal,
		Description: "Pengguna terdaftar aplikasi yang dapat bergabung ke paroki dan organisasi.",
	})
	if err := e.AddPermissionForRole(ctx, RoleSuperAdmin, authz.DomainGlobal, PermUsers, authz.ActionRead); err != nil {
		return err
	}
	return e.AddPermissionForRole(ctx, RoleSuperAdmin, authz.DomainGlobal, PermUsers, authz.ActionWrite)
}

// Bootstrap idempotently seeds the initial Super Admin user.
func (f *Feature) Bootstrap(ctx context.Context) error {
	return f.service.BootstrapSuperAdmin(ctx)
}

// NotifyUser dispatches payload to userID across enabled channels, deduplicated by (userID, kind, refID, window).
func (f *Feature) NotifyUser(
	ctx context.Context,
	userID uuid.UUID,
	parokiID *uuid.UUID,
	kind string,
	refID uuid.UUID,
	window string,
	payload NotificationPayload,
) (bool, error) {
	return f.service.NotifyUser(ctx, userID, parokiID, kind, refID, window, payload)
}

// NotifyUsers dispatches payload to a deduplicated list of userIDs and returns the count notified.
func (f *Feature) NotifyUsers(
	ctx context.Context,
	userIDs []uuid.UUID,
	parokiID *uuid.UUID,
	kind string,
	refID uuid.UUID,
	window string,
	payload NotificationPayload,
) (int, error) {
	return f.service.NotifyUsers(ctx, userIDs, parokiID, kind, refID, window, payload)
}

// ResolveUserTimezones returns each user's IANA timezone, falling back to "Asia/Makassar".
func (f *Feature) ResolveUserTimezones(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	return f.service.ResolveUserTimezones(ctx, userIDs)
}

// CleanupExpiredNotificationLogs deletes ephemeral notification logs older than before.
func (f *Feature) CleanupExpiredNotificationLogs(ctx context.Context, before time.Time) (int, error) {
	return f.service.CleanupExpiredNotificationLogs(ctx, before)
}

// AuthenticateMiddleware resolves a session cookie or Bearer token and attaches authx.Principal to the request context.
func (f *Feature) AuthenticateMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		token := f.extractSessionToken(c)
		if token == "" {
			return c.Next()
		}

		var headerKeuskupanID uuid.UUID
		if rawKeuskupan := strings.TrimSpace(c.Get("X-Keuskupan-Id")); rawKeuskupan != "" {
			parsed, err := uuid.Parse(rawKeuskupan)
			if err != nil {
				return httpx.BadRequest("Invalid X-Keuskupan-Id header.")
			}
			headerKeuskupanID = parsed
		}

		var headerParokiID uuid.UUID
		if rawParoki := strings.TrimSpace(c.Get("X-Paroki-Id")); rawParoki != "" {
			parsed, err := uuid.Parse(rawParoki)
			if err != nil {
				return httpx.BadRequest("Invalid X-Paroki-Id header.")
			}
			headerParokiID = parsed
		}

		p, err := f.service.ResolveSession(c.Context(), token, headerKeuskupanID, headerParokiID)
		if err != nil {
			if errors.Is(err, domain.ErrUserDisabled) {
				return err
			}
			if errors.Is(err, domain.ErrSessionInvalid) {
				return c.Next()
			}
			return err
		}

		c.SetContext(authx.WithPrincipal(c.Context(), p))
		return c.Next()
	}
}

// RequireAuth rejects unauthenticated requests with 401 UNAUTHORIZED.
func (f *Feature) RequireAuth() fiber.Handler {
	return func(c fiber.Ctx) error {
		p, ok := authx.FromContext(c.Context())
		if !ok || p.UserID == uuid.Nil {
			return httpx.Unauthorized("Authentication is required.")
		}
		return c.Next()
	}
}

// Require enforces Casbin permission checks for the given resource and action.
func (f *Feature) Require(obj string, act authz.Action, domFn ...func(fiber.Ctx) (string, error)) fiber.Handler {
	if f.enforcer == nil {
		return func(_ fiber.Ctx) error {
			return httpx.InternalError(errors.New("authz enforcer not configured"))
		}
	}
	return f.enforcer.Require(obj, act, domFn...)
}

// PrincipalResolver returns an mcpx.PrincipalResolver reading the authenticated Principal from Fiber context
// or resolving it from a session cookie or Bearer token when called outside AuthenticateMiddleware (e.g. /mcp).
func (f *Feature) PrincipalResolver() mcpx.PrincipalResolver {
	return func(c fiber.Ctx) (authx.Principal, bool) {
		if p, ok := authx.FromContext(c.Context()); ok && p.UserID != uuid.Nil {
			return p, true
		}
		token := f.extractSessionToken(c)
		if token == "" {
			return authx.Principal{}, false
		}
		var headerKeuskupanID uuid.UUID
		if rawKeuskupan := strings.TrimSpace(c.Get("X-Keuskupan-Id")); rawKeuskupan != "" {
			parsed, err := uuid.Parse(rawKeuskupan)
			if err != nil {
				return authx.Principal{}, false
			}
			headerKeuskupanID = parsed
		}
		var headerParokiID uuid.UUID
		if rawParoki := strings.TrimSpace(c.Get("X-Paroki-Id")); rawParoki != "" {
			parsed, err := uuid.Parse(rawParoki)
			if err != nil {
				return authx.Principal{}, false
			}
			headerParokiID = parsed
		}
		p, err := f.service.ResolveSession(c.Context(), token, headerKeuskupanID, headerParokiID)
		if err != nil {
			return authx.Principal{}, false
		}
		c.SetContext(authx.WithPrincipal(c.Context(), p))
		return p, true
	}
}

// RegisterOAuthProvider registers a custom or test OAuth2 provider driver.
func (f *Feature) RegisterOAuthProvider(p domain.OAuthProvider) {
	f.service.RegisterOAuthProvider(p)
}

// ResolveByChannel resolves a linked messaging/bot channel identity into an authenticated Principal.
func (f *Feature) ResolveByChannel(ctx context.Context, provider, subject string, overrideParokiID uuid.UUID) (Principal, error) {
	return f.service.ResolveByChannel(ctx, provider, subject, overrideParokiID)
}

// SwitchChannelParoki updates the active paroki for a linked channel identity.
func (f *Feature) SwitchChannelParoki(ctx context.Context, provider, subject string, parokiID uuid.UUID) error {
	return f.service.SwitchChannelParoki(ctx, provider, subject, parokiID)
}

// EnsureUser finds or creates a user for invite-based onboarding and links the provider account.
func (f *Feature) EnsureUser(ctx context.Context, email, name, phone, provider, subject string) (*domain.UserResponse, error) {
	return f.service.EnsureUser(ctx, email, name, phone, provider, subject)
}

// InviteJoiner validates and redeems organization invite codes during guest auth onboarding.
type InviteJoiner = service.InviteJoiner

// SetInviteJoiner wires the organization invite joiner into the user auth service.
func (f *Feature) SetInviteJoiner(j InviteJoiner) {
	f.service.SetInviteJoiner(j)
}

// SetIdentityExtractor wires the AI vision identity document extractor into the user service.
func (f *Feature) SetIdentityExtractor(e IdentityExtractor) {
	f.service.SetIdentityExtractor(e)
}

// SetCensusVerifier wires the parishioner census verifier into the user service.
func (f *Feature) SetCensusVerifier(v CensusVerifier) {
	f.service.SetCensusVerifier(v)
}

// SwitchSessionParoki updates the active paroki on sessionID for userID.
func (f *Feature) SwitchSessionParoki(ctx context.Context, userID, sessionID, parokiID uuid.UUID) error {
	return f.service.SwitchSessionParoki(ctx, authx.Principal{
		UserID:    userID,
		SessionID: sessionID,
	}, nil, &parokiID)
}

// CompleteTelegramLink consumes a Telegram deep-link token and links chatID to the owning user.
func (f *Feature) CompleteTelegramLink(ctx context.Context, token, chatID, displayName string) error {
	return f.service.CompleteTelegramLink(ctx, token, chatID, displayName)
}

// SetTelegramMessageHandler sets a fallback handler for non-/start Telegram webhook messages.
func (f *Feature) SetTelegramMessageHandler(fn func(context.Context, telegram.Update) error) {
	f.handler.SetTelegramMessageHandler(fn)
}

// GetUser returns an active user's profile by ID.
func (f *Feature) GetUser(ctx context.Context, userID uuid.UUID) (*domain.UserResponse, error) {
	return f.service.GetUser(ctx, userID)
}

func (f *Feature) extractSessionToken(c fiber.Ctx) string {
	return handler.ExtractSessionToken(c, f.cookieName)
}
