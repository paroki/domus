# Domus Global Conventions

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

This document is the Single Source of Truth for backend (`internal/<feature>/`) and frontend (`ui/app/features/<feature>/`) feature anatomy, locked global architecture and data rules (`G1`–`G10`), Inductive User Interface (IUI) standards, and Casbin RBAC authorization conventions in Domus. HTTP envelope contracts, error formats, and cursor pagination are defined in [api.md](./api.md).

## The Problem

As Domus grows across diocesan, parish, organization, liturgy, parishioner (`Buku Induk Data Umat`), and AI assistant domains, inconsistent feature boundaries, cross-package coupling, ad-hoc soft-delete or tenancy checks, and fragmented UI patterns (such as modals, drawers, or duplicated role forms) create maintenance regressions and multi-tenant data leaks.

## Goals

*   Enforce strict vertical feature isolation on both backend (`internal/<feature>/`) and frontend (`ui/app/features/<feature>/`).
*   Standardize Ent schema mixins (`IDMixin`, `AuditMixin`, `SoftDeleteMixin`), data normalization (`G6`), encryption at rest (`G10`), and token hashing (`G9`).
*   Guarantee multi-tenant isolation (`paroki_id` scoping, `G5`) and explicit per-feature Casbin RBAC (`G8`) with zero implicit God-mode inheritance.
*   Establish Inductive User Interface (IUI) and mobile-first ergonomics across all SPA and Tauri v2 screens.

## Non-Goals

*   Defining per-feature business workflows or endpoint specifications (covered in individual feature design documents).
*   Supporting legacy PWA Service Workers, Web App Manifests, or VAPID Web Push (retired and superseded by [tauri.md](./tauri.md)).
*   Allowing cross-feature Ent edges or direct imports into another feature's `handler/`, `service/`, or `repo/` subpackages.

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Multi-Tenant Scoped Request Enforcement

*   **Given**: A user authenticated with an active session switches to a parish tenant (`X-Paroki-Id`) or diocese tenant (`X-Keuskupan-Id`).
*   **When**: The user calls a tenant-scoped HTTP or MCP endpoint.
*   **Then**: Auth middleware injects `authx.Principal` into `context.Context`, `authx.RequireTenant` rejects missing `ParokiID` with `400 TENANT_REQUIRED`, and all repository queries filter by `paroki_id` and `DeletedAtIsNil()`.

### CUJ 2: Role-Aware Launcher, Settings Hubs, and Centralized Membership Management

*   **Given**: A user with `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, `org:admin`, or `user:user` logs into Domus.
*   **When**: The user navigates to `/` (App Launcher), `/settings`, or `/users`.
*   **Then**: Only tiles, settings hubs (`gerejawi`, `sipil`, `lookups`, `system`), and `/users` directory scopes authorized by their explicit Casbin roles are visible, and any membership change in `/users` writes through to `TenantMember`/`OrgMember` and `casbin_rules` immediately.

### CUJ 3: Task-Focused Creation and Section Editing on Mobile and Desktop

*   **Given**: A parish administrator creates or updates an entity (such as `Paroki`, `Keluarga`, `Umat`, or `Cantus`) on a mobile or desktop viewport.
*   **When**: The user triggers a create or edit action from a list or detail screen.
*   **Then**: The app navigates to a dedicated full-page route or multi-step wizard (never a modal dialog or slide-over drawer) with `>= 44x44px` touch targets and `16px` mobile inputs (`text-base sm:text-sm`).

## Technical Plan (Architecture)

### Code Entrypoints

*   Backend server and SPA mount: `internal/app/fiber.go`, `internal/app/feature.go`, `cmd/domus/serve.go`
*   Ent mixins and schemas: `ent/schema/app_mixin.go`, `ent/schema/{feature,app}_*.go`
*   Platform packages: `internal/platform/{authx,authz,crypt,errx,gowa,httpx,mailx,mcpx,pushx,s3x,setting,telegram}`
*   Frontend shell, platform, and settings hubs: `ui/app/root.tsx`, `ui/app/shared/platform/`, `ui/app/features/settings/{model.ts,routes.ts}`, `ui/app/features/tenant/routes.ts`
*   Native client shell: `ui/src-tauri/`

### Ent Schema and Mixin Rules (`G1`–`G3`)

| Category | Entities (`ent/schema/`) | Mixins |
| :--- | :--- | :--- |
| **Primary Entities (Soft Delete)** | `User`, `Keuskupan`, `Kevikepan`, `Paroki`, `Kota`, `Kecamatan`, `Kelurahan`, `Lookup`, `Tenant`, `Wilayah`, `Lingkungan`, `Klerus`, `Organization`, `OrgPeriode`, `OrgJabatan`, `Event`, `Cantus`, `Keluarga`, `Umat`, `AgentSession` | `IDMixin` + `AuditMixin` + `SoftDeleteMixin` |
| **Child / Join / Ephemeral / System Key-Value Rows** | `UserAccount`, `UserOTP`, `UserSession`, `UserToken`, `UserDeviceToken`, `UserNotificationLog`, `TenantMember`, `KlerusPenugasan`, `OrgMember`, `OrgInvite`, `EventRSVP`, `LiturgiBidang`, `LiturgiPetugas`, `LiturgiPetugasMemberConfirmation`, `LiturgiLagu`, `UmatSakramen`, `UmatDokumen`, `AgentProvider`, `AgentMessage`, `AgentMemory`, `Setting` | `IDMixin` + `AuditMixin` |
| **Casbin Policy Store** | `CasbinRule` | `IDMixin` |

*   **File & Table Naming Prefix (`{feature,app}_`):** Every schema file under `ent/schema/` and every PostgreSQL table (via explicit `entsql.Annotation{Table: ...}`) is prefixed with its owning feature name (`user_*`, `ref_*`, `tenant_*`, `klerus_*`, `org_*`, `event_*`, `liturgi_*`, `umat_*`, `cantus_*`, `agent_*`) or `app_*` for global platform tables (`app_mixin.go`, `app_settings`, `app_casbin_rules`, `app_schema_migrations`). Eponymous root entities keep `<feature>.go` (`user.go`, `tenant.go`, `klerus.go`, `org.go`, `event.go`, `cantus.go`, `umat.go`).
*   **Soft-Delete Partial Uniqueness:** Every unique index on a `SoftDeleteMixin` entity uses `entsql.IndexWhere("deleted_at IS NULL")` so soft-deleted rows never block re-creation or reactivation.
*   **Dynamic Roles (`roles` JSONB):** Global specialist roles on `users.roles` and parish specialist roles on `tenant_members.roles` are stored as `[]string` JSONB arrays (`DEFAULT '[]'`) validated against Casbin `RoleDescriptor` metadata rather than hardcoded per-feature boolean columns.
*   `IDMixin` (`ent/schema/app_mixin.go`): UUIDv7 primary key (`uuid.Must(uuid.NewV7())`), immutable.
*   `AuditMixin` (`ent/schema/app_mixin.go`): `created_at`, `updated_at` (UTC), plus `created_by` and `updated_by` (`*uuid.UUID`, `Optional().Nillable()`) automatically populated by an Ent Mutation Hook from `authx.FromContext(ctx)` on `OpCreate` and `OpUpdate`/`OpUpdateOne` when `p.UserID != uuid.Nil`.
*   `SoftDeleteMixin` (`ent/schema/app_mixin.go`): `deleted_at` (`*time.Time`, `Optional().Nillable()`).

### Global Data Normalization (`G6`)

*   **Personal Names Without Titles:** `users.name`, `umat.nama`, `umat.nama_baptis`, `keluarga.nama_keluarga`, and `klerus.nama` are stored as plain names without academic degrees, ecclesiastical honorifics, or religious congregation suffixes. For clergy (`klerus`), `namaTampilan` is computed from `tahbisan` + `jenis` + `nama` + `kongregasi`.
*   **Phone / WhatsApp:** E.164 (`+628...`, automatically normalized from `08...`/`628...` using default country `ID`; invalid format returns `422 VALIDATION_ERROR`).
*   **Email:** `strings.ToLower(strings.TrimSpace(email))`.
*   **Code / Slug:** `^[a-z0-9][a-z0-9_-]{1,63}$`.
*   **Time, Date, and Timezone (`tenants.timezone` & `users.timezone`):**
    *   Database and HTTP timestamps are always UTC (`time.Now().UTC()`, RFC 3339 `Z`); date-only fields use `YYYY-MM-DD`.
    *   `tenants.timezone` (`ent/schema/tenant.go`, default `"Asia/Makassar"`) stores a canonical IANA timezone identifier (validated via `time.LoadLocation`) as the wall-clock reference for parish/organization schedules (`event`, `liturgi`).
    *   `users.timezone` (`ent/schema/user.go`, default `"Asia/Makassar"`) stores the user's personal timezone preference (set during `/onboarding`, editable at `/me`) for scheduled reminders and quiet hours.

### Backend Feature Anatomy (`internal/<feature>/`)

| Element | Location and Rules | Example (`user` / `org`) |
| :--- | :--- | :--- |
| **Facade & Contract (`app.Feature`)** | `internal/<feature>/<feature>.go` exposes `New(...)` + `Register(api fiber.Router)` without importing `internal/app` (structural typing). Mounts >=1 route group via `api.Group(...)`. Upstream features (`user`, `ref`, `tenant`, `org`) re-export read-only DTO types, role constants, and cross-feature helpers in the root package so downstream features only import `internal/<feature>` (importing another feature's `handler/`, `service/`, or `repo/` is forbidden). | `api.Group("/auth")`, `api.Group("/me")`, `api.Group("/users")` |
| **Layering** | Unidirectional: `handler` (thin Fiber handlers + Swag v2 annotations, no business logic) -> `service` (business rules & orchestration, no `fiber`/`httpx` imports) -> `repo` (Ent + PostgreSQL/ParadeDB `pgx` v5) -> `domain` (DTOs, enums, sentinel errors). | -- |
| **DTO & Sentinel Errors** | `internal/<feature>/domain/dto.go` (camelCase request/response DTOs; exposing `ent` models directly is forbidden) and `internal/<feature>/domain/errors.go` (transport-agnostic `errx.Error`). | `ErrUserNotFound` -> `404 USER_NOT_FOUND` |
| **Self-Contained MCP Tools (`mcpx.MCPFeature`)** | Registers MCP tools via `RegisterMCP(s *mcp.Server)` using `github.com/modelcontextprotocol/go-sdk/mcp` at `/mcp`. Tool names follow `<feature>_<snake_case_action>` with caller identity read from `user.UserContext(ctx)`. | `org_create_invite`, `liturgi_list_misa` |
| **Env Config & DB Settings (`setting.SettingFeature`)** | Static startup configuration lives in `internal/<feature>/config.go` (`<FEATURE>_*` / `APP_*`). Dynamic runtime configuration is stored in the `app_settings` table (`ent/schema/app_setting.go`) via `internal/platform/setting` under key `setting.Key(scope, name)` (`{app,<feature>}.<key>`). Features register `setting.Descriptor` + hot-reload `OnChange` hooks via `RegisterSettings(s *setting.Store)`, managed by `user:super-admin` at `GET/PATCH /api/settings`. | `USER_SUPER_ADMIN_EMAIL`, `user.telegram.bot_token`, `user.push.fcm_project_id`, `storage.s3.bucket`, `agent.model.gabriel` |
| **Multi-Tenancy & Context** | A parish (`ref.Paroki` onboarded as a `tenant.Tenant` with `scope_type = 'paroki'`) is the primary operational tenant boundary, under a diocese (`ref.Keuskupan` / `tenant.Tenant` with `scope_type = 'keuskupan'`). Auth middleware injects `authx.Principal` (`UserID`, `SessionID`, `KeuskupanID`, `ParokiID` from session or `X-Keuskupan-Id` / `X-Paroki-Id` header overrides) into `context.Context` (`user.UserContext(ctx)`). | `p, ok := user.UserContext(ctx)` |
| **Self-Contained Roles & Permissions (`authz.PermissionFeature`)** | Each feature defines its own role constants (`<feature>:<kebab-role>`) and permission constants (`<feature>:<resource>`), then registers `authz.RoleDescriptor` + default Casbin policies via `RegisterPermissions(ctx, e)`. `internal/platform/authz` must not hardcode feature roles. | `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, `org:admin`, `agent:chat` |
| **Storage & Migrations** | Unified schemas in `ent/schema/` on ParadeDB (`paradedb/paradedb` -- PostgreSQL + `pg_search` BM25 + `pgvector` HNSW); versioned SQL migrations managed with Atlas (`atlas.hcl`, `domus migrate`, or auto-migrate on `domus serve`). | -- |

### Frontend Feature Anatomy (`ui/app/features/<feature>/`)

*   **SPA Framework Mode:** React 19 + React Router v8 (`ssr: false`, no server-side `loader`/`action`/`headers`), embedded into the Go binary via `ui/embed.go`.
*   **UI Feature Isolation:** Files under `ui/app/features/<feature>/` must not import from sibling `~/features/*` packages. Shared components, utilities, and API clients live in `ui/app/shared/`.
*   **Standard UI Feature Topology:**
    *   `routes.ts` (auto-discovered via `import.meta.glob` in `ui/app/routes.ts`) and `app.ts` (`AppDef` launcher entry).
    *   `model.ts` (domain constants, filter options, display helpers).
    *   `api/` (`keys.ts`, `types.ts` from `~/shared/api/schema`, `errors.ts` mapping `error.code` -> localized copy, `queries.ts`, `actions.ts` built on TanStack Query + `openapi-fetch`).
    *   `components/` and `pages/`.
*   **Inductive User Interface (IUI -- Task-Focused Pages, Zero Drawers/Modals):**
    *   **One Primary Task per Screen:** Every screen guides a single clear task with an explicit heading, concise description, and consistent CTA.
    *   **Dedicated Page Routes:** Never place create/edit forms inside modal dialogs, slide-over drawers, or inline form strips above/below list tables. All creation/editing flows use dedicated full-page routes (`/<feature>/new`, `/<feature>/:id`, `/<feature>/:id/<subresource>/new`, e.g., `/me/tokens/new`, `/me/accounts/whatsapp`, `/me/accounts/telegram`, `/users/new`, `/users/:id/keuskupan/new`, `/users/:id/paroki/new`, `/users/:id/org/new`, `/umat/keluarga/new`, `/umat/:umatId/sakramen/new`, `/org/:orgId/periode/new`, `/org/:orgId/periode/:periodeId/jabatan/new`, `/settings/gerejawi/paroki/new`).
    *   **Read-First and Edit-per-Section vs Creation Wizards:** Attribute-rich detail pages (`/me`, `/users/:id`, `/umat/:umatId`, `/umat/keluarga/:keluargaId`, `/settings/gerejawi/paroki/:id`, `/tenant/profile`, `/cantus/:cantusId`, `/org/:orgId`) render read-first section cards with per-section `PATCH` editing; complex entity creation uses multi-step wizards (`/onboarding`, `/me/verify`, and creation flows for `Paroki`, `Keluarga`, `Umat`, and `Cantus`).
    *   **Hub Navigation and Contextual Shortcuts:** `/settings` is split into 4 role-aware hubs (`SETTINGS_HUBS` in `ui/app/features/settings/model.ts`):
        1.  `gerejawi` (`/settings/gerejawi`) -- `user:super-admin`, `tenant:keuskupan-admin`
        2.  `sipil` (`/settings/sipil`) -- `user:super-admin`
        3.  `lookups` (`/settings/lookups`) -- `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`
        4.  `system` (`/settings/system`) -- `user:super-admin`, containing 5 launchers (`telegram`, `whatsapp`, `ai-provider`, `ai-agent`, `s3` at `/settings/system/s3`)
        Tenant/parish profiles are managed in a separate hub at `/tenant/profile` (`ui/app/features/tenant/routes.ts`).
    *   **Mobile-First and Touch Ergonomics:**
        *   Minimum `16px` input font size on mobile (`text-base sm:text-sm`) to prevent forced zoom on iOS.
        *   Minimum `44x44px` touch targets (`h-11` / `min-h-11`, or `min-h-10` with `gap-2` for secondary chips).
        *   Adaptive padding (`p-4 sm:p-6`, `px-4 py-6 sm:px-6 sm:py-8`), overflow protection (`min-w-0 flex-1`, `truncate` / `break-words`), full-width mobile CTAs (`w-full sm:w-auto`), and `env(safe-area-inset-top)` / `env(safe-area-inset-bottom)` in the app shell.
*   **Tauri v2 Native Client and SPA Serving ([tauri.md](./tauri.md)):**
    *   The legacy PWA layer (`sw.js`, `manifest.webmanifest`, `ui/app/shared/pwa/*`, `PwaDeviceCard.tsx`, VAPID Web Push) has been removed and replaced by the Tauri v2 native app (`ui/src-tauri/`).
    *   Cross-platform helpers live in `ui/app/shared/platform/` (`runtime.ts` with `isTauri()` / `getPlatform()`, `authStorage.ts` for OS keyring Bearer tokens) and `ui/app/shared/api/serverUrl.ts` (`resolveApiUrl`, `validateAndProbeServerUrl`).
    *   Notification preferences and test notifications on `/me` live in `ui/app/features/user/components/DeviceNotificationCard.tsx`, and Server URL configuration (shown only when `isTauri() === true`) lives in `ui/app/features/user/components/ServerUrlSwitcher.tsx`.
    *   `mountSPA` in `internal/app/fiber.go` serves `/assets/*` with `Cache-Control: public, max-age=31536000, immutable` and SPA routes (`/`, `/index.html`, and extensionless paths) with `Cache-Control: no-cache, no-store, must-revalidate` (no `/sw.js` or `/manifest.webmanifest` special cases).

### Locked Global Rules (`G1`–`G10`)

| Code | Rule | Enforcement |
| :--- | :--- | :--- |
| **G1** | **Ent Schema, PK & Audit Mixin** | See the Ent Schema table above (`ent/schema/mixin.go`). |
| **G2** | **SoftDelete vs Deactivation vs Hard Delete** | 1) Soft Delete (`DELETE -> 204`) sets `deleted_at = NOW()` on Primary Entities; if still referenced by active records, reject with `409 <FEATURE>_IN_USE` (`TENANT_IN_USE`, `REF_IN_USE`, `KLERUS_IN_USE`, `ORG_IN_USE`, `CANTUS_IN_USE`, `UMAT_IN_USE`, `AGENT_PROVIDER_IN_USE`). All repo queries filter `Where(DeletedAtIsNil())`. 2) Business Deactivation (`PATCH -> 200`): updates `active: false` or `status` without setting `deleted_at`. 3) Hard Delete / Revoke: child/join/ephemeral rows are physically deleted (`DELETE -> 204`) or revoked via timestamp (`OrgInvite.revoked_at`). |
| **G3** | **Intra-Feature Ent Edges vs Cross-Feature Scalar UUIDs** | `edge.To`/`edge.From` are restricted to intra-feature relationships. Cross-feature references (`paroki_id`, `keuskupan_id`, `kevikepan_id`, `org_id`, `user_id`, `event_id`, `cantus_id`, `wilayah_id`, `lingkungan_id`, `kota_id`, `kecamatan_id`, `kelurahan_id`, `paroki_sakramen_id`) must be scalar `field.UUID` columns + indexes with no cross-feature Ent edges. Validation goes through the upstream feature's root Go facade. |
| **G4** | **Lists & Mutations ([api.md](./api.md))** | Paginated lists use `POST /api/<resource>/search` (`200 { data, meta }`). Mutations use `POST`, `PATCH`, `DELETE`; no `.Put(...)` handlers. |
| **G5** | **Multi-Tenancy (`paroki_id` Guard)** | Tenant-scoped tables must include `paroki_id` and composite indexes prefixed by `paroki_id`. Missing active tenant (`principal.ParokiID == uuid.Nil`) is rejected by `authx.RequireTenant` with `400 TENANT_REQUIRED`. |
| **G6** | **Name, Contact, Code & Timezone Normalization** | Enforced in `service/`: title-free names, E.164 phone numbers, lowercase emails, slug `^[a-z0-9][a-z0-9_-]{1,63}$`, UTC timestamps, IANA `tenants.timezone` & `users.timezone`. |
| **G7** | **DB Transactions (`Tx`) & Cross-Feature Atomicity** | Multi-table intra-feature writes use `db.Tx(ctx)` in `repo/`. Facades must not expose `*ent.Tx`; cross-feature flows (e.g., `org` invite redemption -> `user.EnsureUser` -> `tenant.EnsureParokiTenantMember` -> save `OrgMember` -> `authz.AssignRole`) use an Idempotent Saga + Casbin Sync. |
| **G8** | **Membership <-> Casbin Synchronization (`authz`)** | Relational tables (`User`, `TenantMember`, `OrgMember`, `Organization`) are the Source of Truth; `casbin_rules` is an enforcement projection synced write-through in `service/`. `TenantMember` or `OrgMember` mutations immediately call `e.AssignRole` / `e.RevokeRole` in domain `"keuskupan:<id>"`, `"paroki:<id>"`, or `"org:<id>"`. Zero implicit domain inheritance (no `g2`): `user:super-admin` is not global God-mode and `tenant:paroki-admin` is not parish God-mode. Setting `User.status = "disabled"` revokes all `UserSession` records and blocks the user (`403 USER_DISABLED`) without deleting memberships or Casbin rules. |
| **G9** | **Opaque Tokens & Secret Hashing** | `UserSession`: 32-byte CSPRNG (`base64.RawURLEncoding`), only SHA-256 hex (`token_hash`) stored in DB. `UserOTP`: 6 numeric digits or deep-link token, only SHA-256 hex (`code_hash`) stored and verified with `subtle.ConstantTimeCompare`. `OrgInvite`: code `^[a-z0-9][a-z0-9_-]{2,31}$` (auto-generated 8-char `[a-z0-9]` if empty) stored plaintext with active uniqueness. |
| **G10** | **Encryption at Rest & Blind Indexing (`internal/platform/crypt`)** | Go stdlib AES-256-GCM + HKDF-SHA256 + HMAC-SHA256 derived from `APP_SECRET` (required min. 32 bytes at startup via `app.ValidateStartupEnv`, derived with salt `"domus:crypt:hkdf-salt:v1"` into subkeys `"domus:crypt:aes-gcm:v1"` and `"domus:crypt:blind-index:v1"`). Binary format: `0x01 \|\| 12-byte nonce \|\| ciphertext + tag` (AAD `[]byte{0x01}`). String format: `"enc:v1:" + base64.RawURLEncoding`. Blind index: `HMAC-SHA256(blindKey, strings.TrimSpace(val))` (64 hex chars). Search listings, MCP tools, and print summaries must never expose plaintext NIK, Civil KK numbers, or document photos. |

### Role Standards, Casbin Domains, and Menu Visibility (`internal/platform/authz`)

*   **Format:** `sub = "user:<user_id>"`, `role = "<feature>:<kebab-role>"`.
*   **Domain Scopes (`dom`):**
    1.  **Global (`"*"`):**
        *   `user.RoleSuperAdmin` (`"user:super-admin"`): global users (`/api/users`), platform settings (`/api/settings`), diocesan (`keuskupan`) & parish (`paroki`) tenants, global reference lookups, and delegation of `tenant:keuskupan-admin`, `tenant:paroki-admin`, `cantus:admin`.
        *   `user.RoleUser` (`"user:user"`): base role for all registered users (read global/active parish references, search `/cantus`, join parishes/organizations, AI chat `agent:chat`).
        *   `cantus.RoleAdmin` (`"cantus:admin"`): manage global hymn/psalm repertoire (`/api/cantus`).
    2.  **Diocesan Tenant (`"keuskupan:<keuskupan_id>"`):**
        *   `tenant.RoleKeuskupanAdmin` (`"tenant:keuskupan-admin"`): manage diocesan tenant (`/tenant*`), `kevikepan` & `paroki` under their `keuskupan` (`/settings/gerejawi/*`), onboard `paroki` as tenants (`/tenant/new`), and delegate `tenant:paroki-admin` within their `keuskupan` (`/users`).
    3.  **Parish Tenant (`"paroki:<paroki_id>"`):**
        *   `tenant.RoleParokiAdmin` (`"tenant:paroki-admin"`): manage parish tenant profile (`/tenant/profile`), `wilayah` & `lingkungan` (`/tenant/*`), parish directory profile & parish reference lookups (`/settings/gerejawi/paroki/:id`, `/settings/lookups`), parish organizations, parish-level events (`events.org_id IS NULL`), and delegate `org:admin`, `liturgi:admin`, or `umat:admin` within their `paroki`.
        *   `liturgi.RoleAdmin` (`"liturgi:admin"`): manage Mass schedules, 6-role ministry mappings (`liturgi_bidang`), minister assignments (`liturgi_petugas`), and celebration song lists (`liturgi_lagu`).
        *   `umat.RoleAdmin` (`"umat:admin"`): manage family records (`keluarga`), individual parishioners (`umat`), and sacrament history (`umat_sakramen`).
    4.  **Organization (`"org:<org_id>"`):**
        *   `org.RoleAdmin` (`"org:admin"`): manage organization profile, term periods (`org_periode`), officer positions (`org_jabatan`), members (`org_members`), invite links (`org_invites`), and organization events (`event`).
        *   `org.RoleMember` (`"org:member"`): view internal member directory, periods/positions, `private` organization events, and RSVP.

#### Launcher (`/`) and User Directory (`/users`) Visibility Matrix

| Caller Role | Menu Tiles on `/` (App Launcher) | Visible Scopes on `/users` |
| :--- | :--- | :--- |
| `user:super-admin` | `Tenant & Teritorial` (`/tenant`), `Klerus` (`/klerus`), `Organisasi`, `Kegiatan`, `Nyanyian`, `Asisten AI` (`/agent`), `Pengguna` (`/users`), `Pengaturan` (`/settings` -> `gerejawi`, `sipil`, `lookups`, `system`) | `Pengguna Global`, `Admin & Anggota Keuskupan`, `Admin & Anggota Paroki`, `Pengurus & Anggota Organisasi` |
| `tenant:keuskupan-admin` | `Tenant & Teritorial` (`/tenant`), `Klerus` (`/klerus`), `Organisasi`, `Kegiatan`, `Nyanyian`, `Asisten AI` (`/agent`), `Pengguna` (`/users`), `Pengaturan` (`/settings` -> `gerejawi`, `lookups`) | `Admin & Anggota Keuskupan`, `Admin & Anggota Paroki` *(within their keuskupan)* |
| `tenant:paroki-admin` | `Tenant & Teritorial` (`/tenant`), `Klerus` (`/klerus`), `Organisasi`, `Kegiatan`, `Liturgi`, `Nyanyian`, `Asisten AI` (`/agent`), `Pengguna` (`/users`), `Pengaturan` (`/settings` -> `lookups`) | `Admin & Anggota Paroki`, `Pengurus & Anggota Organisasi` |
| `org:admin` *(active in `activeParokiId`)* | `Klerus` (`/klerus`), `Organisasi`, `Kegiatan`, `Nyanyian`, `Asisten AI` (`/agent`), `Pengguna` (`/users`) | `Pengurus & Anggota Organisasi` |
| `org:member` / `user:user` | `Klerus` (`/klerus`), `Organisasi`, `Kegiatan`, `Liturgi`, `Nyanyian`, `Asisten AI` (`/agent`) | *(no access to `/users`)* |

### Errors and Edge Cases

*   Missing active tenant on tenant-scoped HTTP/MCP endpoints -> `400 TENANT_REQUIRED`.
*   Soft-deleting an entity still referenced downstream -> `409 <FEATURE>_IN_USE`.
*   Invalid IANA timezone (empty, `"Local"`, or unknown) -> `422 VALIDATION_ERROR`.
*   Invalid E.164 phone or malformed code/slug -> `422 VALIDATION_ERROR`.
*   Disabled user (`users.status = "disabled"`) -> `403 USER_DISABLED` on auth middleware and channel resolution.
*   Missing or short `APP_SECRET` (< 32 bytes) -> fatal startup error via `app.ValidateStartupEnv`.

## Alternatives Considered

### Alternative A: Implicit Domain Inheritance (`g2`) in Casbin

*   **Pros**: Fewer explicit role assignments needed when a super-admin or parish-admin inspects downstream resources.
*   **Cons**: Grants unintended God-mode access across dioceses, parishes, and sensitive parishioner records (`Buku Induk Data Umat`), violating least-privilege boundaries.
*   **Reason for Rejection**: Rejected by author: explicit per-feature roles via `authz.PermissionFeature` with zero `g2` inheritance enforce strict tenant and feature boundaries.

### Alternative B: Cross-Feature Ent Edges and Shared `*ent.Tx`

*   **Pros**: Allows single-query joins and single database transactions spanning multiple features.
*   **Cons**: Tightly couples feature schemas, breaks vertical feature isolation, and makes refactoring or extracting features difficult.
*   **Reason for Rejection**: Rejected by author: scalar UUID columns (`G3`), root-package facades, and idempotent sagas (`G7`) keep feature boundaries decoupled.

### Alternative C: Modal Dialogs and Slide-Over Drawers for CRUD Forms

*   **Pros**: Keeps the user visually anchored on a list view during quick edits.
*   **Cons**: Breaks browser back/forward navigation, cramps mobile viewports, and encourages overloaded multi-purpose screens.
*   **Reason for Rejection**: Rejected by author: dedicated full-page routes and multi-step wizards (IUI) provide predictable navigation and mobile-first ergonomics.

### Alternative D: Retaining the Browser PWA and Service Worker Layer

*   **Pros**: Requires no separate native binary packaging for desktop or mobile.
*   **Cons**: Causes multi-tenant cache drift, interrupts SSE streams, and suffers from unreliable iOS Web Push delivery.
*   **Reason for Rejection**: Rejected by author: native desktop and mobile UX is served by Tauri v2 ([tauri.md](./tauri.md)), while `mountSPA` serves immutable `/assets/*` and `no-cache` SPA routes.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: `APP_SECRET` (>= 32 bytes) is enforced at startup via `app.ValidateStartupEnv`. Sensitive fields (NIK, Civil KK numbers, document photos) use AES-256-GCM encryption at rest and HMAC-SHA256 blind indexing (`G10`), and are never exposed in search listings, MCP tools, or print summaries. Session and OTP secrets are stored strictly as SHA-256 hashes (`G9`) and compared in constant time. Centralized member management at `/users` prevents duplicated authorization paths.
*   **Performance & Latency**: Composite database indexes prefixed by `paroki_id` (`G5`) optimize multi-tenant queries; ParadeDB (`pg_search` BM25 + `pgvector` HNSW) accelerates full-text and vector search; static `/assets/*` are served with `Cache-Control: public, max-age=31536000, immutable`.
*   **Rollout & Rollback**: Schema changes use versioned Atlas migrations (`atlas.hcl`, `domus migrate`), and runtime settings hot-reload via `setting.Store` `OnChange` hooks without restarting the server.

--------------------------------------------------------------------------------

### Additional Resources

*   [Domus EGM Overview](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [API Response Standard](./api.md)
*   [Tauri v2 Native Client](./tauri.md)
*   [PWA (Superseded)](./pwa.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/mixin.go` and `ent/schema/*.go` (Implemented)

*   **Type / Scope**: Go Ent ORM Schemas and Mixins
*   **Proposed Changes**: Implements `IDMixin` (UUIDv7), `AuditMixin` (UTC timestamps + Ent Mutation Hook reading `authx.FromContext(ctx)`), `SoftDeleteMixin`, and all Primary, Child/Join/Ephemeral, and `CasbinRule` schemas per `G1`–`G3`.

#### 2. `internal/platform/{authx,authz,crypt,setting,mcpx}` (Implemented)

*   **Type / Scope**: Go Platform Infrastructure Packages
*   **Proposed Changes**: Implements `authx.Principal` and `RequireTenant` (`G5`), Casbin `PermissionFeature` write-through sync (`G8`), AES-256-GCM + HKDF-SHA256 + HMAC-SHA256 encryption/blind indexing (`G10`), dynamic `setting.Store`, and `/mcp` `MCPFeature` registration.

#### 3. `internal/app/fiber.go`, `internal/app/feature.go`, and `cmd/domus/serve.go` (Implemented)

*   **Type / Scope**: Go Application Wiring and SPA Serving
*   **Proposed Changes**: Enforces `app.ValidateStartupEnv`, mounts `app.Feature` groups, serves `/assets/*` immutable and SPA routes `no-cache` via `mountSPA`, and wires Atlas migrations.

#### 4. `ui/app/features/settings/{model.ts,routes.ts}` and `ui/app/features/tenant/routes.ts` (Implemented)

*   **Type / Scope**: TypeScript Frontend Hub Navigation
*   **Proposed Changes**: Exposes the 4 role-aware `/settings` hubs (`gerejawi`, `sipil`, `lookups`, `system` including `/settings/system/s3`) and the separate `/tenant/profile` hub.

#### 5. `ui/app/shared/platform/` and `ui/app/features/user/components/{DeviceNotificationCard,ServerUrlSwitcher}.tsx` (Implemented)

*   **Type / Scope**: TypeScript Cross-Platform Shell and User Settings UI
*   **Proposed Changes**: Implements `isTauri()`, `getPlatform()`, `authStorage.ts`, `serverUrl.ts`, `DeviceNotificationCard.tsx`, and `ServerUrlSwitcher.tsx` following IUI and mobile touch ergonomics.

### Verification Plan

*   **Compilation/Build**: `go build ./...` and `bun --cwd ui run build`.
*   **Unit Tests**: `go test ./internal/platform/... ./internal/app/...` and `bun --cwd ui test`.
*   **E2E/Integration**: Verify Ent mixin hooks, Casbin write-through role sync, `400 TENANT_REQUIRED` / `409 *_IN_USE` / `403 USER_DISABLED` enforcement, `/settings` hub visibility per role, and `mountSPA` cache headers.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
