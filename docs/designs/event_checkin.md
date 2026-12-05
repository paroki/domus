# Event Check-In & Public Guest Events (`event`)

*   **Author:** Anthonius
*   **Status:** Draft
*   **Date:** 2026-12-05

--------------------------------------------------------------------------------

## Overview

Event Check-In (`event_checkin`) extends [Event (`event`)](./event.md) with per-event capacity limits, unified QR attendance check-in, and unauthenticated public guest registration for open parish events such as seminars. Both internal parishioners (`going` RSVPs) and approved public guests share a single QR check-in flow. Events use a three-tier `scope` (`organisasi | paroki | terbuka`), can enable check-in, require manual admin approval, and enforce an optional `max_capacity`. At the venue, event staff (*panitia*) scan attendee QR tickets or register walk-ins, and attendees can self check-in using a printed, HMAC-signed venue QR poster.

## The Problem

[Event (`event`)](./event.md) requires an authenticated user with an active `paroki` membership (`AuthenticateMiddleware` + `RequireAuth` + `requireTenantMiddleware`), and explicitly excludes `max_capacity`, `guests_count`, and QR check-in workflows. Parishes and organizations cannot open seminars or public workshops to non-parishioners without creating Domus accounts first, cannot gate attendance via manual registration approval, and have no way to track actual venue attendance, prevent duplicate entry, or export check-in records.

## Goals

*   Replace `events.visibility` (`public | private`) with `events.scope` (`organisasi | paroki | terbuka`) and add per-event check-in controls (`checkin_enabled`, `require_approval`, `max_capacity`).
*   Allow anonymous non-parishioners to view `scope = "terbuka"` event details and register via a shareable link (`/e/:shareToken`), deduplicated by normalized phone or email.
*   Provide an admin approval queue (`pending` -> `approved` | `rejected`) and auto-approval mode (`require_approval = false`) that activate the guest's QR ticket and dispatch the status/ticket URL via WhatsApp (`gowa`) and plain-text email (`mailx`).
*   Unify check-in across internal `going` RSVPs, approved public guests, and desk walk-ins via both event staff QR scanning and printable, HMAC-signed static venue QR self check-in.
*   Provide live attendance summary counts, cursor-paginated attendee/guest search (with PII redacted for non-admin scanners), and admin-only CSV export with spreadsheet formula-injection escaping.

## Non-Goals

*   Public guest registration on `scope = "organisasi"` or `scope = "paroki"` events (`organisasi` returns `404 EVENT_NOT_FOUND` on public routes; `paroki` returns `403 EVENT_PUBLIC_GUEST_DISABLED` on `/register`).
*   Backend PNG QR image generation or rich HTML/MIME email attachments (QR codes render client-side in React via `uqr`).
*   Third-party pure-JS QR decoding libraries for v1 (staff camera scanning uses native browser `BarcodeDetector` alongside manual 6-character `ticketCode` and USB HID scanner input; `ponytail:` — deliberate v1 simplification — add a maintained pure-JS decoder only if iOS Safari staff camera scanning becomes a Day-1 requirement).
*   Per-event configurable check-in windows or manual open/close override switches (uses a fixed 2-hour pre-start window following the fixed-default `Config` pattern of `RSVPGracePeriod` in [Event (`event`)](./event.md); explicitly omits `checkin_override` previously noted in [Event Recurrence (`event_recurrence`)](./event_recurrence.md); `ponytail:` upgrade ceiling if parishes request custom doors-open times).
*   Paid ticketing, payment gateways, or assigned seat numbers.
*   Offline-first multi-device check-in sync (requires conflict resolution; deferred).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Public Guest Registration, Approval, and Ticket Delivery

*   **Given**: An event with `scope = "terbuka"`, `status = "scheduled"`, `end_at > now`, and an active share link `/e/:shareToken`.
*   **When**: An unauthenticated non-parishioner submits their name, phone, and optional email on `/e/:shareToken`. If `require_approval = true`, an `org:admin` (for org events) or `tenant:paroki-admin` / `liturgi:admin` (for parish events, where `liturgi:admin` applies only when the event category `jenis == "misa"` per [Liturgi (`liturgi`)](./liturgi.md)) approves the registration.
*   **Then**: On submit, the guest receives a status link (`/e/:shareToken/status/:statusToken`) and their `{ statusToken, ticketCode, name }` state is saved in `localStorage` under `domus:event:guest:${shareToken}`. When `require_approval = false` (or upon manual approval), `event_guests.status` becomes `approved` inside a transactional `max_capacity` lock, and Domus dispatches the status/ticket URL via `gowa` and `mailx`, where the guest's QR ticket renders in-browser (when `checkin_enabled = true`).

### CUJ 2: Event Staff QR Scan and Desk Walk-In Check-In

*   **Given**: `checkin_enabled = true`, `status = "scheduled"`, and the check-in window is open (`now >= start_at - 2h` and `now <= end_at`).
*   **When**: An authorized scanner (`org:admin` or active `org:member` for org events; `tenant:paroki-admin` or `liturgi:admin` when `jenis == "misa"` for parish events) scans an internal `going` user's in-app QR or an approved guest's QR (or enters a 6-character `ticketCode`) on `/event/:eventId/checkin`, or an admin registers a walk-in at the desk.
*   **Then**: `event_checkins` records one attendance row per attendee (idempotent on re-scan, returning `alreadyCheckedIn: true` with original `checkedInAt`), updates live attendance counts, and enforces `max_capacity` for walk-ins.

### CUJ 3: Attendee Self Check-In via Printed Venue QR

*   **Given**: Event staff print the signed venue QR poster from `/event/:eventId/checkin/poster` and place it at the entrance.
*   **When**: An approved public guest or internal `going` user scans the printed venue QR with their phone camera during the open check-in window.
*   **Then**: The SPA opens `/e/:shareToken/checkin?v=<sig>` and fetches `GET /api/public/events/:shareToken`, which returns caller session/RSVP state when a valid Domus session cookie or Bearer token is present. Logged-in `going` parish members check in with one tap via session auth. Public guests see their saved guest name from `localStorage` (`domus:event:guest:${shareToken}`) with a confirmation tap (plus a forget/switch option for shared devices) or enter their 6-character `ticketCode`.

## Technical Plan (Architecture)

### High-Level Architecture

```text
Authenticated SPA (/event/:eventId, /checkin, /poster)     Public SPA (/e/:shareToken, /status/:tok, /checkin)
  │  HTTP JSON / CSV (Auth + requireTenantMiddleware)        │  HTTP JSON (stripTenantHeaders + AuthenticateMiddleware)
  ▼                                                          ▼
internal/event/handler/handler.go (/api/events)            internal/event/handler/public_handler.go (/api/public/events)
  └──────────────────────────────┬───────────────────────────┘
                                 ▼
                      internal/event/service/
                        ├── ent/schema/event.go (scope, check-in toggles, share_token, venue_secret_version, max_capacity)
                        ├── ent/schema/event_guest.go (public & walk-in registrations, deterministic HMAC status tokens)
                        ├── ent/schema/event_checkin.go (unified attendance log for users & guests)
                        ├── internal/platform/crypt (Cipher.Sign/Verify HMAC-SHA256 using dedicated HKDF signKey)
                        ├── internal/platform/gowa (E.164 phone normalization; SendMessage for WhatsApp dispatch)
                        └── internal/platform/mailx (plain-text SMTP status/ticket URL dispatch)
```

### Data Model & State

Per [Global Conventions](./conventions.md) (`G1`), `events` uses `IDMixin` (UUID `id`), `AuditMixin` (`created_at`, `updated_at`, `created_by`, `updated_by`), and `SoftDeleteMixin` (`deleted_at`). Child tables `event_guests` and `event_checkins` use `IDMixin` and `AuditMixin` only (hard-deleted via cascade on `Event`, matching `event_rsvps`).

#### 1. `events` (`ent/schema/event.go` extensions)

*   `scope` (`enum`: `organisasi` | `paroki` | `terbuka`, default `paroki`; replaces `visibility` (`public | private`)):
    *   `organisasi`: requires `org_id != nil` (returns `422 VALIDATION_ERROR` if `org_id == nil`); visible and RSVP-eligible only to active members of `org_id`.
    *   `paroki`: parish-wide (`org_id == nil`) or org-hosted (`org_id != nil`) event visible and RSVP-eligible to all active `paroki` members; anonymous guest registration is disabled.
    *   `terbuka`: parish-wide or org-hosted event visible and RSVP-eligible to all active `paroki` members and open to unauthenticated public guests via `/e/:shareToken`.
*   `checkin_enabled` (`bool`, default `false`).
*   `require_approval` (`bool`, default `true`).
*   `max_capacity` (`*int`, nullable; validated `>= 1` when set; enforced across `going` RSVPs + `approved` `event_guests`).
*   `share_token` (`*string`, 22-char URL-safe random token; partial unique index on `share_token` where `deleted_at IS NULL`):
    *   Generated when `scope == "terbuka"` or (`scope == "paroki"` and `checkin_enabled = true`).
    *   Generated freshly per occurrence on recurring series creation and `ExtendEventSeries`, and backfilled on `UpdateEvent` when `share_token == nil` and the event becomes `terbuka` or `paroki` with check-in enabled.
    *   Retained once generated across `scope` and `checkin_enabled` toggles so accidental toggles do not permanently break printed posters or shared links; public routes enforce `404 EVENT_NOT_FOUND` whenever the event is ineligible.
*   `venue_secret_version` (`int`, default `1`; incremented to invalidate printed venue QR posters).

#### 2. `event_guests` (`ent/schema/event_guest.go` new)

*   `paroki_id` (`uuid.UUID`, required)
*   `event_id` (`uuid.UUID`, required; cascade edge to `Event`)
*   `name` (`string`, required, non-empty)
*   `phone` (`*string`, optional/nillable; empty string normalized to `NULL`; raw input rejects `@` and `:` characters before delegating to `gowa.NormalizeJID`, converting the normalized digits to canonical E.164 `+628...` per [Global Conventions](./conventions.md) `G6`)
*   `email` (`*string`, optional/nillable; empty string normalized to `NULL`, lowercased and trimmed)
*   `status` (`enum`: `pending` | `approved` | `rejected`, default `pending`)
*   `source` (`enum`: `public` | `walk_in`)
*   `ticket_code` (`string`, 6-character code from alphabet `23456789ABCDEFGHJKLMNPQRSTUVWXYZ` excluding `0/O/1/I/L`, unique per event; lookup normalizes with trim + uppercase; generated with bounded collision retries)
*   `approved_by` (`*uuid.UUID`, nullable)
*   `approved_at` (`*time.Time`, nullable)
*   `last_notified_at` (`*time.Time`, nullable; enforces 5-minute re-dispatch cooldown)
*   `rejection_reason` (`*string`, nullable; cleared to `nil` if re-approved)
*   **Indexes**: `(paroki_id, event_id)`; partial unique `(event_id, phone)` where `phone IS NOT NULL`; partial unique `(event_id, email)` where `email IS NOT NULL`; `(event_id, status, created_at, id)`; unique `(event_id, ticket_code)`.

#### 3. `event_checkins` (`ent/schema/event_checkin.go` new)

*   `paroki_id` (`uuid.UUID`, required)
*   `event_id` (`uuid.UUID`, required; cascade edge to `Event`)
*   `user_id` (`*uuid.UUID`, nullable)
*   `guest_id` (`*uuid.UUID`, nullable)
*   `method` (`enum`: `panitia_scan` | `self_venue_qr` | `desk_walk_in`; stored for audit and CSV export)
*   `checked_in_by` (`*uuid.UUID`, nullable; `nil` for `self_venue_qr`)
*   `checked_in_at` (`time.Time`, UTC)
*   **Indexes & Invariants**: `(paroki_id, event_id)`; partial unique `(event_id, user_id)` where `user_id IS NOT NULL`; partial unique `(event_id, guest_id)` where `guest_id IS NOT NULL`; `(event_id, checked_in_at, id)`. Exactly one of `user_id` or `guest_id` must be non-nil, enforced in Go repository writes (`ponytail:` add PostgreSQL `CHECK` constraint in manual release SQL migration since Ent `Schema.Create` skips arbitrary `CHECK` constraints).

### Event Contract Alignment (`visibility` -> `scope`)

Replacing `events.visibility` (`public | private`) with `events.scope` (`organisasi | paroki | terbuka`) updates existing `event` consumers:

*   `Config.DefaultVisibility` (`"public"`) becomes `Config.DefaultScope` (`"paroki"`).
*   `EventSearchFilter.visibility` becomes `EventSearchFilter.scope` (`organisasi | paroki | terbuka`).
*   **`canRsvp` & `rsvps/summary` Matrix**:
    *   `scope == "organisasi"` (always `org_id != nil`): `canRsvp` requires active `org_id` membership; `totalActiveMembers` uses `CountActiveOrgMembers`.
    *   `scope == "paroki"` or `scope == "terbuka"` (both `org_id == nil` and org-hosted `org_id != nil`): `canRsvp` opens to all active `paroki` `tenant_members` (`s.repo.IsParokiTenantMember`); `totalActiveMembers` uses `CountActiveParokiTenantMembers`.
*   Place privacy guards (`HasPublicEventUsingPlace`, which blocks changing a venue to private while public events reference it, and `PRIVATE_PLACE_ON_PUBLIC_EVENT`) treat `scope != "organisasi"` (`paroki` and `terbuka`) as public and emit validation field `"scope"`.
*   `isSetlistOnlyUpdate` (the guard allowing music leaders to edit only `setlist_id` on liturgical events) rejects mutations to `scope`, `checkin_enabled`, `require_approval`, `max_capacity`, and `clear_max_capacity`.
*   MCP tools (`event_list`, `event_create`, `event_update`, `MCPEvent`) replace `visibility` with `scope`.
*   Cross-feature caller `internal/liturgi/service/service.go`: `CreateJadwal` sets `Scope: "paroki"`, and `enrichJadwal` maps `LiturgiJadwalResponse.Visibility` from `ev.Scope` so existing `liturgi` DTOs remain wire-compatible.
*   Recurring mutation `applyTo` (`single | future`) is already implemented on the backend; only the frontend type alias `EventScope` in `ui/app/features/event/model.ts` is renamed to `EventApplyTo`.

### Security, Capacity & Delivery Rules

*   **Shared Capacity & Attendance Lock**:
    *   All capacity-consuming and attendance state transitions run inside `WithTx` under a single per-event PostgreSQL advisory lock (`pg_advisory_xact_lock($1, hashtext($2::text))` with namespace `int32(2)`, matching `AcquireSeriesLock`'s namespace `int32(1)` pattern). If any future transaction needs both locks, acquire series lock (`1`) before capacity lock (`2`).
    *   Cross-feature membership checks (`org.IsMember`/`IsAdmin`, `s.repo.IsParokiTenantMember`) execute **before** acquiring the advisory lock so doors-open bursts do not hold DB locks during auth lookups.
    *   Locked operations: `UpsertRSVP`, `DeleteRSVP`, `RegisterGuest`, `ApproveGuest`, `RejectGuest`, `WalkInCheckin`, `ScanCheckin`, and `SelfCheckin` (`ponytail:` single per-event lock keeps concurrency simple for parish-scale events <= 2k attendees; split to row-level `SELECT ... FOR UPDATE` on `ScanCheckin`/`SelfCheckin` if single-event door bursts exceed pool limits).
    *   Committed count is `goingRSVPs + approvedGuests` (counting `event_guests` with `status = 'approved'` across both `public` and `walk_in`). Exceeding `max_capacity` returns `409 EVENT_CAPACITY_FULL`.
    *   Updating `note` on an existing `going` RSVP is allowed even when full. Changing a checked-in user's RSVP away from `going` or deleting it returns `409 EVENT_ALREADY_CHECKED_IN`.
    *   `ApproveGuest` on an already-`approved` guest is idempotent (`200`). Re-approving a `rejected` guest clears `rejection_reason` to `nil`.
    *   Lowering `max_capacity` via `UpdateEvent` is allowed without evicting existing attendees; it blocks only new commitments.
    *   Narrowing `scope` from `terbuka` to `paroki` or `organisasi` after guests have registered preserves existing `approved` `event_guests` in capacity accounting, staff check-in, and CSV export while public routes enforce `404 EVENT_NOT_FOUND`.
*   **Duplicate Public Registration & Walk-In Matching**:
    *   On `POST /api/public/events/:shareToken/register`, match existing guests by normalized `phone` first, then `email`; if `phone` and `email` match two different guests, return `409 EVENT_GUEST_CONFLICT`.
    *   On duplicate match (including unique-constraint race recovery), omit `statusToken`, `ticketCode`, and `qrPayload` from the response to prevent ticket hijacking. Return `200` `PublicRegisterResponse { alreadyRegistered: true, status }` and, if `status` is `pending` or `approved` and `last_notified_at` is `nil` or older than 5 minutes, dispatch the status URL to the originally registered WhatsApp/email (initial `pending` registrations intentionally skip outbound notification so only approved guests or guests recovering a lost link trigger messages).
    *   On `POST /api/events/:id/guests/walk-in`, require `scope != "organisasi"` (`403 EVENT_PUBLIC_GUEST_DISABLED` on `organisasi` events) and an open check-in window (`409 EVENT_CHECKIN_CLOSED`). Match existing guest by `phone` first, then `email`: if `rejected`, return `403 EVENT_GUEST_REJECTED`; if `pending`, approve inside the lock and check in (`201`, `alreadyCheckedIn: false`); if `approved`, check in idempotently (`200`, `alreadyCheckedIn: true` if already checked in). Contact-less walk-ins (both `phone` and `email` omitted) always create a new guest row (`ponytail:` accepted double-submit trade-off for anonymous desk entries).
    *   `RejectGuest` (`POST /api/events/:id/guests/:guestId/reject`) returns `409 EVENT_ALREADY_CHECKED_IN` if an `event_checkins` row exists for `guest_id`.
*   **Token & HMAC Format**:
    *   All check-in and status signatures use domain-separated HMAC-SHA256 helpers (`Sign(domain, msg)` / `Verify(domain, msg, sig)`) on `internal/platform/crypt.Cipher`, using a **dedicated HKDF-derived signing subkey** (`"domus:crypt:sign:v1"` derived from `APP_SECRET`, isolated from PII `blindKey` per [Global Conventions](./conventions.md) `G10`), encoded as URL-safe base64 without padding. Raw `APP_SECRET` is never passed into `internal/event`.
    *   `app.ValidateStartupEnv` enforces `APP_SECRET >= 32` bytes at boot; `internal/app/domus.go` wires `crypt.Cipher` into `event.New(...)` via `WithCrypt`, and check-in/guest service methods fail closed if `cipher == nil`.
    *   Deterministic token and QR payload formats:
        *   Guest status token: `<guest_id>.<sig>` where `sig = Sign("event:status:v1", "<event_id>:<guest_id>")` (binds `event_id`, provides O(1) PK lookup, and eliminates stored token hash/ciphertext columns).
        *   User QR payload: `u:<event_id>:<user_id>:<sig>` where `sig = Sign("event:qr:v1", "u:<event_id>:<user_id>")`.
        *   Guest QR payload: `g:<event_id>:<guest_id>:<sig>` where `sig = Sign("event:qr:v1", "g:<event_id>:<guest_id>")`.
        *   Printed venue QR URL: `<APP_PUBLIC_URL>/e/:shareToken/checkin?v=<sig>` (or relative `/e/:shareToken/checkin?v=<sig>` if `APP_PUBLIC_URL` is empty, so the SPA prepends `window.location.origin`) where `sig = Sign("event:venue:v1", "<event_id>:<venue_secret_version>")`.
*   **RBAC & PII Redaction**:
    *   `RegisterPermissions` keeps `PermEvents` and `PermRSVPs`; check-in authorization is enforced in service methods matching [Event (`event`)](./event.md) boundaries:
        *   When `org_id != nil`: `org:admin` of `org_id` (`canManage`) can manage settings, approve/reject guests, rotate venue QR, register walk-ins, scan, view full PII, and export CSV. Active `org:member` of `org_id` (`canScanCheckin`) can scan QR codes, view venue QR, and view live attendance/names, but `phone` and `email` are redacted (`nil`) on `guests/search` and `checkins/search`, and approve/reject/walk-in/rotate/CSV export return `403 EVENT_FORBIDDEN`.
        *   When `org_id == nil`: `tenant:paroki-admin` (and `liturgi:admin` when `jenis == "misa"`) has full check-in management and CSV export access; `tenant:paroki-admin` does **not** bypass `org:admin` on org-owned events ([Global Conventions](./conventions.md) `G8`).
    *   All guest-scoped endpoints (`approve`, `reject`) strictly scope queries by `(id, event_id, paroki_id)` and return `404 EVENT_GUEST_NOT_FOUND` on mismatch to prevent cross-event IDOR.
*   **Active RSVP Verification**: Both `POST /api/events/:id/checkins/scan` (for user QR) and `POST /api/public/events/:shareToken/self-checkin` (for logged-in `going` users) re-verify `event_rsvps.status == "going"` at check-in time, returning `409 EVENT_RSVP_NOT_GOING` if absent or changed.
*   **Check-In Window & Registration Guards**:
    *   Check-in window is open when `checkin_enabled == true && status == "scheduled"` and `now >= start_at - CheckinOpenBefore` (`2h`) and `now <= end_at`.
    *   `RegisterGuest` and `ApproveGuest` reject `status == "cancelled"` or `now > end_at` with `409 EVENT_REGISTRATION_CLOSED`.
*   **Recurring Series**:
    *   `applyTo: "future"` updates propagate `scope`, `checkin_enabled`, `require_approval`, and `max_capacity` (including `clearMaxCapacity: true`) without touching `venue_secret_version`, `event_guests`, or `event_checkins`. Existing `share_token` values are preserved; `share_token == nil` is backfilled per occurrence when `scope == "terbuka" || (scope == "paroki" && checkin_enabled)`.
    *   `ExtendEventSeries` clones `scope`, `checkin_enabled`, `require_approval`, and `max_capacity` from the series template and generates a fresh `share_token` per appended occurrence when eligible.
*   **Notification Dispatch**:
    *   Uses existing `APP_PUBLIC_URL` (`event.WithPublicURL(rc.cfg.PublicURL)`, already wired in `internal/app/domus.go`).
    *   On approval (manual or `require_approval = false`) or duplicate re-dispatch, dispatch the `<APP_PUBLIC_URL>/e/:shareToken/status/:statusToken` URL asynchronously via a bounded semaphore (`cap = 8`) and an internal `sync.WaitGroup` on `event.Feature` drained by `event.Feature.Shutdown(ctx)` during server shutdown (matching `whatsapp.Coordinator.Shutdown`), using `context.WithoutCancel(ctx)` with a 10-second timeout and logging errors via `slog.WarnContext` without rolling back DB state.
    *   If `APP_PUBLIC_URL` is empty or neither `gowa` nor `mailx` is configured, log a warning and skip dispatch. Inside the async worker, update `last_notified_at` via a non-transactional repo call only when at least one configured channel send succeeds.
*   **Rate Limiting & CSV Escaping**:
    *   `POST /api/public/events/:shareToken/register` uses Fiber `limiter` (`60 requests/minute per IP`) with a custom `LimitReached` handler returning `httpx.RateLimited("Terlalu banyak permintaan. Coba lagi nanti.")` JSON envelope (`ponytail:` switch to Redis-backed limiter if scaling past 1 replica).
    *   `POST /api/public/events/:shareToken/self-checkin` uses failure-only rate limiting: `200 OK` check-ins do not consume budget (avoiding application-tier per-IP lockouts during shared venue Wi-Fi bursts), while failed lookups/verifications (`404 EVENT_GUEST_NOT_FOUND`, `422 EVENT_INVALID_TICKET`) charge a per-`(IP, shareToken)` budget (`20 failures / 5 minutes`) returning `429 RATE_LIMITED`.
    *   `GET /:shareToken` and `GET /status/:statusToken` omit per-route in-memory limiters, relying on ingress limits and high-entropy HMAC/share tokens.
    *   CSV export verifies `canManage`, event existence (`404`), and `tenants.timezone` **before** opening the streamed response, iterates rows via batched keyset pagination, and prefixes cells starting with `=`, `+`, `-`, `@`, `\t`, or `\r` with `'`.

### HTTP Endpoints & DTO Contracts

#### Event DTO Extensions (`internal/event/domain/dto.go`)

*   `CreateEventRequest`: replace `Visibility string` with `Scope string` (`validate:"omitempty,oneof=organisasi paroki terbuka"`, defaults to `cfg.DefaultScope` when empty); add `CheckinEnabled *bool`, `RequireApproval *bool`, `MaxCapacity *int` (`validate:"omitempty,gte=1"`).
*   `UpdateEventRequest`: replace `Visibility *string` with `Scope *string` (`validate:"omitempty,oneof=organisasi paroki terbuka"`); add `CheckinEnabled *bool`, `RequireApproval *bool`, `MaxCapacity *int` (`validate:"omitempty,gte=1"`), `ClearMaxCapacity *bool`. (`UpdateEventRequest.ApplyTo` already exists.)
*   `EventResponse`: replace `Visibility` with `Scope string`; add `CheckinEnabled bool`, `RequireApproval bool`, `MaxCapacity *int`, `ShareToken *string` (populated when `scope == "terbuka" || (scope == "paroki" && checkin_enabled)`), `CanScanCheckin bool`, `CommittedCount int`, `CheckedInCount int`. `GetEvent` populates `CommittedCount` and `CheckedInCount`; `SearchEvents` leaves them `0` (`ponytail:` avoids extra `GROUP BY` aggregation on calendar list queries since the calendar UI does not display check-in counts).

#### Check-In & Guest DTOs (`internal/event/domain/dto.go`)

*   **Authenticated DTOs**:
    *   `EventTicketResponse`: `{ qrPayload: string, status: "not_checked_in"|"checked_in", checkedInAt?: *time.Time }`
    *   `GuestSearchFilter`: `{ status?: "pending"|"approved"|"rejected" }`
    *   `GuestSearchRequest`: `{ q?: string, filter?: GuestSearchFilter, cursor?: string, limit?: int }`
    *   `EventGuestResponse`: `{ id: uuid.UUID, eventId: uuid.UUID, name: string, phone?: *string, email?: *string, status: string, source: string, ticketCode: string, approvedAt?: *time.Time, rejectionReason?: *string, checkedInAt?: *time.Time, createdAt: time.Time }` (`phone`/`email` omitted when `!canManage`)
    *   `RejectGuestRequest`: `{ reason?: string }`
    *   `WalkInCheckinRequest`: `{ name: string (required), phone?: *string, email?: *string }`
    *   `WalkInCheckinResponse`: `{ guest: EventGuestResponse, checkin: EventCheckinResponse, alreadyCheckedIn: bool }`
    *   `ScanCheckinRequest`: `{ qrPayload?: string, ticketCode?: string }` (at least one required; precedence `qrPayload` -> `ticketCode`)
    *   `ScanCheckinResponse`: `{ checkin: EventCheckinResponse, alreadyCheckedIn: bool }`
    *   `CheckinSummaryResponse`: `{ totalCommitted: int, totalCheckedIn: int, maxCapacity?: *int, remainingSlots?: *int, pendingGuests: int }`
    *   `CheckinSearchRequest`: `{ q?: string, cursor?: string, limit?: int }`
    *   `EventCheckinResponse`: `{ id: uuid.UUID, eventId: uuid.UUID, attendeeType: "user"|"guest", userId?: *uuid.UUID, guestId?: *uuid.UUID, name: string, phone?: *string, email?: *string, source?: *string, method: string, ticketCode?: *string, checkedInBy?: *uuid.UUID, checkedInAt: time.Time }` (`phone`/`email` omitted when `!canManage`)
    *   `VenueQRResponse`: `{ checkinUrl: string, venueSecretVersion: int }`
*   **Public DTOs**:
    *   `PublicEventResponse`: `{ id: uuid.UUID, title: string, description?: *string, location?: *string, locationUrl?: *string, coverUrl?: *string, startAt: time.Time, endAt: time.Time, timezone: string, scope: string, status: string, requireApproval: bool, checkinEnabled: bool, checkinOpen: bool, maxCapacity?: *int, remainingSlots?: *int, isAuthenticated: bool, isParokiMember?: *bool, myRsvpStatus?: *string, myCheckedInAt?: *time.Time }` (`remainingSlots` is `nil` if `maxCapacity == nil`, else `max(0, maxCapacity - committed)`; omits `note`, org members, and internal attachments; for `scope == "paroki"` without an authenticated active parish member, `description`, `locationUrl`, `coverUrl`, `maxCapacity`, and `remainingSlots` are omitted as `nil`)
    *   `PublicRegisterRequest`: `{ name: string (required), phone: string (required), email?: *string (email) }`
    *   `PublicRegisterResponse`: `{ alreadyRegistered: bool, status: "pending"|"approved"|"rejected", statusToken?: *string, ticketCode?: *string, qrPayload?: *string }` (`statusToken` and `ticketCode` populated on `201`, omitted on `200`; `qrPayload` populated on `201` only when `status == "approved" && checkin_enabled`)
    *   `PublicGuestStatusResponse`: `{ name: string, status: string, ticketCode: string, qrPayload?: *string, checkedInAt?: *time.Time }` (`qrPayload` populated only when `status == "approved" && checkin_enabled`)
    *   `PublicSelfCheckinRequest`: `{ v: string (required), ticketCode?: string }`
    *   `PublicSelfCheckinResponse`: `{ attendeeName: string, checkedInAt: time.Time, alreadyCheckedIn: bool }`

#### Authenticated Endpoints (`/api/events/:id/...`, `AuthenticateMiddleware` + `RequireAuth` + `requireTenantMiddleware`)

*   `GET /api/events/:id/ticket` (any active `going` attendee) -> `200 { data: EventTicketResponse }` (returns `409 EVENT_CHECKIN_CLOSED` if `checkin_enabled == false` or `status == "cancelled"`, or `409 EVENT_RSVP_NOT_GOING` if caller lacks an active `going` RSVP).
*   `POST /api/events/:id/guests/search` (`canManage` or `canScanCheckin`; else `403 EVENT_FORBIDDEN`) -> `GuestSearchRequest` -> `200` `httpx.List` (`[]EventGuestResponse` + `httpx.Meta`, sorted `(created_at DESC, id DESC)`; searches `name`, `ticket_code`, plus `phone`/`email` when `canManage`).
*   `POST /api/events/:id/guests/:guestId/approve` (`canManage` only) -> `200 { data: EventGuestResponse }` (scoped by `(id, event_id, paroki_id)`; returns `409 EVENT_CAPACITY_FULL` if full; idempotent if already `approved`; clears `rejection_reason` if previously `rejected`).
*   `POST /api/events/:id/guests/:guestId/reject` (`canManage` only) -> `RejectGuestRequest` -> `200 { data: EventGuestResponse }` (scoped by `(id, event_id, paroki_id)`; returns `409 EVENT_ALREADY_CHECKED_IN` if already checked in).
*   `POST /api/events/:id/guests/walk-in` (`canManage` only) -> `WalkInCheckinRequest` -> `201` or `200 { data: WalkInCheckinResponse }`.
*   `POST /api/events/:id/checkins/scan` (`canManage` or `canScanCheckin`) -> `ScanCheckinRequest` (precedence: `qrPayload` -> `ticketCode`; at least one required) -> `200 { data: ScanCheckinResponse }`.
*   `GET /api/events/:id/checkins/summary` (`canManage` or `canScanCheckin`) -> `200 { data: CheckinSummaryResponse }`.
*   `POST /api/events/:id/checkins/search` (`canManage` or `canScanCheckin`) -> `CheckinSearchRequest` -> `200` `httpx.List` (`[]EventCheckinResponse` + `httpx.Meta`, sorted `(checked_in_at DESC, id DESC)` via SQL `LEFT JOIN users` and `LEFT JOIN event_guests`, excluding PII columns from search query `q` when `!canManage`).
*   `GET /api/events/:id/checkins/export.csv` (`canManage` only) -> streamed `text/csv; charset=utf-8`, `Content-Disposition: attachment; filename="event-<id>-checkins.csv"`. Columns: `Type,Name,Phone,Email,Source,Method,TicketCode,CheckedInAt` (timestamps in `tenants.timezone` RFC3339).
*   `GET /api/events/:id/venue-qr` (`canManage` or `canScanCheckin`) -> `200 { data: VenueQRResponse }` (returns `409 EVENT_CHECKIN_CLOSED` if `checkin_enabled == false` or `status == "cancelled"`, `422 EVENT_VENUE_QR_PRIVATE` if `scope == "organisasi"`).
*   `POST /api/events/:id/venue-qr/rotate` (`canManage` only) -> `200 { data: VenueQRResponse }` (same `409`/`422` guards as `GET /venue-qr`).

#### Public Endpoints (`/api/public/events/:shareToken/...`, `stripTenantHeaders` + `f.users.AuthenticateMiddleware()` — No `RequireAuth`, No `requireTenantMiddleware`)

Public routes mount a small middleware that strips `X-Keuskupan-Id` and `X-Paroki-Id` before `f.users.AuthenticateMiddleware()`, preventing `403 FORBIDDEN` when logged-in users carry stale or cross-parish tenant headers while still resolving optional user sessions (invalid/expired sessions fall back to anonymous; disabled users still receive `403 USER_DISABLED`). All public routes verify the owning `paroki` tenant is `active` (not suspended or soft-deleted) and return `404 EVENT_NOT_FOUND` if the tenant is inactive, or if the event is missing, soft-deleted, `scope == "organisasi"`, or `(scope == "paroki" && !checkin_enabled)`.

Unauthenticated `GET /api/public/events/:shareToken` is permitted when `scope == "paroki"` and `checkin_enabled == true` so the SPA can render the event title, schedule, and sign-in prompt when a parishioner scans a venue QR poster before logging in; sensitive fields (`description`, `locationUrl`, `coverUrl`, `maxCapacity`, `remainingSlots`) are redacted to `nil` until an active member of `event.ParokiID` authenticates.

*   `GET /api/public/events/:shareToken` -> `200 { data: PublicEventResponse }`.
*   `POST /api/public/events/:shareToken/register` -> `PublicRegisterRequest` (invalid E.164 phone or `@`/`:` returns `422 VALIDATION_ERROR`) -> `201` or `200 { data: PublicRegisterResponse }`. Rejects with `403 EVENT_PUBLIC_GUEST_DISABLED` when `scope != "terbuka"`.
*   `GET /api/public/events/:shareToken/status/:statusToken` -> `200 { data: PublicGuestStatusResponse }` (verifies HMAC signature bound to `event.ID` and looks up `event_guests` by `(id, event_id)`).
*   `POST /api/public/events/:shareToken/self-checkin` -> `PublicSelfCheckinRequest` -> `200 { data: PublicSelfCheckinResponse }`:
    *   Verifies `v` HMAC against `(event.ID, event.VenueSecretVersion)` and open check-in window.
    *   If `authx.Principal` is present and `ticketCode` is omitted: verifies active parish membership via `s.repo.IsParokiTenantMember(ctx, event.ParokiID, principal.UserID)` (`403 EVENT_FORBIDDEN` if not a member) and active `going` RSVP (`409 EVENT_RSVP_NOT_GOING` if absent/not `going`).
    *   If `authx.Principal` is absent and `ticketCode` is omitted: returns `422 VALIDATION_ERROR`.
    *   Otherwise verifies normalized `ticketCode` for an `approved` guest (`409 EVENT_GUEST_NOT_APPROVED` if `pending`, `403 EVENT_GUEST_REJECTED` if `rejected`).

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
| `EVENT_PUBLIC_GUEST_DISABLED` | `errx.KindForbidden` | `403` | Public registration attempted when `scope != "terbuka"`, or walk-in attempted when `scope == "organisasi"` |
| `EVENT_VENUE_QR_PRIVATE` | `errx.KindValidation` | `422` | `GET /venue-qr` or `POST /venue-qr/rotate` called on `scope = "organisasi"` event |

### Dependencies

*   `internal/platform/crypt` (new `Cipher.Sign` / `Cipher.Verify` HMAC-SHA256 helpers using a dedicated HKDF `signKey`)
*   `internal/platform/gowa` (`NormalizeJID` after rejecting `@`/`:` for E.164 phone storage; `SendMessage` for WhatsApp ticket links)
*   `internal/platform/mailx` (`Mailer.Send` for plain-text email ticket links)
*   [User (`user`)](./user.md) (`AuthenticateMiddleware`, `users` table join on check-in search/export)
*   [Organization (`org`)](./org.md), [Tenant (`tenant`)](./tenant.md), and [Liturgi (`liturgi`)](./liturgi.md) (membership/admin checks, active-tenant check, `tenants.timezone`, `CreateJadwal`/`enrichJadwal` scope alignment)
*   `ui/package.json`: `uqr` (existing QR SVG renderer; native browser `BarcodeDetector` + manual `ticketCode` / USB HID scanner input; no new frontend packages in v1).

### Frontend Routes

*   `ui/app/features/event/routes.ts` (inside `RequireAuth` + `AppShell`): `/event/:eventId/checkin` (dedicated tabs: `Scan`, `Tamu`, `Walk-In`, `Kehadiran`), `/event/:eventId/checkin/poster` (printable venue QR), and ticket QR card on `EventDetailPage.tsx` (`/event/:eventId`).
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

*   **Pros**: Smaller initial scope; no in-app ticket QR needed for parishioners.
*   **Cons**: Parishes cannot track actual attendance for internal parish/org events, and event staff must manage two separate attendance workflows.
*   **Reason for Rejection**: Internal `going` RSVPs and public guests share a unified check-in flow and attendance report.

### Alternative D: Backend-Generated QR PNG Attachments via Email and WhatsApp

*   **Pros**: Attendees see a QR image directly in email/WhatsApp without opening a link.
*   **Cons**: `internal/platform/mailx` supports plain-text SMTP only, and `go.mod` has no QR image library.
*   **Reason for Rejection**: Deferred (`ponytail:`): sending a plain-text status/ticket URL via `gowa` and `mailx` and rendering QR codes client-side in React avoids new Go dependencies and MIME attachment plumbing.

### Alternative E: Bundling a Pure-JS QR Decoder (`jsqr`) in v1

*   **Pros**: Enables in-browser camera QR scanning on iOS Safari and Firefox where `BarcodeDetector` is unavailable.
*   **Cons**: `jsqr` is unmaintained (last release 2021) and adds bundle weight for a workflow already covered by Android/Chrome `BarcodeDetector`, manual 6-character `ticketCode` / USB HID input, and printed venue QR self check-in via native OS cameras.
*   **Reason for Rejection**: Deferred (`ponytail:`) in v1 to follow the Lazy Dev native-platform ladder; evaluate a maintained WASM/JS decoder only if iOS Safari staff camera scanning becomes a hard requirement.

## Non-Functional Requirements

*   **Performance & Scale**: Target ceiling is <= 2,000 attendees per event with < 150ms p95 check-in scan latency and batched streaming CSV export (500 rows/page) so memory stays bounded.
*   **Security & Concurrency**: Enforce the tenant-isolation, HKDF key separation, PII redaction, CSV formula escaping, and transactional advisory-lock invariants defined in *Security, Capacity & Delivery Rules* above.
*   **Rollout & Migration**:
    *   Replacing `events.visibility` (`public | private`) with `events.scope` (`organisasi | paroki | terbuka`, default `paroki`) is a **breaking schema change** requiring a mandatory data backfill before dropping `visibility`: `UPDATE events SET scope = CASE WHEN visibility = 'private' THEN 'organisasi' ELSE 'paroki' END`.
    *   Because Atlas `local`/`ci` skips `drop_column` and `drop_index` ([Root Blueprint](../../EGM.md)), the human-authored release SQL migration in `migrations/` must explicitly add `scope`, backfill existing rows, replace index `(paroki_id, visibility, status, start_at)` with `(paroki_id, scope, status, start_at)`, and drop `visibility`.
    *   All check-in columns (`checkin_enabled`, `require_approval`, `venue_secret_version`) have defaults (`false`, `true`, `1`) or are nullable (`max_capacity`, `share_token`), requiring no additional backfill.

## Risks & Mitigations

*   **Static Printed Venue QR Sharing**: Anyone at the venue can photograph the entrance QR and send it to a remote friend, or attempt `ticketCode` enumeration against `/self-checkin`. *Mitigation*: Require a valid `going` session (with active `tenant_members` check) or `ticketCode` on `self-checkin`, enforce the check-in window, apply per-`(IP, shareToken)` failure-only rate limiting (`20 failures / 5 min`), and allow admins to rotate `venue_secret_version` to invalidate leaked posters.
*   **Unconfigured `gowa` or `mailx` / Empty `APP_PUBLIC_URL`**: A parish may not have WhatsApp, SMTP, or `APP_PUBLIC_URL` configured, or a guest may omit email. *Mitigation*: Skip dispatch with a warning log when `APP_PUBLIC_URL` is empty or no channel is configured, dispatch asynchronously via a bounded worker pool without rolling back DB approval, fall back to relative venue QR URLs when `APP_PUBLIC_URL` is empty, and always provide the status link on registration and in `localStorage`.
*   **In-Memory Rate Limiter Behind Ingress / Multi-Replica**: Per-process rate limiters do not share counters across replicas and depend on trusted proxy headers (`c.IP()`). *Mitigation*: Rely on ingress proxy headers, `60 req/min` per-IP headroom on `POST /register`, failure-only limiting on `/self-checkin`, and DB partial unique indexes to block duplicate registrations; switch to a Redis-backed limiter when scaling past 1 replica (`ponytail:`).
*   **Capacity Exhaustion on Auto-Approved Public Events**: Setting `require_approval = false` alongside `max_capacity` lets automated submissions with synthetic E.164 phone numbers consume slots. *Mitigation*: Keep `require_approval = true` (the default) whenever `max_capacity` is configured on public events so only admin-approved guests consume slots.
*   **Parish-Wide (`org_id == nil`) Scanner Least-Privilege**: On parish-wide events without an owning organization, only `tenant:paroki-admin` (and `liturgi:admin` for `jenis == "misa"`) can scan check-ins, which would force granting parish-admin rights to entrance volunteers. *Mitigation*: Recommend creating volunteer-staffed public seminars under a hosting organization (`org_id != nil`) so active `org:member` volunteers can scan with PII redacted (`ponytail:` add per-event scanner assignment only if parishes need unorganized volunteer pools).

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
*   [User (`user`)](./user.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Phase 1: Schema & Ent Client

#### 1. `ent/schema/event.go` (Modify)

*   **Type / Scope**: Entgo Schema
*   **Proposed Changes**:
    *   Replace `visibility` (`public | private`) with `scope` (`field.Enum("scope").Values("organisasi", "paroki", "terbuka").Default("paroki")`) and update composite index `(paroki_id, visibility, status, start_at)` to `(paroki_id, scope, status, start_at)`.
    *   Add `checkin_enabled` (`field.Bool("checkin_enabled").Default(false)`), `require_approval` (`field.Bool("require_approval").Default(true)`), `max_capacity` (`field.Int("max_capacity").Optional().Nillable()`), `share_token` (`field.String("share_token").Optional().Nillable()`, partial unique index via `index.Fields("share_token").Unique().Annotations(entsql.IndexWhere("share_token IS NOT NULL AND deleted_at IS NULL"))`), and `venue_secret_version` (`field.Int("venue_secret_version").Default(1)`).
    *   Add cascade edges: `edge.To("guests", EventGuest.Type).Annotations(entsql.OnDelete(entsql.Cascade))` and `edge.To("checkins", EventCheckin.Type).Annotations(entsql.OnDelete(entsql.Cascade))`.

#### 2. `ent/schema/event_guest.go` (Create)

*   **Type / Scope**: Entgo Schema
*   **Proposed Changes**:
    *   Define `EventGuest` with `entsql.Annotation{Table: "event_guests"}`, `IDMixin`, `AuditMixin` (omitting `SoftDeleteMixin`, matching `EventRSVP`), and inverse edge `edge.From("event", Event.Type).Ref("guests").Field("event_id").Unique().Required()`.
    *   Add fields: `paroki_id` (`UUID`), `event_id` (`UUID`), `name` (`String().NotEmpty()`), `phone` (`String().Optional().Nillable()`), `email` (`String().Optional().Nillable()`), `status` (`Enum("pending", "approved", "rejected").Default("pending")`), `source` (`Enum("public", "walk_in")`), `ticket_code` (`String().NotEmpty()`), `approved_by` (`UUID().Optional().Nillable()`), `approved_at` (`Time().Optional().Nillable()`), `last_notified_at` (`Time().Optional().Nillable()`), `rejection_reason` (`String().Optional().Nillable()`).
    *   Add indexes: `index.Fields("paroki_id", "event_id")`, `index.Fields("event_id", "phone").Unique().Annotations(entsql.IndexWhere("phone IS NOT NULL"))`, `index.Fields("event_id", "email").Unique().Annotations(entsql.IndexWhere("email IS NOT NULL"))`, `index.Fields("event_id", "status", "created_at", "id")`, and `index.Fields("event_id", "ticket_code").Unique()`.

#### 3. `ent/schema/event_checkin.go` (Create)

*   **Type / Scope**: Entgo Schema
*   **Proposed Changes**:
    *   Define `EventCheckin` with `entsql.Annotation{Table: "event_checkins"}`, `IDMixin`, `AuditMixin` (omitting `SoftDeleteMixin`), and inverse edge `edge.From("event", Event.Type).Ref("checkins").Field("event_id").Unique().Required()`.
    *   Add fields: `paroki_id` (`UUID`), `event_id` (`UUID`), `user_id` (`UUID().Optional().Nillable()`), `guest_id` (`UUID().Optional().Nillable()`), `method` (`Enum("panitia_scan", "self_venue_qr", "desk_walk_in")`), `checked_in_by` (`UUID().Optional().Nillable()`), `checked_in_at` (`Time()`).
    *   Add indexes: `index.Fields("paroki_id", "event_id")`, `index.Fields("event_id", "user_id").Unique().Annotations(entsql.IndexWhere("user_id IS NOT NULL"))`, `index.Fields("event_id", "guest_id").Unique().Annotations(entsql.IndexWhere("guest_id IS NOT NULL"))`, and `index.Fields("event_id", "checked_in_at", "id")`.

#### 4. `ent/*` (Regenerate via `mise run ent`)

*   **Type / Scope**: Generated Ent Client
*   **Proposed Changes**: Regenerate Ent graph client, predicates, and schema hooks.

**Phase 1 Checkpoint**: `mise run ent` exits 0.

---

### Phase 2: Platform Crypt, Backend Feature, Wiring, MCP, Liturgi & Go Tests

#### 5. `internal/platform/crypt/crypt.go` & `internal/platform/crypt/crypt_test.go` (Modify)

*   **Type / Scope**: Platform Cryptography
*   **Proposed Changes**: Derive a dedicated 32-byte `signKey` in `New(...)` via `hkdf.Key` with info `"domus:crypt:sign:v1"` (isolated from `blindKey`). Add `Sign(domain, msg string) string` (HMAC-SHA256 framing `domain || 0x00 || msg`, encoded with `base64.RawURLEncoding`) and `Verify(domain, msg, sig string) bool` (`hmac.Equal`) on `*Cipher`, plus unit tests.

#### 6. `internal/event/config.go` (Modify)

*   **Type / Scope**: Feature Configuration
*   **Proposed Changes**: Replace `DefaultVisibility` (`"public"`) with `DefaultScope` (`"paroki"`).

#### 7. `internal/event/domain/dto.go` (Modify)

*   **Type / Scope**: Go Domain DTOs
*   **Proposed Changes**:
    *   Replace `Visibility` with `Scope` (`string` on `CreateEventRequest`, `EventResponse`, and `EventSearchFilter`; `*string` on `UpdateEventRequest`) with `validate:"omitempty,oneof=organisasi paroki terbuka"`.
    *   Add `CheckinEnabled`, `RequireApproval`, `MaxCapacity` (`validate:"omitempty,gte=1"`), `ClearMaxCapacity` (update only), `ShareToken`, `CanScanCheckin`, `CommittedCount`, and `CheckedInCount`.
    *   Add authenticated check-in/guest DTOs: `EventTicketResponse`, `GuestSearchFilter` (`Status` `validate:"omitempty,oneof=pending approved rejected"`), `GuestSearchRequest` (`Limit` `validate:"omitempty,min=1,max=100"`), `EventGuestResponse`, `RejectGuestRequest`, `WalkInCheckinRequest` (`Name` `required`, `Email` `omitempty,email`), `WalkInCheckinResponse`, `ScanCheckinRequest`, `ScanCheckinResponse`, `CheckinSummaryResponse`, `CheckinSearchRequest` (`Limit` `validate:"omitempty,min=1,max=100"`), `EventCheckinResponse`, `VenueQRResponse`.
    *   Add public event/check-in DTOs: `PublicEventResponse` (including caller fields `IsAuthenticated`, `IsParokiMember`, `MyRsvpStatus`, `MyCheckedInAt`), `PublicRegisterRequest` (`Name` `required`, `Phone` `required`, `Email` `omitempty,email`), `PublicRegisterResponse`, `PublicGuestStatusResponse`, `PublicSelfCheckinRequest` (`V` `required`), `PublicSelfCheckinResponse`.

#### 8. `internal/event/domain/errors.go` (Modify)

*   **Type / Scope**: Go Domain Sentinel Errors
*   **Proposed Changes**: Add sentinel errors: `ErrCapacityFull`, `ErrCheckinClosed`, `ErrRegistrationClosed`, `ErrRSVPNotGoing`, `ErrAlreadyCheckedIn`, `ErrGuestNotFound`, `ErrGuestNotApproved`, `ErrGuestRejected`, `ErrGuestConflict`, `ErrInvalidTicket`, `ErrPublicGuestDisabled`, `ErrVenueQRPrivate`.

#### 9. `internal/event/repo/event.go` (Modify)

*   **Type / Scope**: Go Storage Repository
*   **Proposed Changes**:
    *   Update `CreateEventInput`, `SearchEventsInput`, `UpdateEventInput`, `buildEventCreate`, and `UpdateEvent` to replace `Visibility` with `Scope` and persist `CheckinEnabled`, `RequireApproval`, `MaxCapacity`, `ClearMaxCapacity`, `ShareToken`, and `VenueSecretVersion`.
    *   Update `SearchEvents` (including its `UserScope` branch used by MCP `event_list`) and `HasPublicEventUsingPlace` to use `event.ScopeIn(event.ScopeParoki, event.ScopeTerbuka)` (`scope != organisasi`).
    *   Add `GetEventByShareToken` (joining `tenants` with `status == "active"` and `deleted_at IS NULL`).

#### 10. `internal/event/repo/rsvp.go` (Modify)

*   **Type / Scope**: Go Storage Repository
*   **Proposed Changes**:
    *   Support `UpsertRSVP` and `DeleteRSVP` within `WithTx` alongside check-in existence lookup for `EVENT_ALREADY_CHECKED_IN`.
    *   Reuse existing `IsParokiTenantMember` in `rsvp.go` for parish membership checks.
    *   `GetRSVPSummary` and `GetRSVPSummariesForEvents` count `CountActiveParokiTenantMembers` when passed `orgID == nil` (service callers pass `nil` whenever `ev.Scope != event.ScopeOrganisasi`).

#### 11. `internal/event/repo/checkin.go` (Create)

*   **Type / Scope**: Go Storage Repository
*   **Proposed Changes**:
    *   **Locking & writes**: `AcquireCapacityLock(ctx context.Context, eventID uuid.UUID) error` on `*Repository` using `SELECT pg_advisory_xact_lock($1, hashtext($2::text))` with `advisoryLockNamespaceCapacity = int32(2)` (matching `AcquireSeriesLock`), `EventGuest` CRUD (scoped by `(id, event_id, paroki_id)`), `UpdateGuestLastNotifiedAt`, and idempotent `CheckinUser` / `CheckinGuest` (enforcing `user_id` XOR `guest_id` in Go).
    *   **Reads & search**: `CountCommitted` (`going` RSVPs + `approved` guests), `CountCheckins`, `HasUserCheckin` / `HasGuestCheckin`, `GetCheckinSummary`, `SearchGuests` (keyset `(created_at DESC, id DESC)`), `SearchCheckins` (Ent `.Modify(func(s *sql.Selector) { ... }).Scan(ctx, &rows)` with `LEFT JOIN users` and `LEFT JOIN event_guests`, keyset `(checked_in_at DESC, id DESC)`, excluding PII columns from search query `q` when `!canManage`), and `ListCheckinsBatch` (Ent `.Modify(...)` keyset reader ordered `(checked_in_at ASC, id ASC)`, 500 rows/page for streaming CSV export).

#### 12. `internal/event/service/service.go` (Modify)

*   **Type / Scope**: Go Service Struct & Dependencies
*   **Proposed Changes**: Replace `Config.DefaultVisibility` with `Config.DefaultScope`, add `CheckinOpenBefore = 2 * time.Hour`, and add fields/setters for `cipher *crypt.Cipher`, `gowa *gowa.Client`, `mailer *mailx.Mailer`, `notifySem chan struct{}` (`cap = 8`), and `bgWG sync.WaitGroup` with `Shutdown(ctx context.Context) error` (reusing existing `publicURL` / `SetPublicURL`).

#### 13. `internal/event/service/event.go` (Modify)

*   **Type / Scope**: Go Business Logic
*   **Proposed Changes**:
    *   Validate `org_id != nil` when `scope == "organisasi"`; update `GetEvent` visibility guard (`row.Scope == event.ScopeOrganisasi && myRole == nil` -> `ErrForbidden`); update `validateEventPlace` and `validateExistingPlaceForPublicVisibility` to check `scope != "organisasi"` and emit field `"scope"`.
    *   Update `isSetlistOnlyUpdate` to check `req.Scope == nil` and all new check-in update fields.
    *   Pass `nil` as the denominator `orgID` to `GetRSVPSummary` and `GetRSVPSummariesForEvents` whenever `row.Scope != event.ScopeOrganisasi`.
    *   Generate `share_token` on create/update/`ExtendEventSeries` when `scope == "terbuka" || (scope == "paroki" && checkin_enabled)`, retaining existing `share_token` across toggles.
    *   Propagate `scope`, `checkin_enabled`, `require_approval`, and `max_capacity` (`ClearMaxCapacity`) in `applyTo: "future"` updates and clone them in `ExtendEventSeries`.
    *   Populate `CanScanCheckin` on `EventResponse`; populate `CommittedCount` and `CheckedInCount` on `GetEvent` only.

#### 14. `internal/event/service/rsvp.go` (Modify)

*   **Type / Scope**: Go Business Logic
*   **Proposed Changes**:
    *   Update `canCallerRSVP` so `scope == "paroki"` and `scope == "terbuka"` allow all active `paroki` `tenant_members` (even when `ev.OrgID != nil`), restricting `scope == "organisasi"` to active `org_id` members.
    *   Fix `SearchRSVPs` PII authorization: when `ev.OrgID != nil`, resolve `canManage` via `s.isOrgAdmin(ctx, p, *ev.OrgID)` instead of `ev.OrgID != nil`, preventing non-org parishioners from viewing or searching `Email`/`Phone` on org-hosted `paroki`/`terbuka` events.
    *   Pass `nil` as the denominator `orgID` to `GetRSVPSummary` whenever `ev.Scope != event.ScopeOrganisasi`.
    *   Check membership before acquiring `AcquireCapacityLock` in `UpsertRSVP` and `DeleteRSVP`; enforce `max_capacity` when transitioning to `going`; return `ErrAlreadyCheckedIn` when changing away from `going` or deleting an RSVP for an already checked-in user.

#### 15. `internal/event/service/checkin.go` (Create)

*   **Type / Scope**: Go Business Logic
*   **Proposed Changes**:
    *   Implement `crypt.Cipher` HMAC signing/verification for status tokens (`<guest_id>.<sig>`), user/guest QR payloads, and venue QR (`venue_secret_version` rotation, falling back to relative URL when `publicURL == ""`), returning an error if `cipher == nil`.
    *   Reject `@` and `:` in raw phone inputs before delegating to `gowa.NormalizeJID` and formatting canonical E.164 `+628...`.
    *   Generate 6-character `ticket_code` from alphabet `23456789ABCDEFGHJKLMNPQRSTUVWXYZ` with up to 5 collision retries; normalize lookup input via `strings.ToUpper(strings.TrimSpace(...))`.
    *   Enforce `canManage` vs. `canScanCheckin` RBAC (redacting `phone`/`email` when `!canManage`), check-in window (`[start_at - 2h, end_at]`), active `going` RSVP verification, and `AcquireCapacityLock` across all capacity-mutating and attendance paths (after membership checks).
    *   Implement duplicate registration matching (`phone` then `email`, `EVENT_GUEST_CONFLICT`, token-hijack omission), walk-in matching (`scope != "organisasi"`, auto-approve `pending`, idempotent `approved`, reject `rejected`), `rejection_reason = nil` on re-approval, and `scope` downgrade retention per *Security, Capacity & Delivery Rules*.
    *   Implement bounded async notification dispatch (`notifySem` `cap = 8`, tracked by `s.bgWG`, `context.WithoutCancel(ctx)` + `10s` timeout). Log a warning and skip dispatch if `publicURL == ""` or no channel is configured; update `last_notified_at` via a non-transactional repo call only if at least one channel send succeeds. Plain-text Indonesian copy:
        *   Subject (email): `"Tiket Acara: <event.Title>"`
        *   Body (email & WhatsApp): `"Halo <guest.Name>, pendaftaran Anda untuk <event.Title> (<tanggal/waktu>) telah dikonfirmasi. Lihat status dan QR tiket Anda di: <statusURL>"`

#### 16. `internal/event/handler/handler.go` (Modify)

*   **Type / Scope**: Go Fiber v3 Router Wiring
*   **Proposed Changes**: Mount authenticated check-in/guest/summary/CSV endpoints under `/events`. Mount `/public/events/:shareToken/...` inside `Handler.Register` with `stripTenantHeaders` (clearing `X-Keuskupan-Id` and `X-Paroki-Id`) followed by `authMW` (no `requireAuth`, no `requireTenant`). Attach Fiber `limiter` (`60 req/min per IP`, `LimitReached` returning `httpx.RateLimited("Terlalu banyak permintaan. Coba lagi nanti.")`) on `POST /register`.

#### 17. `internal/event/handler/event.go` (Modify)

*   **Type / Scope**: Go Fiber v3 Event Handlers
*   **Proposed Changes**: Update Swag `@Description` and handler comments from `visibility` (`public | private`) to `scope` (`organisasi | paroki | terbuka`).

#### 18. `internal/event/handler/checkin.go` (Create)

*   **Type / Scope**: Go Fiber v3 Authenticated Check-In Handlers & Swag Annotations
*   **Proposed Changes**: Implement methods on `*Handler` under `/api/events/:id` for `GET /ticket`, `POST /guests/search`, `POST /guests/:guestId/approve`, `POST /guests/:guestId/reject`, `POST /guests/walk-in`, `POST /checkins/scan`, `GET /checkins/summary`, `POST /checkins/search` (reusing `httpx.EncodeCursor(last.CheckedInAt, last.ID.String())` and `parseCursorAndLimit`), `GET /checkins/export.csv` (pre-stream auth/event/timezone validation + batched keyset streaming + formula-injection escaping), `GET /venue-qr`, and `POST /venue-qr/rotate`.

#### 19. `internal/event/handler/public_handler.go` (Create)

*   **Type / Scope**: Go Fiber v3 Public Event Handlers & Swag Annotations
*   **Proposed Changes**:
    *   Implement methods on `*Handler` for `GET /api/public/events/:shareToken`, `POST /api/public/events/:shareToken/register`, `GET /api/public/events/:shareToken/status/:statusToken`, and `POST /api/public/events/:shareToken/self-checkin`.
    *   Implement unexported `failureLimiter` (`sync.Mutex`, per-`(IP, shareToken)` sliding window of `20 failures / 5 min`, bounded map cap of 10,000 keys with expired-entry sweep on insert): pre-check before `SelfCheckin` (returning `httpx.RateLimited("Terlalu banyak permintaan. Coba lagi nanti.")` if exhausted) and record failures only when `errors.Is(err, domain.ErrGuestNotFound)` or `errors.Is(err, domain.ErrInvalidTicket)`.

#### 20. `internal/event/event.go` & `internal/app/domus.go` (Modify)

*   **Type / Scope**: Feature Facade & App Wiring
*   **Proposed Changes**:
    *   In `internal/event/event.go`: pass `DefaultScope: cfg.DefaultScope` to `service.New`; add `WithCrypt`, `WithGowa`, and `WithMailer` options (`WithPublicURL` already exists); expose `Shutdown(ctx context.Context) error` delegating to `f.service.Shutdown(ctx)`. No new check-in DTOs or sentinel errors need re-export on `internal/event/event.go` (no sibling feature consumes them).
    *   In `internal/app/domus.go`: hoist `var mailer *mailx.Mailer` out of the `if strings.TrimSpace(rc.cfg.SMTPHost) != ""` block so `event` can share it; pass `event.WithCrypt(rc.cipher)`, `event.WithGowa(gowaClient)`, and `event.WithMailer(mailer)` to `event.New(...)` (alongside existing `event.WithPublicURL(rc.cfg.PublicURL)`); call `eventFeature.Shutdown(drainCtx)` in `Serve`'s deferred shutdown block alongside `waCoordinator.Shutdown`.

#### 21. `internal/event/mcp.go` & `internal/liturgi/service/service.go` (Modify)

*   **Type / Scope**: MCP Tools & Cross-Feature Caller
*   **Proposed Changes**:
    *   In `internal/event/mcp.go`: replace `Visibility` with `Scope` on `MCPEvent`, `EventListInput`, `EventCreateInput`, and `EventUpdateInput`.
    *   In `internal/liturgi/service/service.go`: update `CreateJadwal` to pass `Scope: "paroki"` (`string`), and update `enrichJadwal` to populate `LiturgiJadwalResponse.Visibility` from `ev.Scope`.

#### 22. `internal/event/checkin_test.go`, `internal/event/service/checkin_test.go`, `internal/event/event_test.go`, `internal/event/mcp_test.go`, `internal/liturgi/liturgi_test.go`, & `internal/liturgi/mcp_test.go` (Create / Modify)

*   **Type / Scope**: Go Unit & API Tests (`testutil.ApiTestSuite`)
*   **Proposed Changes**:
    *   Update `event_test.go` (also passing a test `*crypt.Cipher` via `event.WithCrypt` in `EventFeatureSuite.SetupTest()`), `mcp_test.go`, `internal/liturgi/liturgi_test.go`, and `internal/liturgi/mcp_test.go` for `DefaultVisibility` -> `DefaultScope` and `visibility` -> `scope`.
    *   Create `internal/event/service/checkin_test.go` (service unit tests):
        *   **Capacity & RSVP**: shared `max_capacity` concurrency, `UpsertRSVP`/`DeleteRSVP`/`RejectGuest` returning `409 EVENT_ALREADY_CHECKED_IN`, org-hosted `paroki`/`terbuka` `canRsvp` + `totalActiveMembers` denominator, and `SearchRSVPs` PII redaction for non-org parishioners.
        *   **Guest lifecycle**: duplicate registration token-hijack protection and `EVENT_GUEST_CONFLICT`, phone validation rejecting `@`/`:`, `require_approval=false` auto-approval, idempotent `ApproveGuest` clearing `rejection_reason`, `scope` downgrade preserving existing approved guests.
        *   **Recurrence & guards**: `applyTo: "future"` + `ExtendEventSeries` `share_token` retention/generation, `isSetlistOnlyUpdate` guard, `409 EVENT_REGISTRATION_CLOSED`.
    *   Create `internal/event/checkin_test.go` (`package event_test`, reusing `EventFeatureSuite` helpers):
        *   **RBAC & tenant privacy**: `org:member` scan with PII redaction and `403` on CSV export, `tenant:paroki-admin` denied on org-owned events, cross-event `guestId` IDOR returning `404`, `paroki` public route redacting sensitive fields for anonymous callers, `404` for `organisasi`/inactive tenant on public routes, `403 EVENT_PUBLIC_GUEST_DISABLED` on `paroki` `/register` and `organisasi` `/walk-in`.
        *   **Check-in & venue QR**: `409 EVENT_CHECKIN_CLOSED` on `/ticket` and `/venue-qr` (including cancelled), `422 EVENT_VENUE_QR_PRIVATE`, `409 EVENT_GUEST_NOT_APPROVED` vs. `403 EVENT_GUEST_REJECTED`, venue QR signature and rotation invalidation.
        *   **Public HTTP & export**: stale `X-Paroki-Id` header stripped on public routes, optional-auth `self-checkin` via `IsParokiTenantMember` + `going` RSVP re-verification, `429` JSON envelope on `/register` and failure-only `/self-checkin`, and CSV formula escaping.

#### 23. `api/swagger.json` & `ui/app/shared/api/schema.d.ts` (Regenerate via `mise run api`)

*   **Type / Scope**: OpenAPI 3.1 Spec & TypeScript Schema
*   **Proposed Changes**: Regenerate OpenAPI 3.1 contract and TypeScript types from Swag annotations.

**Phase 2 Checkpoint**: `mise run api && mise run qc:api` exits 0.

---

### Phase 3: Frontend API, Model, Pages, i18n & Routes

#### 24. `ui/app/features/event/model.ts`, `ui/app/features/event/model.test.ts`, & `ui/app/features/event/components/RecurrenceScopeField.tsx` (Modify)

*   **Type / Scope**: Frontend Event Domain Model & Tests
*   **Proposed Changes**:
    *   Rename recurring `EventScope` to `EventApplyTo` (updating imports in `RecurrenceScopeField.tsx` and `EventDetailPage.tsx`), and replace `EventVisibility` / `visibilityMeta` with `EventScope` (`organisasi | paroki | terbuka`) / `scopeMeta`.
    *   Update `model.test.ts` to test `scopeMeta`, new `EVENT_ERRORS`, and the expanded `eventRoutes` path list.

#### 25. `ui/app/shared/i18n/locales/id.ts` (Modify)

*   **Type / Scope**: Frontend Localization (Bahasa Indonesia)
*   **Proposed Changes**: Keep existing recurrence keys (`event.scopeLabel`, `event.scopeSingle`, `event.scopeFuture`) untouched for `RecurrenceScopeField.tsx`. Replace `event.visibility*` keys with `event.eventScopeLabel`, `event.allEventScope`, `event.eventScopeOrganisasi`, `event.eventScopeParoki`, and `event.eventScopeTerbuka`; update `event.categoryVisibilityLabel` to `"Kategori & Jangkauan"`; add Bahasa Indonesia copy keys for the check-in dashboard, poster page, ticket card, and public registration/status/self-check-in pages.

#### 26. `ui/app/features/event/api/keys.ts`, `types.ts`, `errors.ts`, `queries.ts`, & `actions.ts` (Modify)

*   **Type / Scope**: Frontend TanStack Query & `openapi-fetch` Layer
*   **Proposed Changes**:
    *   Add `eventKeys` entries: `ticket(id)`, `guests(id, filter)`, `checkinSummary(id)`, `checkins(id, q)`, `venueQR(id)`, `publicEvent(shareToken)`, and `publicGuestStatus(shareToken, statusToken)`.
    *   Add queries: `useEventTicket`, `useEventCheckinSummary`, `useVenueQR`, `usePublicEvent`, `usePublicGuestStatus` (`useQuery` + `unwrap`), plus cursor-paginated `useEventGuests` and `useEventCheckins` (`useInfiniteQuery` + `unwrapMeta`).
    *   Add mutations and invalidations: `useApproveGuest` / `useRejectGuest` (invalidate `guests`, `checkinSummary`, `detail`), `useWalkInCheckin` / `useScanCheckin` (invalidate `guests`, `checkins`, `checkinSummary`, `detail`), `useRotateVenueQR` (invalidate `venueQR`), `usePublicRegister` (invalidate `publicEvent`), and `usePublicSelfCheckin` (invalidate `publicEvent`, `publicGuestStatus`, `ticket`).
    *   Add `EVENT_ERRORS` mappings for all 12 new error codes.

#### 27. `ui/app/features/event/pages/EventsPage.tsx`, `EventCreatePage.tsx`, `EventDetailPage.tsx`, & `ui/app/features/event/components/EventRsvpSection.tsx` (Modify)

*   **Type / Scope**: Existing Event SPA Pages & Components
*   **Proposed Changes**:
    *   In `EventsPage.tsx`: keep existing `?scope=mine` for `myOrgsOnly`, replace `?visibility=` with `?eventScope=` mapped to `filter.scope`, and render `scopeMeta`.
    *   In `EventCreatePage.tsx` and `EventDetailPage.tsx`: add `scope` selector and check-in controls (`checkinEnabled`, `requireApproval`, `maxCapacity`); map `PlacePicker`'s `visibility` prop via `visibility={scope === "organisasi" ? "private" : "public"}` without changing `PlacePicker.tsx`.
    *   In `EventDetailPage.tsx`: render the attendee ticket QR card (`uqr` SVG) in the `info` tab when `ev.checkinEnabled && ev.status === "scheduled" && ev.myRsvp?.status === "going"`; render a copyable public share link (`/e/${ev.shareToken}`) in the `info` tab when `ev.shareToken` is set; render the check-in dashboard link in the header action bar when `ev.canScanCheckin || ev.canManage`.
    *   In `EventRsvpSection.tsx`: update the member-count label condition from `ev.orgId` to `ev.scope === "organisasi"` so org-hosted `paroki`/`terbuka` events display `event.rsvpTotalParishMembers`.

#### 28. `ui/app/features/event/pages/EventCheckinPage.tsx` & `EventCheckinPosterPage.tsx` (Create)

*   **Type / Scope**: Authenticated Check-In SPA Pages
*   **Proposed Changes**:
    *   `EventCheckinPage.tsx`:
        *   Layout & accessibility: tabs (`Scan`, `Tamu`, `Walk-In`, `Kehadiran` via `locales/id.ts`), no modal dialogs or drawers (per the inline-UI rule in [Global Conventions](./conventions.md)), `>= 44x44px` touch targets, `text-base sm:text-sm` inputs, and an attendance summary bar refreshed via TanStack Query invalidation.
        *   Scanning & desk workflows: native `BarcodeDetector` camera scanner with manual `ticketCode` / USB HID scanner input, guest approval queue (`Tamu`), and walk-in form (`Walk-In`).
        *   Admin CSV export: authenticated `fetch` using `resolveApiUrl(`/api/events/${eventId}/checkins/export.csv`)` from `~/shared/api/serverUrl`, `X-Paroki-Id` from `getActiveParokiId()`, `getNativeAuthHeaders()`, and `credentials: "include"`, triggering a Blob download.
    *   `EventCheckinPosterPage.tsx`: printable venue QR poster (`uqr` SVG, prepending `window.location.origin` if `checkinUrl` is relative) with rotate button for `canManage`.

#### 29. `ui/app/features/event/pages/PublicEventPage.tsx`, `PublicGuestStatusPage.tsx`, & `PublicSelfCheckinPage.tsx` (Create)

*   **Type / Scope**: Public Event SPA Pages
*   **Proposed Changes**:
    *   Share `localStorage` key `domus:event:guest:${shareToken}` storing `{ statusToken, ticketCode, name }` with a clear/switch action for shared devices.
    *   `PublicEventPage.tsx` (`/e/:shareToken`): show public event info; render guest registration form when `scope == "terbuka"`, or a parishioner login link (`/login?redirect=${encodeURIComponent(`/e/${shareToken}`)}`) when `scope == "paroki"` and `!isAuthenticated`.
    *   `PublicGuestStatusPage.tsx` (`/e/:shareToken/status/:statusToken`): show registration status and render QR ticket (`uqr` SVG) when `status == "approved"` and `qrPayload` is present.
    *   `PublicSelfCheckinPage.tsx` (`/e/:shareToken/checkin?v=<sig>`): read caller state (`isAuthenticated`, `isParokiMember`, `myRsvpStatus`, `myCheckedInAt`) from `usePublicEvent(shareToken)` to offer a single-action check-in button for logged-in `going` parish members or link to `/login?redirect=${encodeURIComponent(`/e/${shareToken}/checkin?v=${sig}`)}`; for public guests, show saved `localStorage` guest name with a confirmation button plus a ticket-code switch control.

#### 30. `ui/app/features/event/routes.ts` & `ui/app/routes.ts` (Modify)

*   **Type / Scope**: React Router Route Config
*   **Proposed Changes**: Register `/event/:eventId/checkin` and `/event/:eventId/checkin/poster` in `ui/app/features/event/routes.ts`, and unauthenticated `/e/:shareToken`, `/e/:shareToken/status/:statusToken`, and `/e/:shareToken/checkin` in `ui/app/routes.ts` outside `RequireAuth`.

**Phase 3 Checkpoint**: `mise run qc:ui` exits 0.

---

### Phase 4: Design Docs & EGM Contracts

#### 31. `docs/designs/event.md` & `docs/designs/event_recurrence.md` (Modify)

*   **Type / Scope**: Design Documentation
*   **Proposed Changes**:
    *   `docs/designs/event.md`: update Non-Goals, `canRsvp` matrix, and `visibility` references to `scope` (`organisasi | paroki | terbuka`), cross-referencing `event_checkin.md`.
    *   `docs/designs/event_recurrence.md`: document `ExtendEventSeries` and `applyTo: "future"` propagation of `scope`, `checkin_enabled`, `require_approval`, `max_capacity`, and `share_token`, and remove the stale `checkin_override` reset note.

#### 32. Co-located Feature `EGM.md` Contracts (Modify)

*   **Type / Scope**: EGM Documentation
*   **Proposed Changes**: Update `internal/app/EGM.md`, `internal/platform/crypt/EGM.md`, `internal/event/EGM.md`, `internal/event/domain/EGM.md`, `internal/event/repo/EGM.md`, `internal/event/service/EGM.md`, `internal/event/handler/EGM.md`, `ui/app/EGM.md`, `ui/app/features/event/EGM.md`, `ui/app/features/event/api/EGM.md`, and `ui/app/features/event/pages/EGM.md`.

### Verification Plan

*   **Schema & Contract Generation**: `mise run ent && mise run api` must exit 0 and produce an empty `git diff` on re-run after committing generated files.
*   **Backend QC**: `mise run qc:api` (`gofmt`, `go vet`, linter, `govulncheck ./...`, `mise run check:env`, `go test -race ./...`).
*   **Frontend QC**: `mise run qc:ui` (`biome check ui/app`, `typecheck`, `bun test --cwd ui`, `mise run build:ui` / `react-router build`).
*   **Full QC**: `mise run qc` before final commit.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
