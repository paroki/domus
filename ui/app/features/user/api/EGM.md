# api

## Overview

TanStack Query hooks, mutations, error mappings, and DTOs for authentication (OTP), self-service profile (`/me`), sessions, API tokens, linked accounts (WhatsApp/Telegram), push devices, KTP/KK identity verification, and user/membership administration.

## Interface

- `useRequestOTP`, `useVerifyOTP`, `useUpdateMe`, `useRegisterDeviceToken`, `useDeleteDeviceToken`, `useTestPush`, `useRevokeSession`, `useCreateToken`, `useRevokeToken`, `useUnlinkAccount`, `useRequestLinkAccountOTP`, `useVerifyLinkAccount`, `useCreateTelegramLinkToken`, `useAdminCreateUser`, `useAdminUpdateUser`, `useAdminDeleteUser`, `useAddTenantMember`, `useAddParokiMember`, `useUpdateTenantMember`, `useUpdateParokiMember`, `useRemoveTenantMember`, `useRemoveParokiMember`, `useDirectoryAddOrgMember`, `useDirectoryUpdateOrgMember`, `useDirectoryRemoveOrgMember`, `useAddUserOrgMember`, `useUpdateUserOrgMember`, `useRemoveUserOrgMember`, `VerifyExtractInput`, `useVerifyExtract`, `VerifyConfirmInput`, `useVerifyConfirm` [actions.ts:useVerifyOTP] — Mutations covering `/auth/otp*`, `/me/*` (profile, push devices, sessions, tokens, accounts, verify extract/confirm), `/users/*`, `/tenant/tenants/*`, and `/orgs/{id}/members/*`.
- `USER_ERRORS` [errors.ts:USER_ERRORS] — Feature error map covering `USER_*`, `AUTH_*`, `REF_*`, `ORG_*`, `TENANT_*`, `UMAT_*`, `VERIFY_*`, and `VALIDATION_ERROR`.
- `userKeys` [keys.ts:userKeys] — TanStack Query key factory for auth roles/providers, self profile/umat/sessions/tokens/accounts, and user/tenant/org directories.
- `useAuthRoles`, `authProvidersQueryOptions`, `useAuthProviders`, `useAgentStatus`, `useMyUmat`, `useVerifyWilayahOptions`, `useVerifyLingkunganOptions`, `useMySessions`, `useMyTokens`, `useMyAccounts`, `useUsersSearch`, `useUserDetail`, `useDirectoryKeuskupan`, `useDirectoryParoki`, `useDirectoryTenants`, `useDirectoryTenantMembers`, `useUserKeuskupanMemberships`, `useUserParokiMemberships`, `useDirectoryParokiMembers`, `useDirectoryOrgs`, `useUserOrgMemberships`, `useDirectoryOrgMembers`, `useDirectoryLookups`, `useDirectoryManagedOrgUsers` [queries.ts:useUsersSearch] — Query hooks for `/auth/*`, `/agent/status`, `/me/*`, `/users/*`, `/ref/*`, `/tenant/*`, and `/orgs/*`.
- `RoleDescriptor`, `User`, `AuthProviders`, `AuthSession`, `UserSession`, `UserAccount`, `UserToken`, `DeviceToken`, `IdentityExtraction`, `VerifyExtractResponse`, `VerifyConfirmResult`, `SelfUmatProfile`, and supporting tenant/org/request DTOs [types.ts:User] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/auth/*`, `/me/*` (including `FormData` uploads for `/me/verify/extract`), `/users/*`, `/tenant/*`, `/orgs/*`, `/ref/*`, and `/agent/status`, invalidating `userKeys` caches on mutation [actions.ts:useVerifyOTP] [actions.ts:useVerifyExtract] [queries.ts:useUsersSearch].

## Verification

- Run: `npm run typecheck`
