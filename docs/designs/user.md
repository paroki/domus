# User (`user`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The User (`user`) feature manages passwordless multi-channel authentication (Email, WhatsApp via GOWA [Go-WhatsApp-Web-Multidevice], and Telegram OTP; Google/GitHub OAuth2; Personal Access Tokens [PAT]; and Tauri native Bearer exchange), 3-step `/onboarding`, KTP (National ID) / KK (Family Card) self-service identity verification, multi-device sessions with Keuskupan (diocese) + Paroki (parish) tenant context (`X-Keuskupan-Id`, `X-Paroki-Id`), Native Push device token management (FCM/APNs), multi-channel notification dispatch (`CompositeNotification`), and the scoped `/users` directory.

## The Problem

Parish members and administrators access Domus across web browsers, Tauri mobile/desktop apps, WhatsApp, and Telegram, often participating in multiple parishes or dioceses. Traditional password-based auth increases support burden, while open self-registration leaks internal parish workspaces. The `user` feature provides invite-only passwordless authentication, dual-level tenant session resolution, multi-channel notification delivery, and a scoped user directory while keeping `user:super-admin` strictly least-privilege.

## Goals

*   Support idempotent `USER_SUPER_ADMIN_EMAIL` bootstrap, `ValidateStartupEnv` startup validation (`internal/app`), and invite-only registration (`404 USER_NOT_FOUND` without a valid `inviteCode`).
*   Provide multi-channel OTP (`email`, `whatsapp`, `telegram`), OAuth2 (`google`, `github`), Tauri native Bearer exchange (`POST /api/auth/exchange`), and Personal Access Tokens (PAT).
*   Implement 3-step `/onboarding` with personal IANA `timezone` validation, WhatsApp OTP linking, Telegram `/start <token>` + QR linking, and AI Vision KTP/KK self-service identity verification (`/me/verify`).
*   Manage multi-device sessions with Keuskupan/Paroki context switching (`PATCH /api/me/session`), Native Push device tokens (FCM/APNs), `CompositeNotification` dispatch, last-account/last-super-admin guards, and disabled-user session revocation (`403 USER_DISABLED`).
*   Expose the `/users` directory scoped across `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, `umat:admin`, `liturgi:admin`, and `org:admin`, alongside MCP tools `user_get_me` and `user_list_paroki_members`.

## Non-Goals

*   Password-based authentication, SMS OTP, and WebAuthn/Passkey.
*   Open public self-registration without `inviteCode`.
*   Storing third-party OAuth access or refresh tokens.
*   Web Push VAPID (superseded by Native Push FCM/APNs in [tauri.md](tauri.md)).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Invite-Only Passwordless Login and Native Exchange

*   **Given**: A registered user (or an invited new user holding a valid `inviteCode` from `org` or `tenant` invitations) authenticating on web or Tauri native client.
*   **When**: The user requests and verifies a 6-digit OTP (`email`, `whatsapp`, or `telegram`), completes Google/GitHub OAuth2, or exchanges a one-time OAuth code via `POST /api/auth/exchange`.
*   **Then**: Unknown identities without a valid `inviteCode` fail with `404 USER_NOT_FOUND`; OTPs enforce 5m TTL, max 5 attempts, and 60s resend cooldown (`429 AUTH_OTP_RATE_LIMITED`); sessions use 32-byte `crypto/rand` SHA-256 hashed tokens; web clients receive an `HttpOnly`, `SameSite=Lax` cookie (`domus_session`, 720h TTL); `X-Client-Mode: native` returns the Bearer token in the response body; and native OAuth (`domus_oauth_client` cookie set on `/api/auth/:provider`) redirects to `domus://auth/callback` with a one-time code for `POST /api/auth/exchange`.

### CUJ 2: 3-Step Onboarding, Channel Linking, and KTP/KK Verification

*   **Given**: An authenticated user with `onboarded = false` or an unverified parish profile.
*   **When**: The user completes `/onboarding` (setting `gender`, `birthDate`, IANA `timezone`), links WhatsApp OTP or Telegram `/start <token>`, and submits KTP (National ID) / Kartu Pelajar (Student ID) / KK (Family Card) images via `POST /api/me/verify/extract` and `POST /api/me/verify/confirm`.
*   **Then**: Invalid IANA timezones (including empty/`"Local"`), ages outside 13–120, `onboarded: true` without `gender`/`birthDate`, unsupported MIME types (only `image/jpeg`, `image/png`, `image/webp`), or uploads `> 2 MB` return `422 VALIDATION_ERROR`; extraction enforces 10 requests/hour per user (`429 VERIFY_RATE_LIMITED`); at most 1 active WhatsApp and 1 active Telegram account are linked per user; and confirmation encrypts images (AES-256-GCM), delegates encrypted document storage and census sync to `umat.VerifyAndSyncCensus`, and sets `users.verified = true`.

### CUJ 3: Multi-Device Sessions, Tenant Switching, and Push Notifications

*   **Given**: An authenticated user active across multiple devices and tenants.
*   **When**: The user switches `activeKeuskupanId`/`activeParokiId` via `PATCH /api/me/session`, registers/removes FCM/APNs device tokens via `/api/me/push/devices`, or triggers `POST /api/me/push/test`.
*   **Then**: `AuthenticateMiddleware` resolves tenant context from `X-Keuskupan-Id`/`X-Paroki-Id` headers with fallback to session and user defaults; `CompositeNotification` dispatches best-effort across Native Push, Telegram, and WhatsApp; and logout or disabling the user immediately revokes sessions and `user_device_tokens`.

### CUJ 4: Scoped `/users` Administration and MCP Access

*   **Given**: Administrators holding `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, `umat:admin`, `liturgi:admin`, or `org:admin`, or an AI agent calling `user_get_me` / `user_list_paroki_members`.
*   **When**: Admins manage users/members via `/users` and `/api/users/*`, disable an account, or agents query MCP tools.
*   **Then**: `user:super-admin` has global user management without implicit bypass into parish/org data; removing the last account or last super-admin returns `409 USER_LAST_ACCOUNT_REQUIRED` / `409 USER_LAST_SUPER_ADMIN_REQUIRED`; disabling a user blocks Web/bot access with `403 USER_DISABLED` while preserving memberships; and `user_get_me` returns `MCPUserMe` without `linkedProviders`.

## Technical Plan (Architecture)

### Data Model and State

*   **`users`** (`ent/schema/user.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields: `email` (`string`, unique lowercase), `name` (`string`), `phone` (`*string`, E.164), `gender` (`*enum`: `pria` | `wanita`), `birth_date` (`*string`, `YYYY-MM-DD`), `timezone` (`string`, IANA, default `"Asia/Makassar"`), `avatar_url` (`*string`), `status` (`enum`: `active` | `disabled`, default `active`), `onboarded` (`bool`, default `false`), `verified` (`bool`, default `false`), `verified_at` (`*time.Time`), `cantus_admin` (`bool`, default `false`; intentional schema exception to the Casbin `RegisterPermissions` pattern), `notify_push` (`bool`, default `true`), `notify_whatsapp` (`bool`, default `true`), `notify_telegram` (`bool`, default `true`), `default_keuskupan_id` (`*uuid.UUID`), `default_paroki_id` (`*uuid.UUID`), `last_login_at` (`*time.Time`).
    *   Edges: `accounts` -> `UserAccount`, `sessions` -> `UserSession`, `tokens` -> `UserToken`, `device_tokens` -> `UserDeviceToken`.
    *   Indexes: `(email)` unique, `(status)`.
*   **`user_accounts`** (`ent/schema/user_account.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `user_id`, `provider` (`email` | `google` | `github` | `whatsapp` | `telegram`), `subject`, `email`, `display_name`, `avatar_url`, `active_keuskupan_id` (`*uuid.UUID`), `active_paroki_id` (`*uuid.UUID`), `last_used_at`.
    *   Indexes: `(provider, subject)` unique, `(user_id, provider)`.
*   **`user_otps`** (`ent/schema/user_otp.go`, `IDMixin` + `AuditMixin`, ephemeral hard-delete):
    *   Fields: `channel` (default `"email"`), `target`, `code_hash` (SHA-256 hex), `attempts` (default `0`), `expires_at`.
    *   Indexes: `(channel, target)`, `(channel, code_hash)`, `(expires_at)`.
*   **`user_sessions`** (`ent/schema/user_session.go`, `IDMixin` + `AuditMixin`, ephemeral hard-delete):
    *   Fields: `user_id`, `token_hash` (unique SHA-256 hex), `user_agent`, `ip_address`, `active_keuskupan_id` (`*uuid.UUID`), `active_paroki_id` (`*uuid.UUID`), `last_active_at`, `expires_at`.
    *   Edge: `device_tokens` -> `UserDeviceToken`.
    *   Indexes: `(token_hash)` unique, `(user_id, expires_at)`.
*   **`user_tokens`** (`ent/schema/user_token.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `user_id` (`uuid.UUID`), `name` (`string`, max 100), `token_prefix` (`string`), `token_hash` (`string`, unique SHA-256 hex), `last_used_at` (`*time.Time`), `expires_at` (`*time.Time`).
    *   Edge: `user` -> `User`.
    *   Indexes: `(token_hash)` unique, `(user_id, created_at)`.
*   **`user_device_tokens`** (`ent/schema/user_device_token.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `user_id`, `session_id` (`*uuid.UUID`), `platform` (`enum`: `"android"` | `"ios"`), `token` (unique), `device_name`, `last_used_at`.
    *   Indexes: `(token)` unique, `(user_id)`, `(session_id)`.
*   **`user_notification_logs`** (`ent/schema/user_notification_log.go`, `IDMixin` + `AuditMixin`, ephemeral hard-delete):
    *   Fields: `user_id`, `paroki_id`, `kind`, `ref_id`, `window` (`"instant"` | `"h-24h"` | `"h-1h"`), `sent_at`.
    *   Indexes: `(user_id, kind, ref_id, window)` unique, `(sent_at)`.

### HTTP Endpoints (`internal/user/handler/`)

*   **Public & Auth (`/api/auth`, `/api/telegram/hooks`):**
    *   `GET /api/auth/providers` (`200`) — active OAuth providers and `otpChannels`.
    *   `GET /api/auth/roles` (`200`) — registered `authz.RoleDescriptor` catalog.
    *   `POST /api/auth/otp` (`200`) — request 6-digit OTP (`channel`, `target`/`email`, optional `inviteCode`).
    *   `POST /api/auth/otp/verify` (`200`) — verify OTP, create session; sets `domus_session` cookie or returns Bearer `token` in body when `X-Client-Mode: native`.
    *   `POST /api/auth/exchange` (`200`, `ExchangeAuthCode`) — atomically redeem one-time OAuth code from `domus://auth/callback` for Bearer session token.
    *   `GET /api/auth/:provider` (`302`) / `GET /api/auth/:provider/callback` (`302`) — Google/GitHub OAuth2 flow using `domus_oauth_*` state cookies.
    *   `POST /api/auth/logout` (`204`) — revoke current session, clear `domus_session` cookie, delete session `user_device_tokens`.
    *   `POST /api/telegram/hooks` (`200`) — constant-time `X-Telegram-Bot-Api-Secret-Token` webhook handling `/start <token>` and delegating non-`/start` messages.
*   **Self-Service (`/api/me`, `RequireAuth`):**
    *   `GET /api/me` (`200`) — profile (`timezone`, `verified`, `verifiedAt`, `notifyPush`, `notifyWhatsapp`, `notifyTelegram`, `pushDeviceCount`, `umatId`, `nomorInduk`), `onboarded`, `linkedProviders`, `activeKeuskupanId`, `defaultKeuskupanId`, `activeParokiId`, `defaultParokiId`, `roles`, `roleDetails`.
    *   `PATCH /api/me` (`200`) — update `name`, `phone`, `gender`, `birthDate`, `timezone`, `notifyPush`, `notifyWhatsapp`, `notifyTelegram`, `onboarded`.
    *   `POST /api/me/push/devices` (`200`) — idempotent upsert `{ platform, token, deviceName }`.
    *   `DELETE /api/me/push/devices/:id` (`204`) — remove caller's device token.
    *   `POST /api/me/push/test` (`204`) — trigger test notification across active channels.
    *   `GET /api/me/umat` (`200`) — verified parishioner/household profile and encrypted document metadata (`RequireTenant`).
    *   `POST /api/me/verify/extract` (`200`) — AI Vision KTP/Kartu Pelajar/KK extraction (`multipart/form-data`, max `2 MB`/file, `image/jpeg`/`image/png`/`image/webp`, 10 req/hr per user).
    *   `POST /api/me/verify/confirm` (`200`) — encrypt images (AES-256-GCM), delegate storage and census sync to `umat.VerifyAndSyncCensus`, mark `users.verified = true`.
    *   `PATCH /api/me/session` (`200`) — switch active tenant context (`SwitchSessionParokiRequest`: `activeKeuskupanId`, `activeParokiId`).
    *   `POST /api/me/sessions/search` (`200`) / `DELETE /api/me/sessions/:id` (`204`) — list/revoke device sessions.
    *   `POST /api/me/tokens/search` (`200`), `POST /api/me/tokens` (`201`), `DELETE /api/me/tokens/:id` (`204`) — Personal Access Token management.
    *   `POST /api/me/accounts/search` (`200`), `POST /api/me/accounts/otp` (`200`), `POST /api/me/accounts/verify` (`200`), `POST /api/me/accounts/telegram/token` (`200`), `DELETE /api/me/accounts/:id` (`204`) — linked channel management.
*   **Global User Management (`/api/users`, Casbin `user:users` by `user:super-admin`):**
    *   `POST /api/users/search` (`200`), `POST /api/users` (`201`), `GET /api/users/:id` (`200`), `PATCH /api/users/:id` (`200`, supports `status`, `isSuperAdmin`, `isCantusAdmin`), `DELETE /api/users/:id` (`204`).

### Go Facade, Settings, Casbin, and MCP (`internal/user/`)

*   **Go Facade (`internal/user/user.go`)**:
    *   Lifecycle & registration: `New`, `Bootstrap`, `Register`, `RegisterPermissions`, `RegisterSettings`, `RegisterMCP`.
    *   Auth & tenant context: `Principal`, `UserContext`, `FromContext`, `WithPrincipal`, `AuthenticateMiddleware`, `RequireAuth`, `RequireTenant`, `Require`, `PrincipalResolver`.
    *   Cross-feature injection & user resolution: `EnsureUser`, `GetUser`, `ResolveByChannel`, `SwitchChannelParoki`, `SwitchSessionParoki`, `CompleteTelegramLink`, `SetInviteJoiner`, `SetTelegramMessageHandler`, `SetIdentityExtractor`, `SetCensusVerifier`, `SetParokiTenantDirectory`.
    *   Notifications & channel clients: `TelegramClient`, `GowaClient`, `NotifyUser`, `NotifyUsers`, `ResolveUserTimezones`, `CleanupExpiredNotificationLogs`.
*   **Configuration (`USER_*` env prefix & `APP_GOWA_*`)**: User module configured via `internal/user/config.go` (`USER_SUPER_ADMIN_EMAIL`, `USER_SUPER_ADMIN_NAME`, `AUTH_GOOGLE_*`, `AUTH_GITHUB_*`), while GOWA WhatsApp client is configured solely via `APP_GOWA_*` env vars (`APP_GOWA_BASE_URL`, `APP_GOWA_BASIC_USER`, `APP_GOWA_BASIC_PASS`, `APP_GOWA_DEVICE_ID`, `APP_GOWA_BOT_NUMBER`, `APP_GOWA_WEBHOOK_SECRET`) in `internal/app/config.go` and injected via `user.WithGowaClient`, following [conventions.md](conventions.md).
*   **Casbin (`RegisterPermissions`)**: `user:super-admin` (`read`/`write` on `user:users`, domain `"*"`), `user:user` (base global role).
*   **Runtime Settings (`RegisterSettings`)**: Telegram and Native/Web Push keys: `user.telegram.bot_token` (secret), `user.push.fcm_project_id`, `user.push.fcm_service_account_json` (secret), `user.push.apns_team_id`, `user.push.apns_key_id`, `user.push.apns_bundle_id`, `user.push.apns_private_key` (secret), `user.push.apns_sandbox`, `user.push.vapid_public_key`, `user.push.vapid_private_key` (secret), `user.push.vapid_subject` (GOWA is env-only, not stored in runtime settings).
*   **MCP Tools (`internal/user/mcp.go`, `RegisterMCP`)**:
    *   `user_get_me` — returns `MCPUserMe` (`id`, `email`, `name`, `phone`, `gender`, `birthDate`, `timezone`, `activeKeuskupanId`, `activeParokiId`, `roles`; omits `linkedProviders`).
    *   `user_list_paroki_members` — authorized for `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, and `umat:admin`.

### UI Routes (`ui/app/routes.ts` & `ui/app/features/user/routes.ts`)

*   **Root Auth & Onboarding (`ui/app/routes.ts`, outside `AppShell`)**: `/login` (`LoginPage.tsx` — 2-step wizard: Step 1 `User Baru` with inline `inviteCode` vs `Sudah Punya Akun`, Step 2 WhatsApp-only OTP), `/onboarding` (`OnboardingPage.tsx`, wrapped in `RequireAuth`).
*   **Self-Service (`ui/app/features/user/routes.ts`)**: `/me`, `/me/verify`, `/me/tokens/new`, `/me/accounts/whatsapp`, `/me/accounts/telegram`.
*   **Scoped User Directory (`ui/app/features/user/routes.ts`)**: `/users` (scoped by `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, `umat:admin`, `liturgi:admin`, `org:admin`), `/users/new` (calls `POST /api/users`, `POST /api/tenant/tenants/:id/members`, or `POST /api/orgs/:id/members`), `/users/:id`, `/users/:id/keuskupan/new`, `/users/:id/paroki/new`, `/users/:id/org/new`.

### Behavior, Invariants, and Side Effects

*   **Invite-Only Registration**: Unknown identities without valid `inviteCode` fail with `404 USER_NOT_FOUND`. Reactivating a soft-deleted user resets `gender`, `birth_date`, `timezone = "Asia/Makassar"`, and `onboarded = false`.
*   **Tenant Context Resolution**: `AuthenticateMiddleware` reads `X-Keuskupan-Id` and `X-Paroki-Id` headers, falling back to `UserSession.active_*_id` and `User.default_*_id`.
*   **Token/OTP Security**: 32-byte session tokens, 6-digit OTPs (5m TTL, max 5 attempts, 60s resend cooldown), and Telegram deep-link tokens use `crypto/rand`, SHA-256 hashing, and `subtle.ConstantTimeCompare`.
*   **Disabled User Cascade**: Setting `status = "disabled"` revokes all `user_sessions` and `user_device_tokens` immediately and blocks Web/bot access with `403 USER_DISABLED` while preserving Casbin/tenant/org memberships.
*   **Multi-Channel Dispatch**: `CompositeNotification` sends best-effort across Native Push, Telegram, and WhatsApp without failing caller transactions.
*   **Channel Linking Limits**: Maximum 1 active WhatsApp account and 1 active Telegram account per user; unlinking WhatsApp preserves `users.phone`.

### Errors and Edge Cases

*   `400 BAD_REQUEST` / `400 TENANT_REQUIRED` — invalid tenant UUID header or missing active tenant.
*   `400 AUTH_CHANNEL_DISABLED` / `400 AUTH_OAUTH_PROVIDER_UNKNOWN` / `400 AUTH_OAUTH_STATE_INVALID`.
*   `400 PUSH_NOT_CONFIGURED` / `400 VERIFY_UNAVAILABLE` — push provider or AI Vision identity extractor unconfigured.
*   `401 UNAUTHORIZED` / `401 AUTH_OTP_INVALID` / `401 AUTH_OTP_EXPIRED` / `401 AUTH_OAUTH_EXCHANGE_INVALID`.
*   `403 USER_DISABLED` / `403 AUTH_OAUTH_EMAIL_UNVERIFIED`.
*   `404 USER_NOT_FOUND` / `404 USER_SESSION_NOT_FOUND` / `404 USER_ACCOUNT_NOT_FOUND` / `404 USER_TOKEN_NOT_FOUND` / `404 USER_DEVICE_TOKEN_NOT_FOUND`.
*   `409 USER_EMAIL_CONFLICT` / `409 USER_ACCOUNT_CONFLICT` / `409 USER_LAST_ACCOUNT_REQUIRED` / `409 USER_LAST_SUPER_ADMIN_REQUIRED`.
*   `422 VALIDATION_ERROR` — invalid IANA timezone (including empty/`"Local"`), E.164 phone, age outside 13–120, `onboarded: true` without `gender`/`birthDate`, invalid image MIME (`image/jpeg`, `image/png`, `image/webp` only), or upload `> 2 MB`.
*   `429 AUTH_OTP_RATE_LIMITED` / `429 VERIFY_RATE_LIMITED` — OTP resend within 60s cooldown or identity extraction exceeding 10 requests/hour.

### Dependencies

*   `internal/platform/{authx,authz,crypt,gowa,mailx,pushx,setting,telegram}`, `internal/tenant` (`SetParokiTenantDirectory`), `internal/agent` (`SetIdentityExtractor`), `internal/umat` (`SetCensusVerifier`), `internal/org` (`SetInviteJoiner`).

## Alternatives Considered

### Alternative A: Global Implicit Bypass for `user:super-admin`

*   **Pros**: Simplifies support access across all parishes and organizations using a single super-admin account.
*   **Cons**: Violates least-privilege domain isolation and exposes parishioner PII and internal organization records to system operators.
*   **Reason for Rejection**: Cross-tenant PII exposure and audit-boundary risk outweigh convenience; `user:super-admin` is restricted to global user management (`user:users`), requiring explicit tenant/org roles for parish or organization data.

### Alternative B: Password-Based Authentication and Open Public Registration

*   **Pros**: Familiar login flow without external email/WhatsApp/Telegram delivery dependencies.
*   **Cons**: Introduces credential-stuffing and password-reset overhead and allows uninvited users to create accounts in private parish workspaces.
*   **Reason for Rejection**: Credential storage and reset support raise operational and security overhead while open registration risks tenant enumeration; passwordless OTP/OAuth2 with mandatory `inviteCode` limits access to invited members.

### Alternative C: Web Push VAPID Instead of Native Push Only

*   **Pros**: Supports browser push notifications without native apps.
*   **Cons**: Adds browser VAPID key management and per-browser subscription churn while native mobile/desktop delivery is already handled via Tauri Native Push (see [tauri.md](tauri.md)).
*   **Reason for Rejection**: Maintaining dual VAPID and FCM/APNs pipelines duplicates delivery state and key rotation; FCM/APNs covers mobile/desktop push without browser VAPID infrastructure.

## Risks & Mitigations

*   **Ephemeral OAuth Exchange Codes & Multi-Replica Scaling**: One-time `POST /api/auth/exchange` codes are stored in-memory (`service/exchange.go`), and `POST /api/me/verify/extract` rate limits use an in-memory map (`service/verify.go`). Single-binary deployment is assumed; horizontal scaling beyond one replica requires moving exchange codes and rate-limit counters to shared storage.
*   **Ephemeral Table Growth (`user_otps`, `user_sessions`)**: Queries filter by `expires_at` rather than running dedicated background sweepers (unlike `CleanupExpiredNotificationLogs` for `user_notification_logs`); periodic cleanup can be added if row counts grow.
*   **Soft-Delete & Disabled-User Token Hygiene**: Disabling a user revokes `user_sessions` and `user_device_tokens` immediately, while Casbin/tenant/org memberships remain intact; soft-delete reactivation resets profile/onboarding fields, so administrators must revoke long-lived `user_tokens` (PATs) explicitly when offboarding.
*   **Tenant Context & Best-Effort Notifications**: `AuthenticateMiddleware` resolves `X-Keuskupan-Id`/`X-Paroki-Id` headers and relies on downstream Casbin checks per endpoint; `CompositeNotification` dispatches best-effort without transactional rollback, and `user_notification_logs` deduplicates per `(user_id, kind, ref_id, window)`.

## Non-Functional Requirements

*   **Security & Privacy**: Session tokens (32 bytes), OTPs (6 digits, 5m TTL, max 5 attempts, 60s cooldown), PATs, and Telegram deep-link tokens use `crypto/rand`, SHA-256 hashing, and `subtle.ConstantTimeCompare`. Telegram webhooks verify `X-Telegram-Bot-Api-Secret-Token` in constant time. Runtime secrets are stored via `RegisterSettings`. Identity verification uploads are capped at `2 MB`/file and encrypted via AES-256-GCM.
*   **Performance & Latency**: Unique indexes on `users(email)`, `user_accounts(provider, subject)`, `user_sessions(token_hash)`, `user_tokens(token_hash)`, `user_device_tokens(token)`, and `user_notification_logs(user_id, kind, ref_id, window)` provide indexed lookup for auth resolution and enforce uniqueness for notification deduplication.
*   **Rollout & Rollback**: `USER_SUPER_ADMIN_EMAIL` bootstrap is idempotent and validated by `ValidateStartupEnv`. `users` uses `SoftDeleteMixin`; ephemeral tables (`user_otps`, `user_sessions`, `user_notification_logs`) are hard-deleted.

## Additional Resources

*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Tauri v2 & Native Push](tauri.md)
*   [Engineering Guidelines Manual](../../EGM.md)
*   [Tenant (`tenant`)](tenant.md)
*   [Organization (`org`)](org.md)
*   [Umat (`umat`)](umat.md)
*   [Liturgi (`liturgi`)](liturgi.md)
*   [Cantus (`cantus`)](cantus.md)
*   [AI Agent (`agent`)](agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Implemented Artifacts & Scope

All `user` feature artifacts below are implemented in the repository:

1.  **Ent ORM Schemas** (`ent/schema/`):
    *   `ent/schema/user.go`, `ent/schema/user_account.go`, `ent/schema/user_otp.go`, `ent/schema/user_session.go`, `ent/schema/user_token.go`, `ent/schema/user_device_token.go`, `ent/schema/user_notification_log.go` (plus generated `ent/*`).
2.  **Backend Feature (`internal/user/`)**:
    *   Facade, config & MCP: `internal/user/user.go`, `internal/user/config.go`, `internal/user/mcp.go`.
    *   Domain & Repo: `internal/user/domain/{dto.go,errors.go,model.go,verify.go}`, `internal/user/repo/{repo.go,push.go}`.
    *   Services: `internal/user/service/{service.go,exchange.go,link.go,me.go,notification.go,oauth.go,otp.go,otp_sender.go,phone.go,session.go,users.go,verify.go}`.
    *   Handlers: `internal/user/handler/{handler.go,auth.go,me.go,push.go,telegram.go,users.go,verify.go}` (plus generated `api/swagger.json`).
    *   Tests: `internal/user/{user_test.go,mcp_test.go,verify_test.go}`, `internal/user/handler/{auth_test.go,me_test.go,telegram_test.go,users_test.go}`, `internal/user/service/exchange_test.go`.
3.  **Frontend Feature (`ui/app/`)**:
    *   Routing & Registry: `ui/app/routes.ts` (`/login`, `/onboarding`), `ui/app/features/user/routes.ts` (`/me*`, `/users*`), `ui/app/features/user/app.ts`, `ui/app/features/user/model.ts`.
    *   API Layer: `ui/app/features/user/api/{keys.ts,types.ts,errors.ts,queries.ts,actions.ts}` (plus generated `ui/app/shared/api/schema.d.ts`).
    *   Components: `ui/app/features/user/components/{AccountList,DeviceNotificationCard,DirectoryShared,GabrielOnboardingPanel,MeUmatCard,OnboardingBiodataForm,QrCodeSvg,RequireAuth,ServerUrlSwitcher,SessionList,TelegramLinkPanel,TokenList,UserOrgTab,WhatsAppLinkForm}.tsx`.
    *   Pages: `ui/app/features/user/pages/{LoginPage,MePage,OnboardingPage,TelegramLinkPage,TokenCreatePage,UserCreatePage,UserDetailPage,UserKeuskupanAddPage,UserOrgAddPage,UserPage,UserParokiAddPage,VerifyPage,WhatsAppLinkPage}.tsx`.

### Verification Plan

*   **OpenAPI & UI Schema Generation**: `mise run api`
*   **Backend QC & Tests**: `mise run qc:api` and `go test -race ./internal/user/...` (covers invite-only `404 USER_NOT_FOUND`, OTP TTL/attempts/cooldown `429 AUTH_OTP_RATE_LIMITED`, OAuth/native exchange, `/me/verify` rate limit & MIME checks, disabled-user revocation `403 USER_DISABLED`, last-account/super-admin `409` guards, and MCP RBAC).
*   **Frontend QC & Tests**: `mise run qc:ui` and `bun test --cwd ui --pass-with-no-tests` (`ui/app/features/user/model.test.ts`).

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
