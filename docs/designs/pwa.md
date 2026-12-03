# Installable iOS/Android PWA for Domus

*   **Author:** Anthonius
*   **Status:** Proposed
*   **Date:** 2026-12-02

--------------------------------------------------------------------------------

## Overview

Domus is a single-binary Go modular monolith serving an embedded React Router v8 SPA (`ssr: false`). This design supersedes the prior PWA retirement note in [tauri.md](./tauri.md) so Domus can be installed as a standalone Progressive Web App (PWA) on iOS Safari and Android Chrome—avoiding the $99 USD/year Apple Developer fee for iOS App Store distribution—while existing Tauri desktop and Android builds continue unchanged (a follow-up cross-reference update to `tauri.md` will be made upon acceptance). It also adds offline read-only access for Event and Tugas (liturgical/parish assignment, backed by `internal/liturgi` and `ui/app/features/liturgi/`) data and enables standard W3C Web Push notifications.

## The Problem

Parish administrators and umat (parishioners) need an app-like mobile experience on iOS and Android (home-screen icon, standalone window without browser chrome, push notifications, and read-only access to schedules/tasks when signal drops in church buildings). Distributing an iOS app through the Apple App Store requires a $99 USD/year Apple Developer account, which is outside budget. Meanwhile, unconstrained PWA setups introduce four failure modes for Domus:

1.  **Stale-Asset Rolling Deploy Failure**: Cache-First or unvalidated precaching of `index.html` in a Service Worker causes version skew against rotated `/assets/*.js` hashes embedded via `ui/embed.go` during rolling Kubernetes deploys on the `olympus` cluster.
2.  **Multi-Tenant Cache Drift & SSE Interruption**: Intercepting `/api/*` or `EventSource` requests in a Service Worker risks interrupting AI Agent Server-Sent Events (SSE) streams and leaking cached data across tenants (`keuskupan` [diocese] / `paroki` [parish]) or users.
3.  **iOS Standalone Cookie Isolation**: iOS Home Screen PWAs isolate WebKit cookies from Safari, breaking external OAuth2 logins (Google/GitHub).
4.  **iOS Discovery & Permission Traps**: iOS Safari never shows an automatic install prompt and blocks Web Push permission requests outside a user gesture inside an installed Home Screen PWA (iOS 16.4+).

## Goals

*   **App-Store-Free Mobile Installability**: Enable standalone home-screen installation on iOS Safari and Android Chrome using `manifest.webmanifest`, iOS standalone meta tags, and Deep Sacristy Green splash colors (`#f3f5f1` background, `#1f4d3a` theme).
*   **Safe Offline Read-Only (Event & Tugas)**: Allow users to view previously loaded Event and Tugas data while offline, including cold-starting the installed PWA, without risking stale asset hashes during online rolling deploys and without leaking cached data across tenants or after logout.
*   **Cross-Platform Web Push**: Deliver W3C Web Push notifications (VAPID) to Android Chrome and iOS 16.4+ installed PWAs, reusing `internal/user` and `internal/platform/pushx` with automatic pruning of expired (`404`/`410`) subscriptions.
*   **iOS Standalone Login Reliability**: Prevent failed OAuth2 logins in iOS standalone mode by prioritizing Email/WhatsApp/Telegram OTP when available and displaying an inline Safari cookie-isolation warning.
*   **Non-Intrusive Install Discovery**: Guide mobile web users via a dismissible top install banner (avoiding collision with `AgentBottomDock`, the bottom chat/navigation bar in `ui/app/shell/`) while remaining hidden in Tauri (`isTauri()`) and already-installed standalone mode.

## Non-Goals

*   **iOS App Store Distribution**: Publishing or signing `.ipa` builds through an Apple Developer account.
*   **Offline Writes & Sync Queues**: Creating, editing, or deleting events, tasks, or admin records while offline.
*   **Broad Offline Caching**: Caching AI Agent SSE streams, Cantus (liturgical songbook) media, member directories, or administrative mutations.
*   **Tauri Runtime Changes**: Modifying desktop or mobile Tauri packaging, deep links, or keyring storage ([tauri.md](./tauri.md)).

## Open Questions

None. (Resolved: Web Push extends `internal/user`, `UserDeviceToken`, `internal/platform/setting`, and `internal/platform/pushx` rather than creating a separate `internal/push` feature.)

## Critical User Journeys (CUJs)

### CUJ 1: Install Domus on iOS Safari or Android Chrome

*   **Given**: A user opens Domus in mobile Safari (iOS) or Chrome (Android), not inside Tauri and not yet in standalone mode.
*   **When**: The user sees the dismissible top install banner below `<Header />` and taps "Install" (Android `beforeinstallprompt`) or follows the two-step Share -> "Tambahkan ke Layar Utama" guide (iOS).
*   **Then**: Domus installs to the home screen with its 192px/512px icon, launches into standalone mode with `#f3f5f1` / `#1f4d3a` splash styling, and no longer shows the install banner.

### CUJ 2: Sign In Inside iOS Standalone PWA

*   **Given**: A user launches Domus from the iOS Home Screen (`isStandalonePwa() && isIosDevice()`) and is unauthenticated.
*   **When**: `LoginPage` renders available authentication methods.
*   **Then**: *(Superseded on `/login`)* `LoginPage.tsx` was subsequently simplified to a 2-step WhatsApp-only OTP wizard (removing OAuth2, Email OTP, and Telegram OTP from `/login`), avoiding iOS standalone OAuth2 cookie isolation entirely. Originally, if OTP channels were configured, OAuth2 buttons were demoted/collapsed behind an inline Safari cookie-isolation warning.

### CUJ 3: View Event and Tugas Data Offline

*   **Given**: An authenticated user has previously loaded Event and Tugas pages while online, then loses network connectivity and reopens the installed PWA.
*   **When**: `sw.js` serves the Network-First HTML shell (with bounded timeout fallback) and cached hashed `/assets/*` bundles, while `@tanstack/react-query-persist-client` hydrates persisted `sessionKeys.me`, Event (`eventKeys`), and Tugas (`liturgiKeys`) queries.
*   **Then**: `RequireAuth` permits rendering from cached `me`, the user sees their cached Event and Tugas lists alongside an offline indicator strip below `<Header />` in `AppShell`, and all persisted offline cache is wiped immediately on logout, `401` on reconnect, or tenant/paroki switch.

### CUJ 4: Opt In to and Receive Web Push Notifications

*   **Given**: A user is running Domus in Android Chrome or an iOS 16.4+ Home Screen-installed PWA (`!isTauri()`).
*   **When**: The user taps the notification opt-in control in `DeviceNotificationCard`, grants browser permission, and the frontend sends the `PushSubscription` to `POST /api/me/push/devices`.
*   **Then**: The backend stores the canonicalized subscription in PostgreSQL (`user_device_token` with `platform = "web"`), dispatches VAPID-signed payloads via `NotifyUser -> PushNotification -> DispatchPushToUser` (calling `pushx.SendWebPush` and recording deliveries in `UserNotificationLog`), `sw.js` renders the notification (`push` + `notificationclick`), and `404`/`410 Gone` responses prune the dead token.

## Technical Plan (Architecture)

### System Architecture Diagram

```text
+-----------------------------------------------------------------------+
| Mobile Browser / Installed PWA (!isTauri)                             |
|  - root.tsx: manifest + #1f4d3a / #f3f5f1 + sw.js + preloadError      |
|  - AppShell.tsx: top PwaInstallBanner + offline indicator + wipe hook |
|  - LoginPage.tsx: iOS standalone -> OTP-first + demoted OAuth warning |
|  - query-client.ts: PersistQueryClientProvider (me, event, liturgi)   |
|  - DeviceNotificationCard.tsx: Web Push opt-in / unsubscribe          |
+------------------------------+----------------------------------------+
                               |
          +--------------------+--------------------+
          v                                         v
+-------------------+                     +-----------------------------+
| ui/public/sw.js   |                     | internal/app/fiber.go       |
| - Network-First   |                     | - no-cache on /sw.js &      |
|   navigate (4s)   |                     |   /manifest.webmanifest     |
| - Stable /assets  |                     +--------------+--------------+
| - push & click    |                                    |
+---------+---------+                                    v
          ^                               +-----------------------------+
          | VAPID Push (410 -> prune)     | internal/user + pushx       |
+---------+---------+                     | - setting.Store user.push.* |
| Push Gateway      | <------------------ | - GET /me/push/vapid-key    |
| (FCM / APNs Web)  |                     | - POST /me/push/devices     |
+-------------------+                     | - UserDeviceToken (web)     |
                                          +-----------------------------+
```

### 1. PWA Manifest, Meta Tags & Static Cache Headers

*   **Manifest (`ui/public/manifest.webmanifest`)**: Declares `name` (`Domus`), `short_name` (`Domus`), `start_url` (`/`), `display` (`standalone`), `background_color` (`#f3f5f1` matching `--canvas`), `theme_color` (`#1f4d3a` matching Deep Sacristy Green `--primary`), and icons (`/logo-192.png`, `/logo-512.png`, `/logo-maskable-512.png`, all already present in `ui/public/`).
*   **Root HTML (`ui/app/root.tsx`)**: Updates `theme-color` from `#1e40af` to `#1f4d3a`, links `/manifest.webmanifest`, adds iOS standalone meta tags (`apple-mobile-web-app-capable`, `mobile-web-app-capable`, `apple-mobile-web-app-status-bar-style` set to `"default"`, `apple-mobile-web-app-title`), adds a `vite:preloadError` reload recovery listener guarded by `navigator.onLine` and a 10-second `sessionStorage` cooldown, and registers `/sw.js` when `!isTauri()`.
*   **Go Static Headers (`internal/app/fiber.go`)**: Updates `mountSPA` to set `Cache-Control: no-cache, no-store, must-revalidate` on `/sw.js` and `/manifest.webmanifest` before `static.New`.

### 2. Service Worker & Offline Read-Only (Event & Tugas)

*   **Service Worker (`ui/public/sw.js`)**:
    *   **Install & Activate**: Pre-caches `"/"` on `install` (`skipWaiting()`) and calls `clients.claim()` on `activate` (retaining the stable `/assets/*` cache across rolling deploys so open tabs do not lose lazy chunks).
    *   **Navigation (`request.mode === "navigate"`)**: Network-First with a 4-second `AbortController` timeout, updating the cached `"/"` shell on success and falling back to cached `"/"` when offline or timed out.
    *   **Immutable Assets (`/assets/*`)**: Stable cache (`domus-assets-v1`), Cache-First for `200 OK` responses bounded to 100 entries with FIFO eviction so iOS HTTP cache eviction or unvisited lazy chunks do not break offline cold-start.
    *   `/api/*` and SSE streams are never intercepted or cached in `sw.js`.
*   **TanStack Query Persistence (`ui/app/shared/api/query-client.ts`, `ui/app/root.tsx`, `ui/app/features/user/components/RequireAuth.tsx`)**:
    *   Uses `@tanstack/react-query-persist-client` + `@tanstack/query-sync-storage-persister` (`PersistQueryClientProvider` in `root.tsx`) with `shouldDehydrateQuery` allowlisting `sessionKeys.me`, `eventKeys`, and `liturgiKeys` (excluding `cantusSearch` and member-directory lookup keys `parokiMembers` / `orgMembers`), `maxAge: 24h`, and `try/catch` quota protection.
    *   Event and Tugas read queries use `networkMode: "offlineFirst"` so cached data renders offline. `AppShell` tracks `navigator.onLine` and window `online`/`offline` events to render a slim offline indicator strip below `<Header />`.
    *   `RequireAuth` permits rendering from cached `sessionKeys.me` when offline and redirects to `/login` only on `ApiError` `401`.
*   **Logout, `401` & Tenant-Switch Cleanup (`ui/app/shared/api/query-client.ts`, `ui/app/shared/api/session.ts`, `ui/app/shell/AppShell.tsx`)**:
    *   Exposes `clearPersistedQueryCache(qc)` in `query-client.ts` (calling `persister.removeClient()` + `qc.removeQueries` / `qc.clear()`).
    *   Invoked on `ApiError` `401` (via `QueryCache.onError` / `RequireAuth`), on `useLogout` (alongside best-effort `subscription.unsubscribe()` on `PushManager`), and in `AppShell` when `activeKeuskupanId` or `activeParokiId` changes (handling `useSwitchParoki` / `useSwitchTenant` in one place).

### 3. Platform Detection, Install Banner & iOS Standalone Login

*   **Runtime Helpers (`ui/app/shared/platform/runtime.ts`)**: Exposes `isStandalonePwa()`, `isIosDevice()` (including iPadOS), and a module-level store for the deferred `beforeinstallprompt` event, leaving `isTauri()` and `getPlatform()` unchanged.
*   **Top Install Hint Banner (`ui/app/shell/PwaInstallBanner.tsx`, `ui/app/shell/AppShell.tsx`)**: Renders a compact dismissible strip below `<Header />` (avoiding `AgentBottomDock`) gated on `!isTauri() && !isStandalonePwa()` and dismissal persisted in `localStorage`. Shows an "Install" button on Android Chrome or Share-icon instructions on iOS Safari in Bahasa Indonesia (`ui/app/shared/i18n/locales/id.ts`).
*   **iOS Standalone Login Fallback (`ui/app/features/user/pages/LoginPage.tsx`)**: *(Superseded)* `/login` now uses a 2-step WhatsApp-only OTP wizard with no external OAuth2 buttons, eliminating Safari cookie-isolation issues in iOS standalone mode.

### 4. W3C Web Push (Extending `internal/user`, `setting.Store` & `pushx`)

*   **Runtime Settings (`internal/user/user.go`)**: Registers `user.push.vapid_public_key`, `user.push.vapid_private_key` (`Secret: true`), and `user.push.vapid_subject` via `internal/platform/setting.Descriptor` (matching existing `user.push.fcm_*` and `user.push.apns_*` keys). `RegisterSettings` `OnChange` validates that all three VAPID fields are present and valid (`mailto:` or `https://` subject) whenever any VAPID field is set, constructs `pushx.New(...)` even if FCM/APNs are empty, and stores the active VAPID public key for `Handler`.
*   **Ent Schema (`ent/schema/user_device_token.go`)**: Adds `"web"` to `platform` enum (`"android"`, `"ios"`, `"web"`).
*   **Web Push Sender (`internal/platform/pushx/pushx.go`)**: Adds `SendWebPush(ctx context.Context, subJSON string, msg Message) error` using `github.com/SherClockHolmes/webpush-go` and reusing `s.httpClient` (10-second timeout + `cfg.HTTPClient` test injection) via `webpush.Options.HTTPClient`. Serializes wire payload `{ "title": ..., "body": ..., "url": ... }` and maps `404`/`410 Gone` to `pushx.ErrTokenInvalid` so `DispatchPushToUser` prunes dead tokens.
*   **User Feature API (`internal/user/domain/dto.go`, `internal/user/service/notification.go`, `internal/user/handler/push.go`)**:
    *   Allows `platform = "web"` (`PlatformWeb`) in `RegisterDeviceTokenRequest` and `Service.UpsertDeviceToken`; unmarshals and re-marshals `{ endpoint, keys: { p256dh, auth } }` into canonical JSON (returning `422` if invalid) so `.Unique()` on `token` deduplicates, and reassigns `user_id`/`session_id` on token conflict if another user previously registered the same browser endpoint.
    *   Adds authenticated `GET /api/me/push/vapid-key` returning `VapidPublicKeyResponse` (`publicKey`, `enabled`).
    *   Reuses `NotifyUser -> PushNotification -> DispatchPushToUser -> UserNotificationLog` (where `DispatchPushToUser` in `internal/user/service/notification.go` dispatches `SendWebPush` for `PlatformWeb`) and `POST /api/me/push/test`.
*   **Frontend Opt-In (`ui/app/features/user/components/DeviceNotificationCard.tsx`)**: Extends `DeviceNotificationCard` (updating i18n key `notifications.nativeOnlyHint` in `id.ts` when `!isTauri()`) with an explicit user-tap subscribe/unsubscribe toggle gated on `!isTauri() && "Notification" in window && "serviceWorker" in navigator` (and `isStandalonePwa()` on iOS). Persists the returned `DeviceTokenResponse.id` in `localStorage` keyed by subscription endpoint so unsubscribe calls `DELETE /api/me/push/devices/:id` (when stored) and `subscription.unsubscribe()`.

## Alternatives Considered

### Alternative A: Strictly Zero-Cache No-Op `sw.js`

*   **Pros**: Zero risk of stale HTML/JS cache across deploys; minimal code.
*   **Cons**: Cold-starting the installed PWA while offline fails with a browser offline error page.
*   **Reason for Rejection**: Offline read-only Event and Tugas access requires a Network-First navigation shell and bounded `/assets/*` fallback in `sw.js`.

### Alternative B: Service Worker API Response Caching

*   **Pros**: Intercepts GET requests transparently without client query persistence.
*   **Cons**: Creates two sources of truth alongside TanStack Query, risks caching authenticated/SSE endpoints, and complicates logout/tenant-switch data wiping.
*   **Reason for Rejection**: Scoped `@tanstack/react-query-persist-client` persistence for `sessionKeys.me`, Event, and Tugas queries is simpler to scope by tenant and wipe on logout.

### Alternative C: Deferring Web Push (WhatsApp/Telegram Only)

*   **Pros**: Keeps PWA scope purely frontend with no VAPID settings or backend push changes.
*   **Cons**: No browser/home-screen push notifications on Android or iOS 16.4+.
*   **Reason for Rejection**: Web Push is included now to deliver notifications on both Android Chrome and iOS 16.4+ installed PWAs.

### Alternative D: Separate `internal/push` Feature and `push_subscription` Schema

*   **Pros**: Separate schema isolation for W3C `PushSubscription` fields (`endpoint`, `p256dh`, `auth`) and VAPID config.
*   **Cons**: Duplicates `NotifyUser`, `TestPushNotification`, `UserNotificationLog`, and `ErrTokenInvalid` pruning already built in `internal/user`.
*   **Reason for Rejection**: Extending `internal/user`, `UserDeviceToken` (`platform = "web"`), `setting.Store`, and `internal/platform/pushx` reuses existing notification infrastructure.

### Alternative E: Keep OAuth2 Buttons Prominent in iOS Standalone

*   **Pros**: No conditional login UI code.
*   **Cons**: External OAuth2 redirects break out into Safari with an isolated cookie jar, leaving the iOS standalone PWA unauthenticated.
*   **Reason for Rejection**: Demoting OAuth2 behind an inline warning when OTP channels exist guides users to in-app OTP without locking out OAuth-only accounts.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Wipe persisted offline query cache immediately on logout (`useLogout`), `401` on reconnect (`QueryCache.onError` / `RequireAuth`), or tenant switch (`AppShell`), and call `subscription.unsubscribe()` on logout.
    *   Store `user.push.vapid_private_key` encrypted via `internal/platform/setting.Store` (`Secret: true`); never generate ephemeral VAPID keys on startup.
*   **Performance & Rolling Deploys**:
    *   Serve `/sw.js` and `/manifest.webmanifest` with `Cache-Control: no-cache, no-store, must-revalidate` in `internal/app/fiber.go` so browsers do not serve stale Service Worker or manifest files from HTTP cache.
    *   Keep `navigate` Network-First (4s timeout), retain stable `/assets/*` cache across `activate`, and never cache `/api/*` in `sw.js`, preventing hash mismatch errors and SSE interruptions during rolling deploys.
*   **Rollout & Rollback**:
    *   Adding `"web"` to `UserDeviceToken.platform` enum requires Ent client regeneration (`mise run ent`) and `APP_AUTO_MIGRATE=true` (automatic schema migration on startup) in dev/staging, with manual SQL migration by a human maintainer before release.

### Risks & Mitigations

*   **`localStorage` ~5 MB Quota & Synchronous I/O**: Mitigated by allowlisting only `sessionKeys.me`, `eventKeys`, and `liturgiKeys` (excluding `cantusSearch`, `parokiMembers`, `orgMembers`, and `maxAge: 24h`) and wrapping storage writes in `try/catch` to ignore `QuotaExceededError`.
*   **iOS Safari Storage Eviction**: Safari may evict `localStorage` and `CacheStorage` after ~7 days of inactivity; mitigated by treating offline storage as a best-effort read cache that re-hydrates automatically on the next online visit.
*   **VAPID Key Loss or Rotation**: Rotating `user.push.vapid_*` in `setting.Store` invalidates existing browser subscriptions; push gateway `404`/`410` responses trigger automatic pruning via `ErrTokenInvalid`, and users re-subscribe on next visit.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Phase 1: Manifest, Service Worker, Static Headers & Install Banner

1.  **`ui/public/manifest.webmanifest` (Create)**: Define `Domus` standalone manifest (`background_color: "#f3f5f1"`, `theme_color: "#1f4d3a"`, icons `/logo-192.png`, `/logo-512.png`, `/logo-maskable-512.png` — all three PNGs already exist in `ui/public/`).
2.  **`ui/public/sw.js` (Create)**: Pre-cache `"/"` on `install` (`skipWaiting()`), call `clients.claim()` on `activate` (preserving stable `domus-assets-v1`), handle Network-First `navigate` (4s `AbortController` timeout, updating `"/"`), bounded Cache-First `/assets/*` (`200 OK` only, max 100 entries FIFO), and `push` / `notificationclick` handlers expecting `{ title, body, url }`.
3.  **`internal/app/fiber.go` & `internal/app/fiber_test.go` (Modify)**: Set `Cache-Control: no-cache, no-store, must-revalidate` for `/sw.js` and `/manifest.webmanifest` in `mountSPA`, and test header responses in `fiber_test.go`.
4.  **`ui/app/root.tsx` & `ui/app/shared/platform/runtime.ts` (Modify)**: Update `theme-color` to `#1f4d3a`, add manifest link + iOS meta tags (`apple-mobile-web-app-status-bar-style` = `"default"`), add `vite:preloadError` reload handler (guarded by `navigator.onLine` + 10s `sessionStorage` cooldown), register `/sw.js` (`!isTauri()`), and add `isStandalonePwa()`, `isIosDevice()`, and a module-level `beforeinstallprompt` store in `runtime.ts`.
5.  **`ui/app/shell/PwaInstallBanner.tsx` (Create), `ui/app/shell/AppShell.tsx` & `ui/app/shared/i18n/locales/id.ts` (Modify)**: Render dismissible top install strip below `<Header />` (dismissal persisted in `localStorage`) with Android install CTA / iOS Share steps, plus a slim offline status strip below `<Header />` driven by `navigator.onLine` and window `online`/`offline` events in `AppShell.tsx`.
*   **Phase 1 Checkpoint**: `mise run qc:ui && go test -race ./internal/app/...`

### Phase 2: Offline Read-Only (Event & Tugas) & iOS Standalone Login

6.  **`ui/package.json` (Modify)**: Add `@tanstack/react-query-persist-client` and `@tanstack/query-sync-storage-persister`.
7.  **`ui/app/shared/api/query-client.ts`, `ui/app/root.tsx`, `ui/app/shared/api/session.ts`, `ui/app/shell/AppShell.tsx`, `ui/app/features/user/components/RequireAuth.tsx` (Modify)**: Wire `PersistQueryClientProvider` in `root.tsx` (`shouldDehydrateQuery` allowlisting `sessionKeys.me`, `eventKeys`, `liturgiKeys` excluding `cantusSearch` and member lists; `maxAge: 24h`, `try/catch` quota guard); add `clearPersistedQueryCache(qc)` called on `ApiError` `401` (`QueryCache.onError` / `RequireAuth`), on `useLogout` (plus `subscription.unsubscribe()`), and in `AppShell` on `activeKeuskupanId`/`activeParokiId` change; update `RequireAuth` to allow cached `me` when offline.
8.  **`ui/app/features/event/api/queries.ts` & `ui/app/features/liturgi/api/queries.ts` (Modify)**: Set `networkMode: "offlineFirst"` on read-only Event and Tugas queries.
9.  **`ui/app/features/user/pages/LoginPage.tsx` & `ui/app/shared/i18n/locales/id.ts` (Modify)**: In iOS standalone mode, demote/collapse OAuth2 buttons behind an inline Safari cookie-isolation warning when OTP channels are configured (or keep prominent with warning when none are configured).
10. **Tests (`ui/app/shared/platform/runtime.test.ts`, `ui/app/shared/api/query-client.test.ts`, `ui/app/features/user/pages/LoginPage.test.tsx`) (Create/Modify)**: Cover `isStandalonePwa` / iPadOS detection, logout/`401`/tenant-switch offline cache wipe, and `LoginPage` iOS standalone behavior.
*   **Phase 2 Checkpoint**: `mise run qc:ui`

### Phase 3: Ent Schema, `pushx` Web Push, User API & `DeviceNotificationCard`

11. **Ent Schema (`ent/schema/user_device_token.go`) (Modify)**: Add `"web"` to `platform` enum (`"android"`, `"ios"`, `"web"`) and run `mise run ent`.
12. **Web Push Sender (`go.mod`, `internal/platform/pushx/pushx.go`, `internal/platform/pushx/pushx_test.go`) (Modify)**: Add `github.com/SherClockHolmes/webpush-go`; add VAPID config fields and `SendWebPush(ctx context.Context, subJSON string, msg Message) error` reusing `s.httpClient` via `webpush.Options.HTTPClient`, serializing `{ title, body, url }`, and mapping `404`/`410 Gone` -> `ErrTokenInvalid` + unit tests.
13. **User Feature Backend (`internal/user/user.go`, `internal/user/domain/dto.go`, `internal/user/service/notification.go`, `internal/user/handler/push.go`, `internal/user/handler/handler.go`, `internal/user/user_test.go`) (Modify)**: Register `user.push.vapid_*` in `setting.Descriptor`, validate partial/complete VAPID config and construct `pushx` in `s.OnChange` when VAPID keys exist, add `VapidPublicKeyResponse` (`publicKey`, `enabled`) and authenticated `GET /api/me/push/vapid-key` with Swag annotations, validate/canonicalize `PushSubscription` JSON (`422` on invalid), reassign `user_id`/`session_id` on token conflict and allow `PlatformWeb` in `UpsertDeviceToken`, wire `SendWebPush` into `DispatchPushToUser`, and add API tests. Run `mise run api`.
14. **Web Push Opt-In UI (`ui/app/features/user/components/DeviceNotificationCard.tsx`, `ui/app/features/user/api/keys.ts`, `ui/app/features/user/api/queries.ts`, `ui/app/features/user/api/actions.ts`, `ui/app/features/user/api/types.ts`, `ui/app/shared/i18n/locales/id.ts`) (Modify)**: Add `userKeys.vapidKey()` in `keys.ts`, `useVapidPublicKey` in `queries.ts`, reuse `useRegisterDeviceToken`/`useDeleteDeviceToken` in `actions.ts`, persist `DeviceTokenResponse.id` in `localStorage` keyed by subscription endpoint for `DELETE /api/me/push/devices/:id` on unsubscribe, and add user-tap Web Push toggle in `DeviceNotificationCard` (updating `notifications.nativeOnlyHint` in `id.ts` when `!isTauri()`).
*   **Phase 3 Checkpoint**: `mise run ent && mise run api && mise run qc:api && mise run qc:ui`

### Verification Plan

*   **Code Generation**: `mise run ent` and `mise run api` (`git diff --exit-code` on generated files).
*   **Backend QC**: `mise run qc:api` (`gofmt`, `go vet`, lint, `govulncheck`, `go test -race ./...`).
*   **Frontend QC**: `mise run qc:ui` (Biome check, `react-router typegen && tsc`, `bun test`, `vite build`).
*   **Manual Mobile Smoke Test**: Verify iOS Safari Share -> Add to Home Screen, Android Chrome install prompt, offline Event/Tugas cold-start read, and Web Push delivery on Android Chrome + iOS 16.4+ installed PWA.

--------------------------------------------------------------------------------

*Drafted with EGM*
