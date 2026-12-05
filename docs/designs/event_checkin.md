# Event Check-In & Public Guest Events (`event`)

*   **Author:** Anthonius
*   **Status:** Draft
*   **Date:** 2026-12-04

--------------------------------------------------------------------------------

## Overview

Event Check-In (`event_checkin`) extends [Event (`event`)](./event.md) with per-event capacity limits, attendance check-in, and unauthenticated public guest registration for open parish events such as seminars. Both internal parishioners (`going` RSVPs) and approved public guests share one QR check-in flow. Events can enable check-in, allow public guests via a shareable link, require manual admin approval, and enforce an optional `max_capacity`. At the venue, panitia can scan attendee QR tickets or register walk-ins, and attendees can self check-in using a printed, signed venue QR poster.

## The Problem

Today, [Event (`event`)](./event.md) requires an authenticated user with an active `paroki` membership (`AuthenticateMiddleware` + `RequireAuth` + `requireTenantMiddleware`), and explicitly excludes `max_capacity`, `guests_count`, and QR check-in workflows. Parishes and organizations cannot open seminars or public workshops to non-parishioners without creating Domus accounts first, cannot gate attendance via manual registration approval, and have no way to track actual venue attendance, prevent duplicate entry, or export check-in records.

## Goals

*   Support per-event toggles (`scope`: `organisasi` | `paroki` | `terbuka`, `checkin_enabled`, `require_approval`, `max_capacity`, `checkin_open_minutes_before`, and manual `checkin_override` status `auto | force_open | force_closed`).
*   Allow anonymous non-parishioners to view `scope = "terbuka"` event details and register via a shareable link (`/e/:shareToken`), deduplicated by normalized phone or email.
*   Provide an admin approval queue (`pending` -> `approved` | `rejected`) and auto-approval mode (`require_approval = false`) that activate the guest's QR ticket and dispatch the status/ticket URL via WhatsApp (`gowa`) and plain-text email (`mailx`).
*   Unify check-in across internal `going` RSVPs, approved public guests, and desk walk-ins via both panitia QR scanning and printable, HMAC-signed static venue QR self check-in.
*   Provide live attendance counts, cursor-paginated attendee/guest search (with PII redacted for non-admin scanners), and admin-only CSV export with spreadsheet formula-injection escaping.

## Non-Goals

*   Public guest registration on `scope = "organisasi"` or `scope = "paroki"` events (`organisasi` returns `404 EVENT_NOT_FOUND` on public routes; `paroki` returns `403 EVENT_PUBLIC_GUEST_DISABLED` on `/register`).
*   Backend PNG QR image generation or rich HTML/MIME email attachments (QR codes render client-side in React via `uqr`).
*   Paid ticketing, payment gateways, or assigned seat numbers.
*   Offline-first multi-device check-in sync (requires conflict resolution; deferred).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Public Guest Registration, Approval, and Ticket Delivery

*   **Given**: An event with `scope = "terbuka"`, `status = "scheduled"`, `end_at > now`, and an active share link `/e/:shareToken`.
*   **When**: An unauthenticated non-parishioner submits their name, phone, and optional email on `/e/:shareToken`. If `require_approval = true`, an `org:admin` (for org events) or `tenant:paroki-admin` / `liturgi:admin` (for parish events, `liturgi:admin` only when `jenis == "misa"`) later approves the registration.
*   **Then**: On submit, the guest receives a status link (`/e/:shareToken/status/:statusToken`) and their `statusToken` is saved in `localStorage`. When `require_approval = false` (or upon manual approval), `event_guests.status` becomes `approved` inside a transactional `max_capacity` lock, and Domus dispatches the active status/ticket URL via `gowa` and `mailx`, where the guest's QR ticket renders in-browser.

### CUJ 2: Panitia QR Scan and Desk Walk-In Check-In

*   **Given**: `checkin_enabled = true` and the check-in window is open (`now >= start_at - checkin_open_minutes_before` and `now <= end_at`, or `checkin_override == "force_open"`).
*   **When**: An authorized scanner (`org:admin` or active `org:member` for org events; `tenant:paroki-admin` or `liturgi:admin` when `jenis == "misa"` for parish events) scans an internal `going` user's in-app QR or an approved guest's QR on `/event/:eventId/checkin`, or an admin registers a walk-in at the desk.
*   **Then**: `event_checkins` records one attendance row per attendee (idempotent on re-scan, returning `alreadyCheckedIn: true` with original `checkedInAt`), updates live attendance counts, and enforces `max_capacity` for walk-ins.

### CUJ 3: Attendee Self Check-In via Printed Venue QR

*   **Given**: The panitia prints the signed venue QR poster from `/event/:eventId/checkin/poster` and places it at the seminar entrance.
*   **When**: An approved public guest or internal `going` user scans the printed venue QR with their phone camera during the open check-in window.
*   **Then**: The SPA opens `/e/:shareToken/checkin?v=<sig>`. Logged-in `going` users (verified as active members of `event.ParokiID`) check in with one tap via session auth; public guests check in automatically via their `localStorage` `statusToken` or by entering their 6-character `ticketCode`.

## Technical Plan (Architecture)

### High-Level Architecture

```text
Authenticated SPA (/event/:eventId, /checkin, /poster)     Public SPA (/e/:shareToken, /status/:tok, /checkin)
  │  HTTP JSON / CSV (Auth + requireTenantMiddleware)        │  HTTP JSON (Optional AuthenticateMiddleware, No Tenant Header)
  ▼                                                          ▼
internal/event/handler/handler.go (/api/events)            internal/event/handler/public_handler.go (/api/public/events)
  └──────────────────────────────┬───────────────────────────┘
                                 ▼
                      internal/event/service/
                        ├── ent/schema/event.go (check-in toggles, share_token, venue_secret_version, max_capacity)
                        ├── ent/schema/event_guest.go (public & walk-in registrations, hashed+encrypted tokens)
                        ├── ent/schema/event_checkin.go (unified attendance log for users & guests)
                        ├── stdlib crypto/hmac + crypto/sha256 (QR signatures & token hashes)
                        ├── internal/platform/crypt (Cipher.EncryptString/DecryptString for status_token_enc)
                        ├── internal/platform/gowa (NormalizeJID + SendMessage status/ticket URL dispatch)
                        └── internal/platform/mailx (plain-text SMTP status/ticket URL dispatch)
```

### Data Model & State

#### 1. `events` (`ent/schema/event.go` extensions)

*   `scope` (`enum`: `organisasi` | `paroki` | `terbuka`, default `paroki`; replaces `visibility` (`public | private`) and `allow_public_guest`):
    *   `organisasi`: requires `org_id != nil` (returns `422 VALIDATION_ERROR` if `org_id == nil`); visible and accessible only to members of `org_id`.
    *   `paroki`: parish-wide (`org_id == nil`) or org-hosted (`org_id != nil`) event visible to all authenticated `paroki` members; anonymous guest registration is disabled.
    *   `terbuka`: parish-wide or org-hosted event visible to all authenticated `paroki` members and open to unauthenticated public guests via `/e/:shareToken`.
*   `checkin_enabled` (`bool`, default `false`)
*   `require_approval` (`bool`, default `true`)
*   `max_capacity` (`*int`, nullable; validated `>= 1` when set; enforced across `going` RSVPs + `approved` `event_guests`)
*   `checkin_open_minutes_before` (`int`, default `120`, validated `0..1440`)
*   `checkin_override` (`enum`: `auto` | `force_open` | `force_closed`, default `auto`)
*   `share_token` (`*string`, 22-char URL-safe random token; partial unique index on `share_token` where `deleted_at IS NULL`; generated when `scope == "terbuka"` or (`scope == "paroki"` and `checkin_enabled = true`), freshly per occurrence on recurring series creation/extension, and backfilled on `UpdateEvent` whenever `(scope == "terbuka" || (scope == "paroki" && checkin_enabled)) && share_token == nil`; cleared to `nil` when transitioning to `organisasi` or when `paroki` disables `checkin_enabled`)
*   `venue_secret_version` (`int`, default `1`; incremented to invalidate printed venue QR posters)

#### 2. `event_guests` (`ent/schema/event_guest.go` new)

Mixins: `IDMixin`, `AuditMixin`.

*   **Fields**: `paroki_id` (`uuid.UUID`), `event_id` (`uuid.UUID`), `name` (`string`), `phone` (`*string`, empty string normalized to `NULL`, stored in E.164 `+628...` per `conventions.md` `G6`; `gowa.NormalizeJID` used only at WhatsApp dispatch time), `email` (`*string`, empty string normalized to `NULL`, `strings.ToLower(strings.TrimSpace(...))`), `status` (`enum`: `pending` | `approved` | `rejected`, default `pending`), `source` (`enum`: `public` | `walk_in`), `ticket_code` (`string`, 6-char Crockford-style uppercase `23456789ABCDEFGHJKLMNPQRSTUVWXYZ` with up to 5 collision retries), `status_token_hash` (`string`, SHA-256 hex for indexed lookup), `status_token_enc` (`string`, encrypted via `crypt.Cipher.EncryptString` so approval can decrypt and send the status URL), `approved_by` (`*uuid.UUID`), `approved_at` (`*time.Time`), `last_notified_at` (`*time.Time`, nullable; enforces 5-minute re-dispatch cooldown), `rejection_reason` (`*string`).
*   **Indexes**: `(paroki_id, event_id)`; partial unique `(event_id, phone)` where `phone IS NOT NULL`; partial unique `(event_id, email)` where `email IS NOT NULL`; `(event_id, status, created_at, id)`; unique `(event_id, ticket_code)`; unique `(status_token_hash)`.

#### 3. `event_checkins` (`ent/schema/event_checkin.go` new)

Mixins: `IDMixin`, `AuditMixin`.

*   **Fields**: `paroki_id` (`uuid.UUID`), `event_id` (`uuid.UUID`), `user_id` (`*uuid.UUID`, nullable), `guest_id` (`*uuid.UUID`, nullable), `method` (`enum`: `panitia_scan` | `self_venue_qr` | `desk_walk_in`), `checked_in_by` (`*uuid.UUID`, null for `self_venue_qr`), `checked_in_at` (`time.Time`, UTC).
*   **Indexes & Constraints**: `(paroki_id, event_id)`; partial unique `(event_id, user_id)` where `user_id IS NOT NULL`; partial unique `(event_id, guest_id)` where `guest_id IS NOT NULL`; `(event_id, checked_in_at, id)`; DB `CHECK` constraint enforcing `(user_id IS NOT NULL AND guest_id IS NULL) OR (user_id IS NULL AND guest_id IS NOT NULL)`.

### Security, Capacity & Delivery Rules

*   **Shared Capacity Lock**: `UpsertRSVP` (when transitioning a non-`going` or new RSVP to `going`), `RegisterGuest` (always acquires the transaction lock so duplicate `(event_id, phone)` / `(event_id, email)` checks and `require_approval == false` capacity checks are serialized; on `ent.IsConstraintError`, re-query the existing guest and return `200` `alreadyRegistered: true`), `ApproveGuest` (when transitioning from `pending`/`rejected` to `approved`), and `WalkInCheckin` (when creating or approving a guest) run inside `WithTx`, acquiring a `pg_advisory_xact_lock` keyed on `event.ID` using a dedicated `advisoryLockNamespaceCapacity = int32(2)` constant in `internal/event/repo/checkin.go` (distinct from `advisoryLockNamespaceEvent = int32(1)` in `internal/event/repo/event.go`, following the `Repository.AcquireSeriesLock` pattern) and checking `goingRSVPs + approvedGuests < max_capacity` (where `approvedGuests` counts `event_guests` with `status = 'approved'` across both `public` and `walk_in`, avoiding double-counting). Exceeding capacity returns `409 EVENT_CAPACITY_FULL`. Updating `note` on an existing `going` RSVP is allowed even when full; `ApproveGuest` on an already-`approved` guest is idempotent (`200`); lowering `max_capacity` via `UpdateEvent` is allowed without evicting existing attendees (blocking only new commitments).
*   **Duplicate Public Registration & Walk-In Matching**:
    *   On `POST /api/public/events/:shareToken/register`, deduplicate by normalized `phone` first, then `email`. If a match exists, do **not** return `statusToken` in the HTTP response (prevents ticket hijacking). Return `200` `PublicRegisterResponse { alreadyRegistered: true, status }` and, if `status` is `pending` or `approved` and `last_notified_at` is `nil` or older than `5m`, re-dispatch the decrypted status URL to the originally registered WhatsApp/email and update `last_notified_at`.
    *   On `POST /api/events/:id/guests/walk-in`, require an open check-in window (`409 EVENT_CHECKIN_CLOSED`). If normalized `phone` or `email` matches an existing guest (`phone` first): if `rejected`, return `403 EVENT_GUEST_REJECTED`; if `pending`, approve inside the `pg_advisory_xact_lock` capacity lock and check in (`201`); if `approved`, check in idempotently (`200`).
    *   `RejectGuest` (`POST /api/events/:id/guests/:guestId/reject`) returns `409 EVENT_ALREADY_CHECKED_IN` if an `event_checkins` row already exists for `guest_id`.
*   **Token & HMAC Format**:
    *   `statusToken`: 32 random bytes (`crypto/rand`, raw URL-safe base64). Stored hashed (`status_token_hash`) and encrypted (`status_token_enc`).
    *   Signatures use stdlib `crypto/hmac` + `crypto/sha256` keyed with a 32-byte subkey derived from `APP_SECRET` via Go stdlib `crypto/hkdf` (`hkdf.Key(sha256.New, secret, []byte("domus:event:checkin-hmac-salt:v1"), "domus:event:checkin-hmac:v1", 32)`, per `conventions.md` `G10`) and encoded with `base64.RawURLEncoding`. `app.ValidateStartupEnv` enforces `APP_SECRET >= 32` bytes at boot, and `event.New(...) *Feature` preserves its positional signature while check-in/guest service methods fail closed (returning an internal error) if the derived HMAC key is empty or `crypt.Cipher == nil`:
        *   User QR payload: `u:<event_id>:<user_id>:<sig>` where `sig = hmac("u:" + event_id + ":" + user_id)`
        *   Guest QR payload: `g:<event_id>:<guest_id>:<sig>` where `sig = hmac("g:" + event_id + ":" + guest_id)`
        *   Printed venue QR: `/e/:shareToken/checkin?v=<sig>` where `sig = hmac("v:" + event_id + ":" + itoa(venue_secret_version))`
*   **RBAC & PII Redaction**:
    *   `RegisterPermissions` keeps `PermEvents` and `PermRSVPs`; check-in authorization is enforced in service methods matching `event.md` boundaries:
        *   When `org_id != nil`: `org:admin` of `org_id` (`canManage`) can manage settings, approve/reject guests, rotate venue QR, register walk-ins, scan, view full PII, and export CSV. Active `org:member` of `org_id` (`canScanCheckin`) can scan QR codes and view live check-in status/names, but `phone` and `email` are redacted (`nil`) on `guests/search` and `checkins/search`, and approve/reject/walk-in/CSV export return `403 EVENT_FORBIDDEN`.
        *   When `org_id == nil`: `tenant:paroki-admin` (and `liturgi:admin` when `jenis == "misa"`) has full check-in management and CSV export access; `tenant:paroki-admin` does **not** bypass `org:admin` on org-owned events (`conventions.md` `G8`).
*   **Active RSVP Verification**: Both `POST /api/events/:id/checkins/scan` (for user QR or `userId`) and `POST /api/public/events/:shareToken/self-checkin` (for logged-in `going` users) re-verify `event_rsvps.status == "going"` at check-in time, returning `409 EVENT_RSVP_NOT_GOING` if absent or changed.
*   **Check-In Window & Registration Guards**:
    *   Check-in window is open when `checkin_enabled == true && status == "scheduled"` and (`checkin_override == "force_open"` or (`checkin_override == "auto"` and `now >= start_at - checkin_open_minutes_before` and `now <= end_at`)).
    *   `RegisterGuest` and `ApproveGuest` reject `status == "cancelled"` or `now > end_at` with `409 EVENT_REGISTRATION_CLOSED`.
*   **Recurring Series**: Existing recurring mutation `scope` (`single | future`) is renamed to `applyTo` (`single | future`, query `?applyTo=` / body `applyTo`) to avoid collision with `events.scope`. `applyTo: "future"` updates propagate `scope` (`organisasi` | `paroki` | `terbuka`) and check-in configuration toggles (`checkin_enabled`, `require_approval`, `max_capacity` including `clearMaxCapacity: true`, `checkin_open_minutes_before`, `checkin_override`) without touching `venue_secret_version`, `event_guests`, or `event_checkins`; existing non-nil `share_token` values are preserved, `share_token == nil` is backfilled per occurrence when `scope == "terbuka" || (scope == "paroki" && checkin_enabled)`, and `share_token` is cleared to `nil` when transitioning to `organisasi` (or `paroki` with `checkin_enabled = false`).
*   **Notification Dispatch**: On approval (manual or `require_approval = false`), `gowa.SendMessage` and `mailx.Mailer.Send` dispatch the clickable `/e/:shareToken/status/:statusToken` URL asynchronously/non-blocking so messaging outages do not roll back DB state.
*   **Rate Limiting & CSV Escaping**: Public endpoints `/register`, `/self-checkin`, and `/status/:statusToken` use Fiber `limiter` (10 requests/minute per `c.IP() + ":" + shareToken`). CSV export prefixes cells starting with `=`, `+`, `-`, `@`, `\t`, or `\r` with `'`.

### HTTP Endpoints & DTO Contracts

#### Event DTO Extensions (`internal/event/domain/dto.go`)

*   `CreateEventRequest` / `UpdateEventRequest`: replace `Visibility` (`public | private`) and `AllowPublicGuest` with `Scope *string` (`validate:"omitempty,oneof=organisasi paroki terbuka"`); rename recurring `Scope` (`single | future`) to `ApplyTo string` (`validate:"omitempty,oneof=single future"`); add `CheckinEnabled *bool`, `RequireApproval *bool`, `MaxCapacity *int` (`validate:"omitempty,min=1"`), `ClearMaxCapacity *bool` (update only), `CheckinOpenMinutesBefore *int` (`validate:"omitempty,min=0,max=1440"`), `CheckinOverride *string` (`validate:"omitempty,oneof=auto force_open force_closed"`).
*   `EventResponse`: replace `Visibility` with `Scope string` (`organisasi | paroki | terbuka`); add `CheckinEnabled bool`, `RequireApproval bool`, `MaxCapacity *int`, `CheckinOpenMinutesBefore int`, `CheckinOverride string`, `ShareToken *string` (when `scope == "terbuka" || (scope == "paroki" && checkin_enabled)`), `CommittedCount int`, `CheckedInCount int`. Both `GetEvent` and `SearchEvents` populate `CommittedCount` and `CheckedInCount` (`SearchEvents` batches counts via `GROUP BY event_id` to avoid N+1 queries).

#### Check-In & Guest DTOs (`internal/event/domain/dto.go`)

*   `EventTicketResponse`: `{ qrPayload: string, status: "not_checked_in"|"checked_in", checkedInAt?: *time.Time }`.
*   `EventGuestResponse`: `{ id: uuid.UUID, eventId: uuid.UUID, name: string, phone?: *string, email?: *string, status: string, source: string, ticketCode: string, approvedAt?: *time.Time, rejectionReason?: *string, checkedInAt?: *time.Time, createdAt: time.Time }` (`phone`/`email` omitted when `!canManage`).
*   `EventCheckinResponse`: `{ id: uuid.UUID, eventId: uuid.UUID, attendeeType: "user"|"guest", userId?: *uuid.UUID, guestId?: *uuid.UUID, name: string, phone?: *string, email?: *string, source?: *string, method: string, ticketCode?: *string, checkedInBy?: *uuid.UUID, checkedInAt: time.Time }` (`phone`/`email` omitted when `!canManage`).
*   `CheckinSummaryResponse`: `{ totalCommitted: int, totalCheckedIn: int, maxCapacity?: *int, remainingSlots?: *int, byMethod: { panitiaScan: int, selfVenueQr: int, deskWalkIn: int }, pendingGuests: int }`.
*   `CheckinSearchResponse`: `{ summary: CheckinSummaryResponse, items: []EventCheckinResponse }`.

#### Authenticated (`/api/events/:id/...`, `AuthenticateMiddleware` + `RequireAuth` + `requireTenantMiddleware`)

*   `GET /api/events/:id/ticket` -> `200 { data: EventTicketResponse }` (for caller's `going` RSVP; returns `409 EVENT_CHECKIN_CLOSED` if `checkin_enabled == false`, or `409 EVENT_RSVP_NOT_GOING` if caller lacks an active `going` RSVP).
*   `POST /api/events/:id/guests/search` -> body `GuestSearchRequest { status?: string (omitempty,oneof=pending approved rejected), search?: string (omitempty,max=120), cursor?: string, limit?: int (omitempty,min=1,max=100) }` (sorted `(created_at DESC, id DESC)`; searches `name`, `ticket_code`, plus `phone`/`email` when `canManage`) -> `200` `httpx.List` (`[]EventGuestResponse` + `httpx.Meta`).
*   `POST /api/events/:id/guests/:guestId/approve` -> `200 { data: EventGuestResponse }` (returns `409 EVENT_CAPACITY_FULL` if full; idempotent if already `approved`).
*   `POST /api/events/:id/guests/:guestId/reject` -> body `RejectGuestRequest { reason?: string }` (`validate:"omitempty,max=500"`) -> `200 { data: EventGuestResponse }` (returns `409 EVENT_ALREADY_CHECKED_IN` if already checked in).
*   `POST /api/events/:id/guests/walk-in` -> body `WalkInCheckinRequest { name: string (required,min=2,max=120), phone?: *string, email?: *string (omitempty,email) }` -> `201 { data: WalkInCheckinResponse { guest: EventGuestResponse, checkin: EventCheckinResponse } }` (or `200` on idempotent re-check-in of an existing `approved` guest).
*   `POST /api/events/:id/checkins/scan` -> body `ScanCheckinRequest { qrPayload?: string, ticketCode?: string, userId?: *uuid.UUID, guestId?: *uuid.UUID }` (precedence: `qrPayload` -> `ticketCode` -> `userId`/`guestId`; at least one required) -> `200 { data: ScanCheckinResponse { checkin: EventCheckinResponse, alreadyCheckedIn: bool } }`.
*   `POST /api/events/:id/checkins/search` -> body `CheckinSearchRequest { method?: string (omitempty,oneof=panitia_scan self_venue_qr desk_walk_in), search?: string (omitempty,max=120), cursor?: string, limit?: int (omitempty,min=1,max=100) }` (sorted `(checked_in_at DESC, id DESC)` mapped to `httpx.Cursor.CreatedAt`) -> `200` `httpx.Envelope[CheckinSearchResponse]` with `Meta: &httpx.Meta{...}`.
*   `GET /api/events/:id/checkins/export.csv` -> admin-only (`canManage`) `text/csv; charset=utf-8`, `Content-Disposition: attachment; filename="event-<id>-checkins.csv"`. Columns: `Type,Name,Phone,Email,Source,Method,TicketCode,CheckedInAt` (timestamps formatted in `tenants.timezone` RFC3339).
*   `GET /api/events/:id/venue-qr` (`canManage` or `canScanCheckin`) -> `200 { data: VenueQRResponse { checkinUrl: string, venueSecretVersion: int } }` (`checkinUrl` is `s.publicURL + "/e/" + shareToken + "/checkin?v=" + sig`, or relative `/e/...` if `s.publicURL` is empty; returns `409 EVENT_CHECKIN_CLOSED` if `checkin_enabled == false` or `status == "cancelled"`, `422 EVENT_VENUE_QR_PRIVATE` if `scope == "organisasi"`).
*   `POST /api/events/:id/venue-qr/rotate` (`canManage` only) -> `200 { data: VenueQRResponse { checkinUrl: string, venueSecretVersion: int } }` (same `409`/`422` guards as `GET /venue-qr`).

#### Public (`/api/public/events/:shareToken/...`, Optional `AuthenticateMiddleware`, No `RequireAuth`, No `requireTenantMiddleware`)

All `/api/public/events/:shareToken/*` routes return `404 EVENT_NOT_FOUND` if the event is missing, soft-deleted, `scope == "organisasi"`, or `(scope == "paroki" && !checkin_enabled)`. Optional `AuthenticateMiddleware` ignores expired or invalid credentials and falls back to anonymous access rather than returning `401`.

*   `GET /api/public/events/:shareToken` -> `200 { data: PublicEventResponse }` (`id`, `title`, `description`, `location`, `locationUrl`, `coverUrl`, `startAt`, `endAt`, `timezone`, `scope`, `status`, `requireApproval`, `checkinEnabled`, `checkinOpen`, `maxCapacity`, `remainingSlots` (`*int`, `nil` if `maxCapacity == nil`, else `max(0, maxCapacity - committed)`); omits `note`, org members, and internal attachments).
*   `POST /api/public/events/:shareToken/register` -> body `PublicRegisterRequest { name: string (required,min=2,max=120), phone: string (required; invalid E.164 returns 422 VALIDATION_ERROR), email?: *string (omitempty,email) }` -> `201` or `200 { data: PublicRegisterResponse { alreadyRegistered: bool, status: "pending"|"approved"|"rejected", statusToken?: *string, ticketCode?: *string, qrPayload?: *string } }` (`statusToken`, `ticketCode`, and `qrPayload` populated on `201`, omitted on `200`). Rejects with `403 EVENT_PUBLIC_GUEST_DISABLED` when `scope != "terbuka"`.
*   `GET /api/public/events/:shareToken/status/:statusToken` -> `200 { data: PublicGuestStatusResponse { name: string, status: string, ticketCode: string, qrPayload?: *string, checkedInAt?: *time.Time } }`.
*   `POST /api/public/events/:shareToken/self-checkin` -> body `PublicSelfCheckinRequest { v: string (required), statusToken?: string, ticketCode?: string }`. Verifies `v` HMAC against `(event.id, event.venue_secret_version)` and open window. If `authx.Principal` is present in context and no `statusToken`/`ticketCode` is given, verifies active `tenant_members` membership via `Repository.IsParokiTenantMember(ctx, event.ParokiID, principal.UserID)` (`403 EVENT_FORBIDDEN` if not a member) and checks in caller's `going` RSVP (`409 EVENT_RSVP_NOT_GOING` if absent/not `going`); if `authx.Principal` is absent and both `statusToken` and `ticketCode` are omitted, returns `422 VALIDATION_ERROR`; otherwise requires `statusToken` or `ticketCode` for an `approved` guest. Returns `200 { data: PublicSelfCheckinResponse { attendeeName: string, checkedInAt: time.Time, alreadyCheckedIn: bool } }`.

### Errors & Edge Cases

| Code | `errx.Kind` | HTTP | Trigger |
| :--- | :--- | :--- | :--- |
| `EVENT_CAPACITY_FULL` | `errx.KindConflict` | `409` | `going` RSVP, `ApproveGuest`, `RegisterGuest` (`require_approval=false`), or walk-in reaches `max_capacity` |
| `EVENT_CHECKIN_CLOSED` | `errx.KindConflict` | `409` | `GET /ticket` or `venue-qr` when `checkin_enabled=false` or `status=cancelled`; or scan, walk-in, or self check-in when `checkin_enabled=false`, `status=cancelled`, or outside window/override |
| `EVENT_REGISTRATION_CLOSED` | `errx.KindConflict` | `409` | `RegisterGuest` or `ApproveGuest` attempted when `status=cancelled` or `now > end_at` |
| `EVENT_RSVP_NOT_GOING` | `errx.KindConflict` | `409` | `GET /ticket`, user QR scan, or authenticated `self-checkin` when caller/user does not hold an active `going` RSVP |
| `EVENT_ALREADY_CHECKED_IN` | `errx.KindConflict` | `409` | `RejectGuest` attempted for a guest who already has an `event_checkins` row |
| `EVENT_GUEST_NOT_FOUND` | `errx.KindNotFound` | `404` | Invalid `guestId`, `statusToken`, or `ticketCode` |
| `EVENT_GUEST_REJECTED` | `errx.KindForbidden` | `403` | Scan, walk-in, or self check-in attempted for a `rejected` or `pending` guest |
| `EVENT_INVALID_TICKET` | `errx.KindValidation` | `422` | Invalid/tampered `qrPayload` or venue `v` HMAC signature, or mismatched `event_id` |
| `EVENT_PUBLIC_GUEST_DISABLED` | `errx.KindForbidden` | `403` | Public registration attempted when `scope != "terbuka"` |
| `EVENT_VENUE_QR_PRIVATE` | `errx.KindValidation` | `422` | `GET /venue-qr` or `POST /venue-qr/rotate` called on `scope = "organisasi"` event |

### Dependencies

*   `internal/platform/crypt` (`Cipher.EncryptString` / `DecryptString` for `status_token_enc`)
*   `internal/platform/gowa` (`NormalizeJID` and `SendMessage` for WhatsApp ticket links)
*   `internal/platform/mailx` (`Mailer.Send` for plain-text email ticket links)
*   [Organization (`org`)](./org.md) & [Tenant (`tenant`)](./tenant.md) (membership/admin checks and `tenants.timezone`)
*   `ui/package.json`: `uqr` (existing QR SVG renderer); panitia camera scanner uses browser `BarcodeDetector` API with manual `ticketCode` / USB-scanner text input fallback (`ponytail:`, no new npm package).

### Frontend Routes

*   `ui/app/features/event/routes.ts` (inside `RequireAuth` + `AppShell`): `/event/:eventId/checkin` (scanner + approval queue + walk-in + attendance), `/event/:eventId/checkin/poster` (printable venue QR), and "My Ticket QR" card on `EventDetailPage.tsx` (`/event/:eventId`).
*   `ui/app/routes.ts` (outside `RequireAuth`): `/e/:shareToken`, `/e/:shareToken/status/:statusToken`, `/e/:shareToken/checkin`.

## Alternatives Considered

### Alternative A: Rotating TOTP Venue QR Code

*   **Pros**: Prevents someone from photographing an entrance QR and sharing it remotely.
*   **Cons**: Requires a powered live screen at every seminar entrance and breaks printed standee/poster workflows.
*   **Reason for Rejection**: Seminar venue QR codes will be printed on physical posters and standees. Mitigated instead via HMAC-signed URLs bound to `venue_secret_version` (rotatable if leaked) and check-in window enforcement.

### Alternative B: Overloading `event_rsvps` with Nullable `user_id`

*   **Pros**: Avoids adding a new `event_guests` table.
*   **Cons**: Breaks `ent/schema/event_rsvp.go` non-null `user_id` and `(event_id, user_id)` unique index invariants, complicates authenticated RSVP queries, and mixes approval state with RSVP `going | maybe | not_going`.
*   **Reason for Rejection**: Keeping `event_rsvps` strictly for authenticated users and isolating anonymous/walk-in guests in `event_guests` preserves existing RSVP invariants.

### Alternative C: Public-Only Check-In Flow (Internal Events Stay RSVP-Only)

*   **Pros**: Smaller initial scope; no in-app "My Ticket QR" needed for parishioners.
*   **Cons**: Parishes cannot track actual attendance for internal parish/org events, and panitia must manage two separate attendance workflows.
*   **Reason for Rejection**: Internal `going` RSVPs and public guests share one unified check-in flow and attendance report.

### Alternative D: Backend-Generated QR PNG Attachments via Email and WhatsApp

*   **Pros**: Attendees see a QR image directly in email/WhatsApp without opening a link.
*   **Cons**: `internal/platform/mailx` supports plain-text SMTP only, and `go.mod` has no QR image library.
*   **Reason for Rejection**: Deferred (`ponytail:`): sending a clickable status/ticket URL via `gowa` and `mailx` and rendering QR codes client-side in React avoids new Go dependencies and MIME attachment plumbing.

## Non-Functional Requirements

*   **Security & Privacy**: Public endpoints never expose internal `note`, org member lists, or private attachments. Guest `status_token` is stored hashed (`status_token_hash`) and encrypted (`status_token_enc`); attendee and venue QR payloads are HMAC-SHA256 signed using `APP_SECRET`. CSV exports escape formula-injection prefixes (`=`, `+`, `-`, `@`, `\t`, `\r`) and are restricted to `org:admin` (`org_id != nil`) and `tenant:paroki-admin` / `liturgi:admin` (`org_id == nil`); `phone`/`email` are redacted on `guests/search` and `checkins/search` for `!canManage`. Public endpoints are rate-limited per IP and `shareToken`.
*   **Concurrency & Integrity**: Capacity checks (`going` RSVPs + `approved` `event_guests` < `max_capacity`) run inside `WithTx` with `pg_advisory_xact_lock` keyed on `event.ID`. Check-in writes are idempotent via partial unique indexes on `(event_id, user_id)` and `(event_id, guest_id)`.
*   **Rollout & Backward Compatibility**: All new columns on `events` (`checkin_enabled`, `allow_public_guest`, `require_approval`, `checkin_open_minutes_before`, `checkin_override`, `venue_secret_version`) have safe defaults (`false`, `false`, `true`, `120`, `auto`, `1`) or are nullable (`max_capacity`, `share_token`), so existing `events` rows and `event_rsvps` flows require no backfill.

## Risks & Mitigations

*   **Static Printed Venue QR Sharing**: Anyone at the venue can photograph the entrance QR and send it to a remote friend. *Mitigation*: Require a valid `going` session (with active `tenant_members` check), `statusToken`, or `ticketCode` on `self-checkin`, enforce the check-in time window, and allow admins to rotate `venue_secret_version` to invalidate leaked posters.
*   **Unconfigured `gowa` or `mailx` / Missing Email**: A parish may not have WhatsApp or SMTP configured, or a guest may omit email. *Mitigation*: Dispatch notifications asynchronously without rolling back DB approval; the guest always has their `/e/:shareToken/status/:statusToken` link from registration and `localStorage`.
*   **In-Memory Rate Limiter Behind Ingress / Multi-Replica**: Fiber's in-memory `limiter` relies on `c.IP()` (requiring trusted proxy headers in Kubernetes) and does not share state across replicas. *Mitigation*: Document `ponytail:` upgrade path to Redis-backed limiter if Domus scales past 1 replica, and rely on DB partial unique indexes to block duplicate registrations.
*   **Capacity Exhaustion on Auto-Approved Public Events**: Setting `require_approval = false` alongside `max_capacity` lets unauthenticated bots with synthetic E.164 phone numbers exhaust capacity under the `10 req/min` per-IP+token rate limit. *Mitigation*: Keep `require_approval = true` (the default) whenever `max_capacity` is configured on public events so only admin-approved guests consume slots.

## Additional Resources

*   [Root Blueprint](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [API Response Standard](./api.md)
*   [Event (`event`)](./event.md)
*   [Event Recurrence (`event_recurrence`)](./event_recurrence.md)
*   [Organization (`org`)](./org.md)
*   [Tenant (`tenant`)](./tenant.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/event.go` (Modify)

*   **Type / Scope**: Entgo Schema
*   **Proposed Changes**: Replace `visibility` (`public | private`) with `scope` (`organisasi | paroki | terbuka`, default `paroki`), update `(paroki_id, visibility, status, start_at)` index to `(paroki_id, scope, status, start_at)`, add `checkin_enabled`, `require_approval`, `max_capacity`, `checkin_open_minutes_before`, `checkin_override`, `share_token`, `venue_secret_version` fields and partial unique index on `share_token` (`deleted_at IS NULL`), plus edges to `EventGuest` and `EventCheckin`.

#### 2. `ent/schema/event_guest.go` (Create)

*   **Type / Scope**: Entgo Schema
*   **Proposed Changes**: Define `EventGuest` entity with `IDMixin`, `AuditMixin`, normalized `phone` (E.164 `+628...`)/`email` (`""` -> `NULL`), `status` (`pending | approved | rejected`), `source` (`public | walk_in`), `ticket_code`, `status_token_hash`, `status_token_enc`, approval metadata, `last_notified_at`, `(paroki_id, event_id)` index, and partial unique indexes on `(event_id, phone)` and `(event_id, email)`.

#### 3. `ent/schema/event_checkin.go` (Create)

*   **Type / Scope**: Entgo Schema
*   **Proposed Changes**: Define `EventCheckin` entity with `IDMixin`, `AuditMixin`, nullable `user_id` and `guest_id`, `method` (`panitia_scan | self_venue_qr | desk_walk_in`), `checked_in_by`, `checked_in_at`, `(paroki_id, event_id)` index, partial unique indexes on `(event_id, user_id)` and `(event_id, guest_id)`, and XOR `CHECK` constraint.

#### 4. `ent/*` (Regenerate via `mise run ent`)

*   **Type / Scope**: Generated Ent Client
*   **Proposed Changes**: Regenerate Ent graph client, predicates, and schema hooks.

#### 5. `internal/event/domain/dto.go` & `internal/event/domain/errors.go` (Modify)

*   **Type / Scope**: Go Domain DTOs & Sentinel Errors
*   **Proposed Changes**: Replace `Visibility` with `Scope` (`organisasi | paroki | terbuka`) and rename recurring `Scope` (`single | future`) to `ApplyTo` on `CreateEventRequest`, `UpdateEventRequest` (`ClearMaxCapacity *bool`), `EventResponse`, and `EventSearchFilter`; add check-in fields, `EventTicketResponse`, `EventGuestResponse`, `EventCheckinResponse`, `CheckinSummaryResponse`, `CheckinSearchResponse`, `WalkInCheckinResponse`, `ScanCheckinResponse`, `VenueQRResponse`, `PublicEventResponse`, `PublicRegisterResponse` (shared `200`/`201` struct with optional `*string` fields), `PublicGuestStatusResponse`, `PublicSelfCheckinResponse`, and named request DTOs (`GuestSearchRequest`, `RejectGuestRequest`, `WalkInCheckinRequest`, `ScanCheckinRequest`, `CheckinSearchRequest`, `PublicRegisterRequest`, `PublicSelfCheckinRequest`); add sentinel errors (`ErrCapacityFull`, `ErrCheckinClosed`, `ErrRegistrationClosed`, `ErrRSVPNotGoing`, `ErrAlreadyCheckedIn`, `ErrGuestNotFound`, `ErrGuestRejected`, `ErrInvalidTicket`, `ErrPublicGuestDisabled`, `ErrVenueQRPrivate`).

#### 6. `internal/event/repo/checkin.go`, `internal/event/repo/event.go`, & `internal/event/repo/rsvp.go` (Create / Modify)

*   **Type / Scope**: Go Storage Repository
*   **Proposed Changes**: Implement `EventGuest` and `EventCheckin` persistence, cursor-paginated `SearchGuests` and `SearchCheckins`, batched `GROUP BY event_id` count queries for `SearchEvents`, transactional `pg_advisory_xact_lock` capacity counting (reusing `AcquireSeriesLock` pattern) across `event_rsvps` (`going`) and `event_guests` (`approved`), reuse `Repository.IsParokiTenantMember`, and idempotent check-in inserts.

#### 7. `internal/event/service/checkin.go`, `internal/event/service/event.go`, `internal/event/service/rsvp.go` (Create / Modify)

*   **Type / Scope**: Go Business Logic
*   **Proposed Changes**: Implement `scope == "organisasi"` `org_id != nil` validation, `scope` visibility filtering (`paroki` & `terbuka` visible to parish members; `organisasi` restricted to `org_id`), per-occurrence `share_token` generation (`terbuka`, or `paroki` with `checkin_enabled = true`), `applyTo: "future"` config propagation + `share_token` backfill/clearing, stdlib `crypto/hkdf` + `crypto/hmac` + `crypto/sha256` QR signing/verification, fail-closed runtime guard if HMAC key is empty or `crypt.Cipher == nil`, `crypt.Cipher` encryption/decryption for `status_token_enc`, `venue_secret_version` rotation, `canScanCheckin` vs `canManage` (with PII redaction on search), active `going` RSVP verification on scan/self-checkin, window checks, shared capacity enforcement on `UpsertRSVP` (`going`) / `RegisterGuest` (`require_approval=false`) / `ApproveGuest` (idempotent) / `WalkInCheckin`, and non-blocking `gowa.SendMessage`/`mailx.Mailer.Send` dispatch.

#### 8. `internal/event/handler/checkin.go`, `internal/event/handler/public_handler.go`, `internal/event/handler/handler.go` (Create / Modify)

*   **Type / Scope**: Go Fiber v3 Handlers & Swag Annotations
*   **Proposed Changes**: Mount authenticated check-in/guest/search/CSV endpoints under `/api/events/:id/...` (updating `PATCH`/`DELETE` recurring parameter from `scope` to `applyTo`) and public endpoints under `/api/public/events/:shareToken/...` (with optional `AuthenticateMiddleware`, Fiber `limiter` 10 req/min per `c.IP():shareToken`, and CSV formula-injection escaping).

#### 9. `internal/event/event.go` & `internal/app/domus.go` (Modify)

*   **Type / Scope**: Feature Facade & App Wiring
*   **Proposed Changes**: Add `event.Option` constructors (`WithGowa`, `WithMailer`, `WithCrypt`, `WithCheckinSecret`) in `internal/event/event.go` (preserving existing `event.New(...)` positional signature for tests), hoist `mailer` in `internal/app/domus.go` (`wireFeatures`), pass options into `event.New(...)`, and mount `/public/events` alongside `/events` inside `event.Feature.Register(api)`.

#### 10. `internal/event/handler/checkin_test.go` & `internal/event/service/checkin_test.go` (Create)

*   **Type / Scope**: Go Unit & API Tests (`testutil.ApiTestSuite`)
*   **Proposed Changes**: Test shared `max_capacity` concurrency, duplicate registration token-hijack protection, `require_approval=false` auto-approval, idempotent `ApproveGuest`, `org:member` scan + PII redaction vs CSV `403`, `tenant:paroki-admin` non-bypass on org events, private-event `404` on public endpoints, venue QR signature + rotation invalidation, optional-auth `self-checkin` via `IsParokiTenantMember`, `going` RSVP re-verification, walk-in duplicate handling, check-in window overrides, and CSV formula escaping.

#### 11. `api/swagger.json` & `ui/app/shared/api/schema.d.ts` (Regenerate via `mise run api`)

*   **Type / Scope**: OpenAPI 3.1 Spec & TypeScript Schema
*   **Proposed Changes**: Regenerate API contract and frontend types from updated Swag annotations.

#### 12. `ui/app/features/event/api/{keys,types,errors,queries,actions}.ts` (Modify)

*   **Type / Scope**: Frontend TanStack Query & `openapi-fetch` Layer
*   **Proposed Changes**: Add typed queries and mutations for `scope` (`organisasi | paroki | terbuka`), recurring `applyTo`, check-in settings, ticket QR, guest search/approval, walk-in, scan, attendance search, venue QR rotation, and public guest endpoints, plus `EVENT_ERRORS` mappings for all 10 error codes (`EVENT_CAPACITY_FULL`, `EVENT_CHECKIN_CLOSED`, `EVENT_REGISTRATION_CLOSED`, `EVENT_RSVP_NOT_GOING`, `EVENT_ALREADY_CHECKED_IN`, `EVENT_GUEST_NOT_FOUND`, `EVENT_GUEST_REJECTED`, `EVENT_INVALID_TICKET`, `EVENT_PUBLIC_GUEST_DISABLED`, `EVENT_VENUE_QR_PRIVATE`).

#### 13. `ui/app/features/event/pages/{EventCheckinPage,EventCheckinPosterPage,PublicEventPage,PublicGuestStatusPage,PublicSelfCheckinPage}.tsx` & `EventCreatePage.tsx` / `EventDetailPage.tsx` (Create / Modify)

*   **Type / Scope**: React Router v8 SPA Pages & Components
*   **Proposed Changes**: Add check-in/public toggles to `EventCreatePage.tsx` and `EventDetailPage.tsx` (`?edit=1`), "My Ticket QR" card (`uqr`) on `EventDetailPage.tsx`, full-page panitia `BarcodeDetector` + `ticketCode` scanner, approval queue, walk-in, and CSV export (`/event/:eventId/checkin`), printable venue QR poster (`/event/:eventId/checkin/poster`), and unauthenticated public routes (`/e/:shareToken`, `/e/:shareToken/status/:statusToken`, `/e/:shareToken/checkin`).

#### 14. `ui/app/features/event/routes.ts` & `ui/app/routes.ts` (Modify)

*   **Type / Scope**: React Router Route Config
*   **Proposed Changes**: Register `/event/:eventId/checkin*` in `ui/app/features/event/routes.ts` and unauthenticated `/e/:shareToken*` routes in `ui/app/routes.ts` outside `RequireAuth`.

#### 15. `docs/designs/event.md` & `docs/designs/event_recurrence.md` (Modify)

*   **Type / Scope**: Documentation
*   **Proposed Changes**: Update `event.md` Non-Goals and `visibility` / recurring `scope` references to cross-reference `event_checkin.md` (`scope: organisasi | paroki | terbuka` and `applyTo: single | future`).

#### 16. Co-located Feature `EGM.md` Contracts (Modify)

*   **Type / Scope**: EGM Documentation
*   **Proposed Changes**: Update `internal/event/EGM.md`, `internal/event/{domain,repo,service,handler}/EGM.md`, `ui/app/EGM.md`, and `ui/app/features/event/{EGM.md,api/EGM.md,pages/EGM.md}` to reflect the new check-in/guest contracts and public routes.

### Verification Plan

*   **Schema & Contract Generation**: `mise run ent && mise run api` (must exit 0 with clean generated diffs).
*   **Backend QC**: `mise run qc:api` (`gofmt`, `go vet`, linter, `govulncheck ./...`, `go test -race ./internal/event/...`).
*   **Frontend QC**: `mise run qc:ui` (`biome check ui/app`, `typecheck`, `bun test --cwd ui`, `vite build`).
*   **Full QC**: `mise run qc` before final commit.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
