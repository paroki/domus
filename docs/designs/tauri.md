# Domus Tauri v2 Native Client and Native Push Notifications

*   **Author:** Anthonius Munthi
*   **Status:** In Review
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

This document specifies the Tauri v2 thin-client wrapper (`ui/src-tauri/`) that packages the existing React Router v8 SPA (`ui/build/client`, `ssr: false`) for Desktop (Linux, macOS, Windows), Android, and iOS. The native client connects to remote or self-hosted Go Fiber v3 servers via a configurable Server URL, Bearer authentication stored in OS secure storage, OAuth deep links (`domus://auth/callback`), and Native Push Notifications (FCM HTTP v1 and APNs HTTP/2). This architecture supersedes the retired browser PWA and VAPID Web Push layer documented in [pwa.md](./pwa.md).

This specification is split into two parts inside the Technical Plan: Part 1 documents the implemented state (Tauri shell, configurable Server URL, Bearer auth, CORS, backend FCM/APNs push delivery, and PWA retirement), and Part 2 specifies the remaining planned work (signed self-updater, `minClientVersion` force-update gate, client-side push plugin wiring, and CI release pipeline).

## The Problem

The Tauri v2 shell, OS keyring Bearer authentication, configurable Server URL switcher, and backend FCM/APNs push delivery are implemented, but two native client capabilities remain incomplete:

1.  **Desktop/Mobile Self-Update and Force Update:** There is no `tauri-plugin-updater` or `tauri-plugin-process` wiring, no `minClientVersion` field in `GET /api/health`, no update card on `/me`, and no GitHub Actions signing and release pipeline.
2.  **Client-Side Push Registration and Deep-Link Tap Handling:** `ui/src-tauri/Cargo.toml` and `ui/src-tauri/src/lib.rs` do not yet wire `tauri-plugin-notification` or mobile FCM/APNs push plugins, so mobile clients do not automatically register device tokens or route notification taps to React Router screens.

## Goals

*   Maintain the implemented Tauri v2 thin-client shell (`ui/src-tauri/`), configurable Server URL probing, OS secure storage Bearer auth, OAuth deep link (`domus://auth/callback`), and backend FCM/APNs delivery (`internal/platform/pushx`, `user_device_tokens`).
*   Enable cryptographically signed Desktop auto-updates (`Ed25519`, `latest.json` on GitHub Releases) with a soft-update toast and a `minClientVersion` force-update dialog.
*   Wire mobile FCM/APNs token registration on authenticated startup/login and notification-click deep-link navigation to React Router.
*   Add a GitHub Actions workflow (`tauri-apps/tauri-action`) producing signed Desktop, Android, and iOS artifacts and `latest.json`.

## Non-Goals

*   Bundling the Go binary or ParadeDB as a local sidecar.
*   Implementing offline-first mutation sync.
*   Supporting browser Web Push (VAPID).
*   Self-updating iOS binaries outside the App Store (violates Apple Guideline 2.5.2).
*   Operating a custom update server beyond static GitHub Releases `latest.json`.

## Open Questions

*   **Question 1**: Which Tauri v2 mobile push plugin crate will be standardized in `ui/src-tauri/Cargo.toml` for unified Android FCM and iOS APNs token acquisition and tap callbacks?
*   **Question 2**: Should `minClientVersion` returned by `GET /api/health` be configured via an environment variable (e.g., `APP_MIN_CLIENT_VERSION`) or a compile-time constant in `internal/app/fiber.go`?

## Critical User Journeys (CUJs)

### CUJ 1: Native Login and Configurable Self-Hosted Server URL

*   **Given**: A user opens the Tauri v2 app on Desktop, Android, or iOS and optionally enters a self-hosted parish server URL in `ServerUrlSwitcher.tsx`.
*   **When**: The client probes `GET <url>/api/health` via `validateAndProbeServerUrl`, then authenticates via OTP (`POST /api/auth/otp/verify` with `X-Client-Mode: native`) or OAuth deep link (`domus://auth/callback?code=...` -> `POST /api/auth/exchange`).
*   **Then**: The Bearer session token is persisted in OS secure storage (`authStorage.ts`), attached automatically to API requests via `ui/app/shared/api/client.ts`, and Web SPA cookie authentication remains unaffected.

### CUJ 2: Mobile Push Token Registration and Notification Tap Deep Link (Planned)

*   **Given**: An authenticated user launches the Tauri v2 app on Android or iOS.
*   **When**: The app requests OS notification permission, obtains the FCM/APNs token, registers it via `POST /api/me/push/devices`, and the user later taps a received liturgy or event push notification.
*   **Then**: The backend stores the token in `user_device_tokens`, delivers notifications via `internal/platform/pushx`, auto-prunes expired tokens on FCM/APNs errors, and the client tap listener navigates React Router directly to `payload.url`.

### CUJ 3: Signed Desktop Self-Update and Force-Update Gate (Planned)

*   **Given**: A newer signed release is published to GitHub Releases (`latest.json`) or the backend advertises a higher `minClientVersion` in `GET /api/health`.
*   **When**: The background updater check runs (throttled to max 1x per 6 hours, failing silently offline) or the user triggers a manual check on `/me`.
*   **Then**: Desktop clients verify the Ed25519 signature via `tauri-plugin-updater` and prompt via a soft-update toast (or a blocking force-update dialog when below `minClientVersion`); iOS clients below `minClientVersion` are directed to the App Store or TestFlight via `tauri-plugin-opener`.

## Technical Plan (Architecture)

### Part 1 -- Implemented State

#### Data Model and State

*   **`user_device_tokens`** (`ent/schema/user_device_token.go`, `IDMixin` + `AuditMixin`, hard-delete child row):
    *   Fields: `user_id` (`uuid.UUID`, edge -> `users.id`), `session_id` (`*uuid.UUID`, edge -> `user_sessions.id`), `platform` (`enum`: `"android"` | `"ios"`), `token` (`string`, unique), `device_name` (`string`, optional), `last_used_at` (`*time.Time`, UTC).
    *   Indexes: `(token)` unique, `(user_id)`, `(session_id)`.
*   **Removed PWA Schema:** `user_push_subscriptions` and all VAPID `user.push.vapid_*` settings have been removed.

#### HTTP Endpoints (`internal/user/handler/push.go`, `internal/user/handler/auth.go`)

*   `POST /api/auth/otp/verify` (`200`) -- when `X-Client-Mode: native` is sent, returns session bearer `token` in JSON body instead of relying solely on `Set-Cookie`.
*   `POST /api/auth/exchange` (`200`, `ExchangeAuthCode`) -- exchanges one-time OAuth code from `domus://auth/callback?code=...` for a Bearer session token.
*   `POST /api/me/push/devices` (`200`) -- idempotent upsert `{ platform: "android" | "ios", token, deviceName }`.
*   `DELETE /api/me/push/devices/:id` (`204`) -- deletes caller's device token.
*   `POST /api/me/push/test` (`204 No Content`, `TestPushNotification`) -- triggers a test notification across caller's active channels.
*   `GET /api/me` / `PATCH /api/me` (`200`) -- exposes `notifyPush`, `notifyWhatsapp`, `notifyTelegram`, and `pushDeviceCount` (replacing `pushSubscriptionCount`).

#### Runtime Settings (`internal/user/user.go`, `internal/platform/pushx/pushx.go`)

*   FCM: `user.push.fcm_project_id`, `user.push.fcm_service_account_json` (`Secret: true`).
*   APNs: `user.push.apns_team_id`, `user.push.apns_key_id`, `user.push.apns_bundle_id`, `user.push.apns_private_key` (`Secret: true`), `user.push.apns_sandbox` (`bool`).

#### Implemented Client Modules (`ui/`)

*   **Tauri Shell:** `ui/src-tauri/src/lib.rs`, `ui/src-tauri/tauri.conf.json` (`frontendDist: "../build/client"`, `devUrl: "http://localhost:5173"`), `ui/app/shared/platform/runtime.ts` (`isTauri()`, `getPlatform()`).
*   **Configurable Server URL:** `ui/app/shared/api/serverUrl.ts` (`resolveApiUrl`, `validateAndProbeServerUrl` probing `GET <url>/api/health`), `ui/app/shared/api/client.ts`, `ui/app/features/user/components/ServerUrlSwitcher.tsx`.
*   **Auth Storage and Deep Link:** `ui/app/shared/platform/authStorage.ts` (OS secure storage), `ui/app/root.tsx` (deep-link callback handler).
*   **UI:** `ui/app/features/user/components/DeviceNotificationCard.tsx` (replaces removed `PwaDeviceCard.tsx`), `ui/app/features/user/api/actions.ts` (device token mutation helpers).

#### Implemented Behavior, Invariants, and Side Effects

*   **CORS (`internal/app/fiber.go`):** Allows Tauri WebView origins (`tauri://localhost`, `http://tauri.localhost`, `https://tauri.localhost`) plus `APP_CORS_ORIGINS`, and headers `Authorization`, `Content-Type`, `X-Paroki-Id`, `X-Keuskupan-Id`, `X-Client-Mode`.
*   **Auto-Prune:** `internal/platform/pushx` returns expired/unregistered errors on FCM `UNREGISTERED`/`INVALID_ARGUMENT` and APNs `410`/`400 BadDeviceToken`; `internal/user` hard-deletes stale `user_device_tokens`.
*   **Logout Cleanup:** `POST /api/auth/logout`, `DELETE /api/me/sessions/:id`, and disabling a user delete associated `user_device_tokens`.
*   **PWA Retirement:** `ui/public/sw.js`, `ui/public/manifest.webmanifest`, `ui/app/shared/pwa/*`, `PwaInstallBanner`, `IosInstallDialog`, `PwaDeviceCard`, and `/sw.js` / `/manifest.webmanifest` handling in `mountSPA` are completely removed.

### Part 2 -- Remaining Planned Work

1.  **Updater (`ui/src-tauri/` + `ui/app/shared/platform/updater.ts`):**
    *   Add `tauri-plugin-updater` and `tauri-plugin-process` to `ui/src-tauri/Cargo.toml` and `ui/src-tauri/src/lib.rs`.
    *   Set `bundle.createUpdaterArtifacts: true` and static `plugins.updater.pubkey` in `ui/src-tauri/tauri.conf.json`.
    *   Extend `healthStatus` in `internal/app/fiber.go` to return optional `minClientVersion` (configured via env/constant).
    *   Throttle background update checks to max 1x per 6 hours (silent fail offline); add manual check and prerelease channel toggle on `/me`.
2.  **Client Push (`ui/src-tauri/` + `ui/app/root.tsx`):**
    *   Add `tauri-plugin-notification` (Desktop local alerts) and a Tauri v2 mobile push plugin (Android FCM + iOS APNs).
    *   On authenticated Tauri mobile boot, request OS permission, obtain the device token, call `POST /api/me/push/devices`, and bind a tap listener to navigate React Router to `payload.url`.
3.  **Release CI (`.github/workflows/release.yml`):**
    *   Run `tauri-apps/tauri-action` with `TAURI_SIGNING_PRIVATE_KEY` and `TAURI_SIGNING_PRIVATE_KEY_PASSWORD` secrets to publish signed Desktop, Android, and iOS bundles alongside `latest.json`.

### Acceptance Criteria Status

*   **AC-1 (Done -- Tauri v2 Multi-Platform Shell):** `ui/src-tauri/` wraps `ui/build/client` without breaking `go:embed` (`ui/embed.go`).
*   **AC-2 (Done -- Configurable Server URL):** `ui/app/shared/api/serverUrl.ts`, `ServerUrlSwitcher.tsx`, and `client.ts` support default and self-hosted server URLs verified via `GET /api/health`.
*   **AC-3 (Done -- Bearer Auth, Secure Storage, Deep Link, and CORS):** OTP `X-Client-Mode: native`, `POST /api/auth/exchange`, `domus://auth/callback`, `authStorage.ts`, and Fiber CORS are live while Web SPA cookies remain intact.
*   **AC-4 (Backend Done, Client Pending -- Native Push FCM & APNs):** Backend (`pushx`, `user_device_tokens`, `/api/me/push/devices`, `/api/me/push/test` `204`, FCM/APNs settings) is implemented; client-side `tauri-plugin-notification` / mobile push token listener and notification-click deep link remain to be wired.
*   **AC-5 (Done -- PWA Retirement):** All PWA files, VAPID endpoints, `user_push_subscriptions`, and `PwaDeviceCard` are removed and replaced by `DeviceNotificationCard.tsx`.
*   **AC-6 (Pending -- Self-Update and Version Check):** `tauri-plugin-updater`, `tauri-plugin-process`, `updater.ts`, `/me` update card, `GET /api/health` `minClientVersion`, and CI `tauri-apps/tauri-action` workflow remain to be implemented.

## Alternatives Considered

### Alternative A: Custom Update Server Instead of Static GitHub Releases `latest.json`

*   **Pros**: Allows dynamic rollout percentages and server-side release channel rules.
*   **Cons**: Adds backend infrastructure and operational overhead for every self-hosted parish deployment.
*   **Reason for Rejection**: Rejected by author: Domus is self-hostable per parish and already distributes binaries via GitHub Releases; static `latest.json` has zero ops cost and native `tauri-plugin-updater` support.

### Alternative B: Polling In-App Alerts Instead of Native Push Plugins

*   **Pros**: Avoids FCM/APNs credential setup and native mobile push plugin dependencies.
*   **Cons**: Android Doze mode and iOS background execution limits terminate polling timers, causing missed `h-1h` liturgy and event reminders.
*   **Reason for Rejection**: Rejected by author: native FCM and APNs delivery is required for timely mobile reminders when the app is backgrounded or closed.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   *Compromised Release Artifact*: Mitigated by mandatory Ed25519 signature verification in `tauri-plugin-updater` with the public key pinned in `tauri.conf.json` and the signing private key restricted to GitHub Actions Secrets (`TAURI_SIGNING_PRIVATE_KEY`, `TAURI_SIGNING_PRIVATE_KEY_PASSWORD`).
    *   *Credential Storage*: Native Bearer tokens are stored in OS secure storage (`authStorage.ts`); FCM service account JSON and APNs private key are stored as encrypted `Secret: true` runtime settings.
*   **Performance & Latency**:
    *   Background updater checks are throttled to at most once every 6 hours and fail silently offline to avoid startup latency or battery drain.
*   **Rollout & Rollback**:
    *   *Breaking API Change for Old Clients*: Mitigated by `minClientVersion` in `GET /api/health` triggering a blocking force-update dialog before API mutations occur.
    *   *Mobile Store Policy Rejection (iOS)*: Mitigated by redirecting iOS clients to the App Store or TestFlight via `tauri-plugin-opener` instead of downloading binaries in-app.

--------------------------------------------------------------------------------

### Additional Resources

*   [Domus EGM Overview](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [API Response Standard](./api.md)
*   [PWA (Superseded)](./pwa.md)
*   [User Feature](./user.md)
*   [Event Feature](./event.md)
*   [Liturgi Feature](./liturgi.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/user_device_token.go`, `internal/platform/pushx/pushx.go`, `internal/user/handler/{push,auth}.go` (Implemented)

*   **Type / Scope**: Go Backend Native Auth and FCM/APNs Push
*   **Proposed Changes**: Implements `user_device_tokens` schema, FCM HTTP v1 and APNs HTTP/2 clients with auto-prune errors, `POST /api/auth/otp/verify` (`X-Client-Mode: native`), `POST /api/auth/exchange`, `/api/me/push/devices`, `/api/me/push/test` (`204`), and logout/disable token cleanup.

#### 2. `ui/app/shared/platform/{runtime,authStorage}.ts`, `ui/app/shared/api/serverUrl.ts`, `ui/app/features/user/components/{DeviceNotificationCard,ServerUrlSwitcher}.tsx` (Implemented)

*   **Type / Scope**: TypeScript Tauri Client Runtime and Auth/Server URL UI
*   **Proposed Changes**: Implements runtime detection (`isTauri`, `getPlatform`), OS secure storage Bearer auth, Server URL probing (`GET <url>/api/health`), and `/me` device notification and server switcher cards.

#### 3. `ui/src-tauri/Cargo.toml`, `ui/src-tauri/src/lib.rs`, and `ui/src-tauri/tauri.conf.json` (Modify)

*   **Type / Scope**: Rust Tauri v2 Native Shell Configuration
*   **Proposed Changes**: Add `tauri-plugin-updater`, `tauri-plugin-process`, `tauri-plugin-notification`, and the Tauri v2 mobile push plugin; configure `bundle.createUpdaterArtifacts: true` and static `plugins.updater.pubkey`.

#### 4. `internal/app/fiber.go` (Modify)

*   **Type / Scope**: Go Fiber Health Endpoint
*   **Proposed Changes**: Extend `healthStatus` (`GET /api/health`) to include optional `minClientVersion` for client force-update enforcement while keeping existing Tauri CORS origins and headers intact.

#### 5. `ui/app/shared/platform/updater.ts` (Create)

*   **Type / Scope**: TypeScript Auto-Update and Version Gate Service
*   **Proposed Changes**: Implement 6-hour throttled background update check (silent fail offline), `minClientVersion` comparison, soft-update toast trigger, blocking force-update dialog (with `tauri-plugin-opener` redirect on iOS), and manual check + prerelease toggle support for `/me`.

#### 6. `ui/app/root.tsx` and `/me` Update Card Component (Modify)

*   **Type / Scope**: TypeScript Root App Lifecycle and Profile UI
*   **Proposed Changes**: Register mobile push permission/token listener on authenticated Tauri boot (`POST /api/me/push/devices`), route notification click `payload.url` into React Router, and render the `/me` update card.

#### 7. `.github/workflows/release.yml` (Create)

*   **Type / Scope**: GitHub Actions Release Pipeline
*   **Proposed Changes**: Configure `tauri-apps/tauri-action` with `TAURI_SIGNING_PRIVATE_KEY` and `TAURI_SIGNING_PRIVATE_KEY_PASSWORD` secrets to build, sign, and publish Desktop, Android, and iOS bundles plus `latest.json`.

### Verification Plan

*   **Compilation/Build**: `go build ./...`, `cd ui && bun run typecheck && bun run build`, and `cd ui/src-tauri && cargo build`.
*   **Unit Tests**: `go test ./internal/platform/pushx/... ./internal/user/... ./internal/app/...`, `cd ui && bun run test`, and `cd ui/src-tauri && cargo test`.
*   **E2E/Integration**: Verify native OTP/OAuth Bearer auth, Server URL health probe, FCM/APNs device registration and auto-prune, notification tap deep-link routing, Ed25519 signature verification against test `latest.json`, and `minClientVersion` force-update gating.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
