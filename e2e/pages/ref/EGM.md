# Reference & Parish Admin Page Objects

## Overview

Provides Playwright Page Object Models for ecclesiastical/civil reference hierarchies (`ParokiPage`, `KevikepanSipilPage`), lookup dictionaries (`LookupsPage`), tenant operational profile (`ParokiProfilePage`), settings navigation hub (`SettingsPage`), and territorial wilayah/lingkungan management (`WilayahPage`).

## Interface

- `KevikepanSipilPage` (`[kevikepan-sipil.page.ts:KevikepanSipilPage]`): Extends `BasePage`; CRUD and visibility helpers for Kevikepan (`/settings/gerejawi/kevikepan`), Kota, Kecamatan, and Kelurahan (`/settings/sipil/*`), plus `expectErrorAlert`.
- `LookupsPage` (`[lookups.page.ts:LookupsPage]`): Extends `BasePage`; exposes lookup dictionary CRUD/filtering (`expectLoaded`, `expectForbiddenBanner`, `createLookup`, `editLookup`, `toggleLookupActive`, `deleteLookup`, `filterLookupStatus`, `expectLookupVisible`, `expectLookupNotVisible`, `expectLookupReadOnly`, `expectCategoryNotVisible`).
- `ParokiProfileInput` / `ParokiProfilePage` (`[paroki-profile.page.ts:ParokiProfileInput]`, `[paroki-profile.page.ts:ParokiProfilePage]`): Extends `BasePage`; manages tenant operational identity (`expectLoaded`, `updateProfile`, `expectSavedBanner`, `expectProfileValues`, `expectFieldValues`).
- `ParokiPage` (`[paroki.page.ts:ParokiPage]`): Extends `BasePage`; manages Keuskupan and Paroki CRUD/status (`/settings/gerejawi/keuskupan`, `/settings/gerejawi/paroki`), `expectParokiUsersShortcut`, and `editParokiStruktur`.
- `SettingsPage` (`[settings.page.ts:SettingsPage]`): Extends `BasePage`; verifies `/settings` navigation hub tiles (`expectLoaded`, `expectVisibleTiles`, `expectHiddenTiles`, `openTile`, `expectParokiAdminRestrictionBanner`, `expectEmptySettings`).
- `WilayahPage` (`[wilayah.page.ts:WilayahPage]`): Extends `BasePage`; manages tenant Wilayah/Stasi and Lingkungan CRUD/filtering (`/tenant/wilayah`, `/tenant/lingkungan`), including auto-generated code assertions and `expectErrorAlert`.

## Invariants

- `LookupsPage.expectLookupReadOnly` asserts zero `"Ubah"` edit links on read-only lookup cards (`[lookups.page.ts:expectLookupReadOnly]`).
- `ParokiPage.expectParokiUsersShortcut` asserts the users shortcut link points strictly to `/users` (`[paroki.page.ts:expectParokiUsersShortcut]`).
- `WilayahPage.createWilayah` and `WilayahPage.createLingkungan` assert auto-filled `#wilayah-kode` / `#lingkungan-kode` values when `expectedAutoCode` is supplied (`[wilayah.page.ts:createWilayah]`, `[wilayah.page.ts:createLingkungan]`).
- `ParokiProfilePage.updateProfile` waits for the `"Identitas operasional tenant berhasil disimpan."` status banner before resolving (`[paroki-profile.page.ts:updateProfile]`, `[paroki-profile.page.ts:expectSavedBanner]`).

## Side Effects

- Navigates directly to `/settings/gerejawi/*`, `/settings/sipil/*`, `/settings/lookups/*`, and `/tenant/{wilayah,lingkungan}/*` routes and mutates reference and tenant configuration records via browser form submissions and confirmation dialogs (`[kevikepan-sipil.page.ts:KevikepanSipilPage]`, `[lookups.page.ts:LookupsPage]`, `[paroki-profile.page.ts:ParokiProfilePage]`, `[paroki.page.ts:ParokiPage]`, `[wilayah.page.ts:WilayahPage]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
