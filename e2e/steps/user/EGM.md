# User & Auth Step Definitions

## Overview

Registers Cucumber BDD step definitions for member authentication, invite redemption, onboarding, self-service profile/security/PAT/push notifications, KTP/KK self-verification (`member-auth.feature`), and global user directory administration (`users.feature`).

## Interface

- Member auth & self-service steps (`[member-auth.steps.ts:Given]`, `[member-auth.steps.ts:When]`, `[member-auth.steps.ts:Then]`): Seeds org invites (active/custom/revoked) via `bootstrapOrgAdminSession` and `TestClient`, seeds deterministic OTPs (`seedOtpCode`), drives login/join/onboarding/profile/PAT/notification flows via `this.pages.user.{login,onboarding,me}` and `this.pages.org.join`, verifies PAT Bearer auth via `fetch`, and stubs `/api/me/verify/{extract,confirm}` for KTP/KK self-verification.
- User directory admin steps (`[users.steps.ts:Given]`, `[users.steps.ts:When]`, `[users.steps.ts:Then]`): Seeds global users (`POST /users`) and keuskupan/paroki/tenant fixtures (`POST /ref/keuskupan`, `POST /ref/paroki`, `POST /tenant/tenants`) via `this.client`, and delegates directory CRUD, Super Admin promotion/demotion, enable/disable, and paroki membership steps to `this.pages.user.users`.

## Invariants

- Module-level `currentInviteCode` and `lastCreatedPat` hold the active invite code and generated PAT (`dms_*`) across steps within a sequential scenario (`[member-auth.steps.ts:currentInviteCode]`, `[member-auth.steps.ts:lastCreatedPat]`).
- PAT verification steps assert HTTP `200` before revocation and HTTP `401` after revocation via `fetch` with `Authorization: Bearer <lastCreatedPat>` (`[member-auth.steps.ts:Then]`).
- Self-verification steps intercept `**/api/me/verify/extract` (and `**/api/me/verify/confirm` for conflict tests) with Playwright `page.route` and upload an in-memory 1x1 PNG (`FIXTURE_PNG_BUFFER`) (`[member-auth.steps.ts:FIXTURE_PNG_BUFFER]`, `[member-auth.steps.ts:When]`).
- `Given("a keuskupan {string} and paroki {string} exist")` asserts HTTP `201` on keuskupan, paroki, and tenant creation (`[users.steps.ts:Given]`).

## Side Effects

- Bootstraps org-admin sessions, creates/revokes invites, seeds OTPs, registers Playwright network route stubs, makes live `fetch` calls with Bearer tokens, seeds users/keuskupan/paroki/tenants via `TestClient`, and mutates user/profile/PAT state via browser interactions (`[member-auth.steps.ts:Given]`, `[member-auth.steps.ts:When]`, `[users.steps.ts:Given]`, `[users.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
