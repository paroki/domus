# Shell Home Step Definitions

## Overview

Registers Cucumber BDD step definitions for the home shell (`home.feature`), covering login/home rendering, launcher tile navigation, Event Feeds upcoming event RSVP, and personal liturgical duty confirmation.

## Interface

- Cucumber step definitions (`[home.steps.ts:Given]`, `[home.steps.ts:When]`, `[home.steps.ts:Then]`): Registers `Given("I am assigned as {string} on Mass schedule {string}")` and home shell UI steps delegating to `this.pages.shell.home` and `this.pages.user.login`.

## Invariants

- `Given("I am assigned as {string} on Mass schedule {string}")` requires `this.parokiAdminToken` and `this.activeParokiId`, asserts HTTP `200` on `GET /me`, HTTP `201` on `POST /liturgi/jadwal`, and HTTP `201` on `POST /liturgi/jadwal/:eventId/petugas` (`[home.steps.ts:Given]`).

## Side Effects

- Creates a future Mass schedule (+24h, 90m duration) and assigns the current user as a liturgical officer via `TestClient` (`[home.steps.ts:Given]`).
- Mutates RSVP and liturgical duty confirmation state via `HomePage` clicks (`[home.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
