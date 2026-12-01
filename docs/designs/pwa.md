# Domus PWA, Install Prompt, and Multi-Channel Push Notifications

*   **Author:** Anthonius Munthi
*   **Status:** Superseded
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

This document is a superseded historical record. All Progressive Web App (PWA), Service Worker (`ui/public/sw.js`), Web App Manifest (`ui/public/manifest.webmanifest`), install prompt (`ui/app/shared/pwa/*`, `PwaDeviceCard.tsx`, `PwaInstallBanner`, `IosInstallDialog`), and VAPID Web Push (`user_push_subscriptions`, `/api/auth/push/vapid-public-key`, `/api/me/push/subscribe`, `/api/me/push/unsubscribe`, `user.push.vapid_*`) artifacts have been removed from `/home/toni/code/domus` and replaced by the Tauri v2 Native Client and Native Push (FCM/APNs) architecture in [tauri.md](./tauri.md).

The non-PWA multi-channel notification architecture originally defined alongside this spec (composite push/Telegram/WhatsApp dispatch, instant triggers, scheduled reminders, quiet hours, deduplication logs, and the test endpoint) remains active and implemented in the codebase.

## The Problem

Domus originally attempted to deliver installable mobile/desktop experiences and push reminders through a browser PWA layer (Service Worker + Web App Manifest + VAPID Web Push). In production usage across multi-tenant parishes and iOS Safari, Service Worker caching introduced multi-tenant cache drift, interrupted Server-Sent Events (SSE) streams, and suffered from fragile iOS Web Push enrollment. Those client delivery concerns are now solved by Tauri v2 ([tauri.md](./tauri.md)), while the server-side multi-channel notification pipeline remains required.

## Goals

*   Preserve an accurate historical record of the retired PWA and VAPID Web Push artifacts and why they were removed.
*   Document the retained multi-channel notification contracts (`CompositeNotification`, `NotifyUser`/`NotifyUsers`, instant triggers, `ReminderScheduler`, Quiet Hours, `user_notification_logs`, and `POST /api/me/push/test`) that remain active in production.

## Non-Goals

*   Re-introducing Service Workers (`sw.js`), Web App Manifests (`manifest.webmanifest`), PWA install banners, or VAPID Web Push subscriptions.
*   Specifying native Tauri v2 client packaging, FCM/APNs device tokens, or updater flows (owned by [tauri.md](./tauri.md)).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Retained Multi-Channel Instant Notification Dispatch

*   **Given**: A user has one or more notification channels enabled (`users.notify_push`, `users.notify_telegram`, `users.notify_whatsapp`).
*   **When**: A liturgy assignment/substitution event (`liturgi_assigned`, `liturgi_substitute_proposed`, `liturgi_substitute_approved`) or organization event (`event_created`, `event_updated`, `event_cancelled`) occurs.
*   **Then**: `CompositeNotification` dispatches the `NotificationPayload` across active channels (native FCM/APNs push via `internal/platform/pushx`, `TelegramNotification`, and `GowaNotification`) with target links `/liturgi/:eventId` or `/event/:eventId`.

### CUJ 2: Scheduled Reminders with Quiet Hours and Idempotent Deduplication

*   **Given**: Upcoming parish events or liturgy schedules fall within the `h-24h` or `h-1h` reminder windows.
*   **When**: `eventFeature.StartReminderScheduler` or `liturgiFeature.StartReminderScheduler` executes in `cmd/domus/serve.go`.
*   **Then**: Reminders respect Quiet Hours (`22:00-06:00` in `users.timezone`, fallback `"Asia/Makassar"`) and record deliveries in `user_notification_logs` keyed uniquely by `(user_id, kind, ref_id, window)` to guarantee idempotency across scheduler ticks.

### CUJ 3: User-Initiated Test Notification

*   **Given**: An authenticated user clicks test notification in `/me` (`DeviceNotificationCard.tsx`).
*   **When**: The client calls `POST /api/me/push/test`.
*   **Then**: `TestPushNotification` in `internal/user/handler/push.go` dispatches a test message across the caller's enabled channels and returns `204 No Content`.

## Technical Plan (Architecture)

### Retired and Removed Artifacts (Superseded by [tauri.md](./tauri.md))

*   **PWA Assets and SPA Hooks:** `ui/public/sw.js`, `ui/public/manifest.webmanifest`, and `/sw.js` / `/manifest.webmanifest` no-cache special cases in `mountSPA` (`internal/app/fiber.go`) have been removed.
*   **PWA UI Components:** `ui/app/shared/pwa/*`, `PwaInstallBanner`, `IosInstallDialog`, and `PwaDeviceCard.tsx` have been removed and replaced by `DeviceNotificationCard.tsx` and `ServerUrlSwitcher.tsx`.
*   **VAPID Web Push:** `user_push_subscriptions`, VAPID auto-bootstrap settings (`user.push.vapid_*`), `/api/auth/push/vapid-public-key`, `/api/me/push/subscribe`, and `/api/me/push/unsubscribe` have been removed and replaced by native FCM/APNs (`user_device_tokens` and `/api/me/push/devices`).

### Retained Multi-Channel Notification Contracts

*   **Composite Dispatcher (`internal/user/service/notification.go`):** `CompositeNotification` dispatches across `push` (now Native FCM/APNs via `internal/platform/pushx`), `telegram` (`TelegramNotification`), and `whatsapp` (`GowaNotification`), respecting `users.notify_push`, `users.notify_telegram`, and `users.notify_whatsapp`.
*   **Cross-Feature Facade (`internal/user/user.go`):** `NotifyUser` and `NotifyUsers` accept `NotificationPayload` (`UserID`, `ParokiID`, `Kind`, `RefID`, `Window`, `Title`, `Body`, `URL`).
*   **Instant Triggers:**
    *   `liturgi`: `liturgi_assigned`, `liturgi_substitute_proposed`, `liturgi_substitute_approved` -> `/liturgi/:eventId` (`internal/liturgi/service/notification.go`).
    *   `event`: `event_created` (org events only), `event_updated`, `event_cancelled` -> `/event/:eventId` (`internal/event/`).
*   **Scheduled Reminders and Quiet Hours:** `eventFeature.StartReminderScheduler` and `liturgiFeature.StartReminderScheduler` wired in `cmd/domus/serve.go` run `h-24h` and `h-1h` windows with Quiet Hours (`22:00-06:00` in `users.timezone`, fallback `"Asia/Makassar"`) and idempotent deduplication in `user_notification_logs` (`ent/schema/user_notification_log.go`, unique `(user_id, kind, ref_id, window)`, 7-day retention via `CleanupExpiredNotificationLogs`).
*   **Test Endpoint:** `POST /api/me/push/test` (`internal/user/handler/push.go`, `TestPushNotification`) returns `204 No Content`.

### Historical Acceptance Criteria Status

*   **AC-1 (Removed -- Superseded by `tauri.md`):** `/manifest.webmanifest`, `/sw.js`, and `mountSPA` no-cache special cases were removed from `ui/public/` and `internal/app/fiber.go`.
*   **AC-2 (Removed -- Superseded by `tauri.md`):** `PwaInstallBanner`, `IosInstallDialog`, and `PwaDeviceCard` were removed and replaced by `DeviceNotificationCard.tsx` and `ServerUrlSwitcher.tsx`.
*   **AC-3 (Removed -- Superseded by `tauri.md`):** VAPID auto-bootstrap (`user.push.vapid_*`), `user_push_subscriptions`, and `/api/me/push/{subscribe,unsubscribe}` were removed and replaced by FCM/APNs (`user_device_tokens`, `/api/me/push/devices`).
*   **AC-4 (Retained and Implemented):** Multi-channel instant triggers, `ReminderScheduler` (`eventFeature.StartReminderScheduler` & `liturgiFeature.StartReminderScheduler` in `cmd/domus/serve.go`), `CompositeNotification` (`internal/user/service/notification.go`), Quiet Hours (`22:00-06:00`), and `user_notification_logs` deduplication are live.
*   **AC-5 (Removed -- Superseded by `tauri.md`):** PWA install UI components removed; mobile touch target standards (`>= 44px`) continue in `DeviceNotificationCard.tsx`.

## Alternatives Considered

### Alternative A: Retaining Browser PWA + VAPID Web Push Alongside Tauri v2

*   **Pros**: Allows browser-only mobile users to receive push notifications without installing the native app.
*   **Cons**: Doubles push delivery maintenance (VAPID keys + `user_push_subscriptions` + FCM/APNs), keeps Service Worker cache-invalidation hazards in multi-tenant sessions, and still fails on non-installed iOS Safari browsers.
*   **Reason for Rejection**: Rejected by author: retiring PWA and VAPID completely simplifies the transport layer to native FCM/APNs in Tauri v2 while Telegram and WhatsApp remain universal fallback channels for browser users.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: Removing `user_push_subscriptions` and `user.push.vapid_*` eliminates browser push endpoint secret storage. Notification dispatch respects per-user channel opt-in flags (`notify_push`, `notify_telegram`, `notify_whatsapp`).
*   **Performance & Latency**: `user_notification_logs` maintains a 7-day retention window via `CleanupExpiredNotificationLogs` to prevent unbounded table growth while guaranteeing idempotent reminder delivery.
*   **Rollout & Rollback**: Superseded. Rollback to PWA is not supported; all native push and client distribution changes are managed under [tauri.md](./tauri.md).

--------------------------------------------------------------------------------

### Additional Resources

*   [Domus EGM Overview](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Tauri v2 Native Client](./tauri.md)
*   [Global Conventions](./conventions.md)
*   [User Feature](./user.md)
*   [Event Feature](./event.md)
*   [Liturgi Feature](./liturgi.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `internal/user/service/notification.go` and `internal/user/user.go` (Implemented)

*   **Type / Scope**: Go Retained Multi-Channel Notification Dispatcher and Facade
*   **Proposed Changes**: Provides `CompositeNotification` (Native Push via `pushx`, `TelegramNotification`, `GowaNotification`) and cross-feature `NotifyUser` / `NotifyUsers` facade accepting `NotificationPayload`.

#### 2. `internal/user/handler/push.go` (Implemented)

*   **Type / Scope**: Go User Notification Handler
*   **Proposed Changes**: Retains `POST /api/me/push/test` (`TestPushNotification` returning `204 No Content`) while replacing VAPID subscribe/unsubscribe endpoints with native device token endpoints.

#### 3. `ent/schema/user_notification_log.go` and `cmd/domus/serve.go` (Implemented)

*   **Type / Scope**: Go Ent Schema and Reminder Schedulers
*   **Proposed Changes**: Stores `(user_id, kind, ref_id, window)` deduplication logs with 7-day cleanup (`CleanupExpiredNotificationLogs`) and wires `eventFeature.StartReminderScheduler` and `liturgiFeature.StartReminderScheduler` with `h-24h` / `h-1h` windows and `22:00-06:00` Quiet Hours.

#### 4. `internal/liturgi/service/notification.go` and `internal/event/` (Implemented)

*   **Type / Scope**: Go Feature Instant Notification Triggers
*   **Proposed Changes**: Emits instant notifications for `liturgi_assigned`, `liturgi_substitute_proposed`, `liturgi_substitute_approved`, `event_created` (org events only), `event_updated`, and `event_cancelled`.

### Verification Plan

*   **Compilation/Build**: `go build ./...`.
*   **Unit Tests**: `go test ./internal/user/... ./internal/event/... ./internal/liturgi/...`.
*   **E2E/Integration**: Verify `CompositeNotification` channel filtering, Quiet Hours (`22:00-06:00`), `user_notification_logs` deduplication, and `POST /api/me/push/test` returning `204 No Content`, and confirm zero references to `sw.js`, `manifest.webmanifest`, or `user_push_subscriptions`.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
