# Reference (`ref`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Reference (`ref`) feature provides master reference data management (Single Source of Truth / SSoT) in Domus across three directory domains:
1.  **Ecclesiastical Macro Directory (`Keuskupan` -> `Kevikepan` -> `Paroki`)**: Catalog of all dioceses (`keuskupan`), deaneries/vicariates (`kevikepan`), and parishes (`paroki`) — whether or not they are onboarded as active Domus tenants — complete with civil administrative domicile, contact details, and geographic coordinates.
2.  **Global Civil Administrative Hierarchy (`Kota` -> `Kecamatan` -> `Kelurahan` with `kode_pos`)**.
3.  **Hybrid Indonesian Reference Dictionary (`Lookup`, table `lookups`)**: Covers 5 cross-feature non-`umat` categories (`status_paroki`, `kongregasi`, `org_position`, `event_type`, and `liturgi_song_part`), supporting global default items (`paroki_id = NULL`) and per-parish additions/overrides (`paroki_id = <tenant>`).

## The Problem

Multiple Domus features (`tenant`, `klerus`, `umat`, `org`, `event`, `liturgi`) depend on canonical ecclesiastical catalogs, civil administrative regions, and shared lookup dictionaries. Mixing public reference catalogs with tenant-specific operational configuration or duplicating reference tables across features causes schema drift, broken cross-feature references, and inconsistent validation. The `ref` feature centralizes public master data behind strict scoped authorization, normalized codes, and cross-feature deletion guards.

## Goals

*   Maintain a canonical ecclesiastical macro directory (`keuskupan`, `kevikepan`, `paroki`), global civil hierarchy (`kota`, `kecamatan`, `kelurahan`), and hybrid `lookups` dictionary under `/api/ref/*` and `/settings*` (including `/settings/gerejawi` and `/settings/sipil` hubs).
*   Expose read-only cross-feature Go facade methods, `Bootstrap` seeding, `klerus` write-through sync hooks (`SyncKeuskupanUskup`, `SyncKevikepanVikep`, `SyncParokiPastor`), and `KlerusInUseChecker` deletion guard registration.
*   Enforce scoped mutations for `user:super-admin`, `tenant:keuskupan-admin`, and `tenant:paroki-admin`, validate `paroki.status_paroki` against active `lookups`, and support exact-match `kode`/`code` filters across all `POST /api/ref/*/search` endpoints.
*   Expose MCP tools `ref_get_paroki`, `ref_list_kevikepan`, `ref_list_paroki`, and `ref_list_lookups` via `ref.RegisterMCP`.

## Non-Goals

*   Onboarding or activating a `keuskupan` or `paroki` as an active tenant workspace (`tenants` with `timezone`, `logo_url`, `kop_surat`, `settings`), tenant membership and admin delegation (`tenant_members`), and internal parish territorial hierarchy (`wilayah` -> `lingkungan`), which belong to [Tenant (`tenant`)](tenant.md).
*   Managing the 12 Data Umat-specific reference dictionary categories, which belong to the `umat_referensi` table in [Data Umat (`umat`)](umat.md).
*   Storing `umat.kasri.id`-specific ETL/scraper scripts or scraper metadata columns in the Domus repository.

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Ecclesiastical Directory and Scoped Mutation

*   **Given**: Authenticated users holding `user:super-admin`, `tenant:keuskupan-admin`, or `tenant:paroki-admin`.
*   **When**: A `user:super-admin` creates or deletes a `Keuskupan`, a `tenant:keuskupan-admin` manages `Kevikepan` and `Paroki` structural fields within their diocese, or a `tenant:paroki-admin` updates profile/contact fields on their own `Paroki`.
*   **Then**: Mutations outside the caller's authorized scope return `403 REF_FORBIDDEN`; `paroki.status_paroki` is validated against active `lookups` (`HasActiveLookup`); and `DELETE` requests reject entities referenced by active children, `Tenant`, `Wilayah`, `Lingkungan`, `Klerus`, `KlerusPenugasan`, `lookups`, `organizations`, `events`, `liturgi_*`, `keluarga`, or `umat` with `409 REF_IN_USE`.

### CUJ 2: Global Civil Regions and Hybrid Lookup Management

*   **Given**: A `user:super-admin` managing global civil regions and global lookups, and a `tenant:paroki-admin` managing parish-scoped lookups.
*   **When**: Users search or mutate `/api/ref/{kota,kecamatan,kelurahan}` and `/api/ref/lookups` (or `/settings/sipil` and `/settings/lookups`).
*   **Then**: Codes are normalized to lowercase slugs (`^[a-z0-9][a-z0-9_-]{1,63}$`), `POST /api/ref/lookups/search` merges global and parish items according to `filter.scope` (`all` | `global` | `paroki`), and deleting a `kongregasi` lookup still referenced by an active `klerus.kongregasi` returns `409 REF_IN_USE`.

### CUJ 3: Exact-Match Natural-Key Search Reconciliation

*   **Given**: An external sync client (such as `scraper`) reconciling records against Domus without an `/upsert` endpoint.
*   **When**: The client queries `POST /api/ref/{keuskupan,kevikepan,paroki,kota,kecamatan,kelurahan}/search` with exact-match `filter.kode` or `POST /api/ref/lookups/search` with exact-match `filter.code`.
*   **Then**: The endpoint resolves the matching record in `O(1)` via unique indexes to support cache hydration or `409 REF_CODE_CONFLICT` recovery.

### CUJ 4: AI Agent Reference Queries via MCP

*   **Given**: An authenticated AI agent caller invoking `ref_*` MCP tools.
*   **When**: The agent invokes `ref_get_paroki`, `ref_list_paroki`, `ref_list_kevikepan`, or `ref_list_lookups`.
*   **Then**: Tenant-scoped tools enforce `RequireTenant` and Casbin permissions (`PermParoki:read`, `PermKevikepan:read`, `PermMasterData:read`) and return directory or merged lookup records.

## Technical Plan (Architecture)

### Data Model and State

All 7 `ref` entities use `IDMixin` + `AuditMixin` + `SoftDeleteMixin` (`deleted_at = NOW()` on deletion). Relationships among these seven tables reside within the same feature and therefore use intra-feature Ent edges (`G3`).

*   **`keuskupan`** (`ent/schema/keuskupan.go`):
    *   Fields (DB / JSON): `kode` (`kode`, `string`, unique, non-empty), `nama` (`nama`, `string`, non-empty), `uskup` (`uskup`, `*string`), `alamat` (`alamat`, `*string`), `kota_id` (`kotaId`, `*uuid.UUID`), `kecamatan_id` (`kecamatanId`, `*uuid.UUID`), `kelurahan_id` (`kelurahanId`, `*uuid.UUID`), `telepon` (`telepon`, `*string`, E.164), `fax` (`fax`, `*string`), `email` (`email`, `*string`, lowercase), `website` (`website`, `*string`), `latitude` (`latitude`, `*float64`), `longitude` (`longitude`, `*float64`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `paroki` -> `Paroki`, `kevikepan` -> `Kevikepan`, `kota` -> `Kota`, `kecamatan` -> `Kecamatan`, `kelurahan` -> `Kelurahan`.
    *   Indexes: `(kode)` unique, `(active)`, `(kota_id)`, `(kecamatan_id)`, `(kelurahan_id)`.
*   **`kevikepan`** (`ent/schema/kevikepan.go`):
    *   Fields (DB / JSON): `keuskupan_id` (`keuskupanId`, `uuid.UUID`, required), `kode` (`kode`, `string`, non-empty), `nama` (`nama`, `string`, non-empty), `vikep` (`vikep`, `*string`), `alamat` (`alamat`, `*string`), `telepon` (`telepon`, `*string`, E.164), `email` (`email`, `*string`, lowercase), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `keuskupan` -> `Keuskupan` (required), `paroki` -> `Paroki`.
    *   Indexes: `(keuskupan_id, kode)` unique, `(keuskupan_id, active)`.
*   **`paroki`** (`ent/schema/paroki.go`):
    *   Fields (DB / JSON): `keuskupan_id` (`keuskupanId`, `uuid.UUID`, required), `kevikepan_id` (`kevikepanId`, `*uuid.UUID`), `induk_id` (`indukId`, `*uuid.UUID`, 1-level self-edge within the same `keuskupan_id`), `kode` (`kode`, `string`, unique, non-empty), `kode_resmi` (`kodeResmi`, `*string`), `nama` (`nama`, `string`, non-empty), `pelindung` (`pelindung`, `*string`), `pastor` (`pastor`, `*string`), `alamat` (`alamat`, `*string`), `kota_id` (`kotaId`, `*uuid.UUID`), `kecamatan_id` (`kecamatanId`, `*uuid.UUID`), `kelurahan_id` (`kelurahanId`, `*uuid.UUID`), `telepon` (`telepon`, `*string`, E.164), `fax` (`fax`, `*string`), `email` (`email`, `*string`, lowercase), `website` (`website`, `*string`), `latitude` (`latitude`, `*float64`), `longitude` (`longitude`, `*float64`), `status_paroki` (`statusParoki`, `*string`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `keuskupan` -> `Keuskupan` (required), `kevikepan` -> `Kevikepan`, `induk` / `anak` (self-edge `Paroki`), `kota` -> `Kota`, `kecamatan` -> `Kecamatan`, `kelurahan` -> `Kelurahan`, `lookups` -> `Lookup`.
    *   Indexes: `(kode)` unique, `(keuskupan_id, kevikepan_id, active)`, `(induk_id)`.
*   **`kota`** (`ent/schema/kota.go`):
    *   Fields (DB / JSON): `kode` (`kode`, `string`, unique, non-empty), `nama` (`nama`, `string`, non-empty), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `kecamatan` -> `Kecamatan`, `keuskupan` -> `Keuskupan`, `paroki` -> `Paroki`.
    *   Indexes: `(kode)` unique, `(active)`.
*   **`kecamatan`** (`ent/schema/kecamatan.go`):
    *   Fields (DB / JSON): `kota_id` (`kotaId`, `uuid.UUID`, required), `kode` (`kode`, `string`, non-empty), `nama` (`nama`, `string`, non-empty), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `kota` -> `Kota` (required), `kelurahan` -> `Kelurahan`, `keuskupan` -> `Keuskupan`, `paroki` -> `Paroki`.
    *   Indexes: `(kota_id, kode)` unique, `(kota_id, active)`.
*   **`kelurahan`** (`ent/schema/kelurahan.go`):
    *   Fields (DB / JSON): `kecamatan_id` (`kecamatanId`, `uuid.UUID`, required), `kode` (`kode`, `string`, non-empty), `nama` (`nama`, `string`, non-empty), `kode_pos` (`kodePos`, `*string`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `kecamatan` -> `Kecamatan` (required), `keuskupan` -> `Keuskupan`, `paroki` -> `Paroki`.
    *   Indexes: `(kecamatan_id, kode)` unique, `(kecamatan_id, active)`.
*   **`lookups`** (`ent/schema/lookup.go`):
    *   Fields (DB / JSON): `paroki_id` (`parokiId`, `*uuid.UUID`, `NULL` for global items), `category` (`category`, `string`, non-empty), `code` (`code`, `string`, non-empty), `label` (`label`, `string`, non-empty), `sort_order` (`sortOrder`, `int`, default `0`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edge: `paroki` -> `Paroki`.
    *   Indexes: `(paroki_id, category, code)` unique, partial unique `lookup_global_category_code` on `(category, code) WHERE paroki_id IS NULL`, `(paroki_id, category, sort_order)`.

### HTTP Endpoints (`internal/ref/handler/handler.go`)

All routes under `/api/ref/*` are protected by `AuthenticateMiddleware` + `RequireAuth` and enforce strict JSON decoding (`DisallowUnknownFields`).

*   **Keuskupan (`/api/ref/keuskupan`):**
    *   `POST /api/ref/keuskupan/search` (`200`, `ref:keuskupan:read`; exact-match `kode` filter, `active`, cursor pagination)
    *   `GET /api/ref/keuskupan/:id` (`200`, `ref:keuskupan:read`)
    *   `POST /api/ref/keuskupan` (`201`, `ref:keuskupan:write` + `user:super-admin` only)
    *   `PATCH /api/ref/keuskupan/:id` (`200`, service-level authz: `user:super-admin` or `tenant:keuskupan-admin` on domain `"keuskupan:<id>"`)
    *   `DELETE /api/ref/keuskupan/:id` (`204`, `ref:keuskupan:write` + `user:super-admin` only)
*   **Kevikepan (`/api/ref/kevikepan`):**
    *   `POST /api/ref/kevikepan/search` (`200`, `ref:kevikepan:read`; filters `keuskupanId`, exact-match `kode`, `active`)
    *   `GET /api/ref/kevikepan/:id` (`200`, `ref:kevikepan:read`)
    *   `POST /api/ref/kevikepan` (`201`), `PATCH /api/ref/kevikepan/:id` (`200`), `DELETE /api/ref/kevikepan/:id` (`204`) — service-level authz: `user:super-admin` or `tenant:keuskupan-admin` for the target `keuskupan_id`
*   **Paroki (`/api/ref/paroki`):**
    *   `POST /api/ref/paroki/search` (`200`, `ref:paroki:read`; filters `keuskupanId`, `kevikepanId`, exact-match `kode`, `active`, `memberOnly`)
    *   `GET /api/ref/paroki/:id` (`200`, `ref:paroki:read`)
    *   `POST /api/ref/paroki` (`201`), `DELETE /api/ref/paroki/:id` (`204`) — service-level authz: `user:super-admin` or `tenant:keuskupan-admin` of the parent `keuskupan`
    *   `PATCH /api/ref/paroki/:id` (`200`) — structural fields (`keuskupanId`, `kevikepanId`, `indukId`, `kode`, `kodeResmi`, `statusParoki`, `active`) are restricted to `user:super-admin` or `tenant:keuskupan-admin` of the parent `keuskupan`; profile/contact fields (`nama`, `pelindung`, `pastor`, `alamat`, `kotaId`, `kecamatanId`, `kelurahanId`, `telepon`, `fax`, `email`, `website`, `latitude`, `longitude`) are also editable by `tenant:paroki-admin` of the target `paroki`
*   **Global Civil Regions (`/api/ref/{kota,kecamatan,kelurahan}`):**
    *   `POST /api/ref/kota/search` (`200`, exact-match `kode` filter, `active`), `GET /api/ref/kota/:id` (`200`), `POST /api/ref/kota` (`201`), `PATCH /api/ref/kota/:id` (`200`), `DELETE /api/ref/kota/:id` (`204`) — read: `ref:sipil:read`, write: `ref:sipil:write` (`user:super-admin`)
    *   `POST /api/ref/kecamatan/search` (`200`, filters `kotaId`, exact-match `kode`, `active`), `GET /api/ref/kecamatan/:id` (`200`), `POST /api/ref/kecamatan` (`201`), `PATCH /api/ref/kecamatan/:id` (`200`), `DELETE /api/ref/kecamatan/:id` (`204`)
    *   `POST /api/ref/kelurahan/search` (`200`, filters `kecamatanId`, exact-match `kode`, `active`), `GET /api/ref/kelurahan/:id` (`200`), `POST /api/ref/kelurahan` (`201`), `PATCH /api/ref/kelurahan/:id` (`200`), `DELETE /api/ref/kelurahan/:id` (`204`)
*   **Reference Dictionary (`/api/ref/lookups`):**
    *   `POST /api/ref/lookups/search` (`200`, `ref:master-data:read`; filters `category`, exact-match `code`, `scope`: `all` | `global` | `paroki`, `active`)
    *   `GET /api/ref/lookups/:id` (`200`, `ref:master-data:read`)
    *   `POST /api/ref/lookups` (`201`), `PATCH /api/ref/lookups/:id` (`200`), `DELETE /api/ref/lookups/:id` (`204`) — service-level authz: global items (`paroki_id = NULL`) require `user:super-admin`; parish items (`paroki_id = <tenant>`) require `tenant:paroki-admin` for the target `paroki`

### Casbin Permissions (`internal/ref/ref.go`)

`RegisterPermissions` registers 5 permissions on `authz.DomainGlobal` (`"*"`):
*   `ref:keuskupan` (`PermKeuskupan`) — `read`: `user:super-admin`, `user:user`, `tenant:keuskupan-admin`; `write`: `user:super-admin`, `tenant:keuskupan-admin`
*   `ref:kevikepan` (`PermKevikepan`) — `read`: `user:super-admin`, `user:user`, `tenant:keuskupan-admin`; `write`: `user:super-admin`, `tenant:keuskupan-admin`
*   `ref:sipil` (`PermSipil`) — `read`: `user:super-admin`, `user:user`; `write`: `user:super-admin`
*   `ref:paroki` (`PermParoki`) — `read`: `user:super-admin`, `user:user`, `tenant:keuskupan-admin`; `write`: `user:super-admin`, `tenant:keuskupan-admin`
*   `ref:master-data` (`PermMasterData`) — `read`: `user:user`, `tenant:keuskupan-admin`, `tenant:paroki-admin`; `write`: `tenant:keuskupan-admin`, `tenant:paroki-admin`

### Cross-Feature Go Facade (`internal/ref/ref.go`)

*   **Re-exported read-only DTO types:** `Keuskupan`, `Kevikepan`, `Kota`, `Kecamatan`, `Kelurahan`, `Paroki`, `Lookup`
*   **Exported interface:** `KlerusInUseChecker` (`IsKeuskupanInUseByKlerus`, `IsKevikepanInUseByKlerus`, `IsParokiInUseByKlerus`, `IsKongregasiInUseByKlerus`)
*   **Exported methods on `*Feature`:**
    *   `GetKeuskupan(ctx, id) (*Keuskupan, error)`
    *   `GetKevikepan(ctx, id) (*Kevikepan, error)`
    *   `GetParoki(ctx, parokiID) (*Paroki, error)`
    *   `GetParokiByCode(ctx, code) (*Paroki, error)`
    *   `ValidateKota(ctx, kotaID) (*Kota, error)`
    *   `ValidateKecamatan(ctx, kotaID, kecamatanID) (*Kecamatan, error)`
    *   `ValidateKelurahan(ctx, kecamatanID, kelurahanID) (*Kelurahan, error)`
    *   `HasActiveLookup(ctx, parokiID, category, code) (bool, error)`
    *   `Bootstrap(ctx) error` — idempotently seeds default global lookup items
    *   `SetKlerusInUseChecker(c KlerusInUseChecker)` — registers active-reference guard hook from `klerus`
    *   `SyncKeuskupanUskup(ctx, id, uskup) error` — called by `klerus` when the active `uskup` assignment changes
    *   `SyncKevikepanVikep(ctx, id, vikep) error` — called by `klerus` when the active `vikep` assignment changes
    *   `SyncParokiPastor(ctx, id, pastor) error` — called by `klerus` when the active `pastor_kepala`/`administrator_paroki` assignment changes

### MCP Tools (`internal/ref/mcp.go`, `RegisterMCP`)

*   `ref_get_paroki` — reads the caller's active `paroki` directory profile (`PermParoki:read` + `RequireTenant`)
*   `ref_list_paroki` — lists `paroki` directory entries with optional `keuskupanId`, `kevikepanId`, `query`, `active`, `limit` filters (`PermParoki:read` global)
*   `ref_list_kevikepan` — lists `kevikepan` entries for `keuskupanId` or the caller's active `paroki`'s parent `keuskupan` (`PermKevikepan:read` global)
*   `ref_list_lookups` — lists merged global and active `paroki` lookup items (`PermMasterData:read` + `RequireTenant`; filters `category`, `query`, `active`, `limit`)

### UI Routes (`ui/app/features/ref/routes.ts`)

*   **Ecclesiastical Hierarchy:**
    *   `/settings/gerejawi` (`GerejawiHubPage.tsx`)
    *   `/settings/gerejawi/keuskupan` (`KeuskupanListPage.tsx`), `/settings/gerejawi/keuskupan/new`, `/settings/gerejawi/keuskupan/:id` (`KeuskupanFormPage.tsx`)
    *   `/settings/gerejawi/kevikepan` (`KevikepanListPage.tsx`), `/settings/gerejawi/kevikepan/new`, `/settings/gerejawi/kevikepan/:id` (`KevikepanFormPage.tsx`)
    *   `/settings/gerejawi/paroki` (`ParokiListPage.tsx`), `/settings/gerejawi/paroki/new` (`ParokiCreateWizardPage.tsx`), `/settings/gerejawi/paroki/:id` (`ParokiDetailPage.tsx`)
*   **Global Civil Regions:**
    *   `/settings/sipil` (`SipilHubPage.tsx`)
    *   `/settings/sipil/kota` (`KotaListPage.tsx`), `/settings/sipil/kota/new`, `/settings/sipil/kota/:id` (`KotaFormPage.tsx`)
    *   `/settings/sipil/kecamatan` (`KecamatanListPage.tsx`), `/settings/sipil/kecamatan/new`, `/settings/sipil/kecamatan/:id` (`KecamatanFormPage.tsx`)
    *   `/settings/sipil/kelurahan` (`KelurahanListPage.tsx`), `/settings/sipil/kelurahan/new`, `/settings/sipil/kelurahan/:id` (`KelurahanFormPage.tsx`)
*   **Reference Dictionary:**
    *   `/settings/lookups` (`LookupsPage.tsx`), `/settings/lookups/new`, `/settings/lookups/:id` (`LookupFormPage.tsx`)

### Behavior, Invariants, and Side Effects

*   **Input Normalization (`G6`):**
    *   `kode` / `code` is trimmed and lowercased, validated against `^[a-z0-9][a-z0-9_-]{1,63}$` (`2..64` characters).
    *   `telepon` is normalized to E.164 (`0...` -> `+62...`, `62...` -> `+62...`, validated against `^\+[1-9][0-9]{6,14}$`).
    *   `email` is trimmed and lowercased.
*   **`paroki.status_paroki` Validation:** When provided on `Paroki` create/update, the value must match an active item in `lookups` under category `status_paroki` (`HasActiveLookup`).
*   **Hybrid `lookups` Categories:** Supports 5 cross-feature non-`umat` categories (`status_paroki`, `kongregasi`, `org_position`, `event_type`, `liturgi_song_part`). `POST /api/ref/lookups/search` merges active global items with active parish items according to `filter.scope` (`all` | `global` | `paroki`). The `kongregasi` category is consumed by [Klerus (`klerus`)](klerus.md) when `jenis = 'religius'`.
*   **Scoped Authorization (`G5`/`G8`):**
    *   `tenant:keuskupan-admin` may only mutate `Keuskupan`, `Kevikepan`, and `Paroki` directory records under the `keuskupan_id` matching their Casbin domain `"keuskupan:<keuskupan_id>"`.
    *   `tenant:paroki-admin` may only mutate `Paroki` profile/contact fields and `lookups` items under domain `"paroki:<paroki_id>"`.
*   **Deletion Guards (`409 REF_IN_USE`) & Soft-Delete (`204 No Content`):**
    *   Dependency checks against `Tenant`, `Wilayah`, `Lingkungan`, `organizations`, `events`, `liturgi_*`, `keluarga`, and `umat` are executed directly via Ent queries in `internal/ref/repo/keuskupan.go` and `internal/ref/repo/paroki.go` (and `repo/sipil.go` for civil regions).
    *   Dependency checks against `Klerus`, `KlerusPenugasan`, and `kongregasi` run via the `KlerusInUseChecker` callback injected through `SetKlerusInUseChecker`.
    *   `Keuskupan` cannot be deleted if it still has active `Kevikepan`, `Paroki`, `Tenant`, `Klerus`, or `KlerusPenugasan` records.
    *   `Kevikepan` cannot be deleted if it still has active `Paroki` or `KlerusPenugasan` records.
    *   `Paroki` cannot be deleted if it still has child `Paroki` (`induk_id`), active `Tenant`, `Wilayah`, `Lingkungan`, `KlerusPenugasan`, `lookups`, `organizations`, `events`, `liturgi_*`, `keluarga`, or `umat` records.
    *   `Kota`/`Kecamatan`/`Kelurahan` cannot be deleted if they still have children or are referenced by active `keuskupan`, `paroki`, `keluarga`, or `umat` records.
    *   A `Lookup` in category `kongregasi` cannot be deleted if its `code` is still referenced by an active `klerus.kongregasi`.
*   **Write-Through Sync from `klerus`:** `SyncKeuskupanUskup`, `SyncKevikepanVikep`, and `SyncParokiPastor` synchronously update the summary text columns `uskup`/`vikep`/`pastor` whenever active assignments change in `klerus`.

### Errors and Edge Cases

| HTTP | Error Code | Condition |
| --- | --- | --- |
| `400` | `BAD_REQUEST` / `INVALID_CURSOR` | Invalid JSON payload, unknown fields, or malformed cursor pagination token |
| `400` | `TENANT_REQUIRED` | Parish-scoped endpoint or MCP tool called without an active `paroki` tenant context |
| `403` | `REF_FORBIDDEN` / `FORBIDDEN` | Caller attempts to mutate another `keuskupan`/`paroki` directory or lookup item without permission |
| `404` | `REF_KEUSKUPAN_NOT_FOUND` | `Keuskupan` not found or soft-deleted |
| `404` | `REF_KEVIKEPAN_NOT_FOUND` | `Kevikepan` not found or soft-deleted |
| `404` | `REF_PAROKI_NOT_FOUND` | `Paroki` not found or soft-deleted |
| `404` | `REF_KOTA_NOT_FOUND` | `Kota` not found or soft-deleted |
| `404` | `REF_KECAMATAN_NOT_FOUND` | `Kecamatan` not found or does not belong to the specified `kota_id` |
| `404` | `REF_KELURAHAN_NOT_FOUND` | `Kelurahan` not found or does not belong to the specified `kecamatan_id` |
| `404` | `REF_LOOKUP_NOT_FOUND` | `Lookup` not found or soft-deleted |
| `409` | `REF_CODE_CONFLICT` | `kode` / `code` is already used by an active entity in the same scope |
| `409` | `REF_IN_USE` | Entity still has active child relations or active downstream references |
| `422` | `VALIDATION_ERROR` | Invalid `kode`/`code` format, non-E.164 `telepon`, or `statusParoki` is not an active lookup |

### Dependencies

*   **Upstream dependencies:** `internal/user` (auth middleware, principal, Casbin roles), `internal/platform/authz`, `internal/platform/httpx`, `internal/platform/errx`.
*   **Downstream consumers:** `internal/tenant` (directory hydration and `keuskupan_id`/`paroki_id` validation), `internal/klerus` (validation and `uskup`/`vikep`/`pastor` sync, `SetKlerusInUseChecker`), `internal/umat` (civil region validation and `keuskupan_id`/`paroki_sakramen_id`), `internal/org`, `internal/event`, `internal/liturgi` (`HasActiveLookup`), `internal/agent` (MCP tools).

## Alternatives Considered

### Alternative A: Dedicated `/upsert` Endpoints for `scraper` Sync

*   **Pros**: Allows external sync clients to create or update reference records in a single HTTP request.
*   **Cons**: Expands the public HTTP API surface with special-purpose mutation semantics outside standard REST CRUD and bypasses explicit conflict handling.
*   **Reason for Rejection**: Rejected by author: adding exact-match `filter.kode` and `filter.code` on existing `/api/ref/*/search` endpoints enables `O(1)` `scraper` cache reconciliation (empty `domus_sync_map`, `--refresh-cache`, or `409 REF_CODE_CONFLICT` recovery) via unique indexes without adding `/upsert` endpoints.

### Alternative B: Keeping Operational Tenant Attributes Inside `ref.paroki`

*   **Pros**: Avoids splitting directory data and tenant operational configuration across two tables and features.
*   **Cons**: Forces un-onboarded directory parishes to carry operational workspace columns (`timezone`, `logo_url`, `kop_surat`, `settings`, `status`) and entangles catalog reads with tenant lifecycle management and cross-feature Ent edges.
*   **Reason for Rejection**: Rejected by author: operational workspace attributes along with `tenant_members`, `wilayah`, and `lingkungan` are separated into `internal/tenant`, with cross-feature references using scalar UUIDs (`G3`) and no cross-feature Ent edges.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: All `/api/ref/*` endpoints require `AuthenticateMiddleware` + `RequireAuth` and strict JSON decoding (`DisallowUnknownFields`). Write operations enforce service-level domain scoping (`"keuskupan:<id>"`, `"paroki:<id>"`, or `user:super-admin`).
*   **Performance & Latency**: Unique indexes on `(kode)`, `(keuskupan_id, kode)`, `(kota_id, kode)`, `(kecamatan_id, kode)`, `(paroki_id, category, code)`, and partial unique `lookup_global_category_code` ensure `O(1)` exact-match lookups and cursor-paginated search.
*   **Rollout & Rollback**: All 7 reference tables use `SoftDeleteMixin` for safe soft-deletion and idempotent `Bootstrap(ctx)` seeding of default global lookups.

--------------------------------------------------------------------------------

### Additional Resources

*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Engineering Guidelines Manual](../../EGM.md)
*   [Tenant (`tenant`)](tenant.md)
*   [User (`user`)](user.md)
*   [Organization (`org`)](org.md)
*   [Event (`event`)](event.md)
*   [Data Umat (`umat`)](umat.md)
*   [Klerus (`klerus`)](klerus.md)
*   [AI Agent (`agent`)](agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/{keuskupan,kevikepan,paroki,kota,kecamatan,kelurahan,lookup}.go` (Implemented)

*   **Type / Scope**: Ent ORM Schemas
*   **Proposed Changes**: Define the 7 reference tables with `IDMixin`, `AuditMixin`, `SoftDeleteMixin`, intra-feature edges, and unique/partial unique indexes.

#### 2. `internal/ref/ref.go` and `internal/ref/mcp.go` (Implemented)

*   **Type / Scope**: Go Feature Facade, Casbin Registration, and MCP Tools
*   **Proposed Changes**: Register Casbin permissions, export read-only DTOs, validation/lookup methods, `Bootstrap`, `SetKlerusInUseChecker`, `klerus` sync hooks, and `RegisterMCP` (`ref_get_paroki`, `ref_list_paroki`, `ref_list_kevikepan`, `ref_list_lookups`).

#### 3. `internal/ref/{handler,domain,service,repo}/*` (Implemented)

*   **Type / Scope**: Go HTTP Handlers, Domain DTOs/Errors, Services, and Repositories
*   **Proposed Changes**: Implement `/api/ref/*` endpoints, exact-match `kode`/`code` filters, E.164/slug normalization, `status_paroki` lookup validation, scoped authorization, and cross-feature `409 REF_IN_USE` deletion guards.

#### 4. `ui/app/features/ref/routes.ts` and `ui/app/features/ref/pages/*` (Implemented)

*   **Type / Scope**: TypeScript React Frontend Routes and Pages
*   **Proposed Changes**: Implement `/settings/gerejawi*`, `/settings/sipil*`, and `/settings/lookups*` hubs, list pages, wizards, and form pages.

### Verification Plan

*   **Compilation/Build**: `pnpm --dir ui typecheck`
*   **Unit Tests**: `go test ./internal/ref/...`
*   **E2E/Integration**: Verify scoped authorization for `user:super-admin`, `tenant:keuskupan-admin`, and `tenant:paroki-admin`, exact-match `kode`/`code` search, `status_paroki` validation, and `409 REF_IN_USE` guards.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
