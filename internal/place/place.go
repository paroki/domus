package place

import (
	"context"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/org"
	"github.com/paroki/domus/internal/place/domain"
	"github.com/paroki/domus/internal/place/handler"
	"github.com/paroki/domus/internal/place/repo"
	"github.com/paroki/domus/internal/place/service"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/user"
)

// PermPlaces is the Casbin permission resource for places.
var PermPlaces = authz.Permission("place", "places")

// Place is the public DTO representation of a Place.
type Place = domain.PlaceResponse

// Feature is the public facade for the place feature.
type Feature struct {
	service *service.Service
	handler *handler.Handler
	users   *user.Feature
}

type orgReaderAdapter struct {
	orgs *org.Feature
}

func (a orgReaderAdapter) GetOrganization(ctx context.Context, parokiID, orgID uuid.UUID) (*service.OrgInfo, error) {
	o, err := a.orgs.GetOrganization(ctx, parokiID, orgID)
	if err != nil {
		return nil, err
	}
	return &service.OrgInfo{
		ID:    o.ID,
		Code:  o.Slug,
		Name:  o.Name,
		Jenis: o.Jenis,
	}, nil
}

func (a orgReaderAdapter) IsMember(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	return a.orgs.IsMember(ctx, orgID, userID)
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
			ID:    o.ID,
			Code:  o.Slug,
			Name:  o.Name,
			Jenis: o.Jenis,
		})
	}
	return out, nil
}

// New constructs the place Feature.
func New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature, orgs *org.Feature) *Feature {
	r := repo.New(db)
	var orgReader service.OrgReader
	if orgs != nil {
		orgReader = orgReaderAdapter{orgs: orgs}
	}
	svc := service.New(r, enforcer, orgReader)
	h := handler.New(svc)
	return &Feature{
		service: svc,
		handler: h,
		users:   users,
	}
}

// Register mounts /places routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.users.AuthenticateMiddleware(),
		f.users.RequireAuth(),
		requireTenantMiddleware(),
		f.users.Require(PermPlaces, authz.ActionRead),
	)
}

// RegisterPermissions registers place feature policies with the Casbin enforcer.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	policies := []struct {
		role string
		act  authz.Action
	}{
		{user.RoleUser, authz.ActionRead},
		{tenant.RoleParokiAdmin, authz.ActionRead},
		{tenant.RoleParokiAdmin, authz.ActionWrite},
		{org.RoleMember, authz.ActionRead},
		{org.RoleAdmin, authz.ActionRead},
		{org.RoleAdmin, authz.ActionWrite},
	}
	for _, p := range policies {
		if err := e.AddPermissionForRole(ctx, p.role, authz.DomainGlobal, PermPlaces, p.act); err != nil {
			return err
		}
	}
	return nil
}

// IsOrgInUse reports whether any non-deleted Place references orgID.
func (f *Feature) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return f.service.IsOrgInUse(ctx, orgID)
}

// SetEventInUseChecker wires a callback checking whether a place is referenced by active events.
func (f *Feature) SetEventInUseChecker(fn func(ctx context.Context, parokiID, placeID uuid.UUID) (bool, error)) {
	f.service.SetEventInUseChecker(fn)
}

// GetPlaceForEvent returns a Place in the caller's active paroki, optionally including soft-deleted rows.
func (f *Feature) GetPlaceForEvent(ctx context.Context, p authx.Principal, placeID uuid.UUID, includeDeleted bool) (Place, error) {
	return f.service.GetPlaceForEvent(ctx, p, placeID, includeDeleted)
}

// SetMapHTTPClient overrides the HTTP client used by ResolveMapURL (intended for tests).
func (f *Feature) SetMapHTTPClient(c *http.Client) {
	f.service.SetMapHTTPClient(c)
}

func requireTenantMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if _, err := user.RequireTenant(c.Context()); err != nil {
			return err
		}
		return c.Next()
	}
}
