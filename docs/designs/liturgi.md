# Liturgi (`liturgi`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-02

--------------------------------------------------------------------------------

## Overview

The Liturgi (`liturgi`) feature manages parish Mass schedules backed by parish-wide `events` (`org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`). It configures six liturgy ministry fields (`liturgi_bidang`: `lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`), tracks officer assignments, confirmations, and substitutions (`liturgi_petugas`), and manages celebration song lists (`liturgi_lagu` linked optionally to [Cantus (`cantus`)](./cantus.md)). It also delivers instant and scheduled officer notifications and exposes conversational MCP tools for parishioner duty queries and confirmations.

## The Problem

Coordinating liturgical ministries for weekly and feast-day Masses involves multiple independent coordinators (lectors, psalmists, extraordinary ministers, altar servers, organists, choirs) who need scoped authority over their own ministry slots, confirmation/decline workflows with substitute handoffs, and structured song lineups tied to the global hymn catalog. Previously, `event_petugas` and `event_lagu` lived inside `event` without per-ministry delegation or substitution workflows.

Additionally, when parishioners ask the AI agent personal duty questions (such as *"apakah saya ada tugas minggu ini?"* or *"saya tidak bisa jadi lektor minggu ini"*), relying on `liturgi_list_misa` and `liturgi_respond_petugas` causes two issues:
1. `liturgi_list_misa` is named for parish Mass schedules and returns full Mass objects (all songs and all other officers), which risks tool-selection ambiguity and adds unnecessary token overhead.
2. `liturgi_respond_petugas` does not share the `tugas` noun with personal duty queries, and `RespondPetugas` currently blocks proposed substitutes (`substitute_user_id` / `substitute_org_id`) from responding directly even though `enrichJadwal` marks `canRespond = true` for them.

To solve this, Domus houses liturgy management in `internal/liturgi` with role-delegated authorization (`canManageRole`, `canManageLagu`), atomic substitute approval via `approve-pengganti`, `cantus` auto-fill, instant and scheduled notifications, and 8 MCP tools (`liturgi_*` including `liturgi_list_tugas` and `liturgi_respond_tugas`) routed to **Gregorius** and **Sesilia**, alongside Inductive UI (IUI) routes under `/liturgi*`.

## Goals

*   Store Mass schedules in `events` (`org_id = NULL`, `jenis = "misa"`, `visibility = "public"`, `rsvp_enabled = true`) with parish-wide RSVP and direct links from `/event/:eventId` to `/liturgi/:eventId`.
*   Configure six locked liturgy ministry fields (`liturgi_bidang`: `lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`) mapping each field to an organization (`org_id`) and/or individual leader (`leader_user_id`).
*   Enforce per-field leader authorization (`canManageRole`) on `liturgi_petugas` and song authorization (`canManageLagu`) on `liturgi_lagu`, with officer confirmation/decline, substitute proposal (allowing proposed substitutes to respond), and atomic `approve-pengganti` handoff.
*   Provide a dedicated, flat `liturgi_list_tugas` MCP tool (defaulting `from = now` and `eventStatus = "scheduled"`, omitting songs and unrelated officers, exposing `bidangOrgId` and `canRespond`) paired with `liturgi_respond_tugas` so the AI agent handles personal duty queries, multi-Mass disambiguation, and org-scoped substitute lookups.
*   Integrate `liturgi_lagu` with `cantus.GetCantus` auto-fill and manual fallback, enforce cross-feature deletion guards (`409 ORG_IN_USE`, `409 CANTUS_IN_USE`, `409 REF_IN_USE`), deliver instant and scheduled (`h-24h`, `h-1h`) officer notifications, and expose 8 MCP tools (`liturgi_*`) plus Inductive UI (IUI) routes under `/liturgi*`.

## Non-Goals

*   Separate `liturgi_schedules` table duplicating `events`.
*   Officer roles outside the 6 locked enum values (`lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`).
*   Mass intentions or automated liturgical Ordo calendar generation.
*   Non-liturgical tasks (general organization or event tasks outside `liturgi_petugas`).
*   New HTTP REST endpoints or UI pages for `list_tugas` (the web UI already uses `/liturgi` backed by `POST /api/liturgi/jadwal/search` with `assignedToMe`).
*   Parish-wide non-admin user search tools (substitute lookup uses `org_list_members` scoped to the role's `liturgi_bidang.org_id`).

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

### CUJ 4: Parishioner Checks Upcoming Duties and Confirms or Declines via AI Agent

*   **Given**: An authenticated parishioner asks the AI agent *"apakah saya ada tugas minggu ini?"* or *"saya tidak bisa jadi lektor di minggu ini, ganti Budi"*.
*   **When**: **Gregorius** calls `liturgi_list_tugas` (defaulting `from = now` and `eventStatus = "scheduled"` when omitted) to retrieve only the caller's duties. If multiple Masses match a decline request, the agent lists them and asks the user to choose. If a substitute name is given and `bidangOrgId` is present, **Gabriel** delegates to **Rafael** (`org_list_members`) to look up `"Budi"` and always confirms the matched member with the user before **Gregorius** calls `liturgi_respond_tugas`. If `org_list_members` returns `403 ORG_FORBIDDEN` (caller is not a member of `bidangOrgId`), returns 0 matches, or `bidangOrgId` is unset, the agent informs the user to fix the name, use free-text `substituteName`, or decline without a substitute.
*   **Then**: The user sees a concise duty list without unrelated officers or songs, and `liturgi_respond_tugas` persists the confirmation or decline without ambiguous tool calls or unauthorized lookups.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

### High-Level Architecture

```text
Web UI (/liturgi, /liturgi/new, /liturgi/bidang, /liturgi/:eventId/*)
  & Sub-Agents:
    - Gregorius (liturgi_list_tugas, liturgi_respond_tugas, liturgi_* non-song)
    - Sesilia (liturgi_list_misa, liturgi_set_lagu)
    - Rafael (org_list_members via bidangOrgId for substitute lookup)
  │  HTTP JSON (RequireAuth + RequireTenant)              │  8 MCP Tools
  ▼                                                       ▼
internal/liturgi/handler/handler.go           internal/liturgi/mcp.go
  └──────────────────────────┬────────────────────────────┘
                             ▼
                  internal/liturgi/service/
                    ├── ent/schema/event.go (org_id=NULL, jenis="misa")
                    ├── ent/schema/{liturgi_bidang,liturgi_petugas,liturgi_lagu}.go
                    ├── ListMyTugas (flat duty projection, default from=now)
                    ├── RespondPetugas (assigned + proposed substitute parity)
                    ├── notification.go & StartReminderScheduler (h-24h, h-1h)
                    ├── internal/cantus (GetCantus + IsCantusInUse guard)
                    ├── internal/org (org:admin checks, member orgs, ORG_IN_USE guard)
                    ├── internal/ref (liturgi_song_part + HasParokiChildren)
                    └── internal/tenant & internal/user (liturgi_admin sync, NotifyUser)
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
    *   `PATCH /api/liturgi/jadwal/:eventId/petugas/:petugasId/respond` (`200`) — assigned officer (`user_id` or `org:admin` of `org_id`), proposed substitute (`substitute_user_id` or `org:admin` of `substitute_org_id`), or `canManageRole(role)` confirms/declines + optional `substitute_*`.
    *   `POST /api/liturgi/jadwal/:eventId/petugas/:petugasId/approve-pengganti` (`200`) — `canManageRole(role)` atomically swaps substitute into primary officer.
*   **Lagu (`/api/liturgi/jadwal/:eventId/lagu*`):**
    *   `POST /api/liturgi/jadwal/:eventId/lagu` (`201`), `PATCH /api/liturgi/jadwal/:eventId/lagu/:laguId` (`200`), `DELETE /api/liturgi/jadwal/:eventId/lagu/:laguId` (`204`) — restricted to `canManageLagu`.

### Go Facade, Casbin, MCP & UI

*   **Go Facade (`internal/liturgi/liturgi.go`):** Exports `RoleAdmin` (`"liturgi:admin"`), `PermJadwal` (`"liturgi:jadwal"`), `PermBidang` (`"liturgi:bidang"`), `PermPetugas`, `PermLagu`, `IsCantusInUse`, `RunReminderTick`, and `StartReminderScheduler` (wired in `cmd/domus/serve.go`).
*   **Casbin (`RegisterPermissions`):** `liturgi:admin` (synced from `tenant_members.liturgi_admin` in domain `"paroki:<paroki_id>"`) and `tenant:paroki-admin` have full `read`/`write`; `user:user` has `read` + contextual `write`.
*   **MCP Tools (`internal/liturgi/mcp.go` — 8 tools):**
    *   Mass schedules: `liturgi_list_misa` (omits `assignedToMe` on MCP to keep Mass schedule queries distinct from personal duties), `liturgi_create_misa`, `liturgi_update_misa`.
    *   Officer assignments & songs: `liturgi_set_petugas`, `liturgi_approve_pengganti`, `liturgi_set_lagu`.
    *   Personal duties & confirmation:
        *   `liturgi_list_tugas`: Inputs `from` (defaults to `now` when omitted), `to`, `role`, `status` (`assigned` | `confirmed` | `declined`), `eventStatus` (defaults to `"scheduled"`), `limit` (default `20`, max `50`). Timestamps normalize against `tenants.timezone` (matching `event`). Returns flat `[]MCPLiturgiTugas` (`petugasId`, `eventId`, `eventTitle`, `startAt`, `endAt`, `location`, `role`, `slotLabel`, `status`, `assignmentScope` [`direct` | `org` | `substitute`], `assignedName`, `bidangOrgId`, `substituteName`, `canRespond`, `note`) without `lagu` or unrelated `petugas`.
        *   `liturgi_respond_tugas` (renamed from `liturgi_respond_petugas`): Inputs `eventId`, `petugasId`, `status` (`confirmed` | `declined`), `note`, `substituteUserId`, `substituteOrgId`, `substituteName`.
    *   Routing (`internal/agent/service/mcp_bridge.go` & `supervisor.go`): `GregoriusMCPPrefixes = ["liturgi_"]` routes `liturgi_list_tugas` and `liturgi_respond_tugas` to **Gregorius**; **Sesilia** keeps `liturgi_list_misa` + `liturgi_set_lagu`.
*   **UI Routes (`ui/app/features/liturgi/routes.ts`):** `/liturgi` (`LiturgiJadwalPage.tsx` — Mobile Card Stack on `< lg`, 7-column matrix on `lg+`), `/liturgi/new` (`LiturgiJadwalCreatePage.tsx`), `/liturgi/bidang` (`LiturgiBidangPage.tsx`), `/liturgi/:eventId` (`LiturgiDetailPage.tsx`), `/liturgi/:eventId/petugas/{new,:petugasId/edit,:petugasId/respond}` (`LiturgiPetugasFormPage.tsx`, `LiturgiPetugasRespondPage.tsx`), `/liturgi/:eventId/lagu/{new,:laguId/edit}` (`LiturgiLaguFormPage.tsx`).

### Behavior, Invariants & Side Effects

*   **Ministry Field Lifecycle (`liturgi_bidang`):** Rows are lazily created/upserted per `(paroki_id, role_slug)` on `PATCH /api/liturgi/bidang/:roleSlug`, while `GET /api/liturgi/bidang` synthesizes all 6 canonical roles in order with empty defaults for unconfigured fields.
*   **Tenant Ownership Validation:** All `user_id`, `leader_user_id`, and `substitute_user_id` inputs must belong to an active member of `paroki_id`, and all `org_id` and `substitute_org_id` inputs must belong to `paroki_id`.
*   **Field Leader (`canManageRole(roleSlug)`):** True if caller is `liturgi:admin`, `tenant:paroki-admin`, `liturgi_bidang.leader_user_id`, or active `org:admin` of `liturgi_bidang.org_id` for that `role_slug`.
*   **Song Management (`canManageLagu`):** True for `liturgi:admin`, `tenant:paroki-admin`, leader of `kor`/`organis`, or assigned `organis` (`user_id`) / `org:admin` of assigned `kor` (`org_id`) on that `event_id`.
*   **Duty Response State Machine (`RespondPetugas` & `ApprovePengganti`):**
    *   **Primary (`user_id` or `org:admin` of `org_id`) or `canManageRole(role)`:** `confirmed` sets `status = "confirmed"` and clears `substitute_*`; `declined` sets `status = "declined"` and optionally sets `substitute_*`.
    *   **Proposed Substitute (`substitute_user_id` or `org:admin` of `substitute_org_id`):** `confirmed` atomically promotes `substitute_*` into the primary `user_id`/`org_id`/`name` slot, sets `status = "confirmed"`, clears `substitute_*`, and emits `liturgi_substitute_approved`; `declined` keeps `status = "declined"` and clears `substitute_*`.
    *   **`approve-pengganti` (`canManageRole(role)`):** Requires a proposed `substitute_user_id` or `substitute_org_id` (free-text `substitute_name` without ID cannot be auto-promoted), promotes it into the primary slot, resets `status = "assigned"`, clears `substitute_*` and `responded_*`, and emits `liturgi_substitute_approved`.
*   **Instant & Scheduled Notifications (`internal/liturgi/service/notification.go`, `internal/liturgi/liturgi.go`):**
    *   Instant triggers: `liturgi_assigned`, `liturgi_substitute_proposed`, `liturgi_substitute_approved` -> `/liturgi/:eventId`.
    *   Background `StartReminderScheduler` (`RunReminderTick`): sends `liturgi_reminder` (`h-24h` and `h-1h`) for non-declined slots (`status != "declined"`) with Quiet Hours (`22:00`-`06:00` in `users.timezone`) and `user_notification_logs` deduplication.
*   **Cross-Feature Delete Guards:** `internal/org/repo/org.go` queries `ent/liturgibidang` and `ent/liturgipetugas` directly (`409 ORG_IN_USE`, existing technical debt vs. an `InUseChecker` callback); `cantus` checks `IsCantusInUse` (filtering `events.deleted_at IS NULL`, `409 CANTUS_IN_USE`); `ref` checks `HasParokiChildren` (`409 REF_IN_USE`).

### Errors & Edge Cases

*   `400 TENANT_REQUIRED` / `400 LITURGI_INVALID_TIME_RANGE`.
*   `403 LITURGI_FORBIDDEN` — mutating a role outside `manageableRoles`, editing songs without `canManageLagu`, or responding to a duty where `canRespond` is false (e.g., non-admin member of an org-assigned slot).
*   `404 LITURGI_JADWAL_NOT_FOUND` — missing, soft-deleted, or non-`misa` event.
*   `404 LITURGI_PETUGAS_NOT_FOUND` / `404 LITURGI_LAGU_NOT_FOUND` / `404 CANTUS_NOT_FOUND` — enforced with `event_id == eventId` and `paroki_id == principal.ParokiID`.
*   `422 VALIDATION_ERROR` — invalid `role`/`roleSlug`, cross-tenant `user_id`/`org_id`, both `substitute_user_id` and `substitute_org_id` set, or `approve-pengganti` without a proposed substitute ID.

### Dependencies

*   `internal/event`, `internal/cantus`, `internal/org`, `internal/ref`, `internal/tenant`, `internal/user` (note: `internal/agent` depends on `internal/liturgi` via the MCP bridge; `liturgi` does not import `internal/agent`).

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
*   **Cons**: `liturgi_list_misa` is named for parish Mass schedules (causing LLM tool-selection ambiguity) and dumps all `lagu` and unrelated `petugas` rows into the prompt context.
*   **Reason for Rejection**: A dedicated `liturgi_list_tugas` tool paired with `liturgi_respond_tugas` removes ambiguity and eliminates unnecessary token payload.

### Alternative D: Cross-Feature `tugas_list` Tool or Parish-Wide Non-Admin `user_search`

*   **Pros**: Single tool across org/event/liturgy tasks or direct parish-wide substitute lookup by any user.
*   **Cons**: Blurs `liturgi` feature boundaries and exposes parish-wide user PII to non-admin users.
*   **Reason for Rejection**: Keeping `liturgi_list_tugas` inside `liturgi` preserves feature isolation, and scoping substitute lookup to `org_list_members` via each role's `liturgi_bidang.org_id` avoids parish-wide PII exposure.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Strict tenant (`paroki_id`) isolation on all endpoints and MCP tools. Per-field RBAC (`canManageRole`), song RBAC (`canManageLagu`), and org-scoped `org_list_members` substitute lookup enforce least-privilege access without parish-wide PII leaks.
*   **Performance & Latency**:
    *   Indexes on `(paroki_id, event_id)`, `(event_id, role)`, `(event_id, urutan)`, `(paroki_id, user_id)`, `(paroki_id, org_id)`, `(paroki_id, status)`, and `(cantus_id)` ensure schedule matrix queries, officer filters, and `IsCantusInUse` checks use indexed lookups rather than sequential scans. `ListMyTugas` skips `liturgi_lagu` queries.
*   **Rollout & Rollback**:
    *   `StartReminderScheduler` deduplicates via `user_notification_logs` and honors user Quiet Hours (`22:00-06:00`), preventing duplicate push notifications on service restarts.

--------------------------------------------------------------------------------

## Risks & Mitigations

*   **Quiet Hours vs. Early Morning Masses (`h-1h`)**: Reminders falling inside `22:00-06:00` in `users.timezone` are skipped during the quiet window rather than sent at night or queued past Mass start; parishes rely on `h-24h` for early-morning Masses.
*   **Org-Assigned Reminder Recipients**: For slots where `org_id != nil && user_id == nil`, reminders target `org:admin` of `org_id` (not every org member) to prevent broadcast spam.
*   **Concurrent `RespondPetugas` and `approve-pengganti`**: Both mutations run inside a database transaction (`SELECT FOR UPDATE` / conditional update) so a simultaneous decline/confirm cannot overwrite an atomic substitute promotion.
*   **Substitute Lookup for Non-Members of `bidangOrgId`**: When `org_list_members` returns `403 ORG_FORBIDDEN` or `bidangOrgId` is unset, the agent falls back to free-text `substituteName` or plain decline after user confirmation.

--------------------------------------------------------------------------------

## Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [API Response Standard](./api.md)
*   [Tauri v2 & Native Push](./tauri.md)
*   [Cantus (`cantus`)](./cantus.md)
*   [Event (`event`)](./event.md)
*   [Organization (`org`)](./org.md)
*   [Reference (`ref`)](./ref.md)
*   [Tenant (`tenant`)](./tenant.md)
*   [User (`user`)](./user.md)
*   [AI Agent (`agent`)](./agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Phase 1: Backend Domain, Repository, Service & Unit Tests

1.  **`internal/liturgi/domain/dto.go` [Modify]**
    *   **What & Why**: Add `ListLiturgiTugasRequest` (`From *time.Time`, `To *time.Time`, `Role string`, `Status string`, `EventStatus string`, `Limit int` — all with `json` tags) and `LiturgiTugasResponse` (`PetugasID uuid.UUID` `json:"petugasId"`, `EventID uuid.UUID` `json:"eventId"`, `EventTitle string` `json:"eventTitle"`, `StartAt time.Time` `json:"startAt"`, `EndAt time.Time` `json:"endAt"`, `Location *string` `json:"location,omitempty"`, `Role string` `json:"role"`, `SlotLabel *string` `json:"slotLabel,omitempty"`, `Status string` `json:"status"`, `AssignmentScope string` `json:"assignmentScope"`, `AssignedName string` `json:"assignedName"`, `BidangOrgID *uuid.UUID` `json:"bidangOrgId,omitempty"`, `SubstituteName *string` `json:"substituteName,omitempty"`, `CanRespond bool` `json:"canRespond"`, `Note *string` `json:"note,omitempty"`) so `ListMyTugas` returns typed domain objects without `liturgi_lagu`.
2.  **`internal/liturgi/repo/repo.go` [Modify]**
    *   **What & Why**: Add `Status string` to `PetugasEventFilter` and filter `liturgipetugas.StatusEQ(liturgipetugas.Status(in.Status))` inside `ListMatchingEventIDsForPetugas` when `in.Status != ""`.
3.  **`internal/liturgi/service/service.go` [Modify]**
    *   **What & Why**: Add `ListMyTugas(ctx context.Context, p authx.Principal, req domain.ListLiturgiTugasRequest) ([]domain.LiturgiTugasResponse, error)`:
        *   Validate `req.Role` (when non-empty) via `domain.IsValidBidangRole`, `req.Status` (`assigned` | `confirmed` | `declined`), `req.EventStatus` (default `"scheduled"`; validate `scheduled` | `cancelled`), `from > to` (`LITURGI_INVALID_TIME_RANGE`), and `limit` (default `20`, max `50`). Default `from` to `time.Now().UTC()` when nil.
        *   Query `repo.ListMatchingEventIDsForPetugas` (with `AssignedToMe: true`, `Status: req.Status`, `Role: req.Role`); short-circuit returning an empty slice if 0 event IDs match.
        *   Fetch matching events via `events.SearchEvents` (filtered by `from`, `to`, `eventStatus`), load `repo.ListPetugasForEvents` and `repo.ListBidang` (skipping `ListLaguForEvents` and RSVP enrichment).
        *   Resolve `assignmentScope` with precedence `direct` (`row.UserID != nil && *row.UserID == p.UserID`) > `org` (`row.OrgID != nil && memberOrgSet[*row.OrgID]`) > `substitute` (`row.SubstituteUserID != nil && *row.SubstituteUserID == p.UserID` or `row.SubstituteOrgID != nil && memberOrgSet[*row.SubstituteOrgID]`). Set `assignedName` to `row.SubstituteName` (fallback `row.Name`) for `substitute` scope and `row.Name` otherwise.
        *   Compute `canRespond` as `canManageRole(row.Role)` || `direct` || (`row.OrgID != nil && adminOrgSet[*row.OrgID]`) || (`row.SubstituteUserID != nil && *row.SubstituteUserID == p.UserID`) || (`row.SubstituteOrgID != nil && adminOrgSet[*row.SubstituteOrgID]`).
        *   Attach `bidangOrgId` from `liturgi_bidang`, sort deterministically (`event.StartAt ASC`, `row.Role ASC`, `row.CreatedAt ASC`), and cap the flattened slice at `limit`.
4.  **`internal/liturgi/service/petugas.go` [Modify]**
    *   **What & Why**: Wrap `RespondPetugas` in a database transaction and split `isPrimaryOrManager` (`canEdit || (existing.UserID != nil && *existing.UserID == p.UserID) || orgAdmin(existing.OrgID)`) from `isProposedSubstitute` (`(existing.SubstituteUserID != nil && *existing.SubstituteUserID == p.UserID) || (existing.SubstituteOrgID != nil && s.orgs != nil && orgAdmin(*existing.SubstituteOrgID))`), with `isPrimaryOrManager` taking precedence:
        *   If `isPrimaryOrManager`: `confirmed` sets `status = "confirmed"` and clears `substitute_*`; `declined` sets `status = "declined"`, optionally sets `substitute_*`, and calls `notifySubstituteProposed`.
        *   If `isProposedSubstitute`: `confirmed` atomically promotes `substitute_*` into primary `UserID`/`OrgID`/`Name`, clears `substitute_*`, sets `status = "confirmed"`, and emits `s.notifySubstituteApproved`; `declined` keeps `status = "declined"` and clears `substitute_*` without calling `notifySubstituteProposed`.
5.  **`internal/liturgi/liturgi_test.go` [Modify]**
    *   **What & Why**: Add service tests covering `ListMyTugas` (`eventStatus` default `"scheduled"` excluding cancelled/deleted, `from = now` default, `limit` max 50, `bidangOrgId` nil vs populated, `canRespond` false for non-admin org member) and `RespondPetugas` proposed-substitute `confirmed` (atomic promotion + `liturgi_substitute_approved`) vs `declined` (clears `substitute_*`, no `notifySubstituteProposed`).
    *   *Phase 1 Checkpoint*: `go test -race ./internal/liturgi/...`

### Phase 2: MCP Tools & MCP Contract Tests

6.  **`internal/liturgi/mcp.go` [Modify]**
    *   **What & Why**:
        *   Add `LiturgiListTugasInput` (`From`, `To`, `Role`, `Status`, `EventStatus`, `Limit`), `LiturgiListTugasOutput` (`Tugas []MCPLiturgiTugas` `json:"tugas"`), `MCPLiturgiTugas` (stringified UUIDs, `time.RFC3339` timestamps formatted via `f.service.ResolveParokiLocation` and `parseMCPTimestampInLocation`), and `mcpListTugas` registered as `"liturgi_list_tugas"`.
        *   Rename MCP tool `"liturgi_respond_petugas"` -> `"liturgi_respond_tugas"` (and rename `LiturgiRespondPetugasInput` -> `LiturgiRespondTugasInput`, `mcpRespondPetugas` -> `mcpRespondTugas`).
        *   Remove `assignedToMe` from `LiturgiListJadwalInput` (`liturgi_list_misa`) to reduce tool-selection ambiguity, and update `RegisterMCP` count to 8 tools.
7.  **`internal/liturgi/mcp_test.go` [Modify]**
    *   **What & Why**: Update `liturgi_respond_petugas` calls to `liturgi_respond_tugas`; add MCP tests verifying `liturgi_list_tugas` omits `lagu` and unrelated `petugas`, defaults `from = now` and `eventStatus = "scheduled"`, caps `limit = 50`, returns `bidangOrgId` and `canRespond`, supports proposed-substitute `liturgi_respond_tugas`, and omits `assignedToMe` from `liturgi_list_misa`.
    *   *Phase 2 Checkpoint*: `go test -race ./internal/liturgi/...`

### Phase 3: Agent Routing, Prompts, Agent Tests & Documentation

8.  **`internal/agent/service/supervisor.go` and `internal/agent/service/mcp_bridge_test.go` [Modify]**
    *   **What & Why**: Update `gregorius` description in `supervisor.go` and the hardcoded tool-name slice in `mcp_bridge_test.go` to replace `liturgi_respond_petugas` with `liturgi_list_tugas` and `liturgi_respond_tugas`.
9.  **`internal/agent/prompts/gregorius.md` and `internal/agent/prompts/gabriel.md` [Modify]**
    *   **What & Why**: Instruct **Gregorius** to use `liturgi_list_tugas` for personal duty queries, ask the user to choose when >1 Mass matches, allow declining without a substitute, and call `liturgi_respond_tugas`. Instruct **Gabriel** to delegate substitute name lookups to **Rafael** (`org_list_members` with `bidangOrgId`) when a substitute is named, always confirm matched candidates with the user before submitting, and inform the user on `403 ORG_FORBIDDEN`, 0 matches, or unset `bidangOrgId` (retry name, free-text `substituteName`, or plain decline).
10. **`internal/liturgi/EGM.md`, `internal/liturgi/domain/EGM.md`, `internal/liturgi/service/EGM.md`, `docs/designs/agent.md`, and `docs/designs/liturgi.md` [Modify]**
    *   **What & Why**: Update EGM contracts and `agent.md` to reflect 8 `liturgi_*` MCP tools, `ListMyTugas`, `RespondPetugas` substitute parity, and the Gabriel–Rafael–Gregorius duty confirmation flow (and set `Status: Approved` in `docs/designs/liturgi.md` after implementation).
    *   *Phase 3 Checkpoint*: `mise run qc:api && go test -race ./internal/liturgi/... ./internal/agent/...`

### Verification Plan

*   **Compilation & Static Checks**: `mise run qc:api` (`gofmt`, `go vet`, lint, `govulncheck`)
*   **Unit & Integration Tests**: `go test -race ./internal/liturgi/... ./internal/agent/...`
*   **Contract Assertions** (via `internal/liturgi/mcp_test.go` and `internal/liturgi/liturgi_test.go`): Confirm `liturgi_list_tugas` omits `lagu` and unrelated `petugas`, defaults `from = now` and `eventStatus = "scheduled"`, exposes `bidangOrgId` and `canRespond`, and `liturgi_respond_tugas` authorizes and promotes proposed substitutes.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
