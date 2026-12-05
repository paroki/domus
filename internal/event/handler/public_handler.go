package handler

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

const (
	selfCheckinFailureLimit  = 20
	selfCheckinFailureWindow = 5 * time.Minute
	selfCheckinMaxKeys       = 10000
)

type failureLimiter struct {
	mu      sync.Mutex
	entries map[string][]time.Time
}

func newFailureLimiter() *failureLimiter {
	return &failureLimiter{
		entries: make(map[string][]time.Time),
	}
}

func (l *failureLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-selfCheckinFailureWindow)
	valid := pruneTimestamps(l.entries[key], cutoff)
	if len(valid) == 0 {
		delete(l.entries, key)
		return true
	}
	l.entries[key] = valid
	return len(valid) < selfCheckinFailureLimit
}

func (l *failureLimiter) recordFailure(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-selfCheckinFailureWindow)
	if _, exists := l.entries[key]; !exists && len(l.entries) >= selfCheckinMaxKeys {
		for k, times := range l.entries {
			if len(pruneTimestamps(times, cutoff)) == 0 {
				delete(l.entries, k)
			}
		}
		if len(l.entries) >= selfCheckinMaxKeys {
			for k := range l.entries {
				delete(l.entries, k)
				break
			}
		}
	}

	valid := pruneTimestamps(l.entries[key], cutoff)
	l.entries[key] = append(valid, now)
}

func pruneTimestamps(times []time.Time, cutoff time.Time) []time.Time {
	if len(times) == 0 {
		return nil
	}
	idx := 0
	for _, t := range times {
		if !t.Before(cutoff) {
			times[idx] = t
			idx++
		}
	}
	return times[:idx]
}

func stripTenantHeaders(c fiber.Ctx) error {
	c.Request().Header.Del("X-Keuskupan-Id")
	c.Request().Header.Del("X-Paroki-Id")
	return c.Next()
}

// GetPublicEvent returns public-safe metadata for a shareable Event.
//
//	@Summary		Get public event
//	@Description	Returns public event details by shareToken (redacting sensitive fields for unauthenticated callers on paroki events).
//	@ID				getPublicEvent
//	@Tags			Event
//	@Produce		json
//	@Param			shareToken	path		string	true	"Event Share Token"
//	@Success		200			{object}	httpx.Envelope[domain.PublicEventResponse]
//	@Failure		403			{object}	httpx.Envelope[any]
//	@Failure		404			{object}	httpx.Envelope[any]
//	@Router			/public/events/{shareToken} [get]
func (h *Handler) GetPublicEvent(c fiber.Ctx) error {
	var principal *authx.Principal
	if p, ok := authx.UserContext(c.Context()); ok {
		principal = &p
	}
	res, err := h.service.GetPublicEvent(c.Context(), c.Params("shareToken"), principal)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// RegisterPublicGuest registers an anonymous public guest for a terbuka Event.
//
//	@Summary		Register public event guest
//	@Description	Registers a guest for a terbuka event (or returns duplicate-safe status without leaking tokens).
//	@ID				registerPublicGuest
//	@Tags			Event
//	@Accept			json
//	@Produce		json
//	@Param			shareToken	path		string							true	"Event Share Token"
//	@Param			body		body		domain.PublicRegisterRequest	true	"Guest registration payload"
//	@Success		200			{object}	httpx.Envelope[domain.PublicRegisterResponse]
//	@Success		201			{object}	httpx.Envelope[domain.PublicRegisterResponse]
//	@Failure		400			{object}	httpx.Envelope[any]
//	@Failure		403			{object}	httpx.Envelope[any]
//	@Failure		404			{object}	httpx.Envelope[any]
//	@Failure		409			{object}	httpx.Envelope[any]
//	@Failure		422			{object}	httpx.Envelope[any]
//	@Failure		429			{object}	httpx.Envelope[any]
//	@Router			/public/events/{shareToken}/register [post]
func (h *Handler) RegisterPublicGuest(c fiber.Ctx) error {
	var req domain.PublicRegisterRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, created, err := h.service.RegisterPublicGuest(c.Context(), c.Params("shareToken"), req)
	if err != nil {
		return err
	}
	if created {
		return httpx.Created(c, res)
	}
	return httpx.OK(c, res)
}

// GetPublicGuestStatus returns a public guest's approval status and QR ticket.
//
//	@Summary		Get public guest status
//	@Description	Verifies the HMAC statusToken and returns the guest's registration status and QR payload.
//	@ID				getPublicGuestStatus
//	@Tags			Event
//	@Produce		json
//	@Param			shareToken	path		string	true	"Event Share Token"
//	@Param			statusToken	path		string	true	"Signed Status Token"
//	@Success		200			{object}	httpx.Envelope[domain.PublicGuestStatusResponse]
//	@Failure		404			{object}	httpx.Envelope[any]
//	@Failure		422			{object}	httpx.Envelope[any]
//	@Router			/public/events/{shareToken}/status/{statusToken} [get]
func (h *Handler) GetPublicGuestStatus(c fiber.Ctx) error {
	res, err := h.service.GetPublicGuestStatus(c.Context(), c.Params("shareToken"), c.Params("statusToken"))
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// SelfCheckinPublicEvent performs venue QR self-check-in for a parishioner or ticket-code guest.
//
//	@Summary		Public self check-in
//	@Description	Performs self check-in via printed venue QR secret using an authenticated going RSVP or 6-character ticket code.
//	@ID				selfCheckinPublicEvent
//	@Tags			Event
//	@Accept			json
//	@Produce		json
//	@Param			shareToken	path		string							true	"Event Share Token"
//	@Param			body		body		domain.PublicSelfCheckinRequest	true	"Self check-in payload"
//	@Success		200			{object}	httpx.Envelope[domain.PublicSelfCheckinResponse]
//	@Failure		400			{object}	httpx.Envelope[any]
//	@Failure		403			{object}	httpx.Envelope[any]
//	@Failure		404			{object}	httpx.Envelope[any]
//	@Failure		409			{object}	httpx.Envelope[any]
//	@Failure		422			{object}	httpx.Envelope[any]
//	@Failure		429			{object}	httpx.Envelope[any]
//	@Router			/public/events/{shareToken}/self-checkin [post]
func (h *Handler) SelfCheckinPublicEvent(c fiber.Ctx) error {
	shareToken := c.Params("shareToken")
	key := fmt.Sprintf("%s|%s", c.IP(), shareToken)
	now := time.Now().UTC()
	if !h.selfCheckinLimiter.allow(key, now) {
		return httpx.RateLimited("Terlalu banyak permintaan. Coba lagi nanti.")
	}

	var req domain.PublicSelfCheckinRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}

	var principal *authx.Principal
	if p, ok := authx.UserContext(c.Context()); ok {
		principal = &p
	}

	res, err := h.service.SelfCheckin(c.Context(), shareToken, principal, req)
	if err != nil {
		if errors.Is(err, domain.ErrGuestNotFound) || errors.Is(err, domain.ErrInvalidTicket) {
			h.selfCheckinLimiter.recordFailure(key, now)
		}
		return err
	}
	return httpx.OK(c, res)
}
