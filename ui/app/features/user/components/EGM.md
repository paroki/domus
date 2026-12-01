# components

## Overview

Reusable authentication, self-service account/device/session/token/umat management, Tauri server URL switcher, QR code rendering, and admin user-organization membership components.

## Interface

- `RequireAuth` (`default`) [RequireAuth.tsx:RequireAuth] — Route layout guard verifying `useMe()`, synchronizing active paroki/keuskupan IDs, redirecting unauthenticated callers to `/login?redirect=...`, and redirecting un-onboarded users to `/onboarding?next=...`.
- `AccountList`, `SessionList`, `TokenList`, `DeviceNotificationCard`, `MeUmatCard`, `TelegramLinkPanel`, `WhatsAppLinkForm`, `QrCodeSvg` [MeUmatCard.tsx:MeUmatCard] [QrCodeSvg.tsx:QrCodeSvg] — Self-service account, session, API token, push notification, verified umat/document preview, and messaging-channel linking components.
- `GabrielOnboardingPanel` [GabrielOnboardingPanel.tsx:GabrielOnboardingPanel] — Embedded Gabriel AI assistant chat panel used during onboarding.
- `ServerUrlSwitcher` [ServerUrlSwitcher.tsx:ServerUrlSwitcher] — Tauri native server URL selector/validator using `validateAndProbeServerUrl`.
- `UserAvatar` [DirectoryShared.tsx:UserAvatar] — Initials/avatar badge component.
- `UserOrgTab` [UserOrgTab.tsx:UserOrgTab] — Admin user detail tab managing organization memberships.

## Invariants

- `RequireAuth` clears active paroki and keuskupan headers on HTTP `401` `ApiError` and blocks child routes until `useMe()` resolves an authenticated, onboarded session [RequireAuth.tsx:RequireAuth].
- `GabrielOnboardingPanel` and `MeUmatCard` cancel in-flight fetch requests with `AbortController` on unmount [GabrielOnboardingPanel.tsx:GabrielOnboardingPanel] [MeUmatCard.tsx:MeUmatCard].

## Side Effects

- `RequireAuth` mutates active tenant state via `setActiveParoki`, `setActiveKeuskupanId`, and `clearActiveKeuskupanId` [RequireAuth.tsx:RequireAuth].
- `GabrielOnboardingPanel` streams `POST /api/agent/chat` via `fetch`; `MeUmatCard` fetches `/api/umat/dokumen/:id` and creates object URLs via `URL.createObjectURL` [GabrielOnboardingPanel.tsx:GabrielOnboardingPanel] [MeUmatCard.tsx:MeUmatCard].
- `TelegramLinkPanel` writes link commands/URLs to `navigator.clipboard` [TelegramLinkPanel.tsx:TelegramLinkPanel].
- Account, device, session, token, WhatsApp/Telegram link, and org membership components execute mutations via `mutateAsync` [AccountList.tsx:AccountList] [DeviceNotificationCard.tsx:DeviceNotificationCard] [SessionList.tsx:SessionList] [TokenList.tsx:TokenList] [TelegramLinkPanel.tsx:TelegramLinkPanel] [WhatsAppLinkForm.tsx:WhatsAppLinkForm] [UserOrgTab.tsx:UserOrgTab].

## Verification

- Run: `npm run typecheck`
