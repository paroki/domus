# api

## Overview

TanStack Query hooks, CRUD mutations, error mappings, and TypeScript DTOs for ecclesiastical (`keuskupan`, `kevikepan`, `paroki`), civil (`kota`, `kecamatan`, `kelurahan`), and master lookup (`/ref/*`) reference data.

## Interface

- `useActivateSessionParoki`, `useCreateKeuskupan`, `useUpdateKeuskupan`, `useDeleteKeuskupan`, `useCreateParoki`, `useUpdateParoki`, `useDeleteParoki`, `useCreateLookup`, `useUpdateLookup`, `useDeleteLookup`, `useCreateKevikepan`, `useUpdateKevikepan`, `useDeleteKevikepan`, `useCreateKota`, `useUpdateKota`, `useDeleteKota`, `useCreateKecamatan`, `useUpdateKecamatan`, `useDeleteKecamatan`, `useCreateKelurahan`, `useUpdateKelurahan`, `useDeleteKelurahan` [actions.ts:useCreateKeuskupan] — CRUD mutations for `/ref/{keuskupan,kevikepan,paroki,kota,kecamatan,kelurahan,lookups}` and session paroki activation.
- `REF_ERRORS` [errors.ts:REF_ERRORS] — Feature error map (`REF_*_NOT_FOUND`, `REF_CODE_CONFLICT`, `REF_IN_USE`, `REF_LAST_PAROKI_ADMIN_REQUIRED`, `REF_PAROKI_MEMBER_ALREADY_EXISTS`, `REF_FORBIDDEN`, `TENANT_REQUIRED`).
- `refKeys` [keys.ts:refKeys] — TanStack Query key factory for all reference entities and lookups.
- `useCurrentIdentity`, `useKeuskupanSearch`, `useParokiSearch`, `useLookupsSearch`, `useKeuskupanDetail`, `useParokiDetail`, `useLookupDetail`, `useKevikepanSearch`, `useKevikepanDetail`, `useKotaSearch`, `useKotaDetail`, `useKecamatanSearch`, `useKecamatanDetail`, `useKelurahanSearch`, `useKelurahanDetail` [queries.ts:useKeuskupanSearch] — Search and detail query hooks for `/ref/*`.
- `Keuskupan`, `Kevikepan`, `Kota`, `Kecamatan`, `Kelurahan`, `Paroki`, `Lookup`, and search/create/update request types [types.ts:Paroki] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/ref/*`, invokes session paroki switching, and invalidates `refKeys` query caches on mutation [actions.ts:useCreateKeuskupan] [queries.ts:useKeuskupanSearch].

## Verification

- Run: `npm run typecheck`
