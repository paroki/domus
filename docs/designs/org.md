# Organization (`org`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Organization (`org`) feature manages parish organizations (`organizations`: DPP, BGKP, sections, categorical groups, wilayah, lingkungan, communities), leadership terms (`org_periode`), hierarchical office trees per term (`org_jabatan`), lean application-access memberships (`org_members`), and human-friendly multi-use invite codes (`org_invites`) within a parish tenant.

## The Problem

Parishes coordinate dozens of pastoral councils, committees, sections, and territorial communities across rotating leadership terms. Without a dedicated organization domain, leadership rosters, term histories, office hierarchies, and scoped application access become conflated with global parish administration or unstructured spreadsheets. The `org` feature separates organizational governance and application access (`org:admin`, `org:member`) from parish-wide administration (`tenant:paroki-admin`) while delegating territory validation and parish membership to `internal/tenant`.

## Goals

*   Provide tenant-scoped CRUD and soft-delete for parish organizations (`organizations`) with active reference guards (`409 ORG_IN_USE`) and initial `org:admin` assignment without implicit God-mode.
*   Support non-overlapping leadership terms (`org_periode`) with an atomic single current term per organization and cycle-free hierarchical office trees (`org_jabatan`) synchronized across `user_id`, `umat_id`, and `nama`.
*   Manage lean application-access memberships (`org_members`) with write-through Casbin synchronization on domain `"org:<org_id>"` and last-active-admin protection (`409 ORG_LAST_ADMIN_REQUIRED`).
*   Provide multi-use custom or auto-generated invite codes (`org_invites`) with global active uniqueness, reuse after expiry or revocation, and an idempotent redeem saga.
*   Expose all 11 `org_*` MCP tools with RBAC enforcement and Inductive UI routes for full organization, term, office, member, and invite lifecycle management.

## Non-Goals

*   Per-office Casbin roles for `org_jabatan` titles (application RBAC uses `org:admin` and `org:member` only).
*   Implicit God-mode for `tenant:paroki-admin` or `user:super-admin` inside organizations they have not joined.
*   Single-use emailed invite queues.

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Organization Creation and Scoped Administration

*   **Given**: An authenticated user holding `tenant:paroki-admin` on an active parish tenant.
*   **When**: The user creates an organization via `POST /api/orgs` (or `/org/new`) and assigns an initial `org:admin`, then attempts to manage or soft-delete the organization.
*   **Then**: The organization is created with unique `(paroki_id, code)` and optional validated `wilayah_id`/`lingkungan_id`; `tenant:paroki-admin` receives no implicit God-mode inside unjoined organizations; and `DELETE /api/orgs/:id` rejects soft-delete with `409 ORG_IN_USE` whenever active child orgs, non-deleted `org_periode`, active `events`, `liturgi_bidang`, or `liturgi_petugas` on active events exist.

### CUJ 2: Leadership Term and Hierarchical Office Tree Management

*   **Given**: An active `org:admin` managing an organization.
*   **When**: The admin creates leadership terms (`org_periode`) via `POST /api/orgs/:id/periode` and builds a parent-child office hierarchy (`org_jabatan`) via `POST /api/orgs/:id/jabatan`.
*   **Then**: Overlapping term date ranges are rejected with `409 ORG_PERIODE_OVERLAP`; at most one term per `org_id` holds `is_current = true` atomically; `org_jabatan` rejects cycles within `(org_id, periode_id)` and auto-syncs `user_id`, `umat_id`, and `nama`; concurrent multi-office holding is allowed; and deleting a term with active `org_jabatan` or an office with active child nodes returns `409 ORG_IN_USE`.

### CUJ 3: Lean Membership Management and Self-Leave

*   **Given**: An organization with at least one active `org:admin` and optional `org:member` users.
*   **When**: An `org:admin` adds, updates, or removes members via `/api/orgs/:id/members` (or `/users`), or a member leaves voluntarily, or a non-member attempts to access org resources.
*   **Then**: `org_members` changes sync write-through to Casbin on `"org:<org_id>"`; removing or demoting the last active `org:admin` returns `409 ORG_LAST_ADMIN_REQUIRED`; `org:member` receives read-only access and can self-leave; and non-members receive `403 ORG_FORBIDDEN`.

### CUJ 4: Multi-Use Invite Creation and Idempotent Redemption

*   **Given**: An `org:admin` creates a custom (`^[a-z0-9][a-z0-9_-]{2,31}$`) or auto-generated 8-character invite code with TTL up to `168h` (default `24h`) and optional `max_uses`.
*   **When**: An authenticated user previews `GET /api/orgs/invites/:code` and redeems `POST /api/orgs/invites/:code/redeem` (or visits `/org/join/:code`).
*   **Then**: Active invite codes enforce global uniqueness (`409 ORG_INVITE_CODE_CONFLICT`) while allowing code reuse after expiration (`410 ORG_INVITE_EXPIRED`) or revocation (`410 ORG_INVITE_REVOKED`); redemption runs the idempotent saga (`user.EnsureUser` -> `tenant.EnsureParokiTenantMember` -> local `OrgMember`/`OrgInvite` transaction -> Casbin sync -> session `active_paroki_id` switch) and rejects redemptions past `max_uses` with `409 ORG_INVITE_MAX_USES_REACHED`.

### CUJ 5: AI Agent Organization Operations via MCP

*   **Given**: An authenticated AI agent caller invoking `org_*` MCP tools with an active parish tenant context.
*   **When**: The agent calls any of the 11 registered tools (`org_list`, `org_get`, `org_create`, `org_list_periode`, `org_list_jabatan`, `org_set_jabatan`, `org_list_members`, `org_update_member`, `org_create_invite`, `org_revoke_invite`, `org_redeem_invite`).
*   **Then**: Each tool enforces the same Casbin RBAC and domain invariants as the HTTP API.

## Technical Plan (Architecture)

### Data Model and State

*   **`organizations`** (`ent/schema/organization.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields: `paroki_id`, `parent_id` (`*uuid.UUID`), `wilayah_id` (`*uuid.UUID`), `lingkungan_id` (`*uuid.UUID`), `kind` (`enum`: `dpp` | `bgkp` | `section` | `categorical` | `wilayah` | `lingkungan` | `community`, default `section`), `code` (`string`), `name` (`string`), `description` (`*string`), `active` (`bool`, default `true`).
    *   Edges: `parent` <-> `children`, `periode` -> `OrgPeriode`, `jabatan` -> `OrgJabatan`, `members` -> `OrgMember`, `invites` -> `OrgInvite`.
    *   Indexes: `(paroki_id, code)` unique, `(paroki_id, kind, active)`, `(paroki_id, parent_id)`, `(paroki_id, wilayah_id)`, `(paroki_id, lingkungan_id)`.
*   **`org_periode`** (`ent/schema/org_periode.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields: `paroki_id`, `org_id`, `kode`, `nama`, `tanggal_mulai` (`YYYY-MM-DD`), `tanggal_selesai` (`YYYY-MM-DD`), `status` (`open` | `closed`, default `open`), `is_current` (`bool`, default `false`).
    *   Indexes: `(org_id, kode)` unique, `(org_id, is_current)`, `(paroki_id, org_id)`.
*   **`org_jabatan`** (`ent/schema/org_jabatan.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields: `paroki_id`, `org_id`, `periode_id`, `parent_id` (`*uuid.UUID`), `jabatan` (`string`), `user_id` (`*uuid.UUID`), `umat_id` (`*uuid.UUID`), `nama` (`*string`), `start_date` (`*string`), `end_date` (`*string`), `urutan` (`int`, default `0`), `active` (`bool`, default `true`).
    *   Indexes: `(org_id, periode_id, parent_id, urutan)`, `(org_id, periode_id, active)`, `(paroki_id, user_id)`, `(paroki_id, umat_id)`, `(paroki_id, org_id)`.
*   **`org_members`** (`ent/schema/org_member.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `paroki_id`, `org_id`, `user_id`, `role` (`admin` | `member`, default `member`), `status` (`active` | `inactive`, default `active`).
    *   Indexes: `(org_id, user_id)` unique, `(paroki_id, user_id)`, `(org_id, role, status)`.
*   **`org_invites`** (`ent/schema/org_invite.go`, `IDMixin` + `AuditMixin`, revocable):
    *   Fields: `paroki_id`, `org_id`, `code` (`string`), `role` (`admin` | `member`, default `member`), `max_uses` (`*int`), `used_count` (`int`, default `0`), `expires_at` (`time.Time`), `revoked_at` (`*time.Time`), `created_by` (`*uuid.UUID`, `Optional().Nillable()` via `AuditMixin` in `ent/schema/mixin.go`).
    *   Indexes: `(code)` non-unique, `(org_id, created_at)`, `(paroki_id, org_id)`.

### HTTP Endpoints (`internal/org/handler`)

*   **Public / Invite Redeem**: `GET /api/orgs/invites/:code` (`200`), `POST /api/orgs/invites/:code/redeem` (`200`, `RequireAuth`).
*   **Organizations (`RequireAuth` + `RequireTenant`)**: `POST /api/orgs/search` (`200`), `GET /api/orgs/:id` (`200`), `POST /api/orgs` (`201`, `tenant:paroki-admin`), `PATCH /api/orgs/:id` (`200`, `org:admin` or `tenant:paroki-admin`), `DELETE /api/orgs/:id` (`204`, `tenant:paroki-admin`).
*   **Periode & Jabatan**: `POST /api/orgs/:id/periode/search`, `GET /api/orgs/:id/periode/:periodeId`, `POST /api/orgs/:id/periode`, `PATCH /api/orgs/:id/periode/:periodeId`, `DELETE /api/orgs/:id/periode/:periodeId`; `POST /api/orgs/:id/jabatan/search`, `GET /api/orgs/:id/jabatan/:jabatanId`, `POST /api/orgs/:id/jabatan`, `PATCH /api/orgs/:id/jabatan/:jabatanId`, `DELETE /api/orgs/:id/jabatan/:jabatanId`.
*   **Members & Invites**: `POST /api/orgs/:id/members/search`, `POST /api/orgs/:id/members`, `PATCH /api/orgs/:id/members/:userId`, `DELETE /api/orgs/:id/members/:userId`; `POST /api/orgs/:id/invites/search`, `POST /api/orgs/:id/invites`, `DELETE /api/orgs/:id/invites/:inviteId` (`org:admin` only).

### Go Facade, Casbin, MCP, and UI

*   **Go Facade (`internal/org/org.go`)**: Exports `Organization`, `OrgPeriode`, `OrgJabatan`, `Member`, `Invite`, `InvitePreview`, `RoleAdmin` (`"org:admin"`), `RoleMember` (`"org:member"`), `GetOrganization`, `IsMember`, `IsAdmin`, `ListUserOrgs`, `ValidateInviteCode`, `RedeemInviteForUser`.
*   **Casbin (`RegisterPermissions`)**: `org:admin`, `org:member` on domain `"org:<org_id>"`; permissions `org:orgs`, `org:members`, `org:invites`.
*   **MCP Tools (`internal/org/mcp.go`)**: `org_list`, `org_get`, `org_create`, `org_list_periode`, `org_list_jabatan`, `org_set_jabatan`, `org_list_members`, `org_update_member`, `org_create_invite`, `org_revoke_invite`, `org_redeem_invite`.
*   **UI Routes (`ui/app/features/org/routes.ts`)**: `/org` (`OrgsPage.tsx`), `/org/new` (`OrgCreatePage.tsx`), `/org/:orgId` (`OrgDetailPage.tsx`), `/org/:orgId/periode/{new,:periodeId/edit}` (`OrgPeriodeFormPage.tsx`), `/org/:orgId/periode/:periodeId/jabatan/{new,:jabatanId/edit}` (`OrgJabatanFormPage.tsx`), `/org/:orgId/invites/new` (`OrgInviteCreatePage.tsx`), `/org/join`, `/org/join/:code` (`OrgJoinPage.tsx`).

### Behavior, Invariants, and Side Effects

*   **Tenant Delegation**: Territory validation and parish membership are delegated to `internal/tenant` (`ValidateWilayahInParoki`, `ValidateLingkunganInParoki`, `EnsureParokiTenantMember`) using `tenant:paroki-admin` (`tenant.RoleParokiAdmin`) and `TenantMember`.
*   **Delete Guards (`409 ORG_IN_USE`)**:
    *   `DELETE /api/orgs/:id` (`internal/org/service/org.go`, `internal/org/repo/org.go`) rejects soft-delete when active child orgs, non-deleted `org_periode` (`HasOrgPeriode`), active `events`, `liturgi_bidang`, or `liturgi_petugas` (on active events) exist.
    *   `DELETE /api/orgs/:id/periode/:periodeId` rejects if active `org_jabatan` rows exist; `DELETE /api/orgs/:id/jabatan/:jabatanId` rejects if active child `org_jabatan` nodes exist.
*   **Periode & Jabatan Rules**: Non-overlapping date ranges (`409 ORG_PERIODE_OVERLAP`), atomic single `is_current = true` per `org_id`, cycle-free `parent_id` within `(org_id, periode_id)`, auto-sync between `user_id` <-> `umat_id` <-> `nama`, and concurrent multi-office holding allowed.
*   **Membership & Invite Saga**: Write-through Casbin sync on `org_members`; last active `org:admin` protected (`409 ORG_LAST_ADMIN_REQUIRED`). Custom (`^[a-z0-9][a-z0-9_-]{2,31}$`) or 8-char `crypto/rand` invite codes are globally unique while `active` (`409 ORG_INVITE_CODE_CONFLICT`), max TTL `168h` (default `24h`). Redeem saga runs `user.EnsureUser` -> `tenant.EnsureParokiTenantMember` -> local `OrgMember`/`OrgInvite` tx -> Casbin sync -> switches session `active_paroki_id`.

### Errors and Edge Cases

*   `400 TENANT_REQUIRED`
*   `403 ORG_FORBIDDEN`
*   `404 ORG_NOT_FOUND` / `404 ORG_PERIODE_NOT_FOUND` / `404 ORG_JABATAN_NOT_FOUND` / `404 ORG_MEMBER_NOT_FOUND` / `404 ORG_INVITE_NOT_FOUND`
*   `409 ORG_CODE_CONFLICT` / `409 ORG_INVITE_CODE_CONFLICT` / `409 ORG_PERIODE_OVERLAP` / `409 ORG_IN_USE` / `409 ORG_MEMBER_ALREADY_EXISTS` / `409 ORG_LAST_ADMIN_REQUIRED` / `409 ORG_INVITE_MAX_USES_REACHED`
*   `410 ORG_INVITE_EXPIRED` / `410 ORG_INVITE_REVOKED`
*   `422 VALIDATION_ERROR`

### Dependencies

*   `internal/tenant`, `internal/user`, `internal/umat`, `internal/ref`, `internal/event`, `internal/liturgi`.

## Alternatives Considered

### Alternative A: Per-Office Casbin Roles Derived from `org_jabatan` Titles

*   **Pros**: Could allow fine-grained RBAC rules tied directly to arbitrary organizational titles such as Chairperson, Secretary, or Treasurer.
*   **Cons**: Creates unbounded dynamic Casbin role proliferation per parish and term, complicates policy audits, and tightly couples organizational charts to application authorization.
*   **Reason for Rejection**: Rejected by author: application RBAC stays lean with `org:admin` and `org:member` only, while `org_jabatan` models organizational structure independently.

### Alternative B: Implicit God-Mode for `tenant:paroki-admin` and `user:super-admin`

*   **Pros**: Allows parish or global administrators to inspect and mutate any organization's internal state without explicit membership.
*   **Cons**: Violates least-privilege domain isolation (`G8`) and blurs accountability between tenant setup and internal organization administration.
*   **Reason for Rejection**: Rejected by author: administrators do not receive implicit God-mode inside organizations they have not joined.

### Alternative C: Single-Use Emailed Invite Queues

*   **Pros**: Ties each invite strictly to a single recipient email address.
*   **Cons**: High friction for parish groups onboarding dozens of members via WhatsApp or in-person meetings, and requires email delivery infrastructure for every invite.
*   **Reason for Rejection**: Rejected by author: human-friendly multi-use invite codes with bounded TTL (`<= 168h`), optional `max_uses`, and revocation match parish onboarding workflows.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: All organization mutations enforce Casbin RBAC on `"org:<org_id>"` and tenant isolation via `RequireAuth` + `RequireTenant`. Auto-generated invite codes use `crypto/rand`. Destructive UI actions require `ConfirmDialog` and `InductiveDangerZone`.
*   **Performance & Latency**: Composite unique and lookup indexes on `(paroki_id, code)`, `(org_id, periode_id, parent_id, urutan)`, `(org_id, user_id)`, and `(code)` support indexed lookups and keyset search without full-table scans.
*   **Rollout & Rollback**: Schema changes are managed via Ent and Atlas migrations; soft-delete (`SoftDeleteMixin`) protects `organizations`, `org_periode`, and `org_jabatan` from accidental data loss while `org_members` and `org_invites` remain hard-deleted or revocable.

--------------------------------------------------------------------------------

### Additional Resources

*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Engineering Guidelines Manual](../../EGM.md)
*   [User (`user`)](user.md)
*   [Tenant (`tenant`)](tenant.md)
*   [Event (`event`)](event.md)
*   [Liturgi (`liturgi`)](liturgi.md)
*   [AI Agent (`agent`)](agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/{organization,org_periode,org_jabatan,org_member,org_invite}.go` (Implemented)

*   **Type / Scope**: Ent ORM Schemas
*   **Proposed Changes**: Define `organizations`, `org_periode`, `org_jabatan`, `org_members`, and `org_invites` tables, mixins, intra-feature edges, and composite indexes.

#### 2. `internal/org/org.go` (Implemented)

*   **Type / Scope**: Go Feature Facade and Casbin Registration
*   **Proposed Changes**: Export read-only DTOs, role constants (`RoleAdmin`, `RoleMember`), `RegisterPermissions`, and cross-feature methods (`GetOrganization`, `IsMember`, `IsAdmin`, `ListUserOrgs`, `ValidateInviteCode`, `RedeemInviteForUser`).

#### 3. `internal/org/handler/`, `internal/org/service/`, `internal/org/repo/org.go` (Implemented)

*   **Type / Scope**: Go HTTP Handlers, Services, and Repositories
*   **Proposed Changes**: Implement `/api/orgs/*` endpoints, territory and tenant delegation, delete guards (`409 ORG_IN_USE`), overlap/cycle checks, `user_id` <-> `umat_id` <-> `nama` synchronization, write-through Casbin sync, and the idempotent invite redeem saga.

#### 4. `internal/org/mcp.go` (Implemented)

*   **Type / Scope**: Go MCP Tool Registration
*   **Proposed Changes**: Register all 11 `org_*` MCP tools with RBAC enforcement.

#### 5. `ui/app/features/org/routes.ts` and `ui/app/features/org/pages/*` (Implemented)

*   **Type / Scope**: TypeScript React Frontend Routes and Pages
*   **Proposed Changes**: Implement Inductive UI pages (`OrgsPage.tsx`, `OrgCreatePage.tsx`, `OrgDetailPage.tsx`, `OrgPeriodeFormPage.tsx`, `OrgJabatanFormPage.tsx`, `OrgInviteCreatePage.tsx`, `OrgJoinPage.tsx`) using `ConfirmDialog` and `InductiveDangerZone`.

### Verification Plan

*   **Compilation/Build**: `cd ui && bun run typecheck`
*   **Unit Tests**: `go test ./internal/org/...` and `cd ui && bun run test`
*   **E2E/Integration**: End-to-end verification of `/org/*` routes, invite redemption saga, delete guards (`409 ORG_IN_USE`), and MCP RBAC enforcement.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
