# Organization (`org`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Organization (`org`) feature manages parish (`paroki`) organizations (`organizations`: Dewan Pastoral Paroki (`DPP`), Badan Gereja Katolik Paroki (`BGKP`), sections, categorical groups, `wilayah` (regions), `lingkungan` (neighborhood units), and communities), leadership terms (`org_periode`), hierarchical office trees per term (`org_jabatan`), binary (`org:admin` / `org:member`) application-access memberships (`org_members`), and custom or 8-character multi-use invite codes (`org_invites`) within a parish tenant.

## The Problem

Parishes coordinate dozens of pastoral councils, committees, sections, and territorial communities across rotating leadership terms. Without a dedicated organization domain, leadership rosters, term histories, office hierarchies, and scoped application access become conflated with global parish administration or unstructured spreadsheets. The `org` feature separates organizational governance and application access (`org:admin`, `org:member`) from parish-wide administration (`tenant:paroki-admin`) while delegating territory validation and parish membership to `internal/tenant`.

## Goals

*   Provide tenant-scoped CRUD and soft-delete for parish organizations (`organizations`) with active reference guards (`409 ORG_IN_USE`) and optional initial `org:admin` assignment without implicit cross-organization `org:admin` access on unjoined orgs.
*   Support non-overlapping leadership terms (`org_periode`) with an atomic single current term per organization and cycle-free hierarchical office trees (`org_jabatan`) synchronized across `user_id`, `umat_id` (parishioner record), and `nama` (display name).
*   Manage binary (`org:admin` / `org:member`) application-access memberships (`org_members`) with write-through Casbin synchronization on domain `"org:<org_id>"` and last-active-admin protection (`409 ORG_LAST_ADMIN_REQUIRED`).
*   Provide multi-use custom or auto-generated invite codes (`org_invites`) with global active uniqueness, reuse after expiry or revocation, and an idempotent redeem saga.
*   Expose 6 `org_*` Model Context Protocol (`MCP`) tools with RBAC enforcement and full-page UI routes (following Domus's Inductive UI pattern with `ConfirmDialog` and `InductiveDangerZone`) for organization, term, office, member, and invite lifecycle management.

## Non-Goals

*   Per-office Casbin roles for `org_jabatan` titles (application RBAC uses `org:admin` and `org:member` only).
*   Implicit `org:admin` access for `user:super-admin` inside organizations they have not joined, or implicit `org:admin` member/invite management for `tenant:paroki-admin` without explicit membership (though `tenant:paroki-admin` holds global `org:orgs` permissions to create/update/delete organizations, manage `org_periode`/`org_jabatan`, and appoint `org:admin`).
*   Single-use emailed invite queues.

## Open Questions

None.

--------------------------------------------------------------------------------

## Critical User Journeys (CUJs)

### CUJ 1: Organization Creation and Scoped Administration

*   **Given**: An authenticated user holding `tenant:paroki-admin` on an active parish tenant.
*   **When**: The user creates an organization via `POST /api/orgs` (or `/org/new`) with integer `code`, URL `slug`, and optional initial `org:admin` assignment, then attempts to manage or soft-delete the organization.
*   **Then**: The organization is created with unique `(paroki_id, code)` and `(paroki_id, slug)` and optional validated `wilayah_id`/`lingkungan_id`; `user:super-admin` receives no implicit `org:admin` access inside unjoined organizations; and `DELETE /api/orgs/:id` rejects soft-delete with `409 ORG_IN_USE` whenever active child orgs, non-deleted `org_periode`, active `events`, active `places`, `liturgi_bidang`, or `liturgi_petugas` on active events exist.

### CUJ 2: Leadership Term and Hierarchical Office Tree Management

*   **Given**: An active `org:admin` (or `tenant:paroki-admin`) managing an organization.
*   **When**: The admin creates leadership terms (`org_periode`) via `POST /api/orgs/:id/periode` and builds a parent-child office hierarchy (`org_jabatan`) via `POST /api/orgs/:id/jabatan`.
*   **Then**: Overlapping term date ranges are rejected with `409 ORG_PERIODE_OVERLAP`; at most one term per `org_id` holds `is_current = true` atomically (enforced by a partial unique index); `org_jabatan` rejects cycles within `(org_id, periode_id)` and resolves `user_id`, `umat_id`, and `nama`; concurrent multi-office holding is allowed; and deleting a term with active `org_jabatan` or an office with active child nodes returns `409 ORG_IN_USE`.

### CUJ 3: Membership Management and Self-Leave

*   **Given**: An organization with at least one active `org:admin` and optional `org:member` users.
*   **When**: An `org:admin` adds, updates, or removes members via `/api/orgs/:id/members` (or `OrgDetailPage`), or a member leaves voluntarily, or a non-member attempts to access org-scoped resources.
*   **Then**: `org_members` changes sync write-through to Casbin on `"org:<org_id>"`; removing or demoting the last active `org:admin` returns `409 ORG_LAST_ADMIN_REQUIRED`; `org:member` receives read-only access and can self-leave; and non-members receive `403 ORG_FORBIDDEN`.

### CUJ 4: Multi-Use Invite Creation and Idempotent Redemption

*   **Given**: An `org:admin` creates a custom (`^[a-z0-9][a-z0-9_-]{2,31}$`) or auto-generated 8-character invite code with TTL up to `168h` (default `24h`) and optional `max_uses`.
*   **When**: An authenticated or unauthenticated user previews `GET /api/orgs/invites/:code` (or `/org/join/:code`) and an authenticated user redeems `POST /api/orgs/invites/:code/redeem`.
*   **Then**: Active invite codes enforce global uniqueness (`409 ORG_INVITE_CODE_CONFLICT`) while allowing code reuse after expiration (`410 ORG_INVITE_EXPIRED`) or revocation (`410 ORG_INVITE_REVOKED`); redemption runs the idempotent saga (`user.EnsureUser` -> `tenant.EnsureParokiTenantMember` -> local `OrgMember`/`OrgInvite` tx -> Casbin sync -> session `active_paroki_id` switch) and rejects redemptions past `max_uses` with `409 ORG_INVITE_MAX_USES_REACHED`. Re-redeeming by an already-active member returns `200` without incrementing `used_count` (promoting to `org:admin` if the invite grants `admin`) and still re-runs Casbin sync and session switch.

### CUJ 5: AI Agent Organization Operations via MCP

*   **Given**: An authenticated AI agent caller invoking `org_*` MCP tools with an active parish tenant context (set via `authx.Principal.ParokiID` from session/token).
*   **When**: The agent calls any of the 6 registered tools (`org_list`, `org_create`, `org_list_jabatan`, `org_list_members`, `org_create_invite`, `org_redeem_invite`).
*   **Then**: Each tool enforces the same Casbin RBAC and domain invariants as the HTTP API.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

### Data Model and State

All tables embed shared mixins from `ent/schema/mixin.go`: `IDMixin` (UUID primary key), `AuditMixin` (`created_at`, `updated_at`, `created_by`, `updated_by`), and `SoftDeleteMixin` (`deleted_at`) where noted.

*   **`organizations`** (`ent/schema/organization.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields: `paroki_id`, `parent_id` (`*uuid.UUID`), `wilayah_id` (`*uuid.UUID`), `lingkungan_id` (`*uuid.UUID`), `kind` (`enum`: `dpp` | `bgkp` | `section` | `categorical` | `wilayah` | `lingkungan` | `community`, default `section`), `code` (`int`, positive), `slug` (`string`, non-empty), `name` (`string`), `description` (`*string`), `logo_s3_key` (`*string`), `cover_s3_key` (`*string`), `active` (`bool`, default `true`).
    *   Edges: `parent` <-> `children`, `periode` -> `OrgPeriode`, `jabatan` -> `OrgJabatan`, `members` -> `OrgMember`, `invites` -> `OrgInvite`.
    *   Indexes: `(paroki_id, code)` unique, `(paroki_id, slug)` unique, `(paroki_id, kind, active)`, `(paroki_id, parent_id)`, `(paroki_id, wilayah_id)`, `(paroki_id, lingkungan_id)`.
*   **`org_periode`** (`ent/schema/org_periode.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields: `paroki_id`, `org_id`, `kode` (term code), `nama` (term name), `tanggal_mulai` (start date `YYYY-MM-DD`), `tanggal_selesai` (end date `YYYY-MM-DD`), `status` (`open` | `closed`, default `open`), `is_current` (`bool`, default `false`).
    *   Indexes: `(org_id, kode)` unique, `(org_id, is_current)`, partial unique `(org_id) WHERE is_current = true AND deleted_at IS NULL`, `(paroki_id, org_id)`.
*   **`org_jabatan`** (`ent/schema/org_jabatan.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Fields: `paroki_id`, `org_id`, `periode_id`, `parent_id` (`*uuid.UUID`), `jabatan` (office title), `user_id` (`*uuid.UUID`), `umat_id` (`*uuid.UUID`), `nama` (holder display name), `start_date` (`*string`), `end_date` (`*string`), `urutan` (sort order `int`, default `0`), `active` (`bool`, default `true`).
    *   Indexes: `(org_id, periode_id, parent_id, urutan)`, `(org_id, periode_id, active)`, `(paroki_id, user_id)`, `(paroki_id, umat_id)`, `(paroki_id, org_id)`.
*   **`org_members`** (`ent/schema/org_member.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `paroki_id`, `org_id`, `user_id`, `role` (`admin` | `member`, default `member`), `status` (`active` | `inactive`, default `active`).
    *   Indexes: `(org_id, user_id)` unique, `(paroki_id, user_id)`, `(org_id, role, status)`.
*   **`org_invites`** (`ent/schema/org_invite.go`, `IDMixin` + `AuditMixin`, revocable):
    *   Fields: `paroki_id`, `org_id`, `code` (`string`), `role` (`admin` | `member`, default `member`), `max_uses` (`*int`), `used_count` (`int`, default `0`), `expires_at` (`time.Time`), `revoked_at` (`*time.Time`), `created_by` (`*uuid.UUID`, `Optional().Nillable()` via `AuditMixin`).
    *   Indexes: `(code)` non-unique, `(org_id, created_at)`, `(paroki_id, org_id)`. Note: `OrgInvitePreviewResponse.OrgCode` returns `orgRow.Slug`.

### HTTP Endpoints (`internal/org/handler`)

*   **Public / Invite Redeem**: `GET /api/orgs/invites/:code` (`200`), `POST /api/orgs/invites/:code/redeem` (`200`, `RequireAuth`).
*   **Organizations (`RequireAuth` + `RequireTenant`)**: `POST /api/orgs/search` (`200`), `GET /api/orgs/:id` (`200`), `POST /api/orgs` (`201`, `tenant:paroki-admin`), `PATCH /api/orgs/:id` (`200`, `org:admin` or `tenant:paroki-admin`), `DELETE /api/orgs/:id` (`204`, `tenant:paroki-admin`), `POST /api/orgs/:id/media/upload` (`201`, `org:admin` or `tenant:paroki-admin`; uploads JPEG/PNG/WebP `logo` or `cover` to `orgs/<org_id>/static/<kind><ext>`).
*   **Periode & Jabatan**: `POST /api/orgs/:id/periode/search`, `GET /api/orgs/:id/periode/:periodeId`, `POST /api/orgs/:id/periode`, `PATCH /api/orgs/:id/periode/:periodeId`, `DELETE /api/orgs/:id/periode/:periodeId`; `POST /api/orgs/:id/jabatan/search`, `GET /api/orgs/:id/jabatan/:jabatanId`, `POST /api/orgs/:id/jabatan`, `PATCH /api/orgs/:id/jabatan/:jabatanId`, `DELETE /api/orgs/:id/jabatan/:jabatanId`.
*   **Members & Invites**: `POST /api/orgs/:id/members/search`, `POST /api/orgs/:id/members`, `PATCH /api/orgs/:id/members/:userId`, `DELETE /api/orgs/:id/members/:userId`; `POST /api/orgs/:id/invites/search`, `POST /api/orgs/:id/invites`, `DELETE /api/orgs/:id/invites/:inviteId` (`org:admin` only).

### Go Facade, Casbin, MCP, and UI

*   **Go Facade (`internal/org/org.go`, `internal/org/config.go`)**: Exports `Organization`, `OrgPeriode`, `OrgJabatan`, `Member`, `Invite`, `InvitePreview`, `RoleAdmin` (`"org:admin"`), `RoleMember` (`"org:member"`), `PermOrgs`, `PermMembers`, `PermInvites`, `Option`, `WithUmat`, `WithTenant`, `New`, `Register`, `RegisterPermissions`, `RegisterMCP`, `GetConfig`, `GetOrganization`, `IsMember`, `IsAdmin`, `ListUserOrgs`, `HasActiveJabatanByUmat`, `ValidateInviteCode`, `RedeemInviteForUser`.
*   **Casbin (`RegisterPermissions`)**: Registers `org:admin` and `org:member` on domain `"org:<org_id>"` (`org:orgs`, `org:members`, `org:invites`), plus `user.RoleUser` (`org:orgs` read) and `tenant.RoleParokiAdmin` (`org:orgs` read & write) on `authz.DomainGlobal`.
*   **MCP Tools (`internal/org/mcp.go`)**: Registers 6 tools: `org_list`, `org_create`, `org_list_jabatan`, `org_list_members`, `org_create_invite`, `org_redeem_invite`.
*   **UI Routes**:
    *   Authenticated routes (`ui/app/features/org/routes.ts`): `/org` (`OrgsPage.tsx`), `/org/new` (`OrgCreatePage.tsx`), `/org/:orgId` (`OrgDetailPage.tsx`), `/org/:orgId/periode/{new,:periodeId/edit}` (`OrgPeriodeFormPage.tsx`), `/org/:orgId/periode/:periodeId/jabatan/{new,:jabatanId/edit}` (`OrgJabatanFormPage.tsx`), `/org/:orgId/invites/new` (`OrgInviteCreatePage.tsx`).
    *   Public invite routes (`ui/app/routes.ts`, outside `RequireAuth`): `/org/join`, `/org/join/:code` (`OrgJoinPage.tsx`).

### Behavior, Invariants, and Side Effects

*   **Tenant Delegation**: Territory validation and parish membership are delegated to `internal/tenant` (`ValidateWilayahInParoki`, `ValidateLingkunganInParoki`, `EnsureParokiTenantMember`) using `tenant:paroki-admin` (`tenant.RoleParokiAdmin`) and `TenantMember`.
*   **Delete Guards (`409 ORG_IN_USE`)**:
    *   `DELETE /api/orgs/:id` (`internal/org/service/org.go`, `internal/org/repo/org.go`) runs inside `WithTx` and rejects soft-delete when active child orgs, non-deleted `org_periode` (`HasOrgPeriode`), active `events`, active `places` (`placeFeature.IsOrgInUse`), `liturgi_bidang`, or `liturgi_petugas` on active events (via SQL `EXISTS`) exist.
    *   `DELETE /api/orgs/:id/periode/:periodeId` rejects if active `org_jabatan` rows exist; `DELETE /api/orgs/:id/jabatan/:jabatanId` rejects if active child `org_jabatan` nodes exist.
*   **Periode & Jabatan Rules**: Non-overlapping date ranges (`409 ORG_PERIODE_OVERLAP`), atomic single `is_current = true` per `org_id`, cycle-free `parent_id` within `(org_id, periode_id)`, and concurrent multi-office holding allowed. `user_id <-> umat_id <-> nama` resolution (`resolveJabatanPerson`): validates `user_id` and `umat_id` match if both given (`422 PERSON_MISMATCH`), resolves `umat_id` from `user_id` via `umat.GetByUserID` or `user_id` from `umatBasic.UserID`, and populates `nama` from explicit input -> `umatBasic.Nama` (when `umat_id` supplied without `user_id`) -> `userName` -> `umatBasic.Nama` (allowing name-only rows when neither ID is supplied).
*   **Membership & Invite Saga**: Write-through Casbin sync on `org_members`; last active `org:admin` protected (`409 ORG_LAST_ADMIN_REQUIRED`). Custom (`^[a-z0-9][a-z0-9_-]{2,31}$`) or 8-char `crypto/rand` invite codes are globally unique while `active` (`409 ORG_INVITE_CODE_CONFLICT`), max TTL `168h` (default `24h`). Redeem saga runs `user.EnsureUser` -> `tenant.EnsureParokiTenantMember` -> local `OrgMember`/`OrgInvite` tx -> Casbin sync -> switches session `active_paroki_id`.

### Errors and Edge Cases

*   `400 TENANT_REQUIRED`
*   `403 ORG_FORBIDDEN`
*   `404 ORG_NOT_FOUND` / `404 ORG_PERIODE_NOT_FOUND` / `404 ORG_JABATAN_NOT_FOUND` / `404 ORG_MEMBER_NOT_FOUND` / `404 ORG_INVITE_NOT_FOUND`
*   `409 ORG_CODE_CONFLICT` / `409 ORG_SLUG_CONFLICT` / `409 ORG_INVITE_CODE_CONFLICT` / `409 ORG_PERIODE_OVERLAP` / `409 ORG_IN_USE` / `409 ORG_MEMBER_ALREADY_EXISTS` / `409 ORG_LAST_ADMIN_REQUIRED` / `409 ORG_INVITE_MAX_USES_REACHED`
*   `410 ORG_INVITE_EXPIRED` / `410 ORG_INVITE_REVOKED`
*   `422 VALIDATION_ERROR`

### Dependencies

*   `internal/tenant`, `internal/user`, `internal/umat` (parishioner lookups for `org_jabatan`), `internal/ref` (paroki lookup for invite previews), `internal/event`, `internal/place`, & `internal/liturgi` (read-only Ent delete-guard checks).

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Per-Office Casbin Roles Derived from `org_jabatan` Titles

*   **Pros**: Could allow fine-grained RBAC rules tied directly to arbitrary organizational titles such as Chairperson, Secretary, or Treasurer.
*   **Cons**: Creates unbounded dynamic Casbin role proliferation per parish and term, complicates policy audits, and tightly couples organizational charts to application authorization.
*   **Reason for Rejection**: Application RBAC stays binary (`org:admin` and `org:member` only), while `org_jabatan` models organizational structure independently.

### Alternative B: Implicit `org:admin` Access for `user:super-admin` and `tenant:paroki-admin`

*   **Pros**: Allows parish or global administrators to inspect and mutate any organization's internal members and invites without explicit membership.
*   **Cons**: Violates least-privilege domain isolation (`org_members` as SSoT on `"org:<org_id>"`) and blurs accountability between tenant setup and internal organization administration.
*   **Reason for Rejection**: Administrators do not receive implicit `org:admin` privileges for member/invite self-service inside unjoined organizations; `tenant:paroki-admin` is scoped to org lifecycle, terms, offices, and appointing `org:admin`.

### Alternative C: Single-Use Emailed Invite Queues

*   **Pros**: Ties each invite strictly to a single recipient email address.
*   **Cons**: High friction for parish groups onboarding dozens of members via WhatsApp or in-person meetings, and requires email delivery infrastructure for every invite.
*   **Reason for Rejection**: Custom or 8-character multi-use invite codes with bounded TTL (`<= 168h`), optional `max_uses`, and revocation match parish onboarding workflows.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: All organization mutations enforce Casbin RBAC on `"org:<org_id>"` (or `authz.DomainGlobal` for org-level CRUD) and tenant isolation via `RequireAuth` + `RequireTenant`. Auto-generated invite codes use `crypto/rand`. Destructive UI actions require `ConfirmDialog` and `InductiveDangerZone`.
*   **Performance & Latency**: Composite unique and lookup indexes on `(paroki_id, code)`, `(paroki_id, slug)`, `(org_id, periode_id, parent_id, urutan)`, `(org_id, user_id)`, and `(code)` are defined for tenant-scoped lookups, keyset-paginated search, and ordered queries. `HasOrgEvents` and `SearchOrgMembers` push filters into SQL `EXISTS` subqueries to avoid unbounded `IN (...)` parameter lists.
*   **Rollout & Rollback**: Schema changes are managed via Ent (`ent/schema/`) and versioned SQL migrations (`migrations/`, generated manually prior to release). Soft-delete retains deleted records via `deleted_at` (`SoftDeleteMixin`) on `organizations`, `org_periode`, and `org_jabatan`, while `org_members` and `org_invites` are hard-deleted or revocable. Rollback reverts the binary and restores the pre-release SQL migration snapshot.

--------------------------------------------------------------------------------

## Risks & Mitigations

*   **Post-Commit Casbin Sync Split-Brain**: `WithTx` commits `org_members` / `org_invites` before `syncMemberCasbin`, `revokeMemberCasbin`, or `SwitchSessionParoki` executes. If Casbin sync fails after DB commit, `org_members` and `casbin_rules` can diverge. **Mitigation**: Keep `org_members` as SSoT; idempotent invite retry re-runs `syncMemberCasbin` and `SwitchSessionParoki` without incrementing `used_count`.
*   **Low-Probability `READ COMMITTED` Concurrency Races**: Overlap checks (`HasOverlappingOrgPeriode`), `guardNotLastOrgAdmin`, and active invite code uniqueness (`HasActiveOrgInviteByCode`) run under `READ COMMITTED` without parent-row locks. **Mitigation**: `org_periode` enforces single `is_current = true` per `org_id` via partial unique index `(org_id) WHERE is_current = true AND deleted_at IS NULL`; remaining admin operations are low-contention parish workflows.
*   **Delete-Guard & Search Scaling**: Unbounded `IN (...)` slices fail above 65,535 PostgreSQL bind parameters. **Mitigation**: `HasOrgEvents` and `SearchOrgMembers` use SQL `EXISTS` subqueries instead of loading IDs into Go memory.

--------------------------------------------------------------------------------

## Additional Resources

*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Engineering Guidelines Manual](../../EGM.md)
*   [User (`user`)](user.md)
*   [Tenant (`tenant`)](tenant.md)
*   [Umat (`umat`)](umat.md)
*   [Ref (`ref`)](ref.md)
*   [Event (`event`)](event.md)
*   [Liturgi (`liturgi`)](liturgi.md)
*   [AI Agent (`agent`)](agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. Ent ORM Schemas (Implemented)

*   `ent/schema/organization.go`, `ent/schema/org_periode.go`, `ent/schema/org_jabatan.go`, `ent/schema/org_member.go`, `ent/schema/org_invite.go`, `ent/schema/mixin.go`: Define `organizations`, `org_periode` (including partial unique index on `org_id WHERE is_current = true AND deleted_at IS NULL`), `org_jabatan`, `org_members`, and `org_invites` tables, shared mixins, intra-feature edges, and composite indexes. Regenerate via `mise run ent`.

#### 2. Go Feature Facade, Config, & Domain DTOs/Errors (Implemented)

*   `internal/org/org.go`, `internal/org/config.go`: Export DTOs, role/permission constants, `RegisterPermissions`, `RegisterMCP`, and cross-feature methods (`GetOrganization`, `IsMember`, `IsAdmin`, `ListUserOrgs`, `HasActiveJabatanByUmat`, `ValidateInviteCode`, `RedeemInviteForUser`).
*   `internal/org/domain/dto.go`, `internal/org/domain/errors.go`: Define all request/response DTOs and sentinel errors (`ErrOrgNotFound`, `ErrCodeConflict`, `ErrSlugConflict`, `ErrInUse`, `ErrLastAdminRequired`, `ErrInviteExpired`, `ErrInviteRevoked`, `ErrInviteMaxUsesReached`, etc.).

#### 3. Go Repositories, Services, & HTTP Handlers (Implemented)

*   `internal/org/repo/repo.go`, `internal/org/repo/org.go`, `internal/org/repo/periode.go`, `internal/org/repo/jabatan.go`, `internal/org/repo/member.go`, `internal/org/repo/invite.go`: Ent queries, `WithTx`, SQL `EXISTS` subqueries in `HasOrgEvents` and `SearchOrgMembers`.
*   `internal/org/service/service.go`, `internal/org/service/org.go`, `internal/org/service/periode.go`, `internal/org/service/jabatan.go`, `internal/org/service/member.go`, `internal/org/service/invite.go`: Business rules, territory/tenant delegation, transactional `DeleteOrganization` guards, overlap/cycle checks, `resolveJabatanPerson`, write-through Casbin sync, and idempotent invite redeem saga.
*   `internal/org/handler/handler.go`, `internal/org/handler/org.go`, `internal/org/handler/periode.go`, `internal/org/handler/jabatan.go`, `internal/org/handler/member.go`, `internal/org/handler/invite.go`: Thin Fiber v3 handlers + Swag annotations; regenerate `api/swagger.json` and `ui/app/shared/api/schema.d.ts` via `mise run api`.

#### 4. Go MCP Tool Registration (Implemented)

*   `internal/org/mcp.go`: Register 6 `org_*` MCP tools (`org_list`, `org_create`, `org_list_members`, `org_create_invite`, `org_redeem_invite`, `org_list_jabatan`) with RBAC enforcement.

#### 5. TypeScript React Frontend Routes, API Layer, & Pages (Implemented)

*   `ui/app/routes.ts`, `ui/app/features/org/routes.ts`, `ui/app/features/org/app.ts`, `ui/app/features/org/model.ts`: Register authenticated `/org/*` routes in feature routes and public `/org/join`, `/org/join/:code` routes in root `ui/app/routes.ts`.
*   `ui/app/features/org/api/keys.ts`, `ui/app/features/org/api/types.ts`, `ui/app/features/org/api/errors.ts`, `ui/app/features/org/api/queries.ts`, `ui/app/features/org/api/actions.ts`: TanStack Query key factory, OpenAPI type aliases, error map, query hooks, and mutation hooks.
*   `ui/app/features/org/pages/OrgsPage.tsx`, `ui/app/features/org/pages/OrgCreatePage.tsx`, `ui/app/features/org/pages/OrgDetailPage.tsx`, `ui/app/features/org/pages/OrgPeriodeFormPage.tsx`, `ui/app/features/org/pages/OrgJabatanFormPage.tsx`, `ui/app/features/org/pages/OrgInviteCreatePage.tsx`, `ui/app/features/org/pages/OrgJoinPage.tsx`: Inductive UI pages using `ConfirmDialog` and `InductiveDangerZone`.

### Verification Plan

*   **OpenAPI & Type Generation**: `mise run api`
*   **Backend QC & Unit/Integration Tests**: `mise run qc:api` and `go test -race ./internal/org/...` (`internal/org/org_test.go`, `internal/org/mcp_test.go` covering org CRUD, `409 ORG_IN_USE` delete guards, `org_periode` overlap & `is_current`, `org_jabatan` cycle & person sync, `409 ORG_LAST_ADMIN_REQUIRED`, invite create/preview/redeem/revoke/expiry, and all 6 MCP tools).
*   **Frontend QC & Unit Tests**: `mise run qc:ui`, `cd ui && bun run typecheck`, `bun test --cwd ui --pass-with-no-tests` (`ui/app/features/org/model.test.ts`).

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
