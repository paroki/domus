package ref

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/ref/domain"
	"github.com/paroki/domus/internal/ref/handler"
	"github.com/paroki/domus/internal/ref/repo"
	"github.com/paroki/domus/internal/ref/service"
	"github.com/paroki/domus/internal/user"
)

// Re-export read-only DTO types for downstream features.
type (
	Keuskupan = domain.KeuskupanResponse
	Kevikepan = domain.KevikepanResponse
	Kota      = domain.KotaResponse
	Kecamatan = domain.KecamatanResponse
	Kelurahan = domain.KelurahanResponse
	Paroki    = domain.ParokiResponse
	Lookup    = domain.LookupResponse
)

// Feature-owned Casbin roles and resource permissions.
var (
	PermKeuskupan  = authz.Permission("ref", "keuskupan")
	PermKevikepan  = authz.Permission("ref", "kevikepan")
	PermSipil      = authz.Permission("ref", "sipil")
	PermParoki     = authz.Permission("ref", "paroki")
	PermMasterData = authz.Permission("ref", "master-data")
)

// Feature wires reference master data (dioceses, parishes, lookups) and cross-feature helpers.
type Feature struct {
	service  *service.Service
	handler  *handler.Handler
	enforcer *authz.Enforcer
	users    *user.Feature
}

// New constructs the ref Feature.
func New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature) *Feature {
	r := repo.New(db)
	svc := service.New(r, enforcer)
	h := handler.New(svc)
	return &Feature{
		service:  svc,
		handler:  h,
		enforcer: enforcer,
		users:    users,
	}
}

// Register mounts /ref/* routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.users.AuthenticateMiddleware(),
		f.users.RequireAuth(),
		f.users.Require(PermKeuskupan, authz.ActionRead),
		f.users.Require(PermKeuskupan, authz.ActionWrite),
		f.users.Require(PermKevikepan, authz.ActionRead),
		f.users.Require(PermSipil, authz.ActionRead),
		f.users.Require(PermSipil, authz.ActionWrite),
		f.users.Require(PermParoki, authz.ActionRead),
		f.users.Require(PermMasterData, authz.ActionRead),
	)
}

// RegisterPermissions registers ref feature policies with the Casbin enforcer.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	policies := []struct {
		role string
		perm string
		act  authz.Action
	}{
		{user.RoleSuperAdmin, PermKeuskupan, authz.ActionRead},
		{user.RoleSuperAdmin, PermKeuskupan, authz.ActionWrite},
		{user.RoleSuperAdmin, PermKevikepan, authz.ActionRead},
		{user.RoleSuperAdmin, PermKevikepan, authz.ActionWrite},
		{user.RoleSuperAdmin, PermSipil, authz.ActionRead},
		{user.RoleSuperAdmin, PermSipil, authz.ActionWrite},
		{user.RoleSuperAdmin, PermParoki, authz.ActionRead},
		{user.RoleSuperAdmin, PermParoki, authz.ActionWrite},
		{user.RoleSuperAdmin, PermMasterData, authz.ActionRead},
		{user.RoleSuperAdmin, PermMasterData, authz.ActionWrite},
		{user.RoleUser, PermKeuskupan, authz.ActionRead},
		{user.RoleUser, PermKevikepan, authz.ActionRead},
		{user.RoleUser, PermSipil, authz.ActionRead},
		{user.RoleUser, PermParoki, authz.ActionRead},
		{user.RoleUser, PermMasterData, authz.ActionRead},
		{"tenant:keuskupan-admin", PermKeuskupan, authz.ActionRead},
		{"tenant:keuskupan-admin", PermKeuskupan, authz.ActionWrite},
		{"tenant:keuskupan-admin", PermKevikepan, authz.ActionRead},
		{"tenant:keuskupan-admin", PermKevikepan, authz.ActionWrite},
		{"tenant:keuskupan-admin", PermParoki, authz.ActionRead},
		{"tenant:keuskupan-admin", PermParoki, authz.ActionWrite},
		{"tenant:keuskupan-admin", PermMasterData, authz.ActionRead},
		{"tenant:keuskupan-admin", PermMasterData, authz.ActionWrite},
		{"tenant:paroki-admin", PermMasterData, authz.ActionRead},
		{"tenant:paroki-admin", PermMasterData, authz.ActionWrite},
	}
	for _, p := range policies {
		if err := e.AddPermissionForRole(ctx, p.role, authz.DomainGlobal, p.perm, p.act); err != nil {
			return err
		}
	}
	return nil
}

// KlerusInUseChecker reports whether reference entities or kongregasi codes are referenced by klerus records.
type KlerusInUseChecker = service.KlerusInUseChecker

// LookupInUseChecker reports whether a lookup (parokiID, category, code) is still referenced by a feature.
type LookupInUseChecker = service.LookupInUseChecker

// RegisterLookupInUseChecker registers a feature callback checked before soft-deleting a Lookup.
func (f *Feature) RegisterLookupInUseChecker(fn LookupInUseChecker) {
	f.service.RegisterLookupInUseChecker(fn)
}

// SetS3Client wires or hot-reloads the S3 client used for parish logo/cover uploads and URL resolution.
func (f *Feature) SetS3Client(c *s3x.Client) {
	f.service.SetS3Client(c)
}

// GetKeuskupan returns a non-deleted Keuskupan by ID.
func (f *Feature) GetKeuskupan(ctx context.Context, id uuid.UUID) (*Keuskupan, error) {
	res, err := f.service.GetKeuskupan(ctx, id)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// GetKevikepan returns a non-deleted Kevikepan by ID.
func (f *Feature) GetKevikepan(ctx context.Context, id uuid.UUID) (*Kevikepan, error) {
	res, err := f.service.GetKevikepan(ctx, id)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// ValidateKota returns a non-deleted Kota by ID.
func (f *Feature) ValidateKota(ctx context.Context, kotaID uuid.UUID) (*Kota, error) {
	return f.service.ValidateKota(ctx, kotaID)
}

// ValidateKecamatan returns a non-deleted Kecamatan if it belongs to kotaID.
func (f *Feature) ValidateKecamatan(ctx context.Context, kotaID, kecamatanID uuid.UUID) (*Kecamatan, error) {
	return f.service.ValidateKecamatan(ctx, kotaID, kecamatanID)
}

// ValidateKelurahan returns a non-deleted Kelurahan if it belongs to kecamatanID.
func (f *Feature) ValidateKelurahan(ctx context.Context, kecamatanID, kelurahanID uuid.UUID) (*Kelurahan, error) {
	return f.service.ValidateKelurahan(ctx, kecamatanID, kelurahanID)
}

// GetParoki returns a non-deleted Paroki by ID.
func (f *Feature) GetParoki(ctx context.Context, parokiID uuid.UUID) (*Paroki, error) {
	return f.service.GetParoki(ctx, parokiID)
}

// GetParokiByCode returns an active, non-deleted Paroki by code.
func (f *Feature) GetParokiByCode(ctx context.Context, code string) (*Paroki, error) {
	return f.service.GetParokiByCode(ctx, code)
}

// HasActiveLookup reports whether code is an active lookup in category for global or parokiID.
func (f *Feature) HasActiveLookup(ctx context.Context, parokiID uuid.UUID, category, code string) (bool, error) {
	return f.service.HasActiveLookup(ctx, parokiID, category, code)
}

// Bootstrap seeds default global reference lookups idempotently.
func (f *Feature) Bootstrap(ctx context.Context) error {
	return f.service.Bootstrap(ctx)
}

// SetKlerusInUseChecker registers a dependency checker called before soft-deleting referenced entities.
func (f *Feature) SetKlerusInUseChecker(c KlerusInUseChecker) {
	f.service.SetKlerusInUseChecker(c)
}

// SyncKeuskupanUskup writes through the active bishop display name onto Keuskupan.uskup.
func (f *Feature) SyncKeuskupanUskup(ctx context.Context, id uuid.UUID, uskup *string) error {
	return f.service.SyncKeuskupanUskup(ctx, id, uskup)
}

// SyncKevikepanVikep writes through the active vikep display name onto Kevikepan.vikep.
func (f *Feature) SyncKevikepanVikep(ctx context.Context, id uuid.UUID, vikep *string) error {
	return f.service.SyncKevikepanVikep(ctx, id, vikep)
}

// SyncParokiPastor writes through the active head pastor display name onto Paroki.pastor.
func (f *Feature) SyncParokiPastor(ctx context.Context, id uuid.UUID, pastor *string) error {
	return f.service.SyncParokiPastor(ctx, id, pastor)
}
