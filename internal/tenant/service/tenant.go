package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/ent/tenantmember"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/tenant/domain"
	"github.com/paroki/domus/internal/tenant/repo"
)

// SearchTenants returns paginated non-deleted tenants hydrated with directory metadata.
func (s *Service) SearchTenants(
	ctx context.Context,
	p authx.Principal,
	req domain.SearchTenantsRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.TenantResponse, bool, error) {
	var scopeType, status string
	var keuskupanID, parokiID *uuid.UUID
	if req.Filter != nil {
		scopeType = req.Filter.ScopeType
		keuskupanID = req.Filter.KeuskupanID
		parokiID = req.Filter.ParokiID
		status = req.Filter.Status
	}
	rows, err := s.repo.SearchTenants(
		ctx,
		strings.TrimSpace(req.Q),
		scopeType,
		keuskupanID,
		parokiID,
		status,
		cursorCreatedAt,
		cursorID,
		limit+1,
	)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]domain.TenantResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, s.hydrateTenant(ctx, p, row))
	}
	return items, hasMore, nil
}

// GetTenant returns a single non-deleted Tenant by ID.
func (s *Service) GetTenant(ctx context.Context, p authx.Principal, id uuid.UUID) (domain.TenantResponse, error) {
	t, err := s.repo.FindTenantByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.TenantResponse{}, domain.ErrTenantNotFound
	}
	if err != nil {
		return domain.TenantResponse{}, err
	}
	return s.hydrateTenant(ctx, p, t), nil
}

// GetTenantByKeuskupanID returns a non-deleted keuskupan-scoped Tenant.
func (s *Service) GetTenantByKeuskupanID(ctx context.Context, keuskupanID uuid.UUID) (domain.TenantResponse, error) {
	t, err := s.repo.FindTenantByKeuskupanID(ctx, keuskupanID)
	if ent.IsNotFound(err) {
		return domain.TenantResponse{}, domain.ErrTenantNotFound
	}
	if err != nil {
		return domain.TenantResponse{}, err
	}
	return s.hydrateTenant(ctx, authx.Principal{}, t), nil
}

// GetTenantByParokiID returns a non-deleted paroki-scoped Tenant.
func (s *Service) GetTenantByParokiID(ctx context.Context, parokiID uuid.UUID) (domain.TenantResponse, error) {
	t, err := s.repo.FindTenantByParokiID(ctx, parokiID)
	if ent.IsNotFound(err) {
		return domain.TenantResponse{}, domain.ErrTenantNotFound
	}
	if err != nil {
		return domain.TenantResponse{}, err
	}
	return s.hydrateTenant(ctx, authx.Principal{}, t), nil
}

// GetParokiTimezone returns the paroki tenant's timezone or "Asia/Makassar" fallback.
func (s *Service) GetParokiTimezone(ctx context.Context, parokiID uuid.UUID) (string, error) {
	t, err := s.repo.FindTenantByParokiID(ctx, parokiID)
	if ent.IsNotFound(err) {
		return defaultTimezone, nil
	}
	if err != nil {
		return defaultTimezone, err
	}
	if strings.TrimSpace(t.Timezone) == "" {
		return defaultTimezone, nil
	}
	return t.Timezone, nil
}

// HasActiveTenantForKeuskupan reports whether an active non-deleted keuskupan tenant exists.
func (s *Service) HasActiveTenantForKeuskupan(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	t, err := s.repo.FindTenantByKeuskupanID(ctx, keuskupanID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return t.Status == tenant.StatusActive, nil
}

// HasActiveTenantForParoki reports whether an active non-deleted paroki tenant exists.
func (s *Service) HasActiveTenantForParoki(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	t, err := s.repo.FindTenantByParokiID(ctx, parokiID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return t.Status == tenant.StatusActive, nil
}

// GetCurrentTenant resolves the active parish tenant (if ParokiID set) or diocese tenant (if KeuskupanID set).
func (s *Service) GetCurrentTenant(ctx context.Context, p authx.Principal) (domain.TenantResponse, error) {
	t, err := s.resolveCurrentTenant(ctx, p)
	if err != nil {
		return domain.TenantResponse{}, err
	}
	if t.Status == tenant.StatusSuspended {
		return domain.TenantResponse{}, domain.ErrTenantSuspended
	}
	return s.hydrateTenant(ctx, p, t), nil
}

// UpdateCurrentTenant updates the active parish or diocese tenant.
func (s *Service) UpdateCurrentTenant(ctx context.Context, p authx.Principal, req domain.UpdateTenantRequest) (domain.TenantResponse, error) {
	t, err := s.resolveCurrentTenant(ctx, p)
	if err != nil {
		return domain.TenantResponse{}, err
	}
	return s.UpdateTenant(ctx, p, t.ID, req)
}

func (s *Service) resolveCurrentTenant(ctx context.Context, p authx.Principal) (*ent.Tenant, error) {
	if p.HasTenant() {
		t, err := s.repo.FindTenantByParokiID(ctx, p.ParokiID)
		if ent.IsNotFound(err) {
			return nil, domain.ErrTenantNotFound
		}
		return t, err
	}
	if p.HasKeuskupan() {
		t, err := s.repo.FindTenantByKeuskupanID(ctx, *p.KeuskupanID)
		if ent.IsNotFound(err) {
			return nil, domain.ErrTenantNotFound
		}
		return t, err
	}
	return nil, authx.ErrTenantRequired
}

// CreateTenant creates or reactivates a keuskupan or paroki Tenant workspace.
func (s *Service) CreateTenant(ctx context.Context, p authx.Principal, req domain.CreateTenantRequest) (domain.TenantResponse, error) {
	tz := defaultTimezone
	if req.Timezone != nil && strings.TrimSpace(*req.Timezone) != "" {
		tz = strings.TrimSpace(*req.Timezone)
		if _, err := time.LoadLocation(tz); err != nil {
			return domain.TenantResponse{}, domain.ValidationError("timezone", "INVALID_TIMEZONE", "Invalid IANA timezone.")
		}
	}
	status := tenant.StatusActive
	if req.Status != "" {
		status = tenant.Status(req.Status)
	}

	var keuskupanID uuid.UUID
	var parokiID *uuid.UUID

	switch req.ScopeType {
	case string(tenant.ScopeTypeKeuskupan):
		if req.ParokiID != nil && *req.ParokiID != uuid.Nil {
			return domain.TenantResponse{}, domain.ValidationError("parokiId", "MUST_BE_NIL", "parokiId must be null for keuskupan tenants.")
		}
		if !s.isSuperAdmin(p) {
			return domain.TenantResponse{}, domain.ErrTenantForbidden
		}
		if s.refs != nil {
			if _, err := s.refs.GetKeuskupan(ctx, req.KeuskupanID); err != nil {
				return domain.TenantResponse{}, domain.ValidationError("keuskupanId", "NOT_FOUND", "Keuskupan not found.")
			}
		}
		keuskupanID = req.KeuskupanID
	case string(tenant.ScopeTypeParoki):
		if req.ParokiID == nil || *req.ParokiID == uuid.Nil {
			return domain.TenantResponse{}, domain.ValidationError("parokiId", "REQUIRED", "parokiId is required for paroki tenants.")
		}
		pid := *req.ParokiID
		parokiID = &pid
		keuskupanID = req.KeuskupanID
		if s.refs != nil {
			pr, err := s.refs.GetParoki(ctx, pid)
			if err != nil {
				return domain.TenantResponse{}, domain.ValidationError("parokiId", "NOT_FOUND", "Paroki not found.")
			}
			if keuskupanID != uuid.Nil && keuskupanID != pr.KeuskupanID {
				return domain.TenantResponse{}, domain.ValidationError("keuskupanId", "MISMATCH", "keuskupanId does not match paroki's keuskupanId.")
			}
			keuskupanID = pr.KeuskupanID
		}
		isSuper := s.isSuperAdmin(p)
		isKAdmin, err := s.isKeuskupanAdmin(p, keuskupanID)
		if err != nil {
			return domain.TenantResponse{}, err
		}
		if !isSuper && !isKAdmin {
			return domain.TenantResponse{}, domain.ErrTenantForbidden
		}
	default:
		return domain.TenantResponse{}, domain.ValidationError("scopeType", "INVALID_VALUE", "Invalid scopeType.")
	}

	in := repo.TenantInput{
		ScopeType:   tenant.ScopeType(req.ScopeType),
		KeuskupanID: keuskupanID,
		ParokiID:    parokiID,
		Status:      status,
		Timezone:    tz,
		LogoURL:     trimOptString(req.LogoURL),
		KopSurat:    trimOptString(req.KopSurat),
		Settings:    req.Settings,
	}

	var out *ent.Tenant
	err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		var existing *ent.Tenant
		var findErr error
		if in.ScopeType == tenant.ScopeTypeKeuskupan {
			existing, findErr = txRepo.FindTenantByKeuskupanIDIncludeDeleted(ctx, keuskupanID)
		} else {
			existing, findErr = txRepo.FindTenantByParokiIDIncludeDeleted(ctx, *parokiID)
		}
		switch {
		case findErr == nil && existing.DeletedAt == nil:
			return domain.ErrTenantAlreadyExists
		case findErr == nil && existing.DeletedAt != nil:
			out, findErr = txRepo.ReactivateTenant(ctx, existing.ID, in)
			return findErr
		case ent.IsNotFound(findErr):
			out, findErr = txRepo.CreateTenant(ctx, in)
			if findErr != nil && ent.IsConstraintError(findErr) {
				return domain.ErrTenantAlreadyExists
			}
			return findErr
		default:
			return findErr
		}
	})
	if err != nil {
		return domain.TenantResponse{}, err
	}
	return s.hydrateTenant(ctx, p, out), nil
}

// UpdateTenant updates a Tenant's operational profile or status.
func (s *Service) UpdateTenant(ctx context.Context, p authx.Principal, id uuid.UUID, req domain.UpdateTenantRequest) (domain.TenantResponse, error) {
	t, err := s.repo.FindTenantByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.TenantResponse{}, domain.ErrTenantNotFound
	}
	if err != nil {
		return domain.TenantResponse{}, err
	}

	isSuper := s.isSuperAdmin(p)
	isKAdmin, err := s.isKeuskupanAdmin(p, t.KeuskupanID)
	if err != nil {
		return domain.TenantResponse{}, err
	}
	isPAdmin := false
	if t.ScopeType == tenant.ScopeTypeParoki && t.ParokiID != nil {
		isPAdmin, err = s.isParokiAdmin(p, *t.ParokiID)
		if err != nil {
			return domain.TenantResponse{}, err
		}
	}

	if req.Status != nil {
		if t.ScopeType == tenant.ScopeTypeKeuskupan && !isSuper {
			return domain.TenantResponse{}, domain.ErrTenantForbidden
		}
		if t.ScopeType == tenant.ScopeTypeParoki && !isSuper && !isKAdmin {
			return domain.TenantResponse{}, domain.ErrTenantForbidden
		}
	}

	if !isSuper && !isKAdmin && !isPAdmin {
		return domain.TenantResponse{}, domain.ErrTenantForbidden
	}

	var statusPtr *tenant.Status
	if req.Status != nil {
		st := tenant.Status(*req.Status)
		statusPtr = &st
	}
	var tzPtr *string
	if req.Timezone != nil {
		tz := strings.TrimSpace(*req.Timezone)
		if tz == "" {
			return domain.TenantResponse{}, domain.ValidationError("timezone", "REQUIRED", "Timezone cannot be empty.")
		}
		if _, err := time.LoadLocation(tz); err != nil {
			return domain.TenantResponse{}, domain.ValidationError("timezone", "INVALID_TIMEZONE", "Invalid IANA timezone.")
		}
		tzPtr = &tz
	}

	updated, err := s.repo.UpdateTenant(
		ctx,
		id,
		statusPtr,
		tzPtr,
		trimOptString(req.LogoURL),
		trimOptString(req.KopSurat),
		req.Settings,
	)
	if err != nil {
		return domain.TenantResponse{}, err
	}
	return s.hydrateTenant(ctx, p, updated), nil
}

// DeleteTenant soft-deletes a Tenant if no child tenants or domain records depend on it.
func (s *Service) DeleteTenant(ctx context.Context, p authx.Principal, id uuid.UUID) error {
	t, err := s.repo.FindTenantByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.ErrTenantNotFound
	}
	if err != nil {
		return err
	}

	isSuper := s.isSuperAdmin(p)
	if t.ScopeType == tenant.ScopeTypeKeuskupan {
		if !isSuper {
			return domain.ErrTenantForbidden
		}
		inUse, err := s.repo.HasParokiTenantsByKeuskupan(ctx, t.KeuskupanID)
		if err != nil {
			return err
		}
		if inUse {
			return domain.ErrInUse
		}
	} else {
		isKAdmin, err := s.isKeuskupanAdmin(p, t.KeuskupanID)
		if err != nil {
			return err
		}
		if !isSuper && !isKAdmin {
			return domain.ErrTenantForbidden
		}
		if t.ParokiID != nil && *t.ParokiID != uuid.Nil {
			inUse, err := s.repo.HasParokiDependencies(ctx, *t.ParokiID)
			if err != nil {
				return err
			}
			if inUse {
				return domain.ErrInUse
			}
		}
	}

	var members []*ent.TenantMember
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		var listErr error
		members, listErr = txRepo.ListAllTenantMembers(ctx, id)
		if listErr != nil {
			return listErr
		}
		if len(members) > 0 {
			if delErr := txRepo.DeleteTenantMembersByTenant(ctx, id); delErr != nil {
				return delErr
			}
		}
		return txRepo.SoftDeleteTenant(ctx, id, time.Now().UTC())
	})
	if err != nil {
		return err
	}

	for _, m := range members {
		if err := s.revokeMemberCasbinRoles(ctx, t, m.UserID, m.Role == tenantmember.RoleAdmin, nonNilMemberRoles(m.Roles)); err != nil {
			return err
		}
	}
	return nil
}

// SearchTenantMembers returns paginated members of tenantID.
func (s *Service) SearchTenantMembers(
	ctx context.Context,
	p authx.Principal,
	tenantID uuid.UUID,
	req domain.SearchTenantMembersRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.TenantMemberResponse, bool, error) {
	t, err := s.repo.FindTenantByID(ctx, tenantID)
	if ent.IsNotFound(err) {
		return nil, false, domain.ErrTenantNotFound
	}
	if err != nil {
		return nil, false, err
	}

	allowed, err := s.canViewTenantMembers(ctx, p, t)
	if err != nil {
		return nil, false, err
	}
	if !allowed {
		return nil, false, domain.ErrTenantForbidden
	}

	var role, specialistRole string
	if req.Filter != nil {
		role = req.Filter.Role
		specialistRole = strings.TrimSpace(req.Filter.SpecialistRole)
	}
	rows, usersMap, err := s.repo.SearchTenantMembers(
		ctx,
		tenantID,
		strings.TrimSpace(req.Q),
		role,
		specialistRole,
		cursorCreatedAt,
		cursorID,
		limit+1,
	)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]domain.TenantMemberResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toTenantMemberResponse(row, usersMap[row.UserID]))
	}
	return items, hasMore, nil
}

// AddTenantMember adds an existing or invited user to tenantID and syncs Casbin roles.
func (s *Service) AddTenantMember(
	ctx context.Context,
	p authx.Principal,
	tenantID uuid.UUID,
	req domain.AddTenantMemberRequest,
) (domain.TenantMemberResponse, error) {
	t, err := s.repo.FindTenantByID(ctx, tenantID)
	if ent.IsNotFound(err) {
		return domain.TenantMemberResponse{}, domain.ErrTenantNotFound
	}
	if err != nil {
		return domain.TenantMemberResponse{}, err
	}

	specialistRoles, err := s.normalizeParokiSpecialistRoles(t, req.Roles)
	if err != nil {
		return domain.TenantMemberResponse{}, err
	}

	role := req.Role
	if role == "" {
		role = string(tenantmember.RoleMember)
	}
	if err := s.authorizeMemberAdd(p, t, role, specialistRoles); err != nil {
		return domain.TenantMemberResponse{}, err
	}

	targetUserID, err := s.resolveTargetUserID(ctx, req)
	if err != nil {
		return domain.TenantMemberResponse{}, err
	}

	var created *ent.TenantMember
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if _, err := txRepo.FindTenantMember(ctx, tenantID, targetUserID); err == nil {
			return domain.ErrTenantMemberAlreadyExist
		} else if !ent.IsNotFound(err) {
			return err
		}
		tm, err := txRepo.CreateTenantMember(ctx, tenantID, targetUserID, tenantmember.Role(role), specialistRoles)
		if err != nil {
			if ent.IsConstraintError(err) {
				return domain.ErrTenantMemberAlreadyExist
			}
			return err
		}
		if err := s.setUserDefaultContextIfNil(ctx, txRepo, targetUserID, t); err != nil {
			return err
		}
		created = tm
		return nil
	})
	if err != nil {
		return domain.TenantMemberResponse{}, err
	}

	if err := s.syncMemberCasbinRoles(ctx, t, targetUserID, &role, nil, &specialistRoles); err != nil {
		return domain.TenantMemberResponse{}, err
	}

	u, err := s.repo.FindUserByID(ctx, targetUserID)
	if err != nil && !ent.IsNotFound(err) {
		return domain.TenantMemberResponse{}, err
	}
	return toTenantMemberResponse(created, u), nil
}

// UpdateTenantMember updates a member's workspace role or specialist roles and syncs Casbin.
func (s *Service) UpdateTenantMember(
	ctx context.Context,
	p authx.Principal,
	tenantID, targetUserID uuid.UUID,
	req domain.UpdateTenantMemberRequest,
) (domain.TenantMemberResponse, error) {
	if req.Role == nil && req.Roles == nil {
		return domain.TenantMemberResponse{}, domain.ValidationError("body", "REQUIRED", "At least one of role or roles is required.")
	}
	t, err := s.repo.FindTenantByID(ctx, tenantID)
	if ent.IsNotFound(err) {
		return domain.TenantMemberResponse{}, domain.ErrTenantNotFound
	}
	if err != nil {
		return domain.TenantMemberResponse{}, err
	}

	var nextSpecialistRoles *[]string
	if req.Roles != nil {
		norm, err := s.normalizeParokiSpecialistRoles(t, *req.Roles)
		if err != nil {
			return domain.TenantMemberResponse{}, err
		}
		nextSpecialistRoles = &norm
	}

	fullAdmin, callerRoles, err := s.authorizeMemberUpdate(p, t)
	if err != nil {
		return domain.TenantMemberResponse{}, err
	}

	var prevSpecialistRoles []string
	var updated *ent.TenantMember
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		existing, err := txRepo.FindTenantMember(ctx, tenantID, targetUserID)
		if ent.IsNotFound(err) {
			return domain.ErrTenantMemberNotFound
		}
		if err != nil {
			return err
		}
		prevSpecialistRoles = nonNilMemberRoles(existing.Roles)

		if !fullAdmin && req.Role != nil && *req.Role != string(existing.Role) {
			return domain.ErrTenantForbidden
		}
		if !fullAdmin && nextSpecialistRoles != nil {
			for _, r := range diffRoles(prevSpecialistRoles, *nextSpecialistRoles) {
				if !slices.Contains(callerRoles, r) {
					return domain.ErrTenantForbidden
				}
			}
		}

		if req.Role != nil && existing.Role == tenantmember.RoleAdmin && *req.Role == string(tenantmember.RoleMember) {
			if err := guardNotLastTenantAdmin(ctx, txRepo, tenantID); err != nil {
				return err
			}
		}

		var nextRole *tenantmember.Role
		if req.Role != nil {
			r := tenantmember.Role(*req.Role)
			nextRole = &r
		}
		u, err := txRepo.UpdateTenantMember(ctx, existing.ID, nextRole, nextSpecialistRoles)
		if err != nil {
			return err
		}
		updated = u
		return nil
	})
	if err != nil {
		return domain.TenantMemberResponse{}, err
	}

	if err := s.syncMemberCasbinRoles(ctx, t, targetUserID, req.Role, prevSpecialistRoles, nextSpecialistRoles); err != nil {
		return domain.TenantMemberResponse{}, err
	}

	u, err := s.repo.FindUserByID(ctx, targetUserID)
	if err != nil && !ent.IsNotFound(err) {
		return domain.TenantMemberResponse{}, err
	}
	return toTenantMemberResponse(updated, u), nil
}

// RemoveTenantMember removes a member from tenantID and revokes Casbin roles while guarding the last admin.
func (s *Service) RemoveTenantMember(ctx context.Context, p authx.Principal, tenantID, targetUserID uuid.UUID) error {
	t, err := s.repo.FindTenantByID(ctx, tenantID)
	if ent.IsNotFound(err) {
		return domain.ErrTenantNotFound
	}
	if err != nil {
		return err
	}

	fullAdmin, err := s.canManageTenant(p, t)
	if err != nil {
		return err
	}
	if !fullAdmin {
		return domain.ErrTenantForbidden
	}

	var wasAdmin bool
	var prevRoles []string
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		existing, err := txRepo.FindTenantMember(ctx, tenantID, targetUserID)
		if ent.IsNotFound(err) {
			return domain.ErrTenantMemberNotFound
		}
		if err != nil {
			return err
		}
		if existing.Role == tenantmember.RoleAdmin {
			if err := guardNotLastTenantAdmin(ctx, txRepo, tenantID); err != nil {
				return err
			}
			wasAdmin = true
		}
		prevRoles = nonNilMemberRoles(existing.Roles)
		return txRepo.DeleteTenantMember(ctx, existing.ID)
	})
	if err != nil {
		return err
	}

	return s.revokeMemberCasbinRoles(ctx, t, targetUserID, wasAdmin, prevRoles)
}

func (s *Service) revokeMemberCasbinRoles(ctx context.Context, t *ent.Tenant, userID uuid.UUID, wasAdmin bool, specialistRoles []string) error {
	if s.enforcer == nil {
		return nil
	}
	sub := authz.UserSubject(userID)
	if t.ScopeType == tenant.ScopeTypeKeuskupan {
		if wasAdmin {
			return s.enforcer.RevokeRole(ctx, sub, roleKeuskupanAdmin, authz.KeuskupanDomain(t.KeuskupanID))
		}
		return nil
	}
	if t.ParokiID != nil && *t.ParokiID != uuid.Nil {
		dom := authz.ParokiDomain(*t.ParokiID)
		if wasAdmin {
			if err := s.enforcer.RevokeRole(ctx, sub, roleParokiAdmin, dom); err != nil {
				return err
			}
		}
		for _, r := range specialistRoles {
			if err := s.enforcer.RevokeRole(ctx, sub, r, dom); err != nil {
				return err
			}
		}
	}
	return nil
}

// EnsureKeuskupanMember idempotently ensures userID is a member of keuskupanID's tenant.
func (s *Service) EnsureKeuskupanMember(ctx context.Context, keuskupanID, userID uuid.UUID) (*domain.TenantMemberResponse, error) {
	t, err := s.repo.FindTenantByKeuskupanID(ctx, keuskupanID)
	if ent.IsNotFound(err) {
		return nil, domain.ErrTenantNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.ensureTenantMember(ctx, t, userID)
}

// IsKeuskupanMember reports whether userID is a member of keuskupanID's tenant.
func (s *Service) IsKeuskupanMember(ctx context.Context, keuskupanID, userID uuid.UUID) (bool, error) {
	t, err := s.repo.FindTenantByKeuskupanID(ctx, keuskupanID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_, err = s.repo.FindTenantMember(ctx, t.ID, userID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// EnsureParokiTenantMember idempotently ensures userID is a member of parokiID's tenant.
func (s *Service) EnsureParokiTenantMember(ctx context.Context, parokiID, userID uuid.UUID) (*domain.TenantMemberResponse, error) {
	t, err := s.repo.EnsureActiveParokiTenant(ctx, parokiID)
	if ent.IsNotFound(err) {
		return nil, domain.ErrTenantNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.ensureTenantMember(ctx, t, userID)
}

// HasParokiTenantMember reports whether userID is a member of parokiID's tenant.
func (s *Service) HasParokiTenantMember(ctx context.Context, parokiID, userID uuid.UUID) (bool, error) {
	t, err := s.repo.FindTenantByParokiID(ctx, parokiID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_, err = s.repo.FindTenantMember(ctx, t.ID, userID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Service) ensureTenantMember(ctx context.Context, t *ent.Tenant, userID uuid.UUID) (*domain.TenantMemberResponse, error) {
	u, err := s.repo.FindUserByID(ctx, userID)
	if ent.IsNotFound(err) {
		return nil, domain.ValidationError("userId", "NOT_FOUND", "User not found.")
	}
	if err != nil {
		return nil, err
	}

	var tm *ent.TenantMember
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		existing, findErr := txRepo.FindTenantMember(ctx, t.ID, userID)
		if findErr == nil {
			tm = existing
			return nil
		}
		if !ent.IsNotFound(findErr) {
			return findErr
		}
		created, createErr := txRepo.CreateTenantMember(ctx, t.ID, userID, tenantmember.RoleMember, nil)
		if createErr != nil {
			return createErr
		}
		if err := s.setUserDefaultContextIfNil(ctx, txRepo, userID, t); err != nil {
			return err
		}
		tm = created
		return nil
	})
	if err != nil {
		return nil, err
	}
	res := toTenantMemberResponse(tm, u)
	return &res, nil
}

func (s *Service) setUserDefaultContextIfNil(ctx context.Context, txRepo *repo.Repository, userID uuid.UUID, t *ent.Tenant) error {
	if t.ScopeType == tenant.ScopeTypeKeuskupan {
		return txRepo.SetUserDefaultKeuskupanIfNil(ctx, userID, t.KeuskupanID)
	}
	if t.ParokiID != nil && *t.ParokiID != uuid.Nil {
		return txRepo.SetUserDefaultParokiIfNil(ctx, userID, *t.ParokiID)
	}
	return nil
}

func (s *Service) canViewTenantMembers(ctx context.Context, p authx.Principal, t *ent.Tenant) (bool, error) {
	if ok, err := s.canManageTenant(p, t); err != nil || ok {
		return ok, err
	}
	if t.ScopeType == tenant.ScopeTypeParoki && t.ParokiID != nil && *t.ParokiID != uuid.Nil {
		if ok, err := s.isUmatAdmin(p, *t.ParokiID); err != nil || ok {
			return ok, err
		}
		if ok, err := s.isLiturgiAdmin(p, *t.ParokiID); err != nil || ok {
			return ok, err
		}
	}
	if p.UserID != uuid.Nil {
		_, err := s.repo.FindTenantMember(ctx, t.ID, p.UserID)
		if err == nil {
			return true, nil
		}
		if !ent.IsNotFound(err) {
			return false, err
		}
	}
	return false, nil
}

func nonNilMemberRoles(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func diffRoles(a, b []string) []string {
	var diff []string
	for _, r := range a {
		if !slices.Contains(b, r) {
			diff = append(diff, r)
		}
	}
	for _, r := range b {
		if !slices.Contains(a, r) {
			diff = append(diff, r)
		}
	}
	return diff
}

func (s *Service) normalizeParokiSpecialistRoles(t *ent.Tenant, in []string) ([]string, error) {
	if len(in) == 0 {
		return []string{}, nil
	}
	if t.ScopeType == tenant.ScopeTypeKeuskupan {
		return nil, domain.ValidationError("roles", "INVALID_FOR_SCOPE", "Specialist roles are only valid on paroki tenants.")
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, raw := range in {
		code := strings.TrimSpace(raw)
		if code == "" {
			continue
		}
		if s.enforcer != nil && len(s.enforcer.RolesByScope(authz.RoleScopeParoki)) > 1 {
			if !s.enforcer.IsAssignableSpecialistRole(code, authz.RoleScopeParoki, roleParokiAdmin) {
				if code != roleUmatAdmin && code != roleLiturgiAdmin {
					return nil, domain.ValidationError("roles", "INVALID_ROLE", "Role "+code+" is not a valid paroki specialist role.")
				}
			}
		} else if code == roleParokiAdmin || code == roleKeuskupanAdmin {
			return nil, domain.ValidationError("roles", "INVALID_ROLE", "Role "+code+" cannot be set in specialist roles.")
		}
		if _, dup := seen[code]; dup {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	slices.Sort(out)
	return out, nil
}

func (s *Service) callerParokiSpecialistRoles(p authx.Principal, parokiID uuid.UUID) ([]string, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || parokiID == uuid.Nil {
		return nil, nil
	}
	all, err := s.enforcer.RolesForUserInDomain(authz.UserSubject(p.UserID), authz.ParokiDomain(parokiID))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range all {
		if r != roleParokiAdmin {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *Service) authorizeMemberAdd(p authx.Principal, t *ent.Tenant, role string, specialistRoles []string) error {
	fullAdmin, err := s.canManageTenant(p, t)
	if err != nil {
		return err
	}
	if fullAdmin {
		return nil
	}
	if t.ScopeType != tenant.ScopeTypeParoki || t.ParokiID == nil || *t.ParokiID == uuid.Nil {
		return domain.ErrTenantForbidden
	}
	if role == string(tenantmember.RoleAdmin) {
		return domain.ErrTenantForbidden
	}
	callerRoles, err := s.callerParokiSpecialistRoles(p, *t.ParokiID)
	if err != nil {
		return err
	}
	if len(callerRoles) == 0 {
		return domain.ErrTenantForbidden
	}
	for _, r := range specialistRoles {
		if !slices.Contains(callerRoles, r) {
			return domain.ErrTenantForbidden
		}
	}
	return nil
}

func (s *Service) authorizeMemberUpdate(p authx.Principal, t *ent.Tenant) (fullAdmin bool, callerRoles []string, err error) {
	fullAdmin, err = s.canManageTenant(p, t)
	if err != nil || fullAdmin {
		return fullAdmin, nil, err
	}
	if t.ScopeType != tenant.ScopeTypeParoki || t.ParokiID == nil || *t.ParokiID == uuid.Nil {
		return false, nil, domain.ErrTenantForbidden
	}
	callerRoles, err = s.callerParokiSpecialistRoles(p, *t.ParokiID)
	if err != nil {
		return false, nil, err
	}
	if len(callerRoles) == 0 {
		return false, nil, domain.ErrTenantForbidden
	}
	return false, callerRoles, nil
}

func (s *Service) resolveTargetUserID(ctx context.Context, req domain.AddTenantMemberRequest) (uuid.UUID, error) {
	if req.UserID != nil && *req.UserID != uuid.Nil {
		u, err := s.repo.FindUserByID(ctx, *req.UserID)
		if ent.IsNotFound(err) {
			return uuid.Nil, domain.ValidationError("userId", "NOT_FOUND", "User not found.")
		}
		if err != nil {
			return uuid.Nil, err
		}
		return u.ID, nil
	}
	email := normalizeEmail(req.Email)
	if email == "" {
		return uuid.Nil, domain.ValidationError("email", "REQUIRED", "Email or userId is required.")
	}
	existingUser, err := s.repo.FindUserByEmail(ctx, email)
	if err == nil {
		return existingUser.ID, nil
	}
	if !ent.IsNotFound(err) {
		return uuid.Nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = email
	}
	var phoneStr string
	if req.Phone != nil {
		norm, err := normalizePhone(*req.Phone)
		if err != nil {
			return uuid.Nil, err
		}
		phoneStr = norm
	}
	if s.users == nil {
		return uuid.Nil, domain.ValidationError("userId", "NOT_FOUND", "User not found.")
	}
	return s.users.EnsureUser(ctx, email, name, phoneStr, "email", email)
}

func (s *Service) syncMemberCasbinRoles(
	ctx context.Context,
	t *ent.Tenant,
	userID uuid.UUID,
	role *string,
	prevRoles []string,
	nextRoles *[]string,
) error {
	if s.enforcer == nil {
		return nil
	}
	sub := authz.UserSubject(userID)
	if t.ScopeType == tenant.ScopeTypeKeuskupan {
		if role != nil {
			dom := authz.KeuskupanDomain(t.KeuskupanID)
			if *role == string(tenantmember.RoleAdmin) {
				return s.enforcer.AssignRole(ctx, sub, roleKeuskupanAdmin, dom)
			}
			return s.enforcer.RevokeRole(ctx, sub, roleKeuskupanAdmin, dom)
		}
		return nil
	}
	if t.ParokiID == nil || *t.ParokiID == uuid.Nil {
		return nil
	}
	dom := authz.ParokiDomain(*t.ParokiID)
	if role != nil {
		if *role == string(tenantmember.RoleAdmin) {
			if err := s.enforcer.AssignRole(ctx, sub, roleParokiAdmin, dom); err != nil {
				return err
			}
		} else {
			if err := s.enforcer.RevokeRole(ctx, sub, roleParokiAdmin, dom); err != nil {
				return err
			}
		}
	}
	if nextRoles != nil {
		for _, r := range prevRoles {
			if !slices.Contains(*nextRoles, r) {
				if err := s.enforcer.RevokeRole(ctx, sub, r, dom); err != nil {
					return err
				}
			}
		}
		for _, r := range *nextRoles {
			if err := s.enforcer.AssignRole(ctx, sub, r, dom); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) hydrateTenant(ctx context.Context, p authx.Principal, t *ent.Tenant) domain.TenantResponse {
	canManage, _ := s.canManageTenant(p, t)
	tz := t.Timezone
	if strings.TrimSpace(tz) == "" {
		tz = defaultTimezone
	}
	res := domain.TenantResponse{
		ID:          t.ID,
		ScopeType:   string(t.ScopeType),
		KeuskupanID: t.KeuskupanID,
		ParokiID:    t.ParokiID,
		Status:      string(t.Status),
		Timezone:    tz,
		LogoURL:     t.LogoURL,
		KopSurat:    t.KopSurat,
		Settings:    t.Settings,
		CanManage:   canManage,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
	if s.refs == nil {
		return res
	}
	k, kErr := s.refs.GetKeuskupan(ctx, t.KeuskupanID)
	if t.ScopeType == tenant.ScopeTypeKeuskupan {
		if kErr == nil && k != nil {
			res.Kode = k.Kode
			res.Nama = k.Nama
			res.Alamat = k.Alamat
			res.Telepon = k.Telepon
			res.Email = k.Email
			res.Website = k.Website
		}
		return res
	}
	if kErr == nil && k != nil {
		kNama := k.Nama
		res.KeuskupanNama = &kNama
	}
	if t.ParokiID != nil && *t.ParokiID != uuid.Nil {
		if pr, pErr := s.refs.GetParoki(ctx, *t.ParokiID); pErr == nil && pr != nil {
			res.Kode = pr.Kode
			res.Nama = pr.Nama
			res.Alamat = pr.Alamat
			res.Telepon = pr.Telepon
			res.Email = pr.Email
			res.Website = pr.Website
		}
	}
	return res
}

func toTenantMemberResponse(m *ent.TenantMember, u *ent.User) domain.TenantMemberResponse {
	res := domain.TenantMemberResponse{
		ID:        m.ID,
		TenantID:  m.TenantID,
		UserID:    m.UserID,
		Role:      string(m.Role),
		Roles:     nonNilMemberRoles(m.Roles),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
	if u != nil {
		res.Email = u.Email
		res.Name = u.Name
		res.Phone = u.Phone
	}
	return res
}
