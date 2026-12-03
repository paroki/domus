package authz

import (
	"context"
	_ "embed"
	"fmt"
	"regexp"
	"sync"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

const (
	// DomainGlobal represents the wildcard global domain for shared policies.
	DomainGlobal = "*"
)

// Action represents a Casbin permission action.
type Action string

const (
	// ActionRead grants read access to a resource.
	ActionRead Action = "read"
	// ActionWrite grants write access to a resource.
	ActionWrite Action = "write"
)

var (
	//go:embed model.conf
	modelConf string

	kebabRe    = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	resourceRe = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
)

// RoleScope identifies the domain level where a role applies.
type RoleScope string

const (
	// RoleScopeGlobal applies across the entire application.
	RoleScopeGlobal RoleScope = "global"
	// RoleScopeKeuskupan applies within a specific keuskupan tenant.
	RoleScopeKeuskupan RoleScope = "keuskupan"
	// RoleScopeParoki applies within a specific paroki tenant.
	RoleScopeParoki RoleScope = "paroki"
	// RoleScopeOrg applies within a specific organization.
	RoleScopeOrg RoleScope = "org"
)

// RoleDescriptor describes a self-registered application role for API and UI discovery.
type RoleDescriptor struct {
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Scope       RoleScope `json:"scope"`
	Description string    `json:"description"`
}

// PermissionFeature is implemented by feature facades that register their own Casbin permissions.
type PermissionFeature interface {
	RegisterPermissions(ctx context.Context, e *Enforcer) error
}

// Enforcer wraps Casbin with Domus domain-hierarchy helpers.
type Enforcer struct {
	inner     *casbin.Enforcer
	mu        sync.RWMutex
	roles     []RoleDescriptor
	roleIndex map[string]int
}

// UserSubject formats a user UUID as a Casbin subject ("user:<uuid>").
func UserSubject(userID uuid.UUID) string {
	return "user:" + userID.String()
}

// KeuskupanDomain formats a keuskupan UUID as a Casbin domain ("keuskupan:<uuid>").
func KeuskupanDomain(keuskupanID uuid.UUID) string {
	return "keuskupan:" + keuskupanID.String()
}

// ParokiDomain formats a paroki UUID as a Casbin domain ("paroki:<uuid>").
func ParokiDomain(parokiID uuid.UUID) string {
	return "paroki:" + parokiID.String()
}

// OrgDomain formats an organization UUID as a Casbin domain ("org:<uuid>").
func OrgDomain(orgID uuid.UUID) string {
	return "org:" + orgID.String()
}

// Role formats and validates a feature-scoped role ("<feature>:<kebab-role>").
func Role(feature, role string) string {
	if !kebabRe.MatchString(feature) || !kebabRe.MatchString(role) {
		panic(fmt.Sprintf("authz.Role: invalid <feature>:<kebab-role> (%q, %q)", feature, role))
	}
	return feature + ":" + role
}

// Permission formats and validates a feature-scoped resource ("<feature>:<resource>").
func Permission(feature, resource string) string {
	if !kebabRe.MatchString(feature) || !resourceRe.MatchString(resource) {
		panic(fmt.Sprintf("authz.Permission: invalid <feature>:<resource> (%q, %q)", feature, resource))
	}
	return feature + ":" + resource
}

// NewEnforcer creates a Casbin enforcer persisted via Ent's CasbinRule table.
func NewEnforcer(client *ent.Client) (*Enforcer, error) {
	m, err := model.NewModelFromString(modelConf)
	if err != nil {
		return nil, fmt.Errorf("parse casbin model: %w", err)
	}
	e, err := casbin.NewEnforcer(m, NewEntAdapter(client))
	if err != nil {
		return nil, fmt.Errorf("create casbin enforcer: %w", err)
	}
	return &Enforcer{inner: e, roleIndex: make(map[string]int)}, nil
}

// NewMemoryEnforcer creates an in-memory Casbin enforcer for unit tests.
func NewMemoryEnforcer() (*Enforcer, error) {
	m, err := model.NewModelFromString(modelConf)
	if err != nil {
		return nil, fmt.Errorf("parse casbin model: %w", err)
	}
	e, err := casbin.NewEnforcer(m)
	if err != nil {
		return nil, fmt.Errorf("create memory casbin enforcer: %w", err)
	}
	return &Enforcer{inner: e, roleIndex: make(map[string]int)}, nil
}

// RegisterRole records a RoleDescriptor in registration order, deduplicated by Code.
func (e *Enforcer) RegisterRole(desc RoleDescriptor) {
	if desc.Code == "" {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.roleIndex == nil {
		e.roleIndex = make(map[string]int)
	}
	if idx, exists := e.roleIndex[desc.Code]; exists {
		e.roles[idx] = desc
		return
	}
	e.roleIndex[desc.Code] = len(e.roles)
	e.roles = append(e.roles, desc)
}

// Roles returns all registered RoleDescriptors in registration order.
func (e *Enforcer) Roles() []RoleDescriptor {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]RoleDescriptor, len(e.roles))
	copy(out, e.roles)
	return out
}

// RolesByScope returns registered RoleDescriptors matching scope in registration order.
func (e *Enforcer) RolesByScope(scope RoleScope) []RoleDescriptor {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]RoleDescriptor, 0, len(e.roles))
	for _, r := range e.roles {
		if r.Scope == scope {
			out = append(out, r)
		}
	}
	return out
}

// IsAssignableSpecialistRole reports whether code is registered in scope and not in excluded.
func (e *Enforcer) IsAssignableSpecialistRole(code string, scope RoleScope, excluded ...string) bool {
	if code == "" {
		return false
	}
	for _, ex := range excluded {
		if code == ex {
			return false
		}
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	idx, ok := e.roleIndex[code]
	if !ok {
		return false
	}
	return e.roles[idx].Scope == scope
}

// DescribeRoles resolves a list of role codes to their registered RoleDescriptors.
func (e *Enforcer) DescribeRoles(codes []string) []RoleDescriptor {
	if len(codes) == 0 {
		return nil
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]RoleDescriptor, 0, len(codes))
	seen := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		if _, dup := seen[code]; dup {
			continue
		}
		seen[code] = struct{}{}
		if idx, ok := e.roleIndex[code]; ok {
			out = append(out, e.roles[idx])
		}
	}
	return out
}

// RegisterFeatures calls RegisterPermissions on every feature implementing PermissionFeature.
func RegisterFeatures(ctx context.Context, e *Enforcer, features ...any) error {
	for _, f := range features {
		pf, ok := f.(PermissionFeature)
		if !ok {
			continue
		}
		if err := pf.RegisterPermissions(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

// Enforce checks whether sub is allowed to perform act on obj within dom.
func (e *Enforcer) Enforce(sub, dom, obj string, act Action) (bool, error) {
	return e.inner.Enforce(sub, dom, obj, string(act))
}

// HasRoleInDomain reports whether sub holds role directly in dom.
func (e *Enforcer) HasRoleInDomain(sub, role, dom string) (bool, error) {
	return e.inner.HasGroupingPolicy(sub, role, dom)
}

// HasRoleInAnyDomain reports whether sub holds role in any domain.
func (e *Enforcer) HasRoleInAnyDomain(sub, role string) (bool, error) {
	policies, err := e.inner.GetFilteredGroupingPolicy(0, sub, role)
	if err != nil {
		return false, err
	}
	return len(policies) > 0, nil
}

// RolesForUserInDomain returns all roles held by sub within dom.
func (e *Enforcer) RolesForUserInDomain(sub, dom string) ([]string, error) {
	roles := e.inner.GetRolesForUserInDomain(sub, dom)
	if roles == nil {
		return []string{}, nil
	}
	return roles, nil
}

// UsersForRoleInDomain returns all subjects holding role within dom.
func (e *Enforcer) UsersForRoleInDomain(role, dom string) ([]string, error) {
	users := e.inner.GetUsersForRoleInDomain(role, dom)
	if users == nil {
		return []string{}, nil
	}
	return users, nil
}

// AssignRole assigns role to sub in dom.
func (e *Enforcer) AssignRole(_ context.Context, sub, role, dom string) error {
	_, err := e.inner.AddGroupingPolicy(sub, role, dom)
	return err
}

// RevokeRole revokes role from sub in dom.
func (e *Enforcer) RevokeRole(_ context.Context, sub, role, dom string) error {
	_, err := e.inner.RemoveGroupingPolicy(sub, role, dom)
	return err
}

// AddPermissionForRole grants role permission to perform act on obj within dom.
func (e *Enforcer) AddPermissionForRole(_ context.Context, role, dom, obj string, act Action) error {
	_, err := e.inner.AddPolicy(role, dom, obj, string(act))
	return err
}

// Require returns a Fiber middleware enforcing that the authenticated principal
// has permission to perform act on obj within the resolved domain (defaulting to DomainGlobal).
func (e *Enforcer) Require(obj string, act Action, domFn ...func(fiber.Ctx) (string, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		p, ok := authx.UserContext(c.Context())
		if !ok || p.UserID == uuid.Nil {
			return httpx.Unauthorized("authentication required")
		}

		dom := DomainGlobal
		if len(domFn) > 0 && domFn[0] != nil {
			var err error
			dom, err = domFn[0](c)
			if err != nil {
				return err
			}
		}

		allowed, err := e.Enforce(p.Subject(), dom, obj, act)
		if err != nil {
			return httpx.InternalError(err)
		}
		if !allowed {
			return httpx.Forbidden("insufficient permissions")
		}
		return c.Next()
	}
}
