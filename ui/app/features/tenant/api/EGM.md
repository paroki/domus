# api

## Overview

TanStack Query hooks, CRUD mutations, error mappings, and DTOs for tenant workspaces, tenant memberships, `wilayah`, and `lingkungan` subdivisions.

## Interface

- `useCreateTenant`, `useUpdateTenant`, `useDeleteTenant`, `useAddTenantMember`, `useUpdateTenantMember`, `useDeleteTenantMember`, `useCreateTenantWilayah`, `useUpdateTenantWilayah`, `useDeleteTenantWilayah`, `useCreateTenantLingkungan`, `useUpdateTenantLingkungan`, `useDeleteTenantLingkungan` [actions.ts:useCreateTenant] — Mutations for `/tenant/tenants/*`, `/tenant/wilayah/*`, and `/tenant/lingkungan/*`.
- `TENANT_ERRORS` [errors.ts:TENANT_ERRORS] — Feature error map (`TENANT_*` and `REF_WILAYAH_*` / `REF_LINGKUNGAN_*` codes).
- `tenantKeys` [keys.ts:tenantKeys] — TanStack Query key factory for current tenant, tenant directory/details/members, wilayah, and lingkungan.
- `currentTenantQueryOptions`, `useCurrentTenant`, `useTenants`, `tenantDetailQueryOptions`, `useTenantDetail`, `useTenantMembers`, `useTenantWilayahList`, `useTenantWilayahDetail`, `useTenantLingkunganList`, `useTenantLingkunganDetail`, `useRefKeuskupanOptions`, `useRefParokiOptions` [queries.ts:useCurrentTenant] — Query hooks for `/tenant/*` and `/ref/{keuskupan,paroki}/search`.
- `TenantResponse`, `TenantMemberResponse`, `TenantWilayahResponse`, `TenantLingkunganResponse`, `RefKeuskupanResponse`, `RefParokiResponse`, and search/create/update request types [types.ts:TenantResponse] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/tenant/*` and `/ref/*` and invalidates `tenantKeys` caches on mutation [actions.ts:useCreateTenant] [queries.ts:useCurrentTenant].

## Verification

- Run: `npm run typecheck`
