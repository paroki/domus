package handler

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user/domain"
)

const (
	oauthStateCookieName    = "domus_oauth_state"
	oauthRedirectCookieName = "domus_oauth_redirect"
	oauthInviteCookieName   = "domus_oauth_invite"
	oauthClientCookieName   = "domus_oauth_client"
	oauthCookieMaxAge       = 600 // 10 minutes
	clientModeHeader        = "X-Client-Mode"
	clientModeNative        = "native"
	nativeOAuthCallbackURI  = "domus://auth/callback"
	oauthCallbackCacheTTL   = 60 * time.Second
)

// GetProviders lists enabled OAuth2 providers and OTP channels.
//
//	@Summary		List enabled auth providers
//	@Description	Returns enabled OAuth2 provider names and OTP channels in deterministic order.
//	@ID				getAuthProviders
//	@Tags			Auth
//	@Produce		json
//	@Success		200	{object}	httpx.Envelope[domain.AuthProvidersResponse]
//	@Router			/auth/providers [get]
func (h *Handler) GetProviders(c fiber.Ctx) error {
	return httpx.OK(c, domain.AuthProvidersResponse{
		Providers:   h.service.EnabledProviders(),
		OTPChannels: h.service.EnabledOTPChannels(),
	})
}

// GetRoles lists registered application roles with their scopes and descriptions.
//
//	@Summary		List registered application roles
//	@Description	Returns self-registered application roles with human-readable names, scopes, and descriptions.
//	@ID				getAuthRoles
//	@Tags			Auth
//	@Produce		json
//	@Success		200	{object}	httpx.Envelope[[]authz.RoleDescriptor]
//	@Router			/auth/roles [get]
func (h *Handler) GetRoles(c fiber.Ctx) error {
	var _ authz.RoleDescriptor
	return httpx.OK(c, h.service.ListRoles())
}

// RequestOTP dispatches a 6-digit passwordless login code via email, WhatsApp, or Telegram.
//
//	@Summary		Request login OTP
//	@Description	Sends a 6-digit one-time passcode to an active user via email, WhatsApp, or Telegram.
//	@ID				requestAuthOTP
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.RequestOTPRequest	true	"OTP request payload"
//	@Success		200		{object}	httpx.Envelope[domain.RequestOTPResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Failure		429		{object}	httpx.Envelope[any]
//	@Router			/auth/otp [post]
func (h *Handler) RequestOTP(c fiber.Ctx) error {
	var req domain.RequestOTPRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.RequestOTP(c.Context(), req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// VerifyOTP validates a 6-digit OTP and sets the session cookie.
//
//	@Summary		Verify login OTP
//	@Description	Verifies a 6-digit OTP code across email, WhatsApp, or Telegram and sets an authenticated session cookie.
//	@ID				verifyAuthOTP
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			X-Client-Mode	header		string					false	"Client mode (native returns token in JSON)"
//	@Param			body			body		domain.VerifyOTPRequest	true	"OTP verification payload"
//	@Success		200				{object}	httpx.Envelope[domain.AuthSessionResponse]
//	@Failure		400				{object}	httpx.Envelope[any]
//	@Failure		401				{object}	httpx.Envelope[any]
//	@Failure		403				{object}	httpx.Envelope[any]
//	@Failure		404				{object}	httpx.Envelope[any]
//	@Failure		422				{object}	httpx.Envelope[any]
//	@Router			/auth/otp/verify [post]
func (h *Handler) VerifyOTP(c fiber.Ctx) error {
	var req domain.VerifyOTPRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	rawToken, res, err := h.service.VerifyOTP(c.Context(), req, c.Get(fiber.HeaderUserAgent), c.IP())
	if err != nil {
		return err
	}
	h.setSessionCookie(c, rawToken)
	if isNativeClientMode(c.Get(clientModeHeader)) {
		res.Token = rawToken
	}
	return httpx.OK(c, res)
}

// ExchangeAuthCode exchanges a one-time OAuth deep-link code for a Bearer session response.
//
//	@Summary		Exchange OAuth deep-link code
//	@Description	Atomically redeems a single-use OAuth exchange code for a session token and user profile.
//	@ID				exchangeAuthCode
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.AuthExchangeRequest	true	"OAuth exchange code payload"
//	@Success		200		{object}	httpx.Envelope[domain.AuthSessionResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/auth/exchange [post]
func (h *Handler) ExchangeAuthCode(c fiber.Ctx) error {
	var req domain.AuthExchangeRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.RedeemExchangeCode(req.Code)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// Logout revokes the current session and clears the session cookie.
//
//	@Summary		Logout current session
//	@Description	Revokes the active session token (cookie or Bearer) and clears the session cookie.
//	@ID				logoutAuth
//	@Tags			Auth
//	@Success		204
//	@Router			/auth/logout [post]
func (h *Handler) Logout(c fiber.Ctx) error {
	rawToken := ExtractSessionToken(c, h.cookieName)
	if err := h.service.Logout(c.Context(), rawToken); err != nil {
		return err
	}
	h.clearCookie(c, h.cookieName)
	return httpx.NoContent(c)
}

// OAuthRedirect initiates an OAuth2 login flow for the given provider.
//
//	@Summary		Start OAuth2 login
//	@Description	Redirects to the configured OAuth2 provider authorization endpoint.
//	@ID				oauthRedirect
//	@Tags			Auth
//	@Param			provider	path	string	true	"OAuth2 provider (google, github)"
//	@Param			redirect	query	string	false	"Relative post-login redirect path"
//	@Param			inviteCode	query	string	false	"Optional organization invite code for guest onboarding"
//	@Param			client		query	string	false	"Optional client mode (native for deep-link callback)"
//	@Success		302
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Router			/auth/{provider} [get]
func (h *Handler) OAuthRedirect(c fiber.Ctx) error {
	provider := c.Params("provider")
	state, err := generateOAuthState()
	if err != nil {
		return err
	}
	callbackURI := c.BaseURL() + "/api/auth/" + provider + "/callback"
	authURL, err := h.service.OAuthAuthURL(provider, state, callbackURI)
	if err != nil {
		return err
	}

	secure := isSecureRequest(c)
	c.Cookie(&fiber.Cookie{
		Name:     oauthStateCookieName,
		Value:    state,
		Path:     "/",
		HTTPOnly: true,
		Secure:   secure,
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   oauthCookieMaxAge,
	})
	c.Cookie(&fiber.Cookie{
		Name:     oauthRedirectCookieName,
		Value:    sanitizeRedirect(c.Query("redirect")),
		Path:     "/",
		HTTPOnly: true,
		Secure:   secure,
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   oauthCookieMaxAge,
	})
	if inviteCode := strings.TrimSpace(c.Query("inviteCode")); inviteCode != "" {
		c.Cookie(&fiber.Cookie{
			Name:     oauthInviteCookieName,
			Value:    inviteCode,
			Path:     "/",
			HTTPOnly: true,
			Secure:   secure,
			SameSite: fiber.CookieSameSiteLaxMode,
			MaxAge:   oauthCookieMaxAge,
		})
	}
	if isNativeClientMode(c.Query("client")) {
		c.Cookie(&fiber.Cookie{
			Name:     oauthClientCookieName,
			Value:    clientModeNative,
			Path:     "/",
			HTTPOnly: true,
			Secure:   secure,
			SameSite: fiber.CookieSameSiteLaxMode,
			MaxAge:   oauthCookieMaxAge,
		})
	}
	return c.Redirect().Status(fiber.StatusFound).To(authURL)
}

// OAuthCallback completes an OAuth2 login flow and sets the session cookie.
//
//	@Summary		Complete OAuth2 login
//	@Description	Validates OAuth2 state, exchanges code for profile, and sets session cookie.
//	@ID				oauthCallback
//	@Tags			Auth
//	@Param			provider	path	string	true	"OAuth2 provider (google, github)"
//	@Param			code		query	string	true	"Authorization code"
//	@Param			state		query	string	true	"CSRF state token"
//	@Success		302
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/auth/{provider}/callback [get]
func (h *Handler) OAuthCallback(c fiber.Ctx) error {
	provider := c.Params("provider")
	stateParam := c.Query("state")
	stateCookie := c.Cookies(oauthStateCookieName)
	redirectTo := sanitizeRedirect(c.Cookies(oauthRedirectCookieName))
	inviteCode := strings.TrimSpace(c.Cookies(oauthInviteCookieName))
	clientMode := strings.TrimSpace(c.Cookies(oauthClientCookieName))

	h.clearCookie(c, oauthStateCookieName)
	h.clearCookie(c, oauthRedirectCookieName)
	h.clearCookie(c, oauthInviteCookieName)
	h.clearCookie(c, oauthClientCookieName)

	code := c.Query("code")
	if stateCookie == "" && stateParam != "" && code != "" {
		// Mobile PWAs often replay the callback URL after the first response already set the session and cleared state.
		if token := ExtractSessionToken(c, h.cookieName); token != "" {
			if _, err := h.service.ResolveSession(c.Context(), token, uuid.Nil, uuid.Nil); err == nil {
				return c.Redirect().Status(fiber.StatusFound).To(redirectTo)
			}
		}
	}

	if stateParam == "" || stateCookie == "" || subtle.ConstantTimeCompare([]byte(stateParam), []byte(stateCookie)) != 1 {
		return domain.ErrOAuthStateInvalid
	}

	if code == "" {
		return domain.ErrOAuthStateInvalid
	}

	callbackURI := c.BaseURL() + "/api/auth/" + provider + "/callback"
	rawToken, sessionResp, err := h.executeOAuthCallback(c, provider, stateParam, code, callbackURI, inviteCode)
	if err != nil {
		return err
	}

	if isNativeClientMode(clientMode) {
		exchangeCode, err := h.service.CreateExchangeCode(rawToken, sessionResp)
		if err != nil {
			return err
		}
		return c.Redirect().Status(fiber.StatusFound).To(nativeOAuthCallbackURI + "?code=" + url.QueryEscape(exchangeCode))
	}

	h.setSessionCookie(c, rawToken)
	return c.Redirect().Status(fiber.StatusFound).To(redirectTo)
}

// ponytail: in-memory singleflight + 60s result cache keyed by verified state+code to absorb duplicate mobile PWA callback hits.
func (h *Handler) executeOAuthCallback(c fiber.Ctx, provider, state, code, callbackURI, inviteCode string) (string, *domain.AuthSessionResponse, error) {
	key := provider + ":" + state + ":" + code
	now := time.Now()

	h.oauthCacheMu.Lock()
	if h.oauthCache == nil {
		h.oauthCache = make(map[string]*oauthCallbackResult)
	}
	for k, v := range h.oauthCache {
		select {
		case <-v.done:
			if now.After(v.expiresAt) {
				delete(h.oauthCache, k)
			}
		default:
		}
	}
	if existing, ok := h.oauthCache[key]; ok {
		h.oauthCacheMu.Unlock()
		<-existing.done
		return existing.rawToken, existing.session, existing.err
	}
	entry := &oauthCallbackResult{
		done:      make(chan struct{}),
		expiresAt: now.Add(oauthCallbackCacheTTL),
	}
	h.oauthCache[key] = entry
	h.oauthCacheMu.Unlock()

	rawToken, sessionResp, err := h.service.OAuthCallback(c.Context(), provider, code, callbackURI, inviteCode, c.Get(fiber.HeaderUserAgent), c.IP())

	h.oauthCacheMu.Lock()
	if err != nil {
		entry.err = err
		delete(h.oauthCache, key)
	} else {
		entry.rawToken = rawToken
		entry.session = sessionResp
		entry.expiresAt = time.Now().Add(oauthCallbackCacheTTL)
	}
	close(entry.done)
	h.oauthCacheMu.Unlock()

	return rawToken, sessionResp, err
}

// ExtractSessionToken reads the session token from the session cookie or Authorization Bearer header.
func ExtractSessionToken(c fiber.Ctx, cookieName string) string {
	if cookie := c.Cookies(cookieName); cookie != "" {
		return cookie
	}
	authHeader := c.Get(fiber.HeaderAuthorization)
	if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	return ""
}

func isNativeClientMode(raw string) bool {
	return strings.EqualFold(strings.TrimSpace(raw), clientModeNative)
}

// ponytail: auto-detect HTTPS via Fiber TrustProxy (X-Forwarded-Proto); add env override only if proxy strips proto header.
func isSecureRequest(c fiber.Ctx) bool {
	return strings.EqualFold(c.Scheme(), "https")
}

func (h *Handler) setSessionCookie(c fiber.Ctx, rawToken string) {
	c.Cookie(&fiber.Cookie{
		Name:     h.cookieName,
		Value:    rawToken,
		Path:     "/",
		HTTPOnly: true,
		Secure:   isSecureRequest(c),
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   int(h.sessionTTL.Seconds()),
	})
}

func (h *Handler) clearCookie(c fiber.Ctx, name string) {
	c.Cookie(&fiber.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		Secure:   isSecureRequest(c),
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func sanitizeRedirect(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return "/"
	}
	return raw
}

func generateOAuthState() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
