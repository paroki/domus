# Event Step Definitions

## Overview

Registers Cucumber BDD step definitions for organization/parish event management (`org-admin.feature`, `paroki-admin.feature`) and member RSVP/access control flows (`member-rsvp.feature`).

## Interface

- Member RSVP & seeding steps (`[member-rsvp.steps.ts:Given]`, `[member-rsvp.steps.ts:When]`, `[member-rsvp.steps.ts:Then]`): Seeds organization and parish-level events via `TestClient`, cancels seeded events via API, verifies restricted organization/RSVP banners, and drives RSVP submission/removal via `this.pages.event.detail` and `this.pages.org.detail`.
- Event CRUD & recurrence steps (`[org-admin.steps.ts:When]`, `[org-admin.steps.ts:Then]`): Registers event creation (single, parish-level, typed, recurring, with `locationUrl`), filtering, searching, editing (single/future scope), notes, cancellation/rescheduling, deletion, liturgy shortcut navigation, and `.ics` download verification via `this.pages.event.events` and `this.pages.event.detail`.

## Invariants

- `lastSeededEventIds` (`WeakMap<DomusWorld, string>`) tracks the most recently seeded event ID per scenario so API cancellation targets the right event (`[member-rsvp.steps.ts:lastSeededEventIds]`).
- `seedEvent` and parish event seeding assert HTTP `201` on `POST /events`; API cancellation asserts HTTP `200` on `PATCH /events/:id` (`[member-rsvp.steps.ts:seedEvent]`, `[member-rsvp.steps.ts:Given]`, `[member-rsvp.steps.ts:When]`).
- `When("I delete the event with scope {string}")` waits for redirect to `/\/event$/` (`[org-admin.steps.ts:When]`).

## Side Effects

- Creates and cancels events via `TestClient` (`POST /events`, `PATCH /events/:id`) and mutates events, notes, and RSVPs via Playwright UI interactions (`[member-rsvp.steps.ts:seedEvent]`, `[org-admin.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
