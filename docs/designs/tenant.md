# Tenant (`tenant`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Tenant (`tenant`) feature manages active multi-tenant workspaces (onboarded tenants), tenant membership and admin delegation, and internal parish territorial hierarchy in Domus. Ecclesiastical macro directory data (`Keuskupan`, `Kevikepan`, `Paroki`) remains in [Reference (`ref`)](ref.md) as the public catalog SSoT, while the `tenant` feature owns:
1.  **`Tenant` (`tenants`)**: Active workspaces with `scope_type`: `'keuskupan' | 'paroki'` referencing `keuskupan_id` / `paroki_id` from `ref`, storing `status`, `timezone`, `logo_url`, `kop_surat`, and `settings` JSONB.
2.  **`TenantMember` (`tenant_members`)**: Membership and role delegation at both `keuskupan` and `paroki` levels, syncing Casbin roles `tenant:keuskupan-admin`, `tenant:paroki-admin`, `umat:admin`, and `liturgi:admin`.
3.  **Internal Parish Territories (`wilayah` -> `lingkungan`)**: `Wilayah`/`Stasi` and `Lingkungan` subdivisions within an active `paroki` tenant.

## The Problem

Not every diocese or parish listed in the public ecclesiastical catalog is an active Domus workspace. Onboarding active workspaces requires operational attributes (`timezone`, `logo_url`, `kop_surat`, `settings`, `status`), tiered role delegation across diocese and parish levels, and internal parish subdivisions (`wilayah` and `lingkungan`). Separating these concerns into `internal/tenant` keeps the public catalog clean while enforcing strict parish-level operational isolation (`G5`) and least-privilege domain boundaries (`G8`).

## Goals

*   Manage active `keuskupan` and `paroki` workspaces (`tenants`) separated from `ref.paroki`, hydrated with directory summaries from `internal/ref`.
*   Replace legacy `ref:paroki-admin` with `tenant:paroki-admin` across all features and introduce `tenant:keuskupan-admin` (`"keuskupan:<id>"`) for diocese-level onboarding and delegation via `tenant_members`.
*   Support dual-level tenant context on `authx.Principal` (`ParokiID`, `KeuskupanID *uuid.UUID`, `authx.RequireTenant`, `authx.RequireKeuskupan`) via `X-Keuskupan-Id` and `X-Paroki-Id` headers and session/user defaults.
*   Provide CRUD and exact-match `filter.kode` search for internal parish territories (`wilayah` and `lingkungan`), Inductive UI routes under `/tenant*`, and MCP tools `tenant_get_current`, `tenant_list_wilayah`, and `tenant_list_lingkungan`.

## Non-Goals

*   Owning the ecclesiastical macro directory (`keuskupan`, `kevikepan`, `paroki`), civil regions, or `lookups`, which remain in `internal/ref`.
*   Replacing `paroki_id` scoping on downstream operational tables (`organizations`, `events`, `liturgi_*`, `keluarga`, `umat`) with a polymorphic `tenant_id` (`G5`).
*   Granting `tenant:keuskupan-admin` or `tenant:paroki-admin` implicit bypass (God-mode) into internal `org`, `event`, `liturgi`, or `umat` PII registry data without holding the respective feature role (`G8`).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Onboarding and Configuring a Diocese or Parish Tenant

*   **Given**: A `user:super-admin` (for `keuskupan` or `paroki` tenants) or a `tenant:keuskupan-admin` (for `paroki` tenants under their diocese), with target directory entries already present in `ref`.
*   **When**: The admin onboards a tenant via `POST /api/tenant/tenants` (or `/tenant/new`) and updates operational settings (`timezone`, `logoUrl`, `kopSurat`, `settings`, `status`) via `PATCH /api/tenant/tenants/:id` or `PATCH /api/tenant/current`.
*   **Then**: `ref.GetKeuskupan` and `ref.GetParoki` validate the reference IDs and `paroki.KeuskupanID == keuskupanID`; `timezone` is validated via `time.LoadLocation` (default `"Asia/Makassar"`); duplicate active onboarding returns `409 TENANT_ALREADY_EXISTS`; and `DELETE /api/tenant/tenants/:id` blocks soft-deletion with `409 TENANT_IN_USE` when active downstream records exist.

### CUJ 2: Tenant Membership and Multi-Role Delegation

*   **Given**: An active `keuskupan` or `paroki` tenant and an authorized administrator (`user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`, or `umat:admin`/`liturgi:admin` for their respective domain role).
*   **When**: The admin adds, updates, or removes a member via `/api/tenant/tenants/:id/members` (or `/users/:id/keuskupan/new`, `/users/:id/paroki/new`).
*   **Then**: `tenant_members` syncs write-through to Casbin (`tenant:keuskupan-admin` on `"keuskupan:<keuskupan_id>"`; `tenant:paroki-admin`, `umat:admin`, `liturgi:admin` on `"paroki:<paroki_id>"`); enabling `umat_admin` or `liturgi_admin` on a `keuskupan` tenant returns `422 VALIDATION_ERROR`; and removing or demoting the sole remaining admin returns `409 TENANT_LAST_ADMIN_REQUIRED`.

### CUJ 3: Internal Parish Territory Management (`wilayah` and `lingkungan`)

*   **Given**: An authenticated user with an active `paroki` tenant context (`RequireTenant`).
*   **When**: An authorized admin manages `Wilayah`/`Stasi` and `Lingkungan` via `/api/tenant/{wilayah,lingkungan}` (or `/tenant/wilayah`, `/tenant/lingkungan`), or searches using exact-match `filter.kode`.
*   **Then**: Codes remain unique per `(paroki_id, kode)` (`409 TENANT_CODE_CONFLICT`); `POST /api/tenant/{wilayah,lingkungan}/search` resolves exact-match `filter.kode` in `O(1)`; and deleting a `Wilayah` or `Lingkungan` referenced by active child `Lingkungan`, `organizations`, `keluarga`, or `umat` records returns `409 TENANT_IN_USE`.

### CUJ 4: AI Agent Tenant and Territory Inspection via MCP

*   **Given**: An authenticated AI agent caller with active tenant context.
*   **When**: The agent invokes `tenant_get_current`, `tenant_list_wilayah`, or `tenant_list_lingkungan`.
*   **Then**: Tools enforce `PermManage:read` or `PermTeritorial:read` + `RequireTenant` and return the active tenant profile or parish territorial listings.

## Technical Plan (Architecture)

### Data Model and State

*   **`tenants`** (`ent/schema/tenant.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields (DB / JSON):
        *   `scope_type` (`scopeType`, `enum`: `'keuskupan' | 'paroki'`, default `'paroki'`)
        *   `keuskupan_id` (`keuskupanId`, `uuid.UUID`, cross-feature scalar referencing `ref.Keuskupan`)
        *   `paroki_id` (`parokiId`, `*uuid.UUID`, cross-feature scalar referencing `ref.Paroki`, `NULL` when `scope_type = 'keuskupan'`)
        *   `status` (`status`, `enum`: `'active' | 'suspended'`, default `'active'`)
        *   `timezone` (`timezone`, `string`, IANA identifier, default `"Asia/Makassar"`)
        *   `logo_url` (`logoUrl`, `*string`)
        *   `kop_surat` (`kopSurat`, `*string`)
        *   `settings` (`settings`, `map[string]any` JSONB, optional)
    *   Intra-feature edge: `members` -> `TenantMember`.
    *   Indexes: `(keuskupan_id, scope_type)`, `(paroki_id)`, `(status)`, partial unique `idx_tenants_keuskupan_active_uniq` on `(keuskupan_id) WHERE scope_type = 'keuskupan' AND deleted_at IS NULL`, partial unique `idx_tenants_paroki_active_uniq` on `(paroki_id) WHERE scope_type = 'paroki' AND deleted_at IS NULL`.
    *   State transitions: `active` <-> `suspended` (via `PATCH /api/tenant/tenants/:id`), plus soft-delete (`deleted_at = NOW()`).
*   **`tenant_members`** (`ent/schema/tenant_member.go`, `IDMixin` + `AuditMixin`, hard-delete join row replacing `paroki_members`):
    *   Fields (DB / JSON):
        *   `tenant_id` (`tenantId`, `uuid.UUID`, intra-feature edge to `Tenant`)
        *   `user_id` (`userId`, `uuid.UUID`, cross-feature scalar referencing `users.id`)
        *   `role` (`role`, `enum`: `'admin' | 'member'`, default `'member'`)
        *   `umat_admin` (`umatAdmin`, `bool`, default `false` — valid only for `scope_type = 'paroki'`)
        *   `liturgi_admin` (`liturgiAdmin`, `bool`, default `false` — valid only for `scope_type = 'paroki'`)
    *   Intra-feature edge: `tenant` -> `Tenant` (required).
    *   Indexes: `(tenant_id, user_id)` unique, `(user_id)`.
*   **`wilayah`** (`ent/schema/wilayah.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields (DB / JSON): `paroki_id` (`parokiId`, `uuid.UUID`, cross-feature scalar referencing `ref.Paroki`), `jenis` (`jenis`, `enum`: `'wilayah' | 'stasi'`, default `'wilayah'`), `kode` (`kode`, `string`, non-empty), `nama` (`nama`, `string`, non-empty), `koordinator` (`koordinator`, `*string`), `telepon_koordinator` (`teleponKoordinator`, `*string`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edge: `lingkungan` -> `Lingkungan`.
    *   Indexes: `(paroki_id, kode)` unique, `(paroki_id, jenis, active)`.
*   **`lingkungan`** (`ent/schema/lingkungan.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields (DB / JSON): `paroki_id` (`parokiId`, `uuid.UUID`, cross-feature scalar referencing `ref.Paroki`), `wilayah_id` (`wilayahId`, `uuid.UUID`, required), `kode` (`kode`, `string`, non-empty), `nama` (`nama`, `string`, non-empty), `pelindung` (`pelindung`, `*string`), `ketua` (`ketua`, `*string`), `telepon_ketua` (`teleponKetua`, `*string`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edge: `wilayah` -> `Wilayah` (required).
    *   Indexes: `(paroki_id, kode)` unique, `(paroki_id, wilayah_id, active)`.
*   **Multi-Tenant Context on `authx.Principal`** (`internal/platform/authx/principal.go`):
    *   `Principal.ParokiID`: `uuid.UUID` (resolved from header `X-Paroki-Id`, `UserSession.active_paroki_id`, or fallback `User.default_paroki_id`).
    *   `Principal.KeuskupanID`: `*uuid.UUID` (resolved from header `X-Keuskupan-Id`, `UserSession.active_keuskupan_id`, derived from `ref.Paroki.keuskupan_id` when `ParokiID` is active, or fallback `User.default_keuskupan_id`).
    *   Helper `authx.RequireTenant(ctx context.Context) (Principal, error)` enforces `Principal.ParokiID != uuid.Nil` (`400 TENANT_REQUIRED`).
    *   Fiber middleware `authx.RequireKeuskupan(c fiber.Ctx) error` enforces `Principal.HasKeuskupan()` (`KeuskupanID != nil && *KeuskupanID != uuid.Nil`; otherwise returns `400 TENANT_REQUIRED`).

### HTTP Endpoints (`internal/tenant/handler/handler.go`)

All routes under `/api/tenant/*` are protected by `AuthenticateMiddleware` + `RequireAuth` and enforce strict JSON decoding.

*   **Active Tenant (`/api/tenant/current`):**
    *   `GET /api/tenant/current` (`200`, `tenant:manage:read`) — reads the active `Paroki` tenant operational profile (or active `Keuskupan` tenant when in a `keuskupan` context), hydrated from `ref`.
    *   `PATCH /api/tenant/current` (`200`) — updates operational settings (`timezone`, `logoUrl`, `kopSurat`, `settings`) of the active tenant according to role authorization.
*   **Tenant Management (`/api/tenant/tenants`):**
    *   `POST /api/tenant/tenants/search` (`200`, `tenant:manage:read`; filters `scopeType`, `keuskupanId`, `parokiId`, `status`, cursor pagination)
    *   `GET /api/tenant/tenants/:id` (`200`, `tenant:manage:read`) — tenant details hydrated with `ref` directory summary (`kode`, `nama`, `keuskupanNama`, `alamat`, `telepon`, `email`, `website`) and `canManage` flag.
    *   `POST /api/tenant/tenants` (`201`) — onboards a `keuskupan` tenant (`user:super-admin`) or `paroki` tenant (`user:super-admin` / `tenant:keuskupan-admin` of the parent `keuskupan`).
    *   `PATCH /api/tenant/tenants/:id` (`200`) — updates operational configuration or tenant `status`.
    *   `DELETE /api/tenant/tenants/:id` (`204`) — soft-deletes a tenant with `409 TENANT_IN_USE` guard.
*   **Tenant Membership (`/api/tenant/tenants/:id/members`):**
    *   `POST /api/tenant/tenants/:id/members/search` (`200`), `POST /api/tenant/tenants/:id/members` (`201`), `PATCH /api/tenant/tenants/:id/members/:userId` (`200`), `DELETE /api/tenant/tenants/:id/members/:userId` (`204`) — manages members and role delegation (`tenant:keuskupan-admin` on `keuskupan` tenants; `tenant:paroki-admin`, `umat:admin`, `liturgi:admin` on `paroki` tenants).
*   **Wilayah/Stasi & Lingkungan (`/api/tenant/{wilayah,lingkungan}`, `RequireTenant`):**
    *   `POST /api/tenant/wilayah/search` (`200`, `tenant:teritorial:read`; filters `jenis`, exact-match `kode`, `active`), `GET /api/tenant/wilayah/:id` (`200`), `POST /api/tenant/wilayah` (`201`), `PATCH /api/tenant/wilayah/:id` (`200`), `DELETE /api/tenant/wilayah/:id` (`204`).
    *   `POST /api/tenant/lingkungan/search` (`200`, `tenant:teritorial:read`; filters `wilayahId`, exact-match `kode`, `active`), `GET /api/tenant/lingkungan/:id` (`200`), `POST /api/tenant/lingkungan` (`201`), `PATCH /api/tenant/lingkungan/:id` (`200`), `DELETE /api/tenant/lingkungan/:id` (`204`).

### Casbin Roles and Permissions (`internal/tenant/tenant.go`)

*   **Registered roles (`RegisterRole`):**
    *   `tenant.RoleKeuskupanAdmin` (`"tenant:keuskupan-admin"`, scope `"keuskupan"`, domain `"keuskupan:<keuskupan_id>"`, display name `"Admin Keuskupan"`)
    *   `tenant.RoleParokiAdmin` (`"tenant:paroki-admin"`, scope `"paroki"`, domain `"paroki:<paroki_id>"`, display name `"Admin Paroki"`)
*   **Permissions (`RegisterPermissions` on `authz.DomainGlobal`):**
    *   `tenant:manage` (`PermManage`) — `read`: `user:super-admin`, `user:user`, `tenant:keuskupan-admin`, `tenant:paroki-admin`; `write`: `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`
    *   `tenant:teritorial` (`PermTeritorial`) — `read`: `user:super-admin`, `user:user`, `tenant:keuskupan-admin`, `tenant:paroki-admin`; `write`: `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`

### Cross-Feature Go Facade (`internal/tenant/tenant.go`)

*   **Re-exported read-only DTO types:** `Tenant`, `TenantMember`, `Wilayah`, `Lingkungan`
*   **Exported methods on `*Feature`:**
    *   `GetTenant(ctx, id) (*Tenant, error)`
    *   `GetTenantByKeuskupanID(ctx, keuskupanID) (*Tenant, error)`
    *   `GetTenantByParokiID(ctx, parokiID) (*Tenant, error)`
    *   `GetParokiTimezone(ctx, parokiID) (string, error)` (fallback `"Asia/Makassar"`)
    *   `ValidateWilayahInParoki(ctx, parokiID, wilayahID) (*Wilayah, error)`
    *   `ValidateLingkunganInParoki(ctx, parokiID, lingkunganID) (*Lingkungan, error)`
    *   `EnsureKeuskupanMember(ctx, keuskupanID, userID) (*TenantMember, error)`
    *   `IsKeuskupanMember(ctx, keuskupanID, userID) (bool, error)`
    *   `EnsureParokiTenantMember(ctx, parokiID, userID) (*TenantMember, error)`
    *   `HasParokiTenantMember(ctx, parokiID, userID) (bool, error)`
    *   `ListTenantMembers(ctx, p, tenantID, query, role, limit) ([]TenantMember, error)`
    *   `ListParokiTenantMembers(ctx, p, parokiID, query, role, limit) ([]user.ParokiTenantMemberItem, error)` (implements `user.ParokiTenantDirectory`)
    *   `HasActiveTenantForKeuskupan(ctx, keuskupanID) (bool, error)`
    *   `HasActiveTenantForParoki(ctx, parokiID) (bool, error)`

### MCP Tools (`internal/tenant/mcp.go`, `RegisterMCP`)

*   `tenant_get_current` — reads the caller's active `paroki` or `keuskupan` tenant profile (`PermManage:read`).
*   `tenant_list_wilayah` — lists `wilayah`/`stasi` in the active `paroki` (`PermTeritorial:read` + `RequireTenant`; filters `query`, `active`, `limit`).
*   `tenant_list_lingkungan` — lists `lingkungan` in the active `paroki` (`PermTeritorial:read` + `RequireTenant`; filters `wilayahId`, `query`, `active`, `limit`).

### UI Routes (`ui/app/features/tenant/routes.ts`)

*   `/tenant` (`TenantHubPage.tsx`) — "Tenant & Teritorial" hub (active tenant operational profile, managed tenants list, `Wilayah`/`Lingkungan` shortcuts, shortcut to `/klerus`).
*   `/tenant/new` (`TenantCreatePage.tsx`) — onboard a new tenant from the `ref` directory.
*   `/tenant/profile` (`TenantProfilePage.tsx`) and `/tenant/:tenantId` (`TenantDetailPage.tsx`) — read-first, edit-per-section view of operational tenant settings (`timezone`, `logoUrl`, `kopSurat`, `settings`, `status`).
*   `/tenant/wilayah` (`WilayahListPage.tsx`), `/tenant/wilayah/new`, `/tenant/wilayah/:id` (`WilayahFormPage.tsx`).
*   `/tenant/lingkungan` (`LingkunganListPage.tsx`), `/tenant/lingkungan/new`, `/tenant/lingkungan/:id` (`LingkunganFormPage.tsx`).
*   `Keuskupan` and `paroki` membership management is also integrated under `/users`, `/users/:id/keuskupan/new`, and `/users/:id/paroki/new` (`ui/app/features/user/routes.ts`).

### Behavior, Invariants, and Side Effects

*   **Cross-Feature `ref` Validation:** Onboarding a `Tenant` validates `keuskupan_id` via `ref.GetKeuskupan` and (for `scope_type = 'paroki'`) validates `paroki_id` via `ref.GetParoki` while enforcing `paroki.KeuskupanID == keuskupanID`.
*   **Timezone Validation (`G6`):** `timezone` is validated using `time.LoadLocation` (default `"Asia/Makassar"`).
*   **Write-Through Casbin Sync (`tenant_members`, `G8`):**
    *   `keuskupan` tenant: `role = 'admin'` syncs `tenant:keuskupan-admin` on domain `"keuskupan:<keuskupan_id>"`.
    *   `paroki` tenant: `role = 'admin'` syncs `tenant:paroki-admin` on `"paroki:<paroki_id>"`; `umat_admin = true` syncs `umat:admin`; `liturgi_admin = true` syncs `liturgi:admin`.
    *   Enabling `umat_admin` or `liturgi_admin` on a `scope_type = 'keuskupan'` tenant is rejected with `422 VALIDATION_ERROR`.
    *   Removing or demoting the last remaining admin on a tenant is rejected with `409 TENANT_LAST_ADMIN_REQUIRED`.
*   **Tiered Authorization:**
    *   Onboarding and changing `status` of a `keuskupan` tenant is restricted to `user:super-admin`.
    *   Onboarding and changing `status` of a `paroki` tenant is permitted for `user:super-admin` or `tenant:keuskupan-admin` of the parent `keuskupan`.
    *   `keuskupan` tenant members are managed by `user:super-admin` or `tenant:keuskupan-admin` of that `keuskupan`.
    *   `paroki` tenant members are managed by `user:super-admin`, `tenant:keuskupan-admin` of the parent `keuskupan`, `tenant:paroki-admin` of that `paroki`, as well as `umat:admin`/`liturgi:admin` for delegating their respective domain roles.
    *   Mutating `wilayah` and `lingkungan` is permitted for `user:super-admin`, `tenant:keuskupan-admin` of the parent `keuskupan`, and `tenant:paroki-admin` of the active `paroki`.
*   **Deletion Guards (`409 TENANT_IN_USE`):**
    *   A `keuskupan` `Tenant` cannot be deleted if any active `paroki` tenant exists under that `keuskupan_id`.
    *   A `paroki` `Tenant` cannot be deleted if it still has active `Wilayah`, `Lingkungan`, parish `lookups`, `organizations`, `events`, `liturgi_*`, `keluarga`, or `umat` records.
    *   A `Wilayah` cannot be deleted if it still has active `Lingkungan`, `organizations`, `keluarga`, or `umat` records.
    *   A `Lingkungan` cannot be deleted if it is still referenced by active `organizations`, `keluarga`, or `umat` records.

### Errors and Edge Cases

| HTTP | Error Code | Condition |
| --- | --- | --- |
| `400` | `TENANT_REQUIRED` | Active `paroki`/`keuskupan`-scoped endpoint called without a tenant context |
| `400` | `BAD_REQUEST` / `INVALID_CURSOR` | Invalid JSON payload or malformed cursor pagination token |
| `403` | `TENANT_FORBIDDEN` | Caller attempts to mutate a tenant, member, or territory outside their `keuskupan`/`paroki` authority |
| `403` | `TENANT_SUSPENDED` | Tenant workspace is in `suspended` status |
| `404` | `TENANT_NOT_FOUND` | Tenant not found or soft-deleted |
| `404` | `TENANT_MEMBER_NOT_FOUND` | Tenant member not found |
| `404` | `TENANT_WILAYAH_NOT_FOUND` | `Wilayah` not found in the active `paroki` |
| `404` | `TENANT_LINGKUNGAN_NOT_FOUND` | `Lingkungan` not found in the active `paroki` |
| `409` | `TENANT_ALREADY_EXISTS` | `Keuskupan` or `Paroki` is already onboarded as an active tenant |
| `409` | `TENANT_CODE_CONFLICT` | `Wilayah`/`Lingkungan` `kode` slug is already used within the same `paroki` |
| `409` | `TENANT_IN_USE` | Tenant, `Wilayah`, or `Lingkungan` is still referenced by active downstream records |
| `409` | `TENANT_MEMBER_ALREADY_EXISTS` | User is already a member of the same `tenant_id` |
| `409` | `TENANT_LAST_ADMIN_REQUIRED` | Attempt to remove or demote the sole remaining tenant admin |
| `422` | `VALIDATION_ERROR` | Invalid IANA `timezone`, `umatAdmin`/`liturgiAdmin` enabled on a `keuskupan` tenant, or missing required fields |

### Dependencies

*   **Upstream dependencies:** `internal/ref` (`Keuskupan`/`Paroki` validation and hydration), `internal/user` (auth middleware, `EnsureUser`, Casbin roles), `internal/platform/authx`, `internal/platform/authz`.
*   **Downstream consumers:** `internal/user` (`SetParokiTenantDirectory`), `internal/org` (`ValidateWilayahInParoki`, `ValidateLingkunganInParoki`, `EnsureParokiTenantMember`), `internal/umat` (`ValidateWilayahInParoki`, `ValidateLingkunganInParoki`), `internal/event` and `internal/liturgi` (`GetParokiTimezone`), `internal/klerus` (`RoleKeuskupanAdmin`, `RoleParokiAdmin`), `internal/agent` (MCP tools).

## Alternatives Considered

### Alternative A: Polymorphic `tenant_id` Across All Downstream Operational Tables

*   **Pros**: Unifies foreign keys under a single `tenant_id` column across `org`, `event`, `liturgi`, and `umat`.
*   **Cons**: Ambiguous scoping between `keuskupan` and `paroki` workspaces, breaks direct parish-level isolation invariants (`G5`), and complicates migration from existing `paroki_id` schemas.
*   **Reason for Rejection**: Rejected by author: `paroki_id` remains the operational isolation unit (`G5`), while `Keuskupan` acts as an aggregation level on domain `"keuskupan:<id>"` with no implicit bypass into internal parish data (`G8`).

### Alternative B: Storing Tenant Operational Settings on `ref.paroki` and Auto-Onboarding All Directory Parishes

*   **Pros**: Fewer tables and no explicit onboarding step when importing reference catalogs.
*   **Cons**: Mixes public geographic directory data with operational workspace settings and creates unused tenant rows for parishes that have no territorial or `umat` data.
*   **Reason for Rejection**: Rejected by author: directory data stays in `ref.{keuskupan,kevikepan,paroki}`, operational workspaces live in `tenants` with scalar UUIDs (`G3`), and `scraper` only auto-onboards parishes with territorial or `umat` data.

### Alternative C: Centralizing All Reference, Tenant, and Member Screens Under `/settings`

*   **Pros**: Single top-level navigation entry for all administrative tasks.
*   **Cons**: Conflates global catalog administration with active workspace settings and member role delegation.
*   **Reason for Rejection**: Rejected by author: reference directories stay under `/settings*`, active tenant and internal territorial management live under `/tenant*`, and `Keuskupan`/`Paroki` member administration is centralized under `/users`.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: Tiered Casbin authorization enforces strict domain scoping (`"keuskupan:<id>"` vs `"paroki:<id>"`) with write-through sync from `tenant_members` and no implicit God-mode into downstream PII or organizational features. Suspended tenants are blocked with `403 TENANT_SUSPENDED`.
*   **Performance & Latency**: Partial unique indexes (`idx_tenants_keuskupan_active_uniq`, `idx_tenants_paroki_active_uniq`) and unique `(paroki_id, kode)` indexes on `wilayah` and `lingkungan` support `O(1)` exact-match lookups and conflict detection.
*   **Rollout & Rollback**: `tenants`, `wilayah`, and `lingkungan` use `SoftDeleteMixin`; `tenant_members` is a hard-delete join row backed by last-admin protection (`409 TENANT_LAST_ADMIN_REQUIRED`).

--------------------------------------------------------------------------------

### Additional Resources

*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Engineering Guidelines Manual](../../EGM.md)
*   [Reference (`ref`)](ref.md)
*   [User (`user`)](user.md)
*   [Organization (`org`)](org.md)
*   [Data Umat (`umat`)](umat.md)
*   [Klerus (`klerus`)](klerus.md)
*   [AI Agent (`agent`)](agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/{tenant,tenant_member,wilayah,lingkungan}.go` (Implemented)

*   **Type / Scope**: Ent ORM Schemas
*   **Proposed Changes**: Define `tenants`, `tenant_members`, `wilayah`, and `lingkungan` schemas, partial unique active-tenant indexes, and intra-feature edges.

#### 2. `internal/platform/authx/principal.go` (Implemented)

*   **Type / Scope**: Go Auth Context Package
*   **Proposed Changes**: Provide `Principal.ParokiID`, `Principal.KeuskupanID`, `authx.RequireTenant`, and `authx.RequireKeuskupan` middleware.

#### 3. `internal/tenant/tenant.go` and `internal/tenant/mcp.go` (Implemented)

*   **Type / Scope**: Go Feature Facade, Casbin Registration, and MCP Tools
*   **Proposed Changes**: Register `tenant:keuskupan-admin` and `tenant:paroki-admin` roles, `tenant:manage` and `tenant:teritorial` permissions, cross-feature facade methods, and `tenant_get_current`, `tenant_list_wilayah`, `tenant_list_lingkungan` MCP tools.

#### 4. `internal/tenant/{handler,domain,service,repo}/*` (Implemented)

*   **Type / Scope**: Go HTTP Handlers, DTOs, Services, and Repositories
*   **Proposed Changes**: Implement `/api/tenant/*` endpoints, `ref` cross-feature validation and hydration, IANA timezone validation, write-through Casbin sync, exact-match `kode` search, and `409 TENANT_IN_USE` deletion guards.

#### 5. `ui/app/features/tenant/routes.ts` and `ui/app/features/tenant/pages/*` (Implemented)

*   **Type / Scope**: TypeScript React Frontend Routes and Pages
*   **Proposed Changes**: Implement `/tenant*` hub, onboarding, profile/detail, and `Wilayah`/`Lingkungan` pages, alongside `/users/:id/keuskupan/new` and `/users/:id/paroki/new` integration.

### Verification Plan

*   **Compilation/Build**: `pnpm --dir ui typecheck`
*   **Unit Tests**: `go test ./internal/tenant/...`
*   **E2E/Integration**: Verify tenant onboarding, `X-Keuskupan-Id`/`X-Paroki-Id` header switching, write-through Casbin sync, `409 TENANT_LAST_ADMIN_REQUIRED`, `409 TENANT_IN_USE`, and MCP tool enforcement.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
