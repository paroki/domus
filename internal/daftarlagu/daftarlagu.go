package daftarlagu

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/cantus"
	"github.com/paroki/domus/internal/daftarlagu/domain"
	"github.com/paroki/domus/internal/daftarlagu/handler"
	"github.com/paroki/domus/internal/daftarlagu/repo"
	"github.com/paroki/domus/internal/daftarlagu/service"
	"github.com/paroki/domus/internal/org"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/user"
)

// Feature-owned Casbin resource permission.
var PermDaftarLagu = authz.Permission("daftarlagu", "daftar-lagu")

// Re-export read-only DTO types for cross-feature consumers.
type (
	DaftarLaguSummary = service.Summary
	DaftarLagu        = domain.DaftarLaguResponse
	DaftarLaguDetail  = domain.DaftarLaguDetailResponse
	DaftarLaguItem    = domain.DaftarLaguItemResponse
)

type orgReaderAdapter struct {
	orgs *org.Feature
}

func (a orgReaderAdapter) GetOrganization(ctx context.Context, parokiID, orgID uuid.UUID) (*service.OrgInfo, error) {
	o, err := a.orgs.GetOrganization(ctx, parokiID, orgID)
	if err != nil {
		return nil, err
	}
	return &service.OrgInfo{
		ID:   o.ID,
		Name: o.Name,
	}, nil
}

func (a orgReaderAdapter) IsAdmin(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	return a.orgs.IsAdmin(ctx, orgID, userID)
}

func (a orgReaderAdapter) ListUserOrgs(ctx context.Context, parokiID, userID uuid.UUID) ([]service.OrgInfo, error) {
	rows, err := a.orgs.ListUserOrgs(ctx, parokiID, userID)
	if err != nil {
		return nil, err
	}
	out := make([]service.OrgInfo, 0, len(rows))
	for _, o := range rows {
		out = append(out, service.OrgInfo{
			ID:   o.ID,
			Name: o.Name,
		})
	}
	return out, nil
}

type cantusReaderAdapter struct {
	cantus *cantus.Feature
}

func (a cantusReaderAdapter) GetCantus(ctx context.Context, id uuid.UUID) (*service.CantusInfo, error) {
	c, err := a.cantus.GetCantus(ctx, id)
	if err != nil {
		return nil, err
	}
	return &service.CantusInfo{
		ID:        c.ID,
		Sumber:    c.Sumber,
		Nomor:     c.Nomor,
		Judul:     c.Judul,
		NadaDasar: c.NadaDasar,
	}, nil
}

// Feature wires the Daftar Lagu domain, HTTP handlers, permissions, and MCP tools.
type Feature struct {
	service *service.Service
	handler *handler.Handler
	users   *user.Feature
}

// New constructs the daftarlagu Feature.
func New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature, orgs *org.Feature, cantusFeat *cantus.Feature) *Feature {
	r := repo.New(db)
	var orgReader service.OrgReader
	if orgs != nil {
		orgReader = orgReaderAdapter{orgs: orgs}
	}
	var cantusReader service.CantusReader
	if cantusFeat != nil {
		cantusReader = cantusReaderAdapter{cantus: cantusFeat}
	}
	svc := service.New(r, enforcer, orgReader, cantusReader)
	h := handler.New(svc)
	return &Feature{
		service: svc,
		handler: h,
		users:   users,
	}
}

// SetMusicLeaderChecker registers a callback checked when authorizing parish-wide daftar lagu management.
func (f *Feature) SetMusicLeaderChecker(fn func(ctx context.Context, p authx.Principal) (bool, error)) {
	f.service.SetMusicLeaderChecker(fn)
}

// IsCantusInUse reports whether cantusID is referenced by any item of a non-deleted DaftarLagu.
func (f *Feature) IsCantusInUse(ctx context.Context, cantusID uuid.UUID) (bool, error) {
	return f.service.IsCantusInUse(ctx, cantusID)
}

// IsOrgInUse reports whether orgID owns any non-deleted DaftarLagu.
func (f *Feature) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return f.service.IsOrgInUse(ctx, orgID)
}

// GetDaftarLaguSummary returns minimal metadata for a non-deleted DaftarLagu in parokiID.
func (f *Feature) GetDaftarLaguSummary(ctx context.Context, parokiID, daftarLaguID uuid.UUID) (*DaftarLaguSummary, error) {
	return f.service.GetSummary(ctx, parokiID, daftarLaguID)
}

// Register mounts /daftar-lagu routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.users.AuthenticateMiddleware(),
		f.users.RequireAuth(),
		requireTenantMiddleware(),
		f.users.Require(PermDaftarLagu, authz.ActionRead),
		f.users.Require(PermDaftarLagu, authz.ActionWrite),
	)
}

// RegisterPermissions registers daftarlagu feature policies with the Casbin enforcer.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	policies := []struct {
		role string
		act  authz.Action
	}{
		{user.RoleUser, authz.ActionRead},
		{user.RoleUser, authz.ActionWrite},
		{tenant.RoleParokiAdmin, authz.ActionRead},
		{tenant.RoleParokiAdmin, authz.ActionWrite},
	}
	for _, p := range policies {
		if err := e.AddPermissionForRole(ctx, p.role, authz.DomainGlobal, PermDaftarLagu, p.act); err != nil {
			return err
		}
	}
	return nil
}

func requireTenantMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if _, err := user.RequireTenant(c.Context()); err != nil {
			return err
		}
		return c.Next()
	}
}
