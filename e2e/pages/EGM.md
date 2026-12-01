# E2E Page Objects

## Overview

Provides the shared Playwright `BasePage` abstraction and the `createPages` factory that composes all domain Page Object Models into a single typed `AppPages` tree attached to the Cucumber `DomusWorld`.

## Interface

- `BasePage` (`[base.page.ts:BasePage]`): Wraps a Playwright `Page` with `goto(path)` (waits for `domcontentloaded`) and `expectPath(expectedPath)` (waits up to 10s for URL pathname match and asserts exact equality).
- `createPages` / `AppPages` (`[index.ts:createPages]`, `[index.ts:AppPages]`): Instantiates and returns all domain page objects grouped by module (`base`, `event`, `org`, `ref`, `shell`, `umat`, `klerus`, `cantus`, `liturgi`, `settings`, `aiProvider`, `aiAgent`, `agent`, `user`).
- Child page-object packages:
  - `./agent/README.md` — `AgentWorkspacePage` for AI workspace, sessions, memories, and bottom dock.
  - `./cantus/README.md` — `CantusPage` for song/mazmur catalog directory, wizards, and edits.
  - `./event/README.md` — `EventsPage` and `EventDetailPage` for event directory, CRUD, RSVP, and `.ics` export.
  - `./klerus/README.md` — `KlerusPage` for clergy directory and parish assignments.
  - `./liturgi/README.md` — `LiturgiPage` for liturgical schedules, ministries, petugas, and songs.
  - `./org/README.md` — `OrgsPage`, `OrgDetailPage`, and `OrgJoinPage` for organizations, invites, periods, and positions.
  - `./ref/README.md` — `KevikepanSipilPage`, `LookupsPage`, `ParokiProfilePage`, `ParokiPage`, `SettingsPage`, and `WilayahPage`.
  - `./settings/README.md` — `AIAgentSettingsPage`, `AIProviderSettingsPage`, and `SystemSettingsPage`.
  - `./shell/README.md` — `HomePage` for home tabs, launcher tiles, event feeds, and liturgical duties.
  - `./umat/README.md` — `UmatPage` for Kartu Keluarga, Umat, Sakramen, and Referensi Umat.
  - `./user/README.md` — `LoginPage`, `MePage`, `OnboardingPage`, and `UsersPage`.

## Invariants

- `BasePage.expectPath` asserts strict equality on `new URL(this.page.url()).pathname` after waiting up to 10 seconds (`[base.page.ts:expectPath]`).

## Side Effects

- `BasePage.goto` navigates the active Playwright page to the target path (`[base.page.ts:goto]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
