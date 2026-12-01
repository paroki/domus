# klerus

## Overview

Clergy (`klerus`) directory and pastoral assignment (`penugasan`) management feature scoped across super-admin, diocese (`keuskupan`), and parish (`paroki`) roles.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Klerus in `~/apps`.
- `ROLE_SUPER_ADMIN`, `ROLE_KEUSKUPAN_ADMIN`, `ROLE_PAROKI_ADMIN`, `KlerusTahbisan`, `KlerusJenis`, `KlerusStatus`, `KlerusScopeType`, `KlerusJabatan`, `KLERUS_TAHBISAN_OPTIONS`, `KLERUS_JENIS_OPTIONS`, `KLERUS_STATUS_OPTIONS`, `KLERUS_SCOPE_OPTIONS`, `KLERUS_JABATAN_BY_SCOPE`, `ALL_KLERUS_JABATAN_OPTIONS`, `canManageKlerusProfile`, `canManageKlerus`, `allowedPenugasanScopes`, `jabatanOptionsForScope`, `tahbisanLabel`, `jenisLabel`, `statusLabel`, `statusTone`, `jabatanLabel`, `scopeTypeLabel`, `toDateInputValue`, `toRfc3339Date`, `formatDateId`, `activePenugasanList`, `validateKlerusCore`, `validatePenugasanInput` [model.ts:canManageKlerus] — Role/scope guards, ordination/assignment option tables, date formatting, and input validators.
- `default` [routes.ts:default] — Route definitions for `/klerus`, `/klerus/new`, `/klerus/:klerusId`, `/klerus/:klerusId/penugasan/new`, and `/klerus/:klerusId/penugasan/:penugasanId/edit`.
- `api`: [./api/EGM.md](./api/EGM.md) — Clergy and assignment queries, CRUD mutations, error resolution, and DTOs.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Directory, create, detail, and assignment form pages.

## Invariants

- Clergy management permissions and allowed assignment scopes are gated by `ROLE_SUPER_ADMIN`, `ROLE_KEUSKUPAN_ADMIN`, and `ROLE_PAROKI_ADMIN` via `canManageKlerusProfile`, `canManageKlerus`, and `allowedPenugasanScopes` [model.ts:canManageKlerusProfile] [model.ts:allowedPenugasanScopes].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
