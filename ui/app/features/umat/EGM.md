# umat

## Overview

Parishioner (`umat`), household (`keluarga`), sacrament (`sakramen`), and parishioner reference (`referensi`) administration feature module.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry restricted to role `["umat:admin"]`.
- `ROLE_UMAT_ADMIN`, `ROLE_SUPER_ADMIN`, `ROLE_KEUSKUPAN_ADMIN`, `NIL_UUID`, `isUmatAdmin`, `isSuperAdmin`, `canManageUmatReferensi`, `UmatReferensiCategoryMeta`, `UMAT_REFERENSI_CATEGORIES`, `getUmatReferensiCategoryLabel`, `slugifyReferensiCode`, `optionalUuidForPatch`, `optionalStringForPatch`, `genderLabel`, `SAKRAMEN_JENIS_OPTIONS`, `SakramenJenis`, `sakramenJenisLabel`, `validateYYYYMMDD`, `validatePIIInput`, `UmatAlmarhumFilter`, `KeluargaAktifFilter`, `parseUmatDirectoryFilters`, `parseKeluargaDirectoryFilters`, `countActiveAdvancedUmatFilters` [model.ts:isUmatAdmin] — Role guards, PATCH optional-field normalizers, date/PII validators, sacrament options, and directory filter parsers.
- `default` [routes.ts:default] — Route definitions for `/umat`, `/umat/new`, `/umat/:umatId`, `/umat/:umatId/sakramen/*`, `/umat/keluarga/*`, and `/umat/referensi/*`.
- `api`: [./api/EGM.md](./api/EGM.md) — Umat, keluarga, sakramen, and referensi query/mutation hooks, error resolvers, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `KeluargaSectionCards`, `UmatSectionCards`, and `UmatForbiddenCard`.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Directory, wizard, detail, sacrament, household, and reference pages.

## Invariants

- Launcher access requires `ROLE_UMAT_ADMIN` (`"umat:admin"`) [app.ts:app] [model.ts:isUmatAdmin]; reference management is gated by `canManageUmatReferensi` [model.ts:canManageUmatReferensi].
- Empty UUID sentinel for PATCH clearing is `NIL_UUID` (`"00000000-0000-0000-0000-000000000000"`) [model.ts:NIL_UUID].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
