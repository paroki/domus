# Liturgi Page Object

## Overview

Provides the Playwright Page Object Model for liturgical schedules (`/liturgi`, `/liturgi/:id`), ministry-to-organization mappings, liturgical officer (petugas) assignment and substitute workflows, and Cantus-linked or manual liturgy song selection.

## Interface

- `LiturgiPage` (`[liturgi.page.ts:LiturgiPage]`): Extends `BasePage`; exposes schedule views (`expectSchedulesLoaded`, `expectScheduleInDesktopMatrix`, `expectScheduleInMobileStack`, `filterSchedulesBy`, `openScheduleFromList`, `createSchedule`, `expectDetailLoaded`, `submitRsvp`), ministry mapping (`expectMinistriesLoaded`, `mapMinistry`), officer management (`openAddPetugas`, `expectAllowedRoleOptions`, `assignPetugas`, `expectPetugasVisible`, `openRespondForPetugas`, `submitDeclineWithSubstitute`, `expectSubstituteCallout`, `approveSubstitute`), and liturgy songs (`openAddLagu`, `addLaguFromCantus`, `addLaguManual`, `expectLaguVisible`).

## Invariants

- `expectScheduleInDesktopMatrix` enforces a 7-column desktop matrix (`thead th` count === `7`) at `1280x800` viewport (`[liturgi.page.ts:expectScheduleInDesktopMatrix]`).
- `expectScheduleInMobileStack` switches viewport to `375x812`, verifies the `table` is hidden, and restores `1280x720` in a `finally` block (`[liturgi.page.ts:expectScheduleInMobileStack]`).
- `addLaguFromCantus` asserts auto-populated Cantus fields (`Sumber Buku`, `Nomor Lagu`, `Judul Lagu`, `Nada Dasar`) match expected catalog values before submission (`[liturgi.page.ts:addLaguFromCantus]`).
- `createSchedule` returns the created schedule ID extracted from the redirected `/liturgi/:id` pathname (`[liturgi.page.ts:createSchedule]`).

## Side Effects

- Mutates Playwright viewport dimensions during responsive matrix/stack assertions (`[liturgi.page.ts:expectScheduleInDesktopMatrix]`, `[liturgi.page.ts:expectScheduleInMobileStack]`).
- Mutates liturgical schedules, ministry mappings, RSVPs, officer assignments, substitute approvals, and song lists via browser form submissions (`[liturgi.page.ts:LiturgiPage]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
