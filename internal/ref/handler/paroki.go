package handler

import (
	"io"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/ref/domain"
)

// SearchParoki searches non-deleted paroki.
//
//	@Summary		Search paroki
//	@Description	Searches paroki with optional query, keuskupan/active/memberOnly filters, and cursor pagination.
//	@ID				searchParoki
//	@Tags			Ref
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.SearchParokiRequest	false	"Search parameters"
//	@Success		200		{object}	httpx.Envelope[[]domain.ParokiResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Router			/ref/paroki/search [post]
func (h *Handler) SearchParoki(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.SearchParokiRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorT, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchParoki(c.Context(), p, req, cursorT, cursorID, limit)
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

// GetParoki fetches a single Paroki by ID.
//
//	@Summary		Get paroki
//	@Description	Returns a single non-deleted paroki by ID.
//	@ID				getParoki
//	@Tags			Ref
//	@Produce		json
//	@Param			id	path		string	true	"Paroki UUID"
//	@Success		200	{object}	httpx.Envelope[domain.ParokiResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/ref/paroki/{id} [get]
func (h *Handler) GetParoki(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid paroki ID.")
	}
	res, err := h.service.GetParoki(c.Context(), id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// CreateParoki creates a new Paroki.
//
//	@Summary		Create paroki
//	@Description	Creates a paroki or reactivates a soft-deleted paroki with the same kode.
//	@ID				createParoki
//	@Tags			Ref
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.CreateParokiRequest	true	"Paroki creation payload"
//	@Success		201		{object}	httpx.Envelope[domain.ParokiResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/ref/paroki [post]
func (h *Handler) CreateParoki(c fiber.Ctx) error {
	p, ok := authx.FromContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.CreateParokiRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateParoki(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateParoki updates a Paroki.
//
//	@Summary		Update paroki
//	@Description	Updates paroki fields (super-admin) or profile fields (paroki-admin).
//	@ID				updateParoki
//	@Tags			Ref
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Paroki UUID"
//	@Param			body	body		domain.UpdateParokiRequest	true	"Paroki update payload"
//	@Success		200		{object}	httpx.Envelope[domain.ParokiResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/ref/paroki/{id} [patch]
func (h *Handler) UpdateParoki(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid paroki ID.")
	}
	var req domain.UpdateParokiRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateParoki(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteParoki soft-deletes a Paroki if it has no non-deleted master-data children.
//
//	@Summary		Delete paroki
//	@Description	Soft-deletes a paroki when no wilayah, lingkungan, lookups, or periods reference it.
//	@ID				deleteParoki
//	@Tags			Ref
//	@Param			id	path	string	true	"Paroki UUID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Router			/ref/paroki/{id} [delete]
func (h *Handler) DeleteParoki(c fiber.Ctx) error {
	p, ok := authx.FromContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid paroki ID.")
	}
	if err := h.service.DeleteParoki(c.Context(), p, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// UploadParokiMedia uploads a parish logo or cover image to S3 object storage.
//
//	@Summary		Upload parish logo or cover
//	@Description	Uploads a JPEG, PNG, or WebP image for a parish's logo or cover to S3 and returns the resolved S3 key and URLs.
//	@ID				uploadParokiMedia
//	@Tags			Ref
//	@Accept			mpfd
//	@Produce		json
//	@Param			id		path		string	true	"Paroki UUID"
//	@Param			kind	formData	string	true	"Media kind (logo or cover)"
//	@Param			file	formData	file	true	"Image file (JPEG, PNG, WebP; max 10 MiB)"
//	@Success		201		{object}	httpx.Envelope[domain.UploadParokiMediaResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/ref/paroki/{id}/media/upload [post]
func (h *Handler) UploadParokiMedia(c fiber.Ctx) error {
	p, ok := authx.FromContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid paroki ID.")
	}
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return domain.ValidationError("file", "REQUIRED", "File is required.")
	}
	if fh.Size > domain.MaxParokiMediaBytes {
		return domain.ValidationError("file", "FILE_TOO_LARGE", "File exceeds 10 MiB maximum size.")
	}
	f, err := fh.Open()
	if err != nil {
		return httpx.BadRequest("Failed to read uploaded file.")
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, domain.MaxParokiMediaBytes+1))
	if err != nil {
		return httpx.BadRequest("Failed to read uploaded file.")
	}
	if len(data) == 0 {
		return domain.ValidationError("file", "REQUIRED", "File is required.")
	}
	if len(data) > domain.MaxParokiMediaBytes {
		return domain.ValidationError("file", "FILE_TOO_LARGE", "File exceeds 10 MiB maximum size.")
	}

	kind := c.FormValue("kind")
	if kind == "" {
		kind = c.Query("kind")
	}
	res, err := h.service.UploadParokiMedia(c.Context(), p, id, kind, data)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}
