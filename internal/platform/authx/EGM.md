# authx

## Overview
Provides the authenticated `Principal` identity carrier and context helpers shared across HTTP, MCP, and bot channels without creating import cycles between feature packages.

## Interface
- `[principal.go:ErrTenantRequired]` - 400 `TENANT_REQUIRED` `httpx.AppError` returned when a paroki or keuskupan tenant is missing.
- `[principal.go:Principal]` - Authenticated user struct carrying `UserID`, `SessionID`, `Email`, `Name`, `ParokiID`, `KeuskupanID`, `Roles`, and `Channel`.
- `[principal.go:Principal.Subject]` - Formats the Casbin subject identifier (`"user:<uuid>"`).
- `[principal.go:Principal.HasTenant]` - Reports whether `ParokiID` is non-nil.
- `[principal.go:Principal.ParokiDomain]` - Formats `"paroki:<uuid>"` or returns `""` if unset.
- `[principal.go:Principal.HasKeuskupan]` - Reports whether `KeuskupanID` is non-nil and non-zero.
- `[principal.go:Principal.KeuskupanDomain]` - Formats `"keuskupan:<uuid>"` or returns `""` if unset.
- `[principal.go:WithPrincipal]` - Attaches a `Principal` to a `context.Context`.
- `[principal.go:FromContext]` - Extracts the `Principal` from a `context.Context`.
- `[principal.go:UserContext]` - Alias for `FromContext`.
- `[principal.go:RequireTenant]` - Returns the authenticated `Principal` or `httpx.Unauthorized` / `ErrTenantRequired`.
- `[principal.go:RequireKeuskupan]` - Fiber middleware enforcing an authenticated `Principal` with an active `KeuskupanID`.

## Invariants
- `[principal.go:FromContext]` - Returns `(Principal{}, false)` when `ctx` is `nil` or no `Principal` was attached via `WithPrincipal`.
- `[principal.go:RequireTenant]` - Rejects principals with `UserID == uuid.Nil` as 401 Unauthorized and `ParokiID == uuid.Nil` with `ErrTenantRequired`.
- `[principal.go:RequireKeuskupan]` - Rejects unauthenticated requests with 401 Unauthorized and missing `KeuskupanID` with `ErrTenantRequired`.

## Side Effects
- None

## Verification
- Run: `go test ./internal/platform/authx`
