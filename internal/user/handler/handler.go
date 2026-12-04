package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/platform/telegram"
	"github.com/paroki/domus/internal/user/domain"
	"github.com/paroki/domus/internal/user/service"
)

// Handler exposes HTTP endpoints for authentication and user operations.
type Handler struct {
	service          *service.Service
	cookieName       string
	sessionTTL       time.Duration
	tgMu             sync.RWMutex
	telegramClient   *telegram.Client
	telegramFallback func(context.Context, telegram.Update) error
	gowaMu           sync.RWMutex
	gowaClient       *gowa.Client
	whatsappHandler  func(gowa.WebhookPayload)
	vapidMu          sync.RWMutex
	vapidPublicKey   string
	oauthCacheMu     sync.Mutex
	oauthCache       map[string]*oauthCallbackResult
}

type oauthCallbackResult struct {
	rawToken  string
	session   *domain.AuthSessionResponse
	err       error
	expiresAt time.Time
	done      chan struct{}
}

// New constructs a Handler backed by svc and session cookie configuration.
func New(svc *service.Service, cookieName string, sessionTTL time.Duration) *Handler {
	if cookieName == "" {
		cookieName = "domus_session"
	}
	return &Handler{
		service:    svc,
		cookieName: cookieName,
		sessionTTL: sessionTTL,
	}
}

// SetTelegramClient sets the Telegram Bot client used for webhook verification and replies.
func (h *Handler) SetTelegramClient(c *telegram.Client) {
	h.tgMu.Lock()
	defer h.tgMu.Unlock()
	h.telegramClient = c
}

// SetVAPIDPublicKey stores the active VAPID public key for Web Push opt-in.
func (h *Handler) SetVAPIDPublicKey(pubKey string) {
	h.vapidMu.Lock()
	defer h.vapidMu.Unlock()
	h.vapidPublicKey = pubKey
}

func (h *Handler) getTelegramClient() *telegram.Client {
	h.tgMu.RLock()
	defer h.tgMu.RUnlock()
	return h.telegramClient
}

// SetTelegramMessageHandler sets a fallback handler for non-/start Telegram webhook messages.
func (h *Handler) SetTelegramMessageHandler(fn func(context.Context, telegram.Update) error) {
	h.telegramFallback = fn
}

// SetGowaClient sets the GOWA client used for WhatsApp webhook signature verification.
func (h *Handler) SetGowaClient(c *gowa.Client) {
	h.gowaMu.Lock()
	defer h.gowaMu.Unlock()
	h.gowaClient = c
}

func (h *Handler) getGowaClient() *gowa.Client {
	h.gowaMu.RLock()
	defer h.gowaMu.RUnlock()
	return h.gowaClient
}

// SetWhatsAppWebhookHandler sets the non-blocking callback invoked on verified inbound GOWA webhooks.
func (h *Handler) SetWhatsAppWebhookHandler(fn func(gowa.WebhookPayload)) {
	h.gowaMu.Lock()
	defer h.gowaMu.Unlock()
	h.whatsappHandler = fn
}

func (h *Handler) getWhatsAppWebhookHandler() func(gowa.WebhookPayload) {
	h.gowaMu.RLock()
	defer h.gowaMu.RUnlock()
	return h.whatsappHandler
}

// Register mounts /auth, /me, and /users routes onto api (/api).
func (h *Handler) Register(
	api fiber.Router,
	authMW fiber.Handler,
	requireAuth fiber.Handler,
	requireUsersRead fiber.Handler,
	requireUsersWrite fiber.Handler,
) {
	auth := api.Group("/auth")
	// Static routes MUST be registered before parameterized /:provider routes.
	auth.Get("/providers", h.GetProviders)
	auth.Get("/roles", h.GetRoles)
	auth.Post("/otp", h.RequestOTP)
	auth.Post("/otp/verify", h.VerifyOTP)
	auth.Post("/exchange", h.ExchangeAuthCode)
	auth.Post("/logout", h.Logout)
	auth.Get("/:provider", h.OAuthRedirect)
	auth.Get("/:provider/callback", h.OAuthCallback)

	me := api.Group("/me", authMW, requireAuth)
	me.Get("", h.GetMe)
	me.Patch("", h.UpdateMe)
	me.Patch("/session", h.SwitchSessionParoki)
	me.Post("/sessions/search", h.SearchMySessions)
	me.Delete("/sessions/:id", h.RevokeMySession)
	me.Post("/tokens/search", h.SearchMyTokens)
	me.Post("/tokens", h.CreateMyToken)
	me.Delete("/tokens/:id", h.RevokeMyToken)
	me.Post("/accounts/search", h.SearchMyAccounts)
	me.Post("/accounts/otp", h.RequestLinkAccountOTP)
	me.Post("/accounts/verify", h.VerifyLinkAccount)
	me.Post("/accounts/telegram/token", h.CreateTelegramLinkToken)
	me.Delete("/accounts/:id", h.UnlinkMyAccount)
	me.Get("/push/vapid-key", h.GetVapidPublicKey)
	me.Post("/push/devices", h.UpsertDeviceToken)
	me.Delete("/push/devices/:id", h.DeleteDeviceToken)
	me.Post("/push/test", h.TestPushNotification)
	me.Post("/verify/extract", h.VerifyExtract)
	me.Post("/verify/confirm", h.VerifyConfirm)
	me.Get("/umat", h.GetMyUmat)

	api.Post("/telegram/hooks", h.TelegramWebhook)
	api.Post("/whatsapp/hooks", h.WhatsAppWebhook)

	users := api.Group("/users", authMW, requireAuth)
	users.Post("/search", requireUsersRead, h.SearchUsers)
	users.Post("", requireUsersWrite, h.AdminCreateUser)
	users.Get("/:id", requireUsersRead, h.AdminGetUser)
	users.Patch("/:id", requireUsersWrite, h.AdminUpdateUser)
	users.Delete("/:id", requireUsersWrite, h.AdminDeleteUser)
}

func decodeStrictJSON(c fiber.Ctx, dst any) error {
	body := bytes.TrimSpace(c.Body())
	if len(body) > 0 {
		dec := json.NewDecoder(bytes.NewReader(body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(dst); err != nil {
			return httpx.BadRequest("Invalid request body.")
		}
		if err := dec.Decode(&struct{}{}); err != io.EOF {
			return httpx.BadRequest("Invalid request body.")
		}
	}
	if v := c.App().Config().StructValidator; v != nil {
		if err := v.Validate(dst); err != nil {
			return err
		}
	}
	return nil
}

func decodeEmptyOrStrictJSON(c fiber.Ctx, dst any) error {
	if len(bytes.TrimSpace(c.Body())) == 0 {
		return nil
	}
	return decodeStrictJSON(c, dst)
}

func parseCursorAndLimit(rawCursor string, rawLimit int) (*time.Time, *uuid.UUID, int, error) {
	limit := rawLimit
	if limit <= 0 {
		limit = httpx.DefaultLimit
	}
	if limit > httpx.MaxLimit {
		limit = httpx.MaxLimit
	}
	if rawCursor == "" {
		return nil, nil, limit, nil
	}
	cur, err := httpx.DecodeCursor(rawCursor)
	if err != nil {
		return nil, nil, 0, err
	}
	id, err := uuid.Parse(cur.ID)
	if err != nil {
		return nil, nil, 0, httpx.InvalidCursor("Invalid pagination cursor.")
	}
	t := cur.CreatedAt
	return &t, &id, limit, nil
}
