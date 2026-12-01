# ref

## Overview

Master reference data feature module mounted under `/settings/gerejawi`, `/settings/sipil`, and `/settings/lookups` for ecclesiastical hierarchy, civil regions, and categorized lookups (no standalone launcher `app.ts`; accessed via Settings).

## Interface

- `ROLE_SUPER_ADMIN`, `ROLE_KEUSKUPAN_ADMIN`, `ROLE_PAROKI_ADMIN`, `LOOKUP_CATEGORIES`, `LookupCategory`, `LookupCategoryMeta`, `LOOKUP_CATEGORY_META`, `getLookupCategoryLabel`, `isSuperAdmin`, `isKeuskupanAdmin`, `isParokiAdmin`, `canManageGerejawi`, `hasAnyRefAdminRole`, `slugifyCode`, `HubStepDef`, `GEREJAWI_STEPS`, `SIPIL_STEPS`, `NIL_UUID`, `DEFAULT_PAROKI_TIMEZONE`, `PAROKI_TIMEZONES`, `formatParokiTimezone`, `validateCoordinatePair` [model.ts:canManageGerejawi] — Role guards, lookup category metadata, hub step descriptors, timezone formatting, and coordinate validation.
- `default` [routes.ts:default] — Route definitions for `/settings/gerejawi/*`, `/settings/sipil/*`, and `/settings/lookups/*`.
- `api`: [./api/EGM.md](./api/EGM.md) — Reference entity search/detail queries, CRUD mutations, error mappings, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `ParokiSectionCards` modular parish view/edit cards.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Hub, list, wizard, detail, and form pages for ecclesiastical, civil, and lookup data.

## Invariants

- Reference administration gates access using `ROLE_SUPER_ADMIN`, `ROLE_KEUSKUPAN_ADMIN`, and `ROLE_PAROKI_ADMIN` via `canManageGerejawi` and `hasAnyRefAdminRole` [model.ts:canManageGerejawi] [model.ts:hasAnyRefAdminRole].
- Default parish timezone is `DEFAULT_PAROKI_TIMEZONE` (`"Asia/Makassar"`) and empty UUID sentinel is `NIL_UUID` (`"00000000-0000-0000-0000-000000000000"`) [model.ts:DEFAULT_PAROKI_TIMEZONE] [model.ts:NIL_UUID].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
