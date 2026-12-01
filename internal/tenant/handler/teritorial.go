package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/tenant/domain"
)

// SearchWilayah searches non-deleted wilayah in the active paroki.
//
//	@Summary		Search wilayah
//	@Description	Search wilayah and stasi within the active paroki with cursor pagination
//	@ID				tenantSearchWilayah
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.TenantSearchWilayahRequest	false	"Search request"
//	@Success		200		{object}	httpx.Envelope[[]domain.TenantWilayahResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/wilayah/search [post]
func (h *Handler) SearchWilayah(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	var req domain.TenantSearchWilayahRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorCreatedAt, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchWilayah(c.Context(), p.ParokiID, req, cursorCreatedAt, cursorID, limit)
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

// GetWilayah returns a single non-deleted Wilayah in the active paroki.
//
//	@Summary		Get wilayah
//	@Description	Get a single wilayah or stasi by ID within the active paroki
//	@ID				tenantGetWilayah
//	@Tags			Tenant
//	@Produce		json
//	@Param			id	path		string	true	"Wilayah ID"
//	@Success		200	{object}	httpx.Envelope[domain.TenantWilayahResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/wilayah/{id} [get]
func (h *Handler) GetWilayah(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid wilayah id.")
	}
	res, err := h.service.GetWilayah(c.Context(), p.ParokiID, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// CreateWilayah creates a new Wilayah or Stasi in the active paroki.
//
//	@Summary		Create wilayah
//	@Description	Create a new wilayah or stasi within the active paroki
//	@ID				tenantCreateWilayah
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.TenantCreateWilayahRequest	true	"Wilayah payload"
//	@Success		201		{object}	httpx.Envelope[domain.TenantWilayahResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/wilayah [post]
func (h *Handler) CreateWilayah(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	allowed, err := h.service.CanManageParokiTerritory(c.Context(), p, p.ParokiID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrTenantForbidden
	}
	var req domain.TenantCreateWilayahRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateWilayah(c.Context(), p.ParokiID, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateWilayah updates an existing Wilayah or Stasi in the active paroki.
//
//	@Summary		Update wilayah
//	@Description	Update a wilayah or stasi within the active paroki
//	@ID				tenantUpdateWilayah
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Wilayah ID"
//	@Param			body	body		domain.TenantUpdateWilayahRequest	true	"Wilayah payload"
//	@Success		200		{object}	httpx.Envelope[domain.TenantWilayahResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/wilayah/{id} [patch]
func (h *Handler) UpdateWilayah(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	allowed, err := h.service.CanManageParokiTerritory(c.Context(), p, p.ParokiID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrTenantForbidden
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid wilayah id.")
	}
	var req domain.TenantUpdateWilayahRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateWilayah(c.Context(), p.ParokiID, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteWilayah soft-deletes a Wilayah in the active paroki.
//
//	@Summary		Delete wilayah
//	@Description	Soft-delete a wilayah within the active paroki when no lingkungan or domain records depend on it
//	@ID				tenantDeleteWilayah
//	@Tags			Tenant
//	@Produce		json
//	@Param			id	path	string	true	"Wilayah ID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/wilayah/{id} [delete]
func (h *Handler) DeleteWilayah(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	allowed, err := h.service.CanManageParokiTerritory(c.Context(), p, p.ParokiID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrTenantForbidden
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid wilayah id.")
	}
	if err := h.service.DeleteWilayah(c.Context(), p.ParokiID, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// SearchLingkungan searches non-deleted lingkungan in the active paroki.
//
//	@Summary		Search lingkungan
//	@Description	Search lingkungan within the active paroki with cursor pagination
//	@ID				tenantSearchLingkungan
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.TenantSearchLingkunganRequest	false	"Search request"
//	@Success		200		{object}	httpx.Envelope[[]domain.TenantLingkunganResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/lingkungan/search [post]
func (h *Handler) SearchLingkungan(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	var req domain.TenantSearchLingkunganRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorCreatedAt, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchLingkungan(c.Context(), p.ParokiID, req, cursorCreatedAt, cursorID, limit)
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

// GetLingkungan returns a single non-deleted Lingkungan in the active paroki.
//
//	@Summary		Get lingkungan
//	@Description	Get a single lingkungan by ID within the active paroki
//	@ID				tenantGetLingkungan
//	@Tags			Tenant
//	@Produce		json
//	@Param			id	path		string	true	"Lingkungan ID"
//	@Success		200	{object}	httpx.Envelope[domain.TenantLingkunganResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/lingkungan/{id} [get]
func (h *Handler) GetLingkungan(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid lingkungan id.")
	}
	res, err := h.service.GetLingkungan(c.Context(), p.ParokiID, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// CreateLingkungan creates a new Lingkungan in the active paroki.
//
//	@Summary		Create lingkungan
//	@Description	Create a new lingkungan within the active paroki
//	@ID				tenantCreateLingkungan
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.TenantCreateLingkunganRequest	true	"Lingkungan payload"
//	@Success		201		{object}	httpx.Envelope[domain.TenantLingkunganResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/lingkungan [post]
func (h *Handler) CreateLingkungan(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	allowed, err := h.service.CanManageParokiTerritory(c.Context(), p, p.ParokiID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrTenantForbidden
	}
	var req domain.TenantCreateLingkunganRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateLingkungan(c.Context(), p.ParokiID, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateLingkungan updates an existing Lingkungan in the active paroki.
//
//	@Summary		Update lingkungan
//	@Description	Update a lingkungan within the active paroki
//	@ID				tenantUpdateLingkungan
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string							true	"Lingkungan ID"
//	@Param			body	body		domain.TenantUpdateLingkunganRequest	true	"Lingkungan payload"
//	@Success		200		{object}	httpx.Envelope[domain.TenantLingkunganResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/lingkungan/{id} [patch]
func (h *Handler) UpdateLingkungan(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	allowed, err := h.service.CanManageParokiTerritory(c.Context(), p, p.ParokiID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrTenantForbidden
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid lingkungan id.")
	}
	var req domain.TenantUpdateLingkunganRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateLingkungan(c.Context(), p.ParokiID, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteLingkungan soft-deletes a Lingkungan in the active paroki.
//
//	@Summary		Delete lingkungan
//	@Description	Soft-delete a lingkungan within the active paroki when no domain records depend on it
//	@ID				tenantDeleteLingkungan
//	@Tags			Tenant
//	@Produce		json
//	@Param			id	path	string	true	"Lingkungan ID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/lingkungan/{id} [delete]
func (h *Handler) DeleteLingkungan(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	allowed, err := h.service.CanManageParokiTerritory(c.Context(), p, p.ParokiID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrTenantForbidden
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid lingkungan id.")
	}
	if err := h.service.DeleteLingkungan(c.Context(), p.ParokiID, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}
