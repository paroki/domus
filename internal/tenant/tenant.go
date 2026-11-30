package tenant

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/tenant/domain"
	"github.com/paroki/domus/internal/tenant/handler"
	"github.com/paroki/domus/internal/tenant/repo"
	"github.com/paroki/domus/internal/tenant/service"
	"github.com/paroki/domus/internal/user"
)

// Re-export read-only DTO types for downstream features.
type (
	Tenant       = domain.TenantResponse
	TenantMember = domain.TenantMemberResponse
	Wilayah      = domain.TenantWilayahResponse
	Lingkungan   = domain.TenantLingkunganResponse
)

// Feature-owned Casbin roles and resource permissions.
var (
	RoleKeuskupanAdmin = authz.Role("tenant", "keuskupan-admin")
	RoleParokiAdmin    = authz.Role("tenant", "paroki-admin")
	PermManage         = authz.Permission("tenant", "manage")
	PermTeritorial     = authz.Permission("tenant", "teritorial")
)

type refReaderAdapter struct {
	refs *ref.Feature
}

func (a refReaderAdapter) GetKeuskupan(ctx context.Context, id uuid.UUID) (*service.RefKeuskupan, error) {
	k, err := a.refs.GetKeuskupan(ctx, id)
	if err != nil {
		return nil, err
	}
	return &service.RefKeuskupan{
		ID:      k.ID,
		Kode:    k.Kode,
		Nama:    k.Nama,
		Alamat:  k.Alamat,
		Telepon: k.Telepon,
		Email:   k.Email,
		Website: k.Website,
	}, nil
}

func (a refReaderAdapter) GetParoki(ctx context.Context, id uuid.UUID) (*service.RefParoki, error) {
	p, err := a.refs.GetParoki(ctx, id)
	if err != nil {
		return nil, err
	}
	return &service.RefParoki{
		ID:          p.ID,
		KeuskupanID: p.KeuskupanID,
		Kode:        p.Kode,
		Nama:        p.Nama,
		Alamat:      p.Alamat,
		Telepon:     p.Telepon,
		Email:       p.Email,
		Website:     p.Website,
	}, nil
}

type userEnsurerAdapter struct {
	users *user.Feature
}

func (a userEnsurerAdapter) EnsureUser(ctx context.Context, email, name, phone, provider, subject string) (uuid.UUID, error) {
	u, err := a.users.EnsureUser(ctx, email, name, phone, provider, subject)
	if err != nil {
		return uuid.Nil, err
	}
	return u.ID, nil
}

// Feature wires tenant workspaces, memberships, parish territory, and cross-feature helpers.
type Feature struct {
	service  *service.Service
	handler  *handler.Handler
	enforcer *authz.Enforcer
	users    *user.Feature
}

// New constructs the tenant Feature.
func New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature, refs *ref.Feature) *Feature {
	r := repo.New(db)
	var refReader service.RefReader
	if refs != nil {
		refReader = refReaderAdapter{refs: refs}
	}
	var userEnsurer service.UserEnsurer
	if users != nil {
		userEnsurer = userEnsurerAdapter{users: users}
	}
	svc := service.New(r, enforcer, refReader, userEnsurer)
	h := handler.New(svc)
	return &Feature{
		service:  svc,
		handler:  h,
		enforcer: enforcer,
		users:    users,
	}
}

// Register mounts /tenant/* routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.users.AuthenticateMiddleware(),
		f.users.RequireAuth(),
		requireTenantMiddleware(),
		f.users.Require(PermManage, authz.ActionRead),
		f.users.Require(PermTeritorial, authz.ActionRead),
	)
}

// RegisterPermissions registers tenant feature roles and policies with the Casbin enforcer.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	e.RegisterRole(authz.RoleDescriptor{
		Code:        RoleKeuskupanAdmin,
		Name:        "Admin Keuskupan",
		Scope:       authz.RoleScopeKeuskupan,
		Description: "Mengelola workspace keuskupan, paroki di bawahnya, anggota, dan wilayah/lingkungan.",
	})
	e.RegisterRole(authz.RoleDescriptor{
		Code:        RoleParokiAdmin,
		Name:        "Admin Paroki",
		Scope:       authz.RoleScopeParoki,
		Description: "Mengelola workspace paroki, anggota paroki, serta wilayah dan lingkungan.",
	})
	policies := []struct {
		role string
		perm string
		act  authz.Action
	}{
		{user.RoleSuperAdmin, PermManage, authz.ActionRead},
		{user.RoleSuperAdmin, PermManage, authz.ActionWrite},
		{user.RoleSuperAdmin, PermTeritorial, authz.ActionRead},
		{user.RoleSuperAdmin, PermTeritorial, authz.ActionWrite},
		{user.RoleUser, PermManage, authz.ActionRead},
		{user.RoleUser, PermTeritorial, authz.ActionRead},
		{RoleKeuskupanAdmin, PermManage, authz.ActionRead},
		{RoleKeuskupanAdmin, PermManage, authz.ActionWrite},
		{RoleKeuskupanAdmin, PermTeritorial, authz.ActionRead},
		{RoleKeuskupanAdmin, PermTeritorial, authz.ActionWrite},
		{RoleParokiAdmin, PermManage, authz.ActionRead},
		{RoleParokiAdmin, PermManage, authz.ActionWrite},
		{RoleParokiAdmin, PermTeritorial, authz.ActionRead},
		{RoleParokiAdmin, PermTeritorial, authz.ActionWrite},
	}
	for _, p := range policies {
		if err := e.AddPermissionForRole(ctx, p.role, authz.DomainGlobal, p.perm, p.act); err != nil {
			return err
		}
	}
	return nil
}

// GetTenant returns a non-deleted Tenant by ID.
func (f *Feature) GetTenant(ctx context.Context, id uuid.UUID) (*Tenant, error) {
	res, err := f.service.GetTenant(ctx, user.Principal{}, id)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// GetTenantByKeuskupanID returns a non-deleted keuskupan-scoped Tenant.
func (f *Feature) GetTenantByKeuskupanID(ctx context.Context, keuskupanID uuid.UUID) (*Tenant, error) {
	res, err := f.service.GetTenantByKeuskupanID(ctx, keuskupanID)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// GetTenantByParokiID returns a non-deleted paroki-scoped Tenant.
func (f *Feature) GetTenantByParokiID(ctx context.Context, parokiID uuid.UUID) (*Tenant, error) {
	res, err := f.service.GetTenantByParokiID(ctx, parokiID)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// GetParokiTimezone returns the paroki tenant's timezone or "Asia/Makassar" fallback.
func (f *Feature) GetParokiTimezone(ctx context.Context, parokiID uuid.UUID) (string, error) {
	return f.service.GetParokiTimezone(ctx, parokiID)
}

// ValidateWilayahInParoki returns a non-deleted Wilayah if it belongs to parokiID.
func (f *Feature) ValidateWilayahInParoki(ctx context.Context, parokiID, wilayahID uuid.UUID) (*Wilayah, error) {
	return f.service.ValidateWilayahInParoki(ctx, parokiID, wilayahID)
}

// ValidateLingkunganInParoki returns a non-deleted Lingkungan if it belongs to parokiID.
func (f *Feature) ValidateLingkunganInParoki(ctx context.Context, parokiID, lingkunganID uuid.UUID) (*Lingkungan, error) {
	return f.service.ValidateLingkunganInParoki(ctx, parokiID, lingkunganID)
}

// EnsureKeuskupanMember idempotently ensures userID is a member of keuskupanID's tenant.
func (f *Feature) EnsureKeuskupanMember(ctx context.Context, keuskupanID, userID uuid.UUID) (*TenantMember, error) {
	return f.service.EnsureKeuskupanMember(ctx, keuskupanID, userID)
}

// IsKeuskupanMember reports whether userID is a member of keuskupanID's tenant.
func (f *Feature) IsKeuskupanMember(ctx context.Context, keuskupanID, userID uuid.UUID) (bool, error) {
	return f.service.IsKeuskupanMember(ctx, keuskupanID, userID)
}

// EnsureParokiTenantMember idempotently ensures userID is a member of parokiID's tenant.
func (f *Feature) EnsureParokiTenantMember(ctx context.Context, parokiID, userID uuid.UUID) (*TenantMember, error) {
	return f.service.EnsureParokiTenantMember(ctx, parokiID, userID)
}

// HasParokiTenantMember reports whether userID is a member of parokiID's tenant.
func (f *Feature) HasParokiTenantMember(ctx context.Context, parokiID, userID uuid.UUID) (bool, error) {
	return f.service.HasParokiTenantMember(ctx, parokiID, userID)
}

// ListTenantMembers returns paginated members of tenantID for caller p.
func (f *Feature) ListTenantMembers(ctx context.Context, p user.Principal, tenantID uuid.UUID, query, role string, limit int) ([]TenantMember, error) {
	var filter *domain.TenantMemberSearchFilter
	if role != "" {
		filter = &domain.TenantMemberSearchFilter{Role: role}
	}
	if limit <= 0 {
		limit = 20
	}
	rows, _, err := f.service.SearchTenantMembers(
		ctx,
		p,
		tenantID,
		domain.SearchTenantMembersRequest{Q: query, Filter: filter},
		nil,
		nil,
		limit,
	)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// ListParokiTenantMembers implements user.ParokiTenantDirectory by listing members of parokiID's active Tenant.
func (f *Feature) ListParokiTenantMembers(ctx context.Context, p user.Principal, parokiID uuid.UUID, query, role string, limit int) ([]user.ParokiTenantMemberItem, error) {
	t, err := f.GetTenantByParokiID(ctx, parokiID)
	if err != nil {
		return nil, err
	}
	rows, err := f.ListTenantMembers(ctx, p, t.ID, query, role, limit)
	if err != nil {
		return nil, err
	}
	items := make([]user.ParokiTenantMemberItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, user.ParokiTenantMemberItem{
			ID:       r.ID.String(),
			ParokiID: parokiID.String(),
			UserID:   r.UserID.String(),
			Email:    r.Email,
			Name:     r.Name,
			Phone:    r.Phone,
			Role:     r.Role,
		})
	}
	return items, nil
}

// HasActiveTenantForKeuskupan reports whether an active non-deleted keuskupan tenant exists.
func (f *Feature) HasActiveTenantForKeuskupan(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return f.service.HasActiveTenantForKeuskupan(ctx, keuskupanID)
}

// HasActiveTenantForParoki reports whether an active non-deleted paroki tenant exists.
func (f *Feature) HasActiveTenantForParoki(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	return f.service.HasActiveTenantForParoki(ctx, parokiID)
}

func requireTenantMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if _, err := user.RequireTenant(c.Context()); err != nil {
			return err
		}
		return c.Next()
	}
}
