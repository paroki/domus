package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/liturgi/domain"
	"github.com/paroki/domus/internal/liturgi/service"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

// Handler exposes HTTP endpoints for parish liturgical ministries and Mass schedules.
type Handler struct {
	service *service.Service
}

// New constructs a liturgi Handler backed by svc.
func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// Register mounts /liturgi routes onto api (/api).
func (h *Handler) Register(
	api fiber.Router,
	authMW fiber.Handler,
	requireAuth fiber.Handler,
	requireTenant fiber.Handler,
	requireBidangRead fiber.Handler,
	requireJadwalRead fiber.Handler,
) {
	liturgi := api.Group("/liturgi", authMW, requireAuth, requireTenant)

	liturgi.Get("/bidang", requireBidangRead, h.ListBidang)
	liturgi.Patch("/bidang/:roleSlug", h.UpdateBidang)

	liturgi.Post("/jadwal/search", requireJadwalRead, h.SearchJadwal)
	liturgi.Get("/jadwal/:eventId", requireJadwalRead, h.GetJadwal)
	liturgi.Post("/jadwal", h.CreateJadwal)
	liturgi.Patch("/jadwal/:eventId", h.UpdateJadwal)
	liturgi.Delete("/jadwal/:eventId", h.DeleteJadwal)

	liturgi.Post("/jadwal/:eventId/petugas", h.CreatePetugas)
	liturgi.Patch("/jadwal/:eventId/petugas/:petugasId", h.UpdatePetugas)
	liturgi.Patch("/jadwal/:eventId/petugas/:petugasId/respond", h.RespondPetugas)
	liturgi.Put("/jadwal/:eventId/petugas/:petugasId/member-confirmation", h.RespondPetugasMember)
	liturgi.Post("/jadwal/:eventId/petugas/:petugasId/approve-pengganti", h.ApprovePengganti)
	liturgi.Delete("/jadwal/:eventId/petugas/:petugasId", h.DeletePetugas)

	liturgi.Post("/jadwal/:eventId/lagu", h.CreateLagu)
	liturgi.Patch("/jadwal/:eventId/lagu/:laguId", h.UpdateLagu)
	liturgi.Delete("/jadwal/:eventId/lagu/:laguId", h.DeleteLagu)
}

// ListBidang returns all 6 liturgical bidang configurations for the active parish.
//
//	@Summary		List liturgical bidang
//	@Description	Returns the 6 canonical parish liturgical bidang (lektor, mazmur, pembagi-komuni, misdinar, organis, kor) in fixed order with org/leader metadata and canManage flags.
//	@ID				listLiturgiBidang
//	@Tags			Liturgi
//	@Produce		json
//	@Success		200	{object}	httpx.Envelope[[]domain.LiturgiBidangResponse]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Router			/liturgi/bidang [get]
func (h *Handler) ListBidang(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	items, err := h.service.ListBidang(c.Context(), p)
	if err != nil {
		return err
	}
	return httpx.OK(c, items)
}

// UpdateBidang updates the organization and/or leader user for a liturgical bidang role.
//
//	@Summary		Update liturgical bidang
//	@Description	Configures the assigned organization and/or leader user for one of the 6 parish liturgical bidang roles (requires liturgi:admin or tenant:paroki-admin).
//	@ID				updateLiturgiBidang
//	@Tags			Liturgi
//	@Accept			json
//	@Produce		json
//	@Param			roleSlug	path		string								true	"Bidang role slug (lektor, mazmur, pembagi-komuni, misdinar, organis, kor)"
//	@Param			body		body		domain.UpdateLiturgiBidangRequest	true	"Bidang update payload"
//	@Success		200			{object}	httpx.Envelope[domain.LiturgiBidangResponse]
//	@Failure		400			{object}	httpx.Envelope[any]
//	@Failure		401			{object}	httpx.Envelope[any]
//	@Failure		403			{object}	httpx.Envelope[any]
//	@Failure		422			{object}	httpx.Envelope[any]
//	@Router			/liturgi/bidang/{roleSlug} [patch]
func (h *Handler) UpdateBidang(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	roleSlug := c.Params("roleSlug")
	var req domain.UpdateLiturgiBidangRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateBidang(c.Context(), p, roleSlug, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// SearchJadwal searches parish Mass schedules in the active parish.
//
//	@Summary		Search Mass schedules
//	@Description	Searches parish-level Mass schedules (events with org_id=NULL and jenis=misa) with petugas and lagu lists.
//	@ID				searchLiturgiJadwal
//	@Tags			Liturgi
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.SearchLiturgiJadwalRequest	false	"Search parameters"
//	@Success		200		{object}	httpx.Envelope[[]domain.LiturgiJadwalResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Router			/liturgi/jadwal/search [post]
func (h *Handler) SearchJadwal(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.SearchLiturgiJadwalRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorT, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchJadwal(c.Context(), p, req, cursorT, cursorID, limit)
	if err != nil {
		return err
	}
	var nextCursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nextCursor = httpx.EncodeCursor(last.StartAt, last.ID.String())
	}
	return httpx.List(c, items, httpx.Meta{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	})
}

// GetJadwal returns a single parish Mass schedule by eventId.
//
//	@Summary		Get Mass schedule
//	@Description	Returns a single parish-level Mass schedule with petugas, lagu, RSVP summary, and bidang permissions.
//	@ID				getLiturgiJadwal
//	@Tags			Liturgi
//	@Produce		json
//	@Param			eventId	path		string	true	"Mass schedule event UUID"
//	@Success		200		{object}	httpx.Envelope[domain.LiturgiJadwalResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Router			/liturgi/jadwal/{eventId} [get]
func (h *Handler) GetJadwal(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	eventID, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return httpx.BadRequest("Invalid schedule ID.")
	}
	res, err := h.service.GetJadwal(c.Context(), p, eventID)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// CreateJadwal creates a new parish-level Mass schedule.
//
//	@Summary		Create Mass schedule
//	@Description	Creates a parish-level Mass schedule in events (org_id=NULL, jenis=misa, visibility=public, rsvp_enabled=true default).
//	@ID				createLiturgiJadwal
//	@Tags			Liturgi
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.CreateLiturgiJadwalRequest	true	"Mass schedule payload"
//	@Success		201		{object}	httpx.Envelope[domain.LiturgiJadwalResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/liturgi/jadwal [post]
func (h *Handler) CreateJadwal(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.CreateLiturgiJadwalRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateJadwal(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateJadwal updates an existing parish-level Mass schedule.
//
//	@Summary		Update Mass schedule
//	@Description	Updates an existing parish-level Mass schedule (requires liturgi:admin or tenant:paroki-admin).
//	@ID				updateLiturgiJadwal
//	@Tags			Liturgi
//	@Accept			json
//	@Produce		json
//	@Param			eventId	path		string								true	"Mass schedule event UUID"
//	@Param			body	body		domain.UpdateLiturgiJadwalRequest	true	"Mass schedule update payload"
//	@Success		200		{object}	httpx.Envelope[domain.LiturgiJadwalResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/liturgi/jadwal/{eventId} [patch]
func (h *Handler) UpdateJadwal(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	eventID, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return httpx.BadRequest("Invalid schedule ID.")
	}
	var req domain.UpdateLiturgiJadwalRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateJadwal(c.Context(), p, eventID, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteJadwal soft-deletes a parish-level Mass schedule.
//
//	@Summary		Delete Mass schedule
//	@Description	Soft-deletes a parish-level Mass schedule (requires liturgi:admin or tenant:paroki-admin).
//	@ID				deleteLiturgiJadwal
//	@Tags			Liturgi
//	@Produce		json
//	@Param			eventId	path	string	true	"Mass schedule event UUID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/liturgi/jadwal/{eventId} [delete]
func (h *Handler) DeleteJadwal(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	eventID, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return httpx.BadRequest("Invalid schedule ID.")
	}
	if err := h.service.DeleteJadwal(c.Context(), p, eventID); err != nil {
		return err
	}
	return httpx.NoContent(c)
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
	t := cur.CreatedAt.UTC()
	return &t, &id, limit, nil
}
