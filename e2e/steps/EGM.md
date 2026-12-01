# E2E Step Definitions

## Overview

Provides shared navigation Cucumber steps (`navigation.steps.ts`) and organizes all domain-specific Gherkin step definition modules loaded by `cucumber.json`.

## Interface

- Shared navigation steps (`[navigation.steps.ts:When]`, `[navigation.steps.ts:Then]`): Registers `When("I open {string}")` (`this.pages.base.goto(path)`) and `Then("I am on {string}")` (`this.pages.base.expectPath(path)`).
- Domain step packages:
  - `./agent/README.md` — AI Assistant workspace, mock-LLM setup, sessions, memories, and bottom dock steps.
  - `./cantus/README.md` — Cantus admin provisioning, song/mazmur wizards, directory search, and deletion steps.
  - `./event/README.md` — Event CRUD, recurrence, `.ics` export, and member RSVP steps.
  - `./klerus/README.md` — Clergy directory, registration, and parish assignment steps.
  - `./liturgi/README.md` — Liturgical schedules, ministry mapping, officer/substitute, and Cantus song steps.
  - `./org/README.md` — Organization admin, invites, stewardship periods, position hierarchy, and parish-admin org steps.
  - `./ref/README.md` — Ecclesiastical/civil reference hierarchy, lookups, tenant profile, and wilayah/lingkungan steps.
  - `./settings/README.md` — System settings, AI provider sync/conflict, and AI agent model/prompt steps.
  - `./shell/README.md` — Home shell launcher tiles, Event Feeds quick-RSVP, and liturgical duty steps.
  - `./tenant/README.md` — Multi-tenant onboarding and keuskupan admin steps.
  - `./umat/README.md` — Kartu Keluarga, Umat wizard/masking, Sakramen, and Referensi Umat steps.
  - `./user/README.md` — Login/OTP, invite join, onboarding, profile/PAT/self-verification, and user directory steps.

## Invariants

- None

## Side Effects

- Navigates the active Playwright page via `this.pages.base.goto` (`[navigation.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
