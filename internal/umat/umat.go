package umat

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/umat/domain"
	"github.com/paroki/domus/internal/umat/handler"
	"github.com/paroki/domus/internal/umat/repo"
	"github.com/paroki/domus/internal/umat/service"
	"github.com/paroki/domus/internal/user"
)

// Setting keys for umat encrypted identity document S3 storage.
const (
	SettingS3Endpoint        = "storage.s3.endpoint"
	SettingS3Region          = "storage.s3.region"
	SettingS3Bucket          = "storage.s3.bucket"
	SettingS3AccessKeyID     = "storage.s3.access_key_id"
	SettingS3SecretAccessKey = "storage.s3.secret_access_key"
	SettingS3PublicBaseURL   = "storage.s3.public_base_url"
)

// Re-export read-only DTO types for downstream features.
type UmatBasic = domain.UmatLookupItemResponse

// Feature-owned Casbin roles and resource permissions.
var (
	RoleAdmin    = domain.RoleAdmin
	PermKeluarga = domain.PermKeluarga
	PermUmat     = domain.PermUmat
)

// Option configures optional dependencies on the umat Feature.
type Option func(*options)

type options struct {
	tenants *tenant.Feature
}

// WithTenant wires the tenant.Feature for territory validation and parish membership checks.
func WithTenant(t *tenant.Feature) Option {
	return func(o *options) {
		o.tenants = t
	}
}

type tenantRefAdapter struct {
	refs    *ref.Feature
	tenants *tenant.Feature
}

func (a tenantRefAdapter) ValidateWilayahInParoki(ctx context.Context, parokiID, wilayahID uuid.UUID) (*tenant.Wilayah, error) {
	return a.tenants.ValidateWilayahInParoki(ctx, parokiID, wilayahID)
}

func (a tenantRefAdapter) ValidateLingkunganInParoki(ctx context.Context, parokiID, lingkunganID uuid.UUID) (*tenant.Lingkungan, error) {
	return a.tenants.ValidateLingkunganInParoki(ctx, parokiID, lingkunganID)
}

func (a tenantRefAdapter) ValidateKota(ctx context.Context, kotaID uuid.UUID) (*ref.Kota, error) {
	return a.refs.ValidateKota(ctx, kotaID)
}

func (a tenantRefAdapter) ValidateKecamatan(ctx context.Context, kotaID, kecamatanID uuid.UUID) (*ref.Kecamatan, error) {
	return a.refs.ValidateKecamatan(ctx, kotaID, kecamatanID)
}

func (a tenantRefAdapter) ValidateKelurahan(ctx context.Context, kecamatanID, kelurahanID uuid.UUID) (*ref.Kelurahan, error) {
	return a.refs.ValidateKelurahan(ctx, kecamatanID, kelurahanID)
}

func (a tenantRefAdapter) HasParokiTenantMember(ctx context.Context, parokiID, userID uuid.UUID) (bool, error) {
	return a.tenants.HasParokiTenantMember(ctx, parokiID, userID)
}

func (a tenantRefAdapter) GetKeuskupan(ctx context.Context, id uuid.UUID) (*ref.Keuskupan, error) {
	return a.refs.GetKeuskupan(ctx, id)
}

func (a tenantRefAdapter) GetParoki(ctx context.Context, parokiID uuid.UUID) (*ref.Paroki, error) {
	return a.refs.GetParoki(ctx, parokiID)
}

func (a tenantRefAdapter) HasActiveLookup(ctx context.Context, parokiID uuid.UUID, category, code string) (bool, error) {
	if a.refs == nil {
		return false, nil
	}
	return a.refs.HasActiveLookup(ctx, parokiID, category, code)
}

// Feature wires parishioner (umat) and household (keluarga) administration.
type Feature struct {
	service  *service.Service
	handler  *handler.Handler
	enforcer *authz.Enforcer
	users    *user.Feature
	refs     *ref.Feature
}

// New constructs the umat Feature.
func New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature, refs *ref.Feature, cipher *crypt.Cipher, opts ...Option) *Feature {
	var o options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	r := repo.New(db)
	var refReader service.RefReader
	if o.tenants != nil || refs != nil {
		refReader = tenantRefAdapter{refs: refs, tenants: o.tenants}
	}
	svc := service.New(r, enforcer, refReader, cipher)
	h := handler.New(svc)
	return &Feature{
		service:  svc,
		handler:  h,
		enforcer: enforcer,
		users:    users,
		refs:     refs,
	}
}

// Register mounts /umat routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.users.AuthenticateMiddleware(),
		f.users.RequireAuth(),
		requireTenantMiddleware(),
		f.users.Require(PermKeluarga, authz.ActionRead, parokiDomainFromContext),
		f.users.Require(PermKeluarga, authz.ActionWrite, parokiDomainFromContext),
		f.users.Require(PermUmat, authz.ActionRead, parokiDomainFromContext),
		f.users.Require(PermUmat, authz.ActionWrite, parokiDomainFromContext),
	)
}

// RegisterPermissions registers umat feature roles and policies with the Casbin enforcer.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	e.RegisterRole(authz.RoleDescriptor{
		Code:        RoleAdmin,
		Name:        "Admin Data Umat",
		Scope:       authz.RoleScopeParoki,
		Description: "Mengelola buku induk kartu keluarga, profil individu umat, dan riwayat sakramen paroki.",
	})
	policies := []struct {
		role string
		perm string
		act  authz.Action
	}{
		{RoleAdmin, PermKeluarga, authz.ActionRead},
		{RoleAdmin, PermKeluarga, authz.ActionWrite},
		{RoleAdmin, PermUmat, authz.ActionRead},
		{RoleAdmin, PermUmat, authz.ActionWrite},
	}
	for _, p := range policies {
		if err := e.AddPermissionForRole(ctx, p.role, authz.DomainGlobal, p.perm, p.act); err != nil {
			return err
		}
	}
	return nil
}

// RegisterSettings registers S3 Storage descriptors and hot-reload listener for encrypted identity documents.
func (f *Feature) RegisterSettings(s *setting.Store) {
	s.Register(setting.Descriptor{
		Key:         SettingS3Endpoint,
		Group:       "S3 Storage",
		Label:       "Endpoint URL",
		Description: "URL dasar endpoint S3 (MinIO, Cloudflare R2, AWS S3, Garage, atau SeaweedFS).",
		Secret:      false,
		Placeholder: "https://s3.example.com",
	})
	s.Register(setting.Descriptor{
		Key:          SettingS3Region,
		Group:        "S3 Storage",
		Label:        "Region",
		Description:  "Region S3 untuk penandatanganan SigV4.",
		Secret:       false,
		DefaultValue: "us-east-1",
		Placeholder:  "us-east-1",
	})
	s.Register(setting.Descriptor{
		Key:         SettingS3Bucket,
		Group:       "S3 Storage",
		Label:       "Bucket Name",
		Description: "Nama bucket S3 tempat berkas media dan dokumen terenkripsi disimpan.",
		Secret:      false,
		Placeholder: "domus-media",
	})
	s.Register(setting.Descriptor{
		Key:         SettingS3AccessKeyID,
		Group:       "S3 Storage",
		Label:       "Access Key ID",
		Description: "Access Key ID untuk autentikasi S3.",
		Secret:      false,
		Placeholder: "AKIA...",
	})
	s.Register(setting.Descriptor{
		Key:         SettingS3SecretAccessKey,
		Group:       "S3 Storage",
		Label:       "Secret Access Key",
		Description: "Secret Access Key untuk autentikasi S3 (disimpan terenkripsi).",
		Secret:      true,
		Placeholder: "••••••••",
	})
	s.Register(setting.Descriptor{
		Key:         SettingS3PublicBaseURL,
		Group:       "S3 Storage",
		Label:       "Public Base URL (Opsional)",
		Description: "URL publik CDN atau bucket jika media dapat diakses langsung tanpa presigned URL.",
		Secret:      false,
		Placeholder: "https://cdn.example.com",
	})

	s.OnChange(func(_ context.Context, values map[string]string) error {
		endpoint := strings.TrimSpace(values[SettingS3Endpoint])
		region := strings.TrimSpace(values[SettingS3Region])
		bucket := strings.TrimSpace(values[SettingS3Bucket])
		accessKeyID := strings.TrimSpace(values[SettingS3AccessKeyID])
		secretAccessKey := strings.TrimSpace(values[SettingS3SecretAccessKey])
		publicBaseURL := strings.TrimSpace(values[SettingS3PublicBaseURL])

		if endpoint == "" && bucket == "" && accessKeyID == "" && secretAccessKey == "" && publicBaseURL == "" {
			f.service.SetS3Client(nil)
			return nil
		}

		client, err := s3x.New(s3x.Config{
			Endpoint:        endpoint,
			Region:          region,
			Bucket:          bucket,
			AccessKeyID:     accessKeyID,
			SecretAccessKey: secretAccessKey,
			PublicBaseURL:   publicBaseURL,
			ForcePathStyle:  true,
		})
		if err != nil {
			return err
		}
		f.service.SetS3Client(client)
		return nil
	})
}

// SetS3Client sets the S3 client used for encrypted identity document storage.
func (f *Feature) SetS3Client(c *s3x.Client) {
	f.service.SetS3Client(c)
}

// IsLookupInUse reports whether a ref lookup row is referenced by any active Keluarga or Umat record.
func (f *Feature) IsLookupInUse(ctx context.Context, parokiID *uuid.UUID, category, code string) (bool, error) {
	return f.service.IsLookupInUse(ctx, parokiID, category, code)
}

// GetBasic returns a PII-free Umat summary by ID within parokiID.
func (f *Feature) GetBasic(ctx context.Context, parokiID, umatID uuid.UUID) (*UmatBasic, error) {
	return f.service.GetBasic(ctx, parokiID, umatID)
}

// GetByUserID returns a PII-free Umat summary linked to userID within parokiID, or (nil, nil) if none exists.
func (f *Feature) GetByUserID(ctx context.Context, parokiID, userID uuid.UUID) (*UmatBasic, error) {
	return f.service.GetByUserID(ctx, parokiID, userID)
}

// PreviewVerification checks whether extracted identity data matches an existing parishioner or conflicts with another user.
func (f *Feature) PreviewVerification(ctx context.Context, parokiID, userID uuid.UUID, extraction user.IdentityExtraction) (user.VerifyPreviewResult, error) {
	return f.service.PreviewVerification(ctx, parokiID, userID, extraction)
}

// VerifyAndSyncCensus re-validates reviewed identity data and syncs keluarga, umat, and encrypted documents in one transaction.
func (f *Feature) VerifyAndSyncCensus(ctx context.Context, in user.VerifyConfirmInput) (user.VerifyConfirmResult, error) {
	return f.service.VerifyAndSyncCensus(ctx, in)
}

// GetSelfProfile returns the caller's linked umat, keluarga, members, and document metadata.
func (f *Feature) GetSelfProfile(ctx context.Context, parokiID, userID uuid.UUID) (*user.SelfUmatProfile, error) {
	return f.service.GetSelfProfile(ctx, parokiID, userID)
}

// SetOrgInUseChecker registers a cross-feature callback checked before soft-deleting an Umat.
func (f *Feature) SetOrgInUseChecker(fn func(ctx context.Context, parokiID, umatID uuid.UUID) (bool, error)) {
	f.service.SetOrgInUseChecker(fn)
}

func requireTenantMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if _, err := user.RequireTenant(c.Context()); err != nil {
			return err
		}
		return c.Next()
	}
}

func parokiDomainFromContext(c fiber.Ctx) (string, error) {
	p, err := user.RequireTenant(c.Context())
	if err != nil {
		return "", err
	}
	return authz.ParokiDomain(p.ParokiID), nil
}
