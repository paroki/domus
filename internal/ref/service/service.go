package service

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/ref/domain"
	"github.com/paroki/domus/internal/ref/repo"
)

const (
	roleSuperAdmin        = "user:super-admin"
	roleTenantParokiAdmin = "tenant:paroki-admin"
	roleKeuskupanAdmin    = "tenant:keuskupan-admin"
)

var (
	codeRe       = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)
	lookupCodeRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	e164Re       = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)
)

// LookupInUseChecker reports whether a lookup (parokiID, category, code) is referenced by a downstream feature.
type LookupInUseChecker func(ctx context.Context, parokiID *uuid.UUID, category, code string) (bool, error)

// KlerusInUseChecker reports whether reference entities or kongregasi codes are referenced by klerus records.
type KlerusInUseChecker interface {
	IsKeuskupanInUseByKlerus(ctx context.Context, keuskupanID uuid.UUID) (bool, error)
	IsKevikepanInUseByKlerus(ctx context.Context, kevikepanID uuid.UUID) (bool, error)
	IsParokiInUseByKlerus(ctx context.Context, parokiID uuid.UUID) (bool, error)
	IsKongregasiInUseByKlerus(ctx context.Context, code string) (bool, error)
}

// Service implements business logic for keuskupan, paroki, lookups, and ref facade helpers.
type Service struct {
	repo           *repo.Repository
	enforcer       *authz.Enforcer
	klerusInUse    KlerusInUseChecker
	lookupCheckers []LookupInUseChecker
	s3Mu           sync.RWMutex
	s3Client       *s3x.Client
}

// SetS3Client wires or hot-reloads the S3 object storage client.
func (s *Service) SetS3Client(c *s3x.Client) {
	s.s3Mu.Lock()
	s.s3Client = c
	s.s3Mu.Unlock()
}

func (s *Service) getS3Client() *s3x.Client {
	s.s3Mu.RLock()
	c := s.s3Client
	s.s3Mu.RUnlock()
	return c
}

// New constructs a ref Service.
func New(r *repo.Repository, enforcer *authz.Enforcer) *Service {
	return &Service{
		repo:     r,
		enforcer: enforcer,
	}
}

// SetKlerusInUseChecker registers the cross-feature dependency checker for klerus references.
func (s *Service) SetKlerusInUseChecker(c KlerusInUseChecker) {
	s.klerusInUse = c
}

// RegisterLookupInUseChecker registers a pluggable in-use checker invoked before deleting a Lookup.
func (s *Service) RegisterLookupInUseChecker(fn LookupInUseChecker) {
	if fn != nil {
		s.lookupCheckers = append(s.lookupCheckers, fn)
	}
}

func (s *Service) isSuperAdmin(p authx.Principal) bool {
	if slices.Contains(p.Roles, roleSuperAdmin) {
		return true
	}
	if s.enforcer == nil || p.UserID == uuid.Nil {
		return false
	}
	has, err := s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleSuperAdmin, authz.DomainGlobal)
	return err == nil && has
}

func (s *Service) isParokiAdmin(p authx.Principal, parokiID uuid.UUID) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || parokiID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleTenantParokiAdmin, authz.ParokiDomain(parokiID))
}

func (s *Service) isKeuskupanAdmin(p authx.Principal, keuskupanID uuid.UUID) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || keuskupanID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleKeuskupanAdmin, authz.KeuskupanDomain(keuskupanID))
}

func (s *Service) isKeuskupanAdminForParoki(ctx context.Context, p authx.Principal, parokiID uuid.UUID) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || parokiID == uuid.Nil {
		return false, nil
	}
	par, err := s.repo.FindParokiByID(ctx, parokiID)
	if err != nil {
		if ent.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return s.isKeuskupanAdmin(p, par.KeuskupanID)
}

func (s *Service) requireKeuskupanDirectoryWrite(p authx.Principal, keuskupanID uuid.UUID) error {
	if s.isSuperAdmin(p) {
		return nil
	}
	ok, err := s.isKeuskupanAdmin(p, keuskupanID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrRefForbidden
	}
	return nil
}

func normalizeSlug(raw string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if !codeRe.MatchString(norm) {
		return "", domain.ValidationError("slug", "INVALID_SLUG", "Slug must be 2-64 lowercase alphanumeric characters, hyphens, or underscores.")
	}
	return norm, nil
}

func normalizeCode(raw string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if !codeRe.MatchString(norm) {
		return "", domain.ValidationError("code", "INVALID_CODE", "Code must be 2-64 lowercase alphanumeric characters, hyphens, or underscores.")
	}
	return norm, nil
}

func normalizeLookupCode(raw string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if !lookupCodeRe.MatchString(norm) {
		return "", domain.ValidationError("code", "INVALID_CODE", "Code must be 1-64 lowercase alphanumeric characters, hyphens, or underscores.")
	}
	return norm, nil
}

func normalizePhone(raw string) (string, error) {
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(raw))
	if cleaned == "" {
		return "", nil
	}
	if strings.HasPrefix(cleaned, "0") {
		cleaned = "+62" + cleaned[1:]
	} else if strings.HasPrefix(cleaned, "62") && !strings.HasPrefix(cleaned, "+") {
		cleaned = "+" + cleaned
	}
	if !e164Re.MatchString(cleaned) {
		return "", domain.ValidationError("phone", "INVALID_PHONE", "Phone number must be a valid E.164 number.")
	}
	return cleaned, nil
}

func normalizeOptPhone(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	norm, err := normalizePhone(*raw)
	if err != nil {
		return nil, err
	}
	return &norm, nil
}

func normalizeEmail(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func normalizeOptEmail(raw *string) *string {
	if raw == nil {
		return nil
	}
	norm := normalizeEmail(*raw)
	return &norm
}

func trimOptString(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	return &trimmed
}
