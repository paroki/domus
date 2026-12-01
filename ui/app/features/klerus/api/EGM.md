# api

## Overview

TanStack Query hooks, CRUD mutations, error resolution, and DTOs for clergy (`klerus`) profiles and pastoral assignments (`penugasan`).

## Interface

- `useCreateKlerus`, `useUpdateKlerus`, `useDeleteKlerus`, `useCreateKlerusPenugasan`, `useUpdateKlerusPenugasan`, `useDeleteKlerusPenugasan` [actions.ts:useCreateKlerus] — Mutations for `POST/PATCH/DELETE /klerus/{id}` and `POST/PATCH/DELETE /klerus/{id}/penugasan/{penugasanId}`.
- `resolveKlerusErrorMessage` [errors.ts:resolveKlerusErrorMessage] — Resolves clergy error codes (`KLERUS_FORBIDDEN`, `KLERUS_NOT_FOUND`, `KLERUS_PENUGASAN_NOT_FOUND`, `KLERUS_CODE_CONFLICT`, `KLERUS_USER_ALREADY_LINKED`, `KLERUS_IN_USE`, `INVALID_CURSOR`).
- `klerusKeys` [keys.ts:klerusKeys] — TanStack Query key factory for clergy lists, details, assignments, and reference options.
- `useKlerusSearch`, `useKlerusDetail`, `useKlerusPenugasanSearch`, `useKongregasiLookups`, `useKeuskupanOptions`, `useKevikepanOptions`, `useParokiOptions` [queries.ts:useKlerusSearch] — Query hooks for `/klerus/*` and reference lookups (`/ref/keuskupan/search`, `/ref/kevikepan/search`, `/ref/paroki/search`, `/ref/lookups/search`).
- `Klerus`, `KlerusPenugasan`, `KlerusSearchFilter`, `SearchKlerusRequest`, `CreateKlerusRequest`, `UpdateKlerusRequest`, `KlerusPenugasanSearchFilter`, `SearchKlerusPenugasanRequest`, `CreateKlerusPenugasanRequest`, `UpdateKlerusPenugasanRequest`, `LookupOption`, `KeuskupanOption`, `KevikepanOption`, `ParokiOption` [types.ts:Klerus] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/klerus/*` and `/ref/*` and invalidates `klerusKeys` caches on mutation [actions.ts:useCreateKlerus] [queries.ts:useKlerusSearch].

## Verification

- Run: `npm run typecheck`
