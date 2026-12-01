# Umat Page Object

## Overview

Provides the Playwright Page Object Model for parishioner (`umat`) records, family cards (`kartu keluarga`), sacrament history (`sakramen`), and reference dictionaries (`kamus referensi umat`).

## Interface

- `UmatPage` (`[umat.page.ts:UmatPage]`): Extends `BasePage`; exposes directory/access checks (`expectDirectoryLoaded`, `expectForbidden`, `expectErrorAlert`), Kartu Keluarga flows (`openKeluargaList`, `createKeluarga`, `searchKeluargaByNomorKk`, `expectKeluargaRowMasked`, `openKeluargaDetail`, `expectKeluargaDetailNomorKk`, `deleteKeluarga`), Umat CRUD/search (`createUmatViaWizard`, `searchUmatByNik`, `expectUmatRowMasked`, `expectUmatRowHasNomorInduk`, `openUmatDetail`, `editUmatNamaBaptis`, `linkUserAccount`, `deleteUmat`), Sakramen CRUD (`addOrUpdateSakramen`, `editSakramenNomor`, `deleteSakramen`), and Referensi CRUD (`createReferensi`, `expectReferensiVisible`, `expectReferensiNotVisible`, `expectPickerHasOption`, `editReferensi`, `toggleReferensiActive`, `tryDeleteReferensi`, `deleteReferensi`, `expectReferensiListReadOnly`).

## Invariants

- `expectKeluargaRowMasked` and `expectUmatRowMasked` enforce PII masking in list views: the masked value must be visible and the raw `nomorKk` or `NIK` must not appear in row text (`[umat.page.ts:expectKeluargaRowMasked]`, `[umat.page.ts:expectUmatRowMasked]`).
- `expectUmatRowHasNomorInduk` asserts at least two `span.font-mono` badges exist and the first (`nomorInduk`) is non-empty and does not start with `*` (`[umat.page.ts:expectUmatRowHasNomorInduk]`).
- `expectReferensiListReadOnly` asserts plain users see neither `"Tambah Item"` nor `"Ubah"` links (`[umat.page.ts:expectReferensiListReadOnly]`).

## Side Effects

- Navigates directly to `/umat/keluarga`, `/umat/new`, `/umat`, and `/umat/referensi/new` and mutates family, parishioner, sacrament, account link, and reference dictionary records via browser interactions (`[umat.page.ts:UmatPage]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
