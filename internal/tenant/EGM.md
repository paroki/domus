# tenant

## Overview
Facade package for the Domus tenant feature, wiring together multi-tenant workspace management (keuskupan and paroki scopes), tenant memberships, parish territorial units (`Wilayah` and `Lingkungan`), Casbin role/permission registration, read-only MCP tools, and cross-feature helper methods.

## Interface
- `[tenant.go:Tenant]`, `[tenant.go:TenantMember]`, `[tenant.go:Wilayah]`, `[tenant.go:Lingkungan]` - Read-only DTO type aliases re-exported for downstream features.
- `[tenant.go:RoleKeuskupanAdmin]`, `[tenant.go:RoleParokiAdmin]`, `[tenant.go:PermManage]`, `[tenant.go:PermTeritorial]` - Feature-owned Casbin role and resource permission identifiers (`tenant:keuskupan-admin`, `tenant:paroki-admin`, `tenant:manage`, `tenant:teritorial`).
- `[tenant.go:Feature]`, `[tenant.go:New]` - Feature facade struct and constructor wiring `repo`, `service`, `handler`, `authz.Enforcer`, `user.Feature`, and `ref.Feature`.
- `[tenant.go:Feature.Register]` - Mounts `/tenant/*` HTTP routes onto the Fiber `/api` router with auth, tenant, and read-permission middleware.
- `[tenant.go:Feature.RegisterPermissions]` - Registers `RoleKeuskupanAdmin`/`RoleParokiAdmin` descriptors and global Casbin policies for `user:super-admin`, `user:user`, `tenant:keuskupan-admin`, and `tenant:paroki-admin`.
- `[tenant.go:Feature.GetTenant]`, `[tenant.go:Feature.GetTenantByKeuskupanID]`, `[tenant.go:Feature.GetTenantByParokiID]`, `[tenant.go:Feature.GetParokiTimezone]`, `[tenant.go:Feature.HasActiveTenantForKeuskupan]`, `[tenant.go:Feature.HasActiveTenantForParoki]` - Cross-feature tenant lookup and status helpers.
- `[tenant.go:Feature.ValidateWilayahInParoki]`, `[tenant.go:Feature.ValidateLingkunganInParoki]` - Cross-feature parish territory validation helpers.
- `[tenant.go:Feature.EnsureKeuskupanMember]`, `[tenant.go:Feature.IsKeuskupanMember]`, `[tenant.go:Feature.EnsureParokiTenantMember]`, `[tenant.go:Feature.HasParokiTenantMember]`, `[tenant.go:Feature.ListTenantMembers]`, `[tenant.go:Feature.ListParokiTenantMembers]` - Cross-feature membership and directory helpers (implementing `user.ParokiTenantDirectory`).
- `[mcp.go:Feature.RegisterMCP]` - Registers read-only MCP tools `tenant_get_current`, `tenant_list_wilayah`, and `tenant_list_lingkungan` with input/output schemas (`TenantGetCurrentInput`, `MCPTenant`, `TenantListWilayahInput`, `MCPTenantWilayah`, `TenantListWilayahOutput`, `TenantListLingkunganInput`, `MCPTenantLingkungan`, `TenantListLingkunganOutput`).
- `./domain/README.md` - [domain](./domain/EGM.md): Tenant, membership, and territory DTOs and `errx` sentinel errors.
- `./handler/README.md` - [handler](./handler/EGM.md): Fiber v3 HTTP endpoints under `/api/tenant/*`.
- `./repo/README.md` - [repo](./repo/EGM.md): Ent persistence, transactions, cursor queries, and dependency checks.
- `./service/README.md` - [service](./service/EGM.md): Business logic, hierarchical RBAC, Casbin sync, and directory hydration.

## Invariants
- `[tenant.go:Feature.RegisterPermissions]` - No-ops when `enforcer == nil`; registers `RoleKeuskupanAdmin` (`RoleScopeKeuskupan`) and `RoleParokiAdmin` (`RoleScopeParoki`) before seeding `DomainGlobal` policies.
- `[mcp.go:Feature.RegisterMCP]` - Enforces authenticated `authx.Principal` (and active paroki tenant for `tenant_list_wilayah`/`tenant_list_lingkungan`) plus Casbin `ActionRead` checks on `PermManage` / `PermTeritorial`; clamps MCP `limit` via `normalizeMCPLimit` to `[1, 100]` (default `20`).

## Side Effects
- `[tenant.go:Feature.Register]` - Mounts HTTP routes on `fiber.Router`.
- `[tenant.go:Feature.RegisterPermissions]` - Registers role descriptors in memory and persists Casbin policies via `authz.Enforcer.AddPermissionForRole`.
- `[mcp.go:Feature.RegisterMCP]` - Registers three read-only tools on `*mcp.Server`.
- `[tenant.go:Feature.EnsureKeuskupanMember]`, `[tenant.go:Feature.EnsureParokiTenantMember]` - May create a `TenantMember` row (and lazily create an active paroki `Tenant` row) in the database.

## Verification
- Run: `go test ./internal/tenant/...`
