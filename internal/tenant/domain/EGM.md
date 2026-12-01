# tenant/domain

## Overview
Defines the request/response DTOs and transport-agnostic sentinel errors (`errx`) for tenant workspaces, tenant memberships, and parish territorial units (`Wilayah`/`Stasi` and `Lingkungan`).

## Interface
- `[dto.go:TenantResponse]`, `[dto.go:TenantSearchFilter]`, `[dto.go:SearchTenantsRequest]`, `[dto.go:CreateTenantRequest]`, `[dto.go:UpdateTenantRequest]` - Tenant workspace API DTOs with `go-playground/validator` tags.
- `[dto.go:TenantMemberResponse]`, `[dto.go:TenantMemberSearchFilter]`, `[dto.go:SearchTenantMembersRequest]`, `[dto.go:AddTenantMemberRequest]`, `[dto.go:UpdateTenantMemberRequest]` - Tenant membership API DTOs.
- `[dto.go:TenantWilayahResponse]`, `[dto.go:TenantWilayahSearchFilter]`, `[dto.go:TenantSearchWilayahRequest]`, `[dto.go:TenantCreateWilayahRequest]`, `[dto.go:TenantUpdateWilayahRequest]` - Parish `Wilayah`/`Stasi` API DTOs.
- `[dto.go:TenantLingkunganResponse]`, `[dto.go:TenantLingkunganSearchFilter]`, `[dto.go:TenantSearchLingkunganRequest]`, `[dto.go:TenantCreateLingkunganRequest]`, `[dto.go:TenantUpdateLingkunganRequest]` - Parish `Lingkungan` API DTOs.
- `[errors.go:ErrTenantNotFound]`, `[errors.go:ErrTenantMemberNotFound]`, `[errors.go:ErrWilayahNotFound]`, `[errors.go:ErrLingkunganNotFound]` - `errx.NotFound` sentinel errors.
- `[errors.go:ErrTenantAlreadyExists]`, `[errors.go:ErrCodeConflict]`, `[errors.go:ErrInUse]`, `[errors.go:ErrTenantMemberAlreadyExist]`, `[errors.go:ErrLastAdminRequired]` - `errx.Conflict` sentinel errors.
- `[errors.go:ErrTenantForbidden]`, `[errors.go:ErrTenantSuspended]` - `errx.Forbidden` sentinel errors.
- `[errors.go:ValidationError]` - Helper constructing a single-field `errx.ValidationError`.

## Invariants
- `[dto.go:CreateTenantRequest]`, `[dto.go:UpdateTenantRequest]` - Constrain `ScopeType` to `keuskupan|paroki` and `Status` to `active|suspended` via struct validation tags.
- `[dto.go:AddTenantMemberRequest]`, `[dto.go:UpdateTenantMemberRequest]` - Constrain `Role` to `admin|member` via struct validation tags.
- `[dto.go:TenantCreateWilayahRequest]`, `[dto.go:TenantUpdateWilayahRequest]` - Constrain `Jenis` to `wilayah|stasi` via struct validation tags.

## Side Effects
- None

## Verification
- Run: `go test ./internal/tenant/...`
