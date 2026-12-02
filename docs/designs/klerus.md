# Klerus (`klerus`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Klerus (`klerus`) feature manages the Catholic clergy directory (`klerus`: `diakon` deacon, `imam` priest, `uskup` bishop) and their assignment and mutation (*mutasi*) ledger (`klerus_penugasan`) across diocese (*keuskupan*), vicariate (*kevikepan*), and parish (*paroki*) levels. It provides canonical display name (*namaTampilan*) formatting (`FormatNamaTampilan`), single-leader auto-rotation (`uskup`, `vikep`, `pastor_kepala`, `administrator_paroki`), write-through syncing to `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, and `ref.paroki.pastor`, scoped authorization, 5 MCP tools for sub-agent **Rafael** (the clergy/pastoral AI assistant), and SPA UI pages under `/klerus`.

## The Problem

Clergy leadership names stored as plain text fields on `ref.keuskupan`, `ref.kevikepan`, and `ref.paroki` lack historical tracking, congregation metadata, formatted ecclesiastical titles, and automatic handoff when bishops, episcopal vicars, or parish pastors rotate.

To solve this, Domus introduces a master `klerus` directory paired with a `klerus_penugasan` assignment ledger that computes canonical display names (`FormatNamaTampilan`), rotates single-leader appointments automatically on activation, syncs active leaders write-through to `ref`, and guards territorial/congregation reference records from deletion while in use.

## Goals

*   Maintain a master clergy directory (`klerus`) with natural key `kode`, ordination level (`tahbisan`: `diakon`, `imam`, `uskup`), clergy type (`jenis`: `diosesan` diocesan, `religius` religious order), `ref.Lookup` (`kongregasi`) validation, status lifecycle, and canonical `FormatNamaTampilan` formatting.
*   Track clergy appointments (*penugasan*) across `keuskupan`, `kevikepan`, and `paroki` scopes (`klerus_penugasan`) with automatic single-leader rotation (`uskup`, `vikep`, `pastor_kepala`, `administrator_paroki`) and write-through syncing to `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, and `ref.paroki.pastor`.
*   Enforce scoped authorization across `user:super-admin`, `tenant:keuskupan-admin`, and `tenant:paroki-admin`, plus deletion guards (`409 KLERUS_IN_USE` and `409 REF_IN_USE`).
*   Expose 5 MCP tools (`klerus_search`, `klerus_get`, `klerus_create`, `klerus_update`, `klerus_set_penugasan`) wired to sub-agent **Rafael**, add `/klerus` to `agent_navigate` (SPA route navigation tool), and provide React Router SPA pages under `/klerus*`.

## Non-Goals

*   Dedicated `klerus:admin` Casbin role (reuses `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`).
*   Foreign-key references from `liturgi` or `umat_sakramen`.
*   Clergy payroll or canon-law administration.
*   Atomic `penugasanAwal` payload on `POST /api/klerus` or `klerus_create` (the UI performs two sequential requests: `useCreateKlerus` followed by optional `useCreateKlerusPenugasan`).
*   Cross-feature response hydration (`kongregasiLabel`, `penugasanAktif`, `keuskupanNama`, `kevikepanNama`, `parokiNama`) or auto-defaulting `parokiId` to `activeParokiID` in `klerus_search`.

--------------------------------------------------------------------------------

## Critical User Journeys (CUJs)

### CUJ 1: Diocese Admin Registers Clergy and Records Initial Assignment

*   **Given**: An authenticated `user:super-admin` or `tenant:keuskupan-admin` navigates to `/klerus/new`.
*   **When**: The admin submits a clergy profile (`POST /api/klerus`) with `tahbisan`, `jenis` (`religius` requires an active `kongregasi` lookup), and optional `kode`, followed by an assignment (`POST /api/klerus/:id/penugasan`).
*   **Then**: The profile is persisted with an auto-generated or validated `kode` and formatted `namaTampilan`; if the assignment activates a single-leader role (`uskup`, `vikep`, `pastor_kepala`, `administrator_paroki`), the previous holder is closed (`aktif = false`, `tanggal_selesai` populated) and `namaTampilan` is synced write-through to `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, or `ref.paroki.pastor`.

### CUJ 2: Parish Admin Manages Parish-Level Assignments

*   **Given**: An authenticated `tenant:paroki-admin` opens `/klerus/:klerusId`.
*   **When**: The parish admin adds, updates, or deletes a `scope_type = 'paroki'` assignment for a `paroki_id` where they hold `tenant:paroki-admin`, or attempts to edit the master `klerus` profile.
*   **Then**: Parish-scoped assignment mutations succeed with auto-rotate and `ref.paroki.pastor` sync, while any attempt to mutate the master `klerus` profile or an out-of-scope unit returns `403 KLERUS_FORBIDDEN`.

### CUJ 3: Clergy Status Change to `wafat` or `emeritus` and Deletion Guards

*   **Given**: A clergy record has one or more active assignments (`aktif = true`) in `klerus_penugasan`.
*   **When**: An admin attempts `DELETE /api/klerus/:id`, or updates `klerus.status` to `wafat` or `emeritus` via `PATCH /api/klerus/:id`.
*   **Then**: Soft-deleting a clergy record with active assignments is rejected with `409 KLERUS_IN_USE`; updating `status` to `wafat` or `emeritus` unconditionally closes all active assignments and re-syncs affected `ref` leader fields; and `ref` deletion checks (`IsKeuskupanInUseByKlerus`, `IsKevikepanInUseByKlerus`, `IsParokiInUseByKlerus`, `IsKongregasiInUseByKlerus`) block deleting referenced territorial or congregation records with `409 REF_IN_USE`.

--------------------------------------------------------------------------------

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
    *   `nama` (`string`, title-free, max 200 chars)
    *   `tahbisan` (`enum`: `'diakon'` | `'imam'` | `'uskup'`, no DB default)
    *   `jenis` (`enum`: `'diosesan'` | `'religius'`, no DB default)
    *   `kongregasi` (`*string`, required when `religius`, `NULL` when `diosesan`, validated via `ref.HasActiveLookup(ctx, uuid.Nil, "kongregasi", code)`)
    *   `keuskupan_id` (`*uuid.UUID`)
    *   `user_id` (`*uuid.UUID`)
    *   `tempat_lahir` (`*string`, birthplace)
    *   `tanggal_lahir` (`*time.Time`, RFC 3339 birth date)
    *   `tanggal_tahbisan` (`*time.Time`, RFC 3339 ordination date)
    *   `telepon` (`*string`, Indonesian `0`/`62` prefixes normalized to E.164 `+62...`)
    *   `email` (`*string`, lowercase)
    *   `foto_url` (`*string`)
    *   `status` (`enum`: `'aktif'` active | `'cuti_studi'` study leave | `'emeritus'` retired | `'wafat'` deceased | `'nonaktif'` inactive, default `'aktif'`)
    *   `catatan` (`*string`, notes)
*   **Edge:** `penugasan` -> `KlerusPenugasan`.
*   **Indexes:** partial unique `(kode) WHERE deleted_at IS NULL`, partial unique `(user_id) WHERE user_id IS NOT NULL AND deleted_at IS NULL`, `(keuskupan_id, status)`, `(tahbisan, jenis, status)`, `(nama)`.

#### `klerus_penugasan` (`ent/schema/klerus_penugasan.go`)

Mixins: `IDMixin`, `AuditMixin` (hard-delete).

*   **Fields:**
    *   `klerus_id` (`uuid.UUID`)
    *   `scope_type` (`enum`: `'keuskupan'` | `'kevikepan'` | `'paroki'`)
    *   `keuskupan_id` (`*uuid.UUID`, resolved from `ref.GetKevikepan` / `ref.GetParoki` when not provided directly)
    *   `kevikepan_id` (`*uuid.UUID`)
    *   `paroki_id` (`*uuid.UUID`)
    *   `jabatan` (`enum`: `'uskup'` bishop | `'vikjen'` vicar general | `'sekjen'` chancellor/secretary | `'ekonom'` bursar | `'vikep'` episcopal vicar | `'pastor_kepala'` parish priest | `'pastor_rekan'` assistant priest | `'administrator_paroki'` parish administrator | `'diakon'` deacon | `'lainnya'` other)
    *   `keterangan_jabatan` (`*string`, custom role label)
    *   `nomor_sk` (`*string`, appointment decree number)
    *   `tanggal_mulai` (`time.Time`, RFC 3339 start date)
    *   `tanggal_selesai` (`*time.Time`, RFC 3339 end date)
    *   `aktif` (`bool`, default `true`)
    *   `catatan` (`*string`)
*   **Edge:** `klerus` -> `Klerus`.
*   **Indexes:** `(klerus_id, aktif)`, `(scope_type, keuskupan_id, aktif)`, `(scope_type, kevikepan_id, aktif)`, `(scope_type, paroki_id, aktif)`, `(jabatan, aktif)`.

### HTTP Endpoints (`internal/klerus/handler`, `RequireAuth` authenticated user middleware)

All JSON request bodies reject unknown fields (`DisallowUnknownFields`) and validate DTO tags (`go-playground/validator/v10`).

*   `POST /api/klerus/search` (`200`) — search clergy (`q`, `filter`: `kode`, `keuskupanId`, `kevikepanId`, `parokiId`, `jabatan`, `tahbisan`, `jenis`, `kongregasi`, `status`, `penugasanAktif`, cursor pagination). `KlerusResponse` returns `namaTampilan` and `penugasan`.
*   `GET /api/klerus/:id` (`200`) — clergy detail + `penugasan` list (`KlerusPenugasanResponse` includes `klerusNama` and `klerusNamaTampilan`).
*   `POST /api/klerus` (`201`) — create master clergy profile (`user:super-admin`, or `tenant:keuskupan-admin` with matching `keuskupanId`).
*   `PATCH /api/klerus/:id` (`200`) — update master clergy profile (`user:super-admin`, or `tenant:keuskupan-admin` for matching `keuskupanId`).
*   `DELETE /api/klerus/:id` (`204`) — soft-delete clergy profile and set `status = nonaktif` (`409 KLERUS_IN_USE` if any `aktif = true` assignment exists).
*   `POST /api/klerus/penugasan/search` (`200`) — search assignments across clergy.
*   `POST /api/klerus/:id/penugasan` (`201`), `PATCH /api/klerus/:id/penugasan/:penugasanId` (`200`), `DELETE /api/klerus/:id/penugasan/:penugasanId` (`204`, hard-delete) — manage assignments with auto-rotate & `ref` sync.

### Go Facade, Casbin, MCP & UI

*   **Go Facade (`internal/klerus/klerus.go`):** Exports `PermKlerus`, `GetKlerus`, `IsKeuskupanInUseByKlerus`, `IsKevikepanInUseByKlerus`, `IsParokiInUseByKlerus`, `IsKongregasiInUseByKlerus` (wired via `refFeature.SetKlerusInUseChecker` in `cmd/domus/serve.go`).
*   **Casbin (`RegisterPermissions`):** Registers `klerus:klerus` read/write policies on `authz.DomainGlobal` (`"*"`), while actual keuskupan/paroki write scoping is enforced in `internal/klerus/service/service.go`.
*   **MCP Tools (`internal/klerus/mcp.go`, wired to sub-agent `Rafael`):** `klerus_search`, `klerus_get`, `klerus_create`, `klerus_update`, `klerus_set_penugasan`.
*   **UI Routes (`ui/app/features/klerus/routes.ts`):** `/klerus` (`KlerusDirectoryPage.tsx`), `/klerus/new` (`KlerusCreatePage.tsx`), `/klerus/:klerusId` (`KlerusDetailPage.tsx`), `/klerus/:klerusId/penugasan/new`, `/klerus/:klerusId/penugasan/:penugasanId/edit` (`KlerusPenugasanFormPage.tsx`).

### Behavior, Invariants & Side Effects

*   **`FormatNamaTampilan` (`internal/klerus/domain/dto.go`):**
    *   `uskup` + `diosesan` -> `"Mgr. <nama>"`; `uskup` + `religius` -> `"Mgr. <nama>, <Singkatan>"` (*Mgr.* = Monsignor).
    *   `imam` + `diosesan` -> `"RD. <nama>, Pr"` (*RD.* = Reverendus Dominus, *Pr* = Praja); `imam` + `religius` -> `"RP. <nama>, <Singkatan>"` (*RP.* = Reverendus Pater).
    *   `diakon` + `diosesan` -> `"Diakon <nama>"`; `diakon` + `religius` -> `"Diakon <nama>, <Singkatan>"`.
    *   `<Singkatan>` resolves from a static 16-entry abbreviation map in `internal/klerus/domain/dto.go` (e.g., `svd` -> `SVD`, `ocarm` -> `O.Carm`), falling back to `strings.ToUpper(code)` for other active `kongregasi` lookup codes.
*   **Valid `(scope_type, jabatan)` Pairs:**
    *   `keuskupan`: `uskup`, `vikjen`, `sekjen`, `ekonom`, `lainnya`.
    *   `kevikepan`: `vikep`, `lainnya`.
    *   `paroki`: `pastor_kepala`, `pastor_rekan`, `administrator_paroki`, `diakon`, `lainnya`.
*   **Authorization (`internal/klerus/service/service.go`):**
    *   Read endpoints: any authenticated `user:user`.
    *   Master `klerus` write (`requireKlerusProfileWrite`): `user:super-admin` and `tenant:keuskupan-admin` (for matching `keuskupanId`, and cannot clear `keuskupanId` to `uuid.Nil`); `tenant:paroki-admin` is rejected with `403 KLERUS_FORBIDDEN`.
    *   Assignment write (`requirePenugasanWrite`): `user:super-admin` (all scopes), `tenant:keuskupan-admin` (matching resolved `keuskupan_id`), `tenant:paroki-admin` (`scope_type = 'paroki'` for any `paroki_id` where the caller holds `tenant:paroki-admin` in `authz.ParokiDomain(parokiId)`).
*   **Single-Leader Auto-Rotate & `ref` Sync:**
    *   Activating `uskup` (per keuskupan), `vikep` (per kevikepan), or `pastor_kepala` / `administrator_paroki` (per paroki; mutually exclusive for `ref.paroki.pastor`, so activating either closes the other) atomically closes the previous active holder (`aktif = false`, setting `tanggal_selesai = newStartDate` when `tanggal_selesai IS NULL && tanggal_mulai <= newStartDate`) and writes `namaTampilan` through to `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, or `ref.paroki.pastor`.
    *   Reactivating an assignment (`aktif: true` without `tanggalSelesai`) clears `tanggal_selesai`.
    *   Assignments cannot be created or reactivated with `aktif: true` when `klerus.status` is `wafat`, `emeritus`, or `nonaktif` (`422 VALIDATION_ERROR`).
    *   Updating `klerus.status` to `wafat` or `emeritus` unconditionally closes all active assignments and re-syncs affected `ref` leader fields (`nil` when no active leader remains).
    *   Manual deactivation (`aktif: false`) or hard-deletion (`DELETE`) of a single-leader assignment re-syncs the unit's `ref` leader field (`nil` if vacant).
    *   Non-single roles (`pastor_rekan`, `diakon`, `vikjen`, `sekjen`, `ekonom`, `lainnya`) allow parallel active holders; a single clergy member may hold multiple concurrent assignments across units.

### Errors & Edge Cases

*   `400 BAD_REQUEST` — malformed JSON or unknown request fields (`DisallowUnknownFields`).
*   `403 KLERUS_FORBIDDEN` — out-of-scope mutation, clearing `keuskupanId` by `tenant:keuskupan-admin`, or `tenant:paroki-admin` attempting master `klerus` write.
*   `404 KLERUS_NOT_FOUND` / `404 KLERUS_PENUGASAN_NOT_FOUND`.
*   `409 KLERUS_CODE_CONFLICT` / `409 KLERUS_USER_ALREADY_LINKED` / `409 KLERUS_IN_USE`.
*   `422 VALIDATION_ERROR` — invalid enum (`tahbisan`, `jenis`, `status`, `scopeType`, `jabatan`), missing/over-limit `nama`, invalid `kode`, invalid `email`/`telepon`, non-existent unit ID, invalid `(scope_type, jabatan)` pair, `tanggal_selesai < tanggal_mulai`, `religius` without active `kongregasi` lookup, or activating an assignment for `wafat`/`emeritus`/`nonaktif` clergy.

### Dependencies

*   `internal/ref` (`HasActiveLookup`, `GetKeuskupan`, `GetKevikepan`, `GetParoki`, `SyncKeuskupanUskup`, `SyncKevikepanVikep`, `SyncParokiPastor`, `SetKlerusInUseChecker`).
*   `internal/user` (`authx.Principal` identity and `user:super-admin` / `user:user` roles).
*   `internal/tenant` (`tenant:keuskupan-admin` / `tenant:paroki-admin` domain roles).

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Dedicated `klerus:admin` Casbin Role

*   **Pros**: Isolates clergy management into its own role assignment workflow.
*   **Cons**: Adds redundant role administration overhead on top of existing ecclesiastical hierarchy roles (`super-admin`, `keuskupan-admin`, `paroki-admin`).
*   **Reason for Rejection**: Rejected: reusing `user:super-admin`, `tenant:keuskupan-admin`, and `tenant:paroki-admin` with service-level scope checks matches diocesan and parish governance directly.

### Alternative B: Foreign-Key References from `liturgi` or `umat_sakramen` to `klerus`

*   **Pros**: Enforces referential integrity between sacraments/Masses and clergy records.
*   **Cons**: Requires registering visiting or historical external priests in `klerus` before recording sacraments or Masses.
*   **Reason for Rejection**: Rejected: `klerus` remains decoupled from `liturgi` and `umat_sakramen` to avoid blocking sacramental and liturgical data entry.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Service-layer authorization enforces territorial scoping: `tenant:keuskupan-admin` is bound to their `keuskupan_id`, `tenant:paroki-admin` is restricted to `scope_type = 'paroki'` assignments within their assigned `paroki_id` domains and blocked from master profile writes.
    *   Partial unique indexes prevent duplicate active `kode` values and duplicate active `user_id` links.
*   **Performance & Latency**:
    *   Composite indexes on `(keuskupan_id, status)`, `(tahbisan, jenis, status)`, `(scope_type, keuskupan_id/kevikepan_id/paroki_id, aktif)`, and `(jabatan, aktif)` support cursor-paginated directory and assignment searches.
*   **Rollout & Rollback**:
    *   Write-through sync populates `ref.keuskupan.uskup`, `ref.kevikepan.vikep`, and `ref.paroki.pastor` with formatted `namaTampilan` strings matching the existing plain-text columns. Rollback requires manual data cleanup if `ref` leader columns must revert to prior unformatted text.

## Risks & Mitigations

*   **Post-commit `ref` write-through sync failure**: `syncUnitLeader` runs outside `WithTx` (per cross-feature transaction rules). If `ref.Sync*` fails after DB commit, `service.go` logs a warning instead of returning `500`, leaving `ref` temporarily stale until the next leader mutation.
*   **Concurrent single-leader creation**: `ClosePreviousSingleLeader` uses atomic `UPDATE` statements inside `WithTx`, but without a DB partial unique index on active single-leaders per unit, two simultaneous `READ COMMITTED` inserts could both commit active rows; mitigate by avoiding concurrent leader rotations per unit or adding a partial unique index in a future release.
*   **Two-step UI creation**: `KlerusCreatePage.tsx` calls `useCreateKlerus` then `useCreateKlerusPenugasan`; if step 2 fails, the `klerus` profile remains persisted without an assignment and retrying the form would create a duplicate profile unless the user navigates to the created profile.
*   **Unvalidated `klerus.user_id` existence**: `klerus.user_id` uniqueness is checked via `UserLinkedActive` without calling `internal/user` to verify user existence.
*   **UI unit lookup limit**: `KlerusDetailPage.tsx` fetches `limit: 100` for `keuskupan`/`kevikepan`/`paroki` name maps and falls back to raw UUIDs when a diocese exceeds 100 units.

--------------------------------------------------------------------------------

## Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [API Response Standard](./api.md)
*   [Reference (`ref`)](./ref.md)
*   [Tenant (`tenant`)](./tenant.md)
*   [AI Agent (`agent`)](./agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files & Phased Checkpoints

#### Phase 1: Ent Schemas & Codegen
*   `ent/schema/klerus.go` (Create) — `Klerus` schema with `SoftDeleteMixin`, partial unique `kode` and `user_id` indexes.
*   `ent/schema/klerus_penugasan.go` (Create) — `KlerusPenugasan` schema (hard-delete, scope/role/active indexes).
*   `ent/*` (Generate) — regenerate via `mise run ent`.

#### Phase 2: Backend Feature (`internal/klerus/`) & Cross-Feature Wiring
*   `internal/klerus/domain/dto.go` (Create) — DTOs, enum constants, `PermKlerus`, `KongregasiSingkatan`, `FormatNamaTampilan`, `IsValidScopeJabatan`, `IsSingleLeaderJabatan`.
*   `internal/klerus/domain/errors.go` (Create) — sentinel errors (`ErrKlerusForbidden`, `ErrKlerusNotFound`, `ErrKlerusPenugasanNotFound`, `ErrKlerusCodeConflict`, `ErrKlerusUserAlreadyLinked`, `ErrKlerusInUse`, `ValidationError`).
*   `internal/klerus/repo/repo.go` (Create) — Ent queries, cursor pagination, `WithTx`, atomic `ClosePreviousSingleLeader`, `CloseActiveAssignmentsByKlerus`, `Is*InUse` checks.
*   `internal/klerus/service/service.go` (Create) — business rules, enum/field validation, scoped RBAC (`requireKlerusProfileWrite`, `requirePenugasanWrite`), status guards, `ref` write-through sync.
*   `internal/klerus/handler/handler.go` (Create) — Fiber v3 handlers with `DisallowUnknownFields`, `validator.Struct`, and Swag v2 annotations.
*   `internal/klerus/klerus.go` (Create) — feature facade (`New`, `Register`, `RegisterPermissions`, `GetKlerus`, `Is*InUseByKlerus`).
*   `internal/klerus/mcp.go` (Create) — 5 MCP tools (`klerus_search`, `klerus_get`, `klerus_create`, `klerus_update`, `klerus_set_penugasan`) wired to Rafael.
*   `internal/ref/ref.go` & `cmd/domus/serve.go` (Modify) — wire `SetKlerusInUseChecker` and `RegisterMCP`.
*   `internal/agent/` (Modify) — add `/klerus` to `agent_navigate` and wire `klerus_*` tools to Rafael.
*   `api/swagger.json` & `ui/app/shared/api/schema.d.ts` (Generate) — regenerate via `mise run api`.

#### Phase 3: Frontend Feature (`ui/app/features/klerus/`)
*   `ui/app/features/klerus/app.ts` (Create) — App switcher entry (`AppDef`).
*   `ui/app/features/klerus/routes.ts` (Create) — SPA route definitions for `/klerus*`.
*   `ui/app/features/klerus/model.ts` (Create) — domain labels, stages, filters, and helpers.
*   `ui/app/features/klerus/api/{keys.ts,types.ts,errors.ts,queries.ts,actions.ts}` (Create) — TanStack Query keys, schema aliases, error mappings, `useQuery` and `useMutation` hooks.
*   `ui/app/features/klerus/pages/{KlerusDirectoryPage.tsx,KlerusCreatePage.tsx,KlerusDetailPage.tsx,KlerusPenugasanFormPage.tsx}` (Create) — directory, creation, detail, and assignment form pages.
*   `ui/app/routes.ts` & `ui/app/apps.ts` (Modify) — register `klerus` routes and app switcher entry.

#### Phase 4: Tests (`internal/klerus/` & `ui/app/features/klerus/`)
*   `internal/klerus/klerus_test.go` (Create) — `testutil.ApiTestSuite` integration tests covering `FormatNamaTampilan`, single-leader auto-rotate + `ref` sync, `wafat`/`emeritus` closure, scoped RBAC (`403 KLERUS_FORBIDDEN`), `409 KLERUS_IN_USE` / `409 REF_IN_USE`, enum validation (`422`), `klerusNama` hydration, and reactivation `tanggalSelesai` clearing.
*   `internal/klerus/mcp_test.go` (Create) — MCP tool tests for `klerus_search`, `klerus_get`, `klerus_create`, `klerus_update`, `klerus_set_penugasan`.
*   `ui/app/features/klerus/model.test.ts` (Create) — unit tests for UI domain helpers and filters.

### Verification Plan

*   **Codegen & OpenAPI**: `mise run ent && mise run api`
*   **Backend QC & Tests**: `go test -race ./internal/klerus/...` and `mise run qc:api`
*   **Frontend QC & Tests**: `bun test --cwd ui --pass-with-no-tests` and `mise run qc:ui`

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*