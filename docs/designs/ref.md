# Reference (`ref`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Reference (`ref`) feature provides master reference data management in Domus across three directory domains:
1.  **Ecclesiastical Macro Directory (`Keuskupan` -> `Kevikepan` -> `Paroki`)**: Catalog of all dioceses (`keuskupan`), deaneries/vicariates (`kevikepan`), and parishes (`paroki`) — whether or not they are onboarded as active Domus tenants — complete with civil administrative domicile, contact details, and geographic coordinates.
2.  **Global Civil Administrative Hierarchy (`Kota` -> `Kecamatan` -> `Kelurahan` with `kode_pos`)**.
3.  **Hybrid Indonesian Reference Dictionary (`Lookup`, table `lookups`)**: Covers 5 cross-feature non-`umat` categories (`status_paroki`, `kongregasi`, `org_position`, `event_type`, `liturgi_song_part`), supporting global default items (`paroki_id = NULL`) and per-parish additions/overrides (`paroki_id = <tenant>`).

## The Problem

Multiple Domus features (`tenant`, `klerus`, `umat`, `org`, `event`, `liturgi`, `agent`) depend on canonical ecclesiastical catalogs, civil administrative regions, and shared lookup dictionaries. Mixing public reference catalogs with tenant-specific operational configuration or duplicating reference tables across features causes schema drift, broken cross-feature references, and inconsistent validation. The `ref` feature centralizes public master data behind scoped authorization, normalized codes/slugs, and cross-feature deletion guards.

## Goals

*   Maintain a canonical ecclesiastical macro directory (`keuskupan`, `kevikepan`, `paroki`), global civil hierarchy (`kota`, `kecamatan`, `kelurahan`), and hybrid `lookups` dictionary under `/api/ref/*` and `/settings*` (including `/settings/gerejawi` and `/settings/sipil` hubs).
*   Expose read-only cross-feature Go facade methods, `Bootstrap` seeding, `klerus` write-through sync hooks (`SyncKeuskupanUskup`, `SyncKevikepanVikep`, `SyncParokiPastor`), and `KlerusInUseChecker` deletion guard registration.
*   Enforce scoped mutations for `user:super-admin`, `tenant:keuskupan-admin`, and `tenant:paroki-admin`, validate `paroki.status_paroki` against active `lookups`, and support exact-match `kode`/`slug`/`code` filters across all `POST /api/ref/*/search` endpoints.
*   Expose MCP tools `ref_get_paroki`, `ref_list_kevikepan`, `ref_list_paroki`, and `ref_list_lookups` via `ref.RegisterMCP`.

## Non-Goals

*   Onboarding or activating a `keuskupan` or `paroki` as an active tenant workspace (`tenants` with `timezone`, `logo_url`, `kop_surat`, `settings`), tenant membership and admin delegation (`tenant_members`), and internal parish territorial hierarchy (`wilayah` -> `lingkungan`), which belong to [Tenant (`tenant`)](tenant.md).
*   Managing the 12 Data Umat-specific reference dictionary categories, which belong to the `umat_referensi` table in [Data Umat (`umat`)](umat.md).
*   Storing external ETL/scraper scripts or sync metadata columns in the Domus repository.

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Ecclesiastical Directory and Scoped Mutation

*   **Given**: Authenticated users holding `user:super-admin`, `tenant:keuskupan-admin`, or `tenant:paroki-admin`.
*   **When**: A `user:super-admin` creates or deletes a `Keuskupan`, a `tenant:keuskupan-admin` manages `Kevikepan` and `Paroki` structural fields within their diocese, or a `tenant:paroki-admin` updates profile/contact fields on their own `Paroki`.
*   **Then**: Mutations outside the caller's authorized scope return `403 REF_FORBIDDEN`; `paroki.status_paroki` is validated against active `lookups` (`HasActiveLookup`); and `DELETE` requests reject entities referenced by active children, `Tenant`, `Wilayah`, `Lingkungan`, `Klerus`, `KlerusPenugasan`, `Lookup`, `Organization`, `Event`, `LiturgiBidang`, `LiturgiPetugas`, `LiturgiLagu`, `Keluarga`, `Umat`, `UmatSakramen`, `AgentSession`, or `AgentMemory` with `409 REF_IN_USE`.

### CUJ 2: Global Civil Regions and Hybrid Lookup Management

*   **Given**: A `user:super-admin` managing global civil regions and global lookups, and a `tenant:paroki-admin` or `tenant:keuskupan-admin` managing parish-scoped lookups.
*   **When**: Users search or mutate `/api/ref/{kota,kecamatan,kelurahan}` and `/api/ref/lookups` (or `/settings/sipil` and `/settings/lookups`).
*   **Then**: `slug` and `code` values are normalized to lowercase slugs (`^[a-z0-9][a-z0-9_-]{1,63}$`), `kode` is a positive integer, `POST /api/ref/lookups/search` merges global and parish items according to `filter.scope` (`all` | `global` | `paroki`), and deleting a global `kongregasi` lookup still referenced by an active `klerus.kongregasi` returns `409 REF_IN_USE`.

### CUJ 3: Exact-Match Natural-Key Search Reconciliation

*   **Given**: An external sync client reconciling records against Domus without an `/upsert` endpoint.
*   **When**: The client queries `POST /api/ref/{keuskupan,kevikepan,paroki,kota,kecamatan,kelurahan}/search` with exact-match `filter.kode` (`int`) or `filter.slug` (`string`), or `POST /api/ref/lookups/search` with exact-match `filter.code`.
*   **Then**: The endpoint resolves the matching record via indexed exact-match lookups to support cache hydration or `409 REF_CODE_CONFLICT` recovery.

### CUJ 4: AI Agent Reference Queries via MCP

*   **Given**: An authenticated AI agent caller invoking `ref_*` MCP tools.
*   **When**: The agent invokes `ref_get_paroki`, `ref_list_paroki`, `ref_list_kevikepan`, or `ref_list_lookups`.
*   **Then**: Tenant-scoped tools enforce `RequireTenant` (active `paroki` context via `X-Paroki-Id` or session) and Casbin permissions (`ref:paroki:read`, `ref:kevikepan:read`, `ref:master-data:read`) and return directory or merged lookup records.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

### Data Model and State

All 7 `ref` entities use `IDMixin`, `AuditMixin`, and `SoftDeleteMixin` (`deleted_at = NOW()` on deletion; see [conventions.md](conventions.md) for mixin fields and `G2` soft-delete rules). Relationships among these seven tables reside within the same feature and therefore use intra-feature Ent edges ([conventions.md](conventions.md) G3).

Unique indexes on the 7 schemas do not currently include `WHERE deleted_at IS NULL`; instead, `Create*` service methods reactivate soft-deleted records with matching keys inside `WithTx` (see Risks & Mitigations).

*   **`keuskupan`** (`ent/schema/keuskupan.go`):
    *   Fields (DB / JSON): `kode` (`kode`, `int`, positive, unique), `slug` (`slug`, `string`, unique, non-empty), `nama` (`nama`, `string`, non-empty), `uskup` (`uskup`, `*string`), `alamat` (`alamat`, `*string`), `kota_id` (`kotaId`, `*uuid.UUID`), `kecamatan_id` (`kecamatanId`, `*uuid.UUID`), `kelurahan_id` (`kelurahanId`, `*uuid.UUID`), `telepon` (`telepon`, `*string`, E.164), `fax` (`fax`, `*string`), `email` (`email`, `*string`, lowercase), `website` (`website`, `*string`), `latitude` (`latitude`, `*float64`), `longitude` (`longitude`, `*float64`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `paroki` -> `Paroki`, `kevikepan` -> `Kevikepan`, `kota` -> `Kota`, `kecamatan` -> `Kecamatan`, `kelurahan` -> `Kelurahan`.
    *   Indexes: `(kode)` unique, `(slug)` unique, `(active)`, `(kota_id)`, `(kecamatan_id)`, `(kelurahan_id)`.
*   **`kevikepan`** (`ent/schema/kevikepan.go`):
    *   Fields (DB / JSON): `keuskupan_id` (`keuskupanId`, `uuid.UUID`, required), `kode` (`kode`, `int`, positive), `slug` (`slug`, `string`, non-empty), `nama` (`nama`, `string`, non-empty), `vikep` (`vikep`, `*string`), `alamat` (`alamat`, `*string`), `telepon` (`telepon`, `*string`, E.164), `email` (`email`, `*string`, lowercase), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `keuskupan` -> `Keuskupan` (required), `paroki` -> `Paroki`.
    *   Indexes: `(keuskupan_id, kode)` unique, `(keuskupan_id, slug)` unique, `(keuskupan_id, active)`.
*   **`paroki`** (`ent/schema/paroki.go`):
    *   Fields (DB / JSON): `keuskupan_id` (`keuskupanId`, `uuid.UUID`, required), `kevikepan_id` (`kevikepanId`, `*uuid.UUID`), `induk_id` (`indukId`, `*uuid.UUID`, 1-level self-edge within the same `keuskupan_id`), `kode` (`kode`, `int`, positive, unique), `slug` (`slug`, `string`, unique, non-empty), `kode_resmi` (`kodeResmi`, `*string`), `nama` (`nama`, `string`, non-empty), `pelindung` (`pelindung`, `*string`), `pastor` (`pastor`, `*string`), `alamat` (`alamat`, `*string`), `kota_id` (`kotaId`, `*uuid.UUID`), `kecamatan_id` (`kecamatanId`, `*uuid.UUID`), `kelurahan_id` (`kelurahanId`, `*uuid.UUID`), `telepon` (`telepon`, `*string`, E.164), `fax` (`fax`, `*string`), `email` (`email`, `*string`, lowercase), `website` (`website`, `*string`), `latitude` (`latitude`, `*float64`), `longitude` (`longitude`, `*float64`), `status_paroki` (`statusParoki`, `*string`), `logo_s3_key` (`logoS3Key`, `*string`), `cover_s3_key` (`coverS3Key`, `*string`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `keuskupan` -> `Keuskupan` (required), `kevikepan` -> `Kevikepan`, `induk` / `anak` (self-edge `Paroki`), `kota` -> `Kota`, `kecamatan` -> `Kecamatan`, `kelurahan` -> `Kelurahan`, `lookups` -> `Lookup`.
    *   Indexes: `(kode)` unique, `(slug)` unique, `(keuskupan_id, kevikepan_id, active)`, `(induk_id)`.
*   **`kota`** (`ent/schema/kota.go`):
    *   Fields (DB / JSON): `kode` (`kode`, `int`, positive, unique), `slug` (`slug`, `string`, unique, non-empty), `nama` (`nama`, `string`, non-empty), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `kecamatan` -> `Kecamatan`, `keuskupan` -> `Keuskupan`, `paroki` -> `Paroki`.
    *   Indexes: `(kode)` unique, `(slug)` unique, `(active)`.
*   **`kecamatan`** (`ent/schema/kecamatan.go`):
    *   Fields (DB / JSON): `kota_id` (`kotaId`, `uuid.UUID`, required), `kode` (`kode`, `int`, positive), `slug` (`slug`, `string`, non-empty), `nama` (`nama`, `string`, non-empty), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `kota` -> `Kota` (required), `kelurahan` -> `Kelurahan`, `keuskupan` -> `Keuskupan`, `paroki` -> `Paroki`.
    *   Indexes: `(kota_id, kode)` unique, `(kota_id, slug)` unique, `(kota_id, active)`.
*   **`kelurahan`** (`ent/schema/kelurahan.go`):
    *   Fields (DB / JSON): `kecamatan_id` (`kecamatanId`, `uuid.UUID`, required), `kode` (`kode`, `int`, positive), `slug` (`slug`, `string`, non-empty), `nama` (`nama`, `string`, non-empty), `kode_pos` (`kodePos`, `*string`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edges: `kecamatan` -> `Kecamatan` (required), `keuskupan` -> `Keuskupan`, `paroki` -> `Paroki`.
    *   Indexes: `(kecamatan_id, kode)` unique, `(kecamatan_id, slug)` unique, `(kecamatan_id, active)`.
*   **`lookups`** (`ent/schema/lookup.go`):
    *   Fields (DB / JSON): `paroki_id` (`parokiId`, `*uuid.UUID`, `NULL` for global items), `category` (`category`, `string`, non-empty), `code` (`code`, `string`, non-empty), `label` (`label`, `string`, non-empty), `sort_order` (`sortOrder`, `int`, default `0`), `active` (`active`, `bool`, default `true`).
    *   Intra-feature edge: `paroki` -> `Paroki`.
    *   Indexes: `(paroki_id, category, code)` unique, partial unique `lookup_global_category_code` on `(category, code) WHERE paroki_id IS NULL`, `(paroki_id, category, sort_order)`.

### HTTP Endpoints (`internal/ref/handler/handler.go`)

All routes under `/api/ref/*` are protected by `AuthenticateMiddleware` + `RequireAuth` and enforce strict JSON decoding (`DisallowUnknownFields`). Read routes and civil-region write routes enforce Casbin route middleware; scoped directory (`keuskupan`, `kevikepan`, `paroki`) and `lookups` write routes enforce authorization in the service layer.

*   **Keuskupan (`/api/ref/keuskupan`):**
    *   `POST /api/ref/keuskupan/search` (`200`, `ref:keuskupan:read`; exact-match `kode`/`slug` filters, `active`, `q`, cursor pagination)
    *   `GET /api/ref/keuskupan/:id` (`200`, `ref:keuskupan:read`)
    *   `POST /api/ref/keuskupan` (`201`, service-level authz: `user:super-admin` only)
    *   `PATCH /api/ref/keuskupan/:id` (`200`, service-level authz: `user:super-admin` or `tenant:keuskupan-admin` on domain `"keuskupan:<id>"`)
    *   `DELETE /api/ref/keuskupan/:id` (`204`, service-level authz: `user:super-admin` only)
*   **Kevikepan (`/api/ref/kevikepan`):**
    *   `POST /api/ref/kevikepan/search` (`200`, `ref:kevikepan:read`; filters `keuskupanId`, exact-match `kode`/`slug`, `active`, `q`)
    *   `GET /api/ref/kevikepan/:id` (`200`, `ref:kevikepan:read`)
    *   `POST /api/ref/kevikepan` (`201`), `PATCH /api/ref/kevikepan/:id` (`200`), `DELETE /api/ref/kevikepan/:id` (`204`) — service-level authz: `user:super-admin` or `tenant:keuskupan-admin` for the target `keuskupan_id`
*   **Paroki (`/api/ref/paroki`):**
    *   `POST /api/ref/paroki/search` (`200`, `ref:paroki:read`; filters `keuskupanId`, `kevikepanId`, exact-match `kode`/`slug`, `active`, `memberOnly`, `q`)
    *   `GET /api/ref/paroki/:id` (`200`, `ref:paroki:read`)
    *   `POST /api/ref/paroki` (`201`), `DELETE /api/ref/paroki/:id` (`204`) — service-level authz: `user:super-admin` or `tenant:keuskupan-admin` of the parent `keuskupan`
    *   `PATCH /api/ref/paroki/:id` (`200`) — structural fields (`keuskupanId`, `kevikepanId`, `indukId`, `kode`, `slug`, `kodeResmi`, `statusParoki`, `active`) are restricted to `user:super-admin` or `tenant:keuskupan-admin` of the parent `keuskupan`; profile/contact fields (`nama`, `pelindung`, `pastor`, `alamat`, `kotaId`, `kecamatanId`, `kelurahanId`, `telepon`, `fax`, `email`, `website`, `latitude`, `longitude`, `clearCoordinates`, `logoS3Key`, `coverS3Key`) are also editable by `tenant:paroki-admin` of the target `paroki`
    *   `POST /api/ref/paroki/:id/media/upload` (`201`) — uploads JPEG/PNG/WebP `logo` or `cover` to `parish/<paroki_id>/static/<kind><ext>` (allowed for `user:super-admin`, `tenant:keuskupan-admin` of parent `keuskupan`, or `tenant:paroki-admin` of `:id`)
*   **Global Civil Regions (`/api/ref/{kota,kecamatan,kelurahan}`):**
    *   `POST /api/ref/kota/search` (`200`, exact-match `kode`/`slug` filters, `active`, `q`), `GET /api/ref/kota/:id` (`200`), `POST /api/ref/kota` (`201`), `PATCH /api/ref/kota/:id` (`200`), `DELETE /api/ref/kota/:id` (`204`) — read: `ref:sipil:read`, write: `ref:sipil:write` (`user:super-admin`)
    *   `POST /api/ref/kecamatan/search` (`200`, filters `kotaId`, exact-match `kode`/`slug`, `active`, `q`), `GET /api/ref/kecamatan/:id` (`200`), `POST /api/ref/kecamatan` (`201`), `PATCH /api/ref/kecamatan/:id` (`200`), `DELETE /api/ref/kecamatan/:id` (`204`)
    *   `POST /api/ref/kelurahan/search` (`200`, filters `kecamatanId`, exact-match `kode`/`slug`, `active`, `q`), `GET /api/ref/kelurahan/:id` (`200`), `POST /api/ref/kelurahan` (`201`), `PATCH /api/ref/kelurahan/:id` (`200`), `DELETE /api/ref/kelurahan/:id` (`204`)
*   **Reference Dictionary (`/api/ref/lookups`):**
    *   `POST /api/ref/lookups/search` (`200`, `ref:master-data:read`; filters `category`, exact-match `code`, `scope`: `all` | `global` | `paroki`, `active`, `q`)
    *   `GET /api/ref/lookups/:id` (`200`, `ref:master-data:read`)
    *   `POST /api/ref/lookups` (`201`), `PATCH /api/ref/lookups/:id` (`200`), `DELETE /api/ref/lookups/:id` (`204`) — service-level authz: global items (`paroki_id = NULL`) require `user:super-admin`; parish items (`paroki_id = <tenant>`) allow `tenant:paroki-admin` for the target `paroki`, `tenant:keuskupan-admin` for its parent `keuskupan`, or `user:super-admin`

### Casbin Permissions (`internal/ref/ref.go`)

`RegisterPermissions` registers 5 permissions on `authz.DomainGlobal` (`"*"`):
*   `ref:keuskupan` (`PermKeuskupan`) — `read`: `user:super-admin`, `user:user`, `tenant:keuskupan-admin`; `write`: `user:super-admin`, `tenant:keuskupan-admin`
*   `ref:kevikepan` (`PermKevikepan`) — `read`: `user:super-admin`, `user:user`, `tenant:keuskupan-admin`; `write`: `user:super-admin`, `tenant:keuskupan-admin`
*   `ref:sipil` (`PermSipil`) — `read`: `user:super-admin`, `user:user`; `write`: `user:super-admin`
*   `ref:paroki` (`PermParoki`) — `read`: `user:super-admin`, `user:user`, `tenant:keuskupan-admin`; `write`: `user:super-admin`, `tenant:keuskupan-admin` (note: `tenant:paroki-admin` profile edits use service-level authz on `PATCH /api/ref/paroki/:id`)
*   `ref:master-data` (`PermMasterData`) — `read`: `user:super-admin`, `user:user`, `tenant:keuskupan-admin`, `tenant:paroki-admin`; `write`: `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin` (note: `lookups` write endpoints enforce service-level `isSuperAdmin` + domain scoping, bypassing Casbin write middleware)

### Cross-Feature Go Facade (`internal/ref/ref.go`)

*   **Re-exported read-only DTO types:** `Keuskupan`, `Kevikepan`, `Kota`, `Kecamatan`, `Kelurahan`, `Paroki`, `Lookup`
*   **Exported interface:** `KlerusInUseChecker` (`IsKeuskupanInUseByKlerus(ctx, id) (bool, error)`, `IsKevikepanInUseByKlerus(ctx, id) (bool, error)`, `IsParokiInUseByKlerus(ctx, id) (bool, error)`, `IsKongregasiInUseByKlerus(ctx, code) (bool, error)`)
*   **Exported methods on `*Feature`:**
    *   `GetKeuskupan(ctx context.Context, id uuid.UUID) (*Keuskupan, error)`
    *   `GetKevikepan(ctx context.Context, id uuid.UUID) (*Kevikepan, error)`
    *   `GetParoki(ctx context.Context, parokiID uuid.UUID) (*Paroki, error)`
    *   `GetParokiByCode(ctx context.Context, code string) (*Paroki, error)` (queries by `slug`)
    *   `ValidateKota(ctx context.Context, kotaID uuid.UUID) (*Kota, error)`
    *   `ValidateKecamatan(ctx context.Context, kotaID, kecamatanID uuid.UUID) (*Kecamatan, error)`
    *   `ValidateKelurahan(ctx context.Context, kecamatanID, kelurahanID uuid.UUID) (*Kelurahan, error)`
    *   `HasActiveLookup(ctx context.Context, parokiID uuid.UUID, category, code string) (bool, error)`
    *   `Bootstrap(ctx context.Context) error` — idempotently seeds 10 default global `kongregasi` items (`svd`, `msf`, `sj`, `ofmcap`, `ofm`, `osc`, `cm`, `ocarm`, `scj`, `pr`)
    *   `SetKlerusInUseChecker(c KlerusInUseChecker)` — registers active-reference guard hook from `klerus`
    *   `SyncKeuskupanUskup(ctx context.Context, id uuid.UUID, uskup *string) error` — called by `klerus` when the active `uskup` assignment changes
    *   `SyncKevikepanVikep(ctx context.Context, id uuid.UUID, vikep *string) error` — called by `klerus` when the active `vikep` assignment changes
    *   `SyncParokiPastor(ctx context.Context, id uuid.UUID, pastor *string) error` — called by `klerus` when the active `pastor_kepala`/`administrator_paroki` assignment changes

### MCP Tools (`internal/ref/mcp.go`, `RegisterMCP`)

*   `ref_get_paroki` — reads the caller's active `paroki` directory profile (`PermParoki:read` + `RequireTenant`)
*   `ref_list_paroki` — lists `paroki` directory entries with optional `keuskupanId`, `kevikepanId`, `query`, `active`, `limit` filters (`PermParoki:read` global)
*   `ref_list_kevikepan` — lists `kevikepan` entries for `keuskupanId` or falls back to the caller's active `paroki`'s parent `keuskupan` (`PermKevikepan:read` global; returns `TENANT_REQUIRED` if neither is present)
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

*   **Input Normalization ([conventions.md](conventions.md) G6):**
    *   `kode` must be a positive integer (`> 0`).
    *   `slug` and `Lookup.code` are trimmed and lowercased, validated against `^[a-z0-9][a-z0-9_-]{1,63}$` (`2..64` characters).
    *   `telepon` is normalized to E.164 (`0...` -> `+62...`, `62...` -> `+62...`, validated against `^\+[1-9][0-9]{6,14}$`).
    *   `email` is trimmed and lowercased.
*   **Coordinates Validation (`Keuskupan`, `Paroki`):** `latitude` (`[-90, 90]`) and `longitude` (`[-180, 180]`) must be provided as a pair; `UpdateKeuskupanRequest` and `UpdateParokiRequest` support `clearCoordinates` (rejects setting coordinates when `clearCoordinates` is `true` with `422 VALIDATION_ERROR`).
*   **`Paroki` Hierarchy & Civil Invariants:**
    *   `induk_id` cannot reference the `Paroki` itself (`422 SELF_REFERENCE`), cannot point to a `Paroki` that already has an `induk_id` (`422 MAX_DEPTH`), cannot be set on a `Paroki` that already has children (`422 HAS_CHILDREN`), and must belong to the same `keuskupan_id` (`422 KEUSKUPAN_MISMATCH`).
    *   `kevikepan_id` must belong to the same `keuskupan_id` (`422 KEUSKUPAN_MISMATCH`).
    *   On `Create*`/`Update*` of `Keuskupan`/`Paroki`, civil mismatches (`kecamatanId` not in `kotaId`, `kelurahanId` not in `kecamatanId`) return `422 VALIDATION_ERROR` (`KOTA_MISMATCH` / `KECAMATAN_MISMATCH`), whereas the `ValidateKecamatan`/`ValidateKelurahan` facade methods return `404`.
*   **`paroki.status_paroki` Validation:** When provided on `Paroki` create/update, the value must match an active item in `lookups` under category `status_paroki` (`HasActiveLookup`).
*   **`POST /api/ref/paroki/search` `memberOnly`:** When `filter.memberOnly` is `true`, filters `Paroki` rows where the authenticated user holds an active `TenantMember` record.
*   **Hybrid `lookups` Merge & Pagination:** Supports 5 cross-feature non-`umat` categories (`status_paroki`, `kongregasi`, `org_position`, `event_type`, `liturgi_song_part`). `POST /api/ref/lookups/search` enforces `RequireTenant` only when `filter.scope == "paroki"` (when `scope` is `"global"` or `"all"` without an active tenant, it returns global items). Parish items override global items with matching `(category, code)`, and results are sorted by `(sort_order ASC, created_at DESC, id DESC)`. Non-`kongregasi` lookup categories are soft-referenced string codes without deletion guards.
*   **Scoped Authorization ([conventions.md](conventions.md) G5/G8):**
    *   `tenant:keuskupan-admin` may mutate `Keuskupan`, `Kevikepan`, `Paroki`, and parish `Lookup` records under the `keuskupan_id` matching their Casbin domain `"keuskupan:<keuskupan_id>"`.
    *   `tenant:paroki-admin` may mutate `Paroki` profile/contact fields and parish `Lookup` items under domain `"paroki:<paroki_id>"`.
*   **Deletion Guards (`409 REF_IN_USE`) & Soft-Delete (`204 No Content`):**
    *   Dependency checks against `Tenant`, `Wilayah`, `Lingkungan`, `Lookup`, `Organization`, `Event`, `LiturgiBidang`, `LiturgiPetugas`, `LiturgiLagu`, `Keluarga`, `Umat`, `UmatSakramen`, `AgentSession`, and `AgentMemory` execute directly via Ent `Exist(ctx)` queries in the `ref` repository layer.
    *   Dependency checks against `Klerus`, `KlerusPenugasan`, and `kongregasi` run via the `KlerusInUseChecker` callback injected through `SetKlerusInUseChecker`.
    *   `Keuskupan` cannot be deleted if it still has active `Kevikepan`, `Paroki`, `Tenant`, `Klerus`, or `KlerusPenugasan` records.
    *   `Kevikepan` cannot be deleted if it still has active `Paroki` or `KlerusPenugasan` records.
    *   `Paroki` cannot be deleted if it still has child `Paroki` (`induk_id`), active `Tenant`, `Wilayah`, `Lingkungan`, `KlerusPenugasan`, `Lookup`, `Organization`, `Event`, `LiturgiBidang`, `LiturgiPetugas`, `LiturgiLagu`, `Keluarga`, `Umat`, `UmatSakramen`, `AgentSession`, or `AgentMemory` records.
    *   `Kota`/`Kecamatan`/`Kelurahan` cannot be deleted if they still have children or are referenced by active `Keuskupan`, `Paroki`, `Keluarga`, or `Umat` records.
    *   A global `Lookup` in category `kongregasi` cannot be deleted if its `code` is still referenced by an active `klerus.kongregasi`.
*   **Write-Through Sync from `klerus`:** `SyncKeuskupanUskup`, `SyncKevikepanVikep`, and `SyncParokiPastor` trim empty strings to `NULL` and synchronously update `uskup`/`vikep`/`pastor` whenever active assignments change in `klerus`.

### Errors and Edge Cases

| HTTP | Error Code | Condition |
| --- | --- | --- |
| `400` | `BAD_REQUEST` / `INVALID_CURSOR` | Invalid JSON payload, unknown fields, or malformed cursor pagination token |
| `400` | `TENANT_REQUIRED` | Parish-scoped endpoint (`scope: "paroki"`) or MCP tool called without an active `paroki` tenant context |
| `403` | `REF_FORBIDDEN` / `FORBIDDEN` | Caller attempts to mutate another `keuskupan`/`paroki` directory or lookup item without permission |
| `404` | `REF_KEUSKUPAN_NOT_FOUND` | `Keuskupan` not found or soft-deleted |
| `404` | `REF_KEVIKEPAN_NOT_FOUND` | `Kevikepan` not found or soft-deleted |
| `404` | `REF_PAROKI_NOT_FOUND` | `Paroki` not found or soft-deleted |
| `404` | `REF_KOTA_NOT_FOUND` | `Kota` not found or soft-deleted |
| `404` | `REF_KECAMATAN_NOT_FOUND` | `Kecamatan` not found or does not belong to the specified `kota_id` (facade) |
| `404` | `REF_KELURAHAN_NOT_FOUND` | `Kelurahan` not found or does not belong to the specified `kecamatan_id` (facade) |
| `404` | `REF_LOOKUP_NOT_FOUND` | `Lookup` not found or soft-deleted |
| `409` | `REF_CODE_CONFLICT` | `kode`, `slug`, or `code` is already used by an active entity in the same scope |
| `409` | `REF_IN_USE` | Entity still has active child relations or active downstream references |
| `422` | `VALIDATION_ERROR` | Invalid `kode`/`slug`/`code`, non-E.164 `telepon`, unpaired/invalid coordinates, hierarchy mismatch (`SELF_REFERENCE`, `MAX_DEPTH`, `HAS_CHILDREN`, `KEUSKUPAN_MISMATCH`, `KOTA_MISMATCH`, `KECAMATAN_MISMATCH`), or inactive `statusParoki` |

### Dependencies

*   **Upstream dependencies:** `internal/user` (auth middleware, principal, Casbin roles), `internal/platform/authz`, `internal/platform/httpx`, `internal/platform/errx`.
*   **Downstream consumers (and Ent deletion-guard targets):** `internal/tenant` (directory hydration, `keuskupan_id`/`paroki_id` validation, `TenantMember` filter), `internal/klerus` (validation, `uskup`/`vikep`/`pastor` sync, `SetKlerusInUseChecker`), `internal/umat` (civil region validation and `keuskupan_id`/`paroki_sakramen_id`), `internal/org`, `internal/event`, `internal/liturgi` (`HasActiveLookup`), `internal/agent` (MCP tools).

--------------------------------------------------------------------------------

## Alternatives Considered

### Alternative A: Dedicated `/upsert` Endpoints for External Sync

*   **Pros**: Allows external sync clients to create or update reference records in a single HTTP request.
*   **Cons**: Expands the public HTTP API surface with special-purpose mutation semantics outside standard REST CRUD and bypasses explicit conflict handling.
*   **Reason for Rejection**: Adding exact-match `filter.kode`, `filter.slug`, and `filter.code` on existing `/api/ref/*/search` endpoints enables indexed cache hydration and `409 REF_CODE_CONFLICT` recovery without adding `/upsert` endpoints.

### Alternative B: Keeping Operational Tenant Attributes Inside `ref.paroki`

*   **Pros**: Avoids splitting directory data and tenant operational configuration across two tables and features.
*   **Cons**: Forces un-onboarded directory parishes to carry operational workspace columns (`timezone`, `logo_url`, `kop_surat`, `settings`, `status`) and entangles catalog reads with tenant lifecycle management and cross-feature Ent edges.
*   **Reason for Rejection**: Operational workspace attributes along with `tenant_members`, `wilayah`, and `lingkungan` are separated into `internal/tenant`, with cross-feature references using scalar UUIDs ([conventions.md](conventions.md) G3) and no cross-feature Ent edges.

--------------------------------------------------------------------------------

## Risks & Mitigations

*   **Non-Transactional `klerus` Write-Through Sync & Dual-Writer Drift**: Cross-feature calls cannot share `*ent.Tx` (`conventions.md` G7), and `PATCH` endpoints also accept `uskup`/`vikep`/`pastor`. *Mitigation*: Re-saving the active assignment in `klerus` re-syncs the summary text column; avoid manual edits to `uskup`/`vikep`/`pastor` when `klerus` manages leadership.
*   **`SetKlerusInUseChecker` Unwired Nil State**: If `SetKlerusInUseChecker` is not called at startup, `klerus` deletion guards are skipped silently. *Mitigation*: Wire `refFeature.SetKlerusInUseChecker(klerusFeature)` unconditionally in `cmd/domus/serve.go` and integration test suites.
*   **Cross-Feature Ent Deletion Guards & Non-Partial Unique Indexes**: Direct Ent queries in `internal/ref/repo/` couple `ref` deletion checks to downstream schemas, and non-partial unique indexes rely on `Create*` reactivation inside `WithTx`. *Mitigation*: Keep `Dependencies` updated when downstream tables reference `ref` IDs, and migrate unique indexes to `WHERE deleted_at IS NULL` if hard-failing `Create*` on soft-deleted keys is ever replaced.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: All `/api/ref/*` endpoints require `AuthenticateMiddleware` + `RequireAuth` and strict JSON decoding (`DisallowUnknownFields`). Write operations enforce service-level domain scoping (`"keuskupan:<id>"`, `"paroki:<id>"`, or `user:super-admin`).
*   **Performance & Latency**: Unique indexes on `(kode)`, `(slug)`, `(keuskupan_id, kode|slug)`, `(kota_id, kode|slug)`, `(kecamatan_id, kode|slug)`, `(paroki_id, category, code)`, and partial unique `lookup_global_category_code` ensure indexed exact-match lookups and indexed cursor-paginated search.
*   **Rollout & Rollback**: All 7 reference tables use `SoftDeleteMixin` for soft-deletion and idempotent `Bootstrap(ctx)` seeding of default global `kongregasi` lookups.

--------------------------------------------------------------------------------

## Additional Resources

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
*   [Liturgi (`liturgi`)](liturgi.md)
*   [AI Agent (`agent`)](agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Implemented Files (Summary of Shipped Feature)

#### Phase 1: Ent ORM Schemas (`ent/schema/`)
*   **Files**: `ent/schema/keuskupan.go`, `ent/schema/kevikepan.go`, `ent/schema/paroki.go`, `ent/schema/kota.go`, `ent/schema/kecamatan.go`, `ent/schema/kelurahan.go`, `ent/schema/lookup.go` (plus generated `ent/*` via `mise run ent`).
*   **Summary of Changes**: Defined the 7 reference tables with `IDMixin`, `AuditMixin`, `SoftDeleteMixin`, intra-feature edges, and unique/partial unique indexes.

#### Phase 2: Go Feature Facade, Domain, Repository, Service, and MCP (`internal/ref/`)
*   **Files**:
    *   `internal/ref/ref.go`, `internal/ref/mcp.go`, `internal/ref/ref_test.go`, `internal/ref/mcp_test.go`
    *   `internal/ref/domain/dto.go`, `internal/ref/domain/errors.go`
    *   `internal/ref/repo/repo.go`, `internal/ref/repo/keuskupan.go`, `internal/ref/repo/kevikepan.go`, `internal/ref/repo/paroki.go`, `internal/ref/repo/sipil.go`, `internal/ref/repo/lookup.go`
    *   `internal/ref/service/service.go`, `internal/ref/service/keuskupan.go`, `internal/ref/service/kevikepan.go`, `internal/ref/service/paroki.go`, `internal/ref/service/paroki_test.go`, `internal/ref/service/sipil.go`, `internal/ref/service/lookup.go`
    *   Wiring: `cmd/domus/serve.go`, `internal/app/fiber.go` (plus `api/swagger.json` via `mise run api`).
*   **Summary of Changes**: Implemented Casbin registration, read-only DTO exports, `Bootstrap` (10 `kongregasi` defaults), `SetKlerusInUseChecker`, `klerus` sync hooks, `RegisterMCP`, `/api/ref/*` handlers, exact-match `kode`/`slug`/`code` filters, E.164/slug normalization, `clearCoordinates` + `status_paroki` validation, scoped authorization, and cross-feature `409 REF_IN_USE` deletion guards.

#### Phase 3: Frontend Routes, API Layer, Components, and Pages (`ui/app/features/ref/`)
*   **Files**:
    *   `ui/app/features/ref/app.ts`, `ui/app/features/ref/routes.ts`, `ui/app/features/ref/model.ts`, `ui/app/features/ref/model.test.ts`
    *   `ui/app/features/ref/api/keys.ts`, `ui/app/features/ref/api/types.ts`, `ui/app/features/ref/api/errors.ts`, `ui/app/features/ref/api/queries.ts`, `ui/app/features/ref/api/actions.ts`
    *   `ui/app/features/ref/components/ParokiSectionCards.tsx`
    *   `ui/app/features/ref/pages/GerejawiHubPage.tsx`, `ui/app/features/ref/pages/KeuskupanListPage.tsx`, `ui/app/features/ref/pages/KeuskupanFormPage.tsx`, `ui/app/features/ref/pages/KevikepanListPage.tsx`, `ui/app/features/ref/pages/KevikepanFormPage.tsx`, `ui/app/features/ref/pages/ParokiListPage.tsx`, `ui/app/features/ref/pages/ParokiCreateWizardPage.tsx`, `ui/app/features/ref/pages/ParokiDetailPage.tsx`, `ui/app/features/ref/pages/SipilHubPage.tsx`, `ui/app/features/ref/pages/KotaListPage.tsx`, `ui/app/features/ref/pages/KotaFormPage.tsx`, `ui/app/features/ref/pages/KecamatanListPage.tsx`, `ui/app/features/ref/pages/KecamatanFormPage.tsx`, `ui/app/features/ref/pages/KelurahanListPage.tsx`, `ui/app/features/ref/pages/KelurahanFormPage.tsx`, `ui/app/features/ref/pages/LookupsPage.tsx`, `ui/app/features/ref/pages/LookupFormPage.tsx`
    *   Generated types: `ui/app/shared/api/schema.d.ts` (`mise run api`).
*   **Summary of Changes**: Implemented `/settings/gerejawi*`, `/settings/sipil*`, and `/settings/lookups*` hubs, list pages, wizards, and form pages.

### Verification Plan

*   **UI Typecheck, Lint & Tests**: `bun run --cwd ui typecheck`, `biome check ui/app`, `bun test --cwd ui --pass-with-no-tests` (or `mise run qc:ui`).
*   **Go Unit & Handler Tests**: `go test -race ./internal/ref/...` and `mise run qc:api` (requires running ParadeDB / `TEST_DSN` for DB-backed handler/repo suites).
*   **Key Scenarios Covered**: Scoped authorization (`user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`), exact-match `kode`/`slug`/`code` search, `status_paroki` and coordinate validation (`422`), `Paroki` hierarchy invariants, and `409 REF_IN_USE` deletion guards.

--------------------------------------------------------------------------------

*Drafted with EGM*
