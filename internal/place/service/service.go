package service

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/place/repo"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
)

const roleParokiAdmin = "tenant:paroki-admin"

// OrgInfo summarizes an organization for place ownership enrichment.
type OrgInfo struct {
	ID    uuid.UUID
	Code  string
	Name  string
	Jenis string
}

// OrgReader provides organization membership and admin checks without importing internal/org.
type OrgReader interface {
	GetOrganization(ctx context.Context, parokiID, orgID uuid.UUID) (*OrgInfo, error)
	IsMember(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
	IsAdmin(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
	ListUserOrgs(ctx context.Context, parokiID, userID uuid.UUID) ([]OrgInfo, error)
}

// EventInUseChecker reports whether a place is referenced by any active event in parokiID.
type EventInUseChecker func(ctx context.Context, parokiID, placeID uuid.UUID) (bool, error)

// Service implements place business logic and authorization.
type Service struct {
	repo              *repo.Repository
	enforcer          *authz.Enforcer
	orgs              OrgReader
	eventInUseChecker EventInUseChecker
	mapHTTPClient     *http.Client
}

// New constructs a Place Service.
func New(r *repo.Repository, enforcer *authz.Enforcer, orgs OrgReader) *Service {
	return &Service{
		repo:          r,
		enforcer:      enforcer,
		orgs:          orgs,
		mapHTTPClient: newSafeMapHTTPClient(),
	}
}

// SetEventInUseChecker wires a callback checking if a place is referenced by active events.
func (s *Service) SetEventInUseChecker(fn EventInUseChecker) {
	s.eventInUseChecker = fn
}

// SetMapHTTPClient overrides the HTTP client used by ResolveMapURL (intended for tests).
func (s *Service) SetMapHTTPClient(c *http.Client) {
	if c != nil {
		s.mapHTTPClient = c
	}
}

func (s *Service) isParokiAdmin(ctx context.Context, p authx.Principal) (bool, error) {
	if s.enforcer == nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleParokiAdmin, authz.ParokiDomain(p.ParokiID))
}

func (s *Service) isOrgAdmin(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	if s.orgs == nil {
		return false, nil
	}
	return s.orgs.IsAdmin(ctx, orgID, userID)
}

func (s *Service) isOrgMember(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	if s.orgs == nil {
		return false, nil
	}
	return s.orgs.IsMember(ctx, orgID, userID)
}

func (s *Service) isAnyOrgAdminInParoki(ctx context.Context, p authx.Principal) (bool, error) {
	if s.orgs == nil {
		return false, nil
	}
	orgs, err := s.orgs.ListUserOrgs(ctx, p.ParokiID, p.UserID)
	if err != nil {
		return false, err
	}
	for _, o := range orgs {
		ok, err := s.orgs.IsAdmin(ctx, o.ID, p.UserID)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}
