# Place Feature

## Overview
Feature root wiring parish-wide (`org_id IS NULL`) and organization-owned (`org_id IS NOT NULL`) place management (such as parish halls, chapels, `lingkungan` venues, and `rumah umat` coordinates), Google Maps URL coordinate resolution, Casbin RBAC policies, cross-feature event/org integration callbacks, and MCP tools.

## Interface
- `[place.go:PermPlaces]`: Casbin resource permission (`place:places`).
- `[place.go:Place]`: Re-exported public DTO alias (`domain.PlaceResponse`).
- `[place.go:Feature]`, `[place.go:New]`: Feature constructor wiring `repo`, `service` (with `orgReaderAdapter` and `*authz.Enforcer`), and `handler`.
- `[place.go:Feature.Register]`, `[place.go:Feature.RegisterPermissions]`: Mounts `/places` routes under `/api` (with `AuthenticateMiddleware`, `RequireAuth`, `requireTenantMiddleware`, and `PermPlaces` read guard) and seeds Casbin policies.
- `[place.go:Feature.IsOrgInUse]`, `[place.go:Feature.SetEventInUseChecker]`, `[place.go:Feature.GetPlaceForEvent]`, `[place.go:Feature.SetMapHTTPClient]`: Cross-feature delete-guard check for `org`, active-event guard callback from `event`, event place lookup (supporting soft-deleted rows), and HTTP client override for `ResolveMapURL` tests.
- `[mcp.go:Feature.RegisterMCP]`, `[mcp.go:MCPPlace]`, `[mcp.go:PlaceListInput]`, `[mcp.go:PlaceListOutput]`, `[mcp.go:PlaceGetInput]`, `[mcp.go:PlaceGetOutput]`, `[mcp.go:PlaceCreateInput]`, `[mcp.go:PlaceCreateOutput]`, `[mcp.go:PlaceUpdateInput]`, `[mcp.go:PlaceUpdateOutput]`: Registers `place_list`, `place_get`, `place_create`, and `place_update` MCP tools.
- Subpackages (`handler -> service -> repo -> domain` boundary):
  - `./domain/` (`dto.go`, `errors.go`) — Place DTOs (`PlaceResponse`, `CreatePlaceRequest`, `UpdatePlaceRequest`, `SearchPlacesRequest`, `PlaceSearchFilter`, `ResolveMapURLRequest`, `ResolveMapURLResponse`) and sentinel errors (`ErrPlaceNotFound`, `ErrForbidden`, `ErrPlaceInUse`, `ErrUnsupportedMapURL`, `ErrMapResolveFailed`).
  - `./handler/` (`handler.go`) — Thin Fiber v3 HTTP endpoints (`/places/search`, `/places/resolve-map-url`, `/places`, `/places/:id`) with Swag annotations.
  - `./repo/` (`repo.go`) — Ent PostgreSQL persistence for `Place` (cursor-paginated search, soft-delete, `IsOrgInUse`).
  - `./service/` (`service.go`, `place.go`, `map_url.go`) — Business logic, RBAC/visibility checks, Google Maps URL parsing/resolution, and event-in-use guard.

## Invariants
- `[place.go:requireTenantMiddleware]`, `[mcp.go:requireMCPTenant]`: Both HTTP routes and MCP tools require an authenticated user with an active parish tenant context.
- `[place.go:Feature.RegisterPermissions]`: Grants `place:places` read to `user:user`/`org:member` and `place:places` read/write to `tenant:paroki-admin`/`org:admin` in `authz.DomainGlobal`.
- `[mcp.go:Feature.mcpPlaceList]`: Sets `UserScope: true` so `place_list` returns only parish-wide public places (`OrgID == nil`) and places of organizations the caller belongs to.
- `[place.go:Feature.SetEventInUseChecker]`: Changing a place's visibility to `private` fails with `409 PLACE_IN_USE` (`ErrPlaceInUse`) when referenced by active events.
- `[place.go:Feature.GetPlaceForEvent]`: Resolves place metadata in the caller's active `paroki`, optionally including soft-deleted rows (`includeDeleted: true`) so linked events retain historical place metadata.

## Side Effects
- `[place.go:Feature.Register]`: Mounts `/places` routes on the Fiber router.
- `[place.go:Feature.RegisterPermissions]`: Writes Casbin role policies into `*authz.Enforcer`.
- `[mcp.go:Feature.RegisterMCP]`: Registers four tools (`place_list`, `place_get`, `place_create`, `place_update`) on `*mcp.Server`.

## Verification
- Run: `go test ./internal/place/...`
