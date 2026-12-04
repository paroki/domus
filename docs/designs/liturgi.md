# Liturgi (`liturgi`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-02

--------------------------------------------------------------------------------

## Overview

The Liturgi (`liturgi`) feature manages parish (*paroki*) Mass (*misa*) schedules backed by parish-wide `events` (`org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`). It configures six liturgy ministry fields (`liturgi_bidang`: `lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`) and tracks officer (*petugas*) assignments, confirmations, and substitutions (`liturgi_petugas`). Celebration song lists are managed separately via `cantus_setlists` and `cantus_setlist_items` in [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md). It also delivers instant and scheduled officer notifications and exposes conversational MCP tools for parishioner duty (*tugas*) queries and confirmations.

--------------------------------------------------------------------------------

## The Problem

Coordinating liturgical ministries for weekly and feast-day Masses involves multiple independent coordinators (lectors, psalmists, extraordinary ministers, altar servers, organists, choirs) who need scoped authority over their own ministry slots and confirmation/decline workflows with substitute handoffs. Previously, `event_petugas` lived inside `event` without per-ministry delegation or substitution workflows.

Additionally, when parishioners ask the AI agent personal duty questions (such as *"apakah saya ada tugas minggu ini?"* or *"saya tidak bisa jadi lektor minggu ini"*), relying on `liturgi_list_misa` and `liturgi_respond_petugas` causes two issues:
1. `liturgi_list_misa` is named for parish Mass schedules (*jadwal*) and returns full Mass objects (all songs and all other officers), which risks tool-selection ambiguity and adds unnecessary token overhead.
2. `liturgi_respond_petugas` does not share the `tugas` noun with personal duty queries, and `RespondPetugas` previously blocked proposed substitutes (`substitute_user_id` / `substitute_org_id`) from responding directly even though the schedule detail projection marks `canRespond = true` for them.

To solve this, Domus houses liturgy management in `internal/liturgi` with role-delegated authorization (`canManageRole`), atomic substitute approval via `approve-pengganti`, instant and scheduled notifications, and 7 MCP tools (`liturgi_*` including `liturgi_list_tugas` and `liturgi_respond_tugas`) routed to **Gregorius** and **Sesilia** (see [AI Agent (`agent`)](./agent.md)), alongside [Inductive UI](./conventions.md) SPA routes under `/liturgi*` (while song setlists live in [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)).

--------------------------------------------------------------------------------

## Goals

*   Store Mass schedules in `events` (`org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`) with parish-wide RSVP and direct links from `/event/:eventId` to `/liturgi/:eventId`.
*   Configure six locked liturgy ministry fields (`liturgi_bidang`: `lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`) mapping each field to an organization (`org_id`) and/or individual leader (`leader_user_id`).
*   Enforce per-field leader authorization (`canManageRole`) on `liturgi_petugas`, with officer confirmation/decline, substitute proposal (allowing proposed substitutes to respond), and atomic `approve-pengganti` handoff.
*   Provide a dedicated, flat `liturgi_list_tugas` MCP tool (defaulting `from = now` and `eventStatus = "scheduled"`, omitting songs and unrelated officers, exposing `bidangOrgId` and `canRespond`) paired with `liturgi_respond_tugas` so the AI agent handles personal duty queries, multi-Mass disambiguation, and org-scoped substitute lookups.
*   Enforce cross-feature deletion guards (`409 ORG_IN_USE`, `409 REF_IN_USE`), deliver instant and scheduled (`h-24h` and `h-1h` relative to `events.start_at`) officer notifications, and expose 7 MCP tools (`liturgi_*`) plus SPA routes under `/liturgi*`. Song setlists are managed in [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md).

--------------------------------------------------------------------------------

## Non-Goals

*   Separate `liturgi_schedules` table duplicating `events`.
*   Officer roles outside the 6 locked enum values (`lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`).
*   Mass intentions or automated liturgical *Ordo* (annual liturgical calendar) generation.
*   Non-liturgical tasks (general organization or event tasks outside `liturgi_petugas`).
*   New HTTP REST endpoints or UI pages for `list_tugas` (the web UI already uses `/liturgi` backed by `POST /api/liturgi/jadwal/search` with `assignedToMe`).
*   Parish-wide non-admin user search tools (substitute lookup uses `org_list_members` scoped to the role's `liturgi_bidang.org_id`).

--------------------------------------------------------------------------------

## Open Questions

None.

--------------------------------------------------------------------------------

## Critical User Journeys (CUJs)

### CUJ 1: Liturgi Admin Configures Ministry Fields and Creates a Mass Schedule

*   **Given**: An authenticated `liturgi:admin` (synced from `tenant_members.liturgi_admin` in Casbin domain `"paroki:<paroki_id>"` per [Tenant (`tenant`)](./tenant.md)) or `tenant:paroki-admin` navigates to `/liturgi/bidang` and `/liturgi/new`.
*   **When**: The admin updates ministry field mappings via `PATCH /api/liturgi/bidang/:roleSlug` and creates a Mass schedule via `POST /api/liturgi/jadwal`.
*   **Then**: The schedule is stored in `events` (`org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`), appears in `/liturgi` (Mobile Card Stack on `< lg`, 7-column matrix on `lg+`), and delegates officer management for each `role_slug` to its configured `leader_user_id` and `org:admin` of `org_id`.

### CUJ 2: Field Leader Assigns Officers, Officer Declines with Substitute, and Leader Approves

*   **Given**: A user satisfying `canManageRole(roleSlug)` opens `/liturgi/:eventId` and assigns an officer (`POST /api/liturgi/jadwal/:eventId/petugas`).
*   **When**: The assigned officer (`user_id` or `org:admin` of `org_id`) calls `PATCH .../petugas/:petugasId/respond` with `status: "declined"` and a proposed `substitute_user_id` or `substitute_org_id`, and the field leader calls `POST .../petugas/:petugasId/approve-pengganti`.
*   **Then**: Assignment triggers instant `liturgi_assigned`, decline with substitute triggers `liturgi_substitute_proposed`, `approve-pengganti` atomically swaps the substitute into the primary officer and triggers `liturgi_substitute_approved`, and cross-field mutation attempts return `403 LITURGI_FORBIDDEN`.

### CUJ 3: Song Lineup Management (Moved to Cantus Setlist)

*   **Given**: Song lineups for Masses and choir rehearsals are managed via reusable `cantus_setlists` attached to `events.setlist_id` (see [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)).
*   **When**: A choir or liturgy leader curates songs on `/cantus/setlists/:setlistId` and attaches the setlist to an event on `/event/:eventId?tab=setlist`.
*   **Then**: `cantus` auto-fill and `409 CANTUS_IN_USE` deletion protection are enforced by [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md).

### CUJ 4: Parishioner Checks Upcoming Duties and Confirms or Declines via AI Agent

*   **Given**: An authenticated parishioner asks the AI agent *"apakah saya ada tugas minggu ini?"* or *"saya tidak bisa jadi lektor di minggu ini, ganti Budi"*.
*   **When**: **Gregorius** calls `liturgi_list_tugas` (defaulting `from = now` and `eventStatus = "scheduled"` when omitted) to retrieve only the caller's duties. If multiple Masses match a decline request, the agent lists them and asks the user to choose. If a substitute name is given and `bidangOrgId` is present, **Gabriel** (the supervisor agent) delegates to **Rafael** (`org_list_members`, which returns `403 ORG_FORBIDDEN` if the caller is not a member of `bidangOrgId`) to look up `"Budi"` and always confirms the matched member with the user before **Gregorius** calls `liturgi_respond_tugas`. If `org_list_members` returns `403 ORG_FORBIDDEN`, returns 0 matches, or `bidangOrgId` is unset, the agent informs the user to fix the name, use free-text `substituteName`, or decline without a substitute.
*   **Then**: The user sees a concise duty list without unrelated officers or songs, and `liturgi_respond_tugas` persists the confirmation or decline without ambiguous tool calls or unauthorized lookups.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

### High-Level Architecture

```text
Web UI (/liturgi, /liturgi/new, /liturgi/bidang, /liturgi/:eventId/*)
  & Sub-Agents (see docs/designs/agent.md):
    - Gregorius (liturgi_list_tugas, liturgi_respond_tugas, liturgi_create/update_misa, liturgi_set_petugas, liturgi_approve_pengganti)
    - Sesilia (liturgi_list_misa; song setlist tools cantus_setlist_* in cantus_setlist.md)
    - Rafael (org_list_members via bidangOrgId for substitute lookup)
  │  HTTP JSON (RequireAuth + RequireTenant)              │  7 MCP Tools
  ▼                                                       ▼
internal/liturgi/handler/handler.go           internal/liturgi/mcp.go
  └──────────────────────────┬────────────────────────────┘
                             ▼
                  internal/liturgi/service/
                    ├── ent/schema/event.go (org_id=NULL, jenis="misa")
                    ├── ent/schema/{liturgi_bidang,liturgi_petugas}.go
                    ├── ListMyTugas (flat duty projection, default from=now)
                    ├── RespondPetugas (assigned + proposed substitute parity)
                    ├── notification.go & StartReminderScheduler (h-24h, h-1h)
                    ├── internal/org (org:admin checks, member orgs, ORG_IN_USE guard)
                    ├── internal/ref (HasParokiChildren)
                    └── internal/tenant & internal/user (liturgi_admin sync, NotifyUsers)
```

### Conversational Duty & Substitute Flow (MCP)

```text
User ("saya tidak bisa jadi lektor minggu ini, ganti Budi")
  │
  ▼
Gabriel (Supervisor) ──▶ Gregorius: liturgi_list_tugas(role="lektor", from=..., to=...)
  │                          │
  │                          ▼ returns flat []MCPLiturgiTugas (with eventId, petugasId, bidangOrgId, canRespond)
  │
  ├──[>1 Mass matches]──▶ Ask user which Mass to decline
  │
  ├──[substitute named & bidangOrgId != nil]
  │     └──▶ Rafael: org_list_members(orgId=bidangOrgId, query="Budi")
  │            ├──[>=1 match]───────────▶ Confirm selected person with user ──▶ Gregorius: liturgi_respond_tugas
  │            └──[0 matches or 403]────▶ Inform user (retry name / free-text substituteName / decline without substitute)
  │
  └──[no substitute named or bidangOrgId == nil]
        └──▶ Gregorius: liturgi_respond_tugas(eventId, petugasId, status="declined", ...)
```

### Data Model & State

*   **Mass Schedules:** Stored in `events` (`ent/schema/event.go`) with `org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`.
*   **`liturgi_bidang`** (`ent/schema/liturgi_bidang.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `paroki_id` (`uuid.UUID`), `role_slug` (`enum`: `lektor` | `mazmur` | `pembagi-komuni` | `misdinar` | `organis` | `kor`), `org_id` (`*uuid.UUID`), `leader_user_id` (`*uuid.UUID`).
    *   Indexes: `(paroki_id, role_slug)` unique, `(org_id)`, `(paroki_id, leader_user_id)`.
*   **`liturgi_petugas`** (`ent/schema/liturgi_petugas.go`, `IDMixin` + `AuditMixin`, hard-delete):
    *   Fields: `paroki_id`, `event_id` (scalar UUID -> `events.id`), `role` (6-value enum), `slot_label` (`*string`), `user_id` (`*uuid.UUID`), `org_id` (`*uuid.UUID`), `name` (`string`), `status` (`enum`: `assigned` | `confirmed` | `declined`, default `assigned`), `note` (`*string`), `responded_at` (`*time.Time`, UTC), `responded_by` (`*uuid.UUID`), `substitute_user_id` (`*uuid.UUID`), `substitute_org_id` (`*uuid.UUID`), `substitute_name` (`*string`).
    *   Indexes: `(event_id, role)`, `(paroki_id, event_id)`, `(paroki_id, user_id)`, `(paroki_id, org_id)`, `(paroki_id, substitute_org_id)`, `(paroki_id, status)`.
*   *(Song lineups `cantus_setlists` and `cantus_setlist_items` are defined in [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md).)*

### HTTP Endpoints (`internal/liturgi/handler/handler.go`)

All endpoints require `RequireAuth` + `RequireTenant`:

*   **Bidang (`/api/liturgi/bidang`):**
    *   `GET /api/liturgi/bidang` (`200`) — list all 6 fields with `id`, `parokiId`, `roleSlug`, `orgId`, `orgName`, `leaderUserId`, `leaderName`, `leaderEmail`, `canManage`, `createdAt`, `updatedAt`.
    *   `PATCH /api/liturgi/bidang/:roleSlug` (`200`) — set/clear `orgId` and/or `leaderUserId` (`liturgi:admin` or `tenant:paroki-admin`).
*   **Jadwal Misa (`/api/liturgi/jadwal`):**
    *   `POST /api/liturgi/jadwal/search` (`200`) — cursor-paginated Mass list (`q`, `filter`: `from`, `to`, `status`, `role`, `assignedToMe`, `assignedOrgId`, `hasDeclined`).
    *   `GET /api/liturgi/jadwal/:eventId` (`200`) — full schedule + `petugas`, RSVP state, `canManageSchedule`, `manageableRoles`.
    *   `POST /api/liturgi/jadwal` (`201`), `PATCH /api/liturgi/jadwal/:eventId` (`200`), `DELETE /api/liturgi/jadwal/:eventId` (`204`, soft-delete) — `liturgi:admin` or `tenant:paroki-admin`.
*   **Petugas (`/api/liturgi/jadwal/:eventId/petugas*`):**
    *   `POST /api/liturgi/jadwal/:eventId/petugas` (`201`), `PATCH /api/liturgi/jadwal/:eventId/petugas/:petugasId` (`200`), `DELETE /api/liturgi/jadwal/:eventId/petugas/:petugasId` (`204`) — restricted to `canManageRole(role)`.
    *   `PATCH /api/liturgi/jadwal/:eventId/petugas/:petugasId/respond` (`200`) — assigned officer (`user_id` or `org:admin` of `org_id`), proposed substitute (`substitute_user_id` or `org:admin` of `substitute_org_id`), or `canManageRole(role)` confirms/declines + optional `substitute_*`.
    *   `POST /api/liturgi/jadwal/:eventId/petugas/:petugasId/approve-pengganti` (`200`) — `canManageRole(role)` atomically swaps substitute into primary officer.
*   *(Song list endpoints moved to `/api/cantus/setlists*` in [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md).)*

### Go Facade, Casbin, MCP & UI

*   **Go Facade (`internal/liturgi/liturgi.go`):** Exports `RoleAdmin` (`"liturgi:admin"`), `PermJadwal` (`"liturgi:jadwal"`), `PermBidang` (`"liturgi:bidang"`), `PermPetugas`, `IsOrgInUse`, `ListMyTugas`, `ListActivePetugasRecipients`, `RunReminderTick`, and `StartReminderScheduler` (wired in `cmd/domus/serve.go`).
*   **Casbin (`RegisterPermissions`):** `liturgi:admin` (synced from `tenant_members.liturgi_admin` in domain `"paroki:<paroki_id>"` per [Tenant (`tenant`)](./tenant.md)) and `tenant:paroki-admin` have full `read`/`write`; `user:user` (the baseline authenticated role per [Global Conventions](./conventions.md)) holds `read` plus contextual `write` (checked per-request in the service layer for `canManageRole` and duty responses).
*   **MCP Tools (`internal/liturgi/mcp.go` — 7 tools):**
    *   Mass schedules: `liturgi_list_misa` (omits `assignedToMe` on MCP to keep Mass schedule queries distinct from personal duties), `liturgi_create_misa`, `liturgi_update_misa`.
    *   Officer assignments: `liturgi_set_petugas`, `liturgi_approve_pengganti`.
    *   Personal duties & confirmation:
        *   `liturgi_list_tugas`: Inputs `from` (defaults to `now` when omitted), `to`, `role`, `status` (`assigned` | `confirmed` | `declined`), `eventStatus` (defaults to `"scheduled"`), `limit` (default `20`, max `50`). Timestamps normalize against `tenants.timezone` (matching `event`). Returns flat `[]MCPLiturgiTugas` (`petugasId`, `eventId`, `eventTitle`, `startAt`, `endAt`, `location`, `role`, `slotLabel`, `status`, `assignmentScope` [`direct` | `org` | `substitute`], `assignedName`, `bidangOrgId`, `substituteName`, `canRespond`, `note`) without unrelated `petugas`.
        *   `liturgi_respond_tugas`: Inputs `eventId`, `petugasId`, `status` (`confirmed` | `declined`), `note`, `substituteUserId`, `substituteOrgId`, `substituteName`.
    *   Routing (`internal/agent/service/mcp_bridge.go` & `supervisor.go`): `GregoriusMCPPrefixes = ["liturgi_"]` paired with `GregoriusExcluded` and `SesiliaSharedTools` (see [AI Agent (`agent`)](./agent.md)) routes `liturgi_list_tugas`, `liturgi_respond_tugas`, `liturgi_create_misa`, `liturgi_update_misa`, `liturgi_set_petugas`, and `liturgi_approve_pengganti` to **Gregorius**, while **Sesilia** keeps `liturgi_list_misa` alongside `cantus_setlist_*` tools.
*   **UI Routes (`ui/app/features/liturgi/routes.ts`):** `/liturgi` (`LiturgiJadwalPage.tsx` — Mobile Card Stack on `< lg`, 7-column matrix on `lg+`), `/liturgi/new` (`LiturgiJadwalCreatePage.tsx`), `/liturgi/bidang` (`LiturgiBidangPage.tsx`), `/liturgi/:eventId` (`LiturgiDetailPage.tsx`), `/liturgi/:eventId/petugas/{new,:petugasId/edit,:petugasId/respond}` (`LiturgiPetugasFormPage.tsx`, `LiturgiPetugasRespondPage.tsx`). Song setlists are routed under `/cantus/setlists*` and `/event/:eventId?tab=setlist` ([Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)).

### Behavior, Invariants & Side Effects

*   **Ministry Field Lifecycle (`liturgi_bidang`):** Rows are atomically created/upserted per `(paroki_id, role_slug)` on `PATCH /api/liturgi/bidang/:roleSlug`, while `GET /api/liturgi/bidang` synthesizes all 6 canonical roles in order with empty defaults for unconfigured fields.
*   **Tenant Ownership Validation:** All `user_id`, `leader_user_id`, and `substitute_user_id` inputs must belong to an active member of `paroki_id`, and all `org_id` and `substitute_org_id` inputs must belong to `paroki_id`.
*   **Schedule Management (`canManageSchedule`):** True if caller holds `liturgi:admin` or `tenant:paroki-admin` in `paroki_id`.
*   **Field Leader (`canManageRole(roleSlug)`):** True if caller is `liturgi:admin`, `tenant:paroki-admin`, `liturgi_bidang.leader_user_id`, or active `org:admin` of `liturgi_bidang.org_id` for that `role_slug`.
*   **Song Management (`canManageLagu`):** True for `liturgi:admin`, `tenant:paroki-admin`, leader of `kor`/`organis`, or assigned `organis` (`user_id`) / `org:admin` of assigned `kor` (`org_id`) on that `event_id`.
*   **Duty Response State Machine (`RespondPetugas` & `ApprovePengganti`):**
    *   **Primary (`user_id` or `org:admin` of `org_id`) or `canManageRole(role)`:** `confirmed` sets `status = "confirmed"` and clears `substitute_*`; `declined` sets `status = "declined"` and optionally sets `substitute_*`.
    *   **Proposed Substitute (`substitute_user_id` or `org:admin` of `substitute_org_id`):** `confirmed` promotes `substitute_*` into the primary `user_id`/`org_id`/`name` slot, sets `status = "confirmed"`, clears `substitute_*`, and emits `liturgi_substitute_approved`; `declined` keeps `status = "declined"` and clears `substitute_*`.
    *   **`approve-pengganti` (`canManageRole(role)`):** Requires a proposed `substitute_user_id` or `substitute_org_id` (free-text `substitute_name` without ID cannot be auto-promoted), promotes it into the primary slot, sets `status = "confirmed"` (with `responded_*`) when `markConfirmed: true` or resets `status = "assigned"` (clearing `responded_*`) when `false`, clears `substitute_*`, and emits `liturgi_substitute_approved`.
*   **Instant & Scheduled Notifications (`internal/liturgi/service/notification.go`, `internal/liturgi/liturgi.go`):**
    *   Instant triggers: `liturgi_assigned` (skipped if created with `status: "declined"`), `liturgi_substitute_proposed`, `liturgi_substitute_approved` -> `/liturgi/:eventId`.
    *   Background `StartReminderScheduler` (`RunReminderTick`): sends `liturgi_reminder` (`h-24h` and `h-1h` relative to `events.start_at`) for non-declined slots (`status != "declined"`), shifting `h-24h` reminders that fall in Quiet Hours (`22:00`-`06:00` in `users.timezone`) to `20:00` local time (skipping `h-1h` in quiet hours) with `user_notification_logs` deduplication.
*   **Cross-Feature Delete Guards:** `org` checks `RegisterInUseChecker` callbacks (`event.IsOrgInUse` and `liturgi.IsOrgInUse`, `409 ORG_IN_USE`); `ref` checks `HasParokiChildren` (`409 REF_IN_USE`). (`409 CANTUS_IN_USE` is handled by [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md).)

### Errors & Edge Cases

*   `400 TENANT_REQUIRED` / `400 LITURGI_INVALID_TIME_RANGE`.
*   `403 LITURGI_FORBIDDEN` — mutating a role outside `manageableRoles`, editing songs without `canManageLagu`, or responding to a duty where `canRespond` is false (e.g., non-admin member of an org-assigned slot).
*   `404 LITURGI_JADWAL_NOT_FOUND` — missing, soft-deleted, or non-`misa` event.
*   `404 LITURGI_PETUGAS_NOT_FOUND` / `404 LITURGI_LAGU_NOT_FOUND` / `404 CANTUS_NOT_FOUND` — enforced with `event_id == eventId` and `paroki_id == principal.ParokiID`.
*   `409 LITURGI_CONFLICT` — concurrent modification detected on `RespondPetugas` or `ApprovePengganti`.
*   `422 VALIDATION_ERROR` — invalid `role`/`roleSlug`, cross-tenant `user_id`/`org_id`, both `substitute_user_id` and `substitute_org_id` set, or `approve-pengganti` without a proposed `substitute_user_id` or `substitute_org_id`.

### Dependencies

*   `internal/event`, `internal/org`, `internal/ref`, `internal/tenant`, `internal/user` (note: `internal/agent` depends on `internal/liturgi` via the MCP bridge; `liturgi` does not import `internal/agent`, and song setlists live in `internal/cantus`).

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Dedicated `liturgi_schedules` Table Separate from `events`

*   **Pros**: Isolates liturgy schedule columns from general parish events.
*   **Cons**: Duplicates calendar queries, timezone conversions, and parish-wide RSVP handling already provided by `events`.
*   **Reason for Rejection**: Backing Mass schedules with `events` (`org_id = NULL`, `jenis = "misa"`) avoids duplicate schedule tables and lets parishioners RSVP from the shared parish calendar.

### Alternative B: Keeping `event_petugas` and `event_lagu` Inside `internal/event`

*   **Pros**: Fewer feature packages in the repository.
*   **Cons**: Mixes general event management with six-ministry liturgy RBAC (`liturgi_bidang`), substitute approval workflows, and `cantus` song planning.
*   **Reason for Rejection**: Legacy `event_petugas` and `event_lagu` were removed from `event` and extracted into `internal/liturgi` with isolated domain boundaries and dedicated sub-agent routing (**Gregorius** and **Sesilia**).

### Alternative C: Prompt-Only Update Using `liturgi_list_misa(assignedToMe=true)` and `liturgi_respond_petugas`

*   **Pros**: Zero Go code changes.
*   **Cons**: `liturgi_list_misa` is named for parish Mass schedules (causing LLM tool-selection ambiguity) and dumps unrelated `petugas` rows into the prompt context.
*   **Reason for Rejection**: A dedicated `liturgi_list_tugas` tool paired with `liturgi_respond_tugas` reduces tool-selection ambiguity and omits unrelated `petugas` rows from the response payload.

### Alternative D: Cross-Feature `tugas_list` Tool or Parish-Wide Non-Admin `user_search`

*   **Pros**: Single tool across org/event/liturgy tasks or direct parish-wide substitute lookup by any user.
*   **Cons**: Blurs `liturgi` feature boundaries and exposes parish-wide user PII to non-admin users.
*   **Reason for Rejection**: Keeping `liturgi_list_tugas` inside `liturgi` preserves feature isolation, and scoping substitute lookup to `org_list_members` via each role's `liturgi_bidang.org_id` avoids parish-wide PII exposure.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Tenant (`paroki_id`) isolation is enforced on all endpoints and MCP tools. Per-field RBAC (`canManageRole`), song RBAC (`canManageLagu`), and org-scoped `org_list_members` substitute lookup enforce least-privilege access, preventing non-admin parish-wide user lookups.
*   **Performance & Latency**:
    *   Composite indexes on `(paroki_id, event_id)`, `(event_id, role)`, `(paroki_id, user_id)`, `(paroki_id, org_id)`, and `(paroki_id, status)` provide index coverage for schedule matrix queries and officer filters.
*   **Reliability & Idempotency**:
    *   `StartReminderScheduler` deduplicates via `user_notification_logs` and honors user Quiet Hours (`22:00-06:00`), preventing duplicate push notifications across service restarts.

--------------------------------------------------------------------------------

## Risks & Mitigations

*   **Quiet Hours vs. Early Morning Masses (`h-1h`)**: `h-1h` reminders falling inside `22:00-06:00` in `users.timezone` are skipped rather than sent at night or queued past Mass start (while `h-24h` reminders in quiet hours shift to `20:00` local time); parishes rely on `h-24h` for early-morning Masses.
*   **Org-Assigned Reminder Recipients**: For slots where `org_id != nil && user_id == nil`, reminders target `org:admin` of `org_id` (not every org member) to prevent broadcast spam.
*   **Concurrent `RespondPetugas` and `ApprovePengganti`**: Both mutations run inside a database transaction (`WithTx`) with an `UpdatedAt` conditional update (`409 LITURGI_CONFLICT` on concurrent modification) so simultaneous requests cannot overwrite an atomic substitute promotion.
*   **Substitute Lookup for Non-Members of `bidangOrgId`**: When `org_list_members` returns `403 ORG_FORBIDDEN` or `bidangOrgId` is unset, the agent falls back to free-text `substituteName` or plain decline after user confirmation.
*   **Query & Scheduler Bounds**: `liturgi_list_tugas` caps results at `limit = 50` (default `20`). `RunReminderTick` executes every minute over a 36-hour lookahead window using per-event queries (`ListActivePetugasForEvent`, `ListActiveOrgMemberUserIDs`, `ResolveUserTimezones`); acceptable at parish Mass volumes, with batching deferred unless tick latency grows.

--------------------------------------------------------------------------------

## Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [API Response Standard](./api.md)
*   [Tauri v2 & Native Push](./tauri.md)
*   [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)
*   [Cantus (`cantus`)](./cantus.md)
*   [Event (`event`)](./event.md)
*   [Organization (`org`)](./org.md)
*   [Reference (`ref`)](./ref.md)
*   [Tenant (`tenant`)](./tenant.md)
*   [User (`user`)](./user.md)
*   [AI Agent (`agent`)](./agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Implemented Files

#### 1. `ent/schema/` (Implemented)

*   `ent/schema/liturgi_bidang.go`, `ent/schema/liturgi_petugas.go` — Ministry fields and officer assignments/substitutions linked to `events` (`jenis = "misa"`).

#### 2. `internal/liturgi/` & `internal/agent/` (Implemented)

*   `internal/liturgi/liturgi.go` — Feature facade (`RoleAdmin`, `Perm*`, `RegisterPermissions`, `IsOrgInUse`, `ListMyTugas`, `ListActivePetugasRecipients`, `RunReminderTick`, `StartReminderScheduler`).
*   `internal/liturgi/mcp.go` — 7 MCP tools (`liturgi_list_misa`, `liturgi_list_tugas`, `liturgi_create_misa`, `liturgi_update_misa`, `liturgi_set_petugas`, `liturgi_respond_tugas`, `liturgi_approve_pengganti`).
*   `internal/liturgi/domain/{dto.go,errors.go}` — Request/response DTOs (`ListLiturgiTugasRequest`, `LiturgiTugasResponse`, etc.) and sentinel errors (`ErrConflict`, `ErrForbidden`, etc.).
*   `internal/liturgi/repo/{repo.go,petugas.go}` — Ent persistence, constraint-safe `UpsertBidang`, `ExpectedUpdatedAt` conditional updates, and `DeletedAtIsNil` org-member filtering.
*   `internal/liturgi/service/{service.go,petugas.go,notification.go}` — `ListMyTugas`, transactional `RespondPetugas` and `ApprovePengganti` (ID-only promotion), `org:admin`-scoped reminders, and quiet-hours scheduling.
*   `internal/liturgi/handler/{handler.go,petugas.go}` — Fiber v3 HTTP endpoints with UTC cursor parsing.
*   `internal/agent/{service/supervisor.go,service/mcp_bridge.go,prompts/gregorius.md,prompts/gabriel.md,prompts/sesilia.md}` — Sub-agent routing and conversational duty/substitute instructions.
*   `internal/liturgi/{liturgi_test.go,mcp_test.go}`, `internal/agent/service/mcp_bridge_test.go` — HTTP API, reminder, MCP contract, and routing tests.

#### 3. `ui/app/features/liturgi/` (Implemented)

*   `ui/app/features/liturgi/{routes.ts,app.ts,model.ts,model.test.ts}` — SPA routes, app switcher entry, domain helpers, and unit tests.
*   `ui/app/features/liturgi/api/{keys.ts,types.ts,errors.ts,queries.ts,actions.ts}` — TanStack Query keys, OpenAPI type aliases, Indonesian error map, and hooks.
*   `ui/app/features/liturgi/pages/*.tsx` — Schedule matrix, create, bidang config, detail, and officer assignment/response forms.

### Verification Plan

*   **Compilation & Static Checks**: `mise run qc:api` (`gofmt`, `go vet`, lint, `govulncheck`)
*   **Unit & Integration Tests**: `go test -race ./internal/liturgi/... ./internal/agent/...`
*   **UI Checks**: `mise run qc:ui` (`biome`, `typecheck`, `bun test`, `build`)

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
