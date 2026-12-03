# pages

## Overview

Route pages for login, new-user onboarding, self-service profile/verification/token/account linking (`/me/*`), and role-scoped user directory & membership administration (`/users/*`).

## Interface

- `meta`, `default`, `LoginWizard` (`LoginPage`, `OnboardingPage`) [LoginPage.tsx:LoginPage] [LoginPage.tsx:LoginWizard] [OnboardingPage.tsx:OnboardingPage] — Public 2-step login wizard (`/login`: Step 1 new-user invite-code vs existing-account path selection, Step 2 WhatsApp-only OTP + Tauri server switcher) and guided user onboarding (`/onboarding`).
- `meta`, `default` (`MePage`, `VerifyPage`, `TokenCreatePage`, `WhatsAppLinkPage`, `TelegramLinkPage`) [MePage.tsx:MePage] [VerifyPage.tsx:VerifyPage] [WhatsAppLinkPage.tsx:WhatsAppLinkPage] [TelegramLinkPage.tsx:TelegramLinkPage] — Self-service profile (`/me`), KTP/KK document OCR verification (`/me/verify`), API token creation (`/me/tokens/new`), and WhatsApp/Telegram account linking pages.
- `meta`, `default` (`UserPage`, `DirectoryFeedback`, `UserDirectoryPreview`, `UserCreatePage`, `UserDetailPage`, `UserKeuskupanAddPage`, `UserParokiAddPage`, `UserOrgAddPage`) [UserPage.tsx:UserPage] [UserDetailPage.tsx:UserDetailPage] — Admin user directory (`/users`), user creation (`/users/new`), user detail (`/users/:id`), and keuskupan/paroki/organization membership assignment pages.

## Invariants

- None

## Side Effects

- Executes auth, onboarding, profile, verification, token, user CRUD, and membership mutations via `mutateAsync` [LoginPage.tsx:LoginPage] [MePage.tsx:MePage] [OnboardingPage.tsx:OnboardingPage] [TokenCreatePage.tsx:TokenCreatePage] [UserCreatePage.tsx:UserCreatePage] [UserDetailPage.tsx:UserDetailPage] [UserKeuskupanAddPage.tsx:UserKeuskupanAddPage] [UserOrgAddPage.tsx:UserOrgAddPage] [UserParokiAddPage.tsx:UserParokiAddPage] [VerifyPage.tsx:VerifyPage].
- `VerifyPage` compresses KTP/KK images via `compressImage` and creates preview object URLs via `URL.createObjectURL` [VerifyPage.tsx:VerifyPage].
- `TokenCreatePage` copies newly created API tokens to `navigator.clipboard` [TokenCreatePage.tsx:TokenCreatePage]; `OnboardingPage` scrolls via `window.scrollTo` and queries `document.getElementById` [OnboardingPage.tsx:OnboardingPage]; `UserDetailPage` schedules timers via `window.setTimeout`/`window.clearTimeout` [UserDetailPage.tsx:UserDetailPage].

## Verification

- Run: `npm run typecheck`
