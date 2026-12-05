# Event Service

## Overview
Implements business logic for parish and organization events: RBAC/visibility enforcement, recurring series expansion and future-scope updates, RSVP lifecycle and summaries, S3 media upload/URL resolution, RFC 5545 `.ics` export, and quiet-hour-aware reminder/change notifications.

## Interface
- `[service.go:DefaultParokiTimezone]` (`Asia/Makassar`), `[service.go:OrgInfo]`, `[service.go:ParokiInfo]`, `[service.go:OrgReader]`, `[service.go:ParokiReader]`, `[service.go:NotificationPayload]`, `[service.go:Notifier]`, `[service.go:Config]`: Cross-feature adapter interfaces, DTOs, and runtime configuration.
- `[service.go:Service]`, `[service.go:New]`, `[service.go:Service.SetNotifier]`, `[service.go:Service.SetS3Client]`, `[service.go:Service.ResolveParokiLocation]`: Service lifecycle, dependency wiring, and parish timezone resolution.
- `[event.go:Service.SearchEvents]`, `[event.go:Service.GetEvent]`, `[event.go:Service.CreateEvent]`, `[event.go:Service.ExtendEventSeries]`, `[event.go:Service.UpdateEvent]`, `[event.go:Service.DeleteEvent]`: Event search, detail retrieval, creation (single or recurring), on-demand series extension, partial/future-series update, and soft-deletion.
- `[event.go:generateRecurrenceDates]`: Pure local-timezone recurrence stepper supporting `daily`, multi-day `weekly` (`recurrence_by_weekday`), `monthly` day-of-month clamping (`29..31`), and `monthly` nth-weekday (`recurrence_week_of_month` + `recurrence_by_weekday`).
- `[rsvp.go:Service.UpsertRSVP]`, `[rsvp.go:Service.DeleteRSVP]`, `[rsvp.go:Service.GetRSVPSummary]`, `[rsvp.go:Service.SearchRSVPs]`: Attendee RSVP management and attendance roster/summary queries.
- `[media_ics.go:Service.UploadMedia]`, `[media_ics.go:Service.BuildEventICS]`: S3 media/document upload and RFC 5545 `.ics` calendar generation.
- `[reminder.go:Service.RunReminderTick]`, `[reminder.go:Service.StartReminderScheduler]`: Scheduled `h-24h` and `h-1h` event reminder dispatcher and background ticker loop.

## Invariants
- `[service.go:New]`: Defaults `Config.DefaultVisibility` to `"public"` and `Config.RSVPGracePeriod` to `30 * time.Minute` when unset/non-positive.
- `[event.go:Service.CreateEvent]`, `[event.go:Service.UpdateEvent]`, `[event.go:Service.DeleteEvent]`: Organization-owned events require `org:admin`; parish-level events (`OrgID == nil`) require `tenant:paroki-admin` (or `liturgi:admin` specifically when `jenis == "misa"`) and must have `public` visibility.
- `[event.go:validateTimeRange]`: Enforces `endAt > startAt` and `rsvpDeadline <= endAt` (returning `domain.ErrInvalidTimeRange`).
- `[event.go:expandRecurrenceInputs]`, `[event.go:generateRecurrenceDates]`: Requires exactly one of `count` (`2..52`) or `until` (producing `2..52` occurrences), computing each occurrence in the parish local timezone (`tenants.timezone`) with forward snapping, month-end clamping, and storing UTC timestamps with shared `seriesId`.
- `[event.go:Service.ExtendEventSeries]`: Acquires `AcquireSeriesLock` (`pg_advisory_xact_lock`), checks `ErrNotRecurring`, `ErrSeriesChanged` (when `ExpectedSeriesCount` mismatches), and `MaxSeriesActiveRows` (`260`) / `MaxSeriesTotalRows` (`1000`), generates `1..52` new dates satisfying both calendar-date watermark (`> maxStartAt` local date) and future timestamp (`> now`) via `generateRecurrenceDates`, clones shared metadata from the latest active row via `ExtendSeriesTx`, and skips `notifyEventCreated`.
- `[event.go:Service.updateFutureSeries]`: Acquires `AcquireSeriesLock`, preserves wall-clock time-of-day deltas across future occurrences in parish timezone (returning `domain.ErrCrossesMidnight` if any row crosses midnight), and validates time ranges for every updated row inside a single `repo.WithTx` transaction.
- `[rsvp.go:Service.isRSVPOpen]`: RSVP is open only when status is not `cancelled`, `rsvpEnabled` is true, and `now <= cutoff` (`rsvpDeadline` if set, otherwise `startAt + RSVPGracePeriod`).
- `[media_ics.go:Service.UploadMedia]`, `[media_ics.go:detectEventMIME]`, `[media_ics.go:validateAndConvertAttachments]`: Restricts uploads to parish/liturgi/org admins, `<= 20 MiB`, allowed image/PDF/document MIME types, and at most `domain.MaxEventAttachments` (10) attachments per event with valid `http`/`https` URLs.
- `[reminder.go:Service.RunReminderTick]`: Suppresses reminders during user local quiet hours (`22:00..06:00`), shifts `h-24h` reminders falling in quiet hours earlier to `20:00` local, and resolves parish Mass (`jenis == "misa"`) change/cancellation notifications to `/liturgi/<id>` including active `liturgi_petugas`.

## Side Effects
- `[service.go:Service.SetS3Client]`: Acquires `s3Mu` write lock to hot-reload the S3 client.
- `[media_ics.go:Service.UploadMedia]`: Uploads objects to S3 under `events/<parokiId>/YYYY/MM/<uuid>-<safeName>` and resolves 1-hour URLs.
- `[event.go:Service.CreateEvent]`, `[event.go:Service.ExtendEventSeries]`, `[event.go:Service.UpdateEvent]`, `[event.go:Service.DeleteEvent]`, `[rsvp.go:Service.UpsertRSVP]`, `[rsvp.go:Service.DeleteRSVP]`: Mutates PostgreSQL rows via `repo.Repository`.
- `[reminder.go:Service.notifyEventCreated]`, `[reminder.go:Service.notifyEventUpdated]`, `[reminder.go:Service.notifyEventCancelled]`, `[reminder.go:Service.RunReminderTick]`: Dispatches user notifications and cleans up notification logs older than 7 days via `Notifier`.
- `[reminder.go:Service.StartReminderScheduler]`: Spawns a background goroutine with a `time.NewTicker` running until `ctx.Done()`.

## Verification
- Run: `go test ./internal/event/service/...`
