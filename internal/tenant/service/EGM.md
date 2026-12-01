# tenant/service

## Overview
Implements business logic, hierarchical RBAC authorization, Casbin role synchronization, directory hydration, and validation for tenant workspaces, tenant memberships, and parish territorial units (`Wilayah` and `Lingkungan`).

## Interface
- `[service.go:RefKeuskupan]`, `[service.go:RefParoki]`, `[service.go:RefReader]` - Decoupled read interfaces for canonical diocese/parish metadata from `internal/ref`.
- `[service.go:UserEnsurer]` - Decoupled interface for finding or inviting users by email/profile.
- `[service.go:Service]`, `[service.go:New]` - Core tenant service struct and constructor.
- `[service.go:Service.ValidateWilayahInParoki]`, `[service.go:Service.ValidateLingkunganInParoki]`, `[service.go:Service.CanManageParokiTerritory]` - Cross-feature territory validation and authorization helpers.
- `[tenant.go:Service.SearchTenants]`, `[tenant.go:Service.GetTenant]`, `[tenant.go:Service.GetTenantByKeuskupanID]`, `[tenant.go:Service.GetTenantByParokiID]`, `[tenant.go:Service.GetParokiTimezone]`, `[tenant.go:Service.HasActiveTenantForKeuskupan]`, `[tenant.go:Service.HasActiveTenantForParoki]` - Tenant query and timezone/status helpers.
- `[tenant.go:Service.GetCurrentTenant]`, `[tenant.go:Service.UpdateCurrentTenant]`, `[tenant.go:Service.CreateTenant]`, `[tenant.go:Service.UpdateTenant]`, `[tenant.go:Service.DeleteTenant]` - Tenant workspace management operations.
- `[tenant.go:Service.SearchTenantMembers]`, `[tenant.go:Service.AddTenantMember]`, `[tenant.go:Service.UpdateTenantMember]`, `[tenant.go:Service.RemoveTenantMember]` - Tenant membership CRUD and Casbin role sync.
- `[tenant.go:Service.EnsureKeuskupanMember]`, `[tenant.go:Service.IsKeuskupanMember]`, `[tenant.go:Service.EnsureParokiTenantMember]`, `[tenant.go:Service.HasParokiTenantMember]` - Idempotent membership helpers for cross-feature callers.
- `[teritorial.go:Service.SearchWilayah]`, `[teritorial.go:Service.GetWilayah]`, `[teritorial.go:Service.CreateWilayah]`, `[teritorial.go:Service.UpdateWilayah]`, `[teritorial.go:Service.DeleteWilayah]` - Parish `Wilayah`/`Stasi` CRUD operations.
- `[teritorial.go:Service.SearchLingkungan]`, `[teritorial.go:Service.GetLingkungan]`, `[teritorial.go:Service.CreateLingkungan]`, `[teritorial.go:Service.UpdateLingkungan]`, `[teritorial.go:Service.DeleteLingkungan]` - Parish `Lingkungan` CRUD operations.

## Invariants
- `[tenant.go:Service.CreateTenant]` - Restricts keuskupan tenant creation to `user:super-admin` (with `ParokiID == nil`) and paroki tenant creation to `user:super-admin` or `tenant:keuskupan-admin`; validates IANA timezone (default `"Asia/Makassar"`); reactivates soft-deleted tenants for the same scope instead of duplicating.
- `[tenant.go:Service.DeleteTenant]` - Blocks deletion with `domain.ErrInUse` when a keuskupan still has paroki tenants or a paroki still has domain dependencies.
- `[tenant.go:Service.AddTenantMember]`, `[tenant.go:Service.UpdateTenantMember]`, `[tenant.go:Service.RemoveTenantMember]` - Rejects `umatAdmin`/`liturgiAdmin` flags on keuskupan tenants; prevents demoting or removing the last `admin` of a tenant (`domain.ErrLastAdminRequired`); restricts specialist admins (`umat:admin`, `liturgi:admin`) to toggling only their own flag on paroki tenants.
- `[teritorial.go:Service.CreateWilayah]`, `[teritorial.go:Service.CreateLingkungan]` - Normalizes `kode` (`^[a-z0-9][a-z0-9_-]{1,63}$`) and optional phone numbers to E.164, reactivating soft-deleted records matching `(paroki_id, kode)`; `CreateLingkungan` verifies `WilayahID` belongs to `parokiID`.
- `[teritorial.go:Service.DeleteWilayah]`, `[teritorial.go:Service.DeleteLingkungan]` - Blocks soft-deletion with `domain.ErrInUse` if any non-deleted child `Lingkungan`, `Organization`, `Keluarga`, or `Umat` references the record.

## Side Effects
- `[tenant.go:Service.AddTenantMember]` - May create a new user via `UserEnsurer.EnsureUser`, sets the user's default paroki/keuskupan if unset, inserts `TenantMember`, and assigns/revokes Casbin roles (`tenant:keuskupan-admin`, `tenant:paroki-admin`, `umat:admin`, `liturgi:admin`).
- `[tenant.go:Service.UpdateTenantMember]`, `[tenant.go:Service.RemoveTenantMember]` - Mutates `TenantMember` in DB within a transaction and synchronizes/revokes corresponding Casbin grouping policies via `authz.Enforcer`.
- `[tenant.go:Service.CreateTenant]`, `[tenant.go:Service.UpdateTenant]`, `[tenant.go:Service.DeleteTenant]`, `[teritorial.go:Service.CreateWilayah]`, `[teritorial.go:Service.UpdateWilayah]`, `[teritorial.go:Service.DeleteWilayah]`, `[teritorial.go:Service.CreateLingkungan]`, `[teritorial.go:Service.UpdateLingkungan]`, `[teritorial.go:Service.DeleteLingkungan]` - Persists mutations to the database via `repo.Repository`.

## Verification
- Run: `go test ./internal/tenant/...`
