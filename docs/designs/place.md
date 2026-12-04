# Place (`place`)

*   **Author:** Anthonius
*   **Status:** Proposed
*   **Date:** 2026-12-04

--------------------------------------------------------------------------------

## Overview

The Place (`place`) feature provides a standalone, parish-scoped venue catalog (`internal/place`, `/place` UI routes, and `place_*` MCP tools) within an active parish tenant (`paroki_id`). Parish administrators (`tenant:paroki-admin`) manage shared public parish venues (`org_id IS NULL`), while organization administrators (`org:admin`) manage organization-owned venues (`org_id IS NOT NULL`) with `public` or `private` visibility. Events in [Event (`event`)](./event.md) can optionally link a saved place (`place_id`) while retaining free-text `location` and `location_url` support, giving recurring activities reusable address and GPS geofence metadata (`latitude`, `longitude`, `radius_meters`) for calendar display and future event attendance check-in.

## The Problem

Today, [Event (`event`)](./event.md) only stores free-text `location` and `location_url` strings per event. Whenever a choir, youth group (OMK), or parish committee schedules recurring or repeated activities at the same church hall, chapel, or member's house (`rumah umat`), admins must re-enter the location text and map URL manually and cannot attach structured GPS coordinates or a geofence radius. Without a reusable parish-scoped place catalog:

1.  Admins must re-enter the same venue details across repeated events and recurring series.
2.  Future event attendance check-in workflows have no canonical GPS coordinates or geofence radius to validate against.
3.  Organizations have no safe way to save private meeting venues (such as parishioners' home addresses) without risking exposure to non-members or other organizations.

The Place feature solves this by storing reusable parish-wide and organization-owned venues with visibility boundaries, GPS capture without third-party map SDKs or API keys (browser geolocation via `navigator.geolocation`, server-side Google Maps URL coordinate parsing and short-link resolution, and manual coordinate entry), and non-breaking integration into `event`.

## Goals

*   Provide standalone parish-scoped venue CRUD (`internal/place`, table `places`, `/api/places/*`, `/place` UI routes) mirroring `event` ownership and visibility:
    *   Parish-wide places (`org_id IS NULL`): always `public`, created/updated/deleted only by `tenant:paroki-admin`.
    *   Organization-owned places (`org_id IS NOT NULL`): `public` or `private`, created/updated/deleted only by active `org:admin` of `org_id`, with `private` places readable only by active members of `org_id`.
*   Store required `name` and optional `address`, paired `latitude`/`longitude` (both set or both null), `radius_meters` (default `100`, range `10..5000`), `map_url`, and `notes`, with PostgreSQL check constraints and soft-delete (`SoftDeleteMixin`).
*   Integrate optionally with [Event (`event`)](./event.md) via nullable `events.place_id` plus snapshotted `location` and `location_url`, preserving free-text event locations when `place_id` is omitted and allowing custom `location`/`location_url` overrides (such as room or floor labels) without detaching `place_id`.
*   Enforce attachment and visibility invariants:
    *   Parish-wide events (`org_id IS NULL`) may attach only parish-wide places (`org_id IS NULL`).
    *   Organization events (`org_id = X`) may attach parish-wide places (`org_id IS NULL`) or Org X's own places (`org_id = X`), and `public` events cannot attach `private` places (`422`).
    *   Downgrading a place from `public` to `private` while any non-deleted `public` event references it is rejected with `409 PLACE_IN_USE`.
    *   Soft-deleting a place succeeds unconditionally (an intentional exception to rule `G2` in [Global Conventions](./conventions.md)), hiding it from search and pickers while allowing already-linked events to read its coordinates and `radius_meters` by ID.
*   Provide GPS entry without third-party map SDKs or API keys: browser geolocation (`navigator.geolocation` with `enableHighAccuracy: true` and `±Xm` accuracy feedback), server-side Google Maps URL parsing and short-link resolution (`POST /api/places/resolve-map-url`), manual coordinate inputs, and a direct `"Open in Google Maps"` preview link.
*   Expose non-destructive MCP tools (`place_list`, `place_get`, `place_create`, `place_update`) and extend `event_*` MCP tools with `placeId` support.

## Non-Goals

*   Event attendance check-in workflows, geofence distance verification, anti-spoofing, and attendance logs (will be owned by [Event (`event`)](./event.md) in a future feature).
*   Native Tauri mobile geolocation (`tauri-plugin-geolocation` and Android/iOS OS permission plumbing in [Tauri Wrapper](./tauri.md)), deferred to the attendance/mobile phase.
*   Interactive map tile SDKs (Google Maps JS API, Leaflet, MapLibre) in v1.
*   Placing venue management inside [Reference (`ref`)](./ref.md).
*   Cross-organization attachment of another organization's `public` place to events.
*   Per-endpoint rate limiting on `POST /api/places/resolve-map-url` (admin-only endpoint; Fiber v3 `middleware/limiter` can be added later if abuse is observed).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Parish Admin Creates a Reusable Public Parish Venue with Mobile Map Link or Device GPS

*   **Given:** An authenticated `tenant:paroki-admin` with an active parish navigates to `/place/new`.
*   **When:** The admin enters a venue name (e.g., `"Gereja St. Paulus"`) and captures coordinates via `"Use my location"` (browser geolocation displaying `±Xm` accuracy) or by pasting a Google Maps URL (including mobile `https://maps.app.goo.gl/...` short links resolved via `POST /api/places/resolve-map-url`). The admin keeps `radius_meters` at `100`, checks the pin via `"Open in Google Maps"`, and submits `POST /api/places`.
*   **Then:** The server validates paired coordinates, bounds, and `radius_meters` (`10..5000`), persists the place with `org_id = NULL` and `visibility = "public"`, and redirects to `/place/:placeId` where all active parish members can view it and reuse it in events.

### CUJ 2: Organization Admin Saves a Private Member House and Links It to a Private Org Event

*   **Given:** An authenticated active `org:admin` of a choir or `lingkungan` (territorial parish community) organization navigates to `/place/new` and `/event/new`.
*   **When:** The admin creates an organization-owned `private` place (`org_id = X`, `visibility = "private"`) for a member's house (`rumah umat`), then opens `/event/new` for Org X, selects that place in `PlacePicker`, optionally appends a room note to `location`, and saves a `private` org event (or recurring series).
*   **Then:** The event persists `place_id` plus snapshotted `location` and `location_url` (auto-synthesized from coordinates if `map_url` is blank). Active members of Org X see the event and venue details; non-members receive `403 PLACE_FORBIDDEN` on direct place reads and never see the private place in search or pickers. Attempting to attach the `private` place to a `public` event returns `422`.

### CUJ 3: Admin Retires a Venue or Attempts an Unsafe Visibility Downgrade

*   **Given:** An org-owned `public` place is linked to a past event and an upcoming `public` event.
*   **When:** The `org:admin` attempts `PATCH /api/places/:id` to change `visibility` from `public` to `private`; later, the admin retires the venue via `DELETE /api/places/:id`.
*   **Then:** The visibility downgrade is rejected with `409 PLACE_IN_USE` because an active `public` event still references it. Soft-deleting the place succeeds with `204`, removing it from `/place` search and `PlacePicker`, while both past and upcoming linked events retain their snapshotted `location`/`location_url` and can still resolve live coordinates and `radius_meters` by `place_id` on single-event detail and `.ics` export.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

### High-Level Architecture

`place` is implemented as an isolated Go feature (`internal/place`) and UI feature (`ui/app/features/place`), wired into the monolith by `internal/app/domus.go` via setter-injected callbacks so `internal/place` and `internal/event` never import each other. On the frontend, `ui/app/features/event/components/PlacePicker.tsx` queries `POST /api/places/search` directly through `~/shared/api/client`, matching existing cross-feature selectors in `event` without adding domain-coupled pickers to `ui/app/shared/ui/`.

```text
Web UI (/place, /place/new, /place/:placeId)      Event UI (/event/new, /event/:eventId)
  │                                                 │  uses event/components/PlacePicker.tsx
  │                                                 │  (openapi-fetch /api/places/search)
  └──────────────────────────┬──────────────────────┘
                             │ HTTP JSON (RequireAuth + RequireTenant)
                             ▼
              internal/place/handler/handler.go          internal/place/mcp.go (4 MCP tools)
                             └──────────────┬────────────┘
                                            ▼
                                internal/place/service/
                                  ├── internal/place/repo/ -> ent/schema/place.go (places)
                                  ├── internal/org (OrgReader: GetOrganization, IsMember, IsAdmin, ListUserOrgs)
                                  ├── stdlib net/http HEAD resolver + DialContext IP guard (maps.app.goo.gl)
                                  └── EventInUseChecker callback (wired in internal/app/domus.go)
                                            ▲
                                            │ wired via internal/app/domus.go:
                                            │   - orgFeature.RegisterInUseChecker(placeFeature.IsOrgInUse)
                                            │   - placeFeature.SetEventInUseChecker(eventFeature.HasPublicEventUsingPlace)
                                            │   - eventFeature.SetPlaceReader(eventPlaceAdapter{places: placeFeature})
                                            ▼
                                internal/event/service/ -> ent/schema/event.go (+ place_id)
```

### Data Model & State

#### `places` (`ent/schema/place.go`)

Uses `IDMixin`, `AuditMixin`, and `SoftDeleteMixin` (defined in [Global Conventions](./conventions.md), including UUIDv7 primary keys and audit/soft-delete columns). Scalar UUID fields only (no cross-feature Ent edges per rule `G3` in [Global Conventions](./conventions.md)).

*   **Fields (DB / JSON):**
    *   `paroki_id` (`parokiId`, `uuid.UUID`, required)
    *   `org_id` (`orgId`, `*uuid.UUID`, nullable; `NULL` = parish-wide venue)
    *   `visibility` (`visibility`, `enum`: `public` | `private`, default `public`)
    *   `name` (`name`, `string`, required, trimmed non-empty, max `160` chars)
    *   `address` (`address`, `*string`, optional, max `500` chars)
    *   `latitude` (`latitude`, `*float64`, optional, finite float paired with `longitude`)
    *   `longitude` (`longitude`, `*float64`, optional, finite float paired with `latitude`)
    *   `radius_meters` (`radiusMeters`, `int`, default `100`, range `10..5000`)
    *   `map_url` (`mapUrl`, `*string`, optional, `http(s)` URL, max `2048` chars)
    *   `notes` (`notes`, `*string`, optional, text, max `5000` chars)
*   **PostgreSQL Check Constraints (`entsql.Checks`):**
    *   `places_coords_pair_chk`: `(latitude IS NULL) = (longitude IS NULL)`
    *   `places_lat_range_chk`: `latitude IS NULL OR (latitude >= -90 AND latitude <= 90)`
    *   `places_lng_range_chk`: `longitude IS NULL OR (longitude >= -180 AND longitude <= 180)`
    *   `places_radius_range_chk`: `radius_meters >= 10 AND radius_meters <= 5000`
    *   `places_paroki_public_chk`: `NOT (org_id IS NULL AND visibility = 'private')`
*   **Indexes:**
    *   Composite indexes: `(paroki_id, org_id, name)`, `(paroki_id, visibility, name)`, `(paroki_id, created_at, id)` (cursor pagination tie-breaker).
    *   Single-column index: `(org_id)` (supports `IsOrgInUse` lookups).

#### `events` Additions (`ent/schema/event.go`)

*   **New Field:** `place_id` (`placeId`, `*uuid.UUID`, optional, nillable).
*   **New Index:** `(paroki_id, place_id)` (supports `HasPublicEventUsingPlace` and place-linked event queries).
*   **Paroki Deletion Guard:** Update `HasParokiChildren` in `internal/ref/repo/paroki.go` to check active (`deleted_at IS NULL`) `places` rows before allowing `Paroki` soft-delete (`409 REF_IN_USE`, matching [Reference (`ref`)](./ref.md)).
*   **Migration Policy:** Regenerate Ent client via `mise run ent`; do not run `mise run migrate:diff` or edit `migrations/*.sql`.

### HTTP Endpoints

#### Place Endpoints (`internal/place/handler/handler.go`)

All endpoints mount under `/api/places` and require `RequireAuth` + `RequireTenant` (active parish context from `authx.Principal.ParokiID`) and strict JSON decoding (`DisallowUnknownFields`). Read routes enforce `place:places:read`; write routes enforce domain-scoped authorization in `internal/place/service/` (matching `event`, because `org:admin` holds permissions on `"org:<org_id>"` and `tenant:paroki-admin` holds permissions on `"paroki:<paroki_id>"` with zero `g2` inheritance per rule `G8` in [Global Conventions](./conventions.md)):

*   `POST /api/places/search` (`200`, `place:places:read`) — cursor-paginated search ordered by `-createdAt` using standard `httpx.Cursor{ CreatedAt, ID }` ([API Response Standard](./api.md)). `q` matches `name`, `address`, and `notes` case-insensitively. Orthogonal `filter` fields:
    *   `orgId` (`*uuid.UUID`) — match places owned by `orgId`.
    *   `parokiWideOnly` (`bool`) — match only parish-wide places (`org_id IS NULL`).
    *   `includeParokiWide` (`bool`, used with `orgId`) — match `(org_id = orgId OR org_id IS NULL)` so org event pickers fetch both parish-wide and org-owned venues in one query.
    *   `visibility` (`*string`: `"public"` | `"private"`) — filter by visibility.
    *   `myOrgsOnly` (`bool`) — match places belonging to organizations where caller is an active member.
    *   Always filters `deleted_at IS NULL` and excludes `private` org places where caller is not an active member of `org_id`.
*   `GET /api/places/:id` (`200`, `place:places:read`) — returns `PlaceResponse` (`id`, `parokiId`, `orgId`, `orgName`, `visibility`, `name`, `address`, `latitude`, `longitude`, `radiusMeters`, `mapUrl`, `notes`, `canManage`, `createdAt`, `updatedAt`, `createdBy`, `updatedBy`). Returns `403 PLACE_FORBIDDEN` if caller is not an active member of a `private` org place; `404 PLACE_NOT_FOUND` if missing or soft-deleted.
*   `POST /api/places` (`201`, service-level write authz) — creates a parish-wide place (`orgId == nil`, `visibility` validated as `"public"`, caller must hold `tenant:paroki-admin` on `"paroki:<paroki_id>"`) or org-owned place (`orgId != nil`, `visibility` `"public"` | `"private"`, caller must be active `org:admin` of `orgId`). `radiusMeters` is `*int` (`nil` defaults to `100`; explicit `< 10` or `> 5000`, including `0`, returns `422 VALIDATION_ERROR`).
*   `PATCH /api/places/:id` (`200`, service-level write authz) — partial update of `name`, `address`, `latitude`, `longitude`, `radiusMeters`, `mapUrl`, `notes`, `visibility`, plus atomic clear flags `clearAddress`, `clearCoordinates`, `clearMapUrl`, `clearNotes` (`*bool`).
    *   Conflicting set + clear flags on the same field (e.g., `clearCoordinates: true` alongside `latitude` or `longitude`) return `422 VALIDATION_ERROR`.
    *   Partial coordinate updates: sending only `latitude` or only `longitude` is rejected with `422 VALIDATION_ERROR` (coordinates must always be supplied as a finite pair).
    *   Downgrading `visibility` from `"public"` to `"private"` is rejected with `409 PLACE_IN_USE` when any non-deleted `public` event references `place_id`. `orgId` is immutable after creation.
*   `DELETE /api/places/:id` (`204`, service-level write authz) — unconditional soft-delete (`deleted_at = NOW()`). No `409` block; hides place from search/picker while keeping linked events readable by ID.
*   `POST /api/places/resolve-map-url` (`200`, service-level write authz) — accepts `{ url: string }` and returns `{ resolvedUrl, latitude, longitude }`.
    *   **Authorization:** Caller must hold `tenant:paroki-admin` on `"paroki:<paroki_id>"` OR be an active `org:admin` of at least one organization in the active `paroki_id` (otherwise `403 PLACE_FORBIDDEN`).
    *   **SSRF & Network Safety:** Rejects non-`https` schemes and non-allowlisted hosts (`maps.app.goo.gl`, `goo.gl`, `maps.google.com`, `google.com`, `www.google.com`). Restricts paths on `goo.gl`, `google.com`, and `www.google.com` to `/maps*`. Uses Go stdlib `net/http` `HEAD` requests (`3s` timeout, max `3` redirects, zero response body bytes read), re-validating every redirect hop against the host/path allowlist, plus a custom `net.Dialer` `DialContext` IP check rejecting loopback, RFC1918, link-local (`169.254.0.0/16`, `fe80::/10`), multicast, and unspecified IPs after DNS resolution (mitigating DNS rebinding).
    *   **Coordinate Extraction Priority:** (1) `!3d<lat>!4d<lng>` (actual pin), (2) `?q=<lat>,<lng>` / `?ll=<lat>,<lng>` / `query=<lat>,<lng>`, (3) `@<lat>,<lng>` (viewport center fallback). Returns `422 PLACE_UNSUPPORTED_MAP_URL` if no valid coordinates can be extracted (including `HEAD 405`, `consent.google.com` redirects, or `ftid`/`place_id`-only URLs) or if the outbound `HEAD` request fails/times out (`502 PLACE_MAP_RESOLVE_FAILED` for transient network/timeout errors).

#### Event Endpoint Updates (`internal/event/domain/dto.go` & `internal/event/service/event.go`)

*   `CreateEventRequest`: add optional `placeId *uuid.UUID`.
*   `UpdateEventRequest`: add optional `placeId *uuid.UUID` and `clearPlaceId *bool` (matching existing `*bool` clear flags on `UpdateEventRequest`). Sending both `placeId != nil` and `clearPlaceId == true` returns `422 VALIDATION_ERROR`.
*   `EventResponse`:
    *   `POST /api/events/search` returns `placeId *uuid.UUID` only (`place` is omitted/nil on list rows because `location` and `location_url` snapshots serve calendar cards; avoids premature batch lookup).
    *   `GET /api/events/:id` populates `place *EventPlaceSummary` (`{ id, name, address?, latitude?, longitude?, radiusMeters, mapUrl?, deleted }`) via single-event `GetPlaceForEvent` (`includeDeleted = true`).
*   `GET /api/events/:id/ics` (`internal/event/service/media_ics.go`): uses snapshotted `location`/`location_url`; if linked `place` (including soft-deleted, subject to privacy redaction) has `latitude`/`longitude`, emits RFC 5545 `GEO:%.6f;%.6f`.

### Go Facade, Cross-Feature Wiring, Casbin & MCP

*   **Facade (`internal/place/place.go`):**
    *   `New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature, orgs *org.Feature) *Feature` (`users` provides `RequireAuth` middleware and principal extraction; no variadic `opts ...Option`).
    *   `Register(api fiber.Router)` mounts `/places`.
    *   `RegisterPermissions(ctx context.Context, e *authz.Enforcer) error` registers `PermPlaces = authz.Permission("place", "places")` on `authz.DomainGlobal` (`read`: `user:user`, `tenant:paroki-admin`, `org:member`, `org:admin`; `write`: `tenant:paroki-admin`, `org:admin`). Because every authenticated parishioner (including `liturgi:admin`) holds `user:user`, `liturgi:admin` can read and attach parish-wide places to Mass events while parish-wide writes remain restricted to `tenant:paroki-admin`.
    *   `IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error)` — registered on `orgFeature.RegisterInUseChecker` in `internal/app/domus.go`.
    *   `SetEventInUseChecker(fn func(ctx context.Context, parokiID, placeID uuid.UUID) (bool, error))` — wired to `eventFeature.HasPublicEventUsingPlace` in `internal/app/domus.go`.
    *   `GetPlaceForEvent(ctx context.Context, parokiID, placeID uuid.UUID, includeDeleted bool) (*PlaceRef, error)` — returns `PlaceRef` (`ID`, `OrgID`, `Visibility`, `Name`, `Address`, `Latitude`, `Longitude`, `RadiusMeters`, `MapURL`, `Deleted`), adapted to `event/service.PlaceInfo` via `eventPlaceAdapter` in `internal/app/domus.go`.
*   **App Wiring (`internal/app/domus.go` & `internal/app/fiber.go`):**
    *   Append `placeFeature` to `features := []Feature{...}` (automatically wired into `getFiber(...)` and `mcpx.NewServer` via `mcpx.MCPFeature` discovery in `internal/app/fiber.go`).
    *   Pass `placeFeature` to `authz.RegisterFeatures(ctx, enforcer, ..., placeFeature)`.
*   **MCP Tools (`internal/place/mcp.go`, `RegisterMCP`):**
    *   All 4 tools enforce `RequireTenant` and are non-destructive (no `place_delete`, mirroring `event`):
        *   `place_list` (sets `UserScope: true`, which scopes MCP execution to the caller's user/org memberships; inputs: `q`, `orgId`, `parokiWideOnly`, `includeParokiWide`, `visibility`, `myOrgsOnly`, `cursor`, `limit`; outputs `{ items: []MCPPlace, nextCursor }`).
        *   `place_get` (input: `{ id }`; output: `MCPPlace`).
        *   `place_create` (input: `{ orgId?, visibility?, name, address?, latitude?, longitude?, radiusMeters?, mapUrl?, notes? }`; output: `MCPPlace`).
        *   `place_update` (input: `{ id, name?, address?, latitude?, longitude?, radiusMeters?, mapUrl?, notes?, visibility?, clearAddress?, clearCoordinates?, clearMapUrl?, clearNotes? }`; output: `MCPPlace`).
    *   Extend `internal/event/mcp.go`: add `PlaceID *string` and `Place *MCPEventPlaceSummary` on `MCPEvent`, `PlaceID *string` on `EventCreateInput`, and `PlaceID *string` + `ClearPlaceID *bool` on `EventUpdateInput`.

### UI Architecture

*   **Feature Registration (`ui/app/features/place/app.ts` & `routes.ts`):** Auto-discovered by `ui/app/apps.ts` and `ui/app/routes.ts`.
    *   `app.ts`: `{ id: "place", path: "/place", order: 7, plate: 4, icon: MapPin }` (no `roles` restriction — visible to all authenticated users with an active parish, matching `event`).
    *   Routes follow Inductive UI (`IUI`, defined in [Global Conventions](./conventions.md) — dedicated full-page routes, read-first detail with per-section inline `PATCH`, no modal CRUD):
        *   `/place` (`PlacesPage.tsx`) — searchable venue directory with scope tabs (All, Parish, My Orgs).
        *   `/place/new` (`PlaceCreatePage.tsx`) — full-page creation form.
        *   `/place/:placeId` (`PlaceDetailPage.tsx`) — read-first detail page with per-section inline `PATCH`, `"Open in Google Maps"` preview link (constructed client-side via `https://www.google.com/maps/search/?api=1&query=<lat>,<lng>`), and delete confirmation.
*   **GPS Input Without Map SDKs (`ui/app/features/place/components/PlaceCoordinatesInput.tsx`):**
    *   `"Use my location"` calls browser geolocation (`navigator.geolocation` with `enableHighAccuracy: true`), populates `latitude`/`longitude`, displays reported accuracy (`±Xm`), and warns when `accuracy > radiusMeters`. When `navigator.geolocation` is unavailable or permission is denied (insecure LAN origin or Tauri mobile WebView without native plugin), shows an inline hint to paste a Google Maps URL or enter coordinates manually.
    *   Pasting any Google Maps URL triggers `POST /api/places/resolve-map-url` (single server-side parser in Go — no duplicated TypeScript regex parser), populating `latitude`, `longitude`, and `mapUrl` (persisting `resolvedUrl`).
    *   Manual `latitude`, `longitude`, and `radiusMeters` numeric inputs remain editable, alongside a direct `"Open in Google Maps"` link whenever coordinates are valid.
*   **Event Picker (`ui/app/features/event/components/PlacePicker.tsx`):**
    *   Lives inside `ui/app/features/event/components/` (matching existing `event` selectors via `~/shared/api/client`), keeping `ui/app/shared/ui/` pure design-system primitives.
    *   Props: `{ value: string | null; selectedPlace?: EventPlaceSummary | null; orgId: string | null; visibility: "public" | "private"; onSelect: (place: PlaceSearchItem | null) => void; disabled?: boolean }`.
    *   Debounces search (`useDebouncedValue`), queries `POST /api/places/search` with `parokiWideOnly: true` (for parish-wide events) or `orgId` + `includeParokiWide: true` (+ `visibility: "public"` for public org events), and renders empty/error states.
    *   On `EventDetailPage.tsx`, mounts inside the Location section card in edit mode. Switching event `visibility` from `private` to `public` while a `private` place is selected clears the selection (`clearPlaceId: true`) with an inline notice before saving.

### Behavior, Invariants & Error Catalog

*   **Ownership & Visibility Matrix:**
    *   Parish-wide place (`org_id == nil`): `visibility` is always `public`; write/delete requires `tenant:paroki-admin` on `"paroki:<paroki_id>"` (no `user:super-admin` bypass). `liturgi:admin` can read and attach parish-wide places to Mass events, not edit them.
    *   Org-owned place (`org_id != nil`): write/delete requires active `org:admin` of `org_id`. `private` places are readable only by active members of `org_id`.
*   **Event Attachment, Snapshot & Defense-in-Depth Redaction Rules:**
    *   Parish-wide event (`org_id == nil`) attaches only parish-wide places (`place.org_id == nil`).
    *   Org event (`org_id == X`) attaches parish-wide places (`place.org_id == nil`) or Org X's places (`place.org_id == X`).
    *   `public` event cannot attach a `private` place (`422`).
    *   On `POST /api/events`: when `placeId` is provided, auto-fill `location` from `place.name` and `location_url` from `place.map_url` (or synthesized `https://www.google.com/maps/search/?api=1&query=%.6f,%.6f` when `map_url` is blank and coords exist) if omitted/blank in the request. Explicit `location`/`location_url` override the snapshot while keeping `place_id`.
    *   On `PATCH /api/events/:id` (and every affected occurrence in `scope: "future"`):
        *   If `placeId` changes to a new place and `location`/`locationUrl` are omitted in the `PATCH` payload, overwrite `location`/`location_url` from the new place (explicit values in the same `PATCH` take precedence).
        *   If `clearPlaceId: true` is sent, set `place_id = NULL` and retain the existing `location`/`location_url` as free-text unless also explicitly updated/cleared.
        *   Changing `event.visibility` from `private` to `public` while `event.place_id` points to a `private` place (without `clearPlaceId: true` or switching to a `public` place) returns `422`.
    *   **Defense-in-Depth Read Redaction:** On `GET /api/events/:id` and `GET /api/events/:id/ics`, if the linked `place` has `visibility == "private"` and the caller is not an active member of `place.org_id`, `internal/event/service` redacts `EventResponse.place = nil` and omits `.ics` `GEO:`.
*   **Error Codes:**
    *   `400 TENANT_REQUIRED` — missing active parish tenant.
    *   `403 PLACE_FORBIDDEN` — unauthorized mutation, unauthorized `resolve-map-url` caller, or non-member direct read (`GET /api/places/:id` / `place_get`) of a `private` org place.
    *   `404 PLACE_NOT_FOUND` — missing or soft-deleted place in active parish.
    *   `409 PLACE_IN_USE` — `PATCH` attempting to downgrade a `public` place to `private` while referenced by an active `public` event.
    *   `422 PLACE_UNSUPPORTED_MAP_URL` — `resolve-map-url` received a disallowed host/path, unsafe scheme, or URL without extractable coordinates (including `HEAD 405` / `consent.google.com` / `ftid`-only links).
    *   `502 PLACE_MAP_RESOLVE_FAILED` — outbound `HEAD` request in `resolve-map-url` timed out (`3s`) or failed transiently.
    *   `422 VALIDATION_ERROR` — half-paired or non-finite coordinates, out-of-range lat/lng/radius, `private` parish-wide place, conflicting set+clear flags, non-`http(s)` `mapUrl`, or incompatible `placeId` on `event`.

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Place Venues Inside Reference (`internal/ref`)

*   **Pros:** Keeps master venue records alongside parish directory (`ref_paroki`) and civil regions (`kota`/`kecamatan`/`kelurahan`) under `/api/ref/*`.
*   **Cons:** `internal/org` already imports `internal/ref`. Enforcing `org:admin` writes and `private` org-member reads inside `ref` would require `ref` to import `org`, introducing a circular dependency (`org -> ref -> org`). It would also mix private operational venues (`rumah umat`) into public canonical catalogs.
*   **Reason for Rejection:** Avoids a circular dependency with `internal/org` and preserves `ref` as a public canonical master catalog.

### Alternative B: Pure `place_id` Foreign Key with `409 PLACE_IN_USE` Delete Block

*   **Pros:** Single source of truth for event locations; prevents any event from pointing to a soft-deleted place.
*   **Cons:** Admins cannot retire an old venue or a former member's house once any historical event references it, and editing a place's name/address silently rewrites past event history.
*   **Reason for Rejection:** Soft-delete with `location`/`location_url` snapshots on `events` (plus read-through by ID for linked events) lets admins retire venues without breaking past or upcoming events.

### Alternative C: Copy-Only Snapshot on `events` (No `place_id` Foreign Key)

*   **Pros:** Zero runtime coupling between `event` and `place`; deleting or changing a place never affects events.
*   **Cons:** Future event attendance check-in cannot read updated GPS coordinates or `radius_meters` from a central venue record, and the system cannot enforce visibility downgrade guards or track venue reuse.
*   **Reason for Rejection:** Future event attendance requires live `place` coordinates and geofence `radius_meters` via `place_id`.

### Alternative D: Interactive Map SDK (Google Maps JS API or Leaflet) in v1

*   **Pros:** Visual drag-and-drop pin placement and rendered geofence radius circle directly inside the form.
*   **Cons:** Google Maps JS API requires Google Cloud billing, API keys, and quota management; Leaflet adds new frontend dependencies, tile-server attribution/offline concerns, and mobile WebView bundle weight.
*   **Reason for Rejection:** Browser geolocation, server-side Google Maps URL parsing/short-link resolution, and a direct `"Open in Google Maps"` preview link cover v1 accuracy needs without API keys or third-party map SDKs.

### Alternative E: Sub-Resource Inside `internal/event` (No Standalone `internal/place`)

*   **Pros:** Avoids creating a new top-level Go package and UI feature folder.
*   **Cons:** Couples parish-owned venues tightly to `event`, complicating future reuse across other parish features (such as territorial `lingkungan` directories or liturgical facilities).
*   **Reason for Rejection:** `place` is a parish-owned domain entity that should remain a standalone feature with its own facade, RBAC, and MCP tools.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy:**
    *   `private` org places store residential addresses and exact GPS coordinates (`rumah umat`). List/search paths (`POST /api/places/search`, `place_list`) exclude unauthorized `private` rows and return `200`; direct-by-ID reads (`GET /api/places/:id`, `place_get`) enforce active org-membership isolation and return `403 PLACE_FORBIDDEN` to non-members; single-event reads redact unauthorized `private` place summaries (`place: nil`, no `.ics` `GEO:`).
    *   `POST /api/places/resolve-map-url` enforces the SSRF controls specified in `HTTP Endpoints` above (allowlisted hosts/paths on every hop, resolved-IP `DialContext` guard, `HEAD`-only, `3s` timeout, max `3` hops, zero body reads).
*   **Performance & Latency:**
    *   `POST /api/events/search` does not query `places` (calendar rows use snapshotted `location`/`location_url`). Single-event detail performs one indexed PK lookup via `GetPlaceForEvent`.
    *   Search, `IsOrgInUse`, and `HasPublicEventUsingPlace` queries are backed by dedicated indexes on `places` and `events`.
*   **Backward Compatibility & Rollout:**
    *   `events.place_id` is nullable; all existing events continue working unchanged in free-text `location`/`location_url` mode.
    *   Schema changes follow `APP_AUTO_MIGRATE=true` in dev/CI/staging; versioned SQL migrations in `migrations/` are generated by a human maintainer prior to release.

## Risks & Mitigations

*   **TOCTOU Race Between Visibility Downgrade and Concurrent Event Attachment:** Under PostgreSQL `READ COMMITTED` (without cross-feature `*ent.Tx`, per rule `G7` in [Global Conventions](./conventions.md)), a concurrent `POST/PATCH /api/events` could attach a `public` place at the exact moment `PATCH /api/places/:id` downgrades it to `private`.
    *   *Mitigation:* Accepted low-probability race mitigated by defense-in-depth read redaction in `internal/event/service` (`place = nil` and no `.ics` `GEO:` for non-members if a linked place is `private`). No distributed locks or cross-feature transactions are introduced.
*   **Upstream Google Maps Short-Link Drift (`maps.app.goo.gl`):** Google may change redirect formats, return `405` on `HEAD`, redirect through `consent.google.com`, or resolve to `ftid`/`place_id` URLs without coordinates in the `Location` header.
    *   *Mitigation:* Return `422 PLACE_UNSUPPORTED_MAP_URL` (or `502 PLACE_MAP_RESOLVE_FAILED` on timeout) with a UI prompt directing the admin to use browser geolocation (`"Use my location"`) or manual coordinate entry.
*   **Unwired Cross-Feature Callbacks:** Because `SetEventInUseChecker`, `SetPlaceReader`, and `orgFeature.RegisterInUseChecker` are wired dynamically in `internal/app/domus.go`, omitting a callback in tests or wiring could silently skip a guard.
    *   *Mitigation:* Add integration tests in `internal/place/place_test.go` and `internal/event/event_test.go` exercising the full wired callbacks (`409 PLACE_IN_USE`, `409 ORG_IN_USE`, and `EventResponse.place` population).
*   **Geolocation Unavailability on LAN or Tauri Mobile WebView:** `navigator.geolocation` requires a secure context (`https` or `localhost`) and OS permissions not yet bundled in Tauri mobile builds.
    *   *Mitigation:* Detect unavailable/denied geolocation in `PlaceCoordinatesInput.tsx` and fall back to Google Maps URL paste and manual numeric inputs.

## Future Improvements

*   **Event Attendance Check-In & Geofencing:** Consume `place.latitude`, `place.longitude`, and `place.radius_meters` inside `internal/event` for Haversine distance verification and attendance logs.
*   **Native Tauri Mobile Geolocation:** Add `tauri-plugin-geolocation` and Android/iOS OS permissions in `ui/src-tauri/` when mobile attendance ships.
*   **Optional Interactive Map Preview:** Add a map preview (e.g., Leaflet/OSM) if admins later need visual geofence radius tuning inside the app.

## Additional Resources

*   [Repository Root Blueprint](../../EGM.md)
*   [Design Specifications Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [API Response Standard](./api.md)
*   [Event (`event`)](./event.md)
*   [Organization (`org`)](./org.md)
*   [Reference (`ref`)](./ref.md)
*   [Tenant (`tenant`)](./tenant.md)
*   [User (`user`)](./user.md)
*   [Tauri Wrapper](./tauri.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Implementation is partitioned into 5 incremental, buildable phases.

### Phase 1: Ent Schemas & Code Generation

**Checkpoint:** `mise run ent` exits 0 and `go build ./ent/...` passes.

1.  **`ent/schema/place.go` (Create)** — Define `Place` entity mapped to table `places` with `IDMixin`, `AuditMixin`, `SoftDeleteMixin`, scalar fields (`paroki_id`, `org_id`, `visibility`, `name`, `address`, `latitude`, `longitude`, `radius_meters`, `map_url`, `notes`), PostgreSQL `entsql.Checks` (`places_coords_pair_chk`, `places_lat_range_chk`, `places_lng_range_chk`, `places_radius_range_chk`, `places_paroki_public_chk`), composite indexes (`(paroki_id, org_id, name)`, `(paroki_id, visibility, name)`, `(paroki_id, created_at, id)`), and single-column index `(org_id)`.
2.  **`ent/schema/event.go` (Modify)** — Add optional nillable `field.UUID("place_id", uuid.UUID{}).Optional().Nillable()` and index `(paroki_id, place_id)`.
3.  **`ent/**` (Generated via `mise run ent`)** — Regenerate Ent graph client (do not run `mise run migrate:diff` or modify `migrations/*.sql`).

### Phase 2: Standalone `internal/place` Feature & Tests

**Checkpoint:** `go test -race ./internal/place/...` passes against ParadeDB (`TEST_DSN`).

4.  **`internal/place/domain/errors.go` (Create)** — Sentinel errors `ErrPlaceNotFound` (`404 PLACE_NOT_FOUND`), `ErrForbidden` (`403 PLACE_FORBIDDEN`), `ErrPlaceInUse` (`409 PLACE_IN_USE`), `ErrUnsupportedMapURL` (`422 PLACE_UNSUPPORTED_MAP_URL`), and `ErrMapResolveFailed` (`502 PLACE_MAP_RESOLVE_FAILED`).
5.  **`internal/place/domain/dto.go` (Create)** — Visibility constants (`public`, `private`), bounds constants (`DefaultRadiusMeters = 100`, `MinRadiusMeters = 10`, `MaxRadiusMeters = 5000`, `MaxNameLength = 160`, `MaxAddressLength = 500`, `MaxMapURLLength = 2048`, `MaxNotesLength = 5000`), `PlaceRef` projection (`ID`, `OrgID`, `Visibility`, `Name`, `Address`, `Latitude`, `Longitude`, `RadiusMeters`, `MapURL`, `Deleted`), `PlaceResponse` (`id`, `parokiId`, `orgId`, `orgName`, `visibility`, `name`, `address`, `latitude`, `longitude`, `radiusMeters`, `mapUrl`, `notes`, `canManage`, `createdAt`, `updatedAt`, `createdBy`, `updatedBy`), `SearchPlacesRequest`, `PlaceSearchFilter` (`orgId`, `parokiWideOnly`, `includeParokiWide`, `visibility`, `myOrgsOnly`), `CreatePlaceRequest` (`RadiusMeters *int`), `UpdatePlaceRequest` (with `*bool` clear flags `clearAddress`, `clearCoordinates`, `clearMapUrl`, `clearNotes`), `ResolveMapURLRequest`, and `ResolveMapURLResponse`.
6.  **`internal/place/repo/repo.go` (Create)** — Ent queries for `places`: `Create`, `Update`, `SoftDelete`, `GetByID` (with `includeDeleted bool`), `Search` (`-createdAt` keyset cursor pagination with orthogonal filter predicates and private org-membership visibility filtering), and `ExistsActiveByOrgID` (`deleted_at IS NULL`).
7.  **`internal/place/service/service.go` (Create)** — Define `OrgReader`, `EventInUseChecker` callback type, `Service` struct (holding `*http.Client` for map URL resolution), and `New(...)` constructor without importing `fiber` or `httpx`.
8.  **`internal/place/service/place.go` (Create)** — Business logic for `SearchPlaces`, `GetPlace`, `CreatePlace`, `UpdatePlace` (service-level `tenant:paroki-admin` / `org:admin` checks, `strings.TrimSpace` on `name`, finite paired coordinate validation, `422` on set+clear conflicts and partial coordinate updates, `409 PLACE_IN_USE` on `public -> private` downgrade), `DeletePlace` (unconditional soft-delete), `IsOrgInUse`, and `GetPlaceForEvent`.
9.  **`internal/place/service/map_url.go` (Create)** — `ParseGoogleMapsCoords(rawURL string)` (`!3d!4d` > `q`/`ll`/`query` > `@lat,lng`) and `ResolveMapURL(ctx, rawURL)` using stdlib `*http.Client` `HEAD` (`3s` timeout, max `3` hops, allowlisted Google Maps hosts + `/maps*` path check on every hop, `net.Dialer` `DialContext` resolved-IP guard, zero body bytes read), with service-level `tenant:paroki-admin` or any-org `org:admin` check.
10. **`internal/place/service/map_url_test.go` (Create)** — Unit tests via custom `http.RoundTripper` / `httptest.NewServer` covering `!3d!4d` precedence over `@lat,lng`, `?q=`/`?ll=`/`query=`, redirect chains, host/path allowlist enforcement, redirect-hop SSRF rejection, max-hop cap, `HEAD 405`, timeout (`502`), and invalid URLs (`422`).
11. **`internal/place/handler/handler.go` (Create)** — Thin Fiber v3 handlers with Swag v2 annotations (`@Summary`, `@Description`, `@ID`, `@Tags`, `@Produce`, `@Param`, `@Success`, `@Failure`, `@Router`) for `POST /api/places/search`, `GET /api/places/:id`, `POST /api/places`, `PATCH /api/places/:id`, `DELETE /api/places/:id`, and `POST /api/places/resolve-map-url`.
12. **`internal/place/mcp.go` (Create)** — Register 4 non-destructive MCP tools (`place_list` with `UserScope: true`, `place_get`, `place_create`, `place_update`), all enforcing `RequireTenant`, with explicit `MCPPlace` input/output structs.
13. **`internal/place/place.go` (Create)** — Public facade wiring `repo`, `service`, `handler`, `orgReaderAdapter`, `Register(api fiber.Router)`, `RegisterPermissions(ctx context.Context, e *authz.Enforcer) error` (`PermPlaces = authz.Permission("place", "places")`), `RegisterMCP(s *mcp.Server)`, `IsOrgInUse`, `SetEventInUseChecker`, and `GetPlaceForEvent`.
14. **`internal/place/place_test.go` (Create)** — API suite embedding `testutil.ApiTestSuite[any]` verifying parish-admin vs org-admin CRUD, `user:super-admin` `403 PLACE_FORBIDDEN` (no bypass), `liturgi:admin` read-only access, `private` org visibility isolation (`403` on GET, excluded on search), coordinate pairing/bounds/NaN and set+clear conflicts (`422`), `public -> private` downgrade rejection (`409 PLACE_IN_USE`), unconditional soft-delete + linked-event read-through, `DELETE /api/orgs/:id` `409 ORG_IN_USE` while active place exists, orthogonal search filter matrix, and `resolve-map-url` authz/validation.
15. **`internal/place/mcp_test.go` (Create)** — MCP suite verifying `place_list`, `place_get`, `place_create`, and `place_update` tenant and org-visibility enforcement.

### Phase 3: `event` & `ref` Integration, App Wiring & OpenAPI Generation

**Checkpoint:** `mise run api` exits 0 and `go test -race ./internal/place/... ./internal/event/... ./internal/org/... ./internal/ref/...` passes.

16. **`internal/event/domain/dto.go` (Modify)** — Add `EventPlaceSummary`, `PlaceID *uuid.UUID` and `Place *EventPlaceSummary` on `EventResponse`, `PlaceID *uuid.UUID` on `CreateEventRequest`, and `PlaceID *uuid.UUID` + `ClearPlaceID *bool` on `UpdateEventRequest`.
17. **`internal/event/repo/event.go` (Modify)** — Add `PlaceID *uuid.UUID` to `CreateEventInput`, `buildEventCreate`, `UpdateEventInput` (with `ClearPlaceID bool`), and `UpdateEvent`; add `HasPublicEventUsingPlace(ctx, parokiID, placeID)` querying active (`deleted_at IS NULL`) `public` events referencing `place_id`.
18. **`internal/event/service/service.go` (Modify)** — Define `PlaceInfo` struct (`ID`, `OrgID`, `Visibility`, `Name`, `Address`, `Latitude`, `Longitude`, `RadiusMeters`, `MapURL`, `Deleted`), `PlaceReader` interface (`GetPlaceForEvent`), and `SetPlaceReader`.
19. **`internal/event/service/event.go` (Modify)** — Validate `placeId` attachment scope (parish -> parish only; Org X -> parish or Org X; `public` event -> `public` place only) on `CreateEvent`, `UpdateEvent`, and every affected occurrence in `updateFutureSeries` (`scope: "future"`), reject `placeId && clearPlaceId` (`422`), reject `private -> public` visibility switch when linked to a `private` place (`422`), auto-fill/overwrite snapshot `location`/`location_url` on place selection/switch, retain `location`/`location_url` on `clearPlaceId: true`, populate `EventResponse.Place` on `GetEvent` with defense-in-depth redaction for unauthorized `private` places, and expose `HasPublicEventUsingPlace`.
20. **`internal/event/service/media_ics.go` (Modify)** — Emit RFC 5545 `GEO:%.6f;%.6f` in `BuildEventICS` when the linked place (after defense-in-depth redaction) has coordinates.
21. **`internal/event/event.go` (Modify)** — Re-export `PlaceInfo` / `PlaceReader`, expose `SetPlaceReader` and `HasPublicEventUsingPlace`.
22. **`internal/event/mcp.go` (Modify)** — Add `PlaceID *string` and `Place *MCPEventPlaceSummary` on `MCPEvent`, `PlaceID *string` on `EventCreateInput`, and `PlaceID *string` + `ClearPlaceID *bool` on `EventUpdateInput`.
23. **`internal/event/event_test.go` & `internal/event/mcp_test.go` (Modify)** — Test parish/org/visibility attachment `422` matrix, snapshot auto-fill and custom override, `PATCH` place switch and `clearPlaceId: true`, `scope: "future"` `private -> public` guard, single-event defense-in-depth redaction, `.ics` `GEO:` output, soft-deleted place read-through, and MCP `placeId` support.
24. **`internal/ref/repo/paroki.go` (Modify)** — Add active (`deleted_at IS NULL`) `places` count check to `HasParokiChildren` (`409 REF_IN_USE`).
25. **`internal/app/domus.go` (Modify)** — Construct `placeFeature := place.New(db, enforcer, userFeature, orgFeature)`, append to `features := []Feature{...}` (wired into `getFiber` and `mcpx.NewServer`), pass `placeFeature` to `authz.RegisterFeatures(ctx, enforcer, ...)`, add `eventPlaceAdapter` bridging `place.PlaceRef` to `event.PlaceInfo`, and wire `orgFeature.RegisterInUseChecker(placeFeature.IsOrgInUse)`, `placeFeature.SetEventInUseChecker(eventFeature.HasPublicEventUsingPlace)`, and `eventFeature.SetPlaceReader(eventPlaceAdapter{places: placeFeature})`.
26. **`api/swagger.json` & `ui/app/shared/api/schema.d.ts` (Modify — Generated via `mise run api`)** — Regenerate OpenAPI 3.1 spec and TypeScript schema types (never hand-edit).

### Phase 4: Frontend `place` Feature, `event` Picker & i18n

**Checkpoint:** `mise run qc:ui` (Biome, `react-router typegen && tsc`, Vitest/Bun tests, build) exits 0.

27. **`ui/app/shared/i18n/locales/id.ts` (Modify)** — Add `apps.place`, `place.*`, and new `event.place*` Bahasa Indonesia translation keys.
28. **`ui/app/features/place/api/keys.ts` (Create)** — TanStack Query key factory for `place`.
29. **`ui/app/features/place/api/types.ts` (Create)** — Schema type aliases from `~/shared/api/schema`.
30. **`ui/app/features/place/api/errors.ts` (Create)** — Error code map (`PLACE_NOT_FOUND`, `PLACE_FORBIDDEN`, `PLACE_IN_USE`, `PLACE_UNSUPPORTED_MAP_URL`, `PLACE_MAP_RESOLVE_FAILED`).
31. **`ui/app/features/place/api/queries.ts` (Create)** — `usePlacesSearch` and `usePlace` hooks.
32. **`ui/app/features/place/api/actions.ts` (Create)** — `useCreatePlace`, `useUpdatePlace`, `useDeletePlace`, and `useResolveMapUrl` mutations with cache invalidation.
33. **`ui/app/features/place/app.ts` (Create)** — Launcher entry `{ id: "place", path: "/place", order: 7, plate: 4, icon: MapPin }`.
34. **`ui/app/features/place/routes.ts` (Create)** — React Router entries for `/place`, `/place/new`, `/place/:placeId`.
35. **`ui/app/features/place/model.ts` (Create)** — Scope/visibility/radius constants and 1-line Google Maps preview URL helper.
36. **`ui/app/features/place/components/PlaceCoordinatesInput.tsx` (Create)** — GPS input with no third-party map SDK: `"Use my location"` (`navigator.geolocation` with `enableHighAccuracy: true`, `±Xm` accuracy badge, warning when `accuracy > radiusMeters`, inline fallback hint when geolocation is unavailable or denied), Google Maps URL paste calling `POST /api/places/resolve-map-url`, manual `latitude`/`longitude`/`radiusMeters` inputs, and `"Open in Google Maps"` preview link.
37. **`ui/app/features/place/pages/PlacesPage.tsx` (Create)** — Searchable venue directory with scope tabs (All, Parish, My Orgs).
38. **`ui/app/features/place/pages/PlaceCreatePage.tsx` (Create)** — Full-page venue creation form respecting backend RBAC (`tenant:paroki-admin` for parish scope, `org:admin` for org scope, no `user:super-admin` bypass).
39. **`ui/app/features/place/pages/PlaceDetailPage.tsx` (Create)** — Read-first detail page with per-section inline `PATCH`, `"Open in Google Maps"` preview link, and delete confirmation.
40. **`ui/app/features/event/components/PlacePicker.tsx` (Create)** — Debounced venue selector calling `POST /api/places/search` via `~/shared/api/client` with `parokiWideOnly` / `orgId` + `includeParokiWide` + `visibility` filters, empty/error states, and clear action.
41. **`ui/app/features/event/pages/EventCreatePage.tsx` (Modify)** — Mount `PlacePicker`, auto-fill `location`/`locationUrl` on selection while keeping overrides editable, and send `placeId`.
42. **`ui/app/features/event/pages/EventDetailPage.tsx` (Modify)** — Display linked venue badge and `"Open in Google Maps"` link; mount `PlacePicker` in the Location section card in edit mode; handle `private -> public` visibility toggle by clearing incompatible `private` place selection with notice.
43. **`ui/app/features/event/api/errors.ts` (Modify)** — Add `PLACE_NOT_FOUND` / `PLACE_FORBIDDEN` fallback messages for event-place linkage errors.

### Phase 5: EGM Contracts, Cross-Doc Updates & Full QC

**Checkpoint:** `mise run qc` exits 0.

44. **`internal/place/EGM.md` (Create)** — Co-located EGM directory contract for `internal/place/`.
45. **`ui/app/features/place/EGM.md` (Create)** — Co-located EGM directory contract for `ui/app/features/place/`.
46. **`docs/designs/event.md` (Modify)** — Document optional `events.place_id`, `PlaceReader`, and `.ics` `GEO:` integration.
47. **`docs/designs/org.md` (Modify)** — Add active `places` to the `409 ORG_IN_USE` deletion guard list.

### Verification Plan

*   **Schema & Contract Generation:** `mise run ent` and `mise run api` exit 0 and regenerate valid Ent, OpenAPI 3.1, and TypeScript types.
*   **Go Unit & Integration Tests:** `go test -race ./internal/place/... ./internal/event/... ./internal/org/... ./internal/ref/...` passes against ParadeDB (`TEST_DSN`).
*   **UI Lint, Typecheck, Tests & Build:** `mise run qc:ui` (`biome check`, `react-router typegen && tsc`, `bun test`, `vite build`) exits 0, and manual/grep check confirms zero `~/features/*` cross-feature imports in `ui/app/features/{place,event}`.
*   **Full Quality Gate:** `mise run qc` (`gofmt`, `go vet`, `golangci-lint`, `govulncheck`, `go test -race ./...`, UI checks) exits 0.

--------------------------------------------------------------------------------

*Drafted with EGM*
