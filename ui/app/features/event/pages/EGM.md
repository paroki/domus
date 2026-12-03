# pages

## Overview

Route pages for listing parish events, creating new (optionally recurring) events, and viewing/managing event details and RSVPs.

## Interface

- `meta`, `default` (`EventsPage`) [EventsPage.tsx:EventsPage] — Event directory with filtering, lifecycle badges, and quick RSVP actions (`/event`).
- `meta`, `default` (`EventCreatePage`) [EventCreatePage.tsx:EventCreatePage] — Event creation form with recurrence, visibility, and media upload support (`/event/new`).
- `meta`, `default` (`EventDetailPage`) [EventDetailPage.tsx:EventDetailPage] — Contextual tabbed event detail (info/petugas/lagu/rsvp), inline editing (`?edit=1`), deletion, and attachments. Rendered via `UnifiedEventDetailPage` at `/event/:eventId`; liturgi tabs come from `useLiturgiEventExtension` for parish Mass events.
- `meta`, `default` (`EventRsvpPage`) [EventRsvpPage.tsx:EventRsvpPage] — RSVP page (`/event/:eventId/rsvp`).

## Invariants

- None

## Side Effects

- Executes event create/update/delete and RSVP mutations via `mutateAsync` and navigates on create/delete [EventsPage.tsx:EventsPage] [EventCreatePage.tsx:EventCreatePage] [EventDetailPage.tsx:EventDetailPage].

## Verification

- Run: `npm run typecheck`
