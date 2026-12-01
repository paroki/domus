# Klerus Page Object

## Overview

Provides the Playwright Page Object Model for the clergy directory (`/klerus`), clergy creation with initial parish assignment (`/klerus/new`), and clergy detail/assignment management (`/klerus/:id`, `/klerus/:id/penugasan/new`).

## Interface

- `KlerusPage` (`[klerus.page.ts:KlerusPage]`): Extends `BasePage`; exposes directory controls (`expectDirectoryLoaded`, `expectScopeChipActive`, `clickScopeChip`, `expectKlerusInDirectory`, `openKlerusFromDirectory`), clergy creation (`createKlerusWithInitialParokiAssignment`), and detail/assignment helpers (`expectDetailTitle`, `expectPenugasanBadge`, `openAddPenugasan`, `submitPenugasan`).

## Invariants

- `expectScopeChipActive` verifies active chip state by asserting the button's `class` attribute includes `bg-primary` (`[klerus.page.ts:expectScopeChipActive]`).
- `createKlerusWithInitialParokiAssignment` waits for `#awal-paroki option[value="<parokiId>"]` to attach before selection, redirects to `/\/klerus\/(?!new$)[^/]+$/`, and extracts and returns the created clergy ID (`[klerus.page.ts:createKlerusWithInitialParokiAssignment]`).
- `submitPenugasan` waits for `#penugasan-paroki option[value="<parokiId>"]` to attach and redirects back to `/\/klerus\/[^/]+$/` (`[klerus.page.ts:submitPenugasan]`).

## Side Effects

- Mutates browser state and backend clergy/assignment records via form submissions (`[klerus.page.ts:createKlerusWithInitialParokiAssignment]`, `[klerus.page.ts:submitPenugasan]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
