# pages

## Overview

Route pages for browsing and managing parishioners (`umat`), households (`keluarga`), sacraments (`sakramen`), and parishioner reference categories (`referensi`).

## Interface

- `meta`, `default` (`UmatDirectoryPage`, `UmatCreateWizardPage`, `UmatDetailPage`, `UmatSakramenFormPage`) [UmatDirectoryPage.tsx:UmatDirectoryPage] [UmatDetailPage.tsx:UmatDetailPage] — Parishioner directory (`/umat`), multi-step creation wizard (`/umat/new`), detail (`/umat/:umatId`), and sacrament form (`/umat/:umatId/sakramen/new`, `/umat/:umatId/sakramen/:sakramenId`).
- `meta`, `default` (`KeluargaListPage`, `KeluargaCreatePage`, `KeluargaDetailPage`) [KeluargaListPage.tsx:KeluargaListPage] [KeluargaDetailPage.tsx:KeluargaDetailPage] — Household directory (`/umat/keluarga`), creation (`/umat/keluarga/new`), and detail (`/umat/keluarga/:keluargaId`).
- `meta`, `default` (`UmatReferensiPage`, `UmatReferensiFormPage`) [UmatReferensiPage.tsx:UmatReferensiPage] — Parishioner reference category list (`/umat/referensi`) and create/edit form (`/umat/referensi/new`, `/umat/referensi/:id`).

## Invariants

- None

## Side Effects

- Executes parishioner, household, sacrament, and reference mutations via `mutateAsync` on form/wizard submission [KeluargaCreatePage.tsx:KeluargaCreatePage] [UmatCreateWizardPage.tsx:UmatCreateWizardPage] [UmatReferensiFormPage.tsx:UmatReferensiFormPage] [UmatSakramenFormPage.tsx:UmatSakramenFormPage].

## Verification

- Run: `npm run typecheck`
