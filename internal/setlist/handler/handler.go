package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/setlist/domain"
	"github.com/paroki/domus/internal/setlist/service"
)

// Handler exposes HTTP endpoints for Master Setlists and their song items.
type Handler struct {
	service *service.Service
}

// New constructs a setlist Handler backed by svc.
func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// Register mounts /setlists routes onto api (/api).
func (h *Handler) Register(
	api fiber.Router,
	authMW fiber.Handler,
	requireAuth fiber.Handler,
	requireTenant fiber.Handler,
	requireRead fiber.Handler,
	requireWrite fiber.Handler,
) {
	setlists := api.Group("/setlists", authMW, requireAuth, requireTenant)

	setlists.Post("/search", requireRead, h.Search)
	setlists.Get("/:id", requireRead, h.Get)
	setlists.Post("/", requireWrite, h.Create)
	setlists.Patch("/:id", requireWrite, h.Update)
	setlists.Delete("/:id", requireWrite, h.Delete)

	setlists.Post("/:id/items", requireWrite, h.CreateItem)
	setlists.Patch("/:id/items/:itemId", requireWrite, h.UpdateItem)
	setlists.Delete("/:id/items/:itemId", requireWrite, h.DeleteItem)
}

// Search searches non-deleted Master Setlists in the active parish.
//
//	@Summary		Search setlists
//	@Description	Searches non-deleted parish-wide and organization-owned Master Setlists with cursor pagination.
//	@ID				searchSetlists
//	@Tags			Setlists
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.SearchSetlistsRequest	false	"Search query, filters, and cursor"
//	@Success		200		{object}	httpx.Envelope[[]domain.SetlistResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/setlists/search [post]
func (h *Handler) Search(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.SearchSetlistsRequest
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

// Get returns a single Master Setlist with ordered song items.
//
//	@Summary		Get setlist detail
//	@Description	Returns a Master Setlist with its ordered song items (sorted by urutan ASC, createdAt ASC).
//	@ID				getSetlist
//	@Tags			Setlists
//	@Produce		json
//	@Param			id	path		string	true	"Setlist ID (UUID)"
//	@Success		200	{object}	httpx.Envelope[domain.SetlistDetailResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/setlists/{id} [get]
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

// Create creates a new parish-wide or organization-owned Master Setlist.
//
//	@Summary		Create setlist
//	@Description	Creates a parish-wide setlist (requires tenant:paroki-admin, liturgi:admin, or kor/organis bidang leader) or organization-owned setlist (requires active org:admin).
//	@ID				createSetlist
//	@Tags			Setlists
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.CreateSetlistRequest	true	"Setlist details"
//	@Success		201		{object}	httpx.Envelope[domain.SetlistResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/setlists [post]
func (h *Handler) Create(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.CreateSetlistRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.Create(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// Update updates a Master Setlist's title or description.
//
//	@Summary		Update setlist
//	@Description	Updates a Master Setlist's metadata (requires canManage).
//	@ID				updateSetlist
//	@Tags			Setlists
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Setlist ID (UUID)"
//	@Param			request	body		domain.UpdateSetlistRequest	true	"Setlist update fields"
//	@Success		200		{object}	httpx.Envelope[domain.SetlistResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/setlists/{id} [patch]
func (h *Handler) Update(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req domain.UpdateSetlistRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.Update(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// Delete soft-deletes a Master Setlist.
//
//	@Summary		Delete setlist
//	@Description	Soft-deletes a Master Setlist (requires canManage).
//	@ID				deleteSetlist
//	@Tags			Setlists
//	@Produce		json
//	@Param			id	path	string	true	"Setlist ID (UUID)"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/setlists/{id} [delete]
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

// CreateItem adds a song entry to a Master Setlist.
//
//	@Summary		Add setlist item
//	@Description	Adds a song entry to a Master Setlist, auto-filling metadata from cantusId when provided.
//	@ID				createSetlistItem
//	@Tags			Setlists
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string							true	"Setlist ID (UUID)"
//	@Param			request	body		domain.CreateSetlistItemRequest	true	"Setlist song item"
//	@Success		201		{object}	httpx.Envelope[domain.SetlistItemResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/setlists/{id}/items [post]
func (h *Handler) CreateItem(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req domain.CreateSetlistItemRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateItem(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateItem updates a song entry in a Master Setlist.
//
//	@Summary		Update setlist item
//	@Description	Updates a song entry in a Master Setlist (requires canManage).
//	@ID				updateSetlistItem
//	@Tags			Setlists
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string							true	"Setlist ID (UUID)"
//	@Param			itemId	path		string							true	"Setlist Item ID (UUID)"
//	@Param			request	body		domain.UpdateSetlistItemRequest	true	"Setlist song item update fields"
//	@Success		200		{object}	httpx.Envelope[domain.SetlistItemResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/setlists/{id}/items/{itemId} [patch]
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
	var req domain.UpdateSetlistItemRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateItem(c.Context(), p, id, itemID, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteItem removes a song entry from a Master Setlist.
//
//	@Summary		Delete setlist item
//	@Description	Removes a song entry from a Master Setlist (requires canManage).
//	@ID				deleteSetlistItem
//	@Tags			Setlists
//	@Produce		json
//	@Param			id		path	string	true	"Setlist ID (UUID)"
//	@Param			itemId	path	string	true	"Setlist Item ID (UUID)"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/setlists/{id}/items/{itemId} [delete]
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
