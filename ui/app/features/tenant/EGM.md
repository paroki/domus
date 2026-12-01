# tenant

## Overview

Tenant workspace administration feature module managing keuskupan/paroki tenants, tenant profiles/JSON settings, and territorial subdivisions (`wilayah` / `stasi` and `lingkungan`).

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry restricted to roles `["user:super-admin", "tenant:keuskupan-admin", "tenant:paroki-admin"]`.
- `ROLE_SUPER_ADMIN`, `ROLE_KEUSKUPAN_ADMIN`, `ROLE_PAROKI_ADMIN`, `TENANT_SCOPE_TYPES`, `TenantScopeType`, `TENANT_STATUSES`, `TenantStatus`, `WILAYAH_JENIS`, `WilayahJenis`, `isSuperAdmin`, `isKeuskupanAdmin`, `isParokiAdmin`, `canAccessTenantWorkspace`, `canManageTenantsDirectory`, `tenantScopeLabel`, `tenantStatusMeta`, `wilayahJenisLabel`, `slugifyCode`, `formatTenantSettingsJson`, `parseTenantSettingsJson`, `getRefEntitySettingsPath` [model.ts:canAccessTenantWorkspace] — Role guards, scope/status/wilayah constants, JSON settings serializer/parser, and reference-path helpers.
- `default` [routes.ts:default] — Route definitions for `/tenant`, `/tenant/new`, `/tenant/profile`, `/tenant/wilayah/*`, `/tenant/lingkungan/*`, and `/tenant/:tenantId`.
- `api`: [./api/EGM.md](./api/EGM.md) — Tenant, member, wilayah, and lingkungan query/mutation hooks, error map, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `TenantConfigEditor`.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Tenant hub, create, detail, profile, wilayah, and lingkungan pages.

## Invariants

- Tenant workspace access requires `ROLE_SUPER_ADMIN`, `ROLE_KEUSKUPAN_ADMIN`, or `ROLE_PAROKI_ADMIN` [app.ts:app] [model.ts:canAccessTenantWorkspace].
- Tenant scopes are constrained to `["keuskupan", "paroki"]`, statuses to `["active", "suspended"]`, and wilayah kinds to `["wilayah", "stasi"]` [model.ts:TENANT_SCOPE_TYPES] [model.ts:TENANT_STATUSES] [model.ts:WILAYAH_JENIS].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
