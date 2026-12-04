package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/place/domain"
	"github.com/paroki/domus/internal/place/service"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

// Handler exposes HTTP endpoints for parish and organizational places.
type Handler struct {
	service *service.Service
}

// New constructs a place Handler backed by svc.
func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// Register mounts /places routes onto api (/api).
func (h *Handler) Register(
	api fiber.Router,
	authMW fiber.Handler,
	requireAuth fiber.Handler,
	requireTenant fiber.Handler,
	requirePlaceRead fiber.Handler,
) {
	places := api.Group("/places", authMW, requireAuth, requireTenant)
	places.Post("/search", requirePlaceRead, h.SearchPlaces)
	places.Post("/resolve-map-url", h.ResolveMapURL)
	places.Get("/:id", requirePlaceRead, h.GetPlace)
	places.Post("", h.CreatePlace)
	places.Patch("/:id", h.UpdatePlace)
	places.Delete("/:id", h.DeletePlace)
}

// SearchPlaces searches visible places in the active parish.
//
//	@Summary		Search places
//	@Description	Searches visible places (public places and private places for caller's organizations) with filters and -createdAt cursor pagination.
//	@ID				searchPlaces
//	@Tags			Place
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.SearchPlacesRequest	false	"Search parameters"
//	@Success		200		{object}	httpx.Envelope[[]domain.PlaceResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Router			/places/search [post]
func (h *Handler) SearchPlaces(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.SearchPlacesRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorT, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchPlaces(c.Context(), p, req, cursorT, cursorID, limit)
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

// GetPlace fetches a single Place in the active parish by ID.
//
//	@Summary		Get place
//	@Description	Returns a single non-deleted place in the active parish if visible to the caller.
//	@ID				getPlace
//	@Tags			Place
//	@Produce		json
//	@Param			id	path		string	true	"Place UUID"
//	@Success		200	{object}	httpx.Envelope[domain.PlaceResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/places/{id} [get]
func (h *Handler) GetPlace(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid place ID.")
	}
	res, err := h.service.GetPlace(c.Context(), p, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// CreatePlace creates a new Place owned by an organization or the active parish.
//
//	@Summary		Create place
//	@Description	Creates a parish-wide place (requires tenant:paroki-admin) or organization-owned place (requires org:admin).
//	@ID				createPlace
//	@Tags			Place
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.CreatePlaceRequest	true	"Place creation payload"
//	@Success		201		{object}	httpx.Envelope[domain.PlaceResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/places [post]
func (h *Handler) CreatePlace(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.CreatePlaceRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreatePlace(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdatePlace updates an existing Place in the active parish.
//
//	@Summary		Update place
//	@Description	Updates an existing place (requires tenant:paroki-admin for parish-wide or org:admin for org-owned).
//	@ID				updatePlace
//	@Tags			Place
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Place UUID"
//	@Param			body	body		domain.UpdatePlaceRequest	true	"Place update payload"
//	@Success		200		{object}	httpx.Envelope[domain.PlaceResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/places/{id} [patch]
func (h *Handler) UpdatePlace(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid place ID.")
	}
	var req domain.UpdatePlaceRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdatePlace(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeletePlace soft-deletes a Place in the active parish.
//
//	@Summary		Delete place
//	@Description	Unconditionally soft-deletes a place (requires tenant:paroki-admin for parish-wide or org:admin for org-owned).
//	@ID				deletePlace
//	@Tags			Place
//	@Param			id	path	string	true	"Place UUID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/places/{id} [delete]
func (h *Handler) DeletePlace(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid place ID.")
	}
	if err := h.service.DeletePlace(c.Context(), p, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// ResolveMapURL resolves a Google Maps URL and extracts coordinates.
//
//	@Summary		Resolve Google Maps URL
//	@Description	Safely resolves allowlisted Google Maps URLs via HEAD redirects and extracts latitude/longitude coordinates.
//	@ID				resolvePlaceMapUrl
//	@Tags			Place
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.ResolveMapURLRequest	true	"Map URL resolution payload"
//	@Success		200		{object}	httpx.Envelope[domain.ResolveMapURLResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Failure		502		{object}	httpx.Envelope[any]
//	@Router			/places/resolve-map-url [post]
func (h *Handler) ResolveMapURL(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.ResolveMapURLRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.ResolveMapURL(c.Context(), p, req.URL)
	if err != nil {
		if errors.Is(err, domain.ErrMapResolveFailed) {
			return c.Status(fiber.StatusBadGateway).JSON(httpx.Envelope[any]{
				Error: &httpx.ErrorPayload{
					Code:      "PLACE_MAP_RESOLVE_FAILED",
					Message:   err.Error(),
					RequestID: requestid.FromContext(c),
				},
			})
		}
		return err
	}
	return httpx.OK(c, res)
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
		return nil, nil, 0, httpx.ValidationError(httpx.FieldError{
			Field:   "limit",
			Code:    "RANGE",
			Message: "limit must be between 1 and 100",
		})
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
	return &cur.CreatedAt, &id, limit, nil
}
