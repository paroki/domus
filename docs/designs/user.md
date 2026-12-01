# User (`user`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The User (`user`) feature manages passwordless multi-channel authentication (Email/WhatsApp/Telegram OTP, Google/GitHub OAuth2, Personal Access Tokens, Tauri native Bearer exchange), 3-step guided onboarding, KTP/KK self-service identity verification, multi-device sessions with Keuskupan + Paroki tenant context (`X-Keuskupan-Id`, `X-Paroki-Id`), Native Push device token management (FCM/APNs), multi-channel notification dispatch (`CompositeNotification`), and the unified `/users` directory.

## The Problem

Parish members and administrators access Domus across web browsers, Tauri mobile/desktop apps, WhatsApp, and Telegram, often participating in multiple parishes or dioceses. Traditional password-based auth increases support burden, while open self-registration leaks internal parish workspaces. The `user` feature provides invite-only passwordless authentication, dual-level tenant session resolution, multi-channel notification delivery, and a unified scoped user directory while keeping `user:super-admin` strictly least-privilege.

## Goals

*   Support idempotent `USER_SUPER_ADMIN_EMAIL` bootstrap, `ValidateStartupEnv` validation, and invite-only registration (`404 USER_NOT_FOUND` without a valid `inviteCode`).
*   Provide multi-channel OTP (`email`, `whatsapp`, `telegram`), OAuth2 (`google`, `github`), Tauri native Bearer exchange (`POST /api/auth/exchange`), and Personal Access Tokens (PAT).
*   Deliver guided 3-step `/onboarding` with personal IANA `timezone` validation, WhatsApp OTP linking, Telegram `/start <token>` + QR linking, and AI Vision KTP/KK self-service identity verification (`/me/verify`).
*   Manage multi-device sessions with Keuskupan/Paroki context switching (`PATCH /api/me/session`), Native Push device tokens (FCM/APNs), `CompositeNotification` dispatch, last-account/last-super-admin guards, and disabled-user session revocation (`403 USER_DISABLED`).
*   Expose the unified `/users` directory scoped across `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, `umat:admin`, `liturgi:admin`, and `org:admin`, alongside MCP tools `user_get_me` and `user_list_paroki_members`.

## Non-Goals

*   Password-based authentication, SMS OTP, and WebAuthn/Passkey.
*   Open public self-registration without `inviteCode`.
*   Storing third-party OAuth access or refresh tokens.
*   Web Push VAPID (superseded by Native Push FCM/APNs in [tauri.md](tauri.md)).
*   Exposing GOWA multi-device/BasicAuth settings in `/settings/system/whatsapp` until needed (YAGNI).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Invite-Only Passwordless Login and Native Exchange

*   **Given**: A registered user (or an invited new user holding a valid `inviteCode`) authenticating on web or Tauri native client.
*   **When**: The user requests and verifies a 6-digit OTP (`email`, `whatsapp`, or `telegram`), completes Google/GitHub OAuth2, or exchanges a one-time OAuth code via `POST /api/auth/exchange`.
*   **Then**: Unknown identities without a valid `inviteCode` fail with `404 USER_NOT_FOUND`; OTPs enforce 5m TTL, max 5 attempts, and 60s resend cooldown (`429 AUTH_OTP_RATE_LIMITED`); sessions are created with 32-byte `crypto/rand` SHA-256 hashed tokens; and `X-Client-Mode: native` returns the Bearer token in the response body.

### CUJ 2: Guided 3-Step Onboarding, Channel Linking, and KTP/KK Verification

*   **Given**: An authenticated user with `onboarded = false` or an unverified parish profile.
*   **When**: The user completes `/onboarding` (setting `gender`, `birthDate`, IANA `timezone`), links WhatsApp OTP or Telegram `/start <token>`, and submits KTP/Kartu Pelajar/KK images via `POST /api/me/verify/extract` and `POST /api/me/verify/confirm`.
*   **Then**: Invalid IANA timezones (including empty/`"Local"`), ages outside 13-120, `onboarded: true` without `gender`/`birthDate`, or uploads `> 2 MB` return `422 VALIDATION_ERROR`; at most 1 active WhatsApp and 1 active Telegram account are linked per user; and confirmation encrypts images, runs `umat.VerifyAndSyncCensus`, and sets `users.verified = true`.

### CUJ 3: Multi-Device Sessions, Tenant Switching, and Push Notifications

*   **Given**: An authenticated user active across multiple devices and tenants.
*   **When**: The user switches `activeKeuskupanId`/`activeParokiId` via `PATCH /api/me/session`, registers/removes FCM/APNs device tokens via `/api/me/push/devices`, or triggers `POST /api/me/push/test`.
*   **Then**: `AuthenticateMiddleware` resolves tenant context from `X-Keuskupan-Id`/`X-Paroki-Id` headers with fallback to session and user defaults; `CompositeNotification` dispatches best-effort across Native Push, Telegram, and WhatsApp; and logout or disabling the user immediately revokes sessions and `user_device_tokens`.

### CUJ 4: Unified Scoped `/users` Administration and MCP Access

*   **Given**: Administrators holding `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, `umat:admin`, `liturgi:admin`, or `org:admin`, or an AI agent calling `user_get_me` / `user_list_paroki_members`.
*   **When**: Admins manage users/members via `/users` and `/api/users/*`, disable an account, or agents query MCP tools.
*   **Then**: `user:super-admin` has global user management without implicit bypass into parish/org data; removing the last account or last super-admin returns `409 USER_LAST_ACCOUNT_REQUIRED` / `409 USER_LAST_SUPER_ADMIN_REQUIRED`; disabling a user blocks Web/bot access with `403 USER_DISABLED` while preserving memberships; and `user_get_me` returns `MCPUserMe` without `linkedProviders`.

## Technical Plan (Architecture)

### Data Model and State

*   **`users`** (`ent/schema/user.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields: `email` (`string`, unique lowercase), `name` (`string`), `phone` (`*string`, E.164), `gender` (`*enum`: `pria` | `wanita`), `birth_date` (`*string`, `YYYY-MM-DD`), `timezone` (`string`, IANA, default `"Asia/Makassar"`), `avatar_url` (`*string`), `status` (`enum`: `active` | `disabled`, default `active`), `onboarded` (`bool`, default `false`), `verified` (`bool`, default `false`), `verified_at` (`*time.Time`), `cantus_admin` (`bool`, default `false`), `notify_push` (`bool`, default `true`), `notify_whatsapp` (`bool`, default `true`), `notify_telegram` (`bool`, default `true`), `default_keuskupan_id` (`*uuid.UUID`), `default_paroki_id` (`*uuid.UUID`), `last_login_at` (`*time.Time`).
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
    *   Personal Access Tokens (PAT) stored as SHA-256 hash for API/MCP bearer authentication.
*   **`user_device_tokens`** (`ent/schema/user_device_token.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `user_id`, `session_id` (`*uuid.UUID`), `platform` (`enum`: `"android"` | `"ios"`), `token` (unique), `device_name`, `last_used_at`.
    *   Indexes: `(token)` unique, `(user_id)`, `(session_id)`.
*   **`user_notification_logs`** (`ent/schema/user_notification_log.go`, `IDMixin` + `AuditMixin`, ephemeral hard-delete):
    *   Fields: `user_id`, `paroki_id`, `kind`, `ref_id`, `window` (`"instant"` | `"h-24h"` | `"h-1h"`), `sent_at`.
    *   Indexes: `(user_id, kind, ref_id, window)` unique, `(sent_at)`.

### HTTP Endpoints (`internal/user/handler/handler.go`)

*   **Public & Auth (`/api/auth`, `/api/telegram/hooks`):**
    *   `GET /api/auth/providers` (`200`) — active OAuth providers and `otpChannels`.
    *   `GET /api/auth/roles` (`200`) — registered `authz.RoleDescriptor` catalog.
    *   `POST /api/auth/otp` (`200`) — request 6-digit OTP (`channel`, `target`/`email`, optional `inviteCode`).
    *   `POST /api/auth/otp/verify` (`200`) — verify OTP, create session; returns Bearer `token` in body when `X-Client-Mode: native`.
    *   `POST /api/auth/exchange` (`200`, `ExchangeAuthCode`) — exchange one-time OAuth code from `domus://auth/callback` for Bearer session token.
    *   `GET /api/auth/:provider` (`302`) / `GET /api/auth/:provider/callback` (`302`) — Google/GitHub OAuth2 flow.
    *   `POST /api/auth/logout` (`204`) — revoke current session, clear cookie, delete session `user_device_tokens`.
    *   `POST /api/telegram/hooks` (`200`) — constant-time `X-Telegram-Bot-Api-Secret-Token` webhook handling `/start <token>` and delegating non-`/start` messages.
*   **Self-Service (`/api/me`, `RequireAuth`):**
    *   `GET /api/me` (`200`) — profile (`timezone`, `verified`, `verifiedAt`, `notifyPush`, `notifyWhatsapp`, `notifyTelegram`, `pushDeviceCount`, `umatId`, `nomorInduk`), `onboarded`, `linkedProviders`, `activeKeuskupanId`, `defaultKeuskupanId`, `activeParokiId`, `defaultParokiId`, `roles`, `roleDetails`.
    *   `PATCH /api/me` (`200`) — update `name`, `phone`, `gender`, `birthDate`, `timezone`, `notifyPush`, `notifyWhatsapp`, `notifyTelegram`, `onboarded`.
    *   `POST /api/me/push/devices` (`200`) — idempotent upsert `{ platform, token, deviceName }`.
    *   `DELETE /api/me/push/devices/:id` (`204`) — remove caller's device token.
    *   `POST /api/me/push/test` (`204 No Content`) — trigger test notification across active channels.
    *   `GET /api/me/umat` (`200`) — verified parishioner/household profile and encrypted document metadata (`RequireTenant`).
    *   `POST /api/me/verify/extract` (`200`) — AI Vision KTP/Kartu Pelajar/KK extraction (`multipart/form-data`, max `2 MB`/file after client compression).
    *   `POST /api/me/verify/confirm` (`200`) — encrypt images (AES-256-GCM), sync census via `umat.VerifyAndSyncCensus`, mark `users.verified = true`.
    *   `PATCH /api/me/session` (`200`) — switch active tenant context (`SwitchSessionParokiRequest`: `activeKeuskupanId`, `activeParokiId`).
    *   `POST /api/me/sessions/search` (`200`) / `DELETE /api/me/sessions/:id` (`204`) — list/revoke device sessions.
    *   `POST /api/me/tokens/search` (`200`), `POST /api/me/tokens` (`201`), `DELETE /api/me/tokens/:id` (`204`) — Personal Access Token management.
    *   `POST /api/me/accounts/search` (`200`), `POST /api/me/accounts/otp` (`200`), `POST /api/me/accounts/verify` (`200`), `POST /api/me/accounts/telegram/token` (`200`), `DELETE /api/me/accounts/:id` (`204`) — linked channel management.
*   **Global User Management (`/api/users`, Casbin `user:users` by `user:super-admin`):**
    *   `POST /api/users/search` (`200`), `POST /api/users` (`201`), `GET /api/users/:id` (`200`), `PATCH /api/users/:id` (`200`, supports `status`, `isSuperAdmin`, `isCantusAdmin`), `DELETE /api/users/:id` (`204`).

### Go Facade, Settings, Casbin, and MCP (`internal/user/`)

*   **Go Facade (`internal/user/user.go`)**: Re-exports `Principal`, `UserContext`, `FromContext`, `WithPrincipal`, `RequireTenant`, `AuthenticateMiddleware`, `RequireAuth`, `Require`, `PrincipalResolver`, `ResolveByChannel`, `SwitchChannelParoki`, `SwitchSessionParoki`, `EnsureUser`, `GetUser`, `SetInviteJoiner`, `CompleteTelegramLink`, `SetTelegramMessageHandler`, `TelegramClient`, `GowaClient`, `NotifyUser`, `NotifyUsers`, `ResolveUserTimezones`, `CleanupExpiredNotificationLogs`, `SetIdentityExtractor`, `SetCensusVerifier`, and `SetParokiTenantDirectory`.
*   **Casbin (`RegisterPermissions`)**: `user:super-admin` (`read`/`write` on `user:users`, domain `"*"`), `user:user` (base global role).
*   **Runtime Settings (`RegisterSettings`)**: `user.telegram.bot_token` (secret), `user.gowa.base_url`, `user.gowa.webhook_secret` (secret), `user.push.fcm_project_id`, `user.push.fcm_service_account_json` (secret), `user.push.apns_team_id`, `user.push.apns_key_id`, `user.push.apns_bundle_id`, `user.push.apns_private_key` (secret), `user.push.apns_sandbox`.
*   **MCP Tools (`internal/user/mcp.go`, `RegisterMCP`)**:
    *   `user_get_me` — returns `MCPUserMe` (`id`, `email`, `name`, `timezone`, `activeKeuskupanId`, `activeParokiId`, `roles`, etc.; does not include `linkedProviders`).
    *   `user_list_paroki_members` — authorized for `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, and `umat:admin`.

### UI Routes (`ui/app/features/user/routes.ts`)

*   Auth & Onboarding: `/login`, `/onboarding`.
*   Self-Service: `/me`, `/me/verify`, `/me/tokens/new`, `/me/accounts/whatsapp`, `/me/accounts/telegram`.
*   Unified User Directory: `/users` (scopes for `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, `umat:admin`, `liturgi:admin`, `org:admin`), `/users/new` (calls `POST /api/users`, `POST /api/tenant/tenants/:id/members`, or `POST /api/orgs/:id/members`), `/users/:id`, `/users/:id/keuskupan/new`, `/users/:id/paroki/new`, `/users/:id/org/new`.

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
*   `401 UNAUTHORIZED` / `401 AUTH_OTP_INVALID` / `401 AUTH_OTP_EXPIRED`.
*   `403 USER_DISABLED` / `403 AUTH_OAUTH_EMAIL_UNVERIFIED`.
*   `404 USER_NOT_FOUND` / `404 USER_SESSION_NOT_FOUND` / `404 USER_ACCOUNT_NOT_FOUND`.
*   `409 USER_EMAIL_CONFLICT` / `409 USER_ACCOUNT_CONFLICT` / `409 USER_LAST_ACCOUNT_REQUIRED` / `409 USER_LAST_SUPER_ADMIN_REQUIRED`.
*   `422 VALIDATION_ERROR` — invalid IANA timezone (including empty/`"Local"`), E.164 phone, age outside 13-120, `onboarded: true` without `gender`/`birthDate`, or upload `> 2 MB`.
*   `429 AUTH_OTP_RATE_LIMITED` — resend within 60s cooldown.

### Dependencies

*   `internal/platform/{authx,authz,crypt,gowa,mailx,pushx,setting,telegram}`, `internal/tenant` (`SetParokiTenantDirectory`), `internal/agent` (`SetIdentityExtractor`), `internal/umat` (`SetCensusVerifier`), `internal/org` (`SetInviteJoiner`).

## Alternatives Considered

### Alternative A: Global Implicit Bypass for `user:super-admin`

*   **Pros**: Simplifies support access across all parishes and organizations using a single super-admin account.
*   **Cons**: Violates least-privilege domain isolation (`G8`) and exposes parishioner PII and internal organization records to system operators.
*   **Reason for Rejection**: Rejected by author: `user:super-admin` has least-privilege global scope only, with no implicit bypass into parish or organization data.

### Alternative B: Password-Based Authentication and Open Public Registration

*   **Pros**: Familiar login flow without external email/WhatsApp/Telegram delivery dependencies.
*   **Cons**: Introduces credential-stuffing and password-reset overhead and allows uninvited users to create accounts in private parish workspaces.
*   **Reason for Rejection**: Rejected by author: Domus uses passwordless multi-channel OTP and OAuth2 with invite-only registration (`404 USER_NOT_FOUND` without `inviteCode`).

### Alternative C: Web Push VAPID and Exposing GOWA Multi-Device/BasicAuth UI Settings

*   **Pros**: Supports browser push notifications without native apps and exposes advanced GOWA gateway options immediately.
*   **Cons**: Adds browser VAPID key management superseded by Tauri Native Push and bloats `/settings/system/whatsapp` with unused configuration knobs.
*   **Reason for Rejection**: Rejected by author: Native Push (FCM/APNs) supersedes Web Push VAPID (see [tauri.md](tauri.md)), and GOWA multi-device/BasicAuth settings remain unexposed until needed (YAGNI).

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: Session tokens (32 bytes), OTPs (6 digits, 5m TTL, max 5 attempts, 60s cooldown), PATs, and Telegram deep-link tokens use `crypto/rand`, SHA-256 hashing, and `subtle.ConstantTimeCompare`. Telegram webhooks verify `X-Telegram-Bot-Api-Secret-Token` in constant time. Runtime secrets are stored via `RegisterSettings`. Identity verification uploads are capped at `2 MB`/file and encrypted via AES-256-GCM.
*   **Performance & Latency**: Unique indexes on `users(email)`, `user_accounts(provider, subject)`, `user_sessions(token_hash)`, `user_device_tokens(token)`, and `user_notification_logs(user_id, kind, ref_id, window)` ensure fast auth resolution and idempotent notification deduplication.
*   **Rollout & Rollback**: `USER_SUPER_ADMIN_EMAIL` bootstrap is idempotent and validated by `ValidateStartupEnv`. `users` uses `SoftDeleteMixin`; ephemeral tables (`user_otps`, `user_sessions`, `user_notification_logs`) are hard-deleted with periodic cleanup (`CleanupExpiredNotificationLogs`).

--------------------------------------------------------------------------------

### Additional Resources

*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Tauri v2 & Native Push](tauri.md)
*   [Engineering Guidelines Manual](../../EGM.md)
*   [Tenant (`tenant`)](tenant.md)
*   [Organization (`org`)](org.md)
*   [AI Agent (`agent`)](agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/{user,user_account,user_otp,user_session,user_token,user_device_token,user_notification_log}.go` (Implemented)

*   **Type / Scope**: Ent ORM Schemas
*   **Proposed Changes**: Define user identity, linked channel accounts, OTPs, multi-device sessions, PATs, FCM/APNs device tokens, and notification log schemas and indexes.

#### 2. `internal/user/user.go` and `internal/user/mcp.go` (Implemented)

*   **Type / Scope**: Go Feature Facade, Casbin/Settings Registration, and MCP Tools
*   **Proposed Changes**: Export auth middleware, principal helpers, channel/session switchers, notification dispatchers, `RegisterPermissions`, `RegisterSettings`, and `RegisterMCP` (`user_get_me`, `user_list_paroki_members`).

#### 3. `internal/user/handler/handler.go` and `internal/user/service/*` (Implemented)

*   **Type / Scope**: Go HTTP Handlers and Services
*   **Proposed Changes**: Implement `/api/auth/*`, `/api/telegram/hooks`, `/api/me/*`, and `/api/users/*` endpoints, invite-only guards, OTP/OAuth2/Tauri exchange, KTP/KK verification orchestration, disabled-user revocation cascade, and `CompositeNotification`.

#### 4. `ui/app/features/user/routes.ts` and `ui/app/features/user/pages/*` (Implemented)

*   **Type / Scope**: TypeScript React Frontend Routes and Pages
*   **Proposed Changes**: Implement `/login`, `/onboarding`, `/me`, `/me/verify`, `/me/tokens/new`, `/me/accounts/{whatsapp,telegram}`, and the unified `/users` directory routes.

### Verification Plan

*   **Compilation/Build**: `cd ui && bun run typecheck`
*   **Unit Tests**: `go test ./internal/user/...` and `cd ui && bun run test`
*   **E2E/Integration**: Verify invite-only registration, OTP/OAuth2/native exchange, `/onboarding`, `/me/verify`, session tenant switching, disabled-user revocation (`403 USER_DISABLED`), and MCP RBAC.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
