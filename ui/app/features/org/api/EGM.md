# api

## Overview

TanStack Query hooks, CRUD/invite/OTP mutations, error mappings, and TypeScript DTOs for parish organizations (`orgs`), members, invites, governance periods (`periode`), and positions (`jabatan`).

## Interface

- `useCreateOrg`, `useUpdateOrg`, `useDeleteOrg`, `useRemoveOrgMember`, `useCreateOrgInvite`, `useRevokeOrgInvite`, `useRedeemOrgInvite`, `useCreateOrgPeriode`, `useUpdateOrgPeriode`, `useDeleteOrgPeriode`, `useCreateOrgJabatan`, `useUpdateOrgJabatan`, `useDeleteOrgJabatan`, `useOrgRequestOTP`, `useOrgVerifyOTP` [actions.ts:useCreateOrg] — Mutations for `/orgs/*` (organizations, members, invites, periode, jabatan) and invite-join OTP endpoints (`POST /auth/otp`, `POST /auth/otp/verify`).
- `ORG_ERRORS`, `resolveOrgError` [errors.ts:ORG_ERRORS] — Feature error map covering `ORG_*`, `TENANT_REQUIRED`, `AUTH_*`, and `USER_*` codes.
- `orgKeys` [keys.ts:orgKeys] — TanStack Query key factory for organizations, members, invites, periode, and jabatan.
- `orgsInfiniteOptions`, `useOrgs`, `orgDetailOptions`, `useOrg`, `orgMembersInfiniteOptions`, `useOrgMembers`, `orgInvitesInfiniteOptions`, `useOrgInvites`, `useOrgInvitePreview`, `useOrgWilayah`, `useOrgLingkungan`, `useOrgPositionLookups`, `useOrgPeriodeList`, `useOrgPeriodeDetail`, `useOrgJabatanList`, `useOrgJabatanDetail`, `useOrgUmatLookup`, `useOrgAuthProviders` [queries.ts:useOrgs] — Query hooks for `/orgs/*`, `/auth/providers`, `/ref/lookups/search`, `/tenant/wilayah/search`, `/tenant/lingkungan/search`, and `/umat/lookup`.
- `OrganizationResponse`, `OrgMemberResponse`, `OrgInviteResponse`, `OrgInvitePreviewResponse`, `RedeemOrgInviteResponse`, `OrgPeriodeResponse`, `OrgJabatanResponse`, `UmatLookupItemResponse`, `AuthSessionResponse`, and search/create/update request types [types.ts:OrganizationResponse] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/orgs/*`, `/auth/*`, `/ref/lookups/search`, `/tenant/*`, and `/umat/lookup`, invalidating `orgKeys` caches on mutation [actions.ts:useCreateOrg] [queries.ts:useOrgs].

## Verification

- Run: `npm run typecheck`
