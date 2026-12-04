# Cantus Setlist (`cantus`)

*   **Author:** Anthonius
*   **Status:** Approved
*   **Date:** 2026-12-04

--------------------------------------------------------------------------------

## Overview

Cantus Setlist consolidates Domus's parish and choir song-list management directly into the `cantus` feature (`"Nyanyian"`), replacing both the standalone `internal/daftarlagu` feature (`/daftar-lagu`) and the legacy per-Mass `liturgi_lagu` subsystem inside `internal/liturgi`. While the global hymn catalog (`cantus`) remains tenant-free across all parishes, setlists (`cantus_setlists` and `cantus_setlist_items`) are tenant-scoped (`paroki_id` required, `org_id` optional), linkable to any scheduled event via `events.setlist_id`, and readable by any logged-in member of the same parish.

This design gives parish music leaders and choir administrators a single feature to assemble, reorder, and clone song lineups, and gives parishioners and choir members an authenticated Sing View that opens hydrated lyrics and PDF/image sheet music directly inside Domus Media Viewer.

## The Problem

Domus currently splits song management across three disconnected places:

1.  **Fragmented Music Domain**: Users encounter `"Nyanyian"` (`/cantus`) for the global songbook, `"Daftar Lagu"` (`/daftar-lagu`) as a separate launcher app for reusable song lists, and legacy `liturgi_lagu` (`/api/liturgi/jadwal/:eventId/lagu`) still active inside `internal/liturgi` and `UnifiedEventDetailPage.tsx`. Every Mass schedule has two competing sources of truth for songs.
2.  **Cross-Feature Duplication & Undocumented Coupling**: `internal/daftarlagu` duplicates `DefaultSongParts`, `CantusInfo` snapshot fields, and `IsCantusInUse` logic from `internal/liturgi`, while wiring across five features (`cantus`, `org`, `tenant`, `user`, `liturgi`) without a formal design specification.
3.  **Broken Referential Integrity**: Soft-deleting a `daftar_lagu` does not check `events.daftar_lagu_id`, leaving active scheduled events with dangling setlist references.
4.  **Incomplete Choir & Parishioner Workflow**: The existing `daftarlagu` implementation only provides basic CRUD. Music leaders cannot atomically reorder songs or clone an existing setlist for a new Mass, and parishioners or choir members cannot open a Sing View that displays lyrics and PDF/image sheet music together.

Folding setlists into `internal/cantus` and deleting `internal/daftarlagu` plus `liturgi_lagu` establishes one music feature, one event-to-song-list link (`events.setlist_id`), and one MCP tool owner (sub-agent **Sesilia**, Domus's music specialist AI agent).

## Goals

*   Consolidate setlist persistence into `cantus_setlists` and `cantus_setlist_items` inside `internal/cantus`, and replace `events.daftar_lagu_id` with `events.setlist_id`.
*   Remove `internal/daftarlagu`, `ui/app/features/daftar-lagu` (automatically removing the `/daftar-lagu` route and launcher tile), and all `liturgi_lagu` code (Ent schema, HTTP endpoints, `liturgi_set_lagu` MCP tool, UI pages/tabs, and legacy fallback in `UnifiedEventDetailPage.tsx`).
*   Enforce hybrid tenancy inside `internal/cantus`: global catalog endpoints (`/api/cantus`) remain tenant-free (`cantus:admin` write), while setlist endpoints (`/api/cantus/setlists`) require `RequireAuth` + `RequireTenant` under a separate Casbin resource (`cantus:setlists`) without granting implicit write access to global `cantus:admin`.
*   Allow all authenticated members of a `paroki_id` to read parish-wide and organization-owned setlists, while enforcing strict write authorization (`tenant:paroki-admin`, `liturgi:admin`, or `MusicLeaderChecker` for parish-wide; `org:admin` of `org_id` for org-owned, matching `conventions.md` Rule `G8`).
*   Enforce referential delete protection: `409 CANTUS_SETLIST_IN_USE` when a setlist is referenced by an active upcoming/ongoing `events.setlist_id`, internal `409 CANTUS_IN_USE` when a catalog song is referenced by `cantus_setlist_items` on a non-deleted setlist, `org` delete protection via `cantus.IsOrgInUse`, and parish delete protection via `HasParokiChildren` (`409 REF_IN_USE`).
*   Deliver v1 choir workflows: atomic item reordering (`POST /api/cantus/setlists/:id/items/reorder`), destination-scope-checked setlist cloning (`POST /api/cantus/setlists/:id/clone`), and an auth-only Sing View at `/cantus/setlists/:setlistId/sing` (linked from `/cantus/setlists/:setlistId` and `/event/:eventId?tab=setlist`) that batch-hydrates live `cantus` lyrics and PDF/image sheet music into a single active Domus `<MediaViewer>`.
*   Consolidate setlist MCP tools under `internal/cantus/mcp_setlist.go` (`cantus_setlist_*`) exclusively for sub-agent **Sesilia**, cross-link this spec from [Cantus (`cantus`)](./cantus.md), and update `cantus.md` from its outdated `active` (`bool`) field to the current `status` (`"draft" | "published"`) field in `ent/schema/cantus.go`.

## Non-Goals

*   Legacy data backfill or migration scripts from `daftar_lagu` or `liturgi_lagu` (dev and staging databases are pre-release and will be dropped and recreated via `APP_AUTO_MIGRATE=true`).
*   Public unauthenticated share links or anonymous QR access (Sing View remains `RequireAuth` + `RequireTenant` in v1).
*   Audio playback inside Sing View (Sing View covers lyrics and PDF/image sheet music only).
*   PDF/print booklet export, automatic key transposition, multi-setlist per event, global cross-parish setlist templates, or personal user-scoped setlists.

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Music Leader Creates, Reorders, Clones, and Attaches a Setlist to an Event

*   **Given**: An authenticated user in an active `paroki` holds parish-wide write permission (`tenant:paroki-admin`, `liturgi:admin`, or `kor` [choir] / `organis` [organist] `bidang` [liturgical ministry division] leader via `MusicLeaderChecker`) or `org:admin` for a choir organization.
*   **When**: The user opens `/cantus/setlists`, creates a new setlist at `/cantus/setlists/new` (or clones an existing parish/org setlist at `/cantus/setlists/:setlistId/clone` into a scope they can write to), adds catalog songs (auto-filling `judul` [title], `sumber` [hymnbook source], `nomor` [hymn number], `nadaDasar` [musical key] with optional overrides) or custom free-text songs via `/cantus/setlists/:setlistId/items/new`, reorders the lineup atomically via `POST /api/cantus/setlists/:id/items/reorder`, and attaches the setlist on `/event/:eventId` (`PATCH /api/events/:id` with `setlistId`).
*   **Then**: The setlist items persist with deterministic sequential `urutan = 1..N`, the event displays the unified `"Setlist"` tab (`/event/:eventId?tab=setlist`) with the attached lineup, and non-authorized users receive `403 CANTUS_SETLIST_FORBIDDEN` on any write or unauthorized destination-scope clone attempt.

### CUJ 2: Parishioner or Choir Member Opens Sing View to Sing from Lyrics and Sheet Music

*   **Given**: Any authenticated member of the active `paroki` opens `/cantus/setlists/:setlistId/sing` directly, clicks `"Mode Nyanyi"` from `/cantus/setlists/:setlistId`, or clicks `"Mode Nyanyi"` from the `"Setlist"` tab on `/event/:eventId?tab=setlist`.
*   **When**: The user selects songs along the lineup rail (or steps through with Prev/Next controls) to switch between hydrated lyrics (`lirik` / `Mazmur` [Responsorial Psalm] `meta` containing refrain and verses) and PDF/image sheet music.
*   **Then**: `GET /api/cantus/setlists/:id` batch-hydrates live `cantus` lyrics and PDF/image `media` with 4-hour S3 presigned URLs in a single catalog query, the UI mounts at most one Domus `<MediaViewer>` at a time (bounding canvas memory to `O(1)` in setlist length to mitigate mobile WebView OOM risk), and non-catalog or soft-deleted catalog items render their snapshot fields without failing the response.

### CUJ 3: Sub-Agent Sesilia Manages Setlists via MCP Tools

*   **Given**: An authenticated user in an active `paroki` asks AI Assistant to prepare or adjust a Mass song lineup.
*   **When**: The supervisor routes the request to sub-agent **Sesilia**, which invokes `cantus_search`, `cantus_setlist_create` / `cantus_setlist_clone`, `cantus_setlist_set_item`, and `cantus_setlist_reorder` (while Event sub-agent **Mikael** and Liturgi sub-agent **Gregorius** attach `setlistId` on events).
*   **Then**: All setlist operations execute exclusively through `internal/cantus/mcp_setlist.go` using the same service-layer tenant and scope authorization checks as the HTTP API, with `daftar_lagu_*` and `liturgi_set_lagu` tools removed.

### CUJ 4: Referential Delete Protection for Active Events and Catalog Songs

*   **Given**: A setlist is attached to a non-deleted upcoming/ongoing scheduled event (`events.setlist_id`), or a global catalog song (`cantus`) is referenced by an item in a non-deleted setlist.
*   **When**: An admin attempts `DELETE /api/cantus/setlists/:id` on the attached setlist, `DELETE /api/cantus/:id` on the referenced song, deletes the owning organization, or deletes the parish.
*   **Then**: The server rejects setlist deletion with `409 CANTUS_SETLIST_IN_USE`, catalog song deletion with `409 CANTUS_IN_USE` (checked internally inside `internal/cantus`), organization deletion via `cantus.IsOrgInUse`, and parish deletion via `HasParokiChildren` (`409 REF_IN_USE`).

## Technical Plan (Architecture)

### High-Level Architecture

`internal/cantus` is a hybrid feature partitioned by route prefix and tenancy: global catalog routes (`/api/cantus/*`, no `RequireTenant`, `PermCantus`) and tenant-scoped setlist routes (`/api/cantus/setlists/*`, `RequireTenant`, `PermSetlist`) share one `*ent.Client`, one `*s3x.Client` (Domus's S3 object-storage client hot-reloaded from runtime settings), and one MCP registration surface (`RegisterMCP`).

```text
Web UI (/cantus, /cantus/setlists*, /event/:eventId)              Sub-Agent Sesilia (MCP)
  │  /api/cantus/*           (RequireAuth, NO RequireTenant)        │  cantus_* (global)
  │  /api/cantus/setlists/*  (RequireAuth + RequireTenant)          │  cantus_setlist_* (tenant)
  ▼                                                                 ▼
internal/cantus/handler/{handler.go,setlist.go}     internal/cantus/{mcp.go,mcp_setlist.go}
  └───────────────────────────────────┬───────────────────────────────────┘
                                      ▼
                internal/cantus/service/{service.go,partitur.go,setlist.go}
                  ├── repo/{repo.go,setlist.go}
                  │     ├── ent/schema/cantus.go              (global catalog, no paroki_id)
                  │     ├── ent/schema/cantus_setlist.go      (paroki_id, optional org_id)
                  │     └── ent/schema/cantus_setlist_item.go (paroki_id, setlist_id, optional cantus_id)
                  ├── s3x.Client (shared 4h presign helper across catalog & setlist)
                  ├── orgs *org.Feature (GetOrganization, IsAdmin, ListUserOrgs)
                  ├── MusicLeaderChecker -> liturgi.CanManageSetlist (wired in domus.go)
                  └── SetlistInUseChecker -> event.IsSetlistInUse (wired in domus.go)
```

### Data Model & State

Ent mixins referenced below follow `conventions.md`: `IDMixin` adds UUID primary key `id`; `AuditMixin` adds `created_at` and `updated_at`; `SoftDeleteMixin` adds nullable `deleted_at`.

#### New & Modified Schemas

1.  **`cantus_setlists` (`ent/schema/cantus_setlist.go`)** — Mixins: `IDMixin`, `AuditMixin`, `SoftDeleteMixin`.

    | Field (DB / JSON) | Type | Constraints / Default |
    | :--- | :--- | :--- |
    | `paroki_id` / `parokiId` | `uuid.UUID` | Required tenant scope |
    | `org_id` / `orgId` | `*uuid.UUID` | Optional, nillable (`NULL` = parish-wide; non-null = org-owned) |
    | `title` / `title` | `string` | `NotEmpty()` |
    | `description` / `description` | `*string` | Optional, nillable |

    *   **Edges**: `edge.To("items", CantusSetlistItem.Type).Annotations(entsql.OnDelete(entsql.Cascade))`.
    *   **Indexes**: `(paroki_id, org_id)`, `(paroki_id, created_at, id)`.

2.  **`cantus_setlist_items` (`ent/schema/cantus_setlist_item.go`)** — Mixins: `IDMixin`, `AuditMixin`.

    | Field (DB / JSON) | Type | Constraints / Default |
    | :--- | :--- | :--- |
    | `paroki_id` / `parokiId` | `uuid.UUID` | Required tenant scope |
    | `setlist_id` / `setlistId` | `uuid.UUID` | Required FK to `cantus_setlists.id` |
    | `urutan` / `urutan` | `int` | Default `0`; sequential `1..N` after reorder |
    | `bagian` / `bagian` | `string` | `NotEmpty()`, 1..64 runes (canonical liturgical part slug or custom label) |
    | `cantus_id` / `cantusId` | `*uuid.UUID` | Optional, nillable scalar ref to `cantus.id` |
    | `sumber` / `sumber` | `*string` | Optional editable snapshot (e.g., `"PS"` [Puji Syukur], `"MB"` [Madah Bakti]) |
    | `nomor` / `nomor` | `*string` | Optional editable snapshot (e.g., `"PS-542"`) |
    | `judul` / `judul` | `string` | `NotEmpty()`, editable song title snapshot |
    | `nada_dasar` / `nadaDasar` | `*string` | Optional editable musical key override (e.g., `"1=D"`) |
    | `note` / `note` | `*string` | Optional performance/choir note |

    *   **Edges**: `edge.From("setlist", CantusSetlist.Type).Ref("items").Field("setlist_id").Unique().Required()`.
    *   **Indexes**: `(setlist_id, urutan)`, `(paroki_id, setlist_id)`, `(cantus_id)`.
    *   **Canonical `DefaultSongParts` (`urutan` 1..13)**: `pembuka` (1), `kyrie` (2), `gloria` (3), `mazmur` (4), `bpi` (5), `persembahan` (6), `sanctus` (7), `pater-noster` (8), `agnus-dei` (9), `komuni` (10), `madah-syukur` (11), `penutup` (12), `lainnya` (13). `DefaultSongPartUrutan(bagian)` returns the 1-based index or `0` for custom parts. The UI reuses `ref` lookup `liturgi_song_part` for localized labels and falls back to `DefaultSongParts` for canonical ordering.

3.  **`events` (`ent/schema/event.go`)**:
    *   Rename field `daftar_lagu_id` to `setlist_id` (`field.UUID("setlist_id", uuid.UUID{}).Optional().Nillable()`).
    *   Rename index `(paroki_id, daftar_lagu_id)` to `(paroki_id, setlist_id)`.

#### Removed Schemas

*   Delete `ent/schema/daftar_lagu.go`, `ent/schema/daftar_lagu_item.go`, and `ent/schema/liturgi_lagu.go`.
*   Update `internal/ref/repo/paroki.go` (`HasParokiChildren`): remove `LiturgiLagu` query and add `CantusSetlist` (`deleted_at IS NULL`) check.

### HTTP Endpoints (`internal/cantus/handler/setlist.go`)

Mounted inside `Handler.Register` as `setlists := group.Group("/setlists", requireTenant)` **before** `group.Get("/:id", ...)` so static `/setlists` paths never collide with `/api/cantus/:id`. All endpoints require `AuthenticateMiddleware` + `RequireAuth` + `RequireTenant` (`400 TENANT_REQUIRED` if unset) and check `PermSetlist` (`cantus:setlists`), with fine-grained scope ownership enforced in `service`. All mutations follow `conventions.md` Rule `G4` (`POST`, `PATCH`, `DELETE`; no `PUT`).

| Method & Path | Permission | Status | Contract Summary |
| :--- | :--- | :--- | :--- |
| `POST /api/cantus/setlists/search` | `cantus:setlists` (`read`) | `200` | Keyset-paginated search (`q`, `filter: { orgId, parokiWideOnly, myOrgsOnly }`, query-hash-bound `cursor`, `limit 1..100`, sorted `created_at DESC, id DESC`). Rejects conflicting `parokiWideOnly: true` + `orgId != nil` with `422`. Returns lightweight `CantusSetlistResponse` summaries (`itemCount` via batched `GROUP BY`, `orgName` via batched org lookup, `canManage`; no catalog hydration). |
| `GET /api/cantus/setlists/:id` | `cantus:setlists` (`read`) | `200` | Full `CantusSetlistDetailResponse` (`orgName`, `itemCount`, `canManage`, and ordered `items` by `urutan ASC, created_at ASC`). Batch-hydrates flat optional `lirik`, `media` (4-hour presigned URLs), and `meta` on each `CantusSetlistItemResponse` via one `FindCantusByIDs` query. |
| `POST /api/cantus/setlists` | `cantus:setlists` (`write`) | `201` | Validates `orgId` (if non-null) exists, is non-deleted, and belongs to `p.ParokiID`, verifies write authz on target scope, and creates setlist. |
| `PATCH /api/cantus/setlists/:id` | `cantus:setlists` (`write`) | `200` | Updates `title` or `description` (`clearDescription: true` sets `description = NULL`). |
| `DELETE /api/cantus/setlists/:id` | `cantus:setlists` (`write`) | `204` | Soft-deletes setlist. Rejects with `409 CANTUS_SETLIST_IN_USE` if referenced by any non-deleted upcoming/ongoing scheduled event (`status == "scheduled" && end_at >= now`). |
| `POST /api/cantus/setlists/:id/clone` | `cantus:setlists` (`write`) | `201` | Clones source setlist + ordered items inside `WithTx`. Request `{ title?, description?, orgId?, clearOrgId? }`: omitted/empty `title` defaults to `source.Title + " (Salinan)"`; omitted `description` copies `source.Description` (empty string clears); omitted `orgId` with `clearOrgId != true` inherits `source.OrgID`, while `clearOrgId: true` clones to parish-wide (`org_id = NULL`). Validates destination `orgId` tenant ownership and enforces write authz on the **destination scope**. Returns unhydrated `CantusSetlistDetailResponse`. |
| `POST /api/cantus/setlists/:id/items` | `cantus:setlists` (`write`) | `201` | Verifies parent setlist has `deleted_at IS NULL` and item count `< MaxSetlistItems` (100). If `cantusId` is set, validates catalog song exists (`404 CANTUS_NOT_FOUND` if missing/deleted) and auto-fills empty `judul`/`sumber`/`nomor`/`nadaDasar`. Omitted `urutan` defaults to `DefaultSongPartUrutan(bagian)` when non-zero, else `maxUrutan + 1`. Returns unhydrated `CantusSetlistItemResponse`. |
| `PATCH /api/cantus/setlists/:id/items/:itemId` | `cantus:setlists` (`write`) | `200` | Partially updates item fields (empty string `""` clears nullable `sumber`/`nomor`/`nadaDasar`/`note` to `NULL`; `clearCantusId: true` unlinks `cantus_id`). Relinking `cantusId` validates `cantus` exists (`404 CANTUS_NOT_FOUND`) and auto-fills only empty snapshot fields. Returns unhydrated `CantusSetlistItemResponse`. |
| `DELETE /api/cantus/setlists/:id/items/:itemId` | `cantus:setlists` (`write`) | `204` | Hard-deletes item after verifying parent setlist has `deleted_at IS NULL` and belongs to `p.ParokiID`. |
| `POST /api/cantus/setlists/:id/items/reorder` | `cantus:setlists` (`write`) | `200` | Accepts `{ itemIds: uuid[] }`. Locks parent `cantus_setlists` row (`FOR UPDATE`) inside `WithTx`, validates complete duplicate-free permutation of all setlist items (`itemIds: []` is a valid no-op on a 0-item setlist; mismatch returns `422 VALIDATION_ERROR`), updates `urutan = 1..N`, and returns unhydrated reordered items. |

#### Hydrated Item DTO Contract

`CantusSetlistItemResponse` carries snapshot fields (`id`, `parokiId`, `setlistId`, `urutan`, `bagian`, `cantusId?`, `sumber?`, `nomor?`, `judul`, `nadaDasar?`, `note?`, `createdAt`, `updatedAt`) plus three flat optional hydrated fields populated **only** on `GET /api/cantus/setlists/:id`:

*   `Lirik *string` (`json:"lirik,omitempty"`) — plain-text song lyrics from `cantus.lirik`.
*   `Media []CantusMedia` (`json:"media,omitempty"`) — `{ type, title?, viewUrl?, downloadUrl?, s3Key? }` with 4-hour S3 presigned URLs.
*   `Meta map[string]any` (`json:"meta,omitempty"`) — structured metadata (e.g., Mazmur refrain/verses/psalm reference) from `cantus.meta`.

### MCP Tools (`internal/cantus/mcp_setlist.go` via `RegisterMCP`)

Setlist MCP tools are registered exclusively by `internal/cantus` and routed to sub-agent **Sesilia** via `internal/agent/service/mcp_bridge.go` (`SesiliaMCPPrefixes = []string{"cantus_"}`). WhatsApp group read-only allowlist `waGroupSesiliaTools` replaces `"daftar_lagu_list"` / `"daftar_lagu_get"` with `"cantus_setlist_search"` / `"cantus_setlist_get"`. Low-value administrative mutations (`update`/`delete`) are omitted from v1 MCP to keep Sesilia's toolset compact (13 tools total: 6 `cantus_*` + 6 `cantus_setlist_*` + `liturgi_list_misa`). `daftar_lagu_*` and `liturgi_set_lagu` are deleted.

| Tool | Authz | Input / Output |
| :--- | :--- | :--- |
| `cantus_setlist_search` | `cantus:setlists` (`read`) | `q?`, `orgId?`, `parokiWideOnly?`, `myOrgsOnly?`, `limit?` (default `20`, max `50`) -> `{ setlists: []MCPSetlistSummary }`. |
| `cantus_setlist_get` | `cantus:setlists` (`read`) | `setlistId` -> `MCPSetlistDetail` (metadata + ordered snapshot items; explicitly omits hydrated `lirik`, `media`, and `meta` to avoid LLM context bloat). |
| `cantus_setlist_create` | `cantus:setlists` (`write`) | `title`, `description?`, `orgId?` -> `MCPSetlistSummary`. |
| `cantus_setlist_clone` | `cantus:setlists` (`write`) | `setlistId`, `title?`, `description?`, `orgId?`, `clearOrgId?` -> `MCPSetlistDetail`. |
| `cantus_setlist_set_item` | `cantus:setlists` (`write`) | `setlistId`, `action: "set" \| "remove"`, `itemId?` (required when `"remove"`; omitted on `"set"` creates, present on `"set"` updates), `bagian?`, `cantusId?`, `clearCantusId?`, `judul?`, `sumber?`, `nomor?`, `nadaDasar?`, `note?`, `urutan?` -> `{ item?, removed? }`. |
| `cantus_setlist_reorder` | `cantus:setlists` (`write`) | `setlistId`, `itemIds: []string` -> `{ items: []MCPSetlistItem }`. |

Event (`internal/event/mcp.go`) and Liturgi (`internal/liturgi/mcp.go`) MCP tools expose optional `setlistId` / `clearSetlistId` (and `setlistTitle` on read) so sub-agents **Mikael** and **Gregorius** can attach or detach setlists on events.

### Go Facade & Wiring (`internal/cantus/cantus.go`, `internal/app/domus.go`)

*   **No Circular Imports**: Deleting `liturgi_lagu` eliminates `internal/liturgi`'s import of `internal/cantus` (`liturgi.WithCantus` removed). In `internal/app/domus.go`, `cantus.New(db, enforcer, users, orgFeature)` takes `*org.Feature` directly (nil-safe in catalog-only unit tests), matching `event.New` and `liturgi.New`.
*   **Local Tenant Middleware**: Because `user.Feature` does not expose a Fiber `RequireTenant` middleware, `internal/cantus/cantus.go` defines a local `requireTenantMiddleware()` calling `user.RequireTenant(c.Context())` (migrated from `internal/daftarlagu/daftarlagu.go`).
*   **Facade Exports & Dead Code Removal**:
    *   Export `PermSetlist = authz.Permission("cantus", "setlists")`, `SetlistSummary`, `SetMusicLeaderChecker`, `SetSetlistInUseChecker`, `GetSetlistSummary`, and `IsOrgInUse`.
    *   Delete dead cross-feature methods `cantus.GetCantus` and `cantus.SetInUseChecker` (zero callers remain after removing `daftarlagu` and `liturgi_lagu`); catalog delete guard (`409 CANTUS_IN_USE`) queries `cantus_setlist_items` internally via `repo.IsCantusInUse`.
*   **`events.setlist_id` Cross-Feature Contract (`internal/event/`)**:
    *   `event.CreateEvent` and `event.UpdateEvent` validate any non-nil `setlistId` via `cantus.GetSetlistSummary(ctx, parokiID, setlistID)` (verifying existence, `deleted_at IS NULL`, and `paroki_id` match).
    *   `PATCH /api/events/:id` supports `clearSetlistId: true` to detach a setlist before deletion.
    *   Field-scoped authorization in `event.UpdateEvent`: when a request mutates **only** `setlistId` / `clearSetlistId` on a parish-wide Mass (`org_id == NULL && jenis == "misa"`), `MusicLeaderChecker` (`liturgi.CanManageSetlist`, wired via `eventFeature.SetMusicLeaderChecker`) is permitted alongside `tenant:paroki-admin` and `liturgi:admin`.
    *   Graceful TOCTOU fallback: if a concurrent delete/attach leaves an event referencing a soft-deleted setlist, `GetSetlistSummary` returns not found and `event` omits `setlistTitle` without failing `GET /api/events/:id`; UI renders a "Setlist tidak ditemukan" fallback with a detach action for managers.

### Frontend Architecture & Sing View (`ui/app/features/cantus/`)

*   **Routing (`ui/app/features/cantus/routes.ts`)**: Register static setlist routes **before** `/cantus/:cantusId` so React Router never matches `"setlists"` as a `:cantusId`:
    *   `/cantus/setlists` (`CantusSetlistListPage.tsx`)
    *   `/cantus/setlists/new` (`CantusSetlistFormPage.tsx`)
    *   `/cantus/setlists/:setlistId` (`CantusSetlistDetailPage.tsx` — management/overview page with reorder controls, item links, Danger Zone delete, `"Salin Setlist"` link to `/clone`, and `"Mode Nyanyi"` link to `/sing`)
    *   `/cantus/setlists/:setlistId/edit` (`CantusSetlistFormPage.tsx`)
    *   `/cantus/setlists/:setlistId/clone` (`CantusSetlistClonePage.tsx` — dedicated full-page destination-scope clone form per Domus Inductive UI standard)
    *   `/cantus/setlists/:setlistId/items/new` and `/cantus/setlists/:setlistId/items/:itemId/edit` (`CantusSetlistItemFormPage.tsx` — dedicated full-page IUI item form with catalog picker defaulting to `status: "published"`)
    *   `/cantus/setlists/:setlistId/sing` (`CantusSetlistSingPage.tsx` — authenticated Sing View)
    *   Deleting `ui/app/features/daftar-lagu/` automatically deregisters `/daftar-lagu` routes and the `"Daftar Lagu"` launcher tile because `ui/app/routes.ts` and `ui/app/apps.ts` auto-discover features via `import.meta.glob`.
*   **Unified `"Nyanyian"` Sub-Navigation**: Add top-level tabs (`Katalog` | `Setlist`) on `/cantus` and `/cantus/setlists`. When `me?.activeParokiId` is unset, skip setlist queries and display a parish-selection prompt on `/cantus/setlists`.
*   **Event Detail Extension**: Move and rename `DaftarLaguEventSection` into `ui/app/features/cantus/components/CantusSetlistEventSection.tsx` exporting `useCantusSetlistEventExtension`. Replace `EventDetailTab` values `"daftar-lagu"` and `"lagu"` with `"setlist"` (`/event/:eventId?tab=setlist`), remove legacy `liturgi_lagu` tab filtering in `UnifiedEventDetailPage.tsx`, and expose a direct `"Mode Nyanyi"` link to `/cantus/setlists/:setlistId/sing`.
*   **Sing View (`CantusSetlistSingPage.tsx`)**:
    *   **Single Active `<MediaViewer>` Invariant**: Displays an ordered lineup rail (part badge + title + key + note) and an active-song panel with Lyrics/Mazmur view and a `Partitur (PDF/Gambar)` panel backed by Domus's shared `<MediaViewer>` (`ui/app/shared/ui/media-viewer/MediaViewer.tsx`). Strictly **one** `<MediaViewer>` mounts at any time; switching songs unmounts the previous viewer so `pdfDocument.destroy()` runs, bounding canvas memory to `O(1)` in setlist length to mitigate mobile WebView OOM risk.
    *   **Media Filtering**: Filters hydrated `item.media` to `type === "pdf" || type === "image"` only (audio/video omitted per Non-Goals).
    *   **Expired URL Recovery**: Add an optional `onRetry?: () => void` prop to `<MediaViewer>` so clicking Retry on an expired presigned URL (`403`) invalidates and refetches `GET /api/cantus/setlists/:id` for fresh URLs without requiring a page reload.
    *   **Keyboard Safety**: Prev/Next song switching uses explicit on-screen buttons, never binding `ArrowLeft`/`ArrowRight` (reserved by `MediaViewer.tsx` for PDF page turns).

### Behavior, Invariants & Error Matrix

1.  **Authorization Matrix**:
    *   **Coarse Casbin Gate (`PermSetlist`, `DomainGlobal`)**: `user:user` (every authenticated user) and `tenant:paroki-admin` receive `read` and `write` on `PermSetlist` so route middleware admits authenticated parish members while deferring ownership enforcement to the service layer. `cantus:admin` receives **no** policy on `PermSetlist` and no implicit parish write privileges in the service layer (a global `cantus:admin` without parish/liturgy/org roles is rejected with `403 CANTUS_SETLIST_FORBIDDEN` on any setlist write).
    *   **Tenant Ownership Validation**: Before any authorization check on create or clone with `orgId != nil`, `service` calls `orgs.GetOrganization(ctx, *orgID)` and rejects with `422 VALIDATION_ERROR` if missing, soft-deleted, or `org.ParokiID != p.ParokiID`.
    *   **Service-Layer Write & `canManage` Rules**:
        *   Parish-wide (`org_id == NULL`): `tenant:paroki-admin` OR `liturgi:admin` OR `MusicLeaderChecker(ctx, p)` (`liturgi.CanManageSetlist`, which covers active `kor`/`organis` bidang leaders including `org:admin` of a `kor`/`organis` bidang's linked organization per `liturgi.md:179`; per-Mass `assigned organis`/`assigned kor` write access from `liturgi_lagu` is intentionally removed because setlists are decoupled from single events).
        *   Org-owned (`org_id != NULL`): active `org:admin` of `org_id` via `orgs.IsAdmin(ctx, orgID, p.UserID)` only — **no** `tenant:paroki-admin` bypass (matching `conventions.md` Rule `G8` and `event.md:154`; parish admins can read any org setlist and clone it into parish-wide scope).
    *   **Clone**: Verifies source exists in `p.ParokiID` (readable by any parish member), validates destination `orgId` tenant ownership, and verifies write permission on the destination scope.
2.  **Hydration & Presign Unification**:
    *   `GET /api/cantus/setlists/:id` runs 3 bounded data-hydration queries (setlist row, ordered items, and one `FindCantusByIDs` query for distinct non-null `cantus_id`s), plus bounded org/permission lookups for `orgName` and `canManage`.
    *   Catalog entries in `"draft"` status are hydrated only for `cantus:admin` callers; for other callers, or when a linked `cantus` row is missing/soft-deleted or S3 is unconfigured, `lirik`, `media`, and `meta` are omitted (`nil`) without failing the response.
    *   Both global catalog detail and setlist hydration share one `resolveMediaURLs(media, s3Client)` helper using a unified `4 * time.Hour` presign TTL.

#### Error Matrix

| HTTP | Domain Code | Sentinel / Condition |
| :--- | :--- | :--- |
| `400` | `BAD_REQUEST` | Invalid UUID or invalid JSON payload. |
| `400` | `TENANT_REQUIRED` | Missing active `paroki_id` on `/api/cantus/setlists/*`. |
| `400` | `INVALID_CURSOR` | Malformed cursor or cursor query-hash mismatch on search. |
| `403` | `CANTUS_SETLIST_FORBIDDEN` | `ErrSetlistForbidden` — caller lacks write permission on target parish/org scope (including clone destination). |
| `404` | `CANTUS_SETLIST_NOT_FOUND` | `ErrSetlistNotFound` — setlist missing, soft-deleted, or belongs to another `paroki_id`. |
| `404` | `CANTUS_SETLIST_ITEM_NOT_FOUND` | `ErrSetlistItemNotFound` — item missing or does not belong to the setlist. |
| `404` | `CANTUS_NOT_FOUND` | `ErrCantusNotFound` — linked `cantusId` missing or soft-deleted. |
| `409` | `CANTUS_SETLIST_IN_USE` | `ErrSetlistInUse` — setlist is referenced by a non-deleted upcoming/ongoing scheduled event. |
| `409` | `CANTUS_IN_USE` | `ErrCantusInUse` — catalog song is referenced by `cantus_setlist_items` on a non-deleted setlist. |
| `422` | `VALIDATION_ERROR` | Empty `title`/`bagian`/`judul`, invalid/cross-tenant `orgId`, conflicting search filters, `MaxSetlistItems` exceeded, or invalid `itemIds` permutation on reorder. |

## Alternatives Considered

### Alternative A: Keep `internal/daftarlagu` as a Standalone Feature

*   **Pros**: Keeps `internal/cantus` strictly global with zero tenant middleware or `org` dependencies.
*   **Cons**: Splits the music domain across three features (`cantus`, `daftarlagu`, `liturgi_lagu`), forces two separate music launcher tiles (`"Nyanyian"` vs. `"Daftar Lagu"`), duplicates `DefaultSongParts` and `cantus` snapshot logic, and requires cross-feature adapters for `GetCantus` and `IsCantusInUse`.
*   **Reason for Rejection**: Unifying catalog and setlist under `internal/cantus` eliminates cross-feature adapters and consolidates all music workflows into a single user-facing feature (`"Nyanyian"`) and one MCP owner (**Sesilia**).

### Alternative B: Keep `liturgi_lagu` as a Read-Only Legacy Fallback

*   **Pros**: Preserves historical Mass records if an environment already holds `liturgi_lagu` rows.
*   **Cons**: Permanently maintains a second song-list schema, handler, MCP tool (`liturgi_set_lagu`), and conditional legacy tab in `UnifiedEventDetailPage.tsx`, plus keeps the `internal/liturgi` -> `internal/cantus` import alive.
*   **Reason for Rejection**: Domus is pre-release and dev/staging databases will be dropped and recreated, so removing `liturgi_lagu` eliminates maintaining two song-list models and breaks the `liturgi` -> `cantus` dependency.

### Alternative C: Private-Only Visibility for Organization-Owned Setlists

*   **Pros**: Restricts draft choir rehearsals or group-specific setlists strictly to organization members.
*   **Cons**: Blocks other choirs, organists, and liturgy coordinators in the same parish from inspecting or cloning existing Mass setlists, reducing reuse across the parish.
*   **Reason for Rejection**: Parish-wide read access with `org:admin`-restricted writes (plus destination-scope write checks on clone) maximizes reuse while protecting edits under `conventions.md` Rule `G8`.

### Alternative D: Allow `tenant:paroki-admin` Write Bypass on Org-Owned Setlists

*   **Pros**: Lets parish admins fix or delete an organization's setlist if its `org:admin` is unavailable.
*   **Cons**: Violates `conventions.md` Rule `G8` (`tenant:paroki-admin` is not parish God-mode) and diverges from `event.md`'s org-owned ownership model.
*   **Reason for Rejection**: Keeping org-owned writes restricted to `org:admin` preserves `G8` consistency; parish admins can still read and clone any org setlist into parish-wide scope.

### Alternative E: Strict `cantus_id`-Only Items (No Custom Songs or Editable Snapshots)

*   **Pros**: Guarantees every setlist entry is normalized against `cantus` with zero snapshot fields to maintain.
*   **Cons**: Prevents choirs from scheduling local/unregistered hymns during practice or overriding `nada_dasar` and `judul` for a specific choir arrangement without mutating the global catalog.
*   **Reason for Rejection**: Hybrid items (`cantus_id` optional + editable snapshot + live hydration of `lirik`/`media`/`meta`) support both catalog sheet music and custom choir adjustments.

### Alternative F: Public Unauthenticated Shareable Links in v1

*   **Pros**: Parishioners could scan a QR code or open a WhatsApp link during Mass without signing in.
*   **Cons**: Introduces unauthenticated share-token generation, revocation, abuse/rate-limit controls, and anonymous S3 presigned URL exposure on tenant-scoped data.
*   **Reason for Rejection**: v1 stays `RequireAuth` + `RequireTenant` so logged-in parishioners can open `/cantus/setlists/:setlistId/sing` or `/event/:eventId?tab=setlist` directly without expanding the unauthenticated security surface.

### Alternative G: Include Audio Playback in Sing View

*   **Pros**: Choir members could listen to rehearsal audio tracks alongside lyrics and sheet music.
*   **Cons**: Expands Sing View UI complexity and mobile WebView media-session handling beyond the core rehearsal/Mass use case of reading lyrics and PDF/image scores.
*   **Reason for Rejection**: v1 Sing View covers lyrics and PDF/image sheet music via Domus `<MediaViewer>` only.

## Risks & Limits

*   **Cross-Feature TOCTOU on Setlist Delete (`G7`)**: Because `SetlistInUseChecker` queries `events` outside `cantus`'s transaction, a concurrent event attach and setlist soft-delete can leave an event referencing a soft-deleted `setlist_id`. *Mitigation*: `event.GetEvent` degrades gracefully when `GetSetlistSummary` returns not found, and `CantusSetlistEventSection` displays a non-crashing fallback with a detach button for managers.
*   **Historical Event Reference Degradation**: Scoping `IsSetlistInUse` to upcoming/ongoing scheduled events (`status == "scheduled" && end_at >= now`) prevents past Masses from permanently locking per-Mass setlist clones, at the cost of allowing a historical Mass to point to a soft-deleted setlist. *Mitigation*: Past event views use the same graceful fallback above without returning `500`.
*   **Soft-Deleted Parent Retention of `cantus_setlist_items`**: Because `cantus_setlists` uses `SoftDeleteMixin` while `cantus_setlist_items` uses hard delete, SQL `ON DELETE CASCADE` does not fire on soft-delete. *Mitigation*: Every item mutation verifies parent `deleted_at IS NULL`, and `repo.IsCantusInUse` filters `HasSetlistWith(DeletedAtIsNil())`.
*   **Setlist Size Ceiling**: Unbounded item counts would degrade `FindCantusByIDs`, transactional clones, and reorder payloads. *Mitigation*: Enforce `MaxSetlistItems = 100` on item creation (`422 VALIDATION_ERROR`).
*   **Long-Lived Sing View Presigned URL Expiry**: A tablet kept awake >4 hours without window-focus transitions will encounter `403` from S3 on expired URLs. *Mitigation*: 4-hour presign TTL combined with `MediaViewer`'s `onRetry` hook triggering a setlist refetch on error.
*   **Sesilia MCP Toolset Size (13 Tools)**: Exceeds `agent.md`'s ~2–8 tool guideline (`6 cantus_* + 6 cantus_setlist_* + 1 liturgi_list_misa`). *Mitigation*: Omit `update`/`delete` setlist MCP tools in v1, keep `cantus_setlist_get` free of `lirik`/`media`/`meta` payloads, and separate global catalog vs. parish setlist tool descriptions in `internal/agent/prompts/sesilia.md`.
*   **Additive-Only `APP_AUTO_MIGRATE=true` Cutover**: Ent's `Schema.Create` adds tables/columns but does not drop legacy `daftar_lagu`, `daftar_lagu_items`, `liturgi_lagu`, or `events.daftar_lagu_id`. *Mitigation*: Drop and recreate dev/staging databases before deploying this cutover.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: Strict tenant isolation (`paroki_id` filter on every setlist query and mutation), cross-tenant `orgId` ownership verification prior to authorization, least-privilege separation between `cantus:admin` (global catalog) and `cantus:setlists` (parish/org setlists), and destination-scope authorization on clone.
*   **Performance & Latency**: Single-query batch catalog hydration via `FindCantusByIDs`; batched `GROUP BY` item counts and org lookups on `Search`; `O(1)` canvas memory in setlist length via single-mounted `<MediaViewer>` in Sing View; unified 4-hour S3 presign TTL.
*   **Rollout & Rollback**: Pre-release cutover—dev and staging databases are dropped and recreated via `APP_AUTO_MIGRATE=true` with no backward-compatibility shim for `daftar_lagu` or `liturgi_lagu`.

--------------------------------------------------------------------------------

## Additional Resources

*   [Cantus (`cantus`)](./cantus.md)
*   [Media Viewer (`media_viewer`)](./media_viewer.md)
*   [Event (`event`)](./event.md)
*   [Liturgi (`liturgi`)](./liturgi.md)
*   [AI Agent (`agent`)](./agent.md)
*   [Global Conventions (`conventions`)](./conventions.md)

## Future Improvements

*   **Public Read-Only Share Links**: Optional revocable share token for unauthenticated parishioners during Mass once public-link rate limiting and token lifecycle rules are specified.
*   **Liturgical Metadata & Filtering**: Optional liturgical season (`masa`) or occasion tags on `cantus_setlists` to filter reusable seasonal templates across years.
*   **Print/PDF Booklet Export**: Server- or client-generated printable song booklet compiled from hydrated setlist lyrics.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Work is partitioned into three buildable phases so the repository compiles and passes tests at every checkpoint.

### Phase 1: Ent Schema & Full Go Backend Cutover

#### 1.1 Ent Schemas

1.  **`ent/schema/cantus_setlist.go` (Create)**
    *   **Type / Scope**: Ent Go Schema
    *   **Proposed Changes**: Define `CantusSetlist` (`cantus_setlists`) with `IDMixin`, `AuditMixin`, `SoftDeleteMixin`, fields (`paroki_id`, optional `org_id`, `title`, optional `description`), `items` cascade edge to `CantusSetlistItem`, and indexes `(paroki_id, org_id)` and `(paroki_id, created_at, id)`.
2.  **`ent/schema/cantus_setlist_item.go` (Create)**
    *   **Type / Scope**: Ent Go Schema
    *   **Proposed Changes**: Define `CantusSetlistItem` (`cantus_setlist_items`) with `IDMixin`, `AuditMixin`, fields (`paroki_id`, `setlist_id`, `urutan`, `bagian`, optional `cantus_id`, optional `sumber`, optional `nomor`, `judul`, optional `nada_dasar`, optional `note`), `setlist` back-edge, and indexes `(setlist_id, urutan)`, `(paroki_id, setlist_id)`, `(cantus_id)`.
3.  **`ent/schema/event.go` (Modify)**
    *   **Type / Scope**: Ent Go Schema
    *   **Proposed Changes**: Rename field `daftar_lagu_id` to `setlist_id` and index `(paroki_id, daftar_lagu_id)` to `(paroki_id, setlist_id)`.
4.  **`ent/schema/daftar_lagu.go`, `ent/schema/daftar_lagu_item.go`, `ent/schema/liturgi_lagu.go` (Delete)**
    *   **Type / Scope**: Ent Go Schemas
    *   **Proposed Changes**: Delete all three files (do NOT run `mise run migrate:diff` or touch `migrations/*.sql`).

#### 1.2 Cantus Backend Feature (`internal/cantus/`)

5.  **`internal/cantus/domain/setlist_dto.go` (Create)**
    *   **Type / Scope**: Go Domain DTOs & Constants
    *   **Proposed Changes**: Define `PermSetlist = authz.Permission("cantus", "setlists")`, `MaxSetlistItems = 100`, `DefaultSongParts` (13 slugs), `DefaultSongPartUrutan`, `CantusSetlistResponse`, `CantusSetlistDetailResponse`, `CantusSetlistItemResponse` (with flat optional `Lirik *string`, `Media []CantusMedia`, `Meta map[string]any`), `SearchCantusSetlistRequest`, `CreateCantusSetlistRequest`, `UpdateCantusSetlistRequest`, `CloneCantusSetlistRequest` (`title`, `description`, `orgId`, `clearOrgId`), `CreateCantusSetlistItemRequest`, `UpdateCantusSetlistItemRequest`, and `ReorderCantusSetlistItemsRequest`.
6.  **`internal/cantus/domain/errors.go` (Modify)**
    *   **Type / Scope**: Go Domain Sentinel Errors
    *   **Proposed Changes**: Add `ErrSetlistForbidden` (`403 CANTUS_SETLIST_FORBIDDEN`), `ErrSetlistNotFound` (`404 CANTUS_SETLIST_NOT_FOUND`), `ErrSetlistItemNotFound` (`404 CANTUS_SETLIST_ITEM_NOT_FOUND`), and `ErrSetlistInUse` (`409 CANTUS_SETLIST_IN_USE`).
7.  **`internal/cantus/repo/setlist.go` & `internal/cantus/repo/repo.go` (Create / Modify)**
    *   **Type / Scope**: Go Ent Repository
    *   **Proposed Changes**: Implement `cantus_setlists` & `cantus_setlist_items` CRUD, cursor search (`created_at DESC, id DESC`), batched `CountItemsBySetlistIDs`, transactional `CloneSetlist` and `ReorderItems` (with `FOR UPDATE` lock on parent setlist), `IsCantusInUse` (filtering `HasSetlistWith(DeletedAtIsNil())`), `IsOrgInUse`, and batch `FindCantusByIDs` in `repo.go` to batch-hydrate items in a single query.
8.  **`internal/cantus/service/setlist.go` & `internal/cantus/service/service.go` (Create / Modify)**
    *   **Type / Scope**: Go Business Logic
    *   **Proposed Changes**:
        *   Implement setlist CRUD, destination-scope-checked `Clone` (with `source.Title + " (Salinan)"`, `description` copy, and `orgId`/`clearOrgId` defaults), and complete-permutation transactional `ReorderItems` (`MaxSetlistItems = 100`).
        *   Validate `orgId` via `orgs.GetOrganization` (`deleted_at IS NULL`, `org.ParokiID == p.ParokiID`) before authz checks; enforce parish-wide (`tenant:paroki-admin` / `liturgi:admin` / `MusicLeaderChecker`) and org-owned (`orgs.IsAdmin` only, no `tenant:paroki-admin` bypass) authz.
        *   Unify S3 media presigning into one shared `resolveMediaURLs(media, s3Client)` helper with `4 * time.Hour` TTL; on `GetSetlist`, omit `lirik`/`media`/`meta` (`nil`) when a linked `cantus` is missing/deleted, draft (for non-`cantus:admin`), or S3 is nil.
        *   Check `SetlistInUseChecker` on setlist `Delete`, and check internal `repo.IsCantusInUse` in `service.go` `Delete` (removing external `inUseChecker` field).
9.  **`internal/cantus/handler/setlist.go` & `internal/cantus/handler/handler.go` (Create / Modify)**
    *   **Type / Scope**: Go Fiber v3 HTTP Handlers + Swag v2 Annotations
    *   **Proposed Changes**: Mount `/setlists` sub-group with `requireTenant`, `requireSetlistRead`, and `requireSetlistWrite` **before** `/:id` in `handler.go`. Implement Swag-annotated handlers for all 10 setlist endpoints (`POST` for `/items/reorder`) in `setlist.go`, reusing existing `decodeStrictJSON`, `decodeEmptyOrStrictJSON`, `actorIDFromCtx`, and `httpx.EncodeCursor`/`DecodeCursor`.
10. **`internal/cantus/mcp_setlist.go` & `internal/cantus/mcp.go` (Create / Modify)**
    *   **Type / Scope**: Go MCP Tools
    *   **Proposed Changes**: Register the 6 `cantus_setlist_*` MCP tools (`search`, `get`, `create`, `clone`, `set_item`, `reorder`) inside `RegisterMCP`, omitting hydrated `lirik`/`media`/`meta` in `cantus_setlist_get` and bounding `search` `limit` (default `20`, max `50`).
11. **`internal/cantus/cantus.go` (Modify)**
    *   **Type / Scope**: Go Feature Facade
    *   **Proposed Changes**: Update signature to `New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature, orgs *org.Feature) *Feature` (nil-safe `orgs`); add local `requireTenantMiddleware()`; export `PermSetlist`, `SetlistSummary`, `SetMusicLeaderChecker`, `SetSetlistInUseChecker`, `GetSetlistSummary`, `IsOrgInUse`; delete unused `GetCantus` and `SetInUseChecker`; register `PermSetlist` policies for `user:user` and `tenant:paroki-admin` (excluding `cantus:admin`) in `RegisterPermissions`.
12. **`internal/cantus/setlist_test.go`, `internal/cantus/cantus_test.go`, `internal/cantus/mcp_test.go` (Create / Modify)**
    *   **Type / Scope**: Go Integration Tests (`testutil.ApiTestSuite`)
    *   **Proposed Changes**: Update `cantus_test.go` and `mcp_test.go` for removed `SetInUseChecker` and new `cantus.New` signature. Add `setlist_test.go` covering route precedence (`/setlists` vs `/:id`), cross-tenant `orgId` rejection, `G8` org-owned authz + `cantus:admin` denial, clone destination-scope authz + defaults, `POST /items/reorder` permutation validation, batch hydration + nil omission on missing/draft/nil-S3, `409 CANTUS_SETLIST_IN_USE`, internal `409 CANTUS_IN_USE`, and `cantus_setlist_*` MCP tools.

#### 1.3 Cross-Feature Cleanup, Wiring & Contract Regen

13. **`internal/daftarlagu/` (Delete directory)**
    *   **Type / Scope**: Go Feature Removal
    *   **Proposed Changes**: Delete `internal/daftarlagu/` (`daftarlagu.go`, `mcp.go`, `daftarlagu_test.go`, `domain/`, `repo/`, `service/`, `handler/`).
14. **`internal/liturgi/` Cleanup (Modify / Delete)**
    *   **Type / Scope**: Go Feature Cleanup
    *   **Proposed Changes**:
        *   Relocate `CanManageDaftarLagu` (renamed to `CanManageSetlist`) and `ListActivePetugasRecipients` from `internal/liturgi/service/lagu.go` into `internal/liturgi/service/petugas.go` before deleting `internal/liturgi/service/lagu.go`, `internal/liturgi/handler/lagu.go`, and `internal/liturgi/repo/lagu.go`.
        *   Update `internal/liturgi/liturgi.go`, `internal/liturgi/domain/dto.go`, `internal/liturgi/domain/errors.go`, `internal/liturgi/handler/handler.go`, `internal/liturgi/service/service.go`, `internal/liturgi/repo/repo.go`, `internal/liturgi/liturgi_test.go`, and `internal/liturgi/mcp_test.go` to remove `WithCantus`, `cantusReaderAdapter`, `IsCantusInUse`, `PermLagu`, `Lagu` DTOs/routes, and `cantusFeature.SetInUseChecker` calls.
        *   Update `internal/liturgi/mcp.go` to remove `liturgi_set_lagu` and expose optional `setlistId` / `clearSetlistId` on `liturgi_create_misa` / `liturgi_update_misa`.
15. **`internal/ref/repo/paroki.go` (Modify)**
    *   **Type / Scope**: Parish Delete Guard (`HasParokiChildren`)
    *   **Proposed Changes**: Remove `ent/liturgilagu` import and `LiturgiLagu` query; add `CantusSetlist` (`deleted_at IS NULL`) check.
16. **`internal/event/event.go`, `internal/event/domain/dto.go`, `internal/event/repo/event.go`, `internal/event/service/service.go`, `internal/event/service/event.go`, `internal/event/mcp.go`, `internal/event/event_test.go`, `internal/event/mcp_test.go` (Modify)**
    *   **Type / Scope**: Go Feature Consumer
    *   **Proposed Changes**: Rename `daftarLaguId`/`daftarLaguTitle`/`clearDaftarLaguId` to `setlistId`/`setlistTitle`/`clearSetlistId` (HTTP DTOs and `internal/event/mcp.go`); rename `SetDaftarLaguReader` to `SetSetlistReader`; add `SetMusicLeaderChecker` for field-scoped `setlistId`-only updates on parish Masses; expose `IsSetlistInUse(ctx, setlistID)` checking non-deleted `status == "scheduled" && end_at >= now` events; degrade gracefully if `GetSetlistSummary` returns not found.
17. **`internal/agent/service/mcp_bridge.go`, `internal/agent/service/mcp_bridge_test.go`, `internal/agent/service/chat.go`, `internal/agent/prompts/gabriel.md`, `internal/agent/prompts/gregorius.md`, `internal/agent/prompts/sesilia.md`, `internal/agent/prompts/mikael.md` (Modify)**
    *   **Type / Scope**: AI Agent Tool Routing, Prompts & Page Context
    *   **Proposed Changes**: Replace `"daftar_lagu_"` with `"cantus_setlist_"` and update `waGroupSesiliaTools` (`"cantus_setlist_search"`, `"cantus_setlist_get"`) and drop `liturgi_set_lagu` from `GregoriusExcluded` / `SesiliaSharedTools` in `mcp_bridge.go` (+ `mcp_bridge_test.go`). Update all four embedded prompt files in `internal/agent/prompts/` to remove `liturgi_set_lagu` and reference `cantus_setlist_*` / `setlistId`. Extend `resolvePageContextEntity` in `internal/agent/service/chat.go` to resolve `/cantus/setlists/:setlistId` (and `/sing`).
18. **`internal/app/domus.go` & `mise.toml` (Modify)**
    *   **Type / Scope**: App Composition Root & Build Config
    *   **Proposed Changes**: Remove `daftarlagu` and `liturgi.WithCantus` from `domus.go`; construct `cantusFeature := cantus.New(db, enforcer, userFeature, orgFeature)`; wire `cantusFeature.SetMusicLeaderChecker(liturgiFeature.CanManageSetlist)`, `cantusFeature.SetSetlistInUseChecker(eventFeature.IsSetlistInUse)`, `eventFeature.SetSetlistReader(...)`, `eventFeature.SetMusicLeaderChecker(liturgiFeature.CanManageSetlist)`, and `orgFeature.RegisterInUseChecker(cantusFeature.IsOrgInUse)`; remove `internal/daftarlagu` from swag paths in `mise.toml`.

*   **Phase 1 Checkpoint**: Run `mise run ent && mise run api` (commit regenerated files and verify a repeat run produces zero git diff), then `go test -race ./internal/cantus/... ./internal/event/... ./internal/liturgi/... ./internal/ref/... ./internal/agent/... ./internal/app/...` and `mise run qc:api`.

---

### Phase 2: Frontend Feature Consolidation & Sing View (`ui/app/`)

19. **`ui/app/features/daftar-lagu/` (Delete directory)**
    *   **Type / Scope**: UI Feature Removal
    *   **Proposed Changes**: Delete `ui/app/features/daftar-lagu/`. (`ui/app/routes.ts` and `ui/app/apps.ts` auto-discover features via `import.meta.glob`, so deleting this directory removes `/daftar-lagu` and its launcher tile automatically.)
20. **`ui/app/shared/ui/media-viewer/MediaViewer.tsx` (Modify)**
    *   **Type / Scope**: Shared UI Primitive
    *   **Proposed Changes**: Add optional `onRetry?: () => void` prop invoked when the user triggers Retry on a load error.
21. **`ui/app/features/cantus/` Exact File Updates (Create / Modify)**
    *   **Type / Scope**: React Router v8 UI Feature
    *   **Proposed Changes**:
        *   `ui/app/features/cantus/routes.ts` (Modify): Register `/cantus/setlists`, `/cantus/setlists/new`, `/cantus/setlists/:setlistId`, `/cantus/setlists/:setlistId/edit`, `/cantus/setlists/:setlistId/clone`, `/cantus/setlists/:setlistId/items/new`, `/cantus/setlists/:setlistId/items/:itemId/edit`, and `/cantus/setlists/:setlistId/sing` before `/cantus/:cantusId`.
        *   `ui/app/features/cantus/model.ts` & `ui/app/features/cantus/model.test.ts` (Modify): Move `DEFAULT_SONG_PARTS`, `resolveSongPartOptions`, `songPartLabel`, `defaultSongPartUrutan`, and `mergeCantusIntoLaguForm` into `model.ts`; add Sing View `filterSingViewMedia` (`pdf`/`image` only) helper and unit tests in `model.test.ts`.
        *   `ui/app/features/cantus/api/keys.ts`, `types.ts`, `errors.ts`, `queries.ts`, `actions.ts` (Modify): Add setlist query keys, OpenAPI schema aliases, error codes (`CANTUS_SETLIST_*`), queries, and mutations (`useCreateCantusSetlist`, `useUpdateCantusSetlist`, `useDeleteCantusSetlist`, `useCloneCantusSetlist`, `useCreateCantusSetlistItem`, `useUpdateCantusSetlistItem`, `useDeleteCantusSetlistItem`, `useReorderCantusSetlistItems`, `useUpdateEventSetlist`).
        *   `ui/app/features/cantus/pages/CantusDirectoryPage.tsx` (Modify): Add `Katalog` | `Setlist` sub-navigation tabs.
        *   `ui/app/features/cantus/pages/CantusSetlistListPage.tsx` (Create): Parish/org filterable setlist list with `Katalog` | `Setlist` tabs and parish-selection prompt when `activeParokiId` is unset.
        *   `ui/app/features/cantus/pages/CantusSetlistFormPage.tsx` (Create): Create/edit setlist form (`/new`, `/:setlistId/edit`).
        *   `ui/app/features/cantus/pages/CantusSetlistClonePage.tsx` (Create): Dedicated full-page destination-scope clone form (`/:setlistId/clone`).
        *   `ui/app/features/cantus/pages/CantusSetlistItemFormPage.tsx` (Create): Dedicated full-page add/edit item form (`/:setlistId/items/new`, `/:setlistId/items/:itemId/edit`) with catalog picker defaulting to `status: "published"`.
        *   `ui/app/features/cantus/pages/CantusSetlistDetailPage.tsx` (Create): Overview/management page with reorder controls, item edit/remove actions, `"Salin Setlist"` link, `"Mode Nyanyi"` link, and Danger Zone delete.
        *   `ui/app/features/cantus/pages/CantusSetlistSingPage.tsx` (Create): Lineup rail + active-song Lyrics/Mazmur panel + single mounted `<MediaViewer>` filtered to `pdf`/`image` with `onRetry` refetch and explicit Prev/Next buttons.
        *   `ui/app/features/cantus/components/CantusSetlistEventSection.tsx` (Create): Event `"Setlist"` tab extension shared across all event types with `"Mode Nyanyi"` link and graceful fallback when referenced setlist is missing.
22. **`ui/app/features/liturgi/`, `ui/app/features/event/`, `ui/app/shell/UnifiedEventDetailPage.tsx`, `ui/app/shared/i18n/locales/id.ts` (Modify / Delete)**
    *   **Type / Scope**: Cross-Feature UI Cleanup
    *   **Proposed Changes**:
        *   Delete `ui/app/features/liturgi/pages/LiturgiLaguFormPage.tsx` and `ui/app/features/liturgi/components/LiturgiLaguTab.tsx`.
        *   Update `ui/app/features/liturgi/routes.ts`, `ui/app/features/liturgi/components/LiturgiEventSections.tsx`, `ui/app/features/liturgi/pages/LiturgiDetailRedirectPage.tsx` (redirect `?tab=lagu` -> `?tab=setlist`), `ui/app/features/liturgi/api/{actions,queries,types,keys}.ts`, `ui/app/features/liturgi/model.ts`, and `ui/app/features/liturgi/model.test.ts` to remove all `liturgi_lagu` routes, hooks, and types.
        *   Update `ui/app/features/event/model.ts` & `ui/app/features/event/model.test.ts` (`EventDetailTab`: replace `"daftar-lagu"` and `"lagu"` with `"setlist"`; add unit test assertions), `ui/app/features/event/api/keys.ts` & `ui/app/features/event/api/queries.ts` (replace `useEventDaftarLaguList` `/daftar-lagu/search` with `/cantus/setlists/search`), `ui/app/features/event/api/types.ts`, `ui/app/features/event/pages/EventCreatePage.tsx`, and `ui/app/features/event/pages/EventDetailPage.tsx` (`setlistId`/`setlistTitle`).
        *   Update `ui/app/shell/UnifiedEventDetailPage.tsx` to wire `useCantusSetlistEventExtension` and drop the legacy `liturgi_lagu` tab filter; update `ui/app/shared/i18n/locales/id.ts`.

*   **Phase 2 Checkpoint**: Run `bun test --cwd ui` and `mise run qc:ui` (biome, typecheck, build).

---

### Phase 3: E2E Suite, Design Docs & Final Verification

23. **`e2e/features/liturgi/liturgi.feature`, `e2e/pages/liturgi/liturgi.page.ts`, `e2e/steps/liturgi/liturgi.steps.ts`, `e2e/pages/event/event-detail.page.ts` (Modify)**
    *   **Type / Scope**: Playwright E2E Suite
    *   **Proposed Changes**: Update E2E page objects, steps, and scenarios from `/daftar-lagu` and `liturgi_lagu` to `/cantus/setlists`, `/event/:eventId?tab=setlist`, and `/cantus/setlists/:setlistId/sing`.
24. **`docs/designs/cantus.md`, `docs/designs/liturgi.md`, `docs/designs/event.md`, `docs/designs/SITEMAP.md` (Modify)**
    *   **Type / Scope**: EGM Design Specifications
    *   **Proposed Changes**: Cross-link `cantus_setlist.md` from `cantus.md` (and reconcile `cantus.md` from `active: bool` to `status: "draft" | "published"`); remove `liturgi_lagu` references from `liturgi.md`; update `daftar_lagu_id` -> `setlist_id` in `event.md`; update the `SITEMAP.md` Mermaid Module Dependency Map (remove `cantus --> liturgi`; add `tenant --> cantus` and `org --> cantus`).

*   **Phase 3 Verification**:
    *   Run `mise run qc` (full API + UI quality checks).
    *   Manual / E2E smoke check: verify `/cantus` renders the hymn catalog without an active parish, `/cantus/setlists` shows the parish-selection prompt when `activeParokiId` is unset, `/cantus/setlists/:setlistId/sing` renders PDF/image sheet music with a single mounted `<MediaViewer>`, and `DELETE /api/cantus/setlists/:id` returns `409 CANTUS_SETLIST_IN_USE` when attached to an upcoming scheduled event.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
