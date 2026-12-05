# event

## Overview

Parish events feature module supporting event creation (including recurring schedules), `scope` (`organisasi | paroki | terbuka`), cover/attachment uploads, lifecycle/scope badges, parishioner RSVPs, QR check-in, and public guest registration.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Events in `~/apps`.
- `EventLifecycle`, `EventScope`, `EventStatus`, `RSVPStatus`, `RecurrenceFreq`, `EventApplyTo`, `WeekdayCode`, `WeekOfMonth`, `MAX_RECURRENCE_OCCURRENCES`, `EXTEND_COUNT_PRESETS`, `WEEKDAY_CODES`, `WEEKDAY_SHORT_LABELS`, `WEEKDAY_LABELS`, `WEEK_OF_MONTH_OPTIONS`, `WEEK_OF_MONTH_LABELS`, `recurrenceFreqLabel`, `formatRecurrenceBadge`, `formatRecurrenceSummary`, `EventTypeOption`, `DEFAULT_EVENT_TYPES`, `mergeEventTypeOptions`, `eventTypeLabel`, `computeEventLifecycle`, `lifecycleMeta`, `scopeMeta`, `rsvpStatusMeta`, `DEFAULT_PAROKI_TIMEZONE`, `formatParokiTimezoneShort`, `toLocalDatetimeInputValue`, `fromLocalDatetimeInputValue`, `formatEventRange`, `EventDetailTab`, `isParishMassEvent`, `canCreateParishMisa`, `parseEventDetailTab` [model.ts:computeEventLifecycle] — Event recurrence (`WeekdayCode`, `WeekOfMonth`, `EXTEND_COUNT_PRESETS`, `formatRecurrenceSummary`), lifecycle, `scope` (`scopeMeta`), `EventApplyTo`, RSVP status, timezone-aware datetime helpers, and unified detail tab/parish-Mass helpers.
- `SavedPublicGuest`, `guestStorageKey`, `loadSavedGuest`, `saveGuestToStorage`, `clearGuestFromStorage` [guestStorage.ts:loadSavedGuest] — `localStorage` persistence (`domus:event:guest:${shareToken}`) for public guest tickets on shared devices.
- `default` [routes.ts:default] — Route definitions for `/event`, `/event/new`, `/event/:eventId/extend`, `/event/:eventId/rsvp`, `/event/:eventId/checkin`, and `/event/:eventId/checkin/poster`. `/event/:eventId` is mounted by `UnifiedEventDetailPage` in `~/shell`, and public `/e/:shareToken/*` routes are mounted outside `RequireAuth` in `~/routes.ts`.
- `api`: [./api/EGM.md](./api/EGM.md) — Event/RSVP/check-in/public queries, CRUD/extend/media/check-in mutations, error mapping, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `EventMediaUploadButton` and accepted MIME constants.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Events list, creation, detail (`EventDetailPage`), series extension (`EventExtendPage`), RSVP, organizer check-in (`EventCheckinPage`, `EventCheckinPosterPage`), and public guest/self-check-in pages (`PublicEventPage`, `PublicGuestStatusPage`, `PublicSelfCheckinPage`).

## Invariants

- Recurring event generation is capped at `MAX_RECURRENCE_OCCURRENCES` (`52`) [model.ts:MAX_RECURRENCE_OCCURRENCES].
- `/event/:eventId?tab=info|petugas|daftar-lagu|lagu|rsvp` is the single detail URL; unknown or disallowed tabs fall back to the first allowed tab [model.ts:parseEventDetailTab].
- Event datetime conversions default to `DEFAULT_PAROKI_TIMEZONE` (`"Asia/Makassar"`) when no parish timezone is provided [model.ts:DEFAULT_PAROKI_TIMEZONE].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
