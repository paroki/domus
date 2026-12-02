package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/klerus/domain"
	"github.com/paroki/domus/internal/klerus/service"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

var validate = validator.New()

// Handler exposes HTTP endpoints for klerus profiles and assignments.
type Handler struct {
	service *service.Service
}

// New constructs a Handler backed by svc.
func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// Register mounts /klerus endpoints under the /api router group.
func (h *Handler) Register(api fiber.Router, auth, requireAuth, requireRead fiber.Handler) {
	group := api.Group("/klerus", auth, requireAuth)
	group.Post("/search", requireRead, h.SearchKlerus)
	group.Post("/penugasan/search", requireRead, h.SearchPenugasan)
	group.Get("/:id", requireRead, h.GetKlerus)
	group.Post("", h.CreateKlerus)
	group.Patch("/:id", h.UpdateKlerus)
	group.Delete("/:id", h.DeleteKlerus)
	group.Post("/:id/penugasan", h.CreatePenugasan)
	group.Patch("/:id/penugasan/:penugasanId", h.UpdatePenugasan)
	group.Delete("/:id/penugasan/:penugasanId", h.DeletePenugasan)
}

// SearchKlerus searches clergy profiles.
//
//	@Summary		Search klerus
//	@Description	Searches non-deleted klerus profiles with filters and keyset cursor pagination.
//	@ID				searchKlerus
//	@Tags			Klerus
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.SearchKlerusRequest	false	"Search parameters"
//	@Success		200		{object}	httpx.Envelope[[]domain.KlerusResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Router			/klerus/search [post]
func (h *Handler) SearchKlerus(c fiber.Ctx) error {
	var req domain.SearchKlerusRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorT, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchKlerus(c.Context(), req, cursorT, cursorID, limit)
	if err != nil {
		return err
	}
	var nextCursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nextCursor = httpx.EncodeCursor(last.CreatedAt, last.ID.String())
	}
	return httpx.List(c, items, httpx.Meta{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	})
}

// GetKlerus fetches a single klerus profile by ID.
//
//	@Summary		Get klerus
//	@Description	Returns a single non-deleted klerus profile with its assignments.
//	@ID				getKlerus
//	@Tags			Klerus
//	@Produce		json
//	@Param			id	path		string	true	"Klerus UUID"
//	@Success		200	{object}	httpx.Envelope[domain.KlerusResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/klerus/{id} [get]
func (h *Handler) GetKlerus(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid klerus ID.")
	}
	res, err := h.service.GetKlerus(c.Context(), id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// CreateKlerus creates a new klerus profile.
//
//	@Summary		Create klerus
//	@Description	Creates a new clergy profile with auto-generated or explicit unique kode and kongregasi validation.
//	@ID				createKlerus
//	@Tags			Klerus
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.CreateKlerusRequest	true	"Klerus creation payload"
//	@Success		201		{object}	httpx.Envelope[domain.KlerusResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/klerus [post]
func (h *Handler) CreateKlerus(c fiber.Ctx) error {
	p, err := principalFromCtx(c)
	if err != nil {
		return err
	}
	var req domain.CreateKlerusRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateKlerus(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateKlerus updates a klerus profile.
//
//	@Summary		Update klerus
//	@Description	Updates a klerus profile and syncs leader display names onto reference tables.
//	@ID				updateKlerus
//	@Tags			Klerus
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Klerus UUID"
//	@Param			body	body		domain.UpdateKlerusRequest	true	"Klerus update payload"
//	@Success		200		{object}	httpx.Envelope[domain.KlerusResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/klerus/{id} [patch]
func (h *Handler) UpdateKlerus(c fiber.Ctx) error {
	p, err := principalFromCtx(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid klerus ID.")
	}
	var req domain.UpdateKlerusRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateKlerus(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteKlerus soft-deletes a klerus profile if no active assignments exist.
//
//	@Summary		Delete klerus
//	@Description	Soft-deletes a klerus profile when no active assignments exist.
//	@ID				deleteKlerus
//	@Tags			Klerus
//	@Produce		json
//	@Param			id	path	string	true	"Klerus UUID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Router			/klerus/{id} [delete]
func (h *Handler) DeleteKlerus(c fiber.Ctx) error {
	p, err := principalFromCtx(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid klerus ID.")
	}
	if err := h.service.DeleteKlerus(c.Context(), p, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// SearchPenugasan searches klerus assignments.
//
//	@Summary		Search klerus assignments
//	@Description	Searches klerus assignments across keuskupan, kevikepan, and paroki units.
//	@ID				searchKlerusPenugasan
//	@Tags			Klerus
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.SearchKlerusPenugasanRequest	false	"Search parameters"
//	@Success		200		{object}	httpx.Envelope[[]domain.KlerusPenugasanResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Router			/klerus/penugasan/search [post]
func (h *Handler) SearchPenugasan(c fiber.Ctx) error {
	var req domain.SearchKlerusPenugasanRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorT, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchPenugasan(c.Context(), req, cursorT, cursorID, limit)
	if err != nil {
		return err
	}
	var nextCursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nextCursor = httpx.EncodeCursor(last.CreatedAt, last.ID.String())
	}
	return httpx.List(c, items, httpx.Meta{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	})
}

// CreatePenugasan creates an assignment for a klerus.
//
//	@Summary		Create klerus assignment
//	@Description	Assigns a klerus to a keuskupan, kevikepan, or paroki, auto-rotating single-leader positions.
//	@ID				createKlerusPenugasan
//	@Tags			Klerus
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string								true	"Klerus UUID"
//	@Param			body	body		domain.CreateKlerusPenugasanRequest	true	"Assignment creation payload"
//	@Success		201		{object}	httpx.Envelope[domain.KlerusPenugasanResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/klerus/{id}/penugasan [post]
func (h *Handler) CreatePenugasan(c fiber.Ctx) error {
	p, err := principalFromCtx(c)
	if err != nil {
		return err
	}
	klerusID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid klerus ID.")
	}
	var req domain.CreateKlerusPenugasanRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreatePenugasan(c.Context(), p, klerusID, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdatePenugasan updates a klerus assignment.
//
//	@Summary		Update klerus assignment
//	@Description	Updates an existing klerus assignment and syncs leader display names.
//	@ID				updateKlerusPenugasan
//	@Tags			Klerus
//	@Accept			json
//	@Produce		json
//	@Param			id			path		string								true	"Klerus UUID"
//	@Param			penugasanId	path		string								true	"Penugasan UUID"
//	@Param			body		body		domain.UpdateKlerusPenugasanRequest	true	"Assignment update payload"
//	@Success		200			{object}	httpx.Envelope[domain.KlerusPenugasanResponse]
//	@Failure		400			{object}	httpx.Envelope[any]
//	@Failure		401			{object}	httpx.Envelope[any]
//	@Failure		403			{object}	httpx.Envelope[any]
//	@Failure		404			{object}	httpx.Envelope[any]
//	@Failure		422			{object}	httpx.Envelope[any]
//	@Router			/klerus/{id}/penugasan/{penugasanId} [patch]
func (h *Handler) UpdatePenugasan(c fiber.Ctx) error {
	p, err := principalFromCtx(c)
	if err != nil {
		return err
	}
	klerusID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid klerus ID.")
	}
	penugasanID, err := uuid.Parse(c.Params("penugasanId"))
	if err != nil {
		return httpx.BadRequest("Invalid penugasan ID.")
	}
	var req domain.UpdateKlerusPenugasanRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdatePenugasan(c.Context(), p, klerusID, penugasanID, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeletePenugasan hard-deletes a klerus assignment.
//
//	@Summary		Delete klerus assignment
//	@Description	Hard-deletes a klerus assignment and clears reference leader display name if applicable.
//	@ID				deleteKlerusPenugasan
//	@Tags			Klerus
//	@Produce		json
//	@Param			id			path	string	true	"Klerus UUID"
//	@Param			penugasanId	path	string	true	"Penugasan UUID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/klerus/{id}/penugasan/{penugasanId} [delete]
func (h *Handler) DeletePenugasan(c fiber.Ctx) error {
	p, err := principalFromCtx(c)
	if err != nil {
		return err
	}
	klerusID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid klerus ID.")
	}
	penugasanID, err := uuid.Parse(c.Params("penugasanId"))
	if err != nil {
		return httpx.BadRequest("Invalid penugasan ID.")
	}
	if err := h.service.DeletePenugasan(c.Context(), p, klerusID, penugasanID); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

func principalFromCtx(c fiber.Ctx) (authx.Principal, error) {
	p, ok := authx.FromContext(c.Context())
	if !ok || p.UserID == uuid.Nil {
		return authx.Principal{}, httpx.Unauthorized("Authentication required.")
	}
	return p, nil
}

func decodeEmptyOrStrictJSON(c fiber.Ctx, dst any) error {
	body := bytes.TrimSpace(c.Body())
	if len(body) == 0 {
		return nil
	}
	return decodeStrictBytes(body, dst)
}

func decodeStrictJSON(c fiber.Ctx, dst any) error {
	body := bytes.TrimSpace(c.Body())
	if len(body) == 0 {
		return httpx.BadRequest("Request body is required.")
	}
	return decodeStrictBytes(body, dst)
}

func decodeStrictBytes(body []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return httpx.BadRequest("Invalid JSON request body.")
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return httpx.BadRequest("Invalid JSON request body.")
	}
	return validate.Struct(dst)
}

func parseCursorAndLimit(cursor string, limit int) (*time.Time, *uuid.UUID, int, error) {
	if limit <= 0 {
		limit = httpx.DefaultLimit
	}
	if limit > httpx.MaxLimit {
		limit = httpx.MaxLimit
	}
	if cursor == "" {
		return nil, nil, limit, nil
	}
	cur, err := httpx.DecodeCursor(cursor)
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
