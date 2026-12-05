# Event Recurrence (`event`)

*   **Author:** Anthonius Munthi
*   **Status:** Draft
*   **Date:** 2026-12-04

--------------------------------------------------------------------------------

## Overview

This document is the single source of truth for recurring event series in the Domus `event` feature (extracted from and referenced by [Event (`event`)](./event.md)). Domus represents recurring events as pre-materialized rows in the `events` table linked by a shared `series_id`, generated in the parish's local timezone (`tenants.timezone`) up to 52 occurrences per operation.

This specification covers both the foundational pre-materialized series model (creation, `single`/`future` mutation and soft-delete semantics, timezone stepping, and cap enforcement) and the extended recurrence capabilities: monthly nth-weekday patterns (such as *Misa Jumat Pertama* or *Last Sunday*), multi-day weekly patterns (such as Tuesday/Thursday choir practice), month-end day clamping (`29..31`), and on-demand series extension via `POST /api/events/:id/extend`, the `event_extend` MCP (Model Context Protocol) tool, and the `/event/:eventId/extend` page.

## The Problem

Parishes and their internal organizations (youth groups, choirs, territorial communities, liturgical ministries) run recurring schedules that cannot be expressed by fixed-interval stepping alone:

1.  **Calendar-Relative Parish Schedules:** Liturgical and pastoral schedules frequently follow weekday-position rules (e.g., First Friday Mass, Second Sunday youth meeting, Last Saturday confession) or multiple weekdays per week (e.g., Tuesday and Thursday choir rehearsals). Today, `recurrence_freq` only steps by fixed day, single-weekday week, or day-of-month offsets.
2.  **Month-End Date Drift:** Stepping monthly events via Go's `time.AddDate(0, idx*interval, 0)` overflows short months (`Jan 31 + 1 month` becomes `Mar 3` instead of `Feb 28`/`29`).
3.  **Year-Round Continuity Without Virtual `RRULE`s:** Domus pre-materializes each occurrence as a real row with its own UUID so `event_rsvps`, `liturgi_petugas` (liturgical minister assignments from [Liturgi (`liturgi`)](./liturgi.md)), `note`, song assignments, and reminder logs attach via foreign keys to concrete occurrences. However, capping creation at 52 occurrences means a parish running a twice-weekly or multi-year schedule hits the end of a series and currently has to recreate a disconnected new series from scratch.

The solution extends the existing pre-materialized `events` model with two structured recurrence fields (`recurrence_by_weekday` and `recurrence_week_of_month`), deterministic local-timezone date stepping with forward snapping and month-end clamping, and an explicit on-demand `extend` action that appends up to 52 new occurrences to an existing `series_id` without introducing a background generator cron or virtual `RRULE` parser.

## Goals

*   Serve as the single source of truth for all `event` recurrence rules (removing duplicated recurrence specs from [Event (`event`)](./event.md)).
*   Preserve pre-materialized series rows (`series_id`, `recurrence_freq`, `recurrence_interval`, `recurrence_until`, `series_index`, `series_count`) with `MaxRecurrenceOccurrences = 52` per create or extend operation.
*   Support `monthly` nth-weekday recurrence (`weekOfMonth` in `1..4` or `-1` paired with a single `byWeekday` in `MO..SU`).
*   Support `weekly` multi-day recurrence (`byWeekday` subset of `MO..SU`, defaulting to `start_at`'s local weekday when omitted).
*   Snap occurrence 1 forward to the first date `>= start_at` matching the pattern in `tenants.timezone`, and clamp day-of-month `29..31` to the target month's last day using the original base day.
*   Provide on-demand series extension via `POST /api/events/:id/extend` (`count` `1..52` or `until`), the `event_extend` MCP tool, and an Extend Series page at `/event/:eventId/extend` with count presets (`+4`, `+12`, `+26`, `+52` occurrences) plus custom `count` or `until` input; the backend `422 VALIDATION_ERROR` with field detail code `RECURRENCE_LIMIT_EXCEEDED` covers any overflow.
*   Maintain existing `PATCH /api/events/:id` (`scope: "single" | "future"`) and `DELETE /api/events/:id?scope=single|future` semantics (renamed to `applyTo: "single" | "future"` in [Event Check-In (`event_checkin`)](./event_checkin.md) when `events.scope` is introduced), plus concurrency-safe monotonic `series_index`, `series_count` recomputation, and soft-delete date protection across extensions.
*   Update `event_create` MCP tool inputs to accept `byWeekday` and `weekOfMonth`, and reuse `parseMCPTimestampInLocation(..., true)` so date-only `until` (`YYYY-MM-DD`) resolves to end-of-day in parish local time.

## Non-Goals

*   Background auto-generation cron or rolling-horizon worker for recurring series.
*   Virtual on-the-fly RFC 5545 `RRULE` expansion or storing raw `RRULE` strings.
*   `yearly` recurrence frequency or sub-daily (`hourly`) intervals.
*   Changing `recurrence_freq`, `recurrence_interval`, `recurrence_by_weekday`, or `recurrence_week_of_month` on an existing series via `PATCH /api/events/:id`. A mistaken pattern is fixed by delete and recreate, which loses RSVPs, `liturgi_petugas` assignments, and notes on the deleted occurrences.
*   Idempotency keys for `extend`: a retried call appends another batch (bounded by `MaxSeriesActiveRows`).
*   Automatic re-copying of per-occurrence `note`, song assignments (`daftar_lagu_id` / `setlist_id`), RSVPs, or `liturgi_petugas` assignments when extending a series.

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
*   **Then**: Occurrence 1 snaps forward to Tuesday `2026-05-05T19:00:00+08:00` (the first matching date `>= start_at`), followed by Thursday `2026-05-07`, continuing across 4 weeks for 8 total rows.

### CUJ 3: Admin Extends an Existing Series On-Demand

*   **Given**: A choir weekly series has 8 occurrences ending `2026-05-28` (`series_index` `1..8`, where occurrence 8 was soft-deleted and occurrence 7 is the latest active row with a populated `note` and song assignment).
*   **When**: The admin opens any occurrence of the series on `/event/:eventId`, clicks "Perpanjang Seri", and selects the "+12" count preset (or calls `POST /api/events/:id/extend` / `event_extend` MCP with `count` or `until`).
*   **Then**:
    *   The backend clones shared metadata (`org_id`, `title`, `jenis`, `description`, `location`, `location_url`, `cover`, `attachments`, `visibility`, `rsvp_enabled`, `place_id`), time-of-day, duration, and relative `rsvp_deadline` offset from occurrence 7 (`template`), while `baseDay` and `interval` phase come from the earliest row.
    *   It forces `status = "scheduled"` and omits `note` and `daftar_lagu_id` (`setlist_id` once [Cantus Setlist (`cantus`)](./cantus_setlist.md) is implemented).
    *   It generates new dates strictly after `max(2026-05-28, now)` (including soft-deleted rows so occurrence 8 is not resurrected; a lapsed series resumes at the next matching date after now, leaving an intentional gap) and assigns `series_index` starting at `9`.
    *   It updates `series_count` across all active rows in the series and does not trigger `notifyEventCreated` (the series-creation notification helper in `internal/event/service/reminder.go`).

### CUJ 4: Admin Edits or Soft-Deletes a Single Occurrence vs. Future Occurrences

*   **Given**: A recurring series has 12 active occurrences (`series_index` `1..12`).
*   **When**: The admin submits `PATCH /api/events/:id` on occurrence 5 with `scope: "future"` (updating `title` and shifting `start_at` by +1 hour) or `DELETE /api/events/:id?scope=future`.
*   **Then**: Occurrences `1..4` remain untouched; occurrences `5..12` receive the metadata update and wall-clock time shift (preserving each occurrence's local calendar date, or returning `422 CROSSES_MIDNIGHT` if shifted across midnight) or are soft-deleted atomically within a transaction while recomputing `series_count` on the remaining active rows. Soft-deleted tail dates act as a permanent watermark (cannot be recreated by `extend`).

## Technical Plan (Architecture)

### System Data Flow

```mermaid
flowchart TD
    UI["Web / Tauri UI (EventCreatePage, EventDetailPage, EventExtendPage)"] --> API["Fiber Handler (/api/events, /api/events/:id/extend)"]
    MCP["MCP Tools (event_create, event_extend)"] --> SVC
    API --> SVC["Event Service (CreateEvent, ExtendEventSeries, UpdateEvent, DeleteEvent)"]
    SVC --> STEP["generateRecurrenceDates() (tenants.timezone wall-clock stepper)"]
    SVC --> REPO["Event Repository (Entgo + ParadeDB, pg_advisory_xact_lock)"]
    REPO --> DB[("events table (series_id, recurrence_*)")]
```

### Data Model (`ent/schema/event.go`)

Recurring events are stored as concrete rows in `events` with no separate `event_series` table.

| Column | Type | Constraints / Semantics |
| :--- | :--- | :--- |
| `series_id` | `uuid` (nullable, indexed) | Shared UUID linking all occurrences of a series; `NULL` for one-off events. |
| `recurrence_freq` | `enum(daily, weekly, monthly)` (nullable) | Recurrence frequency. |
| `recurrence_interval` | `int` (nullable) | Step interval `1..12` (default `1`). |
| `recurrence_by_weekday` | `JSONB []string` (nullable) | **New.** Canonical sorted uppercase weekday codes (`MO`, `TU`, `WE`, `TH`, `FR`, `SA`, `SU`). |
| `recurrence_week_of_month` | `int` (nullable) | **New.** Ordinal weekday position in month: `1..4` (1st–4th) or `-1` (last). |
| `recurrence_until` | `timestamptz` (nullable) | Inclusive UTC end bound if created or last extended via `until` (`NULL` when created or last extended by `count`; informational best-effort for UI `formatRecurrenceSummary` only—extend does not read it, and `DELETE scope=future` / soft-deleted rows may leave stale values). |
| `series_index` | `int` (nullable) | 1-based monotonic sequence index across the lifetime of `series_id` (reflects creation order, not chronological order after `scope: "single"` date edits). |
| `series_count` | `int` (nullable) | Count of active (non-deleted) rows currently in `series_id`. UI shows `series_index` as position and `series_count` as total; `series_index` gaps after deletes are allowed (e.g. position 5 of 11). |

### Cross-Field Validation Matrix (`422 VALIDATION_ERROR`)

All field validation errors below return HTTP `422` with top-level `error.code = "VALIDATION_ERROR"` and per-field `details[]` (`field`, `code`, `message`) via `domain.ValidationError`.

| Rule | Field (`create` / `extend`) | Validation | Field Error Code |
| :--- | :--- | :--- | :--- |
| `freq` | `recurrence.freq` | Must be `daily`, `weekly`, or `monthly` | `INVALID_RECURRENCE_FREQ` |
| `interval` | `recurrence.interval` | `1..12` (defaults to `1` when omitted/`0`) | `INVALID_RECURRENCE_INTERVAL` |
| End bound | `recurrence` / `extend` | Exactly one of `count` or `until` required | `INVALID_RECURRENCE_END` |
| `count` (create) | `recurrence.count` | `2..52` | `INVALID_RECURRENCE_COUNT` |
| `count` (extend) | `count` | `1..52` | `INVALID_RECURRENCE_COUNT` |
| `until` (< min) | `recurrence.until` / `until` | Produces `< 2` (create) or `< 1` (extend) dates | `INVALID_RECURRENCE_RANGE` |
| `until` (> max) | `recurrence.until` / `until` | Exceeds `52` occurrences, or (extend, `count` or `until`) future active rows (`start_at >= now`) would exceed `MaxSeriesActiveRows = 260` or total rows would exceed `MaxSeriesTotalRows = 1000` | `RECURRENCE_LIMIT_EXCEEDED` (field-level `details[].code`; UI branches on it) |
| `daily` | `recurrence.byWeekday` / `recurrence.weekOfMonth` | Must be empty/nil | `INVALID_RECURRENCE_RULE` |
| `weekly` | `recurrence.weekOfMonth` / `recurrence.byWeekday` | `weekOfMonth` must be nil; `byWeekday` items in `MO..SU` (deduped, sorted Mon–Sun; nil or empty `[]` defaults to `start_at`'s local weekday) | `INVALID_RECURRENCE_RULE` / `INVALID_RECURRENCE_WEEKDAY` |
| `monthly` + `weekOfMonth` | `recurrence.weekOfMonth` / `recurrence.byWeekday` | `weekOfMonth` in `{1, 2, 3, 4, -1}` AND `len(deduped(byWeekday)) == 1` | `INVALID_RECURRENCE_WEEK_OF_MONTH` / `INVALID_RECURRENCE_WEEKDAY` |
| `monthly` without `weekOfMonth` | `recurrence.byWeekday` | Must be empty (uses day-of-month clamping) | `INVALID_RECURRENCE_RULE` |

Struct tag violations on `count` map to `INVALID_RECURRENCE_COUNT`.

### Deterministic Local-Timezone Stepper (`generateRecurrenceDates`)

Both `CreateEvent` and `ExtendEventSeries` call a single pure helper `generateRecurrenceDates(params, loc)` that operates on `time.Time` values and constructs every occurrence via `time.Date(year, month, day, hour, min, sec, nsec, loc)` in `tenants.timezone` (fallback `time.UTC`), preserving local wall-clock time across DST transitions (parish zones WIB/WITA/WIT observe no DST; for DST zones `time.Date` normalizes nonexistent local times). Date-only `YYYY-MM-DD` parsing belongs strictly at API/MCP boundaries (`parseMCPTimestampInLocation(..., true)` in `internal/event/mcp.go` and UI date conversion to RFC3339), never inside `generateRecurrenceDates`. Hour, minute, second, and nanosecond come from `template` (the latest active row on extend), so `scope: "future"` time shifts carry forward to extended occurrences, while `baseDay` and `interval > 1` phase come from `anchorStartLocal` (the earliest row).

1.  **Anchor & Snapping**:
    *   **Create mode**: `anchorStartLocal` is `base.StartAt.In(loc)`. Occurrence 1 snaps forward to the first calendar date `>= anchorStartLocal` matching the recurrence rule.
    *   **Extend mode**: `anchorStartLocal` comes from the series's earliest row (`ORDER BY series_index ASC LIMIT 1`, including soft-deleted rows) to preserve the original `baseDay` and `interval > 1` phase alignment; `thresholdLocal` is `max(maxStartAt, now).In(loc)` where `maxStartAt` is the maximum `start_at` across all rows in `series_id` (including soft-deleted rows) so new occurrences fall strictly after existing/deleted dates. Step index `k` jumps ahead in O(1) via quotient/modular arithmetic from `anchorStartLocal` to `thresholdLocal` (never linearly iterating from a far-past anchor).
2.  **`daily`**: Step calendar day from `anchorStartLocal` by `k * interval` days (`k >= 0`).
3.  **`weekly`**: Compute the Monday of `anchorStartLocal`'s week, then step week blocks by `7 * interval` days. Within each week block, iterate canonical Monday-first `byWeekday` (`MO..SU`) and emit each date matching the mode threshold (`>= anchorStartLocal` on create, `> thresholdLocal` on extend).
4.  **`monthly` (Day-of-Month Clamping)**: Retain `baseDay = anchorStartLocal.Day()` (`1..31`). For month offset `k * interval` from `anchorStartLocal`, calculate `lastDay = daysInMonth(targetYear, targetMonth)` and clamp `day = min(baseDay, lastDay)`. Example: `Jan 31` with `interval = 1` generates `Jan 31`, `Feb 28` (or `Feb 29`), `Mar 31`, `Apr 30` — eliminating `time.AddDate` overflow drift.
5.  **`monthly` (Nth-Weekday)**: For month offset `k * interval` from `anchorStartLocal`:
    *   If `weekOfMonth` is `1..4`: find the first occurrence of `byWeekday[0]` on or after day 1 of `(targetYear, targetMonth)`, then add `(weekOfMonth - 1) * 7` days.
    *   If `weekOfMonth == -1`: find the last day of `(targetYear, targetMonth)` and step back `0..6` days to `byWeekday[0]`.
    *   Emit dates matching the mode threshold (`>= anchorStartLocal` on create; `> thresholdLocal` on extend).
6.  **Termination**: Generation stops after `count` dates, or at the first date after `until` in `loc`, and never exceeds 52 dates.

### On-Demand Series Extension (`POST /api/events/:id/extend`)

*   **Route & Auth**: `POST /api/events/:id/extend` mounted under `/api/events` with no route-level permission middleware (same as `PATCH /api/events/:id`). The service enforces `canManageEvent` (`tenant:paroki-admin`, `liturgi:admin` for parish-wide `jenis == "misa"`, or active `org:admin` for organization-owned events) on both the target row `:id` and the `template` row loaded under the lock (`org_id` is already immutable in `UpdateEventRequest`).
*   **Request DTO (`domain.ExtendEventSeriesRequest`)**:
    *   `Count *int` (`json:"count,omitempty" validate:"omitempty,min=1,max=52"`) — mutually exclusive with `Until`.
    *   `Until *time.Time` (`json:"until,omitempty"`) — RFC3339 timestamp, mutually exclusive with `Count`. Date-only MCP input uses `23:59:59.999999999` in `tenants.timezone`; the UI uses `T23:59:59` (second precision via `fromLocalDatetimeInputValue`).
    *   `ExpectedSeriesCount *int` (`json:"expectedSeriesCount,omitempty"`) — optional precondition checked under the series lock; mismatch returns `409 SERIES_CHANGED` so retries and stale clients cannot double-append.
*   **Response DTO (`domain.ExtendEventSeriesResponse`)**:
    *   `SeriesID uuid.UUID` (`json:"seriesId"`)
    *   `AddedCount int` (`json:"addedCount"`)
    *   `SeriesCount int` (`json:"seriesCount"`) — updated total active rows in the series.
    *   `Events []domain.EventResponse` (`json:"events"`) — newly created occurrences ordered by `start_at ASC`.
*   **Error Handling**:
    *   `201 Created` on success.
    *   `403 EVENT_FORBIDDEN` if the caller fails `canManageEvent`.
    *   `404 EVENT_NOT_FOUND` if `:id` does not exist or is soft-deleted in the active `paroki_id`.
    *   `409 SERIES_CHANGED` if `expectedSeriesCount` is provided and does not match the current active row count under the lock.
    *   `422 EVENT_NOT_RECURRING` if `series_id == nil`, `recurrence_freq == nil`, or the series has no active rows once re-read under the lock.
    *   `422 VALIDATION_ERROR` for invalid `count`/`until`, exceeding 52 occurrences per call, or exceeding `MaxSeriesActiveRows = 260` future active rows (`start_at >= now`) or `MaxSeriesTotalRows = 1000` total rows (including soft-deleted; detail code `RECURRENCE_LIMIT_EXCEEDED`).
*   **Retries**: `extend` has no idempotency key. Callers may send `expectedSeriesCount` to make a retry safe (`409 SERIES_CHANGED` if the series changed). Without it, a retry appends another batch, bounded by `MaxSeriesActiveRows`; the UI disables submit while pending.
*   **Transactional Execution**:
    1.  Inside a single Ent transaction, acquire a transaction-scoped PostgreSQL advisory lock (`pg_advisory_xact_lock`) via `AcquireSeriesLock` (2-int key `pg_advisory_xact_lock(advisoryLockNamespaceEvent, hashtext(series_id::text))` with `advisoryLockNamespaceEvent = 1`) before reading series state; re-read all series state under the lock.
    2.  Load the latest **active** row in `series_id` (`deleted_at IS NULL`, ordered by `start_at DESC, series_index DESC`) as `template` for shared metadata, time-of-day, duration, and `rsvpOffset`, and verify `canManageEvent(ctx, p, template)`.
    3.  Query the earliest row (`anchor`, ordered by `series_index ASC LIMIT 1`; supplies `baseDay` and `interval` phase), `max(start_at)`, and `max(series_index)` across **all** rows in `series_id` (including soft-deleted rows) so previously deleted dates are never resurrected and `baseDay`/`series_index` remain intact.
    4.  Compute `duration = template.EndAt - template.StartAt` and relative `rsvpOffset = template.RsvpDeadline - template.StartAt` (if `template.RsvpDeadline != nil`). (On a lapsed series, an `rsvp_deadline` derived from `rsvpOffset` may fall in the past and is accepted as-is.)
    5.  Call `generateRecurrenceDates` in extend mode with `template`'s stored recurrence pattern (`freq`, `interval`, `byWeekday`, `weekOfMonth`) and `tenants.timezone`. The threshold is `max(maxStartAt, now)` in extend mode so no past-dated occurrences are created.
    6.  Build `N` (`1..52`) new rows cloning shared fields (`org_id`, `title`, `jenis`, `description`, `location`, `location_url`, `place_id`, `cover_url`, `cover_s3_key`, `attachments`, `visibility`, `rsvp_enabled`), forcing `status = "scheduled"`, setting `created_by` to the caller's user ID, applying `rsvpOffset` to `rsvp_deadline`, and omitting `note` and `daftar_lagu_id` (or `setlist_id` after [Cantus Setlist (`cantus`)](./cantus_setlist.md)). Sharing `cover_s3_key` and `attachments` is safe because `internal/event/service/event.go` only resolves read-only presigned URLs and never deletes S3 objects on `ClearCover`, `UpdateEvent`, or `SoftDeleteEvent`.
    7.  Batch-insert the new rows via `buildEventCreate`/`CreateEventsBulk` with `series_index` `maxIndex+1 .. maxIndex+N`, count active rows in `series_id`, and update `series_count` across all active rows in `series_id`. Set `recurrence_until` on all active rows to `newUntil` when extending by `until`, or clear `recurrence_until = NULL` when extending by `count`.
    8.  Skip `notifyEventCreated` so extending a calendar avoids sending bulk creation notifications to members.

### Series Mutation & Soft-Delete Semantics

*   **`PATCH /api/events/:id` (`scope: "single" | "future"`, default `"single"`)**:
    *   `"single"`: updates only the targeted event row. When `start_at` or `end_at` changes on a series row, it acquires the series lock first via `AcquireSeriesLock` inside `s.repo.WithTx` so it cannot race an `extend` that reads the watermark or anchor.
    *   `"future"`: acquires the series lock via `AcquireSeriesLock` inside `s.repo.WithTx` (in `Service.updateFutureSeries`, before listing rows) and updates the targeted row plus all active rows in `series_id` with `start_at >= target.StartAt` (chronological `start_at`, not `series_index`, is intentional).
        *   When `start_at` or `end_at` changes, each future occurrence preserves its own local calendar date in `tenants.timezone` and applies the new local time-of-day and `targetDuration` (`newEndAt = newStartAt + targetDuration`); `CROSSES_MIDNIGHT` is evaluated per-row across the entire `scope: "future"` batch (comparing each row's `start_at` and `end_at` against its own original local calendar date), aborting the transaction atomically with `422` (`error.code = "CROSSES_MIDNIGHT"`, not a `VALIDATION_ERROR` detail) if any row crosses midnight.
        *   When `start_at` shifts and `rsvpDeadline` is not explicitly set or cleared, each occurrence's existing non-nil `rsvp_deadline` shifts by the same delta.
        *   `note` and `daftar_lagu_id`/`setlist_id` stay per-instance unless explicitly sent in the request. Recurrence pattern columns (`freq`, `interval`, `byWeekday`, `weekOfMonth`) are not mutable via `PATCH`.
*   **`DELETE /api/events/:id?scope=single|future` (default `"single"`)**:
    *   Inside one transaction (`s.repo.WithTx`), acquires `pg_advisory_xact_lock` via `AcquireSeriesLock` (when `series_id != nil`), soft-deletes (`deleted_at = now`) the targeted row (`single`) or target + future active rows (`future`), and recomputes `series_count` on remaining active rows in `series_id`. Soft-deleted rows remain in `events` so `extend` watermarks guard against date resurrection, while remaining occurrences keep their existing `series_index` values.

### MCP & Frontend Integration

*   **DTO & MCP Output**: Add `recurrenceByWeekday` (`[]string`, `omitempty`) and `recurrenceWeekOfMonth` (`*int`, `omitempty`) to `domain.EventResponse` and `MCPEvent`.
*   **MCP Tools (`internal/event/mcp.go`)**:
    *   Extend `MCPEventRecurrenceInput` on `event_create` with `byWeekday []string` and `weekOfMonth *int`.
    *   Register `event_extend` (`EventExtendInput`: `eventId`, `count`, `until`, `expectedSeriesCount` -> `EventExtendOutput`: `seriesId`, `addedCount`, `seriesCount`, `events`) reusing `parseMCPTimestampInLocation(until, loc, true)` so date-only `YYYY-MM-DD` resolves to end-of-day in `tenants.timezone`.
*   **Frontend (`ui/app/features/event/`)**:
    *   `EventCreatePage.tsx`: Show weekday multi-select pills (`MO..SU`) when `freq === "weekly"` (the last selected pill cannot be deselected). When `freq === "monthly"`, show a mode toggle between day-of-month (default) and nth-weekday (defaulting `byWeekday` from `startAt`'s weekday and `weekOfMonth` to `ceil(day/7)` when that is `1..4`, otherwise `-1`). Defaults apply only once `startAt` is non-empty; until then pills and nth-weekday mode start unselected.
    *   `EventDetailPage.tsx`: When `event.seriesId && event.canManage`, display a "Perpanjang Seri" link to `/event/:eventId/extend`.
    *   `EventExtendPage.tsx` (route `/event/:eventId/extend`): Offer count presets (`+4`, `+12`, `+26`, `+52` occurrences) and a custom `count` (`1..52`) or `until` date input. Convert `until` to end-of-day RFC3339 with the existing `fromLocalDatetimeInputValue("<date>T23:59:59", parokiTimezone)`. Show backend errors (including `422 RECURRENCE_LIMIT_EXCEEDED`) via `resolveEventError`.

## Alternatives Considered

### Alternative A: Background Weekly / Rolling-Horizon Auto-Generator Cron

*   **Pros**: Keeps recurring series populated automatically without manual admin action.
*   **Cons**: Requires a background worker, cursor/lock coordination to avoid duplicate generation, and explicit pause/archive controls so discontinued seasonal activities do not keep generating unwanted future occurrences.
*   **Reason for Rejection**: A cron adds a worker, cursor/lock coordination, and pause/archive controls, and silently generates occurrences for discontinued activities. Explicit `POST /api/events/:id/extend` (count presets, custom `count`/`until`) costs one admin click per batch and needs no worker.

### Alternative B: Full RFC 5545 `RRULE` String Column and Parser

*   **Pros**: Expresses arbitrary recurrence rules (`BYSETPOS`, `BYYEARDAY`, `EXDATE`) in a single industry-standard string.
*   **Cons**: Adds a third-party `RRULE` parser dependency, duplicates or replaces existing `recurrence_freq` and `recurrence_interval` columns, and complicates field-level `422 VALIDATION_ERROR` reporting and UI form binding.
*   **Reason for Rejection**: Adding structured `recurrence_by_weekday` (JSONB `[]string`) and `recurrence_week_of_month` (`*int`) columns covers the targeted daily, weekly, and monthly parish scheduling patterns using Go standard library `time.Date` arithmetic with zero new dependencies.

### Alternative C: Reject Mismatched `start_at` with `422 VALIDATION_ERROR`

*   **Pros**: Guarantees the submitted `start_at` always equals occurrence 1 exactly.
*   **Cons**: Rejects UI form and MCP requests whenever an admin leaves `start_at` on today's date while selecting "1st Friday" or "Tuesday & Thursday", forcing manual calendar lookup before submission.
*   **Reason for Rejection**: Snapping occurrence 1 forward to the first matching date `>= start_at` in `tenants.timezone` accepts any `start_at` anchor without requiring manual calendar lookup before submission.

### Alternative D: Virtual On-the-Fly Recurrence Expansion

*   **Pros**: No row multiplication in `events`; infinite schedule horizon without manual extension.
*   **Cons**: Occurrences have no concrete UUID rows until materialized on interaction, breaking foreign-key relations for `event_rsvps`, `liturgi_petugas`, per-occurrence `note`, song assignments, and reminder delivery logs.
*   **Reason for Rejection**: Infinite horizon is not worth losing per-occurrence foreign keys (`event_rsvps`, `liturgi_petugas`, `note`, songs, reminder logs). Materializing at most 52 rows per call, with a 260 active-row lifetime cap, keeps each occurrence a first-class row at the cost of manual extension.

### Alternative E: Separate `event_series` Table

*   **Pros**: Holds the pattern, canonical anchor, and watermark once; no `series_count`/`recurrence_until` fan-out; no need to derive the anchor from the earliest row; cannot drift through `single` edits.
*   **Cons**: Needs a new table, migration and backfill of existing `series_id` rows, a second write path in every series mutation, and changes to the existing flat recurrence columns already consumed by API and MCP.
*   **Reason for Rejection**: Existing series already store the pattern on rows. The earliest-row anchor plus the `MaxSeriesActiveRows` cap bounds the denormalization cost without a migration. Revisit if series exceed the cap or anchor edits become common.

### Alternative F: Row Lock or Unique Constraint Instead of Advisory Lock

*   **Pros**: `SELECT ... FOR UPDATE` on a series row or a unique `(series_id, series_index)` constraint needs no advisory-lock key convention.
*   **Cons**: Without a series table there is no single row to lock; a unique constraint alone only makes the loser fail after computing dates, forcing a retry loop, and does not protect `series_count` recomputation.
*   **Reason for Rejection**: `pg_advisory_xact_lock` serializes extend, `future` edits and deletes on one key with no new schema. Using the 2-int `pg_advisory_xact_lock(advisoryLockNamespaceEvent, hashtext(series_id::text))` (`advisoryLockNamespaceEvent = 1`) form isolates the event feature from other advisory-lock users; 32-bit `hashtext` collisions only cause benign lock contention (no deadlock, since one lock is acquired per transaction).

## Non-Functional Requirements

*   **Security & Authorization**: `POST /api/events/:id/extend` and `event_extend` enforce the same tenant isolation (`paroki_id`) and write authorization as `PATCH /api/events/:id` (`tenant:paroki-admin`, `liturgi:admin` for parish-wide `jenis == "misa"`, or active `org:admin` for organization-owned events) on both row `:id` and `template`.
*   **Performance & Bounded Transactions**: Both `CreateEvent` and `ExtendEventSeries` cap inserts at `MaxRecurrenceOccurrences = 52` rows per call inside a single PostgreSQL transaction, with `MaxSeriesActiveRows = 260` future active rows (`start_at >= now`) and `MaxSeriesTotalRows = 1000` total rows (including past and soft-deleted rows). `(paroki_id, series_id, start_at)` in `ent/schema/event.go` covers `min`/`max(start_at)`, while `series_index` lookups scan the bounded `series_id` slice.
*   **Backward Compatibility & Rollout**: Both new columns (`recurrence_by_weekday`, `recurrence_week_of_month`) are nullable. Existing recurring series with `NULL` values in both columns continue working: `weekly` keeps its existing single-weekday behavior (defaults to the anchor row's local weekday), and `monthly` switches from `time.AddDate` overflow to day-of-month clamping, which changes dates only for base days `29..31`. No backfill migration is required.

## Risks & Mitigations

*   **Concurrent `extend` / `future` Series Mutations**: Concurrent requests against the same `series_id` under PostgreSQL `READ COMMITTED` could otherwise read identical `max(start_at)` / `max(series_index)` values and produce duplicate dates or stale `series_count`. *Mitigation*: Acquire a transaction-scoped PostgreSQL advisory lock (`pg_advisory_xact_lock`) keyed on `series_id` via `AcquireSeriesLock` at the start of `ExtendSeriesTx`, `Service.updateFutureSeries`, `SoftDeleteEvent`, and `SoftDeleteFutureSeriesEvents`.
*   **`baseDay` & Phase Drift vs. Single Edits**: Relying on the latest row's `start_at` for calendar math would clamp `31st`-of-month series to `28`/`30` or shift `interval > 1` phase. *Mitigation*: Query the earliest row (`series_index ASC LIMIT 1`, including soft-deleted rows) for `baseDay` and `interval` phase, while taking time-of-day, duration, `rsvpOffset`, and metadata from `template` (latest active row) so `future` edits persist on `extend`. Accepted trade-offs: a `scope: "single"` edit on `series_index = 1` shifts `baseDay`/`interval` phase for future extensions, and a `scope: "single"` edit on the latest active row propagates to future extensions.
*   **Write Fan-Out on `series_count`**: `extend` and `DELETE` rewrite `series_count` (and `recurrence_until` on extend) on every active row in the series. *Mitigation*: `MaxSeriesTotalRows = 1000` bounds total rows in one locked transaction (`MaxSeriesActiveRows = 260` caps future active rows). `ponytail:` write fan-out on `series_count`; move to read-time `COUNT(*)` when a series exceeds ~500 rows.
*   **Retried or Accidental `extend`**: A double-submit or agent retry appends another batch without notifying members. *Mitigation*: `expectedSeriesCount` precondition (`409`), future/total caps, UI submit-disable while pending, and `seriesCount` in response; no idempotency key (Non-Goal).
*   **Soft-Deleted Watermark, 1,000-Row Ceiling & No Undelete**: Soft-deleted occurrences remain in `events` so `extend` never resurrects deleted dates; `MaxSeriesTotalRows = 1000` bounds total rows per `series_id` (a daily series hits 1,000 rows in ~2.7 years, after which admins must start a new series), and `(paroki_id, series_id, start_at)` keeps watermark latency low. Accepted risk: `DELETE scope=future` cannot be undone via `extend` (admin must create new events or a new series).

## Additional Resources

*   [Event (`event`)](./event.md) — core event lifecycle, permissions, RSVP, S3 media, `.ics` export, and reminders.
*   [Liturgi (`liturgi`)](./liturgi.md) — `liturgi_petugas` minister assignments and `["liturgi"]` UI query cache dependencies.
*   [Cantus Setlist (`cantus`)](./cantus_setlist.md) — planned `daftar_lagu_id` -> `setlist_id` rename on `events`.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Execute in three incremental phases. Each phase must compile and pass its verification checkpoint before advancing.

### Phase 1: Schema, Backend Recurrence Engine, MCP & Go Tests

#### 1. `ent/schema/event.go` (Modify)

*   **Type / Scope**: Entgo Database Schema (do not manually edit `migrations/*.sql`).
*   **Proposed Changes**: Add nullable `recurrence_by_weekday` (`field.Strings("recurrence_by_weekday").Optional()`) and `recurrence_week_of_month` (`field.Int("recurrence_week_of_month").Optional().Nillable()`) fields to `Event.Fields()`. Run `mise run ent` to regenerate the Ent client.

#### 2. `internal/event/domain/errors.go` (Modify)

*   **Type / Scope**: Go Feature Domain Errors.
*   **Proposed Changes**: Add `ErrNotRecurring = errx.New(errx.KindValidation, "EVENT_NOT_RECURRING", "Event is not part of a recurring series.")`. Recurrence rule validation continues using `domain.ValidationError(field, code, message)`.

#### 3. `internal/event/domain/dto.go` (Modify)

*   **Type / Scope**: Go Feature Domain DTOs.
*   **Proposed Changes**:
    *   Extend `EventRecurrenceInput` with `ByWeekday []string` (`json:"byWeekday,omitempty"`) and `WeekOfMonth *int` (`json:"weekOfMonth,omitempty"`).
    *   Extend `EventResponse` with `RecurrenceByWeekday []string` (`json:"recurrenceByWeekday,omitempty"`) and `RecurrenceWeekOfMonth *int` (`json:"recurrenceWeekOfMonth,omitempty"`).
    *   Add `ExtendEventSeriesRequest` (`Count *int` with `json:"count,omitempty" validate:"omitempty,min=1,max=52"`, `Until *time.Time` with `json:"until,omitempty"`, `ExpectedSeriesCount *int` with `json:"expectedSeriesCount,omitempty"`) and `ExtendEventSeriesResponse` (`SeriesID uuid.UUID` with `json:"seriesId"`, `AddedCount int` with `json:"addedCount"`, `SeriesCount int` with `json:"seriesCount"`, `Events []EventResponse` with `json:"events"`).

#### 4. `internal/event/repo/event.go` (Modify)

*   **Type / Scope**: Go Feature Repository.
*   **Proposed Changes**:
    *   Add `RecurrenceByWeekday []string` and `RecurrenceWeekOfMonth *int` to `CreateEventInput` and persist them in `buildEventCreate` (used by `CreateEvent` and `CreateEventsBulk`).
    *   Add `GetSeriesAnchorAndWatermark(ctx, parokiID, seriesID)` querying all rows in `series_id` (including soft-deleted) to return the earliest row (`anchor`, supplying `start_at`, `end_at`, and `rsvp_deadline`), `maxStartAt`, and `maxSeriesIndex`, plus `GetLatestActiveInSeries(ctx, parokiID, seriesID)` returning the latest active row (`deleted_at IS NULL`, ordered by `start_at DESC, series_index DESC`).
    *   Add `AcquireSeriesLock(ctx, seriesID uuid.UUID) error` on the transaction-bound repository, executing `SELECT pg_advisory_xact_lock($1, hashtext($2::text))` with `advisoryLockNamespaceEvent` (`int32 = 1`) and `seriesID.String()`. Every series mutation calls it as its first statement inside the transaction.
    *   Add `ExtendSeriesTx(ctx, parokiID, seriesID, inputs, newUntil, clearUntil)`: calls `AcquireSeriesLock`, inserts `inputs` via `buildEventCreate`/`CreateEventsBulk`, recounts active rows, updates `series_count` (and `recurrence_until = newUntil` or `NULL` when `clearUntil == true`) on all active rows, and returns inserted rows + updated `seriesCount`.
    *   Change `SoftDeleteEvent` to `SoftDeleteEvent(ctx, parokiID uuid.UUID, eventID uuid.UUID, seriesID *uuid.UUID, at time.Time)`; when `seriesID != nil` it calls `AcquireSeriesLock` first and recomputes `series_count` on remaining active rows after the soft-delete. Update `SoftDeleteFutureSeriesEvents` the same way (lock, soft-delete, recompute `series_count`). Callers run both inside `s.repo.WithTx`.

#### 5. `internal/event/service/event.go` (Modify)

*   **Type / Scope**: Go Feature Service (Recurrence Engine & Business Logic).
*   **Proposed Changes**:
    *   Extract `canManageEvent(ctx, p authx.Principal, existing *ent.Event) error` from `UpdateEvent` and `DeleteEvent` (`p` is the authenticated caller principal).
    *   Replace the inline `stepStart` closure in `expandRecurrenceInputs` with a pure `generateRecurrenceDates(params, loc)` helper handling:
        *   `daily` interval stepping;
        *   `weekly` Monday-first sorted `MO..SU` multi-day blocks;
        *   `monthly` day-of-month clamping (`29..31` anchored to `anchorStartLocal.Day()`);
        *   `monthly` nth-weekday (`weekOfMonth` `1..4, -1` + single `byWeekday`);
        *   create snapping (`>= anchorStartLocal`) and extend filtering (`> thresholdLocal`).
    *   Enforce the cross-field validation matrix via `domain.ValidationError(field, code, message)` using exact `field` paths (`recurrence.freq`, `recurrence.interval`, `recurrence`, `recurrence.count`, `recurrence.until`, `recurrence.byWeekday`, `recurrence.weekOfMonth` on create; `count`, `until` on extend).
    *   Implement `ExtendEventSeries(ctx, p authx.Principal, eventID uuid.UUID, req domain.ExtendEventSeriesRequest)` enforcing `canManageEvent` on both `:id` and `template`, `ErrNotRecurring`, `MaxSeriesActiveRows = 260` (future active rows `start_at >= now`), and `MaxSeriesTotalRows = 1000`, cloning shared fields (`org_id`, `title`, `jenis`, `description`, `location`, `location_url`, `place_id`, `cover_url`, `cover_s3_key`, `attachments`, `visibility`, `rsvp_enabled`), forcing `status = "scheduled"`, omitting `note` and `daftar_lagu_id` (or `setlist_id` after [Cantus Setlist (`cantus`)](./cantus_setlist.md)), setting `created_by = p.UserID`, applying `rsvpOffset` from `template` to `rsvp_deadline` when `template` has one, calling `ExtendSeriesTx`, and skipping `notifyEventCreated`.
    *   Populate `RecurrenceByWeekday` and `RecurrenceWeekOfMonth` in `toEventResponse` (both are plain `*ent.Event` fields).
    *   In `Service.updateFutureSeries`, call `txRepo.AcquireSeriesLock(ctx, seriesID)` inside `s.repo.WithTx` before `txRepo.ListFutureSeriesEvents`.

#### 6. `internal/event/handler/event.go` & `internal/event/handler/handler.go` (Modify)

*   **Type / Scope**: Go Fiber v3 HTTP Handler, Route Wiring & Swag v2 Annotations.
*   **Proposed Changes**:
    *   In `handler/event.go`, add `ExtendEventSeries(c fiber.Ctx) error` parsing the `:id` UUID and the JSON body (via `decodeStrictJSON`) into `domain.ExtendEventSeriesRequest`, delegating to `h.service.ExtendEventSeries`, and returning `201 Created` (`httpx.Created`) with `httpx.Envelope[domain.ExtendEventSeriesResponse]`, documented with Swag v2 annotations (`@ID extendEventSeries`, `@Router /events/{id}/extend [post]`).
    *   In `handler/handler.go`, mount `events.Post("/:id/extend", h.ExtendEventSeries)` directly on the `events` group with no extra middleware (matching `PATCH /:id`); `service.ExtendEventSeries` enforces `canManageEvent`.

#### 7. `internal/event/event.go` (Modify)

*   **Type / Scope**: Go Feature Facade.
*   **Proposed Changes**: Re-export `ExtendEventSeriesRequest`, `ExtendEventSeriesResponse`, and `ErrNotRecurring` on the `event` package facade.

#### 8. `internal/event/mcp.go` (Modify)

*   **Type / Scope**: Go MCP Tools.
*   **Proposed Changes**:
    *   Add `RecurrenceByWeekday []string` and `RecurrenceWeekOfMonth *int` to `MCPEvent` and map them in `toMCPEvent`.
    *   Add `ByWeekday []string` and `WeekOfMonth *int` to `MCPEventRecurrenceInput`, forwarding them in `mcpEventCreate` and reusing `parseMCPTimestampInLocation(..., true)` for `until`.
    *   Add `EventExtendInput`, `EventExtendOutput`, and `mcpEventExtend` (reusing `parseMCPTimestampInLocation(..., true)` for `until`), and register `event_extend` in `RegisterMCP`.

#### 9. `api/swagger.json` & `ui/app/shared/api/schema.d.ts` (Modify — Generated)

*   **Type / Scope**: Generated OpenAPI 3.1 Spec & TypeScript Schema.
*   **Proposed Changes**: Run `mise run api` to regenerate both files.

#### 10. `internal/event/event_test.go` & `internal/event/mcp_test.go` (Modify)

*   **Type / Scope**: Go Unit & API Integration Tests (`testutil.ApiTestSuite`).
*   **Proposed Changes**:
    *   Test `monthly` nth-weekday (`1st FR`, `-1 SU`), `weekly` multi-day (`["TU", "TH"]`) forward snapping, and `monthly` day-of-month clamping (`Jan 31 -> Feb 28/29 -> Mar 31`).
    *   Test every cross-field `422 VALIDATION_ERROR` case (`field` and `code` assertions).
    *   Test `POST /api/events/:id/extend`: concurrent `extend` vs `future` edit, `MaxSeriesActiveRows` cap, `interval > 1` phase after extend, legacy series with `NULL` pattern columns, `future` edit followed by `extend`, lapsed series (threshold `now`), `expectedSeriesCount` mismatch `409`, DST gap/overlap wall-clock times, `count = 1` on `monthly`, `until` bound, `org_id` and shared field cloning, `note` and `daftar_lagu_id`/`setlist_id` unset on new rows, canonical `baseDay` preservation after short months, soft-deleted tail protection, monotonic `series_index`, `series_count` recomputation on `extend` and `DELETE`, `recurrence_until` clearing on `count` extend, `422 EVENT_NOT_RECURRING`, `403 EVENT_FORBIDDEN`, and verify `notifyEventCreated` is not called.
    *   Test `event_create` with `byWeekday`/`weekOfMonth` and `event_extend` with date-only `YYYY-MM-DD` `until` in `mcp_test.go`.

#### Phase 1 Checkpoint

Run `mise run ent && mise run api && mise run qc:api`.

---

### Phase 2: Frontend Recurrence UI, Presets & Unit Tests

#### 11. `ui/app/features/event/api/types.ts`, `ui/app/features/event/api/errors.ts`, `ui/app/features/event/api/actions.ts` (Modify)

*   **Type / Scope**: Frontend TanStack Query API Layer.
*   **Proposed Changes**:
    *   Export `ExtendEventSeriesRequest` and `ExtendEventSeriesResponse` from `~/shared/api/schema` in `types.ts`.
    *   Add `EVENT_NOT_RECURRING` and `SERIES_CHANGED` Indonesian messages to `EVENT_ERRORS` in `errors.ts`.
    *   Add `useExtendEventSeries(eventId: string)` mutation hook calling `POST /events/{id}/extend` and invalidating `eventKeys.all` and `["liturgi"]` (refreshes Mass schedules in Liturgi views) in `actions.ts`.

#### 12. `ui/app/features/event/model.ts` & `ui/app/features/event/model.test.ts` (Modify)

*   **Type / Scope**: Frontend Feature Domain Helpers & Unit Tests.
*   **Proposed Changes**: Add `WeekdayCode` (`MO..SU`), `WeekOfMonth` (`1 | 2 | 3 | 4 | -1`), Indonesian weekday/ordinal label maps, `formatRecurrenceSummary(...)`, and `EXTEND_COUNT_PRESETS = [4, 12, 26, 52]` (no client-side recurrence math). Add unit tests in `model.test.ts`.

#### 13. `ui/app/features/event/pages/EventExtendPage.tsx` & `ui/app/features/event/routes.ts` (Create / Modify)

*   **Type / Scope**: Frontend Route Page.
*   **Proposed Changes**: Create a full-page route `/event/:eventId/extend` that loads the event, calls `useExtendEventSeries(eventId)` passing `expectedSeriesCount: event.seriesCount`, and offers `EXTEND_COUNT_PRESETS` buttons plus custom `count` (`1..52`) or `until` date input (converted with `fromLocalDatetimeInputValue("<date>T23:59:59", parokiTimezone)`). Show errors via `resolveEventError`. Register the route in `routes.ts`; navigate back to `/event/:eventId` on success.

#### 14. `ui/app/features/event/pages/EventCreatePage.tsx` & `ui/app/features/event/pages/EventDetailPage.tsx` (Modify)

*   **Type / Scope**: Frontend Route Pages.
*   **Proposed Changes**:
    *   In `EventCreatePage.tsx`, add 7-day multi-select pills (`Sen..Min` -> `MO..SU`, defaulting to `startAt`'s weekday once `startAt` is set; the last selected pill cannot be deselected) when `freq === "weekly"`, and a mode toggle ("Tanggal sama setiap bulan" vs. "Hari tertentu setiap bulan" defaulting `byWeekday` from `startAt` and `weekOfMonth` to `ceil(day/7)` when that is `1..4`, otherwise `-1`) when `freq === "monthly"`.
    *   In `EventDetailPage.tsx`, display `formatRecurrenceSummary` and render a "Perpanjang Seri" link to `/event/:eventId/extend` when `event.seriesId && event.canManage`.

#### Phase 2 Checkpoint

Run `mise run qc:ui`.

---

### Phase 3: Design Docs & EGM Contracts

#### 15. `docs/designs/event.md` & `docs/designs/SITEMAP.md` (Modify)

*   **Type / Scope**: Design Specifications & Index.
*   **Proposed Changes**: `./event.md` already links to `./event_recurrence.md` and holds no duplicated recurrence rules; verify that still holds, and ensure `./SITEMAP.md` lists `event_recurrence.md`.

#### 16. Co-located Feature `EGM.md` Contracts (Modify)

*   **Type / Scope**: EGM Directory Contracts (`internal/event/EGM.md`, `internal/event/domain/EGM.md`, `internal/event/repo/EGM.md`, `internal/event/service/EGM.md`, `internal/event/handler/EGM.md`, `ui/app/features/event/EGM.md`, `ui/app/features/event/api/EGM.md`, `ui/app/features/event/pages/EGM.md`).
*   **Proposed Changes**: Update directory contracts to reflect `recurrence_by_weekday`, `recurrence_week_of_month`, `POST /api/events/:id/extend`, `event_extend` MCP tool, and `EventExtendPage`.

#### Phase 3 Checkpoint

Run `mise run qc`.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
