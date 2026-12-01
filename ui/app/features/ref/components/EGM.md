# components

## Overview

Sectioned view and edit cards for parish (`paroki`) reference records covering ecclesiastical hierarchy, identity, address/coordinates, and contact details.

## Interface

- `ParokiSectionKey`, `ParokiStrukturReadOnlyCard`, `ParokiStrukturCard`, `ParokiIdentitasCard`, `ParokiDomisiliCard`, `ParokiKontakCard` [ParokiSectionCards.tsx:ParokiIdentitasCard] — Modular cards used by `ParokiDetailPage` and `ParokiCreateWizardPage` to display and edit parish metadata.

## Invariants

- None

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
