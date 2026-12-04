# Event (`event`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Event (`event`) feature manages parish-wide events (`org_id IS NULL`) and organization-owned events (`org_id IS NOT NULL`) within an active parish tenant (`paroki_id`). It provides configurable [Ref (`ref`)](./ref.md) (`event_type`) classification via the `jenis` (event type) field, pre-materialized recurring event series (`series_id`), S3 cover and attachment uploads, meeting notes (`note`), online/map links (`location_url`), RFC 5545 `.ics` export, RSVP tracking, and background reminder scheduling.

## The Problem

Parishes and their internal organizations (youth groups (OMK), choirs, territorial communities, committees) need a unified calendar that respects organizational privacy boundaries while allowing parish-wide visibility for public activities and Mass schedules. Virtual recurrence rules (`RRULE`) complicate per-occurrence RSVPs, meeting notes, liturgical officer/song assignments, and deterministic reminder delivery.

## Goals

*   Support parish-wide events (`org_id IS NULL`, always `public`) managed by `tenant:paroki-admin` (or `liturgi:admin` when `jenis == "misa"`) and organization-owned events (`org_id IS NOT NULL`, `public` or `private`) managed by active `org:admin` of `org_id`.
*   Pre-materialize recurring event series (`series_id`, `recurrence_freq`, `recurrence_interval`, `recurrence_until`, `series_index`, `series_count`) in parish local timezone (`tenants.timezone`) with `scope: "single" | "future"` update and soft-delete semantics.
*   Provide idempotent RSVP tracking (`going`, `maybe`, `not_going`) with grace-period cutoff enforcement (`409 EVENT_RSVP_CLOSED`), summary aggregation, and cursor-paginated RSVP search.
*   Support S3 cover/attachment uploads (`POST /api/events/media/upload` with hot-reloaded `storage.s3.*` settings), meeting notes (`note`), `location_url`, and RFC 5545 `.ics` calendar export (`GET /api/events/:id/ics`).
*   Deliver creation/cancellation/reschedule notifications and background `h-24h`/`h-1h` (24-hour and 1-hour before start) reminders respecting user Quiet Hours (`22:00-06:00` in `users.timezone`), and expose 6 MCP tools (`event_*`) with deterministic timezone conversion.

## Non-Goals

*   Private parish-wide events (`org_id IS NULL` is always `public`).
*   RSVP by non-members on organization-owned events.
*   `max_capacity`, `guests_count`, or QR check-in workflows.
*   Stored `"completed"` status (derived dynamically from `status == "scheduled" && now > end_at`).
*   Virtual on-the-fly `RRULE` expansion.
*   Liturgy officer and song tables (extracted to [Liturgi (`liturgi`)](./liturgi.md)).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Organization Admin Creates a Recurring Event Series with Media

*   **Given**: An authenticated active `org:admin` of `org_id` within an active `paroki` navigates to `/event/new`.
*   **When**: The admin uploads a cover/attachment via `POST /api/events/media/upload` and submits `POST /api/events` with `orgId`, `visibility` (`public` or `private`), and `recurrence: { freq, interval?, until?, count? }`.
*   **Then**: The server validates time range (`end_at > start_at`), parish-scoped `s3Key` prefix (`events/<paroki_id>/`), and recurrence bounds (`2..52` occurrences, `interval` `1..12`), steps dates in parish local timezone (`tenants.timezone`) before converting to UTC, atomically persists all occurrences sharing `series_id`, and notifies active organization members once per series (`notifyEventCreated`).

### CUJ 2: Parishioner Views Visible Events, Exports `.ics`, and Submits RSVP

*   **Given**: An authenticated `user:user` with an active `paroki` searches `/event` (`POST /api/events/search`) and opens `/event/:eventId` (`GET /api/events/:id`).
*   **When**: The user downloads `GET /api/events/:id/ics` and submits `POST /api/events/:id/rsvp` (`{ status, note? }`) or `DELETE /api/events/:id/rsvp`.
*   **Then**: Private organization events return `403 EVENT_FORBIDDEN` to non-members on both read and `.ics` export; parish-wide RSVPs are open to all active parish `tenant_members`; org event RSVPs are restricted to active org members; and RSVP mutations after cutoff (`rsvp_enabled == false`, `status == "cancelled"`, or `now > effectiveDeadline`) return `409 EVENT_RSVP_CLOSED`.

### CUJ 3: Admin Updates or Cancels Future Occurrences and Triggers Reminders

*   **Given**: An existing recurring event series exists with `going`/`maybe` RSVP respondents and `internal/app` runs `RunReminderTick` every `1m` via `startTrackedScheduler`.
*   **When**: An authorized admin calls `PATCH /api/events/:id` with `scope: "future"` to reschedule `start_at` or cancel, or calls `DELETE /api/events/:id?scope=future`.
*   **Then**: `PATCH` shifts wall-clock time-of-day and duration across `start_at >= target.start_at` within the same calendar day (keeping `note` per-instance unless explicitly sent) and notifies `going`/`maybe` respondents (plus `liturgi_petugas` via injected callback for parish Mass) across all updated occurrences. Separately, `RunReminderTick` dispatches `h-24h` and `h-1h` reminders outside user Quiet Hours (`22:00-06:00`) with `user_notification_logs` deduplication.

## Technical Plan (Architecture)

### High-Level Architecture

```text
Web UI (/event, /event/new, /event/:eventId)  &  Sub-Agent Mikael (MCP, agent.md)
  │  HTTP JSON / Multipart / ICS (RequireAuth + RequireTenant)   │  6 MCP Tools
  ▼                                                              ▼
internal/event/handler/handler.go                    internal/event/mcp.go
  └──────────────────────────┬───────────────────────────────────┘
                             ▼
                  internal/event/service/
                    ├── ent/schema/{event,event_rsvp}.go (Tenant-scoped by paroki_id)
                    ├── s3x.Client (hot-reloaded via storage.s3.* settings)
                    ├── internal/tenant (membership & tenants.timezone)
                    ├── internal/org (org membership/admin & 409 ORG_IN_USE guard)
                    ├── internal/ref (event_type lookup)
                    ├── internal/user (NotifyUser/NotifyUsers & user_notification_logs)
                    ├── PlaceReader callback (wired to internal/place by internal/app)
                    └── SetLiturgiRecipientReader callback (wired by internal/app)
```

### Data Model & State

#### `events` (`ent/schema/event.go`)

Mixins (defined in [Global Conventions](./conventions.md)): `IDMixin` (UUID primary key), `AuditMixin` (`created_at`/`updated_at`), `SoftDeleteMixin` (`deleted_at`).

*   **Fields:**
    *   `paroki_id` (`uuid.UUID`)
    *   `org_id` (`*uuid.UUID`, `NULL` = parish-wide)
    *   `place_id` (`*uuid.UUID`, optional linked `Place` ID)
    *   `series_id` (`*uuid.UUID`)
    *   `recurrence_freq` (`*enum`: `daily` | `weekly` | `monthly`)
    *   `recurrence_interval` (`*int`)
    *   `recurrence_until` (`*time.Time`, UTC)
    *   `series_index` (`*int`, `1..N`)
    *   `series_count` (`*int`)
    *   `jenis` (`*string`, `ref.Lookup` `event_type` — event type code, e.g. `"misa"` for Mass)
    *   `title` (`string`)
    *   `description` (`*string`)
    *   `note` (`*string`)
    *   `location` (`*string`)
    *   `location_url` (`*string`)
    *   `cover_url` (`*string`)
    *   `cover_s3_key` (`*string`)
    *   `attachments` (`[]EventAttachment` JSONB: `{ type: "image"|"pdf"|"document", title, s3Key?, viewUrl, downloadUrl?, mimeType?, sizeBytes? }`)
    *   `start_at` (`time.Time`, UTC)
    *   `end_at` (`time.Time`, UTC)
    *   `visibility` (`enum`: `public` | `private`, default `public`)
    *   `rsvp_enabled` (`bool`, default `true`)
    *   `rsvp_deadline` (`*time.Time`, UTC)
    *   `status` (`enum`: `scheduled` | `cancelled`, default `scheduled`)
*   **Edge:** `rsvps` -> `EventRSVP`.
*   **Indexes:** `(paroki_id, start_at)`, `(paroki_id, org_id, start_at)`, `(paroki_id, place_id)`, `(paroki_id, jenis, start_at)`, `(paroki_id, series_id, start_at)`, `(paroki_id, visibility, status, start_at)`, `(status, start_at)`, `(org_id)`.

#### `event_rsvps` (`ent/schema/event_rsvp.go`)

Mixins: `IDMixin`, `AuditMixin` (hard-delete).

*   **Fields:** `paroki_id` (`uuid.UUID`), `event_id` (`uuid.UUID`), `user_id` (`uuid.UUID`), `status` (`enum`: `going` | `maybe` | `not_going`), `note` (`*string`).
*   **Edge:** `event` -> `Event`.
*   **Indexes:** `(event_id, user_id)` unique, `(event_id, status, updated_at)`, `(event_id, created_at, id)`, `(paroki_id, user_id)`.

### HTTP Endpoints (`internal/event/handler/handler.go`)

All endpoints require `RequireAuth` + `RequireTenant` (from [API Response Standard](./api.md)):

*   `POST /api/events/search` (`200`) — search visible events with `q` (matches `title`, `description`, `location`, `note`) and `EventSearchFilter` (`orgId`, `parokiWideOnly`, `jenis`, `seriesId`, `from`, `to`, `endFrom`, `visibility`, `status`, `myOrgsOnly`), cursor pagination.
*   `POST /api/events/media/upload` (`201`) — `multipart/form-data` (`file` max `20 MiB`, optional `title`) stored at `events/<paroki_id>/<yyyy>/<mm>/<uuid>-<sanitized_filename>`; returns `{ type, title, s3Key, viewUrl, downloadUrl, mimeType, sizeBytes }`.
*   `GET /api/events/:id` (`200`) — full event detail + `place` (if `place_id` is set and visible to caller), `myOrgRole`, `canManage`, `canRsvp`, `myRsvp`, `rsvpSummary`, `rsvpOpen`.
*   `GET /api/events/:id/ics` (`200`, `text/calendar; charset=utf-8`) — RFC 5545 `VCALENDAR`/`VEVENT` download; emits `GEO:<latitude>;<longitude>` (`%.6f;%.6f`) when the resolved `place` has non-nil coordinates.
*   `POST /api/events` (`201`) — create single event or pre-materialized recurring series (`recurrence`: `{ freq, interval?, until?, count? }`).
*   `PATCH /api/events/:id` (`200`) — update metadata, `clearLocationUrl`, `clearCover`, `clearNote`, `clearRsvpDeadline`, `status`, with `scope: "single" | "future"`.
*   `DELETE /api/events/:id` (`204`) — soft-delete with `?scope=single|future` (leaves `series_index`/`series_count` on remaining occurrences unchanged).
*   `POST /api/events/:id/rsvp` (`200`) — idempotent upsert `{ status, note? }`.
*   `DELETE /api/events/:id/rsvp` (`204`) — hard-delete caller's RSVP.
*   `GET /api/events/:id/rsvps/summary` (`200`) — `{ eventId, going, maybe, notGoing, totalResponded, totalActiveMembers, unresponded }` (`totalActiveMembers` counts active `tenant_members` for parish-wide events and active org members for org events).
*   `POST /api/events/:id/rsvps/search` (`200`) — cursor-paginated RSVP list (`q`, `filter.status`). On parish-wide events, `email` and `phone` are redacted (and `q` searches names/notes only) for non-managers (`!canManage`).

### Go Facade, Runtime Settings, Casbin & MCP (`internal/event/`)

*   **Facade (`internal/event/event.go`):** Re-exports `Event`, `EventAttachment`, `EventRecurrenceInput`, `UploadEventMediaResponse`, `SearchEventsRequest`, `EventSearchFilter`, `CreateEventRequest`, `UpdateEventRequest`, `RSVP`, `RSVPSummary`, `PlaceReader`, `PermEvents`, `PermRSVPs`, `ErrEventNotFound`, `ErrForbidden`, `ErrInvalidTimeRange`, `SetS3Client`, `SetPlaceReader`, `SetLiturgiRecipientReader`, `RegisterSettings`, `SearchEvents`, `GetEvent`, `CreateEvent`, `UpdateEvent`, `DeleteEvent`, `RunReminderTick`, and `StartReminderScheduler` (`RunReminderTick` is wired via `startTrackedScheduler` in `internal/app/domus.go`).
*   **Runtime Settings (`RegisterSettings`):** Registers 6 global S3 settings (`storage.s3.endpoint`, `storage.s3.region`, `storage.s3.bucket`, `storage.s3.access_key_id`, `storage.s3.secret_access_key`, `storage.s3.public_base_url`) in `*setting.Store` ([Global Conventions](./conventions.md)) with hot-reload S3 client wiring.
*   **Casbin (`RegisterPermissions`):** `event:events` (`read`: `user:user`, `tenant:paroki-admin`, `org:member`, `org:admin`; `write`: `tenant:paroki-admin`, `org:admin`) and `event:rsvps` (`read`/`write`: `user:user`, `tenant:paroki-admin`, `org:member`, `org:admin`).
*   **MCP Tools (`internal/event/mcp.go`, `RegisterMCP`):**
    *   `event_list` (sets `UserScope: true`), `event_get`, `event_create` (accepts nested `recurrence`: `*MCPEventRecurrenceInput { freq, interval?, count?, until? }`), `event_update` (with `scope: "single" | "future"`), `event_rsvp`, `event_list_rsvps`.
    *   Deterministic timezone conversion: resolves `*time.Location` from active parish `tenants.timezone` (fallback `"Asia/Makassar"`), parses wall-clock (`YYYY-MM-DDTHH:MM:SS`, `YYYY-MM-DDTHH:MM`, `YYYY-MM-DD`) and RFC 3339 inputs to UTC, and formats output `MCPEvent` timestamps in local offset with a `timezone` field.
*   **Go Config & Constants:** `Config` (`DefaultVisibility = "public"`, `RSVPGracePeriod = 30m`), `MaxRecurrenceOccurrences = 52`, `MaxEventAttachments = 10`, `MaxEventMediaBytes = 20 MiB`.

### UI Routes (`ui/app/features/event/routes.ts`)

*   `/event` (`EventsPage.tsx`), `/event/new` (`EventCreatePage.tsx`), `/event/:eventId` (`EventDetailPage.tsx`).
*   For `jenis === "misa"`, `/event/:eventId` links to `/liturgi/:eventId`.

### Behavior, Invariants & Side Effects

*   **Ownership & Visibility:**
    *   Org events (`org_id != nil`): write/delete restricted to active `org:admin` of `org_id` (no `tenant:paroki-admin` or `user:super-admin` bypass). `private` events are visible and `.ics`-exportable only to active members of `org_id`.
    *   Parish-wide events (`org_id == nil`): write/delete restricted to `tenant:paroki-admin` (or `liturgi:admin` when `jenis == "misa"`). Always `public`; RSVP open to all active parish `tenant_members`.
*   **Recurrence Expansion:**
    *   Max `52` occurrences (`MaxRecurrenceOccurrences = 52`), min `2` when `recurrence` is set; `interval` in `1..12`.
    *   Date stepping (`AddDate`) runs in parish local timezone (`tenants.timezone`) before converting to UTC, stored atomically with shared `series_id`.
    *   `PATCH` with `scope: "future"` shifts wall-clock time-of-day and duration across `start_at >= target.start_at` within the same calendar day (`422 CROSSES_MIDNIGHT` if shifted across midnight); `note` stays per-instance unless explicitly sent.
*   **RSVP Cutoff & Concurrency:** Closed (`409 EVENT_RSVP_CLOSED`) when `rsvp_enabled == false`, `status == "cancelled"`, or `now > effectiveDeadline` (`rsvp_deadline` if set, else `start_at + 30m`). Concurrent `UpsertRSVP` calls recover from unique-index races cleanly.
*   **S3 Key Validation & Retention:** `CoverS3Key` and `Attachments[].S3Key` must start with `events/<paroki_id>/`. S3 objects are retained when covers/attachments are cleared or events are soft-deleted (so sibling series occurrences remain valid without S3 GC).
*   **Place Attachment, Redaction & `.ics` `GEO:`:**
    *   Optional `place_id` is validated via `PlaceReader` (`SetPlaceReader`): parish-wide events (`org_id == nil`) may only attach parish-wide places (`place.org_id == nil`, else `422 PLACE_SCOPE_MISMATCH`); organization events may attach parish-wide places or places owned by the same `org_id`. Public events (`visibility == "public"`) cannot attach a `private` place (`422 PRIVATE_PLACE_ON_PUBLIC_EVENT`).
    *   Attaching a place snapshots `location` and `location_url` from the place unless explicitly overridden; `clearPlaceId` unlinks `place_id`.
    *   On read (`populateEventPlace`), `PlaceReader.GetPlaceForEvent(..., includeDeleted: true)` preserves historical metadata (`deleted: true`) for soft-deleted places, while `private` org places are redacted (`place = nil`) for non-members of the place's organization.
    *   `GET /api/events/:id/ics` emits `GEO:<latitude>;<longitude>` (`%.6f;%.6f`) when `ev.Place` is populated with non-nil `Latitude` and `Longitude` (omitted if redacted or coordinates are absent).
*   **Notifications & Reminders:**
    *   Org creation notifies active org members once per single/recurring series (`notifyEventCreated`); cancellation or `start_at` reschedule notifies `going`/`maybe` respondents (and `liturgi_petugas` via `SetLiturgiRecipientReader` for parish Mass) across all updated occurrences, linking to `/event/<id>` (or `/liturgi/<id>` for parish Mass).
    *   `RunReminderTick` runs every `1m` via `startTrackedScheduler` in `internal/app/domus.go`: cleans up `user_notification_logs` older than 7 days, queries scheduled events in `[now, now + 36h]`, isolates per-event errors, and dispatches `h-24h` (shifted to `20:00` local if falling in `22:00-06:00` Quiet Hours) and `h-1h` (held until `06:00` local) reminders to `going`/`maybe` RSVP respondents via [User (`user`)](./user.md) `NotifyUser`.

### Errors & Edge Cases

*   `400 TENANT_REQUIRED` — missing active parish tenant.
*   `400 EVENT_INVALID_TIME_RANGE` — `end_at <= start_at` or `rsvp_deadline > end_at`.
*   `403 EVENT_FORBIDDEN` — unauthorized mutation, private event read/`.ics`, or RSVP by non-member.
*   `404 EVENT_NOT_FOUND` — missing or soft-deleted event in active parish.
*   `409 EVENT_RSVP_CLOSED` — RSVP mutation when disabled, cancelled, or past cutoff.
*   `422 EVENT_STORAGE_UNCONFIGURED` (`ErrStorageUnconfigured`) — S3 media upload attempted without configured S3 settings.
*   `422 VALIDATION_ERROR` — invalid recurrence bounds, `private` parish-wide event, non-`http(s)` URL, `> 10` attachments, `> 20 MiB` upload, disallowed MIME type, `INVALID_S3_KEY` (non-parish S3 key), or `CROSSES_MIDNIGHT` (future-series reschedule crossing midnight).

### Dependencies

*   [Tenant (`tenant`)](./tenant.md) (`parish membership` & `tenants.timezone`), [Organization (`org`)](./org.md) (org membership/admin), [Ref (`ref`)](./ref.md) (`event_type` lookups), [User (`user`)](./user.md) (`NotifyUser`/`NotifyUsers`, `users.timezone`, `user_notification_logs`), `internal/platform/s3x`.

## Alternatives Considered

### Alternative A: Virtual On-the-Fly `RRULE` Expansion

*   **Pros**: Fewer database rows for long-running recurring schedules.
*   **Cons**: Occurrences lack persistent UUIDs, breaking foreign references from `event_rsvps`, `liturgi_petugas`, `liturgi_lagu`, per-occurrence meeting notes, and deterministic reminder deduplication.
*   **Reason for Rejection**: Pre-materialized rows (`series_id`, capped at 52 occurrences) give every occurrence a real UUID for RSVPs, liturgy assignments, meeting notes, and reminders.

### Alternative B: Separate Table for Mass Schedules Outside `events`

*   **Pros**: Decouples liturgical schedule schema from general parish events.
*   **Cons**: Duplicates calendar search, timezone handling, RSVP tracking, and notification scheduling across two tables.
*   **Reason for Rejection**: Mass schedules (`jenis = "misa"`, `org_id = NULL`) live in `events` so parish-wide calendar and RSVP share a single record with [Liturgi (`liturgi`)](./liturgi.md).

### Alternative C: Environment Variables for Event Bounds and Grace Periods

*   **Pros**: Allows per-deployment tuning without recompilation.
*   **Cons**: Adds unnecessary configuration keys for fixed product defaults.
*   **Reason for Rejection**: Defaults (`DefaultVisibility = "public"`, `RSVPGracePeriod = 30m`, `MaxRecurrenceOccurrences = 52`, `MaxEventAttachments = 10`, `MaxEventMediaBytes = 20 MiB`) are fixed in Go without extra env vars.

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Tenant (`paroki_id`) and organization (`org_id`) isolation; `org:admin` write authority has no `tenant:paroki-admin` or `user:super-admin` bypass. Private org events block non-member reads and `.ics` downloads with `403 EVENT_FORBIDDEN`. Parish-wide RSVP search redacts `email`/`phone` for non-managers.
    *   Upload validation enforces `20 MiB` max file size, MIME whitelist, max `10` attachments, `events/<paroki_id>/` S3 key prefix, and `http(s)` URL schemes.
*   **Performance & Latency**:
    *   Recurrence creation is bounded to `MaxRecurrenceOccurrences = 52` per transaction, and event/RSVP search endpoints use keyset cursor pagination.
*   **Rollout & Rollback**:
    *   S3 client hot-reloads from `storage.s3.*` runtime settings; unconfigured S3 returns `422 EVENT_STORAGE_UNCONFIGURED` without affecting non-media event operations.

## Risks & Mitigations

*   **Early-Morning `h-1h` Quiet Hours Suppression**: `RunReminderTick` suppresses notifications during `22:00-06:00` local time without shifting `h-1h` earlier, so events starting between `05:30` and `06:00` local time do not receive an `h-1h` reminder (`h-24h` still fires at `20:00` the evening before).
*   **Multi-Replica Scheduler Contention**: Running multiple app replicas triggers concurrent `RunReminderTick` loops; `user_notification_logs` deduplication prevents duplicate deliveries per `(user_id, kind, ref_id, window)` without needing distributed locks.
*   **Presigned S3 URL Expiry**: `toEventResponse` generates 1-hour presigned URLs; stale client caches past 1 hour must refetch `GET /api/events/:id` or `POST /api/events/search`.
*   **S3 Object Retention**: Clearing a cover or soft-deleting an event retains the S3 object to avoid breaking sibling series occurrences.

## Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [API Response Standard](./api.md)
*   [Tauri v2 & Native Push](./tauri.md)
*   [Ref (`ref`)](./ref.md)
*   [User (`user`)](./user.md)
*   [Liturgi (`liturgi`)](./liturgi.md)
*   [Tenant (`tenant`)](./tenant.md)
*   [Organization (`org`)](./org.md)
*   [AI Agent (`agent`)](./agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Implemented Files

1.  **Ent Schemas & Generated Client**
    *   `ent/schema/event.go`, `ent/schema/event_rsvp.go` — `Event` (`SoftDeleteMixin`, recurrence fields, `attachments` JSONB, 7 indexes including `(status, start_at)`) and `EventRSVP` (hard-delete, unique `(event_id, user_id)`, 4 indexes including `(event_id, created_at, id)`).
    *   `ent/` (generated via `mise run ent`).
2.  **Backend Event Feature & App Wiring**
    *   `internal/event/config.go`, `internal/event/event.go`, `internal/event/mcp.go` — Feature facade, `PermEvents`/`PermRSVPs`, `SetS3Client`, `SetLiturgiRecipientReader`, `RegisterSettings`, `RunReminderTick`, `RegisterMCP` (6 `event_*` tools).
    *   `internal/event/domain/dto.go`, `internal/event/domain/errors.go` — Request/response DTOs and sentinel errors.
    *   `internal/event/repo/repo.go`, `internal/event/repo/event.go`, `internal/event/repo/rsvp.go` — Ent persistence, concurrency-safe `UpsertRSVP`, `CountActiveParokiTenantMembers`, `LoadCallerOrgMembers`.
    *   `internal/event/service/service.go`, `internal/event/service/event.go`, `internal/event/service/rsvp.go`, `internal/event/service/media_ics.go`, `internal/event/service/reminder.go` — RBAC, S3 prefix validation, `.ics` export, recurrence expansion (`scope: "single" | "future"`), RSVP PII redaction, and reminder scheduler.
    *   `internal/event/handler/handler.go`, `internal/event/handler/event.go`, `internal/event/handler/rsvp.go` — Fiber v3 HTTP endpoints and Swag annotations.
    *   `internal/app/domus.go`, `internal/liturgi/liturgi.go`, `internal/liturgi/service/lagu.go` — `startTrackedScheduler` wiring and `SetLiturgiRecipientReader` callback.
3.  **Frontend Event Feature**
    *   `ui/app/features/event/app.ts`, `ui/app/features/event/routes.ts`, `ui/app/features/event/model.ts` — SPA routes (`/event`, `/event/new`, `/event/:eventId`) and domain helpers.
    *   `ui/app/features/event/api/keys.ts`, `types.ts`, `errors.ts`, `queries.ts`, `actions.ts` — TanStack Query client hooks.
    *   `ui/app/features/event/components/EventMediaUploadButton.tsx`, `EventRsvpSection.tsx`, `RecurrenceScopeField.tsx` and `ui/app/features/event/pages/EventsPage.tsx`, `EventCreatePage.tsx`, `EventDetailPage.tsx` (links to `/liturgi/:eventId` for `jenis === "misa"`).
    *   `api/swagger.json`, `ui/app/shared/api/schema.d.ts` (generated via `mise run api`).

### Verification Plan

*   **Compilation/Build**: `go build ./...` and `cd ui && bun run typecheck`
*   **Unit & API Integration Tests**: `go test -race ./internal/event/... ./internal/liturgi/... ./internal/app/...` (covers RBAC, visibility/`.ics`, recurrence `scope: "future"`, RSVP cutoff `409 EVENT_RSVP_CLOSED`, `409 ORG_IN_USE`, and Quiet Hours reminders via `internal/event/event_test.go` and `internal/event/mcp_test.go`) and `bun test --cwd ui --pass-with-no-tests`
*   **Full QC**: `mise run qc`

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
