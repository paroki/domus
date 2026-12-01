# user

## Overview

Authentication, onboarding, self-service account/profile/identity-verification (`/me/*`), and role-scoped user & membership administration (`/users/*`) feature module.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry restricted to admin roles (`user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, `umat:admin`, `org:admin`).
- `ROLE_SUPER_ADMIN`, `ROLE_CANTUS_ADMIN`, `ROLE_USER`, `ROLE_KEUSKUPAN_ADMIN`, `ROLE_PAROKI_ADMIN`, `ROLE_UMAT_ADMIN`, `ROLE_LITURGI_ADMIN`, `ROLE_ORG_ADMIN`, `ROLE_ORG_MEMBER`, `ROLE_DESCRIPTORS`, `UserDirectoryScope`, `UserDetailTab`, `USER_ROUTES`, `ME_ROUTES`, `getAvailableUserDetailTabs`, `parseUserDetailTab`, `DirectoryOrgUser`, `deduplicateOrgMembers`, `isSuperAdmin`, `isCantusAdmin`, `isKeuskupanAdmin`, `isParokiAdmin`, `isUmatAdmin`, `isLiturgiAdmin`, `isOrgAdmin`, `getAvailableUserScopes`, `canManageUsers`, `getInitials`, `formatUserAgent`, `providerLabel`, `OtpChannel`, `resolveLoginOtpChannels`, `resolveDefaultOtpChannel`, `sanitizeRedirect`, `OnboardingStep`, `buildOnboardingSteps`, `resolveOnboardingStep`, `shouldRedirectToOnboarding`, `USER_GENDERS`, `UserGender`, `getBirthDateBounds` [model.ts:canManageUsers] — Role constants/predicates, scope/tab resolvers, open-redirect sanitizer, OTP channel selectors, and onboarding state helpers.
- `default` [routes.ts:default] — Authenticated route definitions for `/me/*` and `/users/*` (public `/login` and `/onboarding` are mounted in `app/routes.ts`).
- `api`: [./api/EGM.md](./api/EGM.md) — Auth, self-service, KTP/KK verification, and user/membership query/mutation hooks, error map, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `RequireAuth` layout guard, self-service lists/panels, `ServerUrlSwitcher`, `GabrielOnboardingPanel`, `QrCodeSvg`, and `UserOrgTab`.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Login, onboarding, `/me/*` self-service, and `/users/*` admin pages.

## Invariants

- `sanitizeRedirect` prevents open redirects on post-login navigation [model.ts:sanitizeRedirect].
- `shouldRedirectToOnboarding` enforces onboarding completion before accessing main application routes [model.ts:shouldRedirectToOnboarding].
- User directory launcher and management scopes are gated by `ROLE_*` predicates and `canManageUsers` [app.ts:app] [model.ts:canManageUsers].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
