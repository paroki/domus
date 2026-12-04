package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/daftarlagu/domain"
	"github.com/paroki/domus/internal/daftarlagu/service"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

// Handler exposes HTTP endpoints for Daftar Lagu and their song items.
type Handler struct {
	service *service.Service
}

// New constructs a daftarlagu Handler backed by svc.
func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// Register mounts /daftar-lagu routes onto api (/api).
func (h *Handler) Register(
	api fiber.Router,
	authMW fiber.Handler,
	requireAuth fiber.Handler,
	requireTenant fiber.Handler,
	requireRead fiber.Handler,
	requireWrite fiber.Handler,
) {
	daftarLagu := api.Group("/daftar-lagu", authMW, requireAuth, requireTenant)

	daftarLagu.Post("/search", requireRead, h.Search)
	daftarLagu.Get("/:id", requireRead, h.Get)
	daftarLagu.Post("/", requireWrite, h.Create)
	daftarLagu.Patch("/:id", requireWrite, h.Update)
	daftarLagu.Delete("/:id", requireWrite, h.Delete)

	daftarLagu.Post("/:id/items", requireWrite, h.CreateItem)
	daftarLagu.Patch("/:id/items/:itemId", requireWrite, h.UpdateItem)
	daftarLagu.Delete("/:id/items/:itemId", requireWrite, h.DeleteItem)
}

// Search searches non-deleted Daftar Lagu in the active parish.
//
//	@Summary		Search daftar lagu
//	@Description	Searches non-deleted parish-wide and organization-owned Daftar Lagu with cursor pagination.
//	@ID				searchDaftarLagu
//	@Tags			DaftarLagu
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.SearchDaftarLaguRequest	false	"Search query, filters, and cursor"
//	@Success		200		{object}	httpx.Envelope[[]domain.DaftarLaguResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/daftar-lagu/search [post]
func (h *Handler) Search(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.SearchDaftarLaguRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorT, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.Search(c.Context(), p, req, cursorT, cursorID, limit)
	if err != nil {
		return err
	}
	var nextCursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nextCursor = httpx.EncodeCursor(last.CreatedAt.UTC(), last.ID.String())
	}
	return httpx.List(c, items, httpx.Meta{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	})
}

// Get returns a single Daftar Lagu with ordered song items.
//
//	@Summary		Get daftar lagu detail
//	@Description	Returns a Daftar Lagu with its ordered song items (sorted by urutan ASC, createdAt ASC).
//	@ID				getDaftarLagu
//	@Tags			DaftarLagu
//	@Produce		json
//	@Param			id	path		string	true	"Daftar Lagu ID (UUID)"
//	@Success		200	{object}	httpx.Envelope[domain.DaftarLaguDetailResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/daftar-lagu/{id} [get]
func (h *Handler) Get(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	res, err := h.service.Get(c.Context(), p, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// Create creates a new parish-wide or organization-owned Daftar Lagu.
//
//	@Summary		Create daftar lagu
//	@Description	Creates a parish-wide daftar lagu (requires tenant:paroki-admin, liturgi:admin, or kor/organis bidang leader) or organization-owned daftar lagu (requires active org:admin).
//	@ID				createDaftarLagu
//	@Tags			DaftarLagu
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.CreateDaftarLaguRequest	true	"Daftar Lagu details"
//	@Success		201		{object}	httpx.Envelope[domain.DaftarLaguResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/daftar-lagu [post]
func (h *Handler) Create(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.CreateDaftarLaguRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.Create(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// Update updates a Daftar Lagu's title or description.
//
//	@Summary		Update daftar lagu
//	@Description	Updates a Daftar Lagu's metadata (requires canManage).
//	@ID				updateDaftarLagu
//	@Tags			DaftarLagu
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string							true	"Daftar Lagu ID (UUID)"
//	@Param			request	body		domain.UpdateDaftarLaguRequest	true	"Daftar Lagu update fields"
//	@Success		200		{object}	httpx.Envelope[domain.DaftarLaguResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/daftar-lagu/{id} [patch]
func (h *Handler) Update(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req domain.UpdateDaftarLaguRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.Update(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// Delete soft-deletes a Daftar Lagu.
//
//	@Summary		Delete daftar lagu
//	@Description	Soft-deletes a Daftar Lagu (requires canManage).
//	@ID				deleteDaftarLagu
//	@Tags			DaftarLagu
//	@Produce		json
//	@Param			id	path	string	true	"Daftar Lagu ID (UUID)"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/daftar-lagu/{id} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.service.Delete(c.Context(), p, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// CreateItem adds a song entry to a Daftar Lagu.
//
//	@Summary		Add daftar lagu item
//	@Description	Adds a song entry to a Daftar Lagu, auto-filling metadata from cantusId when provided.
//	@ID				createDaftarLaguItem
//	@Tags			DaftarLagu
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string								true	"Daftar Lagu ID (UUID)"
//	@Param			request	body		domain.CreateDaftarLaguItemRequest	true	"Daftar Lagu song item"
//	@Success		201		{object}	httpx.Envelope[domain.DaftarLaguItemResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/daftar-lagu/{id}/items [post]
func (h *Handler) CreateItem(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req domain.CreateDaftarLaguItemRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateItem(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateItem updates a song entry in a Daftar Lagu.
//
//	@Summary		Update daftar lagu item
//	@Description	Updates a song entry in a Daftar Lagu (requires canManage).
//	@ID				updateDaftarLaguItem
//	@Tags			DaftarLagu
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string								true	"Daftar Lagu ID (UUID)"
//	@Param			itemId	path		string								true	"Daftar Lagu Item ID (UUID)"
//	@Param			request	body		domain.UpdateDaftarLaguItemRequest	true	"Daftar Lagu song item update fields"
//	@Success		200		{object}	httpx.Envelope[domain.DaftarLaguItemResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/daftar-lagu/{id}/items/{itemId} [patch]
func (h *Handler) UpdateItem(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	itemID, err := parseUUIDParam(c, "itemId")
	if err != nil {
		return err
	}
	var req domain.UpdateDaftarLaguItemRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateItem(c.Context(), p, id, itemID, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteItem removes a song entry from a Daftar Lagu.
//
//	@Summary		Delete daftar lagu item
//	@Description	Removes a song entry from a Daftar Lagu (requires canManage).
//	@ID				deleteDaftarLaguItem
//	@Tags			DaftarLagu
//	@Produce		json
//	@Param			id		path	string	true	"Daftar Lagu ID (UUID)"
//	@Param			itemId	path	string	true	"Daftar Lagu Item ID (UUID)"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/daftar-lagu/{id}/items/{itemId} [delete]
func (h *Handler) DeleteItem(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	itemID, err := parseUUIDParam(c, "itemId")
	if err != nil {
		return err
	}
	if err := h.service.DeleteItem(c.Context(), p, id, itemID); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

func parseUUIDParam(c fiber.Ctx, name string) (uuid.UUID, error) {
	raw := c.Params(name)
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, httpx.BadRequest("Invalid UUID path parameter.")
	}
	return id, nil
}

func decodeStrictJSON(c fiber.Ctx, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(c.Body()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if err == io.EOF {
			return httpx.BadRequest("Request body is required.")
		}
		return httpx.BadRequest("Malformed JSON request body.")
	}
	if dec.More() {
		return httpx.BadRequest("Unexpected trailing JSON data.")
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
	t := cur.CreatedAt.Local()
	return &t, &id, limit, nil
}
