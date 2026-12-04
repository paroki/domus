# pages

## Overview

Route pages for listing parish events, creating new (optionally recurring) events, extending recurring series, and viewing/managing event details and RSVPs.

## Interface

- `meta`, `default` (`EventsPage`) [EventsPage.tsx:EventsPage] — Event directory with filtering, lifecycle badges, and quick RSVP actions (`/event`).
- `meta`, `default` (`EventCreatePage`) [EventCreatePage.tsx:EventCreatePage] — Event creation form with recurrence (`weekly` multi-day `MO..SU` pills, `monthly` day-of-month vs. nth-weekday mode toggle), visibility, and media upload support (`/event/new`).
- `meta`, `default` (`EventDetailPage`) [EventDetailPage.tsx:EventDetailPage] — Contextual tabbed event detail (info/petugas/lagu/rsvp), recurrence summary (`formatRecurrenceSummary`), "Perpanjang Seri" link to `/event/:eventId/extend` when `seriesId && canManage`, inline editing (`?edit=1`), deletion, and attachments. Rendered via `UnifiedEventDetailPage` at `/event/:eventId`; liturgi tabs come from `useLiturgiEventExtension` for parish Mass events.
- `meta`, `default` (`EventExtendPage`) [EventExtendPage.tsx:EventExtendPage] — On-demand recurring series extension page (`/event/:eventId/extend`) offering `EXTEND_COUNT_PRESETS` (`+4`, `+12`, `+26`, `+52`), custom `count` (`1..52`), or `until` date input using `useExtendEventSeries(eventId)` with `expectedSeriesCount` concurrency guard.
- `meta`, `default` (`EventRsvpPage`) [EventRsvpPage.tsx:EventRsvpPage] — RSVP page (`/event/:eventId/rsvp`).

## Invariants

- None

## Side Effects

- Executes event create/update/extend/delete and RSVP mutations via `mutateAsync` and navigates on create/extend/delete [EventsPage.tsx:EventsPage] [EventCreatePage.tsx:EventCreatePage] [EventDetailPage.tsx:EventDetailPage] [EventExtendPage.tsx:EventExtendPage].

## Verification

- Run: `npm run typecheck`
