# Klerus (`klerus`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Klerus (`klerus`) feature manages the Catholic clergy directory (`klerus`: Diakon, Imam, Uskup) and their assignment and mutation history (`klerus_penugasan`) across Keuskupan, Kevikepan, and Paroki levels. It provides single-leader auto-rotation (`uskup`, `vikep`, `pastor_kepala`, `administrator_paroki`), write-through syncing to `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, and `ref.paroki.pastor`, scoped authorization, MCP tools for sub-agent **Rafael**, and an Inductive UI under `/klerus`.

## The Problem

Clergy leadership names stored as plain text fields on `ref.keuskupan`, `ref.kevikepan`, and `ref.paroki` lack historical tracking, congregation metadata, formatted ecclesiastical titles, and automatic handoff when bishops, episcopal vicars, or parish pastors rotate.

To solve this, Domus introduces a master `klerus` directory paired with a `klerus_penugasan` assignment ledger that computes canonical display names (`FormatNamaTampilan`), rotates single-leader appointments automatically on activation, syncs active leaders write-through to `ref`, and guards territorial/congregation reference records from deletion while in use.

## Goals

*   Maintain a master clergy directory (`klerus`) with natural key `kode`, ordination level (`diakon`, `imam`, `uskup`), type (`diosesan`, `religius`), `ref.Lookup` (`kongregasi`) validation, status lifecycle, and canonical `FormatNamaTampilan` formatting.
*   Track clergy appointments across `keuskupan`, `kevikepan`, and `paroki` scopes (`klerus_penugasan`) with automatic single-leader rotation (`uskup`, `vikep`, `pastor_kepala`, `administrator_paroki`) and write-through syncing to `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, and `ref.paroki.pastor`.
*   Enforce scoped authorization across `user:super-admin`, `tenant:keuskupan-admin`, and `tenant:paroki-admin`, plus deletion guards (`409 KLERUS_IN_USE` and `409 REF_IN_USE`).
*   Expose 5 MCP tools (`klerus_search`, `klerus_get`, `klerus_create`, `klerus_update`, `klerus_set_penugasan`) wired to sub-agent **Rafael**, add `/klerus` to `agent_navigate`, and provide Inductive UI pages under `/klerus*`.

## Non-Goals

*   Dedicated `klerus:admin` Casbin role (reuses `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`).
*   Foreign-key references from `liturgi` or `umat_sakramen`.
*   Clergy payroll or canon-law administration.

## Open Questions

*   **Atomic `penugasanAwal` on clergy creation**: `POST /api/klerus` and `klerus_create` do not currently accept an atomic `penugasanAwal` payload; the UI performs two sequential requests (`useCreateKlerus` followed by optional `useCreateKlerusPenugasan`). Decide whether to add an atomic transactional `penugasanAwal` field in a future iteration.
*   **`klerus.user_id` user existence validation**: `klerus.user_id` uniqueness is currently checked via `UserLinkedActive` without validating user existence via `user.GetUser`. Decide whether to wire a user-existence lookup check against `internal/user`.

## Critical User Journeys (CUJs)

### CUJ 1: Diocese Admin Registers Clergy and Records Initial Assignment

*   **Given**: An authenticated `user:super-admin` or `tenant:keuskupan-admin` navigates to `/klerus/new`.
*   **When**: The admin submits a clergy profile (`POST /api/klerus`) with `tahbisan`, `jenis` (`religius` requires an active `kongregasi` lookup), and optional `kode`, followed by an assignment (`POST /api/klerus/:id/penugasan`).
*   **Then**: The profile is persisted with an auto-generated or validated `kode` and formatted `namaTampilan`; if the assignment activates a single-leader role (`uskup`, `vikep`, `pastor_kepala`, `administrator_paroki`), the previous holder is closed (`aktif = false`, `tanggal_selesai` populated) and `namaTampilan` is synced write-through to `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, or `ref.paroki.pastor`.

### CUJ 2: Parish Admin Manages Parish-Level Assignments

*   **Given**: An authenticated `tenant:paroki-admin` opens `/klerus/:klerusId`.
*   **When**: The parish admin adds, updates, or deletes a `scope_type = 'paroki'` assignment for their active `paroki_id`, or attempts to edit the master `klerus` profile.
*   **Then**: Parish-scoped assignment mutations succeed with auto-rotate and `ref.paroki.pastor` sync, while any attempt to mutate the master `klerus` profile or an out-of-scope unit returns `403 KLERUS_FORBIDDEN`.

### CUJ 3: Clergy Status Change to `wafat` or `emeritus` and Deletion Guards

*   **Given**: A clergy record has one or more active assignments (`aktif = true`) in `klerus_penugasan`.
*   **When**: An admin attempts `DELETE /api/klerus/:id`, or updates `klerus.status` to `wafat` or `emeritus` via `PATCH /api/klerus/:id`.
*   **Then**: Soft-deleting a clergy record with active assignments is rejected with `409 KLERUS_IN_USE`; updating `status` to `wafat` or `emeritus` unconditionally closes all active assignments; and `ref` deletion checks (`IsKeuskupanInUseByKlerus`, `IsKevikepanInUseByKlerus`, `IsParokiInUseByKlerus`, `IsKongregasiInUseByKlerus`) block deleting referenced territorial or congregation records with `409 REF_IN_USE`.

## Technical Plan (Architecture)

### High-Level Architecture

```text
Web UI (/klerus, /klerus/new, /klerus/:id, /klerus/:id/penugasan/*)  &  Sub-Agent Rafael (MCP)
  │  HTTP JSON (RequireAuth)                                            │  5 MCP Tools
  ▼                                                                     ▼
internal/klerus/handler/                                    internal/klerus/mcp.go
  └──────────────────────────┬──────────────────────────────────────────┘
                             ▼
             internal/klerus/service/service.go
               ├── ent/schema/{klerus,klerus_penugasan}.go
               ├── FormatNamaTampilan (internal/klerus/domain/dto.go)
               ├── Scoped RBAC (super-admin / keuskupan-admin / paroki-admin)
               ├── Single-Leader Auto-Rotate + ref Write-Through Sync
               └── internal/ref (HasActiveLookup, Get*, Sync*, SetKlerusInUseChecker)
```

### Data Model & State

#### `klerus` (`ent/schema/klerus.go`)

Mixins: `IDMixin`, `AuditMixin`, `SoftDeleteMixin`.

*   **Fields:**
    *   `kode` (`string`, slug `^[a-z0-9][a-z0-9_-]{1,63}$`, auto-generated from `nama` if omitted)
    *   `nama` (`string`, title-free)
    *   `tahbisan` (`enum`: `'diakon' | 'imam' | 'uskup'`, no DB default)
    *   `jenis` (`enum`: `'diosesan' | 'religius'`, no DB default)
    *   `kongregasi` (`*string`, required when `religius`, `NULL` when `diosesan`, validated via `ref.HasActiveLookup(ctx, "kongregasi", kode)`)
    *   `keuskupan_id` (`*uuid.UUID`)
    *   `user_id` (`*uuid.UUID`)
    *   `tempat_lahir` (`*string`)
    *   `tanggal_lahir` (`*time.Time`, RFC 3339)
    *   `tanggal_tahbisan` (`*time.Time`, RFC 3339)
    *   `telepon` (`*string`, E.164)
    *   `email` (`*string`, lowercase)
    *   `foto_url` (`*string`)
    *   `status` (`enum`: `'aktif' | 'cuti_studi' | 'emeritus' | 'wafat' | 'nonaktif'`, default `'aktif'`)
    *   `catatan` (`*string`)
*   **Edge:** `penugasan` -> `KlerusPenugasan`.
*   **Indexes:** partial unique `(kode) WHERE deleted_at IS NULL`, partial unique `(user_id) WHERE user_id IS NOT NULL AND deleted_at IS NULL`, `(keuskupan_id, status)`, `(tahbisan, jenis, status)`, `(nama)`.

#### `klerus_penugasan` (`ent/schema/klerus_penugasan.go`)

Mixins: `IDMixin`, `AuditMixin` (hard-delete).

*   **Fields:**
    *   `klerus_id` (`uuid.UUID`)
    *   `scope_type` (`enum`: `'keuskupan' | 'kevikepan' | 'paroki'`)
    *   `keuskupan_id` (`*uuid.UUID`, optional/nillable)
    *   `kevikepan_id` (`*uuid.UUID`)
    *   `paroki_id` (`*uuid.UUID`)
    *   `jabatan` (`enum`: `'uskup' | 'vikjen' | 'sekjen' | 'ekonom' | 'vikep' | 'pastor_kepala' | 'pastor_rekan' | 'administrator_paroki' | 'diakon' | 'lainnya'`)
    *   `keterangan_jabatan` (`*string`)
    *   `nomor_sk` (`*string`)
    *   `tanggal_mulai` (`time.Time`, RFC 3339)
    *   `tanggal_selesai` (`*time.Time`, RFC 3339)
    *   `aktif` (`bool`, default `true`)
    *   `catatan` (`*string`)
*   **Edge:** `klerus` -> `Klerus`.
*   **Indexes:** `(klerus_id, aktif)`, `(scope_type, keuskupan_id, aktif)`, `(scope_type, kevikepan_id, aktif)`, `(scope_type, paroki_id, aktif)`, `(jabatan, aktif)`.

### HTTP Endpoints (`internal/klerus/handler`, `RequireAuth`)

*   `POST /api/klerus/search` (`200`) — search clergy (`q`, `filter`: `kode`, `keuskupanId`, `kevikepanId`, `parokiId`, `jabatan`, `tahbisan`, `jenis`, `kongregasi`, `status`, `penugasanAktif`, cursor pagination). `KlerusResponse` (`internal/klerus/domain/dto.go`) returns `namaTampilan` and `penugasan` (does not return `kongregasiLabel` or `penugasanAktif`).
*   `GET /api/klerus/:id` (`200`) — clergy detail + `penugasan` list. `KlerusPenugasanResponse` includes `klerusNama` and `klerusNamaTampilan` (does not hydrate `keuskupanNama`, `kevikepanNama`, `parokiNama`).
*   `POST /api/klerus` (`201`) — create master clergy profile (`user:super-admin` or `tenant:keuskupan-admin`; does not accept `penugasanAwal` — UI creates profile then assignment in two requests).
*   `PATCH /api/klerus/:id` (`200`) — update master clergy profile (`user:super-admin` or `tenant:keuskupan-admin`).
*   `DELETE /api/klerus/:id` (`204`) — soft-delete clergy profile (`409 KLERUS_IN_USE` if any `aktif = true` assignment exists).
*   `POST /api/klerus/penugasan/search` (`200`) — search assignments across clergy.
*   `POST /api/klerus/:id/penugasan` (`201`), `PATCH /api/klerus/:id/penugasan/:penugasanId` (`200`), `DELETE /api/klerus/:id/penugasan/:penugasanId` (`204`, hard-delete) — manage assignments with auto-rotate & `ref` sync.

### Go Facade, Casbin, MCP & UI

*   **Go Facade (`internal/klerus/klerus.go`):** Exports `PermKlerus`, `GetKlerus`, `IsKeuskupanInUseByKlerus`, `IsKevikepanInUseByKlerus`, `IsParokiInUseByKlerus`, `IsKongregasiInUseByKlerus` (wired via `refFeature.SetKlerusInUseChecker` in `cmd/domus/serve.go`).
*   **Casbin (`RegisterPermissions`):** Registers `klerus:klerus` policies on `authz.DomainGlobal` (`"*"`), with keuskupan/paroki scope enforcement in `internal/klerus/service/service.go`.
*   **MCP Tools (`internal/klerus/mcp.go`, wired to sub-agent `Rafael`):** `klerus_search` (does not auto-default `parokiId` to `activeParokiID`), `klerus_get`, `klerus_create`, `klerus_update`, `klerus_set_penugasan`.
*   **UI Routes (`ui/app/features/klerus/routes.ts`):** `/klerus` (`KlerusDirectoryPage.tsx`), `/klerus/new` (`KlerusCreatePage.tsx` — submits `useCreateKlerus` then optional `useCreateKlerusPenugasan`), `/klerus/:klerusId` (`KlerusDetailPage.tsx`), `/klerus/:klerusId/penugasan/new`, `/klerus/:klerusId/penugasan/:penugasanId/edit` (`KlerusPenugasanFormPage.tsx`).

### Behavior, Invariants & Side Effects

*   **`FormatNamaTampilan` (`internal/klerus/domain/dto.go`):**
    *   `uskup` + `diosesan` -> `"Mgr. <nama>"`; `uskup` + `religius` -> `"Mgr. <nama>, <Singkatan>"`.
    *   `imam` + `diosesan` -> `"RD. <nama>, Pr"`; `imam` + `religius` -> `"RP. <nama>, <Singkatan>"`.
    *   `diakon` + `diosesan` -> `"Diakon <nama>"`; `diakon` + `religius` -> `"Diakon <nama>, <Singkatan>"`.
*   **Authorization (`internal/klerus/service/service.go`):**
    *   Read endpoints: all authenticated `user:user`.
    *   Master `klerus` write (`requireKlerusProfileWrite`): `user:super-admin` and `tenant:keuskupan-admin` (for matching `keuskupanId`) only; `tenant:paroki-admin` is rejected with `403 KLERUS_FORBIDDEN`.
    *   Assignment write (`klerus_penugasan`): `user:super-admin` (all scopes), `tenant:keuskupan-admin` (within their `keuskupan_id`), `tenant:paroki-admin` (`scope_type = 'paroki'` for their active `paroki_id` only).
*   **Single-Leader Auto-Rotate & `ref` Sync:**
    *   Activating `uskup` (per keuskupan), `vikep` (per kevikepan), or `pastor_kepala` / `administrator_paroki` (per paroki) closes the previous active holder (`aktif = false`, fills `tanggal_selesai`) and writes `namaTampilan` through to `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, or `ref.paroki.pastor`.
    *   Updating `klerus.status` to `wafat` or `emeritus` unconditionally closes all active assignments (`service.go`).
    *   Non-single roles (`pastor_rekan`, `diakon`, `vikjen`, `sekjen`, `ekonom`, `lainnya`) allow parallel active holders; a single clergy member may hold multiple concurrent assignments across units.

### Errors & Edge Cases

*   `403 KLERUS_FORBIDDEN` — out-of-scope mutation or `tenant:paroki-admin` attempting master `klerus` write.
*   `404 KLERUS_NOT_FOUND` / `404 KLERUS_PENUGASAN_NOT_FOUND`.
*   `409 KLERUS_CODE_CONFLICT` / `409 KLERUS_USER_ALREADY_LINKED` / `409 KLERUS_IN_USE`.
*   `422 VALIDATION_ERROR` — invalid `(scope_type, jabatan)` pair, `tanggal_selesai < tanggal_mulai`, or `religius` without active `kongregasi` lookup.

### Dependencies

*   `internal/ref` (`HasActiveLookup`, `GetKeuskupan`, `GetKevikepan`, `GetParoki`, `SyncKeuskupanUskup`, `SyncKevikepanVikep`, `SyncParokiPastor`, `SetKlerusInUseChecker`).

## Alternatives Considered

### Alternative A: Dedicated `klerus:admin` Casbin Role

*   **Pros**: Isolates clergy management into its own role assignment workflow.
*   **Cons**: Adds redundant role administration overhead on top of existing ecclesiastical hierarchy roles (`super-admin`, `keuskupan-admin`, `paroki-admin`).
*   **Reason for Rejection**: Rejected by author: reusing `user:super-admin`, `tenant:keuskupan-admin`, and `tenant:paroki-admin` with service-level scope checks matches diocesan and parish governance directly.

### Alternative B: Foreign-Key References from `liturgi` or `umat_sakramen` to `klerus`

*   **Pros**: Enforces referential integrity between sacraments/Masses and clergy records.
*   **Cons**: Requires registering visiting or historical external priests in `klerus` before recording sacraments or Masses.
*   **Reason for Rejection**: Rejected by author: `klerus` remains decoupled from `liturgi` and `umat_sakramen` to avoid blocking sacramental and liturgical data entry.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Service-layer authorization enforces strict territorial scoping: `tenant:keuskupan-admin` is bound to their `keuskupan_id`, `tenant:paroki-admin` is restricted to `scope_type = 'paroki'` assignments within their active `paroki_id` and blocked from master profile writes.
    *   Partial unique indexes prevent duplicate active `kode` values and duplicate active `user_id` links.
*   **Performance & Latency**:
    *   Composite indexes on `(keuskupan_id, status)`, `(tahbisan, jenis, status)`, `(scope_type, keuskupan_id/kevikepan_id/paroki_id, aktif)`, and `(jabatan, aktif)` support cursor-paginated directory and assignment searches.
*   **Rollout & Rollback**:
    *   Write-through sync keeps `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, and `ref.paroki.pastor` populated for existing consumers without breaking downstream reads.

--------------------------------------------------------------------------------

### Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Reference (`ref`)](./ref.md)
*   [Tenant (`tenant`)](./tenant.md)
*   [AI Agent (`agent`)](./agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/{klerus,klerus_penugasan}.go` (Implemented)

*   **Type / Scope**: Ent Go Schemas
*   **Proposed Changes**: Define `Klerus` (with `SoftDeleteMixin`, partial unique `kode` and `user_id` indexes) and `KlerusPenugasan` (hard-delete, scope/role/active indexes).

#### 2. `internal/klerus/{klerus.go,mcp.go,domain/dto.go}` (Implemented)

*   **Type / Scope**: Go Feature Facade, DTOs & MCP Registration
*   **Proposed Changes**: Export `PermKlerus`, `GetKlerus`, `Is*InUseByKlerus` guards, `FormatNamaTampilan`, response DTOs, and 5 `klerus_*` MCP tools wired to sub-agent **Rafael**.

#### 3. `internal/klerus/{handler/,service/service.go}` (Implemented)

*   **Type / Scope**: Go HTTP Handlers & Business Service
*   **Proposed Changes**: Implement clergy/assignment search and CRUD, scoped authorization (`requireKlerusProfileWrite` and assignment scope checks), single-leader auto-rotation, status-driven assignment closure (`wafat`/`emeritus`), and `ref` write-through sync.

#### 4. `ui/app/features/klerus/routes.ts` & Pages (Implemented)

*   **Type / Scope**: React TypeScript Frontend Feature
*   **Proposed Changes**: Implement `/klerus` (`KlerusDirectoryPage.tsx`), `/klerus/new` (`KlerusCreatePage.tsx`), `/klerus/:klerusId` (`KlerusDetailPage.tsx`), and `/klerus/:klerusId/penugasan/{new,:penugasanId/edit}` (`KlerusPenugasanFormPage.tsx`).

### Verification Plan

*   **Compilation/Build**: `go build ./...` and `cd ui && bun run typecheck`
*   **Unit Tests**: `go test ./internal/klerus/...` and `cd ui && bun run test`
*   **E2E/Integration**: Verify `FormatNamaTampilan` rules, single-leader auto-rotate and `ref` sync, scoped RBAC (`403 KLERUS_FORBIDDEN`), `409 KLERUS_IN_USE` / `409 REF_IN_USE` guards, and MCP tool execution via sub-agent **Rafael**.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
