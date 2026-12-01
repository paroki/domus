# User & Authentication Page Objects

## Overview

Provides Playwright Page Object Models for email OTP login (`LoginPage`), first-time user onboarding (`OnboardingPage`), self-service profile/security/PAT/notification settings (`MePage`), and the multi-tab user directory & role administration console (`UsersPage`).

## Interface

- `LoginPage` (`[login.page.ts:LoginPage]`): Extends `BasePage`; exposes login/OTP workflows (`expectLoaded`, `requestEmailOtp`, `requestEmailOtpWithInvite`, `submitOtpCode`, `expectErrorAlert`).
- `MePage` (`[me.page.ts:MePage]`): Extends `BasePage`; exposes profile edits (`expectLoaded`, `updateProfile`, `expectProfileValues`, `expectProfileSaved`, `logout`), session/account security (`expectCurrentSessionVisible`, `revokeOtherSession`, `expectLastAccountProtected`), personal access tokens (`createToken`, `expectTokenVisible`, `revokeToken`), push notifications (`expectDeviceNotificationCardVisible`, `setNotificationChannel`, `expectNotificationChannelChecked`, `sendTestNotification`, `expectTestNotificationSent`), and verified umat status (`expectVerifyCtaVisible`, `expectVerifiedUmatCardVisible`).
- `OnboardingPage` (`[onboarding.page.ts:OnboardingPage]`): Extends `BasePage`; exposes onboarding checks and completion (`expectLoaded`, `expectBirthDateBounds`, `completeBiodataAndFinish`).
- `UserDetailTabLabel` / `UsersPage` (`[users.page.ts:UserDetailTabLabel]`, `[users.page.ts:UsersPage]`): Extends `BasePage`; manages user directory search/filtering, global user creation, profile updates, Super Admin / Cantus Admin / Umat Admin / Liturgi Admin role grants/revocations, user enable/disable/delete, and Keuskupan/Paroki/Organization membership management.

## Invariants

- `LoginPage.requestEmailOtpWithInvite` waits for `POST /api/auth/otp`; `LoginPage.expectErrorAlert` asserts the `"Kode OTP"` field is not rendered when an error alert appears (`[login.page.ts:requestEmailOtpWithInvite]`, `[login.page.ts:expectErrorAlert]`).
- `MePage.createToken` asserts the generated plaintext PAT starts with `"dms_"` (`[me.page.ts:createToken]`).
- `MePage.setNotificationChannel` waits for `PATCH /api/me` (`200`), `MePage.sendTestNotification` waits for `POST /api/me/push/test` (`204`), and `MePage.revokeOtherSession` / `revokeToken` wait for `POST /api/me/{sessions,tokens}/search` (`200`) (`[me.page.ts:setNotificationChannel]`, `[me.page.ts:sendTestNotification]`, `[me.page.ts:revokeOtherSession]`, `[me.page.ts:revokeToken]`).
- `OnboardingPage.expectBirthDateBounds` asserts birth date `min` equals UTC today minus 120 years and `max` equals UTC today minus 13 years (`[onboarding.page.ts:expectBirthDateBounds]`).
- `UsersPage.enableUser` waits for `PATCH /api/users/*` (`200`) before asserting `"Nonaktifkan"` visibility (`[users.page.ts:enableUser]`).

## Side Effects

- Mutates user sessions, profiles, personal access tokens, notification preferences, onboarding status, and user/role/membership records via browser interactions (`[login.page.ts:LoginPage]`, `[me.page.ts:MePage]`, `[onboarding.page.ts:OnboardingPage]`, `[users.page.ts:UsersPage]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
