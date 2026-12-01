# pages

## Overview

Route pages for browsing the Cantus songbook directory, creating new songs via a guided wizard, and viewing/editing song details.

## Interface

- `meta`, `default` (`CantusDirectoryPage`) [CantusDirectoryPage.tsx:CantusDirectoryPage] — Searchable, filterable songbook directory (`/cantus`).
- `meta`, `default` (`CantusCreateWizardPage`) [CantusCreateWizardPage.tsx:CantusCreateWizardPage] — Multi-step song creation wizard (`/cantus/new`).
- `meta`, `default` (`CantusDetailPage`) [CantusDetailPage.tsx:CantusDetailPage] — Song detail and section-card editing view (`/cantus/:cantusId`).

## Invariants

- None

## Side Effects

- Submits `useCreateCantus` mutations via `mutateAsync` and navigates to created song details [CantusCreateWizardPage.tsx:CantusCreateWizardPage].

## Verification

- Run: `npm run typecheck`
