# Cantus Page Object

## Overview

Provides the Playwright Page Object Model for the Cantus liturgical song and psalm catalog (`/cantus`, `/cantus/new`, `/cantus/:id`), covering directory search/filtering, multi-step song/mazmur creation wizards, detail inspection, inline edits, deactivation, and deletion.

## Interface

- `CantusPage` (`[cantus.page.ts:CantusPage]`): Extends `BasePage`; exposes directory helpers (`expectDirectoryLoaded`, `expectCreateButtonVisible`, `expectForbidden`, `openCreateFromDirectory`, `searchDirectory`, `filterJenis`, `filterSumber`, `filterTag`, `expectSongVisible`, `expectSongNotVisible`, `openSongDetail`), creation wizards (`createLaguViaWizard`, `createMazmurViaWizard`), and detail/mutation helpers (`expectDetailLoaded`, `expectInlineMedia`, `expectMazmurSections`, `editIdentityNadaDasar`, `editLirik`, `expectReadOnlyDetail`, `deactivateSong`, `deleteSong`).

## Invariants

- `createLaguViaWizard` and `createMazmurViaWizard` must complete the multi-step wizard, wait for the detail heading to appear, and return the trailing URL path segment as the created song ID (`[cantus.page.ts:createLaguViaWizard]`, `[cantus.page.ts:createMazmurViaWizard]`).
- `expectReadOnlyDetail` asserts that none of the five mutation buttons (`"Ubah Identitas"`, `"Ubah Lirik / Mazmur"`, `"Ubah Kredit"`, `"Ubah Media"`, `"Hapus Nyanyian"`) are rendered (`[cantus.page.ts:expectReadOnlyDetail]`).
- `expectForbidden` asserts both the `"Akses Ditolak"` heading and the `/Admin Nyanyian \(cantus:admin\)/` permission notice (`[cantus.page.ts:expectForbidden]`).

## Side Effects

- Navigates to `/cantus/new` in `createMazmurViaWizard` and mutates application state through song creation, identity/lyric edits, deactivation, and deletion via browser interactions (`[cantus.page.ts:CantusPage]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
