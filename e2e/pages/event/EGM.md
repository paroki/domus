# Event Page Objects

## Overview

Provides Playwright Page Object Models for the events directory/creation flow (`EventsPage`) and individual event detail, RSVP, calendar export, and liturgy shortcut views (`EventDetailPage`).

## Interface

- `EventsPage` (`[events.page.ts:EventsPage]`): Extends `BasePage`; exposes directory checks (`expectLoaded`, `expectCreateButtonVisible`, `expectEventCardVisible`, `expectEventCardNotVisible`, `expectEventCardsCount`, `expectEventCardWithBadge`, `expectTimeRangeTimezone`), event creation (`createEvent`, `expectCreatedRedirect`, `expectFormError`), filtering/search (`filterByOrganizer`, `filterByJenis`, `filterByVisibility`, `filterByStatus`, `toggleMyOrgsOnly`, `search`), and card interactions (`quickRsvp`, `openEventDetail`, `openEventDetailWithBadge`).
- `EventDetailPage` (`[event-detail.page.ts:EventDetailPage]`): Extends `BasePage`; exposes detail assertions (`expectLoaded`, `expectBadges`, `expectLocationVisible`, `expectTimezoneVisible`, `expectSummaryDenominatorText`, `expectAdminActionsVisible`, `expectNoteVisible`, `expectLocationUrlLink`), event mutations (`editEvent`, `editNote`, `cancelEvent`, `rescheduleEvent`, `deleteEvent`), RSVP workflows (`submitRsvp`, `removeRsvp`, `expectRsvpClosed`, `expectRsvpOpen`, `expectRsvpRestrictedBanner`, `expectSummaryCounts`, `expectAttendeeVisible`, `expectRsvpStatus`, `expectRsvpRemoved`), ICS verification (`verifyIcsDownload`), and liturgy navigation (`expectLiturgiShortcutVisible`, `clickLiturgiShortcut`).

## Invariants

- `verifyIcsDownload` asserts the link `href` ends with `/ics`, returns HTTP `200` with `text/calendar` content type, and includes `BEGIN:VCALENDAR`, `BEGIN:VEVENT`, `SUMMARY:<expectedSummary>`, and optionally `URL:<expectedLocationUrl>` (`[event-detail.page.ts:verifyIcsDownload]`).
- `expectSummaryCounts` maps the four `div.grid.sm:grid-cols-4 > div` summary cards strictly in order: `going`, `maybe`, `notGoing`, and optional `unresponded` (`[event-detail.page.ts:expectSummaryCounts]`).
- `EventsPage` filter selects are indexed positionally inside the filter bar (`0` organizer, `1` jenis, `2` visibility, `3` status) (`[events.page.ts:filterByOrganizer]`, `[events.page.ts:filterByJenis]`, `[events.page.ts:filterByVisibility]`, `[events.page.ts:filterByStatus]`).
- `expectCreatedRedirect` and `openEventDetailWithBadge` require navigation to `/\/event\/(?!new$)[^/]+$/` (`[events.page.ts:expectCreatedRedirect]`, `[events.page.ts:openEventDetailWithBadge]`).

## Side Effects

- Executes an HTTP `GET` request via `this.page.request.get(href)` to validate `.ics` calendar exports (`[event-detail.page.ts:verifyIcsDownload]`).
- Mutates event records, notes, recurrence series, and user RSVPs through browser form submissions and confirmation dialogs (`[events.page.ts:EventsPage]`, `[event-detail.page.ts:EventDetailPage]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
