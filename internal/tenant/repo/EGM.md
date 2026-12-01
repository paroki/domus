# tenant/repo

## Overview
Provides Ent-backed persistence for `Tenant`, `TenantMember`, `Wilayah`, and `Lingkungan` entities, including transactional execution (`WithTx`), soft-delete and reactivation queries, keyset cursor pagination, and referential-integrity dependency checks before deletion.

## Interface
- `[repo.go:Repository]`, `[repo.go:New]`, `[repo.go:Repository.WithTx]` - Ent repository wrapper and transaction helper.
- `[repo.go:Repository.FindUserByID]`, `[repo.go:Repository.FindUserByEmail]`, `[repo.go:Repository.SetUserDefaultParokiIfNil]`, `[repo.go:Repository.SetUserDefaultKeuskupanIfNil]` - User lookup and default tenant context setters.
- `[repo.go:Repository.FindWilayahInParoki]`, `[repo.go:Repository.FindLingkunganInParoki]`, `[repo.go:Repository.FindParokiByID]`, `[repo.go:Repository.EnsureActiveParokiTenant]` - Scoped territory/paroki lookups and lazy paroki tenant creation.
- `[tenant.go:TenantInput]` - Input struct for creating or reactivating a `Tenant`.
- `[tenant.go:Repository.SearchTenants]`, `[tenant.go:Repository.FindTenantByID]`, `[tenant.go:Repository.FindTenantByKeuskupanID]`, `[tenant.go:Repository.FindTenantByKeuskupanIDIncludeDeleted]`, `[tenant.go:Repository.FindTenantByParokiID]`, `[tenant.go:Repository.FindTenantByParokiIDIncludeDeleted]` - Tenant queries (active and include-deleted).
- `[tenant.go:Repository.CreateTenant]`, `[tenant.go:Repository.ReactivateTenant]`, `[tenant.go:Repository.UpdateTenant]`, `[tenant.go:Repository.SoftDeleteTenant]` - Tenant lifecycle mutations.
- `[tenant.go:Repository.HasParokiTenantsByKeuskupan]`, `[tenant.go:Repository.HasParokiDependencies]` - Dependency checks across child tenants and parish domain tables (`Wilayah`, `Lingkungan`, `Lookup`, `Organization`, `Event`, `AgentSession`, `AgentMemory`, `Keluarga`, `Umat`, `LiturgiBidang`, `LiturgiPetugas`, `LiturgiLagu`, `KlerusPenugasan`, `UmatSakramen`).
- `[tenant.go:Repository.SearchTenantMembers]`, `[tenant.go:Repository.FindTenantMember]`, `[tenant.go:Repository.CreateTenantMember]`, `[tenant.go:Repository.UpdateTenantMember]`, `[tenant.go:Repository.DeleteTenantMember]`, `[tenant.go:Repository.CountTenantAdmins]` - Tenant membership queries and mutations.
- `[teritorial.go:WilayahInput]`, `[teritorial.go:LingkunganInput]` - Input structs for territory creation/reactivation.
- `[teritorial.go:Repository.SearchWilayah]`, `[teritorial.go:Repository.FindWilayahByKodeIncludeDeleted]`, `[teritorial.go:Repository.CreateWilayah]`, `[teritorial.go:Repository.ReactivateWilayah]`, `[teritorial.go:Repository.UpdateWilayah]`, `[teritorial.go:Repository.SoftDeleteWilayah]` - `Wilayah` queries and lifecycle mutations.
- `[teritorial.go:Repository.SearchLingkungan]`, `[teritorial.go:Repository.FindLingkunganByKodeIncludeDeleted]`, `[teritorial.go:Repository.CreateLingkungan]`, `[teritorial.go:Repository.ReactivateLingkungan]`, `[teritorial.go:Repository.UpdateLingkungan]`, `[teritorial.go:Repository.SoftDeleteLingkungan]` - `Lingkungan` queries and lifecycle mutations.
- `[teritorial.go:Repository.HasLingkunganByWilayah]`, `[teritorial.go:Repository.HasOrganizationsByWilayah]`, `[teritorial.go:Repository.HasOrganizationsByLingkungan]`, `[teritorial.go:Repository.HasKeluargaByWilayah]`, `[teritorial.go:Repository.HasUmatByWilayah]`, `[teritorial.go:Repository.HasKeluargaByLingkungan]`, `[teritorial.go:Repository.HasUmatByLingkungan]` - Territory deletion dependency guards.

## Invariants
- `[tenant.go:Repository.SearchTenants]`, `[tenant.go:Repository.SearchTenantMembers]`, `[teritorial.go:Repository.SearchWilayah]`, `[teritorial.go:Repository.SearchLingkungan]` - Order results descending by `(created_at, id)` and apply strict `(created_at < t) OR (created_at = t AND id < id)` keyset cursor filtering.
- `[tenant.go:Repository.SoftDeleteTenant]` - Sets both `deleted_at` and `status = suspended`.
- `[teritorial.go:Repository.SoftDeleteWilayah]`, `[teritorial.go:Repository.SoftDeleteLingkungan]` - Sets both `deleted_at` and `active = false`.
- `[repo.go:Repository.WithTx]` - Rolls back the Ent transaction whenever `fn` returns an error.

## Side Effects
- `[repo.go:Repository.EnsureActiveParokiTenant]` - Inserts an active paroki-scoped `Tenant` row (timezone `"Asia/Makassar"`) if none exists for `parokiID`.
- `[repo.go:Repository.SetUserDefaultParokiIfNil]`, `[repo.go:Repository.SetUserDefaultKeuskupanIfNil]` - Updates `User` default tenant columns when currently `NULL`.
- `[tenant.go:Repository.CreateTenant]`, `[tenant.go:Repository.ReactivateTenant]`, `[tenant.go:Repository.UpdateTenant]`, `[tenant.go:Repository.SoftDeleteTenant]` - Mutates `Tenant` rows in PostgreSQL/Ent.
- `[tenant.go:Repository.CreateTenantMember]`, `[tenant.go:Repository.UpdateTenantMember]`, `[tenant.go:Repository.DeleteTenantMember]` - Inserts, updates, or hard-deletes `TenantMember` rows in DB.
- `[teritorial.go:Repository.CreateWilayah]`, `[teritorial.go:Repository.ReactivateWilayah]`, `[teritorial.go:Repository.UpdateWilayah]`, `[teritorial.go:Repository.SoftDeleteWilayah]`, `[teritorial.go:Repository.CreateLingkungan]`, `[teritorial.go:Repository.ReactivateLingkungan]`, `[teritorial.go:Repository.UpdateLingkungan]`, `[teritorial.go:Repository.SoftDeleteLingkungan]` - Mutates `Wilayah` and `Lingkungan` rows in DB.

## Verification
- Run: `go test ./internal/tenant/...`
