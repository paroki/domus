# tenant/handler

## Overview
Exposes Fiber v3 HTTP endpoints under `/api/tenant/*` for managing tenant workspaces, tenant memberships, and parish territorial units (`Wilayah` and `Lingkungan`), handling strict JSON decoding, struct validation, cursor pagination, and `httpx` envelope responses.

## Interface
- `[handler.go:Handler]`, `[handler.go:New]` - HTTP handler struct and constructor backed by `*service.Service`.
- `[handler.go:Handler.Register]` - Mounts `/tenant/current`, `/tenant/tenants/*`, `/tenant/wilayah/*`, and `/tenant/lingkungan/*` routes with auth, tenant, and read-permission middleware.
- `[tenant.go:Handler.SearchTenants]`, `[tenant.go:Handler.GetCurrentTenant]`, `[tenant.go:Handler.UpdateCurrentTenant]`, `[tenant.go:Handler.GetTenant]`, `[tenant.go:Handler.CreateTenant]`, `[tenant.go:Handler.UpdateTenant]`, `[tenant.go:Handler.DeleteTenant]` - Tenant workspace HTTP handlers.
- `[tenant.go:Handler.SearchTenantMembers]`, `[tenant.go:Handler.AddTenantMember]`, `[tenant.go:Handler.UpdateTenantMember]`, `[tenant.go:Handler.RemoveTenantMember]` - Tenant membership HTTP handlers.
- `[teritorial.go:Handler.SearchWilayah]`, `[teritorial.go:Handler.GetWilayah]`, `[teritorial.go:Handler.CreateWilayah]`, `[teritorial.go:Handler.UpdateWilayah]`, `[teritorial.go:Handler.DeleteWilayah]` - Parish `Wilayah` HTTP handlers.
- `[teritorial.go:Handler.SearchLingkungan]`, `[teritorial.go:Handler.GetLingkungan]`, `[teritorial.go:Handler.CreateLingkungan]`, `[teritorial.go:Handler.UpdateLingkungan]`, `[teritorial.go:Handler.DeleteLingkungan]` - Parish `Lingkungan` HTTP handlers.

## Invariants
- `[handler.go:decodeStrictJSON]` - Rejects unknown JSON fields (`DisallowUnknownFields`), trailing JSON tokens, and struct validator failures.
- `[handler.go:parseCursorAndLimit]` - Clamps `limit` to `[httpx.DefaultLimit, httpx.MaxLimit]` and validates cursor UUID format via `httpx.DecodeCursor`.
- `[teritorial.go:Handler.CreateWilayah]`, `[teritorial.go:Handler.UpdateWilayah]`, `[teritorial.go:Handler.DeleteWilayah]`, `[teritorial.go:Handler.CreateLingkungan]`, `[teritorial.go:Handler.UpdateLingkungan]`, `[teritorial.go:Handler.DeleteLingkungan]` - Require an active paroki tenant via `authx.RequireTenant` and enforce `CanManageParokiTerritory` (returning `domain.ErrTenantForbidden` if unauthorized).

## Side Effects
- `[handler.go:Handler.Register]` - Registers route handlers and middleware on the supplied `fiber.Router`.
- `[tenant.go:Handler.CreateTenant]`, `[tenant.go:Handler.UpdateTenant]`, `[tenant.go:Handler.UpdateCurrentTenant]`, `[tenant.go:Handler.DeleteTenant]`, `[tenant.go:Handler.AddTenantMember]`, `[tenant.go:Handler.UpdateTenantMember]`, `[tenant.go:Handler.RemoveTenantMember]`, `[teritorial.go:Handler.CreateWilayah]`, `[teritorial.go:Handler.UpdateWilayah]`, `[teritorial.go:Handler.DeleteWilayah]`, `[teritorial.go:Handler.CreateLingkungan]`, `[teritorial.go:Handler.UpdateLingkungan]`, `[teritorial.go:Handler.DeleteLingkungan]` - Delegates state-mutating requests to `*service.Service` and writes HTTP JSON/204 responses via `httpx`.

## Verification
- Run: `go test ./internal/tenant/...`
