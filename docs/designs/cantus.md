# Cantus (`cantus`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Cantus (`cantus`) feature provides a global cross-parish Catholic hymn and psalm repertoire catalog (`Cantus`, table `cantus`) unifying official hymnals (*Puji Syukur*, *Madah Bakti*, *Kidung Adi*), Responsorial Psalms (*Mazmur Tanggapan*) with Gospel Acclamations (*Bait Pengantar Injil* / BPI), and non-liturgical (*profan*) songs without `paroki_id` isolation. It integrates with Mass song list planning (`liturgi_lagu`) in [Liturgi (`liturgi`)](./liturgi.md) and sub-agent **Sesilia** in [AI Agent (`agent`)](./agent.md).

## The Problem

Parishes across Indonesia share the same national Catholic hymnals and liturgical psalms, yet each parish choir and organist typically re-enters song titles, numbers, keys, lyrics, and PDF sheet music independently. Without a shared global catalog, duplicate entries proliferate, Mass song planning requires manual typing, and importing PDF partitur sheets is slow.

To solve this, Domus provides a single global `cantus` directory readable by all authenticated users without parish tenant isolation, managed centrally by `cantus:admin` curators with S3 media uploads, AI Vision PDF partitur extraction (`PartiturExtractor`), and cross-feature deletion protection against active Mass song lists (`liturgi_lagu`).

## Goals

*   Maintain a global single-table catalog (`cantus`) with active-unique `slug`, `jenis` classification (`lagu` | `mazmur` | `profan`), multi-label `tag`, `kredit`, `media` (S3 uploads and URLs), and structured JSONB `meta` (including Mazmur + BPI structure).
*   Allow global read access for all authenticated users (`user:user`) without `RequireTenant`, while restricting write, upload, and extraction operations to global role `cantus:admin` (centrally managed via `users.cantus_admin` at `/users`).
*   Enforce soft-delete reactivation on matching `slug` and block deletion with `409 CANTUS_IN_USE` via the `SetInUseChecker` hook when referenced by `liturgi_lagu`.
*   Support S3 media upload (`POST /api/cantus/media/upload`) and hot-reloaded `storage.s3.*` runtime settings, plus 6 MCP tools (`cantus_search`, `cantus_get`, `cantus_extract_pdf`, `cantus_create`, `cantus_update`, `cantus_delete`) including AI Vision PDF score extraction.

## Non-Goals

*   Per-parish isolated song catalogs (`paroki_id`).
*   Per-Mass song lineups (managed in `liturgi_lagu` under `liturgi`).
*   Interactive browser sheet-music editor or renderer (MusicXML / MIDI).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Parishioner or Organist Searches the Global Repertoire

*   **Given**: An authenticated `user:user` (with or without an active `paroki`) navigates to `/cantus` or invokes `POST /api/cantus/search` and `GET /api/cantus/:id`.
*   **When**: The user searches across `judul`, `nomor`, `lirik`, and `kredit` with filters (`slug`, `jenis`, `sumber`, `kategori`, `tag`, `nadaDasar`, `active`) and paginates with a cursor.
*   **Then**: The server returns matching active entries with query-hash-bound keyset pagination (`cantusCursor`), and detail responses include `canManage` reflecting whether the caller holds `cantus:admin`.

### CUJ 2: Cantus Admin Creates, Uploads Media, and Manages Entries

*   **Given**: A user granted global role `cantus:admin` via `users.cantus_admin` at `/users` navigates to `/cantus/new` or `/cantus/:cantusId`.
*   **When**: The admin uploads sheet music/audio via `POST /api/cantus/media/upload`, submits the 3-step create wizard (`POST /api/cantus`), edits sections (`PATCH /api/cantus/:id`), or attempts to delete an entry (`DELETE /api/cantus/:id`).
*   **Then**: S3 uploads succeed when `storage.s3.*` is configured (or fail with `422 CANTUS_STORAGE_UNCONFIGURED`), soft-deleted slugs are reactivated on re-creation, non-`cantus:admin` callers receive `403 CANTUS_FORBIDDEN`, and deletion of an entry referenced by `liturgi_lagu` is blocked with `409 CANTUS_IN_USE`.

### CUJ 3: Sub-Agent Sesilia Extracts PDF Partitur and Registers Songs

*   **Given**: An authenticated `cantus:admin` uploads a PDF partitur via AI Agent chat or provides a `pdfUrl` / `base64Data`, and `SetPartiturExtractor` is wired to `agent.ExtractCantusPartitur`.
*   **When**: Sub-agent **Sesilia** calls `cantus_extract_pdf` followed by `cantus_create` or `cantus_update` with `sourceS3Key` and `mediaTitle`.
*   **Then**: `cantus_extract_pdf` validates the `%PDF-` header, `20 MiB` size limit, and anti-SSRF rules before returning `PartiturExtractOutput` (`songs`, `pageCount`, `warnings`, `sourceS3Key`), and `cantus_create`/`cantus_update` verifies caller `user_id` ownership on `agent/<paroki_id>/<user_id>/...`, promotes the PDF to `cantus/<yyyy>/<mm>/<uuid>-<sanitized_filename>`, and appends it to `cantus.media[]`.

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
               ├── InUseChecker callback -> liturgi.IsCantusInUse (wired in serve.go)
               └── PartiturExtractor interface -> agent.ExtractCantusPartitur (wired in serve.go)
```

### Data Model & State

#### `cantus` (`ent/schema/cantus.go`)

Mixins: `IDMixin`, `AuditMixin`, `SoftDeleteMixin` (Global Primary Entity G1/G2 — no `paroki_id`).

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
| `kredit` / `kredit` | `JSON map[string]string` | Optional (`lagu`, `syair`, `aransemen`) |
| `media` / `media` | `JSON []CantusMediaItem` | Optional (`{ type: "image"\|"pdf"\|"audio"\|"video", title?, viewUrl?, downloadUrl?, s3Key? }`) |
| `meta` / `meta` | `JSON map[string]any` | Optional (for `mazmur`: `perayaan`, `siklus_tahun` `A\|B\|C`, `masa`, `ref_alkitab`, `ulangan`, `bait`, `bpi`; for `lagu`/`profan`: `birama`, `tempo`, `not_awal`) |
| `active` / `active` | `bool` | Default `true` |

*   **Indexes:**
    *   Partial unique `cantus_slug_active_unique`: `(slug) WHERE deleted_at IS NULL`
    *   `(sumber, nomor)`
    *   `(jenis, sumber, active)`
    *   `(judul)`
*   **State transitions:**
    *   `active = true` <-> `active = false` via `PATCH /api/cantus/:id` (business deactivation to keep historical `liturgi_lagu` references intact).
    *   Soft-delete (`deleted_at = NOW()`) via `DELETE /api/cantus/:id`; automatically reactivated if `POST /api/cantus` (or `cantus_create`) submits a previously soft-deleted `slug`.

### HTTP Endpoints (`internal/cantus/handler/handler.go`)

All endpoints under `/api/cantus` pass through `AuthenticateMiddleware` + `RequireAuth` (**without** `RequireTenant`).

| Method & Path | Permission | Status | Contract Summary |
| --- | --- | --- | --- |
| `POST /api/cantus/search` | `cantus:cantus` (`read`) | `200` | Searches across `judul`, `nomor`, `lirik`, `kredit` with `filter` (`slug`, `jenis`, `sumber`, `kategori`, `tag`, `nadaDasar`, `active`), query-hash-bound keyset cursor (`cantusCursor`), `limit` `1..100`. |
| `POST /api/cantus/media/upload` | `cantus:cantus` (`write`) | `201` | Uploads media (`multipart/form-data`: `file` max `20 MiB`, optional `title`) to S3; returns `UploadCantusMediaResponse` (`type`, `title?`, `s3Key`, `viewUrl`, `downloadUrl`, `mimeType`, `sizeBytes`). |
| `GET /api/cantus/:id` | `cantus:cantus` (`read`) | `200` | Full `CantusResponse` details including `canManage` flag. |
| `POST /api/cantus` | `cantus:cantus` (`write`) | `201` | Creates a new entry or reactivates a soft-deleted `slug` (`CreateCantusRequest`, supports `sourceS3Key` & `mediaTitle`). |
| `PATCH /api/cantus/:id` | `cantus:cantus` (`write`) | `200` | Partially updates fields / toggles `active` (`UpdateCantusRequest`, supports `sourceS3Key` & `mediaTitle`). |
| `DELETE /api/cantus/:id` | `cantus:cantus` (`write`) | `204` | Soft-deletes entry (rejected with `409 CANTUS_IN_USE` if still referenced by `liturgi_lagu`). |

### MCP Tools (`internal/cantus/mcp.go` via `RegisterMCP`)

| Tool | Authz | Input / Output |
| --- | --- | --- |
| `cantus_search` | `cantus:cantus` (`read`) | Input: `MCPSearchInput` (`query`, `slug`, `jenis`, `sumber`, `kategori`, `tag`, `nadaDasar`, `active`, `limit`). Output: `{ cantus: []MCPCantusItem }`. |
| `cantus_get` | `cantus:cantus` (`read`) | Input: `cantusId` or `slug`. Output: `MCPCantusItem`. |
| `cantus_extract_pdf` | `cantus:cantus` (`write`) | Input: `ExtractPartiturPDFRequest` (exactly one of `s3Key`, `pdfUrl`, `base64Data`; optional `filename`, `hints`). Output `domain.PartiturExtractOutput`: `{ songs: []ExtractedCantusDraft, pageCount?, warnings?, sourceS3Key? }`. |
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
*   `/cantus/new` (`CantusCreateWizardPage.tsx`) — 3-step Inductive UI wizard (Identity & Classification -> Lyrics / Mazmur & BPI -> Credits & Media) for `cantus:admin` only.
*   `/cantus/:cantusId` (`CantusDetailPage.tsx`) — 5 read-first & edit-per-section cards + `InductiveDangerZone` (`ConfirmDialog`).

### Behavior, Invariants & Side Effects

1.  **Casbin Role & Least-Privilege (`G8`):**
    *   `RegisterPermissions` registers global role `cantus:admin` (`"Admin Nyanyian"`, `RoleScopeGlobal`).
    *   Policies on domain `"*"`: `user:user` -> `cantus:cantus` `read`; `cantus:admin` -> `cantus:cantus` `read` & `write`.
    *   `user:super-admin` does not implicitly hold write access to `/api/cantus`; granting/revoking `cantus:admin` is centrally managed via `users.cantus_admin` (`PATCH /api/users/:id` at `/users`, synced write-through to Casbin).
2.  **Slug Uniqueness & Reactivation:**
    *   `slug` is validated as lowercase (`^[a-z0-9][a-z0-9_-]{1,63}$`). Collisions against active rows (`deleted_at IS NULL`) return `409 CANTUS_CODE_CONFLICT`.
    *   If a submitted `slug` matches a soft-deleted row, `Create` reactivates that row with the new payload.
3.  **In-Use Delete Guard (`G2`):**
    *   `DELETE /api/cantus/:id` and `cantus_delete` invoke the `SetInUseChecker` callback (wired to `liturgi.IsCantusInUse` in `cmd/domus/serve.go`) and reject soft-deletion with `409 CANTUS_IN_USE` if `cantus_id` is still referenced by `liturgi_lagu` on an active Mass schedule.
4.  **S3 Media Upload & PDF Promotion:**
    *   `POST /api/cantus/media/upload` and `sourceS3Key` promotion require an active `*s3x.Client`; if unconfigured, they return `422 CANTUS_STORAGE_UNCONFIGURED`.
    *   `media[*].viewUrl` / `downloadUrl` URLs must use the `http://` or `https://` scheme.
    *   When `sourceS3Key` in `cantus_create` / `cantus_update` points to prefix `agent/<paroki_id>/<user_id>/...`, the backend verifies caller `user_id` ownership before copying the object to permanent prefix `cantus/<yyyy>/<mm>/<uuid>-<sanitized_filename>` and appending it to `cantus.media[]` (`type: "pdf"`).
5.  **Partitur PDF Extraction (`cantus_extract_pdf`):**
    *   Accepts exactly one source (`s3Key`, `pdfUrl`, or `base64Data`), enforces `20 MiB` max size (`MaxCantusMediaBytes`), validates the `%PDF-` magic header, and applies anti-SSRF protection on `pdfUrl` (blocking loopback/private/link-local IPs).
    *   Delegates to `PartiturExtractor.ExtractCantusPartitur` (`agent.ExtractCantusPartitur` wired via `SetPartiturExtractor` in `cmd/domus/serve.go`).

### Errors & Edge Cases

| HTTP | Domain Code | Sentinel / Condition |
| --- | --- | --- |
| `400` | `BAD_REQUEST` | Invalid path UUID, invalid JSON body, or unknown fields. |
| `400` | `INVALID_CURSOR` | Invalid pagination cursor or filter hash mismatch against the active query. |
| `400` | `CANTUS_PARTITUR_EXTRACT_FAILED` | `ErrPartiturExtractFailed` — partitur extractor is not wired or PDF extraction failed. |
| `403` | `CANTUS_FORBIDDEN` | `ErrCantusForbidden` — caller does not hold `cantus:admin` on a write endpoint/tool. |
| `404` | `CANTUS_NOT_FOUND` | `ErrCantusNotFound` — entry not found or already soft-deleted. |
| `409` | `CANTUS_CODE_CONFLICT` | `ErrCantusCodeConflict` — `slug` conflicts with an active entry (`deleted_at IS NULL`). |
| `409` | `CANTUS_IN_USE` | `ErrCantusInUse` — entry is still referenced by `liturgi_lagu.cantus_id` on an active Mass schedule. |
| `422` | `CANTUS_STORAGE_UNCONFIGURED` | `ErrCantusStorageUnconfigured` — S3 storage is not configured in System Settings. |
| `422` | `VALIDATION_ERROR` | Invalid `slug`, empty `judul`, out-of-enum `jenis`/media type, non-`http(s)://` URL, file `> 20 MiB`, non-`%PDF-` header, `cantus_extract_pdf` not supplying exactly one source, or `pdfUrl` SSRF rejection. |

### Dependencies

*   Platform: `internal/platform/{authx,authz,errx,httpx,s3x,setting}`.
*   Features: `internal/user` (auth middleware, `RoleUser`, `users.cantus_admin` management), `internal/liturgi` (`GetCantus` consumer and `IsCantusInUse` provider via `SetInUseChecker`), `internal/agent` (`PartiturExtractor` provider via `SetPartiturExtractor` and sub-agent **Sesilia**).

## Alternatives Considered

### Alternative A: Per-Parish Isolated Song Catalogs (`paroki_id`)

*   **Pros**: Parishes could maintain fully separate catalogs with independent numbering.
*   **Cons**: Duplicates national Catholic hymnals (*Puji Syukur*, *Madah Bakti*, *Kidung Adi*) across every parish tenant and prevents shared curation.
*   **Reason for Rejection**: Rejected by author: `cantus` intentionally omits `paroki_id` so shared/national Catholic repertoire is maintained once globally.

### Alternative B: Direct Imports Between `internal/cantus`, `internal/liturgi`, and `internal/agent`

*   **Pros**: Direct function calls without callback/interface registration.
*   **Cons**: Creates circular Go package dependencies (`liturgi` imports `cantus`, `agent` imports `cantus`).
*   **Reason for Rejection**: Rejected by author: `internal/cantus` injects cross-feature dependencies via `SetInUseChecker` and `SetPartiturExtractor(PartiturExtractor)` in `cmd/domus/serve.go`.

### Alternative C: Inline `cantus:admin` Role Management Under `/cantus`

*   **Pros**: Admin assignment located adjacent to the catalog UI.
*   **Cons**: Fragments global role administration away from the central user directory.
*   **Reason for Rejection**: Rejected by author: `cantus:admin` is centrally managed in `/users` (`"Pengguna Global"`) via `users.cantus_admin` synced write-through to Casbin per `G8`.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Strict least-privilege separation: `user:super-admin` does not implicitly hold write access to `/api/cantus`; only explicit `cantus:admin` holders can mutate entries or upload media.
    *   `cantus_extract_pdf` blocks SSRF by rejecting loopback, private, and link-local IP addresses on `pdfUrl`, enforces `20 MiB` max payload size, and checks the `%PDF-` magic header.
    *   `sourceS3Key` promotion verifies caller `user_id` ownership before copying files out of `agent/<paroki_id>/<user_id>/...`.
*   **Performance & Latency**:
    *   `POST /api/cantus/search` uses query-hash-bound keyset pagination (8-byte SHA-256 hash of `(q, filter)` embedded in `cantusCursor`) backed by composite indexes `(sumber, nomor)`, `(jenis, sumber, active)`, and `(judul)`.
*   **Rollout & Rollback**:
    *   S3 client configuration hot-reloads via `storage.s3.*` runtime settings; unconfigured S3 degrades cleanly to `422 CANTUS_STORAGE_UNCONFIGURED` without affecting catalog reads or non-media CRUD.

--------------------------------------------------------------------------------

### Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Liturgi (`liturgi`)](./liturgi.md)
*   [User (`user`)](./user.md)
*   [AI Agent (`agent`)](./agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/cantus.go` (Implemented)

*   **Type / Scope**: Ent Go Schema
*   **Proposed Changes**: Define global `Cantus` table (no `paroki_id`) with `IDMixin`, `AuditMixin`, `SoftDeleteMixin`, partial unique `cantus_slug_active_unique` index (`WHERE deleted_at IS NULL`), and JSONB fields (`tag`, `kredit`, `media`, `meta`).

#### 2. `internal/cantus/{cantus.go,mcp.go}` (Implemented)

*   **Type / Scope**: Go Feature Facade & MCP Registration
*   **Proposed Changes**: Export `RoleAdmin`, `PermCantus`, `storage.s3.*` setting keys, `GetCantus`, `SetInUseChecker`, `SetPartiturExtractor`, and register the 6 MCP tools (`cantus_search`, `cantus_get`, `cantus_extract_pdf`, `cantus_create`, `cantus_update`, `cantus_delete`).

#### 3. `internal/cantus/{domain,handler,repo,service}/` (Implemented)

*   **Type / Scope**: Go Backend Feature Layers
*   **Proposed Changes**: Implement DTOs and sentinel errors (`domain/`), HTTP handlers (`handler.go`), query-hash-bound keyset search and slug reactivation (`repo.go`), S3 upload/promotion, and anti-SSRF PDF extraction orchestration (`service.go`, `partitur.go`).

#### 4. `ui/app/features/cantus/{routes.ts,model.ts,api/,components/,pages/}` (Implemented)

*   **Type / Scope**: React TypeScript Frontend Feature
*   **Proposed Changes**: Implement `/cantus` (`CantusDirectoryPage.tsx`), 3-step `/cantus/new` wizard (`CantusCreateWizardPage.tsx`), and 5-section `/cantus/:cantusId` detail page (`CantusDetailPage.tsx`) with `InductiveDangerZone` (`ConfirmDialog`).

### Verification Plan

*   **Compilation/Build**: `go build ./...` and `cd ui && pnpm run typecheck`
*   **Unit Tests**: `go test ./internal/cantus/...` and `cd ui && pnpm test -- features/cantus`
*   **E2E/Integration**: Verify global search without `RequireTenant`, `cantus:admin` enforcement (`403 CANTUS_FORBIDDEN`), slug reactivation, S3 upload/promotion, anti-SSRF PDF extraction via `cantus_extract_pdf`, and `409 CANTUS_IN_USE` deletion guard against `liturgi_lagu`.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
