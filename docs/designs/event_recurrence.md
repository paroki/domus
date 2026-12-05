# Event Recurrence (`event`)

*   **Author:** Anthonius Munthi
*   **Status:** Draft
*   **Date:** 2026-12-05

--------------------------------------------------------------------------------

## Overview

This document defines recurring event series in the Domus `event` feature. Domus stores recurring events as concrete rows in `events` linked by a shared `series_id`, generated in the parish's local timezone (`tenants.timezone`, keyed by `paroki_id`) up to 52 occurrences per operation.

It covers the pre-materialized series model, `applyTo: "single" | "future"` mutation and soft-delete behavior, monthly nth-weekday and multi-day weekly rules, month-end clamping (`29..31`), and on-demand series extension (`POST /api/events/:id/extend`, `event_extend` MCP tool, and `/event/:eventId/extend`).

## The Problem

Parishes and their internal organizations (youth groups, choirs, territorial communities, liturgical ministries) run recurring schedules that fixed-interval stepping cannot express:

1.  **Calendar-Relative Parish Schedules**: Liturgical and pastoral schedules often follow weekday-position rules (First Friday Mass, Second Sunday youth meeting, Last Saturday confession) or multiple weekdays per week (Tuesday and Thursday choir rehearsals). Fixed-interval stepping (`daily`, single-weekday `weekly`, or day-of-month `monthly`) cannot express these rules.
2.  **Month-End Date Drift**: Stepping monthly events via Go's `time.AddDate(0, idx*interval, 0)` overflows short months (`Jan 31 + 1 month` becomes `Mar 3` instead of `Feb 28`/`29`).
3.  **Year-Round Continuity Without Virtual `RRULE`s**: Domus pre-materializes each occurrence as a concrete row with its own UUID so `event_rsvps`, `liturgi_petugas` (liturgical minister assignments from [Liturgi (`liturgi`)](./liturgi.md)), per-occurrence `note`, `setlist_id` song assignments ([Cantus Setlist (`cantus`)](./cantus_setlist.md)), and reminder logs attach via foreign keys to concrete occurrences. Capping creation at 52 occurrences means a parish running a twice-weekly or multi-year schedule reaches the end of a series and must create a separate series unless on-demand extension exists.

The solution extends the pre-materialized `events` model with two structured recurrence columns (`recurrence_by_weekday` and `recurrence_week_of_month`), deterministic local-timezone date stepping with forward snapping and month-end clamping, and an explicit on-demand `extend` action that appends up to 52 new occurrences to an existing `series_id` without a background generator cron or virtual `RRULE` parser.

## Goals

*   Serve as the single source of truth for all `event` recurrence rules (removing duplicated recurrence specs from [Event (`event`)](./event.md)).
*   Preserve pre-materialized series rows (`series_id`, `recurrence_freq`, `recurrence_interval`, `recurrence_until`, `series_index`, `series_count`) with `MaxRecurrenceOccurrences = 52` per create or extend operation.
*   Support `monthly` nth-weekday recurrence (`weekOfMonth` in `1..4` or `-1` paired with a single `byWeekday` in `MO..SU`).
*   Support `weekly` multi-day recurrence (`byWeekday` subset of `MO..SU`, defaulting to `start_at`'s local weekday when omitted).
*   Snap occurrence 1 forward to the first date on or after `start_at` matching the pattern in `tenants.timezone`, and clamp day-of-month `29..31` to the target month's last day using the original base day.
*   Provide on-demand series extension via `POST /api/events/:id/extend` (`count` `1..52` or `until`, with optional `expectedSeriesCount` optimistic precondition), the `event_extend` MCP tool, and `/event/:eventId/extend` with count presets (`+4`, `+12`, `+26`, `+52`) plus custom `count` or `until` input; requests exceeding per-call or series row caps are rejected with `422 VALIDATION_ERROR` (`RECURRENCE_LIMIT_EXCEEDED`).
*   Standardize recurring mutation targeting on `applyTo: "single" | "future"` (`PATCH /api/events/:id` body `applyTo`, `DELETE /api/events/:id?applyTo=single|future`, renamed from legacy `scope` to avoid collision with `events.scope` in [Event Check-In (`event_checkin`)](./event_checkin.md)), preserving concurrency-safe monotonic `series_index`, `series_count` recomputation, and soft-delete date protection across extensions.
*   Accept `byWeekday` and `weekOfMonth` in `event_create` MCP tool inputs, resolving date-only `until` (`YYYY-MM-DD`) to end-of-day in parish local time.

## Non-Goals

*   Background auto-generation cron or rolling-horizon worker for recurring series.
*   Virtual on-the-fly RFC 5545 `RRULE` expansion or storing raw `RRULE` strings.
*   `yearly` recurrence frequency or sub-daily (`hourly`) intervals.
*   Changing `recurrence_freq`, `recurrence_interval`, `recurrence_by_weekday`, or `recurrence_week_of_month` on an existing series via `PATCH /api/events/:id`. A mistaken pattern is fixed by delete and recreate, which loses RSVPs, `liturgi_petugas` assignments, and notes on deleted occurrences.
*   Server-stored idempotency keys for `extend` (clients instead pass `expectedSeriesCount` for optimistic concurrency; without it, a retry appends another batch within `MaxSeriesActiveRows` and `MaxSeriesTotalRows`).
*   Automatic re-copying of per-occurrence `note`, `setlist_id`, RSVPs, `liturgi_petugas` assignments, or per-occurrence check-in/share tokens when extending a series.

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Parish Admin Creates a Monthly Nth-Weekday Mass Series (*Misa Jumat Pertama*)

*   **Given**: A `tenant:paroki-admin` or `liturgi:admin` is in an active parish with `tenants.timezone = "Asia/Makassar"`.
*   **When**: The admin submits `POST /api/events` (or calls `event_create` via MCP) with `jenis: "misa"`, `start_at: "2026-05-01T18:00:00+08:00"`, and `recurrence: { freq: "monthly", interval: 1, weekOfMonth: 1, byWeekday: ["FR"], count: 12 }`.
*   **Then**: The backend generates 12 pre-materialized rows sharing a new `series_id`, each scheduled on the first Friday of consecutive months at `18:00` local time with `series_index` `1..12` and `series_count = 12`, persisting `recurrence_week_of_month = 1` and `recurrence_by_weekday = ["FR"]`.

### CUJ 2: Organization Admin Creates a Multi-Day Weekly Rehearsal Series with Forward Snapping

*   **Given**: An active `org:admin` for a parish choir opens the event creation form with `start_at` set to Monday `2026-05-04T19:00:00+08:00`.
*   **When**: The admin selects `freq: "weekly"`, `interval: 1`, `byWeekday: ["TU", "TH"]`, and `count: 8`.
*   **Then**: Occurrence 1 snaps forward to Tuesday `2026-05-05T19:00:00+08:00` (the first matching date on or after `start_at`), preserving duration and relative `rsvp_deadline` offset, followed by Thursday `2026-05-07`, continuing across 4 weeks for 8 total rows.

### CUJ 3: Admin Extends an Existing Series On-Demand

*   **Given**: A choir weekly series has 8 occurrences ending `2026-05-28` (`series_index` `1..8`, where occurrence 8 was soft-deleted and occurrence 7 is the latest active row with a populated `note` and `setlist_id`).
*   **When**: The admin opens any occurrence of the series on `/event/:eventId`, clicks "Perpanjang Seri", and selects the "+12" count preset (or calls `POST /api/events/:id/extend` / `event_extend` MCP with `count` or `until`).
*   **Then**:
    *   The backend creates 12 new scheduled occurrences copying series-shared metadata and settings (organization ownership, title, type, description, location, place, media, `scope`, `checkin_enabled`, `require_approval`, `max_capacity`, RSVP settings, time-of-day, duration, and relative RSVP deadline offset) from occurrence 7, while generating a fresh per-occurrence `share_token`.
    *   Per-occurrence artifacts (`note`, `setlist_id`) from occurrence 7 are omitted on the new rows.
    *   New dates start strictly after `2026-05-28` (so deleted occurrence 8 is never recreated) and strictly in the future, continuing the series numbering from `9` and updating the active series total without sending bulk creation notifications.

### CUJ 4: Admin Edits or Soft-Deletes a Single Occurrence vs. Future Occurrences

*   **Given**: A recurring series has 12 active occurrences (`series_index` `1..12`).
*   **When**: The admin submits `PATCH /api/events/:id` on occurrence 5 with `applyTo: "future"` (updating `title` and shifting `start_at` by +1 hour) or `DELETE /api/events/:id?applyTo=future`.
*   **Then**:
    *   Occurrences `1..4` remain untouched.
    *   On `PATCH applyTo: "future"`: occurrences `5..12` receive the metadata update and wall-clock time shift (preserving each occurrence's local calendar date, or aborting atomically with `422 CROSSES_MIDNIGHT` if any row crosses midnight or changes calendar date).
    *   On `DELETE applyTo=future`: occurrences `5..12` are soft-deleted atomically while recomputing `series_count` on remaining active rows; soft-deleted tail dates act as a permanent watermark that `extend` cannot recreate.

## Technical Plan (Architecture)

### System Data Flow

```mermaid
flowchart TD
    UI["Web / Tauri UI (EventCreatePage, EventDetailPage, EventExtendPage)"] --> API["Fiber Handler (/api/events, /api/events/:id/extend)"]
    MCP["MCP Tools (event_create, event_extend)"] --> SVC
    API --> SVC["Event Service (CreateEvent, ExtendEventSeries, UpdateEvent, DeleteEvent)"]
    SVC --> STEP["Recurrence Date Stepper (tenants.timezone wall-clock)"]
    SVC --> REPO["Event Repository (Entgo + ParadeDB, pg_advisory_xact_lock)"]
    REPO --> DB[("events table (series_id, recurrence_*)")]
```

### Data Model (`ent/schema/event.go`)

Recurring events are stored as concrete rows in `events` (scoped to a parish tenant via `paroki_id`) with no separate `event_series` table.

| Column | Type | Constraints / Semantics |
| :--- | :--- | :--- |
| `series_id` | `uuid` (nullable, indexed) | Shared UUID linking all occurrences of a series; `NULL` for one-off events. |
| `recurrence_freq` | `enum(daily, weekly, monthly)` (nullable) | Recurrence frequency. |
| `recurrence_interval` | `int` (nullable) | Step interval `1..12` (default `1`). |
| `recurrence_by_weekday` | `JSONB []string` (nullable) | Canonical sorted uppercase weekday codes (`MO`, `TU`, `WE`, `TH`, `FR`, `SA`, `SU`). |
| `recurrence_week_of_month` | `int` (nullable) | Ordinal weekday position in month: `1..4` (1st–4th) or `-1` (last). |
| `recurrence_until` | `timestamptz` (nullable) | Inclusive UTC end bound when created or extended via `until` (`NULL` for `count`). Display-only for UI summaries; `extend` ignores it, leaves older rows unchanged, and `DELETE applyTo=future` may leave prior values stale. |
| `series_index` | `int` (nullable) | 1-based monotonic sequence index across the lifetime of `series_id` (reflects creation order, not chronological order after `applyTo: "single"` date edits). |
| `series_count` | `int` (nullable) | Count of active (non-deleted) rows currently in `series_id`. UI shows `series_index` as position and `series_count` as total; gaps after deletes are allowed (e.g., `#5/11`). |

### Cross-Field Validation Matrix (`422 VALIDATION_ERROR`)

All field validation errors below return HTTP `422` with top-level `error.code = "VALIDATION_ERROR"` and per-field `details[]` (`field`, `code`, `message`). Range checks on `count` run in the service layer (no struct-tag `min`/`max` validator) so violations emit `INVALID_RECURRENCE_COUNT` rather than generic `MIN`/`MAX` codes.

| Rule | Field (`create` / `extend`) | Validation | Field Error Code |
| :--- | :--- | :--- | :--- |
| `freq` | `recurrence.freq` | Must be `daily`, `weekly`, or `monthly` | `INVALID_RECURRENCE_FREQ` |
| `interval` | `recurrence.interval` | `1..12` (defaults to `1` when omitted/`0`) | `INVALID_RECURRENCE_INTERVAL` |
| End bound | `recurrence` / `extend` | Exactly one of `count` or `until` required | `INVALID_RECURRENCE_END` |
| `count` (create) | `recurrence.count` | `2..52` | `INVALID_RECURRENCE_COUNT` |
| `count` (extend) | `count` | `1..52` | `INVALID_RECURRENCE_COUNT` |
| `until` (< min) | `recurrence.until` / `until` | Produces `< 2` (create) or `< 1` (extend) dates | `INVALID_RECURRENCE_RANGE` |
| `until` (> max) | `recurrence.until` / `until` | Exceeds `52` occurrences per call, or (extend) future active rows (`start_at >= now`) exceed `MaxSeriesActiveRows = 260` or total rows exceed `MaxSeriesTotalRows = 1000` | `RECURRENCE_LIMIT_EXCEEDED` |
| `count` (series cap) | `count` | (extend) Requested `count` would exceed `MaxSeriesActiveRows = 260` future active rows (`start_at >= now`) or `MaxSeriesTotalRows = 1000` total rows | `RECURRENCE_LIMIT_EXCEEDED` |
| `daily` | `recurrence.byWeekday` / `recurrence.weekOfMonth` | Must be empty/nil | `INVALID_RECURRENCE_RULE` |
| `weekly` | `recurrence.weekOfMonth` / `recurrence.byWeekday` | `weekOfMonth` must be nil; `byWeekday` items in `MO..SU` (deduped, sorted Mon–Sun; nil or empty `[]` defaults to `start_at`'s local weekday) | `INVALID_RECURRENCE_RULE` / `INVALID_RECURRENCE_WEEKDAY` |
| `monthly` + `weekOfMonth` | `recurrence.weekOfMonth` / `recurrence.byWeekday` | `weekOfMonth` in `{1, 2, 3, 4, -1}` AND `len(deduped(byWeekday)) == 1` | `INVALID_RECURRENCE_WEEK_OF_MONTH` / `INVALID_RECURRENCE_WEEKDAY` |
| `monthly` without `weekOfMonth` | `recurrence.byWeekday` | Must be empty (uses day-of-month clamping) | `INVALID_RECURRENCE_RULE` |

### Deterministic Local-Timezone Stepper

Both series creation and extension use a single pure stepper that constructs every occurrence in the parish's local timezone (`tenants.timezone`, defaulting to `"Asia/Makassar"` per [Conventions](./conventions.md), with `UTC` only as a defensive fallback if zone loading fails). Local wall-clock time-of-day is preserved across DST transitions where the local time exists; nonexistent spring-forward times are normalized by Go's `time.Date` (Indonesian zones WIB/WITA/WIT observe no DST). Date-only `YYYY-MM-DD` parsing belongs strictly at API and MCP boundaries, never inside the stepper.

*   **Time-of-Day & Offsets**:
    *   **Create**: Occurrence 1 snaps forward to the first calendar date on or after `start_at` matching the rule. Every generated occurrence applies `end_at = occStart + duration` and (when `rsvp_deadline` is provided) `rsvp_deadline = occStart + rsvpOffset`, where `duration = base.end_at - base.start_at` and `rsvpOffset = base.rsvp_deadline - base.start_at`.
    *   **Extend**: Wall-clock time-of-day, duration, and relative `rsvp_deadline` offset come from `template` (the latest active row ordered by `start_at DESC, series_index DESC`), while `baseDay` and `interval > 1` phase come from the earliest row in the series (`anchor`, ordered by `series_index ASC, start_at ASC`, including soft-deleted rows).
*   **Extend Dual Threshold Guard (Uniform Across All Modes)**:
    *   Every candidate occurrence in extend mode must satisfy **both**:
        1.  **Calendar-date watermark**: candidate local calendar date is strictly after the local calendar date of `max(start_at)` across all rows in `series_id` (including soft-deleted rows), preventing date resurrection even when `template` time-of-day is later than a deleted row's time-of-day.
        2.  **Future timestamp guard**: candidate full timestamp is strictly after `now` in parish local time, ensuring lapsed series never generate past-dated occurrences while still allowing a future slot later today.
    *   The stepper jumps directly from the anchor to the threshold in O(1) using quotient/modular arithmetic rather than linearly iterating from a far-past anchor.
*   **Stepping Rules**:
    *   **`daily`**: Step calendar days from the anchor by multiples of `interval`.
    *   **`weekly`**: Align to the Monday of the anchor's week, step week blocks by `7 * interval` days, and emit canonical Monday-first `byWeekday` dates matching the create/extend threshold.
    *   **`monthly` (Day-of-Month Clamping)**: Retain the anchor's day-of-month (`1..31`) and clamp each stepped month to `min(baseDay, daysInTargetMonth)` (`Jan 31` -> `Feb 28`/`29` -> `Mar 31`), eliminating `time.AddDate` overflow drift.
    *   **`monthly` (Nth-Weekday)**: For each stepped month, locate the 1st–4th (`weekOfMonth` `1..4`) or last (`-1`) occurrence of `byWeekday[0]` and emit dates matching the create/extend threshold.
*   **Termination**: Stop after `count` dates, or at the first date after `until` in parish local time, probing up to 53 candidates so exceeding 52 occurrences triggers `422 RECURRENCE_LIMIT_EXCEEDED` rather than silently truncating.

### On-Demand Series Extension (`POST /api/events/:id/extend`)

*   **Route & Authorization**: `POST /api/events/:id/extend` is mounted under `/api/events` with no route-level permission middleware (matching `PATCH /api/events/:id`). The service enforces `canManageEvent` (`tenant:paroki-admin`, `liturgi:admin` for parish-wide `jenis == "misa"`, or active `org:admin` for organization-owned events) on both the target row `:id` and `template` loaded under the lock (`org_id` is immutable on `UpdateEventRequest`).
*   **Request Contract (`ExtendEventSeriesRequest`)**:
    *   `count` (`*int`, optional): `1..52`, mutually exclusive with `until`.
    *   `until` (`*time.Time`, optional): RFC3339 timestamp, mutually exclusive with `count`. Date-only MCP input resolves to end-of-day (`23:59:59.999999999`) in `tenants.timezone`; the UI converts date inputs to `T23:59:59` in `tenants.timezone`.
    *   `expectedSeriesCount` (`*int`, optional): Optimistic precondition checked against the active row count under the series lock; mismatch returns `409 SERIES_CHANGED` so retries and stale tabs cannot double-append. Without it, a retried call appends another batch up to `MaxSeriesActiveRows` and `MaxSeriesTotalRows`; the UI sends `event.seriesCount` and disables submit while pending.
*   **Response Contract (`ExtendEventSeriesResponse`)**:
    *   `seriesId` (`uuid`), `addedCount` (`int`), `seriesCount` (`int`, updated total active rows), and `events` (`[]EventResponse`, newly created occurrences ordered by `start_at ASC`).
*   **Status & Error Mapping**:
    *   `201 Created` on success.
    *   `403 EVENT_FORBIDDEN` if the caller fails `canManageEvent`.
    *   `404 EVENT_NOT_FOUND` if `:id` does not exist or is soft-deleted in the active `paroki_id` (verified both pre-lock and under the lock).
    *   `409 SERIES_CHANGED` if `expectedSeriesCount` does not match the current active row count under the lock.
    *   `422 EVENT_NOT_RECURRING` if `series_id == nil`, `recurrence_freq == nil`, or the series has no active rows under the lock.
    *   `422 VALIDATION_ERROR` for invalid `count`/`until`, exceeding 52 occurrences per call, or exceeding `MaxSeriesActiveRows = 260` future active rows (`start_at >= now`) or `MaxSeriesTotalRows = 1000` total rows (including past and soft-deleted; field detail code `RECURRENCE_LIMIT_EXCEEDED`).
*   **Transactional Execution**:
    1.  Look up `:id` in `paroki_id` to obtain `series_id` and validate non-nil recurrence metadata.
    2.  Open a single database transaction and acquire a transaction-scoped PostgreSQL advisory lock (`pg_advisory_xact_lock`) keyed on `series_id` before reading any mutable series state.
    3.  Under the lock: re-read target row `:id` (`404 EVENT_NOT_FOUND` if concurrently soft-deleted), load `template` (`ORDER BY start_at DESC, series_index DESC` across active rows), query `anchor` (`ORDER BY series_index ASC, start_at ASC`), `watermark` (`max(start_at)`), and `max(series_index)` across all rows (including soft-deleted), and count `active`, `futureActive` (`start_at >= now`), and `total` rows.
    4.  Verify `canManageEvent` on `:id` and `template`, enforce `expectedSeriesCount` (`409 SERIES_CHANGED`), compute `duration` and relative `rsvpOffset` from `template` (on a lapsed series a derived `rsvp_deadline` may fall in the past and is accepted as-is), and generate `1..52` new dates via the stepper.
    5.  Enforce `MaxSeriesActiveRows = 260` (against `futureActive + N`) and `MaxSeriesTotalRows = 1000` (against `total + N`).
    6.  Build `N` new rows cloning series-shared metadata and settings by category (organization ownership, title, type, description, location, `place_id`, media, `scope`, `checkin_enabled`, `require_approval`, `max_capacity`, RSVP settings), forcing `status = "scheduled"`, setting `created_by` to the caller's user ID, applying `rsvpOffset`, generating a fresh per-occurrence `share_token`, and omitting per-occurrence `note` and `setlist_id`. Sharing S3 media keys is safe because event mutations never delete underlying S3 objects. `place_id` is cloned verbatim and relies on existing read-time redaction/soft-delete handling in [Event (`event`)](./event.md).
    7.  Batch-insert new rows with `series_index` `maxIndex+1 .. maxIndex+N` (writing `recurrence_until` on the newly inserted rows only—not rewriting historical rows), update `series_count` across active rows in `series_id`, and skip bulk creation notifications.

### Series Mutation & Soft-Delete Semantics

*   **`PATCH /api/events/:id` (`applyTo: "single" | "future"`, default `"single"`)**:
    *   `"single"`: Updates only the targeted event row. When `start_at` or `end_at` changes on a series row, acquires the series advisory lock inside a transaction so it cannot race `extend` reading the watermark or anchor. Non-time single edits use standard `READ COMMITTED` updates.
    *   `"future"`: Acquires the series advisory lock inside a transaction and updates the targeted row plus all active rows in `series_id` with `start_at >= target.StartAt` (chronological `start_at`, not `series_index`, is intentional).
        *   Same-day time-of-day and duration shifts preserve each future occurrence's local calendar date in `tenants.timezone` (`newEndAt = newStartAt + targetDuration`). `PATCH applyTo: "future"` only permits same-day shifts: if any row's new `start_at` or `end_at` crosses midnight or changes its original local calendar date (including overnight events spanning midnight), the transaction aborts atomically with `422 CROSSES_MIDNIGHT` (top-level error code).
        *   When `start_at` shifts and `rsvpDeadline` is not explicitly set or cleared, each occurrence's existing non-nil `rsvp_deadline` shifts by the same delta.
        *   Series-shared check-in and visibility settings (`scope`, `checkin_enabled`, `require_approval`, `max_capacity` / `clearMaxCapacity`) propagate across future occurrences, while each occurrence retains its existing `share_token` (generating one only if missing on legacy rows) and `venue_secret_version`.
        *   Per-occurrence fields (`note`, `setlist_id`) stay per-instance unless explicitly sent. Recurrence pattern columns (`freq`, `interval`, `byWeekday`, `weekOfMonth`) are immutable via `PATCH`.
*   **`DELETE /api/events/:id?applyTo=single|future` (default `"single"`)**:
    *   Inside one transaction, acquires the series advisory lock when `series_id != nil`, soft-deletes (`deleted_at = now`) the targeted row (`single`) or target + future active rows (`future`), and recomputes `series_count` on remaining active rows. Soft-deleted rows stay in `events` as permanent date watermarks, while remaining rows keep their original `series_index`.

### MCP & Frontend Integration

*   **DTO & MCP Output**: Expose `recurrenceByWeekday` (`[]string`, `omitempty`) and `recurrenceWeekOfMonth` (`*int`, `omitempty`) on `EventResponse` and `MCPEvent`.
*   **MCP Tools**:
    *   Extend `event_create` recurrence input with `byWeekday` and `weekOfMonth`, resolving date-only `until` (`YYYY-MM-DD`) to end-of-day in `tenants.timezone`.
    *   Register `event_extend` (`eventId`, `count`, `until`, `expectedSeriesCount` -> `seriesId`, `addedCount`, `seriesCount`, `events`) with the same date-only `until` handling.
*   **Frontend (`ui/app/features/event/` & `ui/app/shell/`)**:
    *   Event creation form: Show weekday multi-select pills (`MO..SU`) for `weekly` (preventing deselection of the last selected pill) and a day-of-month vs. nth-weekday mode toggle for `monthly`, deriving defaults from `startAt` once populated.
    *   Event detail page (`ui/app/features/event/pages/EventDetailPage.tsx`): Display formatted recurrence summary and, when `event.seriesId && event.canManage`, a "Perpanjang Seri" link to `/event/:eventId/extend`.
    *   Extend series page (`/event/:eventId/extend`, `EventExtendPage.tsx`):
        *   Render inline empty-state guards on direct navigation when `!event.seriesId` or `!event.canManage`.
        *   Offer `+4`, `+12`, `+26`, `+52` presets plus custom `count` (`1..52`) or `until` date input.
        *   Submit with `expectedSeriesCount: event.seriesCount` while disabling submit controls during pending requests, and surface backend errors (including field-detail `RECURRENCE_LIMIT_EXCEEDED` and `SERIES_CHANGED`) via `resolveEventError`.

## Alternatives Considered

### Alternative A: Background Weekly / Rolling-Horizon Auto-Generator Cron

*   **Pros**: Keeps recurring series populated automatically without manual admin action.
*   **Cons**: Requires a background worker, cursor/lock coordination to avoid duplicate generation, and explicit pause/archive controls so discontinued seasonal activities do not keep generating unwanted future occurrences.
*   **Reason for Rejection**: Explicit `POST /api/events/:id/extend` (count presets, custom `count`/`until`) costs one admin click per batch and needs no background worker or pause lifecycle.

### Alternative B: Full RFC 5545 `RRULE` String Column and Parser

*   **Pros**: Expresses arbitrary recurrence rules (`BYSETPOS`, `BYYEARDAY`, `EXDATE`) in a single industry-standard string.
*   **Cons**: Adds a third-party `RRULE` parser dependency, duplicates or replaces existing `recurrence_freq` and `recurrence_interval` columns, and complicates field-level `422 VALIDATION_ERROR` reporting and UI form binding.
*   **Reason for Rejection**: Structured `recurrence_by_weekday` (JSONB `[]string`) and `recurrence_week_of_month` (`*int`) columns cover parish daily, weekly, and monthly patterns with Go stdlib calendar arithmetic and zero new dependencies.

### Alternative C: Reject Mismatched `start_at` with `422 VALIDATION_ERROR`

*   **Pros**: Guarantees the submitted `start_at` always equals occurrence 1 exactly.
*   **Cons**: Rejects UI form and MCP requests whenever an admin leaves `start_at` on today's date while selecting "1st Friday" or "Tuesday & Thursday", forcing manual calendar lookup before submission.
*   **Reason for Rejection**: Snapping occurrence 1 forward to the first matching date on or after `start_at` in `tenants.timezone` avoids manual calendar lookup.

### Alternative D: Virtual On-the-Fly Recurrence Expansion

*   **Pros**: No row multiplication in `events`; infinite schedule horizon without manual extension.
*   **Cons**: Occurrences have no concrete UUID rows until materialized on interaction, breaking foreign-key relations for `event_rsvps`, `liturgi_petugas`, per-occurrence `note`, `setlist_id`, and reminder delivery logs.
*   **Reason for Rejection**: Materializing at most 52 rows per call, capped at `MaxSeriesActiveRows = 260` future active rows and `MaxSeriesTotalRows = 1000` total rows, keeps each occurrence a first-class row at the cost of manual extension.

### Alternative E: Separate `event_series` Table

*   **Pros**: Holds the pattern, canonical anchor, and watermark once; eliminates `series_count` fan-out; prevents anchor/template drift through `applyTo: "single"` edits.
*   **Cons**: Needs a new table, migration and backfill of existing `series_id` rows, a second write path in every series mutation, and changes to existing flat recurrence columns.
*   **Reason for Rejection**: Existing series already store recurrence columns on `events` rows. Earliest-row anchoring plus `MaxSeriesTotalRows = 1000` bounds denormalization cost without a migration. Revisit if series exceed the cap or anchor edits become common.

### Alternative F: Row Lock or Unique Constraint Instead of Advisory Lock

*   **Pros**: `SELECT ... FOR UPDATE` on a series row or a unique `(series_id, series_index)` constraint needs no advisory-lock key convention.
*   **Cons**: Without a series table there is no single row to lock; a unique constraint alone only fails after computing dates, forcing retries, and does not protect `series_count` recomputation.
*   **Reason for Rejection**: `pg_advisory_xact_lock` serializes `extend`, `future` edits, time-changing `single` edits, and deletes on one key with no new schema. Using the 2-int `(namespace, hashtext(series_id::text))` form isolates the event feature (`advisoryLockNamespaceEvent = int32(1)` in `internal/event/repo/`) from other advisory-lock users; 32-bit `hashtext` collisions only cause benign contention with no deadlock.

## Non-Functional Requirements

*   **Security & Authorization**: `POST /api/events/:id/extend` and `event_extend` enforce tenant isolation (`paroki_id`) and write authorization (`tenant:paroki-admin`, `liturgi:admin` for parish-wide `jenis == "misa"`, or active `org:admin` for organization-owned events) on both row `:id` and `template`.
*   **Performance & Bounded Transactions**: Both `CreateEvent` and `ExtendEventSeries` cap inserts at `MaxRecurrenceOccurrences = 52` rows per call inside a single PostgreSQL transaction, with `MaxSeriesActiveRows = 260` future active rows (`start_at >= now`) and `MaxSeriesTotalRows = 1000` total rows (including past and soft-deleted rows). The `(paroki_id, series_id, start_at)` index covers `min`/`max(start_at)`, while `series_index` lookups scan the bounded `series_id` slice.
*   **Backward Compatibility & Rollout**: Both new columns (`recurrence_by_weekday`, `recurrence_week_of_month`) are nullable. Legacy recurring series with `NULL` values in both columns continue working (`weekly` defaults to the anchor row's local weekday; `monthly` uses day-of-month clamping, changing dates only for base days `29..31`). No backfill migration is required.

## Risks & Mitigations

*   **Concurrent Series Mutations**: Concurrent requests against the same `series_id` under PostgreSQL `READ COMMITTED` could read identical `max(start_at)` / `max(series_index)` values and produce duplicate dates or stale `series_count`. *Mitigation*: Acquire `pg_advisory_xact_lock` keyed on `series_id` at the start of `extend`, `PATCH applyTo: "future"`, time-changing `PATCH applyTo: "single"`, and series `DELETE` transactions.
*   **`baseDay`, Phase, Watermark & `applyTo: "single"` Edits**: Relying on the latest row's `start_at` for calendar math would clamp `31st`-of-month series to `28`/`30` or shift `interval > 1` phase. *Mitigation*: Query `anchor` (`ORDER BY series_index ASC, start_at ASC`) for `baseDay` and `interval` phase, `max(start_at)` for `watermark`, and `template` (`ORDER BY start_at DESC, series_index DESC`) for time-of-day, duration, `rsvpOffset`, and metadata. Accepted trade-offs: an `applyTo: "single"` date edit on `series_index = 1` shifts `baseDay`/`interval` phase; moving any row past the end via `applyTo: "single"` advances `max(start_at)` and skips intermediate dates on the next `extend`; and `PATCH`/`DELETE applyTo: "future"` (`start_at >= target.StartAt`) includes earlier-`series_index` rows moved forward via `applyTo: "single"`.
*   **Write Fan-Out on `series_count`**: `extend` and `DELETE` rewrite `series_count` on every active row in the series (also bumping `AuditMixin` `updated_at`/`updated_by` on historical rows). *Mitigation*: `MaxSeriesTotalRows = 1000` bounds locked transaction size (`MaxSeriesActiveRows = 260` caps future active rows), and `recurrence_until` is no longer rewritten on older rows. Upgrade trigger (`ponytail:`): move `series_count` to read-time `COUNT(*)` if series commonly exceed ~500 rows.
*   **Retried or Accidental `extend`**: A double-submit or agent retry without `expectedSeriesCount` appends another batch without notifying members. *Mitigation*: `expectedSeriesCount` optimistic check (`409 SERIES_CHANGED`), `MaxSeriesActiveRows` / `MaxSeriesTotalRows` caps, UI submit-disable while pending, and `seriesCount` returned in the response.
*   **Soft-Deleted Watermark, 1,000-Row Ceiling & No Undelete**: Soft-deleted occurrences remain in `events` so `extend` never resurrects deleted dates, and a daily series reaches `MaxSeriesTotalRows = 1000` in ~2.7 years (after which admins start a new series). *Mitigation*: `(paroki_id, series_id, start_at)` keeps watermark queries fast while `MaxSeriesTotalRows = 1000` bounds per-series scan/write cost. Accepted risk: `DELETE applyTo=future` cannot be undone via `extend` (admin must create new events or a new series).
*   **Notification Fan-Out & `place_id` Cloning**: `PATCH`/`DELETE applyTo: "future"` can update up to 260 future occurrences with per-occurrence notifications per [Event (`event`)](./event.md), and `extend` clones `place_id` verbatim. *Mitigation*: Accepted for initial rollout (`ponytail:` upgrade path—coalesce `applyTo: "future"` updates/deletes into one series-level summary notification per recipient if fan-out becomes an issue); read-time `populateEventPlace` ([Event (`event`)](./event.md)) already omits or redacts soft-deleted and private places on read.

## Additional Resources

*   [Event (`event`)](./event.md) — core event lifecycle, permissions, RSVP, S3 media, `.ics` export, and reminders.
*   [Event Check-In (`event_checkin`)](./event_checkin.md) — `events.scope` (`organisasi | paroki | terbuka`), recurring `applyTo` rename, and per-occurrence `share_token`.
*   [Liturgi (`liturgi`)](./liturgi.md) — `liturgi_petugas` minister assignments and `["liturgi"]` UI query cache dependencies.
*   [Cantus Setlist (`cantus`)](./cantus_setlist.md) — `events.setlist_id` reusable master setlists.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Core recurrence creation, stepping, `extend`, dual threshold guards, non-fan-out `recurrence_until`, and `applyTo` renaming are implemented in the codebase (`ent/schema/event.go`, `internal/event/`, `ui/app/features/event/`). The phases below record the implemented file contracts alongside the two remaining alignment deltas: adding `CROSSES_MIDNIGHT` Indonesian copy in `ui/app/features/event/api/errors.ts`, and cleaning up stale `scope` / `6 MCP Tools` references in `docs/designs/event.md`.

### Phase 1: Schema, Backend Recurrence Engine, MCP & Go Tests

#### 1. `ent/schema/event.go` & Generated `ent/*` (Modify / Generated)

*   **Type / Scope**: Entgo Database Schema & Generated Client.
*   **Proposed Changes**:
    *   Ensure nullable `recurrence_by_weekday` (`field.Strings("recurrence_by_weekday").Optional()`) and `recurrence_week_of_month` (`field.Int("recurrence_week_of_month").Optional().Nillable()`) are present on `Event.Fields()`.
    *   Run `mise run ent` to regenerate `ent/*`.

#### 2. `internal/event/domain/errors.go` (Modify)

*   **Type / Scope**: Go Feature Domain Errors.
*   **Proposed Changes**:
    *   Define sentinel errors:
        *   `ErrNotRecurring = errx.New(errx.KindValidation, "EVENT_NOT_RECURRING", "Event is not part of a recurring series.")`
        *   `ErrSeriesChanged = errx.Conflict("SERIES_CHANGED", "Event series has changed; refresh and try again.")`
        *   `ErrCrossesMidnight = errx.New(errx.KindValidation, "CROSSES_MIDNIGHT", "Rescheduling future series cannot cross midnight onto another calendar day.")`
    *   Keep field validation errors on `domain.ValidationError(field, code, message)`.

#### 3. `internal/event/domain/dto.go` (Modify)

*   **Type / Scope**: Go Feature Domain DTOs & Constants.
*   **Proposed Changes**:
    *   Define row cap constants `MaxRecurrenceOccurrences = 52`, `MaxSeriesActiveRows = 260`, and `MaxSeriesTotalRows = 1000`.
    *   Extend `EventRecurrenceInput` with `ByWeekday []string` (`json:"byWeekday,omitempty"`) and `WeekOfMonth *int` (`json:"weekOfMonth,omitempty"`).
    *   Extend `EventResponse` with `RecurrenceByWeekday []string` (`json:"recurrenceByWeekday,omitempty"`) and `RecurrenceWeekOfMonth *int` (`json:"recurrenceWeekOfMonth,omitempty"`).
    *   Define `ExtendEventSeriesRequest`:
        *   `Count *int` (`json:"count,omitempty"` — **no** `validate:"min=1,max=52"` struct tag so `Service.ExtendEventSeries` emits `INVALID_RECURRENCE_COUNT`).
        *   `Until *time.Time` (`json:"until,omitempty"`).
        *   `ExpectedSeriesCount *int` (`json:"expectedSeriesCount,omitempty"`).
    *   Define `ExtendEventSeriesResponse` (`SeriesID uuid.UUID`, `AddedCount int`, `SeriesCount int`, `Events []EventResponse`).
    *   Rename `UpdateEventRequest.Scope` (`json:"scope,omitempty"`) to `ApplyTo string` (`json:"applyTo,omitempty" validate:"omitempty,oneof=single future"`) alongside [Event Check-In (`event_checkin`)](./event_checkin.md).

#### 4. `internal/event/repo/event.go` (Modify)

*   **Type / Scope**: Go Feature Repository.
*   **Proposed Changes**:
    *   Persist `RecurrenceByWeekday []string` and `RecurrenceWeekOfMonth *int` in `CreateEventInput` and `buildEventCreate` (used by `CreateEvent` and `CreateEventsBulk`).
    *   Add `AcquireSeriesLock(ctx, seriesID uuid.UUID) error` on the transaction-bound repository executing `SELECT pg_advisory_xact_lock($1, hashtext($2::text))` with `advisoryLockNamespaceEvent = int32(1)` and `seriesID.String()`.
    *   Add `GetSeriesAnchorAndWatermark(ctx, parokiID, seriesID)` querying all rows in `series_id` (including soft-deleted) for the earliest row (`ORDER BY series_index ASC LIMIT 1`), `maxStartAt`, and `maxSeriesIndex`.
    *   Add `GetLatestActiveInSeries(ctx, parokiID, seriesID)` returning the latest active row (`deleted_at IS NULL`, `ORDER BY start_at DESC, series_index DESC`).
    *   Add `CountSeriesRows(ctx, parokiID, seriesID uuid.UUID, now time.Time) (active, futureActive, total int, err error)` counting active, future active (`start_at >= now && deleted_at IS NULL`), and total (including soft-deleted) rows.
    *   Add transaction-scoped insert/update helpers called inside `Service.ExtendEventSeries`'s `s.repo.WithTx` block (inserting `inputs` via `CreateEventsBulk` and updating `series_count` on active rows without rewriting `recurrence_until` on older rows).
    *   Update `SoftDeleteEvent(ctx, parokiID, eventID uuid.UUID, seriesID *uuid.UUID, at time.Time)` and `SoftDeleteFutureSeriesEvents` to acquire `AcquireSeriesLock` when `seriesID != nil`, soft-delete, and recompute `series_count` inside `s.repo.WithTx`.

#### 5. `internal/event/service/event.go` (Modify)

*   **Type / Scope**: Go Feature Service (Recurrence Engine & Business Logic).
*   **Proposed Changes**:
    *   Extract `canManageEvent(ctx context.Context, p authx.Principal, existing *ent.Event) (*string, error)` (returning `myRole` for `toEventResponse`; `UpdateEvent` retains its existing `req.Jenis` / `musicLeaderChecker` `isSetlistOnlyUpdate` path from [Event (`event`)](./event.md)).
    *   Implement pure `generateRecurrenceDates(params, loc)` handling:
        *   `daily` interval stepping;
        *   `weekly` Monday-first sorted `MO..SU` multi-day blocks;
        *   `monthly` day-of-month clamping (`29..31` anchored to `anchorStartLocal.Day()`);
        *   `monthly` nth-weekday (`weekOfMonth` `1..4, -1` + single `byWeekday`);
        *   create snapping (`>= anchorStartLocal` calendar date, preserving `duration` and `rsvpOffset`);
        *   extend dual threshold (`candidateDate > maxStartAtLocal.Date()` AND `candidateTimestamp > nowLocal` uniformly across all 4 modes).
    *   Enforce the cross-field validation matrix via `domain.ValidationError(field, code, message)`: use `field: "recurrence.count"` / `"recurrence.until"` on `POST /events` and `field: "count"` / `"until"` on `POST /events/:id/extend` for `RECURRENCE_LIMIT_EXCEEDED` (including `MaxSeriesActiveRows` and `MaxSeriesTotalRows` breaches).
    *   Implement `ExtendEventSeries(ctx, p authx.Principal, eventID uuid.UUID, req domain.ExtendEventSeriesRequest)`:
        *   **Pre-lock lookup**: Load `:id` in `paroki_id` (`404 EVENT_NOT_FOUND` / `422 ErrNotRecurring` when `series_id == nil` or legacy `recurrence_freq == nil`) and validate `count` (`1..52`) vs `until` mutual exclusion.
        *   **Single locked transaction**: Open `s.repo.WithTx`, call `txRepo.AcquireSeriesLock(ctx, seriesID)` first, then re-read `:id` (`txRepo.FindEventInParoki`), load `template` (`GetLatestActiveInSeries`), `anchor`/watermark (`GetSeriesAnchorAndWatermark`), and row counts (`CountSeriesRows`).
        *   **Auth & preconditions**: Verify `canManageEvent` on `:id` and `template`, enforce `req.ExpectedSeriesCount` against `active` (`409 ErrSeriesChanged`), and enforce `futureActive + N <= MaxSeriesActiveRows` and `total + N <= MaxSeriesTotalRows` (returning `ValidationError(boundField, "RECURRENCE_LIMIT_EXCEEDED", ...)`).
        *   **Row cloning**: Clone series-shared fields (`scope`, `checkin_enabled`, `require_approval`, `max_capacity`, RSVP settings) from `template`, generate a fresh per-occurrence `share_token`, force `status = "scheduled"`, set `created_by = p.UserID`, apply `rsvpOffset`, omit `note` and `setlist_id`, write `recurrence_until` only on new rows, batch-insert with `series_index` `maxIndex+1..maxIndex+N`, update `series_count`, hydrate `Place` via `populateEventPlace`, and skip `notifyEventCreated`.
    *   In `UpdateEvent`:
        *   Use `req.ApplyTo` (`"single" | "future"`, default `"single"`).
        *   For `applyTo == "single"` on a series row with `start_at` or `end_at` changes, wrap the update in `s.repo.WithTx` and call `txRepo.AcquireSeriesLock(ctx, seriesID)`.
        *   In `updateFutureSeries`, call `txRepo.AcquireSeriesLock(ctx, seriesID)` before `txRepo.ListFutureSeriesEvents`. Derive `effStart`/`effEnd` (defaulting omitted bound to `existing.StartAt`/`existing.EndAt`), `todDelta = wallClockOffset(effStart.In(loc)) - wallClockOffset(existing.StartAt.In(loc))`, and `newDuration = effEnd.Sub(effStart)`, and abort with `domain.ErrCrossesMidnight` (`422 CROSSES_MIDNIGHT`) if `!sameLocalDay(targetStartLocal, rowStartLocal) || !sameLocalDay(targetEndLocal, rowEndLocal)` on any row.
    *   In `DeleteEvent`: Accept `applyTo` (`"single" | "future"`), wrap series deletes in `s.repo.WithTx`, and pass `existing.SeriesID` to `SoftDeleteEvent` / `SoftDeleteFutureSeriesEvents`.
    *   Populate `RecurrenceByWeekday` and `RecurrenceWeekOfMonth` in `toEventResponse`.

#### 6. `internal/event/handler/event.go` & `internal/event/handler/handler.go` (Modify)

*   **Type / Scope**: Go Fiber v3 HTTP Handler, Route Wiring & Swag v2 Annotations.
*   **Proposed Changes**:
    *   In `handler/event.go`, add `ExtendEventSeries(c fiber.Ctx) error` parsing `:id` and JSON body via `decodeStrictJSON` into `domain.ExtendEventSeriesRequest`, delegating to `h.service.ExtendEventSeries`, and returning `201 Created` (`httpx.Created`) with `@ID extendEventSeries` and `@Router /events/{id}/extend [post]`.
    *   Update `UpdateEvent` (`PATCH /events/{id}`) and `DeleteEvent` (`DELETE /events/{id}`) query param fallback (`c.Query("applyTo")`) and Swag `@Param applyTo query` annotations from `scope` to `applyTo`.
    *   In `handler/handler.go`, mount `events.Post("/:id/extend", h.ExtendEventSeries)` directly on the `events` group with no extra middleware (matching `PATCH /:id`).

#### 7. `internal/event/event.go` (Modify)

*   **Type / Scope**: Go Feature Facade.
*   **Proposed Changes**: Re-export `ExtendEventSeriesRequest`, `ExtendEventSeriesResponse`, `MaxSeriesActiveRows`, `MaxSeriesTotalRows`, `ErrNotRecurring`, `ErrSeriesChanged`, and `ErrCrossesMidnight`, and expose `func (f *Feature) ExtendEventSeries(...)`.

#### 8. `internal/event/mcp.go` (Modify)

*   **Type / Scope**: Go MCP Tools.
*   **Proposed Changes**:
    *   Add `RecurrenceByWeekday []string` and `RecurrenceWeekOfMonth *int` to `MCPEvent` and map them in `toMCPEvent`.
    *   Add `ByWeekday []string` and `WeekOfMonth *int` to `MCPEventRecurrenceInput`, forwarding them in `mcpEventCreate` and reusing `parseMCPTimestampInLocation(..., true)` for `until`.
    *   Update `event_update` / `event_delete` MCP inputs from `scope` to `applyTo` (`single | future`).
    *   Add `EventExtendInput`, `EventExtendOutput`, and `mcpEventExtend` (reusing `parseMCPTimestampInLocation(..., true)` for `until`), and register `event_extend` in `RegisterMCP`.

#### 9. `api/swagger.json` & `ui/app/shared/api/schema.d.ts` (Modify — Generated)

*   **Type / Scope**: Generated OpenAPI 3.1 Spec & TypeScript Schema.
*   **Proposed Changes**: Run `mise run api` to regenerate both files.

#### 10. `internal/event/event_test.go` & `internal/event/mcp_test.go` (Modify)

*   **Type / Scope**: Go Unit & API Integration Tests (`testutil.ApiTestSuite`).
*   **Proposed Changes**:
    *   **Stepper & Validation**: Test `monthly` nth-weekday (`1st FR`, `-1 SU`), `weekly` multi-day (`["TU", "TH"]`) forward snapping with duration/`rsvpOffset`, `monthly` clamping (`Jan 31 -> Feb 28/29 -> Mar 31`), DST gap/overlap wall-clock times, and every `422 VALIDATION_ERROR` row (asserting exact `field` and `code`, including `count` vs `until` `RECURRENCE_LIMIT_EXCEEDED`).
    *   **Concurrency & Locking**: Test concurrent `extend` vs `applyTo: "future"` edit, concurrent `extend` vs `DELETE` on `:id` (`404`), and `expectedSeriesCount` mismatch (`409 SERIES_CHANGED`).
    *   **Caps, Watermarks & Phase**: Test `MaxSeriesActiveRows` / `MaxSeriesTotalRows` caps, `interval > 1` phase preservation, legacy `NULL` pattern series, `future` edit followed by `extend`, lapsed series (same-day future slot vs past slot), canonical `baseDay` preservation after short months, and soft-deleted tail date protection (even when `template` time-of-day is later than deleted row's time-of-day).
    *   **Cloning, Metadata & Errors**: Test `count = 1` on `monthly`, `until` bound, shared field cloning, `note` and `setlist_id` omitted on new rows, monotonic `series_index`, `series_count` recomputation on `extend` and `DELETE`, no `recurrence_until` rewrite on historical rows, `422 EVENT_NOT_RECURRING`, `422 CROSSES_MIDNIGHT`, `403 EVENT_FORBIDDEN`, and suppressed `notifyEventCreated` on `extend`.
    *   **MCP**: Test `event_create` with `byWeekday`/`weekOfMonth`, `event_update`/`event_delete` with `applyTo`, and `event_extend` with date-only `YYYY-MM-DD` `until` in `mcp_test.go`.

#### Phase 1 Checkpoint

Run `mise run ent && mise run api && mise run qc:api`.

---

### Phase 2: Frontend Recurrence UI, Presets & Unit Tests

#### 11. `ui/app/features/event/api/types.ts`, `ui/app/features/event/api/errors.ts`, `ui/app/features/event/api/actions.ts` (Modify)

*   **Type / Scope**: Frontend TanStack Query API Layer.
*   **Proposed Changes**:
    *   Export `ExtendEventSeriesRequest` and `ExtendEventSeriesResponse` from `~/shared/api/schema` in `types.ts`.
    *   In `errors.ts`, add `EVENT_NOT_RECURRING`, `SERIES_CHANGED`, `RECURRENCE_LIMIT_EXCEEDED`, and `CROSSES_MIDNIGHT` (`"Perubahan jadwal seri ke depan tidak boleh melewati tengah malam ke hari kalender lain."`) to `EVENT_ERRORS`, and update `resolveEventError` to inspect `err.details[].code` against `EVENT_ERRORS` before falling back to `err.code`.
    *   In `actions.ts`, add `useExtendEventSeries(eventId: string)` calling `POST /events/{id}/extend` and invalidating `eventKeys.all` and `["liturgi"]`, and update `useUpdateEvent` / `useDeleteEvent` to send `applyTo` instead of `scope`.

#### 12. `ui/app/features/event/model.ts` & `ui/app/features/event/model.test.ts` (Modify)

*   **Type / Scope**: Frontend Feature Domain Helpers & Unit Tests.
*   **Proposed Changes**:
    *   Add `WeekdayCode` (`MO..SU`), `WeekOfMonth` (`1 | 2 | 3 | 4 | -1`), Indonesian weekday/ordinal label maps, `EXTEND_COUNT_PRESETS = [4, 12, 26, 52]`, `deriveRecurrenceDefaultsFromLocalDatetime(localVal)` (`day 29..31` -> `weekOfMonth = -1`), and optional seconds `(?::(\d{2}))?` support in `fromLocalDatetimeInputValue`.
    *   Implement `formatRecurrenceSummary(event, timeZone)` with exact Indonesian formats:
        *   `daily`: `"Setiap hari"` (`interval = 1`) / `"Setiap {N} hari"` (`interval > 1`).
        *   `weekly`: `"Setiap minggu (Senin, Kamis)"` / `"Setiap {N} minggu (...)"` (or prefix only when `byWeekday` empty).
        *   `monthly` nth-weekday: `"Setiap bulan (Jumat pertama)"` / `"Setiap {N} bulan (Minggu terakhir)"`.
        *   `monthly` day-of-month: `"Setiap bulan (tanggal {D})"` (fallback `"Setiap bulan (tanggal yang sama)"`).
        *   Optional `recurrenceUntil` suffix: `" · sampai {d MMM yyyy}"` (`id-ID` in parish `timeZone`).
    *   Add unit tests in `model.test.ts` covering `formatRecurrenceSummary` (all frequencies, `interval = 1` vs `> 1`, nth-weekday `1..4` and `-1`, day-of-month fallback, `recurrenceUntil` suffix), `deriveRecurrenceDefaultsFromLocalDatetime` (days `1..28` and `29..31` -> `-1`, invalid input -> `null`), and `fromLocalDatetimeInputValue` with `:ss` seconds.

#### 13. `ui/app/features/event/pages/EventExtendPage.tsx` & `ui/app/features/event/routes.ts` (Create / Modify)

*   **Type / Scope**: Frontend Route Page.
*   **Proposed Changes**:
    *   Create `/event/:eventId/extend` rendering inline `InductiveEmptyState` guards when `!event.seriesId` or `!event.canManage`, loading the event, and calling `useExtendEventSeries(eventId)` with `expectedSeriesCount: event.seriesCount`.
    *   Offer `EXTEND_COUNT_PRESETS` buttons plus custom `count` (`1..52`) or `until` date input (converted via `fromLocalDatetimeInputValue("<date>T23:59:59", parokiTimezone)` from `ui/app/features/event/model.ts`), disable submit controls while pending, surface errors via `resolveEventError`, and navigate back to `/event/:eventId` on success.
    *   Register the route in `ui/app/features/event/routes.ts`.

#### 14. `ui/app/features/event/pages/EventCreatePage.tsx` & `ui/app/features/event/pages/EventDetailPage.tsx` (Implemented)

*   **Type / Scope**: Frontend Route Pages.
*   **Proposed Changes**:
    *   In `EventCreatePage.tsx`:
        *   When `freq === "weekly"`: render 7-day multi-select pills (`Sen..Min` -> `MO..SU`), defaulting to `startAt`'s weekday once `startAt` is set and preventing deselection of the last selected pill.
        *   When `freq === "monthly"`: render a mode toggle ("Tanggal sama setiap bulan" vs. "Hari tertentu setiap bulan"), defaulting `byWeekday` and `weekOfMonth` via `deriveRecurrenceDefaultsFromLocalDatetime(startAt)`.
    *   In `ui/app/features/event/pages/EventDetailPage.tsx`: display `formatRecurrenceSummary`, render a "Perpanjang Seri" link to `/event/:eventId/extend` when `event.seriesId && event.canManage`, and send `applyTo` on series edit/delete dialogs.

#### Phase 2 Checkpoint

Run `mise run qc:ui`.

---

### Phase 3: Design Docs & EGM Contracts

#### 15. `docs/designs/event.md` (Modify) & `docs/designs/SITEMAP.md` (Verify)

*   **Type / Scope**: Design Specifications & Index.
*   **Proposed Changes**:
    *   In `docs/designs/event.md`, update the remaining `6 MCP Tools` / `6 event_* tools` references (lines 63, 235) to `7` and replace legacy `scope: "single" | "future"` references (lines 20, 55, 238, 250) with `applyTo: "single" | "future"`.
    *   Verify `docs/designs/SITEMAP.md` lists `event_recurrence.md`.

#### 16. Co-located Feature `EGM.md` Contracts (Modify)

*   **Type / Scope**: EGM Directory Contracts (`internal/event/EGM.md`, `internal/event/domain/EGM.md`, `internal/event/repo/EGM.md`, `internal/event/service/EGM.md`, `internal/event/handler/EGM.md`, `ui/app/features/event/EGM.md`, `ui/app/features/event/api/EGM.md`, `ui/app/features/event/pages/EGM.md`).
*   **Proposed Changes**: Update directory contracts to reflect `recurrence_by_weekday`, `recurrence_week_of_month`, `POST /api/events/:id/extend`, `event_extend` MCP tool, `applyTo` rename, and `EventExtendPage`.

#### Phase 3 Checkpoint

Run `mise run qc`.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
