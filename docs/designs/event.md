# Event (`event`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Event (`event`) feature manages parish-wide events (`org_id IS NULL`) and organization-owned events (`org_id IS NOT NULL`) within an active parish tenant (`paroki_id`). It provides dynamic `ref.Lookup` (`event_type`) classification, pre-materialized recurring event series (`series_id`), S3 cover and attachment uploads, meeting notes (`note`), online/map links (`location_url`), RFC 5545 `.ics` export, RSVP tracking, and background reminder scheduling.

## The Problem

Parishes and their internal organizations (OMK, choirs, territorial communities, committees) need a unified calendar that respects organizational privacy boundaries while allowing parish-wide visibility for public activities and Mass schedules. Virtual recurrence rules (`RRULE`) complicate per-occurrence RSVPs, meeting notes, liturgical officer/song assignments, and deterministic reminder delivery.

To solve this, Domus stores both parish-wide and organization-owned events in a tenant-scoped `events` table with pre-materialized recurring occurrences (`series_id`), strict ownership/visibility enforcement, per-occurrence RSVPs (`event_rsvps`), S3 media attachments, RFC 5545 `.ics` export, and a background reminder scheduler respecting user Quiet Hours.

## Goals

*   Support parish-wide events (`org_id IS NULL`, always `public`) managed by `tenant:paroki-admin` (or `liturgi:admin` when `jenis == "misa"`) and organization-owned events (`org_id IS NOT NULL`, `public` or `private`) managed strictly by active `org:admin` of `org_id`.
*   Pre-materialize recurring event series (`series_id`, `recurrence_freq`, `recurrence_interval`, `recurrence_until`, `series_index`, `series_count`) in parish local timezone (`tenants.timezone`) with `scope: "single" | "future"` update and soft-delete semantics.
*   Provide idempotent RSVP tracking (`going`, `maybe`, `not_going`) with grace-period cutoff enforcement (`409 EVENT_RSVP_CLOSED`), summary aggregation, and cursor-paginated RSVP search.
*   Support S3 cover/attachment uploads (`POST /api/events/media/upload` with hot-reloaded `storage.s3.*` settings), meeting notes (`note`), `location_url`, and RFC 5545 `.ics` calendar export (`GET /api/events/:id/ics`).
*   Deliver creation/cancellation/reschedule notifications and background `h-24h`/`h-1h` reminders respecting user Quiet Hours (`22:00-06:00` in `users.timezone`), and expose 6 MCP tools (`event_*`) with deterministic timezone conversion.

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
*   **Then**: The server validates time range (`end_at > start_at`) and recurrence bounds (`2..52` occurrences, `interval` `1..12`), steps dates in parish local timezone (`tenants.timezone`) before converting to UTC, atomically persists all occurrences sharing `series_id`, and notifies active organization members once per series (`notifyEventCreated`).

### CUJ 2: Parishioner Views Visible Events, Exports `.ics`, and Submits RSVP

*   **Given**: An authenticated `user:user` with an active `paroki` searches `/event` (`POST /api/events/search`) and opens `/event/:eventId` (`GET /api/events/:id`).
*   **When**: The user downloads `GET /api/events/:id/ics` and submits `POST /api/events/:id/rsvp` (`{ status, note? }`) or `DELETE /api/events/:id/rsvp`.
*   **Then**: Private organization events return `403 EVENT_FORBIDDEN` to non-members on both read and `.ics` export; parish-wide RSVPs are open to all active parish `tenant_members`; org event RSVPs are restricted to active org members; and RSVP mutations after cutoff (`rsvp_enabled == false`, `status == "cancelled"`, or `now > effectiveDeadline`) return `409 EVENT_RSVP_CLOSED`.

### CUJ 3: Admin Updates or Cancels Future Occurrences and Triggers Reminders

*   **Given**: An existing recurring event series exists with `going`/`maybe` RSVP respondents and `StartReminderScheduler` is running in `cmd/domus/serve.go`.
*   **When**: An authorized admin calls `PATCH /api/events/:id` with `scope: "future"` to reschedule `start_at` or cancel, or calls `DELETE /api/events/:id?scope=future`.
*   **Then**: `PATCH` shifts wall-clock time-of-day and duration across `start_at >= target.start_at` without overwriting calendar dates (keeping `note` per-instance unless explicitly sent), cancellation or `start_at` reschedule notifies `going`/`maybe` respondents, and `RunReminderTick` dispatches `h-24h` and `h-1h` reminders outside user Quiet Hours (`22:00-06:00`) with `user_notification_logs` deduplication.

## Technical Plan (Architecture)

### High-Level Architecture

```text
Web UI (/event, /event/new, /event/:eventId)  &  Sub-Agent Mikael (MCP)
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
                    └── internal/user (NotifyUser/NotifyUsers & StartReminderScheduler)
```

### Data Model & State

#### `events` (`ent/schema/event.go`)

Mixins: `IDMixin`, `AuditMixin`, `SoftDeleteMixin`.

*   **Fields:**
    *   `paroki_id` (`uuid.UUID`)
    *   `org_id` (`*uuid.UUID`, `NULL` = parish-wide)
    *   `series_id` (`*uuid.UUID`)
    *   `recurrence_freq` (`*enum`: `daily` | `weekly` | `monthly`)
    *   `recurrence_interval` (`*int`)
    *   `recurrence_until` (`*time.Time`, UTC)
    *   `series_index` (`*int`, `1..N`)
    *   `series_count` (`*int`)
    *   `jenis` (`*string`, `ref.Lookup` `event_type`)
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
*   **Indexes:** `(paroki_id, start_at)`, `(paroki_id, org_id, start_at)`, `(paroki_id, jenis, start_at)`, `(paroki_id, series_id, start_at)`, `(paroki_id, visibility, status, start_at)`, `(org_id)`.

#### `event_rsvps` (`ent/schema/event_rsvp.go`)

Mixins: `IDMixin`, `AuditMixin` (hard-delete).

*   **Fields:** `paroki_id` (`uuid.UUID`), `event_id` (`uuid.UUID`), `user_id` (`uuid.UUID`), `status` (`enum`: `going` | `maybe` | `not_going`), `note` (`*string`).
*   **Edge:** `event` -> `Event`.
*   **Indexes:** `(event_id, user_id)` unique, `(event_id, status, updated_at)`, `(paroki_id, user_id)`.

### HTTP Endpoints (`internal/event/handler/handler.go`)

All endpoints require `RequireAuth` + `RequireTenant`:

*   `POST /api/events/search` (`200`) — search visible events with `q` (matches `title`, `description`, `location`, `note`) and `EventSearchFilter` (`orgId`, `parokiWideOnly`, `jenis`, `seriesId`, `from`, `to`, `endFrom`, `visibility`, `status`, `myOrgsOnly`), cursor pagination.
*   `POST /api/events/media/upload` (`201`) — `multipart/form-data` (`file` max `20 MiB`, optional `title`) stored at `events/<paroki_id>/<yyyy>/<mm>/<uuid>-<sanitized_filename>`.
*   `GET /api/events/:id` (`200`) — full event detail + `myOrgRole`, `canManage`, `canRsvp`, `myRsvp`, `rsvpSummary`, `rsvpOpen`.
*   `GET /api/events/:id/ics` (`200`, `text/calendar; charset=utf-8`) — RFC 5545 `VCALENDAR`/`VEVENT` download.
*   `POST /api/events` (`201`) — create single event or pre-materialized recurring series (`recurrence`: `{ freq, interval?, until?, count? }`).
*   `PATCH /api/events/:id` (`200`) — update metadata, `clearLocationUrl`, `clearCover`, `clearNote`, `clearRsvpDeadline`, `status`, with `scope: "single" | "future"`.
*   `DELETE /api/events/:id` (`204`) — soft-delete with `?scope=single|future`.
*   `POST /api/events/:id/rsvp` (`200`) — idempotent upsert `{ status, note? }`.
*   `DELETE /api/events/:id/rsvp` (`204`) — hard-delete caller's RSVP.
*   `GET /api/events/:id/rsvps/summary` (`200`) — `{ going, maybe, notGoing, totalResponded, totalActiveMembers, unresponded }`.
*   `POST /api/events/:id/rsvps/search` (`200`) — cursor-paginated RSVP list (`q`, `filter.status`).

### Go Facade, Runtime Settings, Casbin & MCP (`internal/event/`)

*   **Facade (`internal/event/event.go`):** Re-exports `Event`, `EventAttachment`, `EventRecurrenceInput`, `RSVP`, `RSVPSummary`, `PermEvents`, `PermRSVPs`, `(*Feature).SetS3Client(client *s3x.Client)`, `(*Feature).RegisterSettings(s *setting.Store)`, `RunReminderTick`, and `StartReminderScheduler` (wired in `cmd/domus/serve.go`).
*   **Runtime Settings (`RegisterSettings`):** Registers 6 S3 settings (`storage.s3.endpoint`, `storage.s3.region`, `storage.s3.bucket`, `storage.s3.access_key_id`, `storage.s3.secret_access_key`, `storage.s3.public_base_url`) with hot-reload S3 client wiring.
*   **Casbin (`RegisterPermissions`):** `event:events` (`read`: `user:user`, `tenant:paroki-admin`, `org:member`, `org:admin`; `write`: `tenant:paroki-admin`, `org:admin`) and `event:rsvps` (`read`/`write`: `user:user`, `tenant:paroki-admin`, `org:member`, `org:admin`).
*   **MCP Tools (`internal/event/mcp.go`, `RegisterMCP`):**
    *   `event_list`, `event_get`, `event_create` (accepts nested `recurrence`: `*MCPEventRecurrenceInput { freq, interval?, count?, until? }`), `event_update` (with `scope: "single" | "future"`), `event_rsvp`, `event_list_rsvps`.
    *   Deterministic timezone conversion: resolves `*time.Location` from active parish `tenants.timezone` (fallback `"Asia/Makassar"`), parses wall-clock/RFC 3339 inputs to UTC, and formats output `MCPEvent` timestamps in local offset with a `timezone` field.
*   **Go Constants:** `DefaultVisibility = "public"`, `RSVPGracePeriod = 30m`, `MaxRecurrenceOccurrences = 52`, `MaxEventAttachments = 10`, `MaxEventMediaBytes = 20 MiB`.

### UI Routes (`ui/app/features/event/routes.ts`)

*   `/event` (`EventsPage.tsx`), `/event/new` (`EventCreatePage.tsx`), `/event/:eventId` (`EventDetailPage.tsx`).
*   For `jenis === "misa"`, `/event/:eventId` links to `/liturgi/:eventId`.

### Behavior, Invariants & Side Effects

*   **Ownership & Visibility:**
    *   Org events (`org_id != nil`): write/delete restricted strictly to active `org:admin` of `org_id` (no `tenant:paroki-admin` or `user:super-admin` bypass). `private` events are visible and `.ics`-exportable only to active members of `org_id`.
    *   Parish-wide events (`org_id == nil`): write/delete restricted to `tenant:paroki-admin` (or `liturgi:admin` when `jenis == "misa"`). Always `public`; RSVP open to all active parish `tenant_members`.
*   **Recurrence Expansion:**
    *   Max `52` occurrences (`MaxRecurrenceOccurrences = 52`), min `2` when `recurrence` is set; `interval` in `1..12`.
    *   Date stepping (`AddDate`) runs in parish local timezone (`tenants.timezone`) before converting to UTC, stored atomically with shared `series_id`.
    *   `PATCH` with `scope: "future"` shifts wall-clock time-of-day and duration across `start_at >= target.start_at` without overwriting calendar dates; `note` stays per-instance unless explicitly sent.
*   **RSVP Cutoff:** Closed (`409 EVENT_RSVP_CLOSED`) when `rsvp_enabled == false`, `status == "cancelled"`, or `now > effectiveDeadline` (`rsvp_deadline` if set, else `start_at + 30m`).
*   **Side Effects:**
    *   Org creation notifies active org members once per single/recurring series (`notifyEventCreated`); cancellation or `start_at` reschedule notifies RSVP (`going`/`maybe`) respondents.
    *   `StartReminderScheduler` (`cmd/domus/serve.go`) dispatches `h-24h` and `h-1h` reminders respecting Quiet Hours (`22:00-06:00` in `users.timezone`) and `user_notification_logs` deduplication.
    *   Non-deleted events block organization soft-delete (`409 ORG_IN_USE`).

### Errors & Edge Cases

*   `400 TENANT_REQUIRED` — missing active parish tenant.
*   `400 EVENT_INVALID_TIME_RANGE` — `end_at <= start_at` or `rsvp_deadline > end_at`.
*   `403 EVENT_FORBIDDEN` — unauthorized mutation, private event read/`.ics`, or RSVP by non-member.
*   `404 EVENT_NOT_FOUND` — missing or soft-deleted event in active parish.
*   `409 EVENT_RSVP_CLOSED` — RSVP mutation when disabled, cancelled, or past cutoff.
*   `422 EVENT_STORAGE_UNCONFIGURED` (`ErrStorageUnconfigured`) — S3 media upload attempted without configured S3 settings.
*   `422 VALIDATION_ERROR` — invalid recurrence bounds, `private` parish-wide event, non-`http(s)` URL, `> 10` attachments, `> 20 MiB` upload, or disallowed MIME type.

### Dependencies

*   `internal/tenant` (parish membership & `tenants.timezone`), `internal/org` (org membership/admin), `internal/ref` (`event_type` lookups), `internal/user` (`NotifyUser`/`NotifyUsers`), `internal/platform/s3x`.

## Alternatives Considered

### Alternative A: Virtual On-the-Fly `RRULE` Expansion

*   **Pros**: Fewer database rows for long-running recurring schedules.
*   **Cons**: Occurrences lack persistent UUIDs, breaking foreign references from `event_rsvps`, `liturgi_petugas`, `liturgi_lagu`, per-occurrence meeting notes, and deterministic reminder deduplication.
*   **Reason for Rejection**: Rejected by author: pre-materialized rows (`series_id`, capped at 52 occurrences) give every occurrence a real UUID for RSVPs, liturgy assignments, meeting notes, and reminders.

### Alternative B: Separate Table for Mass Schedules Outside `events`

*   **Pros**: Decouples liturgical schedule schema from general parish events.
*   **Cons**: Duplicates calendar search, timezone handling, RSVP tracking, and notification scheduling across two tables.
*   **Reason for Rejection**: Rejected by author: Mass schedules (`jenis = "misa"`, `org_id = NULL`) live in `events` so parish-wide calendar and RSVP share a single record with [Liturgi (`liturgi`)](./liturgi.md).

### Alternative C: Environment Variables for Event Bounds and Grace Periods

*   **Pros**: Allows per-deployment tuning without recompilation.
*   **Cons**: Adds configuration surface area for fixed product defaults.
*   **Reason for Rejection**: Rejected by author: defaults (`DefaultVisibility = "public"`, `RSVPGracePeriod = 30m`, `MaxRecurrenceOccurrences = 52`, `MaxEventAttachments = 10`, `MaxEventMediaBytes = 20 MiB`) are Go constants without extra env vars.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Strict tenant (`paroki_id`) and organization (`org_id`) isolation; `org:admin` write authority has no `tenant:paroki-admin` or `user:super-admin` bypass. Private org events block non-member reads and `.ics` downloads with `403 EVENT_FORBIDDEN`.
    *   Upload validation enforces `20 MiB` max file size, MIME whitelist, max `10` attachments, and `http(s)` URL schemes.
*   **Performance & Latency**:
    *   Composite indexes on `(paroki_id, start_at)`, `(paroki_id, org_id, start_at)`, `(paroki_id, jenis, start_at)`, `(paroki_id, series_id, start_at)`, and `(paroki_id, visibility, status, start_at)` support cursor-paginated calendar queries.
    *   Recurrence creation is bounded to `MaxRecurrenceOccurrences = 52` per transaction.
*   **Rollout & Rollback**:
    *   S3 client hot-reloads from `storage.s3.*` runtime settings; unconfigured S3 returns `422 EVENT_STORAGE_UNCONFIGURED` without affecting non-media event operations.

--------------------------------------------------------------------------------

### Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Tauri v2 & Native Push](tauri.md)
*   [Liturgi (`liturgi`)](./liturgi.md)
*   [Tenant (`tenant`)](./tenant.md)
*   [Organization (`org`)](./org.md)
*   [AI Agent (`agent`)](./agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/{event,event_rsvp}.go` (Implemented)

*   **Type / Scope**: Ent Go Schemas
*   **Proposed Changes**: Define `Event` (with `SoftDeleteMixin`, recurrence fields, `attachments` JSONB, and 6 indexes) and `EventRSVP` (hard-delete, unique `(event_id, user_id)`).

#### 2. `internal/event/{event.go,mcp.go}` (Implemented)

*   **Type / Scope**: Go Feature Facade & MCP Registration
*   **Proposed Changes**: Export types, permissions (`PermEvents`, `PermRSVPs`), `SetS3Client`, `RegisterSettings`, `RunReminderTick`, `StartReminderScheduler`, and 6 `event_*` MCP tools with parish timezone conversion.

#### 3. `internal/event/{handler/handler.go,service/}` (Implemented)

*   **Type / Scope**: Go HTTP Handlers & Business Service
*   **Proposed Changes**: Implement search, S3 upload, CRUD, `.ics` export, recurrence expansion (`scope: "single" | "future"`), RSVP upsert/delete/summary/search, cutoff checks, and reminder/notification dispatch.

#### 4. `ui/app/features/event/routes.ts` & Pages (Implemented)

*   **Type / Scope**: React TypeScript Frontend Feature
*   **Proposed Changes**: Implement Inductive UI routes `/event` (`EventsPage.tsx`), `/event/new` (`EventCreatePage.tsx`), and `/event/:eventId` (`EventDetailPage.tsx`, linking to `/liturgi/:eventId` for `jenis === "misa"`).

### Verification Plan

*   **Compilation/Build**: `go build ./...` and `cd ui && bun run typecheck`
*   **Unit Tests**: `go test ./internal/event/...` and `cd ui && bun run test`
*   **E2E/Integration**: Verify org vs. parish-wide RBAC, `public`/`private` visibility and `.ics` isolation, recurrence expansion and `scope: "future"` shifts, RSVP cutoff (`409 EVENT_RSVP_CLOSED`), `409 ORG_IN_USE` guard, and reminder Quiet Hours deduplication.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
