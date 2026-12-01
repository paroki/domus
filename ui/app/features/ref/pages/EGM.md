# pages

## Overview

Route pages under `/settings/gerejawi`, `/settings/sipil`, and `/settings/lookups` for administering ecclesiastical hierarchy, civil regions, and categorized lookup values.

## Interface

- `meta`, `default` (`GerejawiHubPage`, `SipilHubPage`) [GerejawiHubPage.tsx:GerejawiHubPage] [SipilHubPage.tsx:SipilHubPage] — Inductive navigation hubs for ecclesiastical and civil reference data.
- `meta`, `default` (`KeuskupanListPage`, `KeuskupanFormPage`, `KevikepanListPage`, `KevikepanFormPage`, `ParokiListPage`, `ParokiCreateWizardPage`, `ParokiDetailPage`) [KeuskupanListPage.tsx:KeuskupanListPage] [KevikepanListPage.tsx:KevikepanListPage] [ParokiListPage.tsx:ParokiListPage] [ParokiDetailPage.tsx:ParokiDetailPage] — Ecclesiastical hierarchy directory, wizard, detail, and form pages.
- `meta`, `default` (`KotaListPage`, `KotaFormPage`, `KecamatanListPage`, `KecamatanFormPage`, `KelurahanListPage`, `KelurahanFormPage`) [KotaListPage.tsx:KotaListPage] [KecamatanListPage.tsx:KecamatanListPage] [KelurahanListPage.tsx:KelurahanListPage] — Civil administrative region list and form pages.
- `meta`, `default` (`LookupsPage`, `LookupFormPage`) [LookupsPage.tsx:LookupsPage] [LookupFormPage.tsx:LookupFormPage] — Categorized master lookup directory and form pages.

## Invariants

- None

## Side Effects

- Executes create, update, and delete reference mutations via `mutateAsync` across form, wizard, and detail pages [KeuskupanFormPage.tsx:KeuskupanFormPage] [KevikepanFormPage.tsx:KevikepanFormPage] [ParokiCreateWizardPage.tsx:ParokiCreateWizardPage] [ParokiDetailPage.tsx:ParokiDetailPage] [KotaFormPage.tsx:KotaFormPage] [KecamatanFormPage.tsx:KecamatanFormPage] [KelurahanFormPage.tsx:KelurahanFormPage] [LookupFormPage.tsx:LookupFormPage].

## Verification

- Run: `npm run typecheck`
