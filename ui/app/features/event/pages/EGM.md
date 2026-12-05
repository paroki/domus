# pages

## Overview

Route pages for listing parish events, creating new (optionally recurring) events, extending recurring series, viewing/managing event details and RSVPs, organizer QR check-in/poster management, and public guest registration/self-check-in.

## Interface

- `meta`, `default` (`EventsPage`) [EventsPage.tsx:EventsPage] — Event directory with filtering, lifecycle badges, and quick RSVP actions (`/event`).
- `meta`, `default` (`EventCreatePage`) [EventCreatePage.tsx:EventCreatePage] — Event creation form with recurrence (`weekly` multi-day `MO..SU` pills, `monthly` day-of-month vs. nth-weekday mode toggle), `scope` (`organisasi | paroki | terbuka`), check-in settings, and media upload support (`/event/new`).
- `meta`, `default` (`EventDetailPage`) [EventDetailPage.tsx:EventDetailPage] — Contextual tabbed event detail (info/petugas/lagu/rsvp), recurrence summary (`formatRecurrenceSummary`), "Perpanjang Seri" link to `/event/:eventId/extend` when `seriesId && canManage`, inline editing (`?edit=1`), deletion, and attachments. Rendered via `UnifiedEventDetailPage` at `/event/:eventId`; liturgi tabs come from `useLiturgiEventExtension` for parish Mass events.
- `meta`, `default` (`EventExtendPage`) [EventExtendPage.tsx:EventExtendPage] — On-demand recurring series extension page (`/event/:eventId/extend`) offering `EXTEND_COUNT_PRESETS` (`+4`, `+12`, `+26`, `+52`), custom `count` (`1..52`), or `until` date input using `useExtendEventSeries(eventId)` with `expectedSeriesCount` concurrency guard.
- `meta`, `default` (`EventRsvpPage`) [EventRsvpPage.tsx:EventRsvpPage] — RSVP page (`/event/:eventId/rsvp`).
- `meta`, `default` (`EventCheckinPage`) [EventCheckinPage.tsx:EventCheckinPage] — Organizer/scanner console (`/event/:eventId/checkin`) for camera/manual QR scanning, walk-in registration, guest approval/rejection, check-in roster/CSV export, and venue QR rotation.
- `meta`, `default` (`EventCheckinPosterPage`) [EventCheckinPosterPage.tsx:EventCheckinPosterPage] — Printable A4 venue self-check-in QR poster (`/event/:eventId/checkin/poster`).
- `meta`, `default` (`PublicEventPage`) [PublicEventPage.tsx:PublicEventPage] — Public event landing page (`/e/:shareToken`) with guest registration (`terbuka`) or parishioner login prompt (`paroki`).
- `meta`, `default` (`PublicGuestStatusPage`) [PublicGuestStatusPage.tsx:PublicGuestStatusPage] — Public guest registration status and `uqr` QR ticket view (`/e/:shareToken/status/:statusToken`).
- `meta`, `default` (`PublicSelfCheckinPage`) [PublicSelfCheckinPage.tsx:PublicSelfCheckinPage] — Venue QR self-check-in page (`/e/:shareToken/checkin?v=<sig>`) for authenticated parishioners and saved/ticket-code public guests.

## Invariants

- None

## Side Effects

- Executes event create/update/extend/delete, RSVP, guest moderation, check-in, and public registration mutations via `mutateAsync`, persists public guest tokens in `localStorage` (`guestStorage.ts`), and navigates on create/extend/delete/register [EventsPage.tsx:EventsPage] [EventCreatePage.tsx:EventCreatePage] [EventDetailPage.tsx:EventDetailPage] [EventExtendPage.tsx:EventExtendPage] [EventCheckinPage.tsx:EventCheckinPage] [PublicEventPage.tsx:PublicEventPage].

## Verification

- Run: `npm run typecheck`
