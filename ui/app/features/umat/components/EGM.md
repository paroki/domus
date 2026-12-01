# components

## Overview

Reusable UI cards for displaying and editing parishioner (`umat`) and household (`keluarga`) record sections, plus access-denied feedback.

## Interface

- `KeluargaSectionKey`, `KeluargaSectionCards` [KeluargaSectionCards.tsx:KeluargaSectionCards] — Sectioned household view/edit cards (identity, address, territorial assignment, members, danger zone).
- `UmatSectionKey`, `UmatSectionCards` [UmatSectionCards.tsx:UmatSectionCards] — Sectioned parishioner view/edit cards (identity, PII/contact, family link, sacraments, status, danger zone).
- `UmatForbiddenCard` [UmatForbiddenCard.tsx:UmatForbiddenCard] — Access-denied card when caller lacks `umat:admin` privileges.

## Invariants

- None

## Side Effects

- Executes `useUpdateKeluarga`, `useDeleteKeluarga`, `useUpdateUmat`, `useDeleteUmat`, and `useDeleteSakramen` mutations via `mutateAsync` [KeluargaSectionCards.tsx:KeluargaSectionCards] [UmatSectionCards.tsx:UmatSectionCards].

## Verification

- Run: `npm run typecheck`
