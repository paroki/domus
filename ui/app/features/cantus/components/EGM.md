# components

## Overview

Reusable Cantus UI components for forbidden-access feedback, song media file uploads, and sectioned song detail editing cards.

## Interface

- `CantusForbiddenCard` [CantusForbiddenCard.tsx:CantusForbiddenCard] — Access-denied card shown when the caller lacks `cantus:admin` privileges.
- `CantusMediaUploadButton` [CantusMediaUploadButton.tsx:CantusMediaUploadButton] — File picker button uploading audio/image/PDF song attachments via `useUploadCantusMedia`.
- `CantusSectionKey`, `CantusSectionCards` [CantusSectionCards.tsx:CantusSectionCards] — Sectioned view/edit cards for song identity, lyrics/metadata, credits, and media attachments.

## Invariants

- None

## Side Effects

- Invokes `useUploadCantusMedia` and `useUpdateCantus`/`useDeleteCantus` mutations via `mutateAsync` [CantusMediaUploadButton.tsx:CantusMediaUploadButton] [CantusSectionCards.tsx:CantusSectionCards].

## Verification

- Run: `npm run typecheck`
