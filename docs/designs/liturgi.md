# Liturgi (`liturgi`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Liturgi (`liturgi`) feature manages parish liturgy celebrations (Sunday and Feast Day Masses backed by parish-wide `events` with `org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`), six liturgy ministry fields (`liturgi_bidang`: `lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`), officer assignments, confirmations, and substitutions (`liturgi_petugas`), celebration song lists (`liturgi_lagu` linked optionally to [Cantus (`cantus`)](./cantus.md)), and instant plus scheduled officer notifications.

## The Problem

Coordinating liturgical ministries for weekly and feast-day Masses involves multiple independent coordinators (lectors, psalmists, extraordinary ministers, altar servers, organists, choirs) who need scoped authority over their own ministry slots, confirmation/decline workflows with substitute handoffs, and structured song lineups tied to the global hymn catalog. Previously, `event_petugas` and `event_lagu` lived inside `event` without per-ministry delegation or substitution workflows.

To solve this, Domus extracts liturgy management into `internal/liturgi` backed by parish-wide `misa` records in `events`, adds `liturgi_bidang`, `liturgi_petugas`, and `liturgi_lagu` tables with role-delegated authorization (`canManageRole`, `canManageLagu`), one-click substitute approval, `cantus` auto-fill, instant/scheduled notifications, and MCP tools routed to sub-agents **Gregorius** and **Sesilia**.

## Goals

*   Store Mass schedules in `events` (`org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`) with parish-wide RSVP and direct links from `/event/:eventId` to `/liturgi/:eventId`.
*   Configure six locked liturgy ministry fields (`liturgi_bidang`: `lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`) mapping each field to an organization (`org_id`) and/or individual leader (`leader_user_id`).
*   Enforce per-field leader authorization (`canManageRole`) on `liturgi_petugas` and song authorization (`canManageLagu`) on `liturgi_lagu`, with officer confirmation/decline, substitute proposal, and atomic `approve-pengganti` handoff.
*   Integrate `liturgi_lagu` with `cantus.GetCantus` auto-fill and manual fallback, enforce cross-feature deletion guards (`409 ORG_IN_USE`, `409 CANTUS_IN_USE`, `409 REF_IN_USE`), deliver instant and scheduled (`h-24h`, `h-1h`) officer notifications, and expose 9 MCP tools (`liturgi_*`) plus Inductive UI routes under `/liturgi*`.

## Non-Goals

*   Separate `liturgi_schedules` table duplicating `events`.
*   Officer roles outside the 6 locked enum values (`lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`).
*   Mass intentions or automated liturgical Ordo calendar generation.

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Liturgi Admin Configures Ministry Fields and Creates a Mass Schedule

*   **Given**: An authenticated `liturgi:admin` (synced from `tenant_members.liturgi_admin` in domain `"paroki:<paroki_id>"`) or `tenant:paroki-admin` navigates to `/liturgi/bidang` and `/liturgi/new`.
*   **When**: The admin updates ministry field mappings via `PATCH /api/liturgi/bidang/:roleSlug` and creates a Mass schedule via `POST /api/liturgi/jadwal`.
*   **Then**: The schedule is stored in `events` (`org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`), appears in `/liturgi` (Mobile Card Stack on `< lg`, 7-column matrix on `lg+`), and delegates officer management for each `role_slug` to its configured `leader_user_id` and `org:admin` of `org_id`.

### CUJ 2: Field Leader Assigns Officers, Officer Declines with Substitute, and Leader Approves

*   **Given**: A user satisfying `canManageRole(roleSlug)` opens `/liturgi/:eventId` and assigns an officer (`POST /api/liturgi/jadwal/:eventId/petugas`).
*   **When**: The assigned officer (`user_id` or `org:admin` of `org_id`) calls `PATCH .../petugas/:petugasId/respond` with `status: "declined"` and a proposed `substitute_user_id` or `substitute_org_id`, and the field leader calls `POST .../petugas/:petugasId/approve-pengganti`.
*   **Then**: Assignment triggers instant `liturgi_assigned`, decline with substitute triggers `liturgi_substitute_proposed`, `approve-pengganti` atomically swaps the substitute into the primary officer and triggers `liturgi_substitute_approved`, and cross-field mutation attempts return `403 LITURGI_FORBIDDEN`.

### CUJ 3: Organist or Choir Admin Plans the Mass Song List

*   **Given**: A user satisfying `canManageLagu` (`liturgi:admin`, `tenant:paroki-admin`, leader of `kor`/`organis`, or assigned `organis` / `org:admin` of assigned `kor` on that `event_id`) opens `/liturgi/:eventId/lagu/new`.
*   **When**: The user adds a song via `POST /api/liturgi/jadwal/:eventId/lagu` (or sub-agent **Sesilia** calls `liturgi_set_lagu`) referencing an optional `cantus_id` or manual fields with a `liturgi_song_part` lookup `bagian`.
*   **Then**: When `cantus_id` is supplied, `cantus.GetCantus` populates default `sumber`, `nomor`, `judul`, and `nada_dasar`; the song is stored in `liturgi_lagu`; and attempting to delete that `cantus` entry while referenced by an active Mass schedule is blocked with `409 CANTUS_IN_USE`.

## Technical Plan (Architecture)

### High-Level Architecture

```text
Web UI (/liturgi, /liturgi/new, /liturgi/bidang, /liturgi/:eventId/*)
  & Sub-Agents Gregorius (non-song liturgi_*) / Sesilia (liturgi_set_lagu)
  │  HTTP JSON (RequireAuth + RequireTenant)              │  9 MCP Tools
  ▼                                                       ▼
internal/liturgi/handler/handler.go           internal/liturgi/mcp.go
  └──────────────────────────┬────────────────────────────┘
                             ▼
                  internal/liturgi/service/
                    ├── ent/schema/event.go (org_id=NULL, jenis="misa")
                    ├── ent/schema/{liturgi_bidang,liturgi_petugas,liturgi_lagu}.go
                    ├── notification.go & StartReminderScheduler (h-24h, h-1h)
                    ├── internal/cantus (GetCantus + IsCantusInUse guard)
                    ├── internal/org (org:admin checks + ORG_IN_USE guard)
                    ├── internal/ref (liturgi_song_part + HasParokiChildren)
                    └── internal/tenant & internal/user (liturgi_admin sync, NotifyUser)
```

### Data Model & State

*   **Mass Schedules:** Stored in `events` (`ent/schema/event.go`) with `org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`.
*   **`liturgi_bidang`** (`ent/schema/liturgi_bidang.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `paroki_id` (`uuid.UUID`), `role_slug` (`enum`: `lektor` | `mazmur` | `pembagi-komuni` | `misdinar` | `organis` | `kor`), `org_id` (`*uuid.UUID`), `leader_user_id` (`*uuid.UUID`).
    *   Indexes: `(paroki_id, role_slug)` unique, `(org_id)`, `(paroki_id, leader_user_id)`.
*   **`liturgi_petugas`** (`ent/schema/liturgi_petugas.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `paroki_id`, `event_id` (scalar UUID -> `events.id`), `role` (6-value enum), `slot_label` (`*string`), `user_id` (`*uuid.UUID`), `org_id` (`*uuid.UUID`), `name` (`string`), `status` (`enum`: `assigned` | `confirmed` | `declined`, default `assigned`), `note` (`*string`), `responded_at` (`*time.Time`, UTC), `responded_by` (`*uuid.UUID`), `substitute_user_id` (`*uuid.UUID`), `substitute_org_id` (`*uuid.UUID`), `substitute_name` (`*string`).
    *   Indexes: `(event_id, role)`, `(paroki_id, event_id)`, `(paroki_id, user_id)`, `(paroki_id, org_id)`, `(paroki_id, substitute_org_id)`, `(paroki_id, status)`.
*   **`liturgi_lagu`** (`ent/schema/liturgi_lagu.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `paroki_id`, `event_id`, `urutan` (`int`, default `0`), `bagian` (`string`, `ref.Lookup` `liturgi_song_part`), `cantus_id` (`*uuid.UUID`), `sumber` (`*string`), `nomor` (`*string`), `judul` (`string`), `nada_dasar` (`*string`), `note` (`*string`).
    *   Indexes: `(event_id, urutan)`, `(paroki_id, event_id)`, `(cantus_id)`.

### HTTP Endpoints (`internal/liturgi/handler/handler.go`)

All endpoints require `RequireAuth` + `RequireTenant`:

*   **Bidang (`/api/liturgi/bidang`):**
    *   `GET /api/liturgi/bidang` (`200`) — list all 6 fields with `orgId`, `orgName`, `leaderUserId`, `leaderName`, `canManage`.
    *   `PATCH /api/liturgi/bidang/:roleSlug` (`200`) — set/clear `orgId` and/or `leaderUserId` (`liturgi:admin` or `tenant:paroki-admin`).
*   **Jadwal Misa (`/api/liturgi/jadwal`):**
    *   `POST /api/liturgi/jadwal/search` (`200`) — cursor-paginated Mass list (`q`, `filter`: `from`, `to`, `status`, `role`, `assignedToMe`, `assignedOrgId`, `hasDeclined`).
    *   `GET /api/liturgi/jadwal/:eventId` (`200`) — full schedule + `petugas`, `lagu`, RSVP state, `canManageSchedule`, `manageableRoles`, `canManageLagu`.
    *   `POST /api/liturgi/jadwal` (`201`), `PATCH /api/liturgi/jadwal/:eventId` (`200`), `DELETE /api/liturgi/jadwal/:eventId` (`204`, soft-delete) — `liturgi:admin` or `tenant:paroki-admin`.
*   **Petugas (`/api/liturgi/jadwal/:eventId/petugas*`):**
    *   `POST /api/liturgi/jadwal/:eventId/petugas` (`201`), `PATCH /api/liturgi/jadwal/:eventId/petugas/:petugasId` (`200`), `DELETE /api/liturgi/jadwal/:eventId/petugas/:petugasId` (`204`) — restricted to `canManageRole(role)`.
    *   `PATCH /api/liturgi/jadwal/:eventId/petugas/:petugasId/respond` (`200`) — assigned officer (`user_id` or `org:admin` of `org_id`) or `canManageRole(role)` confirms/declines + optional `substitute_*`.
    *   `POST /api/liturgi/jadwal/:eventId/petugas/:petugasId/approve-pengganti` (`200`) — `canManageRole(role)` atomically swaps substitute into primary officer.
*   **Lagu (`/api/liturgi/jadwal/:eventId/lagu*`):**
    *   `POST /api/liturgi/jadwal/:eventId/lagu` (`201`), `PATCH /api/liturgi/jadwal/:eventId/lagu/:laguId` (`200`), `DELETE /api/liturgi/jadwal/:eventId/lagu/:laguId` (`204`) — restricted to `canManageLagu`.

### Go Facade, Casbin, MCP & UI

*   **Go Facade (`internal/liturgi/liturgi.go`):** Exports `RoleAdmin` (`"liturgi:admin"`), `PermJadwal` (`"liturgi:jadwal"`), `PermBidang` (`"liturgi:bidang"`), `PermPetugas`, `PermLagu`, `IsCantusInUse`, `RunReminderTick`, and `StartReminderScheduler` (wired in `cmd/domus/serve.go`).
*   **Casbin (`RegisterPermissions`):** `liturgi:admin` (synced from `tenant_members.liturgi_admin` in domain `"paroki:<paroki_id>"`) and `tenant:paroki-admin` have full `read`/`write`; `user:user` has `read` + contextual `write`.
*   **MCP Tools (`internal/liturgi/mcp.go`):** `liturgi_list_jadwal`, `liturgi_get_jadwal`, `liturgi_create_jadwal`, `liturgi_update_jadwal`, `liturgi_set_bidang`, `liturgi_set_petugas`, `liturgi_respond_petugas`, `liturgi_approve_pengganti`, `liturgi_set_lagu` (routed to sub-agents `Gregorius` and `Sesilia` in `internal/agent/service/supervisor.go`, with `tenants.timezone` normalization).
*   **UI Routes (`ui/app/features/liturgi/routes.ts`):** `/liturgi` (`LiturgiJadwalPage.tsx` — Mobile Card Stack on `< lg`, 7-column matrix on `lg+`), `/liturgi/new` (`LiturgiJadwalCreatePage.tsx`), `/liturgi/bidang` (`LiturgiBidangPage.tsx`), `/liturgi/:eventId` (`LiturgiDetailPage.tsx`), `/liturgi/:eventId/petugas/{new,:petugasId/edit,:petugasId/respond}` (`LiturgiPetugasFormPage.tsx`, `LiturgiPetugasRespondPage.tsx`), `/liturgi/:eventId/lagu/{new,:laguId/edit}` (`LiturgiLaguFormPage.tsx`).

### Behavior, Invariants & Side Effects

*   **Field Leader (`canManageRole(roleSlug)`):** True if caller is `liturgi:admin`, `tenant:paroki-admin`, `liturgi_bidang.leader_user_id`, or active `org:admin` of `liturgi_bidang.org_id` for that `role_slug`.
*   **Song Management (`canManageLagu`):** True for `liturgi:admin`, `tenant:paroki-admin`, leader of `kor`/`organis`, or assigned `organis` (`user_id`) / `org:admin` of assigned `kor` (`org_id`) on that `event_id`.
*   **Instant & Scheduled Notifications (`internal/liturgi/service/notification.go`, `internal/liturgi/liturgi.go`):**
    *   Instant triggers: `liturgi_assigned`, `liturgi_substitute_proposed`, `liturgi_substitute_approved` -> `/liturgi/:eventId`.
    *   Background `StartReminderScheduler` (`RunReminderTick`): sends `liturgi_reminder` (`h-24h` and `h-1h`) with Quiet Hours (`22:00`-`06:00` in `users.timezone`) and `user_notification_logs` deduplication.
*   **Cross-Feature Delete Guards:** `internal/org/repo/org.go` queries `ent/liturgibidang` and `ent/liturgipetugas` directly (`409 ORG_IN_USE`); `cantus` checks `IsCantusInUse` (`409 CANTUS_IN_USE`); `ref` checks `HasParokiChildren` (`409 REF_IN_USE`).

### Errors & Edge Cases

*   `400 TENANT_REQUIRED` / `400 LITURGI_INVALID_TIME_RANGE`.
*   `403 LITURGI_FORBIDDEN` — mutating a role outside `manageableRoles` or editing songs without `canManageLagu`.
*   `404 LITURGI_JADWAL_NOT_FOUND` — missing, soft-deleted, or non-`misa` event.
*   `422 VALIDATION_ERROR` — invalid `role`/`roleSlug`, both `substitute_user_id` and `substitute_org_id` set, or `approve-pengganti` without a proposed substitute.

### Dependencies

*   `internal/event`, `internal/cantus`, `internal/org`, `internal/ref`, `internal/tenant`, `internal/user`, `internal/agent`.

## Alternatives Considered

### Alternative A: Dedicated `liturgi_schedules` Table Separate from `events`

*   **Pros**: Isolates liturgy schedule columns from general parish events.
*   **Cons**: Duplicates calendar queries, timezone conversions, and parish-wide RSVP handling already provided by `events`.
*   **Reason for Rejection**: Rejected by author: backing Mass schedules with `events` (`org_id = NULL`, `jenis = "misa"`) avoids duplicate schedule tables and lets parishioners RSVP from the shared parish calendar.

### Alternative B: Keeping `event_petugas` and `event_lagu` Inside `internal/event`

*   **Pros**: Fewer feature packages in the repository.
*   **Cons**: Mixes general event management with six-ministry liturgy RBAC (`liturgi_bidang`), substitute approval workflows, and `cantus` song planning.
*   **Reason for Rejection**: Rejected by author: legacy `event_petugas` and `event_lagu` were removed from `event` and extracted into `internal/liturgi` with clean domain boundaries and dedicated sub-agent routing (**Gregorius** and **Sesilia**).

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Strict tenant (`paroki_id`) isolation on all endpoints. Per-field RBAC (`canManageRole`) and song RBAC (`canManageLagu`) enforce least-privilege delegation across ministry coordinators and assigned officers.
*   **Performance & Latency**:
    *   Indexes on `(paroki_id, event_id)`, `(event_id, role)`, `(event_id, urutan)`, `(paroki_id, user_id)`, `(paroki_id, org_id)`, `(paroki_id, status)`, and `(cantus_id)` keep schedule matrix queries, officer filters, and `IsCantusInUse` checks fast.
*   **Rollout & Rollback**:
    *   `StartReminderScheduler` deduplicates via `user_notification_logs` and honors user Quiet Hours (`22:00-06:00`), preventing duplicate push storms on service restarts.

--------------------------------------------------------------------------------

### Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Tauri v2 & Native Push](tauri.md)
*   [Cantus (`cantus`)](./cantus.md)
*   [Event (`event`)](./event.md)
*   [Organization (`org`)](./org.md)
*   [Tenant (`tenant`)](./tenant.md)
*   [AI Agent (`agent`)](./agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/{liturgi_bidang,liturgi_petugas,liturgi_lagu}.go` (Implemented)

*   **Type / Scope**: Ent Go Schemas
*   **Proposed Changes**: Define `LiturgiBidang` (unique `(paroki_id, role_slug)`), `LiturgiPetugas` (6-value role enum, confirmation/substitution fields), and `LiturgiLagu` (`bagian` lookup, optional `cantus_id`).

#### 2. `internal/liturgi/{liturgi.go,mcp.go}` (Implemented)

*   **Type / Scope**: Go Feature Facade & MCP Registration
*   **Proposed Changes**: Export `RoleAdmin`, `PermJadwal`, `PermBidang`, `PermPetugas`, `PermLagu`, `IsCantusInUse`, `RunReminderTick`, `StartReminderScheduler`, and 9 `liturgi_*` MCP tools routed to sub-agents **Gregorius** and **Sesilia**.

#### 3. `internal/liturgi/{handler/handler.go,service/}` (Implemented)

*   **Type / Scope**: Go HTTP Handlers & Business Service
*   **Proposed Changes**: Implement bidang, jadwal, petugas, respond, approve-pengganti, and lagu endpoints, `canManageRole`/`canManageLagu` authorization, `cantus.GetCantus` auto-fill, and instant/scheduled notifications (`notification.go`).

#### 4. `ui/app/features/liturgi/routes.ts` & Pages (Implemented)

*   **Type / Scope**: React TypeScript Frontend Feature
*   **Proposed Changes**: Implement `/liturgi` (Mobile Card Stack on `< lg`, 7-column matrix on `lg+`), `/liturgi/new`, `/liturgi/bidang`, `/liturgi/:eventId`, `/liturgi/:eventId/petugas/{new,:petugasId/edit,:petugasId/respond}`, and `/liturgi/:eventId/lagu/{new,:laguId/edit}`.

### Verification Plan

*   **Compilation/Build**: `go build ./...` and `cd ui && bun run typecheck`
*   **Unit Tests**: `go test ./internal/liturgi/...` and `cd ui && bun run test`
*   **E2E/Integration**: Verify Mass schedule storage in `events`, 6-field `liturgi_bidang` delegation, cross-field `403 LITURGI_FORBIDDEN`, officer respond + `approve-pengganti`, `cantus_id` auto-fill, `409 ORG_IN_USE` / `409 CANTUS_IN_USE` / `409 REF_IN_USE` guards, and notification/reminder delivery.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
