# pages

## Overview

Route pages for the tenant workspace hub, tenant directory/creation/details, active tenant profile, and `wilayah`/`lingkungan` CRUD views.

## Interface

- `meta`, `default` (`TenantHubPage`, `TenantCreatePage`, `TenantDetailPage`, `TenantProfilePage`) [TenantHubPage.tsx:TenantHubPage] [TenantDetailPage.tsx:TenantDetailPage] [TenantProfilePage.tsx:TenantProfilePage] — Tenant hub (`/tenant`), creation (`/tenant/new`), detail (`/tenant/:tenantId`), and active tenant profile (`/tenant/profile`) pages.
- `meta`, `default` (`WilayahListPage`, `WilayahFormPage`, `LingkunganListPage`, `LingkunganFormPage`) [WilayahListPage.tsx:WilayahListPage] [LingkunganListPage.tsx:LingkunganListPage] — `wilayah` and `lingkungan` list and create/edit form pages.

## Invariants

- None

## Side Effects

- Executes tenant, `wilayah`, and `lingkungan` create/update/delete mutations via `mutateAsync` [TenantCreatePage.tsx:TenantCreatePage] [WilayahFormPage.tsx:WilayahFormPage] [LingkunganFormPage.tsx:LingkunganFormPage].

## Verification

- Run: `npm run typecheck`
