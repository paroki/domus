# api

## Overview

TanStack Query hooks, CRUD mutations, error resolvers, and DTOs for parishioner (`umat`), household (`keluarga`), sacrament (`sakramen`), and parishioner reference (`referensi`) data.

## Interface

- `useCreateKeluarga`, `useUpdateKeluarga`, `useDeleteKeluarga`, `useCreateUmat`, `useUpdateUmat`, `useDeleteUmat`, `useUpsertSakramen`, `useUpdateSakramen`, `useDeleteSakramen`, `useCreateUmatReferensi`, `useUpdateUmatReferensi`, `useDeleteUmatReferensi` [actions.ts:useCreateUmat] — Mutations for `/umat/*`, `/umat/keluarga/*`, `/umat/{id}/sakramen/*`, and `/umat/referensi/*`.
- `UmatErrorContext`, `resolveUmatReferensiErrorMessage`, `resolveUmatErrorMessage` [errors.ts:resolveUmatErrorMessage] — Resolves `UMAT_*` and `TENANT_REQUIRED` error codes with context-aware messages.
- `umatKeys` [keys.ts:umatKeys] — TanStack Query key factory for umat, keluarga, referensi, and supporting lookup lists.
- `useUmatSearch`, `useKeluargaSearch`, `useKeluargaDetail`, `useUmatWilayahList`, `useUmatLingkunganList`, `useUmatKotaList`, `useUmatKecamatanList`, `useUmatKelurahanList`, `useUmatDetail`, `useUmatKeuskupanList`, `useUmatParokiList`, `useUmatParokiMembersList`, `useUmatLookups`, `useUmatReferensiSearch`, `useUmatReferensiDetail` [queries.ts:useUmatSearch] — Query hooks for `/umat/*`, `/ref/*`, and `/tenant/*`.
- `User`, `KeluargaListItem`, `KeluargaDetail`, `KeluargaAnggotaSummary`, `UmatListItem`, `UmatDetail`, `UmatSakramen`, `UmatReferensi`, supporting reference types, and search/create/update requests [types.ts:UmatDetail] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/umat/*`, `/ref/*`, and `/tenant/*`, invalidating `umatKeys` caches on mutation [actions.ts:useCreateUmat] [queries.ts:useUmatSearch].

## Verification

- Run: `npm run typecheck`
