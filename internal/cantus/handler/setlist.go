package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

// SearchSetlists searches non-deleted setlists in the active parish.
//
//	@Summary		Search cantus setlists
//	@Description	Searches non-deleted parish-wide and organization-owned setlists with cursor pagination.
//	@ID				searchCantusSetlists
//	@Tags			Cantus Setlists
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.SearchCantusSetlistRequest	false	"Search query, filters, and cursor"
//	@Success		200		{object}	httpx.Envelope[[]domain.CantusSetlistResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists/search [post]
func (h *Handler) SearchSetlists(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.SearchCantusSetlistRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	hash := computeSetlistSearchHash(req.Q, req.Filter)
	cursorT, cursorID, limit, err := parseSearchCursorAndLimit(req.Cursor, req.Limit, hash)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchSetlists(c.Context(), p, req, cursorT, cursorID, limit)
	if err != nil {
		return err
	}
	var nextCursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nextCursor = encodeSearchCursor(last.CreatedAt.UTC(), last.ID.String(), hash)
	}
	return httpx.List(c, items, httpx.Meta{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	})
}

// GetSetlist returns a single setlist with ordered items and batch-hydrated catalog lirik/media/meta.
//
//	@Summary		Get cantus setlist detail
//	@Description	Returns a setlist with ordered items and batch-hydrated catalog lirik, media, and meta.
//	@ID				getCantusSetlist
//	@Tags			Cantus Setlists
//	@Produce		json
//	@Param			id	path		string	true	"Setlist ID (UUID)"
//	@Success		200	{object}	httpx.Envelope[domain.CantusSetlistDetailResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists/{id} [get]
func (h *Handler) GetSetlist(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	res, err := h.service.GetSetlist(c.Context(), p, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// CreateSetlist creates a new parish-wide or organization-owned setlist.
//
//	@Summary		Create cantus setlist
//	@Description	Creates a parish-wide setlist (requires tenant:paroki-admin, liturgi:admin, or kor/organis bidang leader) or org-owned setlist (requires active org:admin).
//	@ID				createCantusSetlist
//	@Tags			Cantus Setlists
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.CreateCantusSetlistRequest	true	"Setlist details"
//	@Success		201		{object}	httpx.Envelope[domain.CantusSetlistResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists [post]
func (h *Handler) CreateSetlist(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.CreateCantusSetlistRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateSetlist(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateSetlist updates a setlist's title or description.
//
//	@Summary		Update cantus setlist
//	@Description	Updates a setlist's metadata (requires canManage).
//	@ID				updateCantusSetlist
//	@Tags			Cantus Setlists
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string								true	"Setlist ID (UUID)"
//	@Param			request	body		domain.UpdateCantusSetlistRequest	true	"Setlist update fields"
//	@Success		200		{object}	httpx.Envelope[domain.CantusSetlistResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists/{id} [patch]
func (h *Handler) UpdateSetlist(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req domain.UpdateCantusSetlistRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateSetlist(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteSetlist soft-deletes a setlist.
//
//	@Summary		Delete cantus setlist
//	@Description	Soft-deletes a setlist if not referenced by an active scheduled event (requires canManage).
//	@ID				deleteCantusSetlist
//	@Tags			Cantus Setlists
//	@Produce		json
//	@Param			id	path	string	true	"Setlist ID (UUID)"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists/{id} [delete]
func (h *Handler) DeleteSetlist(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	if err := h.service.DeleteSetlist(c.Context(), p, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// CloneSetlist clones an existing setlist and its items into a destination scope.
//
//	@Summary		Clone cantus setlist
//	@Description	Clones a setlist and its items into parish-wide or org-owned destination scope.
//	@ID				cloneCantusSetlist
//	@Tags			Cantus Setlists
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string								true	"Source Setlist ID (UUID)"
//	@Param			request	body		domain.CloneCantusSetlistRequest	false	"Clone destination options"
//	@Success		201		{object}	httpx.Envelope[domain.CantusSetlistDetailResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists/{id}/clone [post]
func (h *Handler) CloneSetlist(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req domain.CloneCantusSetlistRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CloneSetlist(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// CreateSetlistItem adds a song entry to a setlist.
//
//	@Summary		Add cantus setlist item
//	@Description	Adds a song entry to a setlist, auto-filling metadata from cantusId when provided.
//	@ID				createCantusSetlistItem
//	@Tags			Cantus Setlists
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string									true	"Setlist ID (UUID)"
//	@Param			request	body		domain.CreateCantusSetlistItemRequest	true	"Setlist song item"
//	@Success		201		{object}	httpx.Envelope[domain.CantusSetlistItemResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists/{id}/items [post]
func (h *Handler) CreateSetlistItem(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req domain.CreateCantusSetlistItemRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateSetlistItem(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateSetlistItem updates a song entry in a setlist.
//
//	@Summary		Update cantus setlist item
//	@Description	Updates a song entry in a setlist (requires canManage).
//	@ID				updateCantusSetlistItem
//	@Tags			Cantus Setlists
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string									true	"Setlist ID (UUID)"
//	@Param			itemId	path		string									true	"Setlist Item ID (UUID)"
//	@Param			request	body		domain.UpdateCantusSetlistItemRequest	true	"Setlist song item update fields"
//	@Success		200		{object}	httpx.Envelope[domain.CantusSetlistItemResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists/{id}/items/{itemId} [patch]
func (h *Handler) UpdateSetlistItem(c fiber.Ctx) error {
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
	var req domain.UpdateCantusSetlistItemRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateSetlistItem(c.Context(), p, id, itemID, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteSetlistItem removes a song entry from a setlist.
//
//	@Summary		Delete cantus setlist item
//	@Description	Removes a song entry from a setlist (requires canManage).
//	@ID				deleteCantusSetlistItem
//	@Tags			Cantus Setlists
//	@Produce		json
//	@Param			id		path	string	true	"Setlist ID (UUID)"
//	@Param			itemId	path	string	true	"Setlist Item ID (UUID)"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists/{id}/items/{itemId} [delete]
func (h *Handler) DeleteSetlistItem(c fiber.Ctx) error {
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
	if err := h.service.DeleteSetlistItem(c.Context(), p, id, itemID); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// ReorderSetlistItems atomically sets item order (urutan = 1..N) for a setlist.
//
//	@Summary		Reorder cantus setlist items
//	@Description	Atomically reorders all items in a setlist given a complete duplicate-free permutation of item IDs.
//	@ID				reorderCantusSetlistItems
//	@Tags			Cantus Setlists
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string									true	"Setlist ID (UUID)"
//	@Param			request	body		domain.ReorderCantusSetlistItemsRequest	true	"Ordered item IDs"
//	@Success		200		{object}	httpx.Envelope[[]domain.CantusSetlistItemResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/cantus/setlists/{id}/items/reorder [post]
func (h *Handler) ReorderSetlistItems(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return err
	}
	var req domain.ReorderCantusSetlistItemsRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.ReorderSetlistItems(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

func parseUUIDParam(c fiber.Ctx, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(name))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, httpx.BadRequest("Invalid UUID path parameter.")
	}
	return id, nil
}

func computeSetlistSearchHash(q string, filter *domain.CantusSetlistSearchFilter) string {
	var f domain.CantusSetlistSearchFilter
	if filter != nil {
		f = *filter
	}
	payload, _ := json.Marshal(struct {
		Q      string                           `json:"q"`
		Filter domain.CantusSetlistSearchFilter `json:"filter"`
	}{
		Q:      strings.TrimSpace(q),
		Filter: f,
	})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:8])
}
