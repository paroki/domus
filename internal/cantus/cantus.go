package cantus

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/cantus/handler"
	"github.com/paroki/domus/internal/cantus/repo"
	"github.com/paroki/domus/internal/cantus/service"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/internal/user"
)

// Setting keys for cantus S3 object storage configuration.
const (
	SettingS3Endpoint        = "storage.s3.endpoint"
	SettingS3Region          = "storage.s3.region"
	SettingS3Bucket          = "storage.s3.bucket"
	SettingS3AccessKeyID     = "storage.s3.access_key_id"
	SettingS3SecretAccessKey = "storage.s3.secret_access_key"
	SettingS3PublicBaseURL   = "storage.s3.public_base_url"
)

// Re-export cross-feature DTOs and constants.
type (
	Cantus                = domain.CantusResponse
	CantusMedia           = domain.CantusMedia
	PartiturExtractInput  = domain.PartiturExtractInput
	PartiturExtractOutput = domain.PartiturExtractOutput
	ExtractedCantusDraft  = domain.ExtractedCantusDraft
	PartiturExtractor     = domain.PartiturExtractor
)

// Feature-owned Casbin role and resource permission constants.
var (
	RoleAdmin  = domain.RoleAdmin
	PermCantus = domain.PermCantus
)

// Feature wires the global cross-parish cantus catalog.
type Feature struct {
	service  *service.Service
	handler  *handler.Handler
	enforcer *authz.Enforcer
	users    *user.Feature
}

// New constructs the cantus Feature.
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

// Register mounts /cantus routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.users.AuthenticateMiddleware(),
		f.users.RequireAuth(),
		f.users.Require(PermCantus, authz.ActionRead),
		f.requireWriteMiddleware(),
	)
}

func (f *Feature) requireWriteMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		p, ok := user.UserContext(c.Context())
		if !ok || p.UserID == uuid.Nil || f.enforcer == nil {
			return domain.ErrCantusForbidden
		}
		allowed, err := f.enforcer.Enforce(authz.UserSubject(p.UserID), authz.DomainGlobal, PermCantus, authz.ActionWrite)
		if err != nil {
			return err
		}
		if !allowed {
			return domain.ErrCantusForbidden
		}
		return c.Next()
	}
}

// RegisterPermissions registers cantus feature roles and policies with the Casbin enforcer.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	e.RegisterRole(authz.RoleDescriptor{
		Code:        RoleAdmin,
		Name:        "Admin Nyanyian",
		Scope:       authz.RoleScopeGlobal,
		Description: "Mengelola inventaris lagu, mazmur, dan BPI global lintas-paroki.",
	})
	policies := []struct {
		role string
		act  authz.Action
	}{
		{user.RoleUser, authz.ActionRead},
		{RoleAdmin, authz.ActionRead},
		{RoleAdmin, authz.ActionWrite},
	}
	for _, p := range policies {
		if err := e.AddPermissionForRole(ctx, p.role, authz.DomainGlobal, PermCantus, p.act); err != nil {
			return err
		}
	}
	return nil
}

// GetCantus returns a single non-deleted Cantus entry by ID for cross-feature consumers.
func (f *Feature) GetCantus(ctx context.Context, id uuid.UUID) (Cantus, error) {
	return f.service.Get(ctx, uuid.Nil, id)
}

// SetInUseChecker registers a callback checked before soft-deleting a cantus entry.
func (f *Feature) SetInUseChecker(fn func(ctx context.Context, cantusID uuid.UUID) (bool, error)) {
	f.service.SetInUseChecker(fn)
}

// SetPartiturExtractor wires the AI vision PDF partitur extractor into the cantus service.
func (f *Feature) SetPartiturExtractor(e PartiturExtractor) {
	f.service.SetPartiturExtractor(e)
}

// RegisterSettings registers S3 Storage descriptors and a hot-reload listener on s.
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
		Description: "Nama bucket S3 tempat berkas media Cantus disimpan.",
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
