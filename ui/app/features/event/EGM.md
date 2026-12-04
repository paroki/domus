# event

## Overview

Parish events feature module supporting event creation (including recurring schedules), cover/attachment uploads, lifecycle/visibility badges, and parishioner RSVPs.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Events in `~/apps`.
- `EventLifecycle`, `EventVisibility`, `EventStatus`, `RSVPStatus`, `RecurrenceFreq`, `EventScope`, `WeekdayCode`, `WeekOfMonth`, `MAX_RECURRENCE_OCCURRENCES`, `EXTEND_COUNT_PRESETS`, `WEEKDAY_CODES`, `WEEKDAY_SHORT_LABELS`, `WEEKDAY_LABELS`, `WEEK_OF_MONTH_OPTIONS`, `WEEK_OF_MONTH_LABELS`, `recurrenceFreqLabel`, `formatRecurrenceBadge`, `formatRecurrenceSummary`, `EventTypeOption`, `DEFAULT_EVENT_TYPES`, `mergeEventTypeOptions`, `eventTypeLabel`, `computeEventLifecycle`, `lifecycleMeta`, `visibilityMeta`, `rsvpStatusMeta`, `DEFAULT_PAROKI_TIMEZONE`, `formatParokiTimezoneShort`, `toLocalDatetimeInputValue`, `fromLocalDatetimeInputValue`, `formatEventRange`, `EventDetailTab`, `isParishMassEvent`, `canCreateParishMisa`, `parseEventDetailTab` [model.ts:computeEventLifecycle] — Event recurrence (`WeekdayCode`, `WeekOfMonth`, `EXTEND_COUNT_PRESETS`, `formatRecurrenceSummary`), lifecycle, visibility, RSVP status, timezone-aware datetime helpers, and unified detail tab/parish-Mass helpers.
- `default` [routes.ts:default] — Route definitions for `/event`, `/event/new`, `/event/:eventId/extend`, and `/event/:eventId/rsvp`. `/event/:eventId` is mounted by `UnifiedEventDetailPage` in `~/shell` via `~/routes.ts`.
- `api`: [./api/EGM.md](./api/EGM.md) — Event/RSVP queries, CRUD/extend/media mutations, error mapping, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `EventMediaUploadButton` and accepted MIME constants.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Events list, creation, detail (`EventDetailPage`, rendered by `UnifiedEventDetailPage`), series extension (`EventExtendPage`), and RSVP pages.

## Invariants

- Recurring event generation is capped at `MAX_RECURRENCE_OCCURRENCES` (`52`) [model.ts:MAX_RECURRENCE_OCCURRENCES].
- `/event/:eventId?tab=info|petugas|daftar-lagu|lagu|rsvp` is the single detail URL; unknown or disallowed tabs fall back to the first allowed tab [model.ts:parseEventDetailTab].
- Event datetime conversions default to `DEFAULT_PAROKI_TIMEZONE` (`"Asia/Makassar"`) when no parish timezone is provided [model.ts:DEFAULT_PAROKI_TIMEZONE].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
