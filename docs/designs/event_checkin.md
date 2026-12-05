# Event Check-In & Public Guest Events (`event`)

*   **Author:** Anthonius
*   **Status:** Draft
*   **Date:** 2026-12-05

--------------------------------------------------------------------------------

## Overview

Event Check-In (`event_checkin`) extends [Event (`event`)](./event.md) with per-event capacity limits, unified QR attendance check-in, and unauthenticated public guest registration for open parish events such as seminars. Both internal parishioners (`going` RSVPs) and approved public guests share a single QR check-in flow. Events use a three-tier `scope` (`organisasi | paroki | terbuka`), can enable check-in, require manual admin approval, and enforce an optional `max_capacity`. At the venue, event staff (`panitia`) scan attendee QR tickets or register walk-ins, and attendees can self check-in using a printed, HMAC-signed venue QR poster.

## The Problem

Today, [Event (`event`)](./event.md) requires an authenticated user with an active `paroki` membership (`AuthenticateMiddleware` + `RequireAuth` + `requireTenantMiddleware`), and explicitly excludes `max_capacity`, `guests_count`, and QR check-in workflows. Parishes and organizations cannot open seminars or public workshops to non-parishioners without creating Domus accounts first, cannot gate attendance via manual registration approval, and have no way to track actual venue attendance, prevent duplicate entry, or export check-in records.

## Goals

*   Replace `events.visibility` (`public | private`) with `events.scope` (`organisasi | paroki | terbuka`) and add per-event check-in controls (`checkin_enabled`, `require_approval`, `max_capacity`).
*   Allow anonymous non-parishioners to view `scope = "terbuka"` event details and register via a shareable link (`/e/:shareToken`), deduplicated by normalized phone or email.
*   Provide an admin approval queue (`pending` -> `approved` | `rejected`) and auto-approval mode (`require_approval = false`) that activate the guest's QR ticket and dispatch the status/ticket URL via WhatsApp (`gowa`) and plain-text email (`mailx`).
*   Unify check-in across internal `going` RSVPs, approved public guests, and desk walk-ins via both staff (`panitia`) QR scanning and printable, HMAC-signed static venue QR self check-in.
*   Provide live attendance summary counts, cursor-paginated attendee/guest search (with PII redacted for non-admin scanners), and admin-only CSV export with spreadsheet formula-injection escaping.

## Non-Goals

*   Public guest registration on `scope = "organisasi"` or `scope = "paroki"` events (`organisasi` returns `404 EVENT_NOT_FOUND` on public routes; `paroki` returns `403 EVENT_PUBLIC_GUEST_DISABLED` on `/register`).
*   Backend PNG QR image generation or rich HTML/MIME email attachments (QR codes render client-side in React via `uqr`).
*   Per-event configurable check-in windows or manual open/close override switches (uses a fixed 2-hour pre-start window matching `event.md`'s `RSVPGracePeriod` pattern; documented as a `ponytail:` upgrade ceiling).
*   Paid ticketing, payment gateways, or assigned seat numbers.
*   Offline-first multi-device check-in sync (requires conflict resolution; deferred).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Public Guest Registration, Approval, and Ticket Delivery

*   **Given**: An event with `scope = "terbuka"`, `status = "scheduled"`, `end_at > now`, and an active share link `/e/:shareToken`.
*   **When**: An unauthenticated non-parishioner submits their name, phone, and optional email on `/e/:shareToken`. If `require_approval = true`, an `org:admin` (for org events) or `tenant:paroki-admin` / `liturgi:admin` (for parish events, where `liturgi:admin` applies only when `jenis == "misa"` per [Liturgi (`liturgi`)](./liturgi.md)) approves the registration.
*   **Then**: On submit, the guest receives a status link (`/e/:shareToken/status/:statusToken`) and their `statusToken` and `ticketCode` are saved in `localStorage`. When `require_approval = false` (or upon manual approval), `event_guests.status` becomes `approved` inside a transactional `max_capacity` lock, and Domus dispatches the status/ticket URL via `gowa` and `mailx`, where the guest's QR ticket renders in-browser.

### CUJ 2: Staff (`panitia`) QR Scan and Desk Walk-In Check-In

*   **Given**: `checkin_enabled = true`, `status = "scheduled"`, and the check-in window is open (`now >= start_at - 2h` and `now <= end_at`).
*   **When**: An authorized scanner (`org:admin` or active `org:member` for org events; `tenant:paroki-admin` or `liturgi:admin` when `jenis == "misa"` for parish events) scans an internal `going` user's in-app QR or an approved guest's QR on `/event/:eventId/checkin`, or an admin registers a walk-in at the desk.
*   **Then**: `event_checkins` records one attendance row per attendee (idempotent on re-scan, returning `alreadyCheckedIn: true` with original `checkedInAt`), updates live attendance counts, and enforces `max_capacity` for walk-ins.

### CUJ 3: Attendee Self Check-In via Printed Venue QR

*   **Given**: Event staff (`panitia`) print the signed venue QR poster from `/event/:eventId/checkin/poster` and place it at the entrance.
*   **When**: An approved public guest or internal `going` user scans the printed venue QR with their phone camera during the open check-in window.
*   **Then**: The SPA opens `/e/:shareToken/checkin?v=<sig>`. Logged-in `going` users (verified as active members of `event.ParokiID`) check in with one tap via session auth. Public guests see their saved guest name from `localStorage` with a confirmation tap (plus a switch option for shared devices) or enter their 6-character `ticketCode`.

## Technical Plan (Architecture)

### High-Level Architecture

```text
Authenticated SPA (/event/:eventId, /checkin, /poster)     Public SPA (/e/:shareToken, /status/:tok, /checkin)
  │  HTTP JSON / CSV (Auth + requireTenantMiddleware)        │  HTTP JSON (f.users.AuthenticateMiddleware, No Tenant Header)
  ▼                                                          ▼
internal/event/handler/handler.go (/api/events)            internal/event/handler/public_handler.go (/api/public/events)
  └──────────────────────────────┬───────────────────────────┘
                                 ▼
                      internal/event/service/
                        ├── ent/schema/event.go (scope, check-in toggles, share_token, venue_secret_version, max_capacity)
                        ├── ent/schema/event_guest.go (public & walk-in registrations, deterministic HMAC status tokens)
                        ├── ent/schema/event_checkin.go (unified attendance log for users & guests)
                        ├── internal/platform/crypt (Cipher.Sign/Verify HMAC-SHA256 for status & QR tokens)
                        ├── internal/platform/gowa (NormalizeJID for E.164 storage; SendMessage for WhatsApp dispatch)
                        └── internal/platform/mailx (plain-text SMTP status/ticket URL dispatch)
```

### Data Model & State

Entities below use Domus's standard `IDMixin` (UUID `id`) and `AuditMixin` (`created_at`, `updated_at`, `created_by`, `updated_by`, soft-delete `deleted_at`).

#### 1. `events` (`ent/schema/event.go` extensions)

*   `scope` (`enum`: `organisasi` | `paroki` | `terbuka`, default `paroki`; replaces `visibility` (`public | private`)):
    *   `organisasi`: requires `org_id != nil` (returns `422 VALIDATION_ERROR` if `org_id == nil`); visible and accessible only to members of `org_id`.
    *   `paroki`: parish-wide (`org_id == nil`) or org-hosted (`org_id != nil`) event visible to all authenticated `paroki` members; anonymous guest registration is disabled.
    *   `terbuka`: parish-wide or org-hosted event visible to all authenticated `paroki` members and open to unauthenticated public guests via `/e/:shareToken`.
*   `checkin_enabled` (`bool`, default `false`).
*   `require_approval` (`bool`, default `true`).
*   `max_capacity` (`*int`, nullable; validated `>= 1` when set; enforced across `going` RSVPs + `approved` `event_guests`).
*   `share_token` (`*string`, 22-char URL-safe random token; partial unique index on `share_token` where `deleted_at IS NULL`):
    *   Generated when `scope == "terbuka"` or (`scope == "paroki"` and `checkin_enabled = true`).
    *   Generated freshly per occurrence on recurring series creation and `ExtendEventSeries`, and backfilled on `UpdateEvent` when `share_token == nil` and the event becomes `terbuka` or `paroki` with check-in enabled.
    *   Retained once generated across `scope` and `checkin_enabled` toggles so accidental toggles do not permanently break printed posters or shared links; public routes enforce `404 EVENT_NOT_FOUND` whenever the event is ineligible.
*   `venue_secret_version` (`int`, default `1`; incremented to invalidate printed venue QR posters).

#### 2. `event_guests` (`ent/schema/event_guest.go` new)

Mixins: `IDMixin`, `AuditMixin`.

*   `paroki_id` (`uuid.UUID`, required)
*   `event_id` (`uuid.UUID`, required; cascade edge to `Event`)
*   `name` (`string`, required)
*   `phone` (`*string`, optional; empty string normalized to `NULL`; normalized to canonical E.164 `+628...` via `gowa.NormalizeJID` per `conventions.md` `G6`)
*   `email` (`*string`, optional; empty string normalized to `NULL`, lowercased and trimmed)
*   `status` (`enum`: `pending` | `approved` | `rejected`, default `pending`)
*   `source` (`enum`: `public` | `walk_in`)
*   `ticket_code` (`string`, 6-char unambiguous uppercase alphanumeric code, unique per event)
*   `approved_by` (`*uuid.UUID`, nullable)
*   `approved_at` (`*time.Time`, nullable)
*   `last_notified_at` (`*time.Time`, nullable; enforces 5-minute re-dispatch cooldown)
*   `rejection_reason` (`*string`, nullable; cleared to `nil` if re-approved)
*   **Indexes**: `(paroki_id, event_id)`; partial unique `(event_id, phone)` where `phone IS NOT NULL`; partial unique `(event_id, email)` where `email IS NOT NULL`; `(event_id, status, created_at, id)`; unique `(event_id, ticket_code)`.

#### 3. `event_checkins` (`ent/schema/event_checkin.go` new)

Mixins: `IDMixin`, `AuditMixin`.

*   `paroki_id` (`uuid.UUID`, required)
*   `event_id` (`uuid.UUID`, required; cascade edge to `Event`)
*   `user_id` (`*uuid.UUID`, nullable)
*   `guest_id` (`*uuid.UUID`, nullable)
*   `method` (`enum`: `panitia_scan` | `self_venue_qr` | `desk_walk_in`; stored for audit and CSV export)
*   `checked_in_by` (`*uuid.UUID`, nullable; `nil` for `self_venue_qr`)
*   `checked_in_at` (`time.Time`, UTC)
*   **Indexes & Invariants**: `(paroki_id, event_id)`; partial unique `(event_id, user_id)` where `user_id IS NOT NULL`; partial unique `(event_id, guest_id)` where `guest_id IS NOT NULL`; `(event_id, checked_in_at, id)`. Exactly one of `user_id` or `guest_id` must be non-nil, enforced in Go repository/Ent hook writes (`ponytail:` add PostgreSQL `CHECK` constraint in manual release SQL migration since Ent `Schema.Create` skips arbitrary `CHECK` constraints).

### Event Contract Alignment (`visibility` -> `scope`)

Replacing `events.visibility` (`public | private`) with `events.scope` (`organisasi | paroki | terbuka`) updates existing `event` consumers:

*   `Config.DefaultVisibility` (`"public"`) becomes `Config.DefaultScope` (`"paroki"`).
*   `EventSearchFilter.visibility` becomes `EventSearchFilter.scope` (`organisasi | paroki | terbuka`).
*   Place privacy guards (`HasPublicEventUsingPlace` and `PRIVATE_PLACE_ON_PUBLIC_EVENT`) treat `scope != "organisasi"` (`paroki` and `terbuka`) as public and emit validation field `"scope"`.
*   `isSetlistOnlyUpdate` rejects mutations to `scope`, `checkin_enabled`, `require_approval`, `max_capacity`, and `clear_max_capacity` so music leaders cannot alter event scope or check-in settings.
*   MCP tools (`event_list`, `event_create`, `event_update`, `MCPEvent`) replace `visibility` with `scope`.
*   Cross-feature caller `internal/liturgi/service/service.go` (`CreateJadwal`) sets `Scope: "paroki"`.
*   Recurring mutation `applyTo` (`single | future`) is already implemented on the backend; only the frontend type alias `EventScope` in `ui/app/features/event/model.ts` is renamed to `EventApplyTo`.

### Security, Capacity & Delivery Rules

*   **Shared Capacity & Attendance Lock**:
    *   All capacity-consuming and attendance state transitions run inside `WithTx` under one uniform per-event PostgreSQL advisory lock (`pg_advisory_xact_lock` with a dedicated capacity lock namespace distinct from the recurring-series lock).
    *   Locked operations: `UpsertRSVP`, `DeleteRSVP`, `RegisterGuest`, `ApproveGuest`, `RejectGuest`, `WalkInCheckin`, `ScanCheckin`, and `SelfCheckin`.
    *   Committed count is `goingRSVPs + approvedGuests` (counting `event_guests` with `status = 'approved'` across both `public` and `walk_in`). Exceeding `max_capacity` returns `409 EVENT_CAPACITY_FULL`.
    *   Updating `note` on an existing `going` RSVP is allowed even when full. Changing a checked-in user's RSVP away from `going` or deleting it returns `409 EVENT_ALREADY_CHECKED_IN`.
    *   `ApproveGuest` on an already-`approved` guest is idempotent (`200`). Re-approving a `rejected` guest clears `rejection_reason` to `nil`.
    *   Lowering `max_capacity` via `UpdateEvent` is allowed without evicting existing attendees; it blocks only new commitments.
*   **Duplicate Public Registration & Walk-In Matching**:
    *   On `POST /api/public/events/:shareToken/register`, match existing guests by normalized `phone` first, then `email`. If `phone` and `email` match two different existing rows, return `409 EVENT_GUEST_CONFLICT` (or fall back to the `phone` match when both belong to the same guest).
    *   On duplicate match (including `ent.IsConstraintError` race recovery), omit `statusToken`, `ticketCode`, and `qrPayload` from the response to prevent ticket hijacking. Return `200` `PublicRegisterResponse { alreadyRegistered: true, status }` and, if `status` is `pending` or `approved` and `last_notified_at` is `nil` or older than 5 minutes, re-dispatch the status URL to the originally registered WhatsApp/email.
    *   On `POST /api/events/:id/guests/walk-in`, require an open check-in window (`409 EVENT_CHECKIN_CLOSED`). Match existing guest by `phone` first, then `email`: if `rejected`, return `403 EVENT_GUEST_REJECTED`; if `pending`, approve inside the lock and check in (`201`, `alreadyCheckedIn: false`); if `approved`, check in idempotently (`200`, `alreadyCheckedIn: true` if already checked in). Contact-less walk-ins (both `phone` and `email` omitted) always create a new guest row (`ponytail:` accepted double-submit trade-off for anonymous desk entries).
    *   `RejectGuest` (`POST /api/events/:id/guests/:guestId/reject`) returns `409 EVENT_ALREADY_CHECKED_IN` if an `event_checkins` row exists for `guest_id`.
*   **Token & HMAC Format**:
    *   All check-in and status signatures use a domain-separated HMAC-SHA256 helper (`Sign(domain, msg)` / `Verify(domain, msg, sig)`) on `internal/platform/crypt.Cipher`, using its HKDF-derived HMAC subkey from `APP_SECRET` (`conventions.md` `G10`), encoded with `base64.RawURLEncoding`. Raw `APP_SECRET` is never passed into `internal/event`.
    *   `app.ValidateStartupEnv` enforces `APP_SECRET >= 32` bytes at boot; `cmd/domus/serve.go` wires `crypt.Cipher` into `event.New(...)` via `WithCrypt`, and check-in/guest service methods fail closed if `cipher == nil`.
    *   Deterministic token and QR payload formats:
        *   Guest status token: `<guest_id>.<sig>` where `sig = Sign("event:status:v1", event_id + ":" + guest_id)` (binds `event_id`, provides O(1) PK lookup, and eliminates stored token hash/ciphertext columns).
        *   User QR payload: `u:<event_id>:<user_id>:<sig>` where `sig = Sign("event:qr:v1", "u:" + event_id + ":" + user_id)`.
        *   Guest QR payload: `g:<event_id>:<guest_id>:<sig>` where `sig = Sign("event:qr:v1", "g:" + event_id + ":" + guest_id)`.
        *   Printed venue QR URL: `<APP_PUBLIC_URL>/e/:shareToken/checkin?v=<sig>` where `sig = Sign("event:venue:v1", event_id + ":" + itoa(venue_secret_version))`.
*   **RBAC & PII Redaction**:
    *   `RegisterPermissions` keeps `PermEvents` and `PermRSVPs`; check-in authorization is enforced in service methods matching `event.md` boundaries:
        *   When `org_id != nil`: `org:admin` of `org_id` (`canManage`) can manage settings, approve/reject guests, rotate venue QR, register walk-ins, scan, view full PII, and export CSV. Active `org:member` of `org_id` (`canScanCheckin`) can scan QR codes and view live attendance/names, but `phone` and `email` are redacted (`nil`) on `guests/search` and `checkins/search`, and approve/reject/walk-in/CSV export return `403 EVENT_FORBIDDEN`.
        *   When `org_id == nil`: `tenant:paroki-admin` (and `liturgi:admin` when `jenis == "misa"`) has full check-in management and CSV export access; `tenant:paroki-admin` does **not** bypass `org:admin` on org-owned events (`conventions.md` `G8`).
*   **Active RSVP Verification**: Both `POST /api/events/:id/checkins/scan` (for user QR or `userId`) and `POST /api/public/events/:shareToken/self-checkin` (for logged-in `going` users) re-verify `event_rsvps.status == "going"` at check-in time, returning `409 EVENT_RSVP_NOT_GOING` if absent or changed.
*   **Check-In Window & Registration Guards**:
    *   Check-in window is open when `checkin_enabled == true && status == "scheduled"` and `now >= start_at - CheckinOpenBefore` (`2h`) and `now <= end_at` (`ponytail:` fixed constant matching `RSVPGracePeriod`; add per-event window/override columns only if parishes request custom doors-open times).
    *   `RegisterGuest` and `ApproveGuest` reject `status == "cancelled"` or `now > end_at` with `409 EVENT_REGISTRATION_CLOSED`.
*   **Recurring Series**:
    *   `applyTo: "future"` updates propagate `scope`, `checkin_enabled`, `require_approval`, and `max_capacity` (including `clearMaxCapacity: true`) without touching `venue_secret_version`, `event_guests`, or `event_checkins`. Existing `share_token` values are preserved; `share_token == nil` is backfilled per occurrence when `scope == "terbuka" || (scope == "paroki" && checkin_enabled)`.
    *   `ExtendEventSeries` clones `scope`, `checkin_enabled`, `require_approval`, and `max_capacity` from the series template and generates a fresh `share_token` per appended occurrence when eligible.
*   **Notification Dispatch**:
    *   Configured via `APP_PUBLIC_URL` (`cfg.PublicURL`, injected via `event.WithPublicURL`).
    *   On approval (manual or `require_approval = false`) or duplicate re-dispatch, dispatch the `<APP_PUBLIC_URL>/e/:shareToken/status/:statusToken` URL asynchronously in a goroutine using `context.WithoutCancel(ctx)` with a 10-second timeout, tracked by the app shutdown `WaitGroup`, logging errors via `slog.WarnContext` without rolling back DB state.
    *   If `APP_PUBLIC_URL` is empty or neither `gowa` nor `mailx` is configured, log a warning and skip dispatch without updating `last_notified_at`. Only update `last_notified_at` when at least one channel is configured and dispatched.
*   **Rate Limiting & CSV Escaping**:
    *   `POST /api/public/events/:shareToken/register` uses Fiber `limiter` (`60 requests/minute per IP`) with a custom `LimitReached` handler returning `httpx.RateLimited("RATE_LIMITED", ...)` JSON envelope (`ponytail:` generous per-IP headroom avoids venue Wi-Fi lockouts; switch to Redis-backed limiter if scaling past 1 replica).
    *   `GET /:shareToken`, `GET /status/:statusToken`, and `POST /self-checkin` do not mount bespoke in-memory limiters (relying on ingress limits, high-entropy HMAC tokens, and active session/ticket validation so venue Wi-Fi bursts are never locked out).
    *   CSV export streams rows via `c.Context().SetBodyStreamWriter` and prefixes cells starting with `=`, `+`, `-`, `@`, `\t`, or `\r` with `'`.

### HTTP Endpoints & DTO Contracts

#### Event DTO Extensions (`internal/event/domain/dto.go`)

*   `CreateEventRequest` / `UpdateEventRequest`: replace `Visibility` with `Scope *string` (`organisasi | paroki | terbuka`); add `CheckinEnabled *bool`, `RequireApproval *bool`, `MaxCapacity *int` (`>= 1`), `ClearMaxCapacity *bool` (update only). (`UpdateEventRequest.ApplyTo` already exists.)
*   `EventResponse`: replace `Visibility` with `Scope string`; add `CheckinEnabled bool`, `RequireApproval bool`, `MaxCapacity *int`, `ShareToken *string` (populated when `scope == "terbuka" || (scope == "paroki" && checkin_enabled)`), `CanScanCheckin bool`, `CommittedCount int`, `CheckedInCount int`. Both `GetEvent` and `SearchEvents` populate `CommittedCount` and `CheckedInCount` (`SearchEvents` batches counts via `GROUP BY event_id`).

#### Check-In & Guest DTOs (`internal/event/domain/dto.go`)

*   **Authenticated DTOs**:
    *   `EventTicketResponse`: `{ qrPayload: string, status: "not_checked_in"|"checked_in", checkedInAt?: *time.Time }`
    *   `GuestSearchFilter`: `{ status?: "pending"|"approved"|"rejected" }`
    *   `GuestSearchRequest`: `{ q?: string, filter?: GuestSearchFilter, cursor?: string, limit?: int }`
    *   `EventGuestResponse`: `{ id: uuid.UUID, eventId: uuid.UUID, name: string, phone?: *string, email?: *string, status: string, source: string, ticketCode: string, approvedAt?: *time.Time, rejectionReason?: *string, checkedInAt?: *time.Time, createdAt: time.Time }` (`phone`/`email` omitted when `!canManage`)
    *   `RejectGuestRequest`: `{ reason?: string }`
    *   `WalkInCheckinRequest`: `{ name: string, phone?: *string, email?: *string }`
    *   `WalkInCheckinResponse`: `{ guest: EventGuestResponse, checkin: EventCheckinResponse, alreadyCheckedIn: bool }`
    *   `ScanCheckinRequest`: `{ qrPayload?: string, ticketCode?: string, userId?: *uuid.UUID, guestId?: *uuid.UUID }`
    *   `ScanCheckinResponse`: `{ checkin: EventCheckinResponse, alreadyCheckedIn: bool }`
    *   `CheckinSummaryResponse`: `{ totalCommitted: int, totalCheckedIn: int, maxCapacity?: *int, remainingSlots?: *int, pendingGuests: int }`
    *   `CheckinSearchRequest`: `{ q?: string, cursor?: string, limit?: int }`
    *   `EventCheckinResponse`: `{ id: uuid.UUID, eventId: uuid.UUID, attendeeType: "user"|"guest", userId?: *uuid.UUID, guestId?: *uuid.UUID, name: string, phone?: *string, email?: *string, source?: *string, method: string, ticketCode?: *string, checkedInBy?: *uuid.UUID, checkedInAt: time.Time }` (`phone`/`email` omitted when `!canManage`)
    *   `VenueQRResponse`: `{ checkinUrl: string, venueSecretVersion: int }`
*   **Public DTOs**:
    *   `PublicEventResponse`: `{ id, title, description, location, locationUrl, coverUrl, startAt, endAt, timezone, scope, status, requireApproval, checkinEnabled, checkinOpen, maxCapacity, remainingSlots }` (`remainingSlots` is `nil` if `maxCapacity == nil`, else `max(0, maxCapacity - committed)`; omits `note`, org members, and internal attachments)
    *   `PublicRegisterRequest`: `{ name: string, phone: string, email?: *string }`
    *   `PublicRegisterResponse`: `{ alreadyRegistered: bool, status: "pending"|"approved"|"rejected", statusToken?: *string, ticketCode?: *string, qrPayload?: *string }` (`statusToken` and `ticketCode` populated on `201`, omitted on `200`; `qrPayload` populated on `201` only when `status == "approved"`)
    *   `PublicGuestStatusResponse`: `{ name: string, status: string, ticketCode: string, qrPayload?: *string, checkedInAt?: *time.Time }` (`qrPayload` populated only when `status == "approved"`)
    *   `PublicSelfCheckinRequest`: `{ v: string, statusToken?: string, ticketCode?: string }`
    *   `PublicSelfCheckinResponse`: `{ attendeeName: string, checkedInAt: time.Time, alreadyCheckedIn: bool }`

#### Authenticated Endpoints (`/api/events/:id/...`, `AuthenticateMiddleware` + `RequireAuth` + `requireTenantMiddleware`)

*   `GET /api/events/:id/ticket` -> `200 { data: EventTicketResponse }` (returns `409 EVENT_CHECKIN_CLOSED` if `checkin_enabled == false` or `status == "cancelled"`, or `409 EVENT_RSVP_NOT_GOING` if caller lacks an active `going` RSVP).
*   `POST /api/events/:id/guests/search` -> `GuestSearchRequest` -> `200` `httpx.List` (`[]EventGuestResponse` + `httpx.Meta`, sorted `(created_at DESC, id DESC)`; searches `name`, `ticket_code`, plus `phone`/`email` when `canManage`).
*   `POST /api/events/:id/guests/:guestId/approve` -> `200 { data: EventGuestResponse }` (returns `409 EVENT_CAPACITY_FULL` if full; idempotent if already `approved`; clears `rejection_reason` if previously `rejected`).
*   `POST /api/events/:id/guests/:guestId/reject` -> `RejectGuestRequest` -> `200 { data: EventGuestResponse }` (returns `409 EVENT_ALREADY_CHECKED_IN` if already checked in).
*   `POST /api/events/:id/guests/walk-in` -> `WalkInCheckinRequest` -> `201` or `200 { data: WalkInCheckinResponse }`.
*   `POST /api/events/:id/checkins/scan` -> `ScanCheckinRequest` (precedence: `qrPayload` -> `ticketCode` -> `userId`/`guestId`; at least one required) -> `200 { data: ScanCheckinResponse }`.
*   `GET /api/events/:id/checkins/summary` -> `200 { data: CheckinSummaryResponse }`.
*   `POST /api/events/:id/checkins/search` -> `CheckinSearchRequest` -> `200` `httpx.List` (`[]EventCheckinResponse` + `httpx.Meta`, sorted `(checked_in_at DESC, id DESC)` via SQL `LEFT JOIN users` and `LEFT JOIN event_guests`, excluding PII columns from `q` when `!canManage`).
*   `GET /api/events/:id/checkins/export.csv` -> admin-only (`canManage`) streamed `text/csv; charset=utf-8`, `Content-Disposition: attachment; filename="event-<id>-checkins.csv"`. Columns: `Type,Name,Phone,Email,Source,Method,TicketCode,CheckedInAt` (timestamps in `tenants.timezone` RFC3339).
*   `GET /api/events/:id/venue-qr` (`canManage` or `canScanCheckin`) -> `200 { data: VenueQRResponse }` (returns `409 EVENT_CHECKIN_CLOSED` if `checkin_enabled == false` or `status == "cancelled"`, `422 EVENT_VENUE_QR_PRIVATE` if `scope == "organisasi"`).
*   `POST /api/events/:id/venue-qr/rotate` (`canManage` only) -> `200 { data: VenueQRResponse }` (same `409`/`422` guards as `GET /venue-qr`).

#### Public Endpoints (`/api/public/events/:shareToken/...`, `f.users.AuthenticateMiddleware()` only — No `RequireAuth`, No `requireTenantMiddleware`)

Public routes reuse `f.users.AuthenticateMiddleware()` directly (which falls back to anonymous on missing/invalid/expired sessions; disabled users still receive `403 USER_DISABLED`). All public routes verify the owning `paroki` tenant is `active` (not suspended or soft-deleted) and return `404 EVENT_NOT_FOUND` if the tenant is inactive, or if the event is missing, soft-deleted, `scope == "organisasi"`, or `(scope == "paroki" && !checkin_enabled)`.

Why `scope == "paroki" && checkin_enabled == true` allows unauthenticated `GET /api/public/events/:shareToken`: when an attendee scans a printed venue QR poster (`/e/:shareToken/checkin?v=<sig>`) before logging in, the SPA needs the event title, schedule, and check-in status to render the landing page and prompt parishioners to sign in. On `/e/:shareToken`, `paroki` events hide the guest registration form and show a "Parishioners only — sign in to RSVP" prompt.

*   `GET /api/public/events/:shareToken` -> `200 { data: PublicEventResponse }`.
*   `POST /api/public/events/:shareToken/register` -> `PublicRegisterRequest` (invalid E.164 phone returns `422 VALIDATION_ERROR`) -> `201` or `200 { data: PublicRegisterResponse }`. Rejects with `403 EVENT_PUBLIC_GUEST_DISABLED` when `scope != "terbuka"`.
*   `GET /api/public/events/:shareToken/status/:statusToken` -> `200 { data: PublicGuestStatusResponse }` (verifies HMAC signature bound to `event.ID` and looks up `event_guests` by `(id, event_id)`).
*   `POST /api/public/events/:shareToken/self-checkin` -> `PublicSelfCheckinRequest` -> `200 { data: PublicSelfCheckinResponse }`:
    *   Verifies `v` HMAC against `(event.ID, event.VenueSecretVersion)` and open check-in window.
    *   If `authx.Principal` is present and neither `statusToken` nor `ticketCode` is provided: verifies active parish membership (`403 EVENT_FORBIDDEN` if not a member) and active `going` RSVP (`409 EVENT_RSVP_NOT_GOING` if absent/not `going`).
    *   If `authx.Principal` is absent and both `statusToken` and `ticketCode` are omitted: returns `422 VALIDATION_ERROR`.
    *   Otherwise verifies `statusToken` (HMAC-bound to `event.ID`) or `ticketCode` for an `approved` guest (`409 EVENT_GUEST_NOT_APPROVED` if `pending`, `403 EVENT_GUEST_REJECTED` if `rejected`).

### Errors & Edge Cases

| Code | `errx.Kind` | HTTP | Trigger |
| :--- | :--- | :--- | :--- |
| `EVENT_CAPACITY_FULL` | `errx.KindConflict` | `409` | `going` RSVP, `ApproveGuest`, `RegisterGuest` (`require_approval=false`), or walk-in reaches `max_capacity` |
| `EVENT_CHECKIN_CLOSED` | `errx.KindConflict` | `409` | `GET /ticket` or `venue-qr` when `checkin_enabled=false` or `status=cancelled`; or scan, walk-in, or self check-in when `checkin_enabled=false`, `status=cancelled`, or outside check-in window |
| `EVENT_REGISTRATION_CLOSED` | `errx.KindConflict` | `409` | `RegisterGuest` or `ApproveGuest` attempted when `status=cancelled` or `now > end_at` |
| `EVENT_RSVP_NOT_GOING` | `errx.KindConflict` | `409` | `GET /ticket`, user QR scan, or authenticated `self-checkin` when caller/user does not hold an active `going` RSVP |
| `EVENT_ALREADY_CHECKED_IN` | `errx.KindConflict` | `409` | `RejectGuest`, `DeleteRSVP`, or `UpsertRSVP` (away from `going`) attempted for an attendee who already has an `event_checkins` row |
| `EVENT_GUEST_NOT_FOUND` | `errx.KindNotFound` | `404` | Invalid `guestId`, `statusToken`, or `ticketCode` |
| `EVENT_GUEST_NOT_APPROVED` | `errx.KindConflict` | `409` | Scan or self check-in attempted for a `pending` guest |
| `EVENT_GUEST_REJECTED` | `errx.KindForbidden` | `403` | Scan, walk-in, or self check-in attempted for a `rejected` guest |
| `EVENT_GUEST_CONFLICT` | `errx.KindConflict` | `409` | `phone` and `email` in the same request match two different existing guests |
| `EVENT_INVALID_TICKET` | `errx.KindValidation` | `422` | Invalid/tampered `qrPayload`, `statusToken`, or venue `v` HMAC signature, or mismatched `event_id` |
| `EVENT_PUBLIC_GUEST_DISABLED` | `errx.KindForbidden` | `403` | Public registration attempted when `scope != "terbuka"` |
| `EVENT_VENUE_QR_PRIVATE` | `errx.KindValidation` | `422` | `GET /venue-qr` or `POST /venue-qr/rotate` called on `scope = "organisasi"` event |

### Dependencies

*   `internal/platform/crypt` (new `Cipher.Sign` / `Cipher.Verify` HMAC-SHA256 helper reusing the existing HKDF blind-index/signing subkey)
*   `internal/platform/gowa` (`NormalizeJID` for E.164 phone storage; `SendMessage` for WhatsApp ticket links)
*   `internal/platform/mailx` (`Mailer.Send` for plain-text email ticket links)
*   [Organization (`org`)](./org.md), [Tenant (`tenant`)](./tenant.md), and [Liturgi (`liturgi`)](./liturgi.md) (membership/admin checks, active-tenant check, `tenants.timezone`, `CreateJadwal` scope alignment)
*   `ui/package.json`: `uqr` (existing QR SVG renderer) + lightweight pure-JS `jsqr` fallback when browser `BarcodeDetector` is unavailable (so iOS Safari, Tauri iOS WKWebView, and Firefox camera scanning work alongside manual `ticketCode` / USB-scanner input).

### Frontend Routes

*   `ui/app/features/event/routes.ts` (inside `RequireAuth` + `AppShell`): `/event/:eventId/checkin` (dedicated tabs: `Scan`, `Tamu`, `Walk-In`, `Kehadiran`), `/event/:eventId/checkin/poster` (printable venue QR), and "My Ticket QR" card on `EventDetailPage.tsx` (`/event/:eventId`).
*   `ui/app/routes.ts` (outside `RequireAuth`): `/e/:shareToken`, `/e/:shareToken/status/:statusToken`, `/e/:shareToken/checkin`.

## Alternatives Considered

### Alternative A: Rotating TOTP Venue QR Code

*   **Pros**: Prevents someone from photographing an entrance QR and sharing it remotely.
*   **Cons**: Requires a powered live screen at every seminar entrance and breaks printed standee/poster workflows.
*   **Reason for Rejection**: Seminar venue QR codes are printed on physical posters and standees. Mitigated instead via HMAC-signed URLs bound to `venue_secret_version` (rotatable if leaked) and check-in window enforcement.

### Alternative B: Overloading `event_rsvps` with Nullable `user_id`

*   **Pros**: Avoids adding a new `event_guests` table.
*   **Cons**: Breaks `ent/schema/event_rsvp.go` non-null `user_id` and `(event_id, user_id)` unique index invariants, complicates authenticated RSVP queries, and mixes approval state with RSVP `going | maybe | not_going`.
*   **Reason for Rejection**: Keeping `event_rsvps` strictly for authenticated users and isolating anonymous/walk-in guests in `event_guests` preserves existing RSVP invariants.

### Alternative C: Public-Only Check-In Flow (Internal Events Stay RSVP-Only)

*   **Pros**: Smaller initial scope; no in-app "My Ticket QR" needed for parishioners.
*   **Cons**: Parishes cannot track actual attendance for internal parish/org events, and event staff (`panitia`) must manage two separate attendance workflows.
*   **Reason for Rejection**: Internal `going` RSVPs and public guests share a unified check-in flow and attendance report.

### Alternative D: Backend-Generated QR PNG Attachments via Email and WhatsApp

*   **Pros**: Attendees see a QR image directly in email/WhatsApp without opening a link.
*   **Cons**: `internal/platform/mailx` supports plain-text SMTP only, and `go.mod` has no QR image library.
*   **Reason for Rejection**: Deferred (`ponytail:`): sending a plain-text status/ticket URL via `gowa` and `mailx` and rendering QR codes client-side in React avoids new Go dependencies and MIME attachment plumbing.

## Non-Functional Requirements

*   **Security & Privacy**: Public endpoints verify an active `paroki` tenant and never expose internal `note`, org member lists, or private attachments. Guest status tokens, attendee QR payloads, and venue QR links are HMAC-SHA256 signed using an HKDF-derived subkey from `APP_SECRET` inside `internal/platform/crypt`. CSV exports stream rows, escape formula-injection prefixes (`=`, `+`, `-`, `@`, `\t`, `\r`), and are restricted to `org:admin` (`org_id != nil`) and `tenant:paroki-admin` / `liturgi:admin` (`org_id == nil`). `phone` and `email` are redacted on `guests/search` and `checkins/search` for `!canManage`.
*   **Concurrency & Integrity**: Capacity and attendance transitions run inside `WithTx` under a uniform per-event `pg_advisory_xact_lock`. Check-in writes are idempotent via partial unique indexes on `(event_id, user_id)` and `(event_id, guest_id)`.
*   **Rollout & Migration**:
    *   Replacing `events.visibility` (`public | private`) with `events.scope` (`organisasi | paroki | terbuka`, default `paroki`) is a **breaking schema change** requiring a mandatory data backfill before dropping `visibility`: `UPDATE events SET scope = CASE WHEN visibility = 'private' THEN 'organisasi' ELSE 'paroki' END`.
    *   Because Atlas `local`/`ci` skips `drop_column` and `drop_index` (`EGM.md`), the human-authored release SQL migration in `migrations/` must explicitly add `scope`, backfill existing rows, replace index `(paroki_id, visibility, status, start_at)` with `(paroki_id, scope, status, start_at)`, and drop `visibility`.
    *   All check-in columns (`checkin_enabled`, `require_approval`, `venue_secret_version`) have defaults (`false`, `true`, `1`) or are nullable (`max_capacity`, `share_token`), requiring no additional backfill.

## Risks & Mitigations

*   **Static Printed Venue QR Sharing**: Anyone at the venue can photograph the entrance QR and send it to a remote friend. *Mitigation*: Require a valid `going` session (with active `tenant_members` check), `statusToken`, or `ticketCode` on `self-checkin`, enforce the check-in time window, and allow admins to rotate `venue_secret_version` to invalidate leaked posters.
*   **Unconfigured `gowa` or `mailx` / Empty `APP_PUBLIC_URL`**: A parish may not have WhatsApp, SMTP, or `APP_PUBLIC_URL` configured, or a guest may omit email. *Mitigation*: Skip dispatch with a warning log when `APP_PUBLIC_URL` is empty or no channel is configured, dispatch asynchronously with a 10-second timeout without rolling back DB approval, and always provide the status link on registration and in `localStorage`.
*   **In-Memory Rate Limiter Behind Ingress / Multi-Replica**: Single-replica deployments rely on trusted proxy headers (`c.IP()`), generous `60 req/min` headroom on `POST /register`, and DB partial unique indexes to block duplicate registrations; switch to a Redis-backed Fiber limiter when scaling past 1 replica (`ponytail:`).
*   **Capacity Exhaustion on Auto-Approved Public Events**: Setting `require_approval = false` alongside `max_capacity` lets automated submissions with synthetic E.164 phone numbers consume slots. *Mitigation*: Keep `require_approval = true` (the default) whenever `max_capacity` is configured on public events so only admin-approved guests consume slots.

## Additional Resources

*   [Root Blueprint](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [API Response Standard](./api.md)
*   [Event (`event`)](./event.md)
*   [Event Recurrence (`event_recurrence`)](./event_recurrence.md)
*   [Liturgi (`liturgi`)](./liturgi.md)
*   [Organization (`org`)](./org.md)
*   [Tenant (`tenant`)](./tenant.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Phase 1: Schema & Ent Client

#### 1. `ent/schema/event.go` (Modify)

*   **Type / Scope**: Entgo Schema
*   **Proposed Changes**:
    *   Replace `visibility` (`public | private`) with `scope` (`organisasi | paroki | terbuka`, default `paroki`) and update composite index `(paroki_id, visibility, status, start_at)` to `(paroki_id, scope, status, start_at)`.
    *   Add `checkin_enabled` (`bool`, default `false`), `require_approval` (`bool`, default `true`), `max_capacity` (`int`, optional/nillable), `share_token` (`string`, optional/nillable, partial unique index where `deleted_at IS NULL`), and `venue_secret_version` (`int`, default `1`).
    *   Add cascade edges: `edge.To("guests", EventGuest.Type).Annotations(entsql.OnDelete(entsql.Cascade))` and `edge.To("checkins", EventCheckin.Type).Annotations(entsql.OnDelete(entsql.Cascade))`.

#### 2. `ent/schema/event_guest.go` (Create)

*   **Type / Scope**: Entgo Schema
*   **Proposed Changes**:
    *   Define `EventGuest` with `entsql.Annotation{Table: "event_guests"}`, `IDMixin`, `AuditMixin`, and inverse edge `edge.From("event", Event.Type).Ref("guests").Field("event_id").Unique().Required()`.
    *   Add fields: `paroki_id`, `event_id`, `name`, `phone` (optional/nillable), `email` (optional/nillable), `status` (`pending | approved | rejected`, default `pending`), `source` (`public | walk_in`), `ticket_code`, `approved_by`, `approved_at`, `last_notified_at`, `rejection_reason`.
    *   Add indexes: `(paroki_id, event_id)`, partial unique `(event_id, phone)` where `phone IS NOT NULL`, partial unique `(event_id, email)` where `email IS NOT NULL`, `(event_id, status, created_at, id)`, and unique `(event_id, ticket_code)`.

#### 3. `ent/schema/event_checkin.go` (Create)

*   **Type / Scope**: Entgo Schema
*   **Proposed Changes**:
    *   Define `EventCheckin` with `entsql.Annotation{Table: "event_checkins"}`, `IDMixin`, `AuditMixin`, and inverse edge `edge.From("event", Event.Type).Ref("checkins").Field("event_id").Unique().Required()`.
    *   Add fields: `paroki_id`, `event_id`, `user_id` (optional/nillable), `guest_id` (optional/nillable), `method` (`panitia_scan | self_venue_qr | desk_walk_in`), `checked_in_by` (optional/nillable), `checked_in_at`.
    *   Add indexes: `(paroki_id, event_id)`, partial unique `(event_id, user_id)` where `user_id IS NOT NULL`, partial unique `(event_id, guest_id)` where `guest_id IS NOT NULL`, and `(event_id, checked_in_at, id)`.

#### 4. `ent/*` (Regenerate via `mise run ent`)

*   **Type / Scope**: Generated Ent Client
*   **Proposed Changes**: Regenerate Ent graph client, predicates, and schema hooks.

**Phase 1 Checkpoint**: `mise run ent` exits 0.

---

### Phase 2: Platform Crypt, Backend Feature, Wiring, MCP, Liturgi & Go Tests

#### 5. `internal/platform/crypt/crypt.go` & `internal/platform/crypt/crypt_test.go` (Modify)

*   **Type / Scope**: Platform Cryptography
*   **Proposed Changes**: Add domain-separated HMAC-SHA256 helpers `Sign(domain, msg string) string` (returns `base64.RawURLEncoding`) and `Verify(domain, msg, sig string) bool` (`hmac.Equal`) on `*Cipher` using its existing HKDF-derived `blindKey`, plus unit tests.

#### 6. `internal/event/config.go` (Modify)

*   **Type / Scope**: Feature Configuration
*   **Proposed Changes**: Replace `DefaultVisibility` (`"public"`) with `DefaultScope` (`"paroki"`).

#### 7. `internal/event/domain/dto.go` (Modify)

*   **Type / Scope**: Go Domain DTOs
*   **Proposed Changes**:
    *   Replace `Visibility` with `Scope` (`organisasi | paroki | terbuka`) on `CreateEventRequest`, `UpdateEventRequest`, `EventResponse`, and `EventSearchFilter`.
    *   Add `CheckinEnabled`, `RequireApproval`, `MaxCapacity`, `ClearMaxCapacity` (update only), `ShareToken`, `CanScanCheckin`, `CommittedCount`, and `CheckedInCount`.
    *   Add check-in and guest DTOs (`EventTicketResponse`, `GuestSearchFilter`, `GuestSearchRequest`, `EventGuestResponse`, `RejectGuestRequest`, `WalkInCheckinRequest`, `WalkInCheckinResponse`, `ScanCheckinRequest`, `ScanCheckinResponse`, `CheckinSummaryResponse`, `CheckinSearchRequest`, `EventCheckinResponse`, `VenueQRResponse`, `PublicEventResponse`, `PublicRegisterRequest`, `PublicRegisterResponse`, `PublicGuestStatusResponse`, `PublicSelfCheckinRequest`, `PublicSelfCheckinResponse`).

#### 8. `internal/event/domain/errors.go` (Modify)

*   **Type / Scope**: Go Domain Sentinel Errors
*   **Proposed Changes**: Add sentinel errors: `ErrCapacityFull`, `ErrCheckinClosed`, `ErrRegistrationClosed`, `ErrRSVPNotGoing`, `ErrAlreadyCheckedIn`, `ErrGuestNotFound`, `ErrGuestNotApproved`, `ErrGuestRejected`, `ErrGuestConflict`, `ErrInvalidTicket`, `ErrPublicGuestDisabled`, `ErrVenueQRPrivate`.

#### 9. `internal/event/repo/event.go` (Modify)

*   **Type / Scope**: Go Storage Repository
*   **Proposed Changes**:
    *   Update visibility filtering and `HasPublicEventUsingPlace` to use `event.ScopeIn(event.ScopeParoki, event.ScopeTerbuka)` (`scope != organisasi`).
    *   Add batched `GROUP BY event_id` committed and checked-in count queries for `SearchEvents`.
    *   Add `GetEventByShareToken` (joining/verifying active `tenants.status == "active"` and `deleted_at IS NULL`).

#### 10. `internal/event/repo/rsvp.go` (Modify)

*   **Type / Scope**: Go Storage Repository
*   **Proposed Changes**: Support transactional `UpsertRSVP` and `DeleteRSVP` within `WithTx` alongside check-in existence lookup for `EVENT_ALREADY_CHECKED_IN`.

#### 11. `internal/event/repo/checkin.go` (Create)

*   **Type / Scope**: Go Storage Repository
*   **Proposed Changes**:
    *   Implement `AcquireCapacityLock(ctx, tx, eventID)` using `pg_advisory_xact_lock` with `advisoryLockNamespaceCapacity = int32(2)`.
    *   Implement `EventGuest` CRUD, `CountCommitted` (`going` RSVPs + `approved` guests), `CountCheckins`, and `SearchGuests` (keyset `(created_at DESC, id DESC)`).
    *   Implement idempotent `CheckinUser` / `CheckinGuest` (enforcing XOR invariant in Go), `HasUserCheckin` / `HasGuestCheckin`, `GetCheckinSummary`, `SearchCheckins` (SQL `LEFT JOIN users` and `LEFT JOIN event_guests`, keyset `(checked_in_at DESC, id DESC)`, excluding PII columns from `q` when `!canManage`), and `StreamCheckinsForCSV`.

#### 12. `internal/event/service/service.go` (Modify)

*   **Type / Scope**: Go Service Struct & Dependencies
*   **Proposed Changes**: Replace `Config.DefaultVisibility` with `Config.DefaultScope`, add `CheckinOpenBefore = 2 * time.Hour`, and add fields/setters for `cipher *crypt.Cipher`, `gowa *gowa.Client`, `mailer *mailx.Mailer`, `publicURL string`, and `bgWG *sync.WaitGroup`.

#### 13. `internal/event/service/event.go` (Modify)

*   **Type / Scope**: Go Business Logic
*   **Proposed Changes**:
    *   Validate `org_id != nil` when `scope == "organisasi"`; update `validateEventPlace` and `validateExistingPlaceForPublicVisibility` to check `scope != "organisasi"` and emit field `"scope"`.
    *   Update `isSetlistOnlyUpdate` to check `req.Scope == nil` and all new check-in update fields.
    *   Generate `share_token` on create/update/`ExtendEventSeries` when `scope == "terbuka" || (scope == "paroki" && checkin_enabled)`, retaining existing `share_token` across toggles.
    *   Propagate `scope`, `checkin_enabled`, `require_approval`, and `max_capacity` (`ClearMaxCapacity`) in `applyTo: "future"` updates and clone them in `ExtendEventSeries`.
    *   Populate `CanScanCheckin`, `CommittedCount`, and `CheckedInCount` on `EventResponse`.

#### 14. `internal/event/service/rsvp.go` (Modify)

*   **Type / Scope**: Go Business Logic
*   **Proposed Changes**: Acquire `AcquireCapacityLock` in `UpsertRSVP` and `DeleteRSVP`; enforce `max_capacity` when transitioning to `going`; return `ErrAlreadyCheckedIn` when changing away from `going` or deleting an RSVP for an already checked-in user.

#### 15. `internal/event/service/checkin.go` (Create)

*   **Type / Scope**: Go Business Logic
*   **Proposed Changes**:
    *   Implement `crypt.Cipher` HMAC signing/verification for status tokens (`<guest_id>.<sig>`), user/guest QR payloads, and venue QR (`venue_secret_version` rotation), failing closed if `cipher == nil`.
    *   Reuse `gowa.NormalizeJID` for E.164 `+628...` phone normalization; generate 6-char Crockford-style `ticket_code` with up to 5 collision retries.
    *   Enforce `canManage` vs. `canScanCheckin` RBAC (redacting `phone`/`email` when `!canManage`), check-in window (`[start_at - 2h, end_at]`), active `going` RSVP verification, uniform `AcquireCapacityLock`, duplicate registration/walk-in rules, and `rejection_reason = nil` on re-approval.
    *   Implement bounded async notification dispatch (`context.WithoutCancel(ctx)` + `10s` timeout tracked by `bgWG`, plain-text template with `<publicURL>/e/:shareToken/status/:statusToken`, skip with warning if `publicURL` is empty or no channel is configured).

#### 16. `internal/event/handler/handler.go` (Modify)

*   **Type / Scope**: Go Fiber v3 Router Wiring
*   **Proposed Changes**: Mount authenticated check-in/guest/summary/CSV endpoints under `/events` and mount `/public/events/:shareToken/...` inside `Handler.Register` using `authMW` only (no `requireAuth`, no `requireTenant`), with Fiber `limiter` (`60 req/min per IP`, JSON `httpx.RateLimited` `LimitReached` handler) on `POST /register` only.

#### 17. `internal/event/handler/event.go` (Modify)

*   **Type / Scope**: Go Fiber v3 Event Handlers
*   **Proposed Changes**: Update Swag `@Description` and handler comments from `visibility` (`public | private`) to `scope` (`organisasi | paroki | terbuka`).

#### 18. `internal/event/handler/checkin.go` (Create)

*   **Type / Scope**: Go Fiber v3 Authenticated Check-In Handlers & Swag Annotations
*   **Proposed Changes**: Implement methods on `*Handler` for `GET /ticket`, `POST /guests/search`, `POST /guests/:guestId/approve`, `POST /guests/:guestId/reject`, `POST /guests/walk-in`, `POST /checkins/scan`, `GET /checkins/summary`, `POST /checkins/search`, `GET /checkins/export.csv` (streaming + formula-injection escaping), `GET /venue-qr`, and `POST /venue-qr/rotate`.

#### 19. `internal/event/handler/public_handler.go` (Create)

*   **Type / Scope**: Go Fiber v3 Public Event Handlers & Swag Annotations
*   **Proposed Changes**: Implement methods on `*Handler` for `GET /api/public/events/:shareToken`, `POST /api/public/events/:shareToken/register`, `GET /api/public/events/:shareToken/status/:statusToken`, and `POST /api/public/events/:shareToken/self-checkin`.

#### 20. `internal/event/event.go` & `internal/app/domus.go` (Modify)

*   **Type / Scope**: Feature Facade & App Wiring
*   **Proposed Changes**:
    *   In `internal/event/event.go`: pass `DefaultScope: cfg.DefaultScope` to `service.New`; add `event.Option` constructors (`WithCrypt`, `WithGowa`, `WithMailer`, `WithPublicURL`, `WithWaitGroup`) preserving `event.New(...)`'s positional signature.
    *   In `internal/app/domus.go` (`wireFeatures`): construct shared `mailer` earlier so it can be shared with `event`, and pass `WithCrypt(rc.cipher)`, `WithGowa(gowaClient)`, `WithMailer(mailer)`, `WithPublicURL(rc.cfg.PublicURL)`, and `WithWaitGroup(&rc.bgWG)` to `event.New(...)`.

#### 21. `internal/event/mcp.go` & `internal/liturgi/service/service.go` (Modify)

*   **Type / Scope**: MCP Tools & Cross-Feature Caller
*   **Proposed Changes**:
    *   In `internal/event/mcp.go`: replace `Visibility` with `Scope` on `MCPEvent`, `EventListInput`, `EventCreateInput`, and `EventUpdateInput`.
    *   In `internal/liturgi/service/service.go`: update `CreateJadwal` to pass `Scope: "paroki"` instead of `Visibility: "public"`.

#### 22. `internal/event/handler/checkin_test.go`, `internal/event/service/checkin_test.go`, `internal/event/event_test.go`, & `internal/event/mcp_test.go` (Create / Modify)

*   **Type / Scope**: Go Unit & API Tests (`testutil.ApiTestSuite`)
*   **Proposed Changes**:
    *   Update `event_test.go` and `mcp_test.go` for `visibility` -> `scope`.
    *   Create `checkin_test.go` (service & handler) covering: shared `max_capacity` concurrency, `RejectGuest`/`DeleteRSVP`/`UpsertRSVP` `409 EVENT_ALREADY_CHECKED_IN`, duplicate registration token-hijack protection and `EVENT_GUEST_CONFLICT`, `require_approval=false` auto-approval, idempotent `ApproveGuest` + clearing `rejection_reason`, `org:member` scan with PII redaction and `403` on CSV export, `tenant:paroki-admin` denied on org-owned events, `404` for `organisasi`/inactive tenant on public routes, `403 EVENT_PUBLIC_GUEST_DISABLED` on `paroki` `/register`, `409 EVENT_CHECKIN_CLOSED` on `/ticket` & `/venue-qr` (including cancelled), `422 EVENT_VENUE_QR_PRIVATE`, `409 EVENT_REGISTRATION_CLOSED`, `409 EVENT_GUEST_NOT_APPROVED` vs. `403 EVENT_GUEST_REJECTED`, venue QR signature + rotation invalidation, optional-auth `self-checkin` via `IsParokiTenantMember`, `going` RSVP re-verification, `applyTo: "future"` + `ExtendEventSeries` `share_token` retention/generation, `isSetlistOnlyUpdate` guard, `429` JSON envelope on `/register`, and CSV formula escaping.

#### 23. `api/swagger.json` & `ui/app/shared/api/schema.d.ts` (Regenerate via `mise run api`)

*   **Type / Scope**: OpenAPI 3.1 Spec & TypeScript Schema
*   **Proposed Changes**: Regenerate OpenAPI 3.1 contract and TypeScript types from Swag annotations.

**Phase 2 Checkpoint**: `mise run api && mise run qc:api` exits 0.

---

### Phase 3: Frontend API, Model, Pages & Routes

#### 24. `ui/package.json` (Modify)

*   **Type / Scope**: Frontend Dependency
*   **Proposed Changes**: Add `jsqr` for cross-browser QR decoding fallback when `BarcodeDetector` is unavailable (iOS Safari/WKWebView and Firefox).

#### 25. `ui/app/features/event/model.ts` & `ui/app/features/event/components/RecurrenceScopeField.tsx` (Modify)

*   **Type / Scope**: Frontend Event Domain Model
*   **Proposed Changes**: Rename recurring `EventScope` to `EventApplyTo` (and update import in `RecurrenceScopeField.tsx` and `EventDetailPage.tsx`), and replace `EventVisibility` / `visibilityMeta` with `EventScope` (`organisasi | paroki | terbuka`) / `scopeMeta`.

#### 26. `ui/app/features/event/api/keys.ts`, `types.ts`, `errors.ts`, `queries.ts`, & `actions.ts` (Modify)

*   **Type / Scope**: Frontend TanStack Query & `openapi-fetch` Layer
*   **Proposed Changes**: Add typed queries (`useEventTicket`, `useEventGuests`, `useEventCheckinSummary`, `useEventCheckins`, `useVenueQR`, `usePublicEvent`, `usePublicGuestStatus`) and mutations (`useApproveGuest`, `useRejectGuest`, `useWalkInCheckin`, `useScanCheckin`, `useRotateVenueQR`, `usePublicRegister`, `usePublicSelfCheckin`), plus `EVENT_ERRORS` mappings for all 12 new error codes.

#### 27. `ui/app/features/event/pages/EventsPage.tsx`, `EventCreatePage.tsx`, & `EventDetailPage.tsx` (Modify)

*   **Type / Scope**: Existing Event SPA Pages
*   **Proposed Changes**: Update `EventsPage.tsx` to use `filter.scope` and `scopeMeta`; add `scope` selector and check-in controls (`checkinEnabled`, `requireApproval`, `maxCapacity`) to `EventCreatePage.tsx` and `EventDetailPage.tsx` (`?edit=1`); render "My Ticket QR" card (`uqr` SVG) and "Check-In" link (gated by `canScanCheckin || canManage`) on `EventDetailPage.tsx`.

#### 28. `ui/app/features/event/pages/EventCheckinPage.tsx` & `EventCheckinPosterPage.tsx` (Create)

*   **Type / Scope**: Authenticated Check-In SPA Pages
*   **Proposed Changes**:
    *   `EventCheckinPage.tsx`: dedicated tabs (`Scan`, `Tamu`, `Walk-In`, `Kehadiran`) with zero modal dialogs/drawers (`conventions.md` IUI rule), `>= 44x44px` touch targets, `text-base sm:text-sm` inputs, `BarcodeDetector` + `jsqr` camera scanner with manual `ticketCode` / USB-scanner input, approval queue, walk-in form, live summary bar, and admin-only CSV export.
    *   `EventCheckinPosterPage.tsx`: printable venue QR poster (`uqr` SVG) with rotate button for `canManage`.

#### 29. `ui/app/features/event/pages/PublicEventPage.tsx`, `PublicGuestStatusPage.tsx`, & `PublicSelfCheckinPage.tsx` (Create)

*   **Type / Scope**: Public Event SPA Pages
*   **Proposed Changes**:
    *   Share `localStorage` key `domus:event:guest:${shareToken}` storing `{ statusToken, ticketCode, name }`.
    *   `PublicEventPage.tsx` (`/e/:shareToken`): show public event info; render guest registration form when `scope == "terbuka"`, or parishioner login prompt when `scope == "paroki"`.
    *   `PublicGuestStatusPage.tsx` (`/e/:shareToken/status/:statusToken`): show registration status and render QR ticket (`uqr` SVG) when `status == "approved"`.
    *   `PublicSelfCheckinPage.tsx` (`/e/:shareToken/checkin?v=<sig>`): probe active Domus session without redirecting to `/login`; offer one-tap check-in for logged-in `going` users, or show saved `localStorage` guest name with confirmation tap + "Use a different ticket code" switch for public guests.

#### 30. `ui/app/features/event/routes.ts` & `ui/app/routes.ts` (Modify)

*   **Type / Scope**: React Router Route Config
*   **Proposed Changes**: Register `/event/:eventId/checkin` and `/event/:eventId/checkin/poster` in `ui/app/features/event/routes.ts`, and unauthenticated `/e/:shareToken`, `/e/:shareToken/status/:statusToken`, and `/e/:shareToken/checkin` in `ui/app/routes.ts` outside `RequireAuth`.

**Phase 3 Checkpoint**: `mise run qc:ui` exits 0.

---

### Phase 4: Design Docs & EGM Contracts

#### 31. `docs/designs/event.md` & `docs/designs/event_recurrence.md` (Modify)

*   **Type / Scope**: Design Documentation
*   **Proposed Changes**:
    *   `docs/designs/event.md`: update Non-Goals and `visibility` references to `scope` (`organisasi | paroki | terbuka`), cross-referencing `event_checkin.md`.
    *   `docs/designs/event_recurrence.md`: document `ExtendEventSeries` and `applyTo: "future"` propagation of `scope`, `checkin_enabled`, `require_approval`, `max_capacity`, and `share_token`.

#### 32. Co-located Feature `EGM.md` Contracts (Modify)

*   **Type / Scope**: EGM Documentation
*   **Proposed Changes**: Update `internal/platform/crypt/EGM.md`, `internal/event/EGM.md`, `internal/event/domain/EGM.md`, `internal/event/repo/EGM.md`, `internal/event/service/EGM.md`, `internal/event/handler/EGM.md`, `ui/app/EGM.md`, `ui/app/features/event/EGM.md`, `ui/app/features/event/api/EGM.md`, and `ui/app/features/event/pages/EGM.md`.

### Verification Plan

*   **Schema & Contract Generation**: `mise run ent && mise run api` (exits 0; re-running after committing generated files produces an empty diff).
*   **Backend QC**: `mise run qc:api` (`gofmt`, `go vet`, linter, `govulncheck ./...`, `mise run check:env`, `go test -race ./...`).
*   **Frontend QC**: `mise run qc:ui` (`biome check ui/app`, `typecheck`, `bun test --cwd ui`, `mise run build:ui` / `react-router build`).
*   **Full QC**: `mise run qc` before final commit.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
