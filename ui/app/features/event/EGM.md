# event

## Overview

Parish events feature module supporting event creation (including recurring schedules), cover/attachment uploads, lifecycle/visibility badges, and parishioner RSVPs.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Events in `~/apps`.
- `EventLifecycle`, `EventVisibility`, `EventStatus`, `RSVPStatus`, `RecurrenceFreq`, `EventScope`, `MAX_RECURRENCE_OCCURRENCES`, `recurrenceFreqLabel`, `formatRecurrenceBadge`, `EventTypeOption`, `DEFAULT_EVENT_TYPES`, `mergeEventTypeOptions`, `eventTypeLabel`, `computeEventLifecycle`, `lifecycleMeta`, `visibilityMeta`, `rsvpStatusMeta`, `DEFAULT_PAROKI_TIMEZONE`, `formatParokiTimezoneShort`, `toLocalDatetimeInputValue`, `fromLocalDatetimeInputValue`, `formatEventRange` [model.ts:computeEventLifecycle] — Event recurrence, lifecycle, visibility, RSVP status, and timezone-aware datetime helpers.
- `default` [routes.ts:default] — Route definitions for `/event`, `/event/new`, and `/event/:eventId`.
- `api`: [./api/EGM.md](./api/EGM.md) — Event/RSVP queries, CRUD/media mutations, error mapping, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `EventMediaUploadButton` and accepted MIME constants.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Events list, creation, and detail pages.

## Invariants

- Recurring event generation is capped at `MAX_RECURRENCE_OCCURRENCES` (`52`) [model.ts:MAX_RECURRENCE_OCCURRENCES].
- Event datetime conversions default to `DEFAULT_PAROKI_TIMEZONE` (`"Asia/Makassar"`) when no parish timezone is provided [model.ts:DEFAULT_PAROKI_TIMEZONE].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
