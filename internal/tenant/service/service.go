package service

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/tenant/domain"
	"github.com/paroki/domus/internal/tenant/repo"
)

const (
	roleSuperAdmin     = "user:super-admin"
	roleKeuskupanAdmin = "tenant:keuskupan-admin"
	roleParokiAdmin    = "tenant:paroki-admin"
	roleUmatAdmin      = "umat:admin"
	roleLiturgiAdmin   = "liturgi:admin"
	defaultTimezone    = "Asia/Makassar"
)

var (
	codeRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)
	e164Re = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)
)

// RefKeuskupan holds minimal diocese metadata from internal/ref.
type RefKeuskupan struct {
	ID      uuid.UUID
	Kode    string
	Nama    string
	Alamat  *string
	Telepon *string
	Email   *string
	Website *string
}

// RefParoki holds minimal parish metadata from internal/ref.
type RefParoki struct {
	ID          uuid.UUID
	KeuskupanID uuid.UUID
	Kode        string
	Nama        string
	Alamat      *string
	Telepon     *string
	Email       *string
	Website     *string
}

// RefReader reads canonical ecclesiastical directory metadata from internal/ref.
type RefReader interface {
	GetKeuskupan(ctx context.Context, id uuid.UUID) (*RefKeuskupan, error)
	GetParoki(ctx context.Context, id uuid.UUID) (*RefParoki, error)
}

// UserEnsurer finds or creates a user by email/profile and returns their user ID.
type UserEnsurer interface {
	EnsureUser(ctx context.Context, email, name, phone, provider, subject string) (uuid.UUID, error)
}

// Service implements business logic for tenant workspaces, memberships, and parish territory.
type Service struct {
	repo     *repo.Repository
	enforcer *authz.Enforcer
	refs     RefReader
	users    UserEnsurer
}

// New constructs a tenant Service.
func New(r *repo.Repository, enforcer *authz.Enforcer, refs RefReader, users UserEnsurer) *Service {
	return &Service{
		repo:     r,
		enforcer: enforcer,
		refs:     refs,
		users:    users,
	}
}

// ValidateWilayahInParoki returns a non-deleted Wilayah if it belongs to parokiID.
func (s *Service) ValidateWilayahInParoki(ctx context.Context, parokiID, wilayahID uuid.UUID) (*domain.TenantWilayahResponse, error) {
	w, err := s.repo.FindWilayahInParoki(ctx, parokiID, wilayahID)
	if ent.IsNotFound(err) {
		return nil, domain.ErrWilayahNotFound
	}
	if err != nil {
		return nil, err
	}
	res := toWilayahResponse(w)
	return &res, nil
}

// ValidateLingkunganInParoki returns a non-deleted Lingkungan if it belongs to parokiID.
func (s *Service) ValidateLingkunganInParoki(ctx context.Context, parokiID, lingkunganID uuid.UUID) (*domain.TenantLingkunganResponse, error) {
	l, err := s.repo.FindLingkunganInParoki(ctx, parokiID, lingkunganID)
	if ent.IsNotFound(err) {
		return nil, domain.ErrLingkunganNotFound
	}
	if err != nil {
		return nil, err
	}
	res := toLingkunganResponse(l)
	return &res, nil
}

// CanManageParokiTerritory reports whether p may write wilayah/lingkungan for parokiID.
func (s *Service) CanManageParokiTerritory(ctx context.Context, p authx.Principal, parokiID uuid.UUID) (bool, error) {
	if s.isSuperAdmin(p) {
		return true, nil
	}
	if ok, err := s.isParokiAdmin(p, parokiID); err != nil || ok {
		return ok, err
	}
	t, err := s.repo.FindTenantByParokiID(ctx, parokiID)
	if err == nil {
		return s.isKeuskupanAdmin(p, t.KeuskupanID)
	}
	if !ent.IsNotFound(err) {
		return false, err
	}
	if s.refs != nil {
		pr, refErr := s.refs.GetParoki(ctx, parokiID)
		if refErr == nil && pr != nil {
			return s.isKeuskupanAdmin(p, pr.KeuskupanID)
		}
	}
	return false, nil
}

func (s *Service) isSuperAdmin(p authx.Principal) bool {
	if slices.Contains(p.Roles, roleSuperAdmin) {
		return true
	}
	if s.enforcer == nil || p.UserID == uuid.Nil {
		return false
	}
	ok, err := s.enforcer.HasRoleInDomain(p.Subject(), roleSuperAdmin, authz.DomainGlobal)
	return err == nil && ok
}

func (s *Service) isKeuskupanAdmin(p authx.Principal, keuskupanID uuid.UUID) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || keuskupanID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(p.Subject(), roleKeuskupanAdmin, authz.KeuskupanDomain(keuskupanID))
}

func (s *Service) isParokiAdmin(p authx.Principal, parokiID uuid.UUID) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || parokiID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(p.Subject(), roleParokiAdmin, authz.ParokiDomain(parokiID))
}

func (s *Service) isUmatAdmin(p authx.Principal, parokiID uuid.UUID) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || parokiID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(p.Subject(), roleUmatAdmin, authz.ParokiDomain(parokiID))
}

func (s *Service) isLiturgiAdmin(p authx.Principal, parokiID uuid.UUID) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || parokiID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(p.Subject(), roleLiturgiAdmin, authz.ParokiDomain(parokiID))
}

func (s *Service) canManageTenant(p authx.Principal, t *ent.Tenant) (bool, error) {
	if s.isSuperAdmin(p) {
		return true, nil
	}
	if ok, err := s.isKeuskupanAdmin(p, t.KeuskupanID); err != nil || ok {
		return ok, err
	}
	if t.ScopeType == tenant.ScopeTypeParoki && t.ParokiID != nil && *t.ParokiID != uuid.Nil {
		return s.isParokiAdmin(p, *t.ParokiID)
	}
	return false, nil
}

func normalizeKode(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, " ", "-")
	if !codeRe.MatchString(s) {
		return "", domain.ValidationError("kode", "INVALID_FORMAT", "Kode must be 2-64 lowercase alphanumeric characters, hyphens, or underscores.")
	}
	return s, nil
}

func normalizePhone(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", nil
	}
	var b strings.Builder
	for i, r := range s {
		if r == '+' && i == 0 {
			b.WriteRune(r)
			continue
		}
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	norm := b.String()
	if strings.HasPrefix(norm, "0") {
		norm = "+62" + norm[1:]
	} else if !strings.HasPrefix(norm, "+") && len(norm) > 0 {
		norm = "+" + norm
	}
	if !e164Re.MatchString(norm) {
		return "", domain.ValidationError("phone", "INVALID_FORMAT", "Phone must be a valid E.164 number.")
	}
	return norm, nil
}

func normalizeOptPhone(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		empty := ""
		return &empty, nil
	}
	norm, err := normalizePhone(trimmed)
	if err != nil {
		return nil, err
	}
	return &norm, nil
}

func normalizeEmail(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func trimOptString(raw *string) *string {
	if raw == nil {
		return nil
	}
	s := strings.TrimSpace(*raw)
	return &s
}

func guardNotLastTenantAdmin(ctx context.Context, txRepo *repo.Repository, tenantID uuid.UUID) error {
	count, err := txRepo.CountTenantAdmins(ctx, tenantID)
	if err != nil {
		return err
	}
	if count <= 1 {
		return domain.ErrLastAdminRequired
	}
	return nil
}
