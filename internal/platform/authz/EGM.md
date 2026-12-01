# authz

## Overview
Wraps Casbin v3 RBAC-with-domains authorization for Domus with an Ent-backed persistence adapter, embedded policy model (`model.conf`), role metadata registry, feature permission registration hook, and Fiber enforcement middleware.

## Interface
- `[authz.go:DomainGlobal]` - Wildcard global domain constant (`"*"`).
- `[authz.go:Action]`, `[authz.go:ActionRead]`, `[authz.go:ActionWrite]` - Casbin permission action type and constants (`"read"`, `"write"`).
- `[authz.go:RoleScope]`, `[authz.go:RoleScopeGlobal]`, `[authz.go:RoleScopeKeuskupan]`, `[authz.go:RoleScopeParoki]`, `[authz.go:RoleScopeOrg]` - Domain scope enum for role discovery.
- `[authz.go:RoleDescriptor]` - Metadata struct (`Code`, `Name`, `Scope`, `Description`) for registered roles.
- `[authz.go:PermissionFeature]` - Interface (`RegisterPermissions(ctx, e) error`) implemented by feature facades.
- `[authz.go:Enforcer]` - Thread-safe wrapper around `*casbin.Enforcer` and registered role descriptors.
- `[authz.go:UserSubject]`, `[authz.go:KeuskupanDomain]`, `[authz.go:ParokiDomain]`, `[authz.go:OrgDomain]` - Canonical Casbin subject and domain formatters.
- `[authz.go:Role]`, `[authz.go:Permission]` - Formatters validating `<feature>:<kebab-role>` and `<feature>:<resource>` naming.
- `[authz.go:NewEnforcer]`, `[authz.go:NewMemoryEnforcer]` - Constructors for Ent-backed and in-memory Casbin enforcers.
- `[authz.go:RegisterFeatures]` - Invokes `RegisterPermissions` on all passed values implementing `PermissionFeature`.
- `[authz.go:Enforcer.RegisterRole]`, `[authz.go:Enforcer.Roles]`, `[authz.go:Enforcer.DescribeRoles]` - Role metadata registration and lookup methods.
- `[authz.go:Enforcer.Enforce]`, `[authz.go:Enforcer.HasRoleInDomain]`, `[authz.go:Enforcer.HasRoleInAnyDomain]`, `[authz.go:Enforcer.RolesForUserInDomain]`, `[authz.go:Enforcer.UsersForRoleInDomain]` - Policy and role query methods.
- `[authz.go:Enforcer.AssignRole]`, `[authz.go:Enforcer.RevokeRole]`, `[authz.go:Enforcer.AddPermissionForRole]` - Grouping and permission mutation methods.
- `[authz.go:Enforcer.Require]` - Fiber middleware enforcing `(sub, dom, obj, act)` against the authenticated `authx.Principal`.
- `[adapter.go:EntAdapter]`, `[adapter.go:NewEntAdapter]` - Casbin `persist.Adapter` backed by Ent's `CasbinRule` table (`LoadPolicy`, `SavePolicy`, `AddPolicy`, `RemovePolicy`, `RemoveFilteredPolicy`).

## Invariants
- `[authz.go:Role]` - Panics if `feature` or `role` fails `^[a-z][a-z0-9-]*$`.
- `[authz.go:Permission]` - Panics if `feature` fails `^[a-z][a-z0-9-]*$` or `resource` fails `^[a-z][a-z0-9_-]*$`.
- `[authz.go:Enforcer.RegisterRole]` - Ignores empty `Code`, preserves registration order, and overwrites existing descriptors with the same `Code` under `mu`.
- `[authz.go:Enforcer.Require]` - Defaults domain to `DomainGlobal` (`"*"`) when `domFn` is omitted and returns 401 when `authx.Principal` is absent or 403 when `Enforce` denies.
- `[adapter.go:EntAdapter.SavePolicy]` - Replaces all `CasbinRule` rows atomically inside an Ent transaction.

## Side Effects
- `[adapter.go:EntAdapter.LoadPolicy]` - Queries all rows from the `CasbinRule` database table using `context.Background()`.
- `[adapter.go:EntAdapter.SavePolicy]` - Deletes all rows and bulk-inserts policies into `CasbinRule` within a DB transaction.
- `[adapter.go:EntAdapter.AddPolicy]`, `[adapter.go:EntAdapter.RemovePolicy]`, `[adapter.go:EntAdapter.RemoveFilteredPolicy]` - Inserts or deletes `CasbinRule` rows in the database.
- `[authz.go:Enforcer.AssignRole]`, `[authz.go:Enforcer.RevokeRole]`, `[authz.go:Enforcer.AddPermissionForRole]` - Mutates in-memory Casbin policy state and persists changes via the configured adapter.
- `[authz.go:Enforcer.RegisterRole]` - Acquires `Enforcer.mu` write lock to mutate the in-memory role registry.

## Verification
- Run: `go test ./internal/platform/authz`
