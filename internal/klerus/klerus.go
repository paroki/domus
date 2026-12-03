package klerus

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/klerus/domain"
	"github.com/paroki/domus/internal/klerus/handler"
	"github.com/paroki/domus/internal/klerus/repo"
	"github.com/paroki/domus/internal/klerus/service"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/user"
)

// Re-export cross-feature DTOs and permission constant.
type (
	Klerus          = domain.KlerusResponse
	KlerusPenugasan = domain.KlerusPenugasanResponse
)

// PermKlerus is the single Casbin resource permission for the klerus feature.
var PermKlerus = domain.PermKlerus

// Feature wires clergy profiles, assignments, and Rafael MCP tools.
type Feature struct {
	service  *service.Service
	handler  *handler.Handler
	enforcer *authz.Enforcer
	users    *user.Feature
}

// New constructs the klerus Feature.
func New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature, refFeature *ref.Feature) *Feature {
	r := repo.New(db)
	var refPort service.RefPort
	if refFeature != nil {
		refPort = refFeature
	}
	svc := service.New(r, enforcer, refPort)
	h := handler.New(svc)
	return &Feature{
		service:  svc,
		handler:  h,
		enforcer: enforcer,
		users:    users,
	}
}

// Register mounts /klerus routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.users.AuthenticateMiddleware(),
		f.users.RequireAuth(),
		f.users.Require(PermKlerus, authz.ActionRead),
	)
}

// RegisterPermissions registers klerus policies on existing Casbin roles.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	policies := []struct {
		role string
		act  authz.Action
	}{
		{user.RoleUser, authz.ActionRead},
		{user.RoleSuperAdmin, authz.ActionRead},
		{user.RoleSuperAdmin, authz.ActionWrite},
		{"tenant:keuskupan-admin", authz.ActionRead},
		{"tenant:keuskupan-admin", authz.ActionWrite},
		{"tenant:paroki-admin", authz.ActionRead},
		{"tenant:paroki-admin", authz.ActionWrite},
	}
	for _, p := range policies {
		if err := e.AddPermissionForRole(ctx, p.role, authz.DomainGlobal, PermKlerus, p.act); err != nil {
			return err
		}
	}
	return nil
}

// GetKlerus returns a single non-deleted Klerus by ID for cross-feature consumers.
func (f *Feature) GetKlerus(ctx context.Context, id uuid.UUID) (Klerus, error) {
	return f.service.GetKlerus(ctx, id)
}

// IsKeuskupanInUseByKlerus reports whether keuskupanID is referenced by any non-deleted klerus or assignment.
func (f *Feature) IsKeuskupanInUseByKlerus(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return f.service.IsKeuskupanInUseByKlerus(ctx, keuskupanID)
}

// IsKevikepanInUseByKlerus reports whether kevikepanID is referenced by any non-deleted klerus assignment.
func (f *Feature) IsKevikepanInUseByKlerus(ctx context.Context, kevikepanID uuid.UUID) (bool, error) {
	return f.service.IsKevikepanInUseByKlerus(ctx, kevikepanID)
}

// IsParokiInUseByKlerus reports whether parokiID is referenced by any non-deleted klerus assignment.
func (f *Feature) IsParokiInUseByKlerus(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	return f.service.IsParokiInUseByKlerus(ctx, parokiID)
}

// IsKongregasiInUseByKlerus reports whether kongregasi code is referenced by any non-deleted klerus.
func (f *Feature) IsKongregasiInUseByKlerus(ctx context.Context, code string) (bool, error) {
	return f.service.IsKongregasiInUseByKlerus(ctx, code)
}

// IsLookupInUse reports whether a ref lookup row is referenced by any non-deleted klerus.
func (f *Feature) IsLookupInUse(ctx context.Context, parokiID *uuid.UUID, category, code string) (bool, error) {
	if parokiID != nil || category != "kongregasi" {
		return false, nil
	}
	return f.service.IsKongregasiInUseByKlerus(ctx, code)
}
