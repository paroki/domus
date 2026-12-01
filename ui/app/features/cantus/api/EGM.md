# api

## Overview

TanStack Query hooks, media upload mutations, error resolution, and TypeScript DTOs for the Cantus liturgical songbook API.

## Interface

- `useCreateCantus`, `useUpdateCantus`, `useDeleteCantus`, `UploadCantusMediaInput`, `useUploadCantusMedia` [actions.ts:useCreateCantus] — Mutations for `POST /cantus`, `PATCH /cantus/{id}`, `DELETE /cantus/{id}`, and multipart `POST /cantus/media/upload`.
- `resolveCantusErrorMessage` [errors.ts:resolveCantusErrorMessage] — Resolves Cantus error codes (`CANTUS_FORBIDDEN`, `CANTUS_NOT_FOUND`, `CANTUS_CODE_CONFLICT`, `CANTUS_IN_USE`, `CANTUS_STORAGE_UNCONFIGURED`, `INVALID_MIME`, `FILE_TOO_LARGE`, `INVALID_S3_KEY`, `INVALID_CURSOR`).
- `cantusKeys` [keys.ts:cantusKeys] — TanStack Query key factory for Cantus search and detail queries.
- `useCantusSearch`, `useCantusDetail` [queries.ts:useCantusSearch] — Infinite search (`POST /cantus/search`) and detail (`GET /cantus/{id}`) query hooks.
- `Cantus`, `CantusMedia`, `CantusSearchFilter`, `SearchCantusRequest`, `CreateCantusRequest`, `UpdateCantusRequest`, `UploadCantusMediaResponse` [types.ts:Cantus] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/cantus/*` (including `FormData` multipart media uploads) and invalidates `cantusKeys` TanStack Query caches on mutation [actions.ts:useCreateCantus] [actions.ts:useUploadCantusMedia] [queries.ts:useCantusSearch].

## Verification

- Run: `npm run typecheck`
