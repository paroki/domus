package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/tenant/domain"
)

// SearchTenants searches non-deleted tenants with cursor pagination.
//
//	@Summary		Search tenants
//	@Description	Search active and suspended tenant workspaces with optional query, filters, and cursor pagination
//	@ID				searchTenants
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.SearchTenantsRequest	false	"Search request"
//	@Success		200		{object}	httpx.Envelope[[]domain.TenantResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/tenants/search [post]
func (h *Handler) SearchTenants(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.SearchTenantsRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorCreatedAt, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchTenants(c.Context(), p, req, cursorCreatedAt, cursorID, limit)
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

// GetCurrentTenant returns the active parish or diocese tenant for the authenticated principal.
//
//	@Summary		Get current tenant
//	@Description	Return the active paroki or keuskupan tenant workspace for the authenticated principal
//	@ID				getCurrentTenant
//	@Tags			Tenant
//	@Produce		json
//	@Success		200	{object}	httpx.Envelope[domain.TenantResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/current [get]
func (h *Handler) GetCurrentTenant(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	res, err := h.service.GetCurrentTenant(c.Context(), p)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// UpdateCurrentTenant updates the active parish or diocese tenant.
//
//	@Summary		Update current tenant
//	@Description	Update operational profile fields for the active paroki or keuskupan tenant
//	@ID				updateCurrentTenant
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.UpdateTenantRequest	true	"Tenant payload"
//	@Success		200		{object}	httpx.Envelope[domain.TenantResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/current [patch]
func (h *Handler) UpdateCurrentTenant(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.UpdateTenantRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateCurrentTenant(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// GetTenant returns a single non-deleted Tenant by ID.
//
//	@Summary		Get tenant
//	@Description	Get a single tenant workspace by ID
//	@ID				getTenant
//	@Tags			Tenant
//	@Produce		json
//	@Param			id	path		string	true	"Tenant ID"
//	@Success		200	{object}	httpx.Envelope[domain.TenantResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/tenants/{id} [get]
func (h *Handler) GetTenant(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid tenant id.")
	}
	res, err := h.service.GetTenant(c.Context(), p, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// CreateTenant creates or reactivates a keuskupan or paroki Tenant workspace.
//
//	@Summary		Create tenant
//	@Description	Onboard a new keuskupan or paroki tenant workspace (or reactivate a soft-deleted one)
//	@ID				createTenant
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.CreateTenantRequest	true	"Tenant payload"
//	@Success		201		{object}	httpx.Envelope[domain.TenantResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/tenants [post]
func (h *Handler) CreateTenant(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.CreateTenantRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.CreateTenant(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateTenant updates a Tenant workspace's operational profile or status.
//
//	@Summary		Update tenant
//	@Description	Update a tenant workspace's operational profile or status
//	@ID				updateTenant
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Tenant ID"
//	@Param			body	body		domain.UpdateTenantRequest	true	"Tenant payload"
//	@Success		200		{object}	httpx.Envelope[domain.TenantResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/tenants/{id} [patch]
func (h *Handler) UpdateTenant(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid tenant id.")
	}
	var req domain.UpdateTenantRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateTenant(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteTenant soft-deletes a Tenant workspace.
//
//	@Summary		Delete tenant
//	@Description	Soft-delete a tenant workspace when no child tenants or domain records depend on it
//	@ID				deleteTenant
//	@Tags			Tenant
//	@Produce		json
//	@Param			id	path	string	true	"Tenant ID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/tenants/{id} [delete]
func (h *Handler) DeleteTenant(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid tenant id.")
	}
	if err := h.service.DeleteTenant(c.Context(), p, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// SearchTenantMembers searches members of a Tenant.
//
//	@Summary		Search tenant members
//	@Description	Search members of a tenant workspace with optional filters and cursor pagination
//	@ID				searchTenantMembers
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string								true	"Tenant ID"
//	@Param			body	body		domain.SearchTenantMembersRequest	false	"Search request"
//	@Success		200		{object}	httpx.Envelope[[]domain.TenantMemberResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/tenants/{id}/members/search [post]
func (h *Handler) SearchTenantMembers(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	tenantID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid tenant id.")
	}
	var req domain.SearchTenantMembersRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorCreatedAt, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchTenantMembers(c.Context(), p, tenantID, req, cursorCreatedAt, cursorID, limit)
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

// AddTenantMember adds an existing or invited user to a Tenant.
//
//	@Summary		Add tenant member
//	@Description	Add an existing or invited user to a tenant workspace and sync Casbin roles
//	@ID				addTenantMember
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string							true	"Tenant ID"
//	@Param			body	body		domain.AddTenantMemberRequest	true	"Member payload"
//	@Success		201		{object}	httpx.Envelope[domain.TenantMemberResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/tenants/{id}/members [post]
func (h *Handler) AddTenantMember(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	tenantID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid tenant id.")
	}
	var req domain.AddTenantMemberRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.AddTenantMember(c.Context(), p, tenantID, req)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// UpdateTenantMember updates a tenant member's role or specialist flags.
//
//	@Summary		Update tenant member
//	@Description	Update a tenant member's role or specialist admin flags and sync Casbin roles
//	@ID				updateTenantMember
//	@Tags			Tenant
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string								true	"Tenant ID"
//	@Param			userId	path		string								true	"User ID"
//	@Param			body	body		domain.UpdateTenantMemberRequest	true	"Update payload"
//	@Success		200		{object}	httpx.Envelope[domain.TenantMemberResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/tenants/{id}/members/{userId} [patch]
func (h *Handler) UpdateTenantMember(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	tenantID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid tenant id.")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return httpx.BadRequest("Invalid user id.")
	}
	var req domain.UpdateTenantMemberRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpdateTenantMember(c.Context(), p, tenantID, userID, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// RemoveTenantMember removes a member from a Tenant.
//
//	@Summary		Remove tenant member
//	@Description	Remove a member from a tenant workspace and revoke Casbin roles
//	@ID				removeTenantMember
//	@Tags			Tenant
//	@Produce		json
//	@Param			id		path	string	true	"Tenant ID"
//	@Param			userId	path	string	true	"User ID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Security		BearerAuth
//	@Router			/tenant/tenants/{id}/members/{userId} [delete]
func (h *Handler) RemoveTenantMember(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	tenantID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid tenant id.")
	}
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return httpx.BadRequest("Invalid user id.")
	}
	if err := h.service.RemoveTenantMember(c.Context(), p, tenantID, userID); err != nil {
		return err
	}
	return httpx.NoContent(c)
}
