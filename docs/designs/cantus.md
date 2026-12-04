# Cantus (`cantus`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Cantus (`cantus`) feature provides a cross-parish Catholic hymn and psalm repertoire catalog (`Cantus`, table `cantus`) unifying official hymnals (*Puji Syukur*, *Madah Bakti*, *Kidung Adi*), Responsorial Psalms (*Mazmur Tanggapan*) with Gospel Acclamations (*Bait Pengantar Injil* / BPI), and non-liturgical (*profan*) songs without `paroki_id` isolation. It integrates with reusable parish/org song lineups (`cantus_setlists` / `cantus_setlist_items`) in [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md), Mass schedules in [Liturgi (`liturgi`)](./liturgi.md), and sub-agent **Sesilia** in [AI Agent (`agent`)](./agent.md).

## The Problem

Parishes across Indonesia share the same national Catholic hymnals and liturgical psalms, yet each parish choir and organist typically re-enters song titles, numbers, keys, lyrics, and PDF sheet music independently. Without a shared global catalog, duplicate entries proliferate, Mass song planning requires manual typing, and importing PDF scores is slow.

To solve this, Domus provides a single global `cantus` directory readable by all authenticated users without parish tenant isolation, managed centrally by `cantus:admin` curators with S3 media uploads, AI Vision PDF score extraction (`PartiturExtractor`), and cross-feature deletion protection against active setlist lineups (`cantus_setlist_items`, see [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)).

## Goals

*   Maintain a global single-table catalog (`cantus`) with active-unique `slug`, `jenis` classification (`lagu` | `mazmur` | `profan`), multi-label `tag`, `kredit`, `media` (S3 uploads and URLs), and structured JSONB `meta` (including Mazmur + BPI structure).
*   Allow global read access for all authenticated users (`user:user`) without `RequireTenant` ([User (`user`)](./user.md)), while restricting write, upload, and extraction operations to global role `cantus:admin` (centrally managed via `users.cantus_admin` at `/users`).
*   Enforce soft-delete reactivation on matching `slug` and block deletion with `409 CANTUS_IN_USE` via the `SetInUseChecker` hook when referenced by `cantus_setlist_items` ([Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)).
*   Support S3 media upload (`POST /api/cantus/media/upload`) and hot-reloaded `storage.s3.*` runtime settings, plus 6 MCP tools (`cantus_search`, `cantus_get`, `cantus_extract_pdf`, `cantus_create`, `cantus_update`, `cantus_delete`) including AI Vision PDF score extraction.

## Non-Goals

*   Per-parish isolated song catalogs (`paroki_id`).
*   Parish and organization song lineups (managed in `cantus_setlists` and `cantus_setlist_items`; see [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)).
*   Interactive browser sheet-music editor or renderer (MusicXML / MIDI).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Parishioner or Organist Searches the Global Repertoire

*   **Given**: An authenticated `user:user` (with or without an active `paroki`) navigates to `/cantus` or invokes `POST /api/cantus/search` and `GET /api/cantus/:id`.
*   **When**: The user searches across `judul`, `nomor`, `lirik`, and `kredit` with filters (`slug`, `jenis`, `sumber`, `kategori`, `tag`, `nadaDasar`, `status`) and paginates with a cursor.
*   **Then**: The server returns matching entries with query-hash-bound keyset pagination (`cantusCursor`), and detail responses include `canManage` reflecting whether the caller holds `cantus:admin`.

### CUJ 2: Cantus Admin Creates, Uploads Media, and Manages Entries

*   **Given**: A user granted global role `cantus:admin` via `users.cantus_admin` at `/users` navigates to `/cantus/new` or `/cantus/:cantusId`.
*   **When**: The admin uploads sheet music/audio via `POST /api/cantus/media/upload`, submits the 3-step create wizard (`POST /api/cantus`), edits sections (`PATCH /api/cantus/:id`), or attempts to delete an entry (`DELETE /api/cantus/:id`).
*   **Then**: S3 uploads succeed when `storage.s3.*` is configured (or return `422 CANTUS_STORAGE_UNCONFIGURED`), soft-deleted slugs are reactivated on re-creation, non-`cantus:admin` callers receive `403 CANTUS_FORBIDDEN`, and deletion of an entry referenced by `cantus_setlist_items` ([Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)) is blocked with `409 CANTUS_IN_USE`.

### CUJ 3: Sub-Agent Sesilia Extracts PDF Scores and Registers Songs

*   **Given**: An authenticated `cantus:admin` uploads a PDF score via AI Agent chat or provides a `pdfUrl` / `base64Data`, and `SetPartiturExtractor` is wired to `agent.ExtractCantusPartitur`.
*   **When**: Sub-agent **Sesilia** calls `cantus_extract_pdf` followed by `cantus_create` or `cantus_update` with `sourceS3Key` and `mediaTitle`.
*   **Then**: `cantus_extract_pdf` validates the `%PDF-` header, `20 MiB` size limit, `s3Key` prefix allowlist, and anti-SSRF rules before returning `PartiturExtractOutput` (`songs`, `pageCount`, `warnings`, `sourceS3Key`), and `cantus_create`/`cantus_update` verifies caller `user_id` ownership on `agent/<paroki_id>/<user_id>/...`, promotes the PDF to `cantus/<yyyy>/<mm>/<uuid>-<sanitized_filename>`, and appends it to `cantus.media[]`.

## Technical Plan (Architecture)

### High-Level Architecture

```text
Web UI (/cantus, /cantus/new, /cantus/:cantusId)  &  Sub-Agent Sesilia (MCP)
  │  HTTP JSON / Multipart (RequireAuth, NO RequireTenant)   │  6 MCP Tools
  ▼                                                          ▼
internal/cantus/handler/handler.go              internal/cantus/mcp.go
  └──────────────────────────┬───────────────────────────────┘
                             ▼
             internal/cantus/service/{service.go,partitur.go}
               ├── repo.go -> ent/schema/cantus.go (Global table, no paroki_id)
               ├── s3x.Client (hot-reloaded via storage.s3.* settings)
               ├── InUseChecker callback -> liturgi.IsCantusInUse (wired in internal/app/domus.go)
               └── PartiturExtractor interface -> agent.ExtractCantusPartitur (wired in internal/app/domus.go)
```

### Data Model & State

#### `cantus` (`ent/schema/cantus.go`)

Mixins: `IDMixin`, `AuditMixin`, `SoftDeleteMixin` per [Global Conventions](./conventions.md) (Global Primary Entity without `paroki_id` isolation, `G1`/`G2`).

| Field (DB / JSON) | Type | Constraints / Default |
| --- | --- | --- |
| `slug` / `slug` | `string` | `NotEmpty()`, format `^[a-z0-9][a-z0-9_-]{1,63}$`, partial unique `WHERE deleted_at IS NULL` |
| `jenis` / `jenis` | `enum` | `lagu` \| `mazmur` \| `profan` (liturgical status is derived from `jenis != "profan"`) |
| `sumber` / `sumber` | `*string` | Optional, nillable (e.g., `"PS"`, `"MB"`, `"KA"`, `"Mazmur"`) |
| `nomor` / `nomor` | `*string` | Optional, nillable (e.g., `"PS-542"`, `"MB-123"`, `"MT-012"`) |
| `judul` / `judul` | `string` | `NotEmpty()` |
| `kategori` / `kategori` | `*string` | Optional, nillable (e.g., `"Pembuka"`, `"Persembahan"`, `"Komuni"`) |
| `tag` / `tag` | `JSON []string` | Default `[]` |
| `nada_dasar` / `nadaDasar` | `*string` | Optional, nillable (e.g., `"D"`, `"C"`, `"As"`, `"1=D"`) |
| `lirik` / `lirik` | `*string` | `field.Text`, optional, nillable |
| `kredit` / `kredit` | `JSON map[string]string` | Optional (`lagu` melody, `syair` lyrics, `aransemen` arrangement) |
| `media` / `media` | `JSON []CantusMediaItem` | Optional (`{ type: "image"\|"pdf"\|"audio"\|"video", title?, viewUrl?, downloadUrl?, s3Key? }`) |
| `meta` / `meta` | `JSON map[string]any` | Optional (for `mazmur`: `perayaan` celebration, `siklus_tahun` lectionary cycle `A\|B\|C\|I\|II`, `masa` liturgical season, `ref_alkitab` scripture ref, `ulangan` refrain, `bait` verse, `bpi` Gospel Acclamation; for `lagu`/`profan`: `birama` time signature, `tempo`, `not_awal` starting note) |
| `status` / `status` | `enum` (`"draft" \| "published"`) | Default `"published"` |

*   **Indexes:**
    *   Partial unique `cantus_slug_active_unique`: `(slug) WHERE deleted_at IS NULL`
    *   `(sumber, nomor)`
    *   `(jenis, sumber, status)`
    *   `(judul)`
*   **State transitions:**
    *   `status = "published"` <-> `status = "draft"` via `PATCH /api/cantus/:id` (drafting/unpublishing to keep historical `cantus_setlist_items` references intact).
    *   Soft-delete (`deleted_at = NOW()`) via `DELETE /api/cantus/:id`; automatically reactivated if `POST /api/cantus` (or `cantus_create`) submits a previously soft-deleted `slug`.

### HTTP Endpoints (`internal/cantus/handler/handler.go`)

All endpoints under `/api/cantus` pass through `AuthenticateMiddleware` + `RequireAuth` (**without** `RequireTenant`) per [User (`user`)](./user.md).

| Method & Path | Permission | Status | Contract Summary |
| --- | --- | --- | --- |
| `POST /api/cantus/search` | `cantus:cantus` (`read`) | `200` | Searches across `judul`, `nomor`, `lirik`, `kredit` with `filter` (`slug`, `jenis`, `sumber`, `kategori`, `tag`, `nadaDasar`, `status` — `"draft"` \| `"published"`, returns all statuses when `status` is omitted), query-hash-bound keyset cursor (`cantusCursor`), `limit` `1..100`. |
| `POST /api/cantus/media/upload` | `cantus:cantus` (`write`) | `201` | Uploads media (`multipart/form-data`: `file` max `20 MiB`, optional `title`) to S3; returns `UploadCantusMediaResponse` (`type`, `title?`, `s3Key`, `viewUrl`, `downloadUrl`, `mimeType`, `sizeBytes`). |
| `GET /api/cantus/:id` | `cantus:cantus` (`read`) | `200` | Full `CantusResponse` details including `canManage` flag. |
| `POST /api/cantus` | `cantus:cantus` (`write`) | `201` | Creates a new entry or reactivates a soft-deleted `slug` (`CreateCantusRequest`, supports `sourceS3Key` & `mediaTitle`). |
| `PATCH /api/cantus/:id` | `cantus:cantus` (`write`) | `200` | Partially updates fields / toggles `status` (`"draft" \| "published"`) (`UpdateCantusRequest`, supports `sourceS3Key` & `mediaTitle`). |
| `DELETE /api/cantus/:id` | `cantus:cantus` (`write`) | `204` | Soft-deletes entry (rejected with `409 CANTUS_IN_USE` if still referenced by `cantus_setlist_items`). |

### MCP Tools (`internal/cantus/mcp.go` via `RegisterMCP`)

| Tool | Authz | Input / Output |
| --- | --- | --- |
| `cantus_search` | `cantus:cantus` (`read`) | Input: `MCPSearchInput` (`query`, `slug`, `jenis`, `sumber`, `kategori`, `tag`, `nadaDasar`, `status` `"published" \| "draft" \| "all"` defaulting to `"published"` when omitted, `limit`). Output: `{ cantus: []MCPCantusItem }`. |
| `cantus_get` | `cantus:cantus` (`read`) | Input: `cantusId` or `slug`. Output: `MCPCantusItem`. |
| `cantus_extract_pdf` | `cantus:cantus` (`write`) | Input: `MCPExtractPDFInput` (exactly one of `s3Key`, `pdfUrl`, `base64Data`; optional `filename`, `hints`). Output `domain.PartiturExtractOutput`: `{ songs: []ExtractedCantusDraft, pageCount?, warnings?, sourceS3Key? }`. |
| `cantus_create` | `cantus:cantus` (`write`) | Input: `MCPCreateInput` (supports `sourceS3Key` + `mediaTitle` to promote PDF into `cantus/...`). Output: `MCPCantusItem`. |
| `cantus_update` | `cantus:cantus` (`write`) | Input: `MCPUpdateInput` (`cantusId`, partial fields, optional `sourceS3Key` + `mediaTitle`). Output: `MCPCantusItem`. |
| `cantus_delete` | `cantus:cantus` (`write`) | Input: `cantusId` or `slug`. Soft-delete with `409 CANTUS_IN_USE` guard. |

### Go Facade (`internal/cantus/cantus.go`)

*   Re-exported types: `Cantus` (`= domain.CantusResponse`), `CantusMedia`, `PartiturExtractInput`, `PartiturExtractOutput`, `ExtractedCantusDraft`, `PartiturExtractor` (`interface { ExtractCantusPartitur(ctx context.Context, in PartiturExtractInput) (PartiturExtractOutput, error) }`).
*   Re-exported constants: `RoleAdmin` (`"cantus:admin"`), `PermCantus` (`"cantus:cantus"`), `SettingS3Endpoint`, `SettingS3Region`, `SettingS3Bucket`, `SettingS3AccessKeyID`, `SettingS3SecretAccessKey`, `SettingS3PublicBaseURL`.
*   Methods:
    *   `New(db, enforcer, users) *Feature`
    *   `Register(api fiber.Router)`
    *   `RegisterPermissions(ctx, e)`
    *   `RegisterSettings(s *setting.Store)`
    *   `RegisterMCP(s *mcp.Server)`
    *   `GetCantus(ctx, id uuid.UUID) (Cantus, error)`
    *   `SetInUseChecker(fn func(ctx context.Context, cantusID uuid.UUID) (bool, error))`
    *   `SetPartiturExtractor(e PartiturExtractor)`

### Runtime Settings (`internal/cantus/cantus.go`)

`(*Feature).RegisterSettings(s *setting.Store)` registers 6 settings under group `"S3 Storage"` with an `OnChange` listener to hot-reload `*s3x.Client`:

*   `storage.s3.endpoint`
*   `storage.s3.region` (default `"us-east-1"`)
*   `storage.s3.bucket`
*   `storage.s3.access_key_id`
*   `storage.s3.secret_access_key` (`Secret: true`)
*   `storage.s3.public_base_url` (optional)

### UI Routes (`ui/app/features/cantus/routes.ts`)

*   `/cantus` (`CantusDirectoryPage.tsx`) — global hymn/psalm search & filter directory (`"Nyanyian"` tile in `/` launcher).
*   `/cantus/new` (`CantusCreateWizardPage.tsx`) — 3-step wizard (Identity & Classification -> Lyrics / Mazmur & BPI -> Credits & Media) for `cantus:admin` only.
*   `/cantus/:cantusId` (`CantusDetailPage.tsx`) — 4 read-first & edit-per-section cards plus `InductiveDangerZone` (Section 5, shared `ConfirmDialog` deletion guard).

### Behavior, Invariants & Side Effects

1.  **Casbin Role & Least-Privilege (`G8` — explicit global role assignment per [Global Conventions](./conventions.md)):**
    *   `RegisterPermissions` registers global role `cantus:admin` (`"Admin Nyanyian"`, `RoleScopeGlobal`).
    *   Policies on domain `"*"`: `user:user` -> `cantus:cantus` `read`; `cantus:admin` -> `cantus:cantus` `read` & `write`.
    *   `user:super-admin` does not implicitly hold write access to `/api/cantus`; granting/revoking `cantus:admin` is centrally managed via `users.cantus_admin` (`PATCH /api/users/:id` at `/users`, synced write-through to Casbin).
2.  **Slug Uniqueness & Reactivation:**
    *   `slug` is validated as lowercase (`^[a-z0-9][a-z0-9_-]{1,63}$`). Collisions against active rows (`deleted_at IS NULL`) return `409 CANTUS_CODE_CONFLICT`.
    *   If a submitted `slug` matches a soft-deleted row, `Create` reactivates that row atomically (`WHERE deleted_at IS NOT NULL`); concurrent reactivation collisions return `409 CANTUS_CODE_CONFLICT`.
3.  **In-Use Delete Guard (`G2` — referential delete protection per [Global Conventions](./conventions.md)):**
    *   `DELETE /api/cantus/:id` and `cantus_delete` invoke the `SetInUseChecker` callback (wired in `internal/app/domus.go`) and reject soft-deletion with `409 CANTUS_IN_USE` if `cantus_id` is still referenced by `cantus_setlist_items` ([Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)).
4.  **S3 Media Upload, Key Allowlist & PDF Promotion:**
    *   `POST /api/cantus/media/upload` and `sourceS3Key` promotion require an active `*s3x.Client`; if unconfigured, they return `422 CANTUS_STORAGE_UNCONFIGURED`.
    *   `media[*].viewUrl` / `downloadUrl` URLs must use `http://` or `https://`. `media[*].s3Key` must be a relative key under `cantus/`.
    *   `sourceS3Key` in `cantus_create` / `cantus_update` and `s3Key` in `cantus_extract_pdf` only accept `cantus/` or `agent/<paroki_id>/<user_id>/...` keys. For `agent/...` keys, the backend verifies caller `user_id` ownership before copying the PDF to `cantus/<yyyy>/<mm>/<uuid>-<sanitized_filename>` and appending it to `cantus.media[]` (`type: "pdf"`).
    *   `Create` checks active slug conflicts before promotion to avoid orphaned S3 uploads on duplicate-slug failures.
5.  **PDF Score Extraction (`cantus_extract_pdf`):**
    *   Accepts exactly one source (`s3Key`, `pdfUrl`, or `base64Data`), enforces `20 MiB` max size (`MaxCantusMediaBytes`), validates the `%PDF-` magic header, and applies anti-SSRF protection on `pdfUrl` (single-resolution dial-time IP validation blocking loopback, private, link-local, CGNAT, and reserved/benchmarking CIDRs, `.local`/`.internal` hosts, non-`80`/`443` ports, and >5 redirects).
    *   Delegates to `PartiturExtractor.ExtractCantusPartitur` (`agent.ExtractCantusPartitur` wired via `SetPartiturExtractor` in `internal/app/domus.go`).

### Errors & Edge Cases

#### HTTP Endpoints

| HTTP | Domain Code | Sentinel / Condition |
| --- | --- | --- |
| `400` | `BAD_REQUEST` | Invalid path UUID, invalid JSON body, or unknown fields. |
| `400` | `INVALID_CURSOR` | Invalid pagination cursor or filter hash mismatch against the active query. |
| `403` | `CANTUS_FORBIDDEN` | `ErrCantusForbidden` — caller does not hold `cantus:admin` on a write endpoint. |
| `404` | `CANTUS_NOT_FOUND` | `ErrCantusNotFound` — entry not found or already soft-deleted. |
| `409` | `CANTUS_CODE_CONFLICT` | `ErrCantusCodeConflict` — `slug` conflicts with an active entry (`deleted_at IS NULL`) or lost a concurrent reactivation race. |
| `409` | `CANTUS_IN_USE` | `ErrCantusInUse` — entry is still referenced by `cantus_setlist_items.cantus_id` (see [Cantus Setlist (`cantus_setlist`)](./cantus_setlist.md)). |
| `422` | `CANTUS_STORAGE_UNCONFIGURED` | `ErrCantusStorageUnconfigured` — S3 storage is not configured in System Settings. |
| `422` | `VALIDATION_ERROR` | Invalid `slug`, empty `judul`, out-of-enum `jenis`/media type, non-`http(s)://` URL, disallowed/traversal `s3Key`, or file `> 20 MiB`. |

#### MCP Tool Errors (`cantus_extract_pdf` & Mutation Tools)

*   `CANTUS_PARTITUR_EXTRACT_FAILED` (`ErrPartiturExtractFailed`): Partitur extractor is not wired or AI Vision PDF extraction failed.
*   `VALIDATION_ERROR` (`INVALID_SOURCE`, `INVALID_URL`, `SSRF_BLOCKED`, `DNS_FAILED`, `FETCH_FAILED`, `INVALID_PDF`, `FILE_TOO_LARGE`, `INVALID_S3_KEY`): Invalid source count, SSRF/port rejection on `pdfUrl`, non-`%PDF-` header, payload `> 20 MiB`, or disallowed `s3Key` prefix.
*   `CANTUS_FORBIDDEN`, `CANTUS_NOT_FOUND`, `CANTUS_CODE_CONFLICT`, `CANTUS_IN_USE`, `CANTUS_STORAGE_UNCONFIGURED`: Same invariants as HTTP endpoints.

### Dependencies

*   Platform: `internal/platform/{authx,authz,errx,httpx,s3x,setting}`.
*   Features: `internal/user` (auth middleware, `RoleUser`, `users.cantus_admin` management), `internal/liturgi` (`GetCantus` consumer and `IsCantusInUse` provider via `SetInUseChecker`), `internal/agent` (`PartiturExtractor` provider via `SetPartiturExtractor` and sub-agent **Sesilia**).

## Alternatives Considered

### Alternative A: Per-Parish Isolated Song Catalogs (`paroki_id`)

*   **Pros**: Parishes could maintain fully separate catalogs with independent numbering.
*   **Cons**: Duplicates national Catholic hymnals (*Puji Syukur*, *Madah Bakti*, *Kidung Adi*) across every parish tenant and prevents shared curation.
*   **Reason for Rejection**: `cantus` intentionally omits `paroki_id` so shared/national Catholic repertoire is maintained once globally.

### Alternative B: Direct Imports Between `internal/cantus`, `internal/liturgi`, and `internal/agent`

*   **Pros**: Direct function calls without callback/interface registration.
*   **Cons**: Creates circular Go package dependencies (`liturgi` imports `cantus`, `agent` imports `cantus`).
*   **Reason for Rejection**: `internal/cantus` injects cross-feature dependencies via `SetInUseChecker` and `SetPartiturExtractor(PartiturExtractor)` in `internal/app/domus.go`.

### Alternative C: Inline `cantus:admin` Role Management Under `/cantus`

*   **Pros**: Admin assignment located adjacent to the catalog UI.
*   **Cons**: Fragments global role administration away from the central user directory.
*   **Reason for Rejection**: `cantus:admin` is centrally managed in `/users` (`"Pengguna Global"`) via `users.cantus_admin` synced write-through to Casbin.

### Alternative D: ParadeDB BM25 / `pg_trgm` Indexing vs `ILIKE` Search

*   **Pros**: Indexed substring/fuzzy matching across `judul`, `nomor`, `lirik`, and `kredit` at large table sizes.
*   **Cons**: Requires custom index migrations or BM25 index synchronization for a single small catalog.
*   **Reason for Rejection**: Standard `ILIKE` queries keep the schema simple while the global repertoire stays in the low thousands of rows.

### Alternative E: Direct Client Presigned S3 PUT vs Server-Proxied Upload

*   **Pros**: Avoids buffering up to `20 MiB` media payloads through the Go server.
*   **Cons**: Requires browser CORS configuration on S3 buckets and separate client-side MIME/size enforcement.
*   **Reason for Rejection**: Server-proxied upload enforces MIME, `20 MiB` size, and `cantus:admin` authz in one place with minimal setup.

--------------------------------------------------------------------------------

## Risks & Limits

*   **Search Sequential Scan Ceiling**: `repo.Search` uses leading-wildcard `ILIKE` across `judul`, `nomor`, `lirik`, and `CAST(kredit AS TEXT)`, which bypasses the `(judul)` B-tree index. Acceptable up to ~10k songs; upgrade to `pg_trgm` GIN or ParadeDB BM25 if catalog size grows further.
*   **In-Memory Media Buffering**: `UploadMedia` and `ExtractPartiturPDF` buffer up to `20 MiB` per request (plus base64 decode overhead) on the Go heap. Risk is bounded because write/extract endpoints are restricted to `cantus:admin`.
*   **Cross-Feature `InUseChecker` TOCTOU Window**: `Delete` runs `inUseChecker` and `SoftDelete` without a cross-feature DB lock (per `G3`/`G7` isolation in [Global Conventions](./conventions.md)). A concurrent `liturgi` write can reference a just-deleted `cantus_id`; `liturgi` must tolerate missing/soft-deleted songs gracefully.
*   **Residual S3 Orphans**: `Create` pre-checks active slug conflicts and `Update` pre-checks row existence before `PutObject`, but `s3x.Client` does not expose `DeleteObject`; concurrent race failures or media removals via `PATCH`/`DELETE` can leave unreferenced objects in S3 (mitigated via S3 bucket lifecycle policies if needed).
*   **Shared `storage.s3.*` Ownership**: `internal/cantus` currently owns `"S3 Storage"` setting registration and hot-reload, causing `internal/agent` to import `cantus.SettingS3*`. Extracting `storage.s3.*` into `internal/platform/s3x` is deferred as a cross-feature cleanup.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Least-privilege separation: `user:super-admin` does not implicitly hold write access to `/api/cantus`; only explicit `cantus:admin` holders can mutate entries or upload media.
    *   `cantus_extract_pdf` blocks SSRF via dial-time IP validation (blocking loopback, private, link-local, CGNAT, and reserved/benchmarking CIDRs), `.local`/`.internal` host rejection, `80`/`443` port restriction, `20 MiB` max payload size, and `%PDF-` magic header checks.
    *   `s3Key` access is restricted to `cantus/` or caller-owned `agent/<paroki_id>/<user_id>/...` paths.
*   **Performance & Latency**:
    *   `POST /api/cantus/search` uses query-hash-bound keyset pagination (8-byte SHA-256 hash of `(q, filter)` embedded in `cantusCursor`) backed by composite indexes `(sumber, nomor)`, `(jenis, sumber, status)`, and `(judul)`.
*   **Rollout & Rollback**:
    *   S3 client configuration hot-reloads via `storage.s3.*` runtime settings; unconfigured S3 returns `422 CANTUS_STORAGE_UNCONFIGURED` without affecting catalog reads or non-media CRUD.

--------------------------------------------------------------------------------

## Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [API Response Standard](./api.md)
*   [Liturgi (`liturgi`)](./liturgi.md)
*   [User (`user`)](./user.md)
*   [AI Agent (`agent`)](./agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Implemented Files

#### 1. `ent/schema/cantus.go` (Implemented)

*   **Type / Scope**: Ent Go Schema
*   **Summary of Changes**: Defines global `Cantus` table (no `paroki_id`) with `IDMixin`, `AuditMixin`, `SoftDeleteMixin`, partial unique `cantus_slug_active_unique` index (`WHERE deleted_at IS NULL`), and JSONB fields (`tag`, `kredit`, `media`, `meta`).

#### 2. `internal/cantus/` & App Wiring (Implemented)

*   **Type / Scope**: Go Feature Facade, MCP Registration & Backend Layers
*   **Summary of Changes**:
    *   `internal/cantus/cantus.go` — Feature facade exporting `RoleAdmin`, `PermCantus`, `SettingS3*` constants, `GetCantus`, `SetInUseChecker`, `SetPartiturExtractor`, `RegisterSettings`, and `RegisterPermissions`.
    *   `internal/cantus/mcp.go` — Registers 6 MCP tools (`cantus_search`, `cantus_get`, `cantus_extract_pdf`, `cantus_create`, `cantus_update`, `cantus_delete`).
    *   `internal/cantus/domain/dto.go`, `internal/cantus/domain/errors.go` — Request/response DTOs, validation helpers, and sentinel errors.
    *   `internal/cantus/handler/handler.go` — Thin Fiber v3 HTTP handlers with Swag annotations.
    *   `internal/cantus/repo/repo.go` — Ent repository with query-hash-bound keyset search and atomic `WHERE deleted_at IS NOT NULL` reactivation.
    *   `internal/cantus/service/service.go`, `internal/cantus/service/partitur.go` — Business logic, S3 upload/promotion with prefix allowlist, compensation cleanup, and anti-SSRF PDF extraction.
    *   `internal/cantus/cantus_test.go`, `internal/cantus/mcp_test.go` — HTTP API and MCP integration test suites.
    *   `internal/app/domus.go` — Startup wiring for `SetInUseChecker` and `SetPartiturExtractor`.

#### 3. `ui/app/features/cantus/` & App Registration (Implemented)

*   **Type / Scope**: React TypeScript Frontend Feature
*   **Summary of Changes**:
    *   `ui/app/features/cantus/routes.ts`, `ui/app/features/cantus/app.ts` — Route entries and `"Nyanyian"` launcher tile; registered in `ui/app/routes.ts` and `ui/app/apps.ts`.
    *   `ui/app/features/cantus/model.ts`, `ui/app/features/cantus/model.test.ts` — Domain constants (`CANTUS_SIKLUS_OPTIONS`, stages, filters) and unit tests.
    *   `ui/app/features/cantus/api/keys.ts`, `types.ts`, `errors.ts`, `queries.ts`, `actions.ts` — TanStack Query keys, OpenAPI type aliases, Indonesian error map, and hooks.
    *   `ui/app/features/cantus/components/CantusForbiddenCard.tsx`, `CantusMediaUploadButton.tsx`, `CantusSectionCards.tsx` — Feature-scoped UI components.
    *   `ui/app/features/cantus/pages/CantusDirectoryPage.tsx`, `CantusCreateWizardPage.tsx`, `CantusDetailPage.tsx` — Directory, 3-step wizard, and 5-section detail page.

### Verification Plan

*   **Compilation & Typecheck**: `go build ./...` and `bun run --cwd ui typecheck` (verified passing).
*   **Unit & Integration Tests**: `go test -race ./internal/cantus/...` and `bun test --cwd ui --pass-with-no-tests` (verified passing; covers tenant-free search, `cantus:admin` enforcement, slug reactivation, S3 key allowlist & promotion, anti-SSRF `pdfUrl` rejection, and `409 CANTUS_IN_USE`).
*   **Full Repo QC**: `mise run qc` (API + UI checks).

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
