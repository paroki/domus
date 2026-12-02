package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/crypt"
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
}

// Service implements business logic for the umat feature.
type Service struct {
	repo            *repo.Repository
	enforcer        *authz.Enforcer
	refs            RefReader
	cipher          *crypt.Cipher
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

// SetOrgInUseChecker registers an optional callback checked before soft-deleting an Umat.
func (s *Service) SetOrgInUseChecker(fn func(ctx context.Context, parokiID, umatID uuid.UUID) (bool, error)) {
	s.orgInUseChecker = fn
}
