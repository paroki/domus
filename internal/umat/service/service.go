package service

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/umat/repo"
)

// RefReader abstracts cross-feature reference validations from internal/ref and internal/tenant.
type RefReader interface {
	ValidateWilayahInParoki(ctx context.Context, parokiID, wilayahID uuid.UUID) (*tenant.Wilayah, error)
	ValidateLingkunganInParoki(ctx context.Context, parokiID, lingkunganID uuid.UUID) (*tenant.Lingkungan, error)
	ValidateKota(ctx context.Context, kotaID uuid.UUID) (*ref.Kota, error)
	ValidateKecamatan(ctx context.Context, kotaID, kecamatanID uuid.UUID) (*ref.Kecamatan, error)
	ValidateKelurahan(ctx context.Context, kecamatanID, kelurahanID uuid.UUID) (*ref.Kelurahan, error)
	HasParokiTenantMember(ctx context.Context, parokiID, userID uuid.UUID) (bool, error)
	GetKeuskupan(ctx context.Context, id uuid.UUID) (*ref.Keuskupan, error)
	GetParoki(ctx context.Context, parokiID uuid.UUID) (*ref.Paroki, error)
	HasActiveLookup(ctx context.Context, parokiID uuid.UUID, category, code string) (bool, error)
}

// Service implements business logic for the umat feature.
type Service struct {
	repo            *repo.Repository
	enforcer        *authz.Enforcer
	refs            RefReader
	cipher          *crypt.Cipher
	s3Mu            sync.RWMutex
	s3              *s3x.Client
	orgInUseChecker func(ctx context.Context, parokiID, umatID uuid.UUID) (bool, error)
}

// New constructs a umat Service.
func New(r *repo.Repository, enforcer *authz.Enforcer, refs RefReader, cipher *crypt.Cipher) *Service {
	return &Service{
		repo:     r,
		enforcer: enforcer,
		refs:     refs,
		cipher:   cipher,
	}
}

// SetS3Client replaces the S3 object storage client used for encrypted identity documents.
func (s *Service) SetS3Client(c *s3x.Client) {
	s.s3Mu.Lock()
	s.s3 = c
	s.s3Mu.Unlock()
}

func (s *Service) getS3Client() *s3x.Client {
	s.s3Mu.RLock()
	defer s.s3Mu.RUnlock()
	return s.s3
}

// SetOrgInUseChecker registers an optional callback checked before soft-deleting an Umat.
func (s *Service) SetOrgInUseChecker(fn func(ctx context.Context, parokiID, umatID uuid.UUID) (bool, error)) {
	s.orgInUseChecker = fn
}

// IsLookupInUse reports whether a ref lookup row is referenced by any active Keluarga or Umat record.
func (s *Service) IsLookupInUse(ctx context.Context, parokiID *uuid.UUID, category, code string) (bool, error) {
	return s.repo.IsLookupInUse(ctx, parokiID, category, code)
}
