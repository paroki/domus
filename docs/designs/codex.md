# Codex: Organization Knowledge Base (LLM Wiki)

*   **Author:** Anthonius
*   **Status:** Proposed
*   **Date:** 2026-12-04

--------------------------------------------------------------------------------

## Overview

`codex` is a private, organization-owned knowledge base inside Domus modeled on Karpathy's "LLM Wiki" pattern (an AI-maintained Markdown knowledge base compiled from raw source documents). Each parish organization (`org`) owns a structured set of Obsidian-compatible Markdown pages stored in PostgreSQL, backed by immutable raw source documents (PDFs, images, text files, and notes captured through Gabriel, Domus's AI chat assistant).

An AI agent maintains each organization's wiki asynchronously on demand through two MVP operations: **ingest** (synthesizing new raw sources into existing or new topic pages) and **query** (answering member questions through Gabriel with citations back to wiki pages), paired with deterministic structural **lint** (detecting broken links and orphan pages). All active members of an organization can browse and search its wiki; authorized board members (`pengurus`, holding `org:admin` or an active `org_jabatan` board position) can edit pages and ingest new sources; parish administrators (`tenant:paroki-admin`) have no direct read access to organization content. An on-demand `.zip` export streams a standard Obsidian vault directly from PostgreSQL.

## The Problem

Parish organizations (`org`) such as OMK, WKRI, Seksi Liturgi, and Panitia Hari Raya rotate leadership every `org_periode` (typically every 2–3 years). Today, institutional knowledge lives in personal WhatsApp chats, private Google Drives, scattered PDFs of activity reports (LPJ), and the memory of outgoing `pengurus`. When a board term ends:

1.  **Knowledge disappears on handover**: Incoming `pengurus` do not know standard operating procedures (SOPs), reliable vendor contacts, budget benchmarks, or lessons learned from prior events, forcing each new term to reinvent recurring parish activities.
2.  **Manual wikis fail volunteer maintenance**: Volunteers rarely have time to organize folder hierarchies, update cross-references, or keep Markdown formatting consistent. Traditional wikis go stale within months.
3.  **Unstructured document dumps are not reusable**: Uploading raw LPJs or meeting minutes into cloud folders still requires every new member to open and read dozens of files to answer a single operational question.
4.  **Privacy boundaries matter inside a parish**: Organizations discuss internal coordination, budgets, and post-mortem critiques that should stay inside the organization rather than being readable by parish-wide admins or unrelated organizations.

`codex` solves this by making knowledge capture a side effect of normal work (uploading documents or telling Gabriel to record a note) while an AI agent asynchronously compiles and links the organization's wiki on each ingest trigger across `org_periode` transitions.

## Goals

*   **Survive leadership turnover**: Persist organization-owned Markdown pages (`paroki_id` + `org_id` scoped) independently of `org_periode` and individual user departures, with referential guards preventing accidental deletion of organizations or parishes that own codex content.
*   **Low-friction knowledge capture**: Support manual raw source uploads (binary PDF/image up to `20 MiB` via S3; plain-text `.md`/`.txt`/`.csv` up to `1 MiB` stored in PostgreSQL when S3 is unavailable) and Gabriel chat ingestion ("catat ini ke codex") that asynchronously compile into structured topic pages.
*   **Obsidian-compatible portability**: Support an Obsidian-flavored Markdown subset (`[[Page]]`, `[[Page|Alias]]`, `#tag`, callouts) with automatic backlinks, generated `index.md` catalog, chronological activity log, and on-demand `.zip` vault export streamed from PostgreSQL.
*   **Hybrid search and grounded answers**: Support keyword and semantic search (`ParadeDB` BM25 + `pgvector` `halfvec(768)` RRF with BM25-only fallback) in both the `/codex/:orgId` UI and Gabriel chat, with citations to wiki pages.
*   **Strict organization privacy and role-scoped writes**: Allow all active `org_members` to read and search; restrict page edits and source ingestion to active `org_members` who hold `org:admin` or an active `org_jabatan` (board position) in the current open `org_periode`; block `tenant:paroki-admin` (`403`) from all codex content while preserving orphan recovery via `org:admin` appointment in `internal/org`.
*   **Safe AI-human co-editing**: Allow the agent to update human-edited pages while treating human edits as authoritative directives, enforcing optimistic concurrency (`version` -> `409`), keeping up to 40 revisions per page (`MaxRevisionsPerPage = 40`) in PostgreSQL tagged with `job_id` for diff and guarded rollback, and applying prompt-injection boundaries plus engineering loop circuit breakers.
*   **Degraded S3 operation**: Keep PostgreSQL wiki browsing, editing, search, plain-text uploads, and `.zip` export operational even when self-hosted S3 is unconfigured (`400` on binary upload) or temporarily unreachable (`503` on binary upload/download).

## Non-Goals

*   **Realtime collaborative editing**: No CRDT or operational transform (OT) multi-cursor editing; concurrent edits use optimistic locking (`version` mismatch -> `409`).
*   **Full Obsidian desktop feature parity**: No graph view, Canvas, Dataview, Marp, community plugins, Web Clipper, `![[embed]]` transclusions, `^block` references, inline page images, or live two-way Obsidian sync.
*   **Per-page ACLs or sub-org visibility tiers in MVP**: All active `org_members` can read all pages in their organization (UI displays an inline member-visibility banner on upload; path-prefix `pengurus/*` partitioning is deferred).
*   **Billing quotas or per-org monthly token budgets**: No per-organization usage metering or quota billing (fixed engineering circuit breakers per ingest job still apply for process stability).
*   **Automated external sources and LLM contradiction lint in MVP**: Automatic WhatsApp group (`whatsapp_org_group`) ingestion, automated Domus entity sync, and LLM contradiction lint are deferred to Future Improvements.
*   **S3 revision cold archival and scheduled vault snapshots**: Text revisions are bounded directly in PostgreSQL (`MaxRevisionsPerPage = 40` rows per page, hard-pruned on write); no S3 archival pipeline or periodic snapshot scheduler.
*   **Cross-organization wikilinks and auto-fixing lint**: Wikilinks resolve strictly within one `org_id`; deterministic lint reports broken links and orphan pages for human review without mutating pages.

## Open Questions

*   **None.** All operational constants are pinned in Technical Plan below.

## Critical User Journeys (CUJs)

### CUJ 1: Incoming Pengurus Onboarding on a New Periode

*   **Given**: Organization `OMK St. Petrus` has transitioned to a new `org_periode` (`status = 'open'`, `is_current = true`). The outgoing board previously compiled SOPs, vendor contacts, and past Easter event LPJs into `codex`. A newly appointed member opens Domus.
*   **When**: The member navigates from `OrgDetailPage` to `/codex/:orgId`, views the generated `index.md` catalog, searches for `"vendor konsumsi paskah"`, and opens a linked topic page via `[[Vendor Konsumsi]]`.
*   **Then**: The member sees the synthesized page with clickable `[[wikilink]]` navigation and incoming backlinks, without needing access to old WhatsApp groups or personal cloud drives. Because the member is an active `org_members` record, read and search succeed; if they hold no `org:admin` role and no active `org_jabatan`, edit/ingest controls are hidden and write APIs return `403`.

### CUJ 2: Authorized Pengurus Uploads a Raw Source for AI Ingest

*   **Given**: An active `org_members` user holds an active `org_jabatan` in the current open `org_periode` (or `org:admin`). Self-hosted S3 is configured and reachable, and `agent.model.codex` (or fallback `agent.model.gabriel`) is configured.
*   **When**: The user opens `/codex/:orgId/sources/new`, sees the inline member-wide visibility banner, uploads `LPJ-Paskah-2026.pdf` (`<= 20 MiB`), and submits.
*   **Then**: Domus computes SHA-256 before writing to S3, stores the immutable PDF in S3, records a `codex_sources` row, enqueues a `codex_jobs` lease row, and returns immediately with a job ID. The background worker extracts text via `internal/agent` multimodal Vision, runs an org-locked Eino (Domus's Go LLM orchestration framework) ingest loop with circuit breakers, creates or updates relevant topic pages (tagging every revision with `job_id`), sets `embedding = NULL` for async backfill, and marks the job `completed`. If S3 is unconfigured, binary upload fails with `400`; if S3 is temporarily unreachable, binary upload fails with `503` while wiki browsing, editing, plain-text uploads, and `.zip` export remain operational.

### CUJ 3: Capturing and Querying Knowledge via Gabriel Chat

*   **Given**: An authorized `pengurus` is chatting with Gabriel in a direct or web (non-WhatsApp-group) channel.
*   **When**: The user tells Gabriel, `"Catat ke codex OMK: sewa sound system Pak Budi naik jadi 1,5 juta mulai April 2026"`, and later another active org member asks Gabriel, `"Berapa tarif sound system terakhir untuk acara OMK?"`.
*   **Then**: Gabriel delegates to Rafael (Domus's org/admin specialist agent), which invokes `codex_ingest_note` after verifying caller tenant and `CanWriteCodex`, creating a `chat_note` raw source and queuing an ingest job. On the later query, Rafael invokes `codex_search` / `codex_read_page` (receiving content wrapped in `<untrusted_codex_content>` delimiters) and answers with the updated rate citing the wiki page.

### CUJ 4: Manual Edit, Optimistic Conflict, and Guarded Job Rollback

*   **Given**: An authorized `pengurus` opens a topic page in the lazy-loaded CodeMirror 6 editor at `/codex/:orgId/pages/:pageId/edit`.
*   **When**:
    1.  The user edits the page and saves with the current `version`.
    2.  A second editor submits a `PATCH` carrying a stale `version`.
    3.  A `pengurus` triggers job rollback on `/codex/:orgId/jobs` for a recent ingest `job_id` whose touched pages have not been modified since the job completed (and whose pre-job revisions remain within the 40-revision cap).
*   **Then**:
    1.  Domus increments `version`, marks `last_editor_kind = 'human'`, appends a revision with `is_directive = true`, prunes revisions beyond `40`, and sets `embedding = NULL` for background re-embedding.
    2.  Domus rejects the stale `PATCH` with HTTP `409 Conflict` (`CODEX_VERSION_CONFLICT`) so neither edit is silently overwritten.
    3.  Domus atomically restores all pages touched by `job_id` to their pre-job content as new revisions (and recomputes `codex_page_links`). If any touched page has intervening edits after the job, rollback rejects with `409 CODEX_ROLLBACK_CONFLICT` listing diverged pages so human edits are never silently overwritten; if pre-job revisions were pruned beyond 40 rows, rollback returns `409 CODEX_REVISION_PRUNED`.

### CUJ 5: On-Demand Obsidian Vault Export

*   **Given**: An active `org_members` user wants an offline copy or wants to browse the org's wiki in Obsidian Desktop.
*   **When**: The user triggers `.zip` export from `/codex/:orgId`.
*   **Then**: Domus streams a `.zip` archive directly from PostgreSQL (`archive/zip`) containing all active Markdown pages at their validated virtual `path` locations with synthesized YAML frontmatter, generated `index.md`, and generated `log.md` (capped at the latest 500 activity entries), without requiring S3 access or writing temporary archives to disk.

### CUJ 6: Privacy Enforcement and Orphan Organization Recovery

*   **Given**: A `tenant:paroki-admin` user is not a member of `OMK St. Petrus`. Later, all `org:admin` and `pengurus` members leave the organization.
*   **When**:
    1.  The `tenant:paroki-admin` attempts to call any `/api/codex/:orgId/...` endpoint for `OMK St. Petrus`.
    2.  To recover the abandoned organization, the `tenant:paroki-admin` uses existing `internal/org` governance to appoint a new `org:admin`.
*   **Then**: Direct codex access returns HTTP `403 Forbidden`. Appointing a new `org:admin` succeeds in `internal/org` (recorded by `org_members` audit columns and `internal/org` structured logs) and restores codex management to the newly appointed `org:admin`.

## Technical Plan (Architecture)

`codex` is implemented as a standalone Go feature (`internal/codex`) and UI feature (`ui/app/features/codex`) following Domus modular monolith boundaries (`AGENTS.md` §2). All cross-feature dependencies are wired strictly through root feature facades in `internal/app/domus.go`.

### Operational Constants (Single Source of Truth)

*   `MaxRevisionsPerPage = 40` (hard-pruned per page inside the write transaction)
*   `MaxBinarySourceBytes = 20 << 20` (`20 MiB` for PDF/image uploads via S3)
*   `MaxTextSourceBytes = 1 << 20` (`1 MiB` for `.md`/`.txt`/`.csv` uploads)
*   `MaxExtractRunes = 40000` (truncation cap on `extracted_text` injected into ingest prompt)
*   `EmbedMaxBodyRunes = 6000` (body rune cap for embedding input)
*   `MaxConcurrentJobs = 2` (bounded in-process worker semaphore)
*   `LeaseTTL = 2 * time.Minute` (renewed every `45s` while a job executes)
*   `JobTimeout = 8 * time.Minute` (hard context deadline per ingest job)
*   `MaxIterations = 40` (maximum Eino tool-loop turns per ingest job)
*   `MaxPagesTouchedPerJob = 15` (write blast-radius cap per ingest job)
*   `MaxConsecutiveConflicts = 3` (abort job after 3 consecutive `409` conflicts)
*   `ExportLogLimit = 500` (maximum activity entries serialized into exported `log.md`)

### 1. System Topology & Data Flow

```text
+-------------------------------------------------------------------------+
| React Router v8 SPA (/codex/:orgId/*, lazy CodeMirror 6 on /edit)       |
+-------------------+---------------------------------+-------------------+
                    | HTTP/JSON + multipart           | Gabriel Chat (SSE)
                    v                                 v
+---------------------------------------+   +-----------------------------+
| Fiber v3 /api/codex/:orgId/*          |   | internal/agent (Gabriel ->  |
| AuthN + RequireTenant + Org Guards    |   | Rafael MCP: codex_* tools)  |
+-------------------+-------------------+   +--------------+--------------+
                    |                                      |
                    +------------------+-------------------+
                                       v
+-------------------------------------------------------------------------+
| internal/codex (facade -> handler -> service -> repo -> domain)         |
|  - Page CRUD, optimistic lock (version->409), 40-rev cap, job rollback  |
|  - Wikilink parser, backlinks, deterministic lint, ZIP vault stream     |
|  - Bounded worker pool (N=2, 2m lease, org-locked Eino ingest loop)     |
+--------+-------------------+----------------------+---------------------+
         |                   |                      |
         v                   v                      v
+-----------------+ +------------------+   +------------------------------+
| internal/org    | | internal/agent   |   | Storage Layer                |
| - IsMember      | | - EmbedText      |   | - PostgreSQL + ParadeDB BM25 |
| - CanWriteCodex | | - ExtractDocText |   |   + pgvector halfvec(768)    |
| - InUseCheck    | | - RunCodexLoop   |   | - S3 (binary sources <=20MiB |
|                 | | - OnEmbedChange  |   |   hot-reload via SetS3Client)|
+-----------------+ +------------------+   +------------------------------+
```

### 2. Data Model (PostgreSQL / Ent + ParadeDB)

All 5 entities use Domus `IDMixin` (UUIDv7) and `AuditMixin` (`created_at`, `updated_at`), scoped by `paroki_id` and `org_id` with `paroki_id`-prefixed composite indexes per [conventions.md](./conventions.md) (`G5`).

1.  **`codex_pages`** (Source of truth for wiki pages; includes `SoftDeleteMixin`):
    *   Columns: `id`, `paroki_id`, `org_id`, `path` (validated relative POSIX path ending in `.md`, e.g. `sop/misa-paskah.md`), `path_norm` (lowercase trimmed canonical path), `name` (filename stem without `.md`, e.g. `misa-paskah`), `name_norm` (lowercase trimmed stem for `[[wikilink]]` resolution), `title`, `summary`, `body` (Markdown text), `tags` (`jsonb` `[]string`), `version` (`int64`, starts at `1`), `last_editor_kind` (enum `human | agent | system`), `last_editor_user_id` (nullable UUID), `embedding` (`halfvec(768)` nullable via `schema.Halfvec`).
    *   Path & name rules: `path` must be a relative POSIX path ending in `.md`, max 255 chars, containing no `..`, leading `/`, `\`, or control characters; reserved root paths `index.md` and `log.md` are rejected (`400 CODEX_INVALID_PATH`). Org-wide unique `name_norm` is an intentional constraint for flat `[[Page]]` resolution (duplicate stems across folders return `409 CODEX_PAGE_NAME_CONFLICT`, guiding users/agents to distinct names such as `anggaran-2025.md`).
    *   Indexes: partial unique `(org_id, path_norm) WHERE deleted_at IS NULL`, partial unique `(org_id, name_norm) WHERE deleted_at IS NULL`, B-tree `(paroki_id, org_id, updated_at)`, and partial index `(paroki_id, org_id) WHERE embedding IS NULL AND deleted_at IS NULL` for background embedding backfill.
    *   Authoritative metadata lives in typed columns; YAML frontmatter is synthesized during `.zip` export.
2.  **`codex_revisions`** (Bounded revision history & rollback log):
    *   Columns: `id`, `paroki_id`, `org_id`, `page_id` (FK -> `codex_pages`), `version` (`int64`), `title`, `path`, `body`, `editor_kind` (`human | agent | system`), `editor_user_id` (nullable UUID), `job_id` (nullable UUID -> `codex_jobs`), `change_summary`, `is_directive` (`bool`, `true` for human edits), `AuditMixin`.
    *   Indexes: `(paroki_id, org_id, page_id, version)`, `(paroki_id, org_id, job_id)`.
    *   Retention: After inserting a new revision, rows for that `page_id` beyond `MaxRevisionsPerPage = 40` (ordered by `version DESC`) are hard-deleted in the same transaction.
3.  **`codex_page_links`** (Extracted wikilink graph for backlinks & deterministic lint):
    *   Columns: `id`, `paroki_id`, `org_id`, `source_page_id` (FK -> `codex_pages`), `target_name_norm`, `target_page_id` (nullable UUID), `alias` (nullable string), `AuditMixin`.
    *   Indexes: `(paroki_id, org_id, source_page_id)`, `(paroki_id, org_id, target_page_id)`, `(paroki_id, org_id, target_name_norm)`.
    *   Link cascades: Updated atomically on every page write. Creating a page backfills matching unresolved `target_name_norm` rows in `org_id`; soft-deleting a page sets `target_page_id = NULL` on incoming links so deterministic lint flags broken links; renaming a page's `name_norm` sets `target_page_id = NULL` on old incoming links and backfills links matching the new `name_norm`.
4.  **`codex_sources`** (Immutable raw source registry):
    *   Columns: `id`, `paroki_id`, `org_id`, `kind` (enum `file | chat_note`), `filename`, `mime_type`, `size_bytes`, `sha256` (nullable; computed for `file`, null for `chat_note`), `s3_key` (nullable; null for `chat_note` and plain-text S3 fallback), `extracted_text` (text), `status` (enum `pending | ingested | failed`), `created_by_user_id` (UUID), `AuditMixin`.
    *   Indexes: partial unique `(org_id, sha256) WHERE kind = 'file'`, B-tree `(paroki_id, org_id, created_at)`.
5.  **`codex_jobs`** (Per-org serialized async ingest queue & lease table):
    *   Columns: `id`, `paroki_id`, `org_id`, `kind` (enum `ingest`), `source_id` (UUID -> `codex_sources`), `status` (enum `queued | running | completed | failed`), `lease_until` (nullable timestamp), `max_iterations` (`int`), `pages_touched` (`int`), `result_json` (`jsonb` ingest summary), `error_message` (nullable text), `triggered_by_user_id` (nullable UUID), `started_at`, `finished_at`, `AuditMixin`.
    *   Indexes: partial unique `(org_id) WHERE status = 'running'`, `(status, created_at)`, `(status, lease_until)`, `(paroki_id, org_id, created_at)`.
6.  **ParadeDB, pgvector DDL (`codex.EnsureSearchSchema`) & `atlas.hcl` Anti-Drift**:
    *   Exported on `internal/codex` and passed to `RunMigrations` in `internal/app/domus.go`.
    *   Idempotently creates:
        *   BM25 index `codex_pages_bm25_idx` on `codex_pages USING bm25 (id, paroki_id, org_id, title, summary, body, path) WITH (key_field = 'id')`.
        *   HNSW index `codex_pages_embedding_hnsw_idx` on `codex_pages USING hnsw (embedding halfvec_cosine_ops) WITH (m = 16, ef_construction = 64) WHERE deleted_at IS NULL AND embedding IS NOT NULL`.
    *   `atlas.hcl` adds `codex_pages_bm25_idx` and `codex_pages_embedding_hnsw_idx` to the custom-index exclusion rules (matching `agent_memories` in [agent.md](./agent.md)) so `mise run migrate:diff` does not drop them.

### 3. Authorization, Privacy & Lifecycle Guards

*   **Non-Casbin Delegation**: `codex` intentionally delegates authorization to `internal/org` predicates rather than defining `codex:*` Casbin roles (`RegisterPermissions` is omitted on `codex.Feature`).
*   **Read Access**: Every `/api/codex/:orgId/*` handler verifies `AuthenticateMiddleware`, `RequireAuth`, `requireTenantMiddleware`, org existence in `paroki_id`, and `orgFeature.IsMember(ctx, orgID, principal.UserID)`. Non-members — including `tenant:paroki-admin` and `user:super-admin` who are not active `org_members` — receive `403 Forbidden`.
*   **Write & Ingest Access**: Write endpoints additionally check `orgFeature.CanWriteCodex(ctx, orgID, principal.UserID)`. Implemented in `internal/org/repo/jabatan.go` + `internal/org/service/` as:
    1.  Active `org_members` row for `(orgID, userID)`, AND
    2.  Either `org_members.role == 'admin'`, OR there exists an `org_jabatan` row where `user_id = userID`, `active = true`, `deleted_at IS NULL`, linked to an `org_periode` of `orgID` where `status = 'open'`, `is_current = true`, and `deleted_at IS NULL`.
*   **Referential Delete Guards**:
    *   `orgFeature.RegisterInUseChecker(codexFeature.IsOrgInUse)` blocks soft-deleting an org while non-deleted `codex_pages` or `codex_sources` exist (`ORG_IN_USE`).
    *   `internal/ref/repo/paroki.go` (`HasParokiChildren`) adds an existence check on non-deleted `codex_pages` and `codex_sources` (`REF_IN_USE`).

### 4. Search, Wikilinks, Generated Views & Export

*   **Hybrid Search (`POST /api/codex/:orgId/search`)**:
    *   Executes ParadeDB BM25 using `id @@@ paradedb.boolean(should => ARRAY[paradedb.match('title', $q, conjunction_mode => false), paradedb.match('summary', $q, conjunction_mode => false), paradedb.match('body', $q, conjunction_mode => false)])` (matching `internal/agent/repo/memory.go` so user punctuation `:`, `[`, `]` never throws Tantivy parse errors) alongside `halfvec(768)` cosine distance (`embedding <=> $vec`), fusing top-30 candidates via RRF (`k = 60`).
    *   Degrades to BM25-only ranking when `agent.model.embedding` is unset, `embedding IS NULL`, or query embedding fails.
    *   **Async Embedding Lifecycle**: Page create, update, restore, and rollback transactions set `embedding = NULL` without calling `agent.EmbedText` inside any DB transaction. On `SettingModelEmbedding` change, `ClearEmbeddings` sets `embedding = NULL` on all active pages. Idle `RunJobTick` cycles backfill `WHERE embedding IS NULL AND deleted_at IS NULL` in bounded batches (up to 10 pages/tick) using `title + "\n" + summary + "\n" + headings + "\n" + first 6,000 runes of body` (truncating body input to stay within typical embedding model token limits).
*   **Wikilink Parsing & Backlinks**:
    *   Pure Go scanner extracts `[[Target]]` and `[[Target|Alias]]` and `#tag` outside fenced code blocks (` ``` `) and inline code spans (`` ` ``).
    *   Backlinks (`GET /api/codex/:orgId/pages/:pageId/backlinks`) query `codex_page_links WHERE paroki_id = $1 AND org_id = $2 AND target_page_id = $3` joined to non-deleted source pages.
*   **Domus Links (Zero `resolve-entities` Endpoint)**:
    *   Pages use standard relative Markdown links carrying their author-written labels (`[Paskah 2026](/event/<id>)`, `[OMK St. Petrus](/org/<id>)`). No `domus://` URLs are emitted (avoiding Tauri WebView OS deep-link collisions and `safeUrlTransform` stripping), and no `umatFeature` coupling or entity-resolution endpoint is added.
*   **Generated `index.md`, Activity Log & `.zip` Export**:
    *   `index.md` is synthesized on read (`GET /api/codex/:orgId/index`) from active `codex_pages` grouped by virtual folder prefix.
    *   Activity feed (`POST /api/codex/:orgId/activity/search`, cursor-paginated per `G4`) is derived chronologically from `codex_revisions`, `codex_sources`, and `codex_jobs`.
    *   `GET /api/codex/:orgId/export` streams an Obsidian `.zip` archive directly from PostgreSQL (`archive/zip`), iterating pages incrementally, synthesizing YAML frontmatter (`title`, `summary`, `tags`, `updated_at`, `version`), and appending generated `index.md` and `log.md` (capped at `ExportLogLimit = 500` entries).

### 5. AI Ingest Pipeline, `internal/agent` Bridge & Safety Controls

*   **`internal/agent` Facade Extensions**:
    *   Register `SettingModelCodex = setting.Key("agent", "model.codex")` in `internal/agent/settings.go` (`modelSettingKeys` + `RegisterSettings`, fallback to `SettingModelGabriel`) and mirror `settingModelCodex = "agent.model.codex"` as a private constant in `internal/agent/service/`.
    *   Add mutex-guarded `RegisterEmbeddingChangeHook(fn func(ctx context.Context) error)` on `agent.Feature`, invoked on `shouldReset` in `settings.go` independently of `f.sqlDB != nil` (returning hook errors to abort inconsistent updates).
    *   Export root facade types and methods on `internal/agent`:
        *   `EmbedText(ctx context.Context, text string) ([]float32, error)`
        *   `ExtractDocumentText(ctx context.Context, filename, mimeType string, data []byte) (string, error)` (uses `SettingModelVision` fallback to `SettingModelGabriel`; native PDF parts require a PDF-capable provider such as Gemini per [agent.md](./agent.md), returning `422 CODEX_VISION_PDF_UNSUPPORTED` on unsupported providers)
        *   `RunCodexToolLoop(ctx context.Context, req CodexLoopRequest) (CodexLoopResult, error)` where `CodexLoopRequest` holds `{ SystemPrompt, UserPrompt string; Tools []tool.BaseTool; MaxIterations int }` and `CodexLoopResult` holds `{ Summary string; Iterations int }`.
*   **Raw Source Storage & S3 Degraded Modes**:
    *   `POST /api/codex/:orgId/sources` accepts multipart field `file` plus optional form field `force` (`"true"`/`"false"`).
    *   Computes SHA-256 *before* any S3 write. If a `(org_id, sha256)` row exists (`kind = 'file'`): when `status IN ('pending', 'ingested')` and `force != true`, returns `200` with the existing source/job as a no-op; when `status = 'failed'` or `force = true`, reuses the existing `codex_sources` row (resetting `status = 'pending'`) and enqueues a new `codex_jobs` row.
    *   Plain-text formats (`.md`, `.txt`, `.csv`, `<= 1 MiB`) are decoded directly in Go into `extracted_text` and persist with `s3_key = NULL` when S3 is unconfigured or unavailable (uploading to S3 when available).
    *   Binary formats (`.pdf`, `.png`, `.jpg`, `.jpeg`, `.webp`, `<= 20 MiB`) require S3: if `s3Client == nil`, returns `400 CODEX_STORAGE_NOT_CONFIGURED` (avoiding Sentry 5xx noise); if `PutObject` fails on a configured client, returns `503 CODEX_STORAGE_UNAVAILABLE`.
    *   Downloads use authenticated streaming (`GET /api/codex/:orgId/sources/:sourceId/download`): streams `extracted_text` when `s3_key IS NULL`, or streams the S3 object when `s3_key IS NOT NULL` (never exposing `s3x.ResolveURLs` / `PublicBaseURL`).
    *   Note on startup: `internal/app/domus.go` calls `s3Client.EnsureBucket(ctx)` during boot when `APP_S3_ENDPOINT` is non-empty; degraded S3 mode applies when `APP_S3_ENDPOINT` is empty or S3 becomes unreachable after boot.
*   **Bounded Worker Pool & Lease Recovery**:
    *   `codexFeature.RunJobTick(ctx, now)` is called every `5s` by `startTrackedScheduler` in `internal/app/domus.go`, coordinating graceful drain on SIGTERM via an internal `sync.WaitGroup` (with lease expiry handling crashes/SIGKILL).
    *   Each tick: (1) marks expired leases (`status = 'running' AND lease_until < now`) as `status = 'failed'`, `error_message = 'worker lease expired'` (no automatic re-queue); (2) checks available slots in a bounded semaphore `sem := make(chan struct{}, MaxConcurrentJobs)` (`2`); (3) claims up to available slots via atomic `UPDATE ... RETURNING` for queued jobs whose `org_id` has no `running` job, setting `lease_until = now + 2m`, and dispatches each job to a tracked goroutine that renews `lease_until` every `45s`; (4) if no jobs are queued and `agent.model.embedding` is configured, runs one bounded embedding backfill batch (up to 10 pages).
*   **Org-Locked In-Process Eino Tools, Prompt-Injection Boundaries & Circuit Breakers**:
    *   For each ingest job, `internal/codex/service` constructs 4 in-process Eino tools closed over `(parokiID, orgID, jobID)` in Go memory:
        *   `codex_job_list_pages({ prefix?: string })` -> `[{ id, path, title, summary, version }]`
        *   `codex_job_read_page({ page_id: string })` -> `<untrusted_codex_content page_id="..." path="...">...</untrusted_codex_content>`
        *   `codex_job_search({ query: string, limit?: int })` -> wrapped snippets + page IDs
        *   `codex_job_upsert_page({ path, title, summary, body, tags?: string[], expected_version?: int64, change_summary: string })` -> `{ page_id, version }` (rejects after `MaxPagesTouchedPerJob = 15` distinct pages or `MaxConsecutiveConflicts = 3` consecutive `409` errors).
    *   `extracted_text` (truncated to `MaxExtractRunes = 40000`) is wrapped in `<untrusted_codex_content source_id="..." filename="...">...</untrusted_codex_content>` inside the ingest prompt, alongside recent `is_directive = true` human revisions as authoritative constraints.
    *   **Guarded Job Rollback (`POST /api/codex/:orgId/jobs/:jobId/rollback`)**: In one DB transaction, loads all revisions tagged `job_id`, verifies every touched page's current `version` equals that job's final revision (else returns `409 CODEX_ROLLBACK_CONFLICT` with diverged page IDs), verifies each page's pre-job revision exists (else returns `409 CODEX_REVISION_PRUNED`), checks `path_norm`/`name_norm` collisions, restores pre-job content as a new revision (or soft-deletes pages newly created by the job), updates `codex_page_links`, and sets `embedding = NULL`.
*   **Gabriel MCP Integration & Navigation Whitelist**:
    *   `codexFeature.RegisterMCP(s *mcp.Server)` registers 4 chat-facing tools, each enforcing `RequireTenant`, org-in-paroki, `IsMember` (reads), and `CanWriteCodex` (`codex_ingest_note`):
        *   `codex_list_pages({ org_id, prefix? })`
        *   `codex_read_page({ org_id, page_id })` (body wrapped in `<untrusted_codex_content>`)
        *   `codex_search({ org_id, query, limit? })` (snippets wrapped in `<untrusted_codex_content>`)
        *   `codex_ingest_note({ org_id, title, content })` (creates `chat_note` source + queues ingest job)
    *   `internal/agent/service/mcp_bridge.go` appends `"codex_"` to `RafaelMCPPrefixes` while leaving `waGroupRafaelTools` unchanged (excluding `ChannelWhatsAppGroup` in MVP).
    *   `internal/agent/service/ui_tools.go` adds `"/codex"` to `allowedRoutePrefixes` so `agent_navigate` permits linking users to codex pages.

### 6. HTTP API Surface, Error Contract & Frontend Architecture

*   **REST Endpoints (`/api/codex/:orgId/...`)** (all using `httpx` `{ data, meta, error }` envelope and Swag v2 annotations):

| Method & Path | Access | Request / Pagination | Response |
| :--- | :--- | :--- | :--- |
| `GET /pages` | `IsMember` | Query `?prefix=&tag=` (org folder tree) | `200 { data: CodexPageSummary[] }` |
| `POST /pages` | `CanWriteCodex` | `{ path, title, summary, body, tags[] }` | `201 { data: CodexPageDetail }` |
| `GET /pages/:pageId` | `IsMember` | — | `200 { data: CodexPageDetail }` |
| `PATCH /pages/:pageId` | `CanWriteCodex` | `{ version, path?, title?, summary?, body?, tags?, change_summary? }` | `200 { data: CodexPageDetail }` |
| `DELETE /pages/:pageId` | `CanWriteCodex` | — | `204` |
| `GET /pages/:pageId/backlinks` | `IsMember` | — | `200 { data: CodexBacklink[] }` |
| `GET /pages/:pageId/revisions` | `IsMember` | Bounded `<= 40` rows | `200 { data: CodexRevisionSummary[] }` |
| `POST /pages/:pageId/revisions/:revId/restore` | `CanWriteCodex` | `{ expected_version }` | `200 { data: CodexPageDetail }` |
| `GET /index` | `IsMember` | — | `200 { data: { markdown, page_count } }` |
| `POST /activity/search` | `IsMember` | `{ cursor?, limit? }` (`G4` cursor pagination) | `200 { data: CodexActivityItem[], meta }` |
| `POST /search` | `IsMember` | `{ query, limit? }` | `200 { data: CodexSearchHit[] }` |
| `GET /export` | `IsMember` | — | `200 application/zip` (streamed) |
| `POST /sources/search` | `IsMember` | `{ cursor?, limit? }` (`G4` cursor pagination) | `200 { data: CodexSourceSummary[], meta }` |
| `POST /sources` | `CanWriteCodex` | `multipart/form-data` (`file`, `force?`) | `201` (or `200` dedup) `{ data: { source, job } }` |
| `GET /sources/:sourceId/download` | `IsMember` | — | `200` streamed binary or text |
| `POST /jobs/search` | `IsMember` | `{ cursor?, limit?, status? }` (`G4` cursor pagination) | `200 { data: CodexJobSummary[], meta }` |
| `GET /jobs/:jobId` | `IsMember` | — | `200 { data: CodexJobDetail }` |
| `POST /jobs/:jobId/rollback` | `CanWriteCodex` | — | `200 { data: { restored_pages } }` |
| `GET /lint` | `IsMember` | — | `200 { data: { broken_links, orphan_pages } }` |

*   **Sentinel Error Mapping**:
    *   `ErrForbidden` -> `403 FORBIDDEN`
    *   `ErrPageNotFound` -> `404 CODEX_PAGE_NOT_FOUND`
    *   `ErrSourceNotFound` -> `404 CODEX_SOURCE_NOT_FOUND`
    *   `ErrJobNotFound` -> `404 CODEX_JOB_NOT_FOUND`
    *   `ErrInvalidPath` -> `400 CODEX_INVALID_PATH`
    *   `ErrStorageNotConfigured` -> `400 CODEX_STORAGE_NOT_CONFIGURED`
    *   `ErrUnsupportedMediaType` -> `415 CODEX_UNSUPPORTED_MEDIA_TYPE`
    *   `ErrVisionPDFUnsupported` -> `422 CODEX_VISION_PDF_UNSUPPORTED`
    *   `ErrPathConflict` -> `409 CODEX_PAGE_PATH_CONFLICT`
    *   `ErrNameConflict` -> `409 CODEX_PAGE_NAME_CONFLICT`
    *   `ErrVersionConflict` -> `409 CODEX_VERSION_CONFLICT`
    *   `ErrRollbackConflict` -> `409 CODEX_ROLLBACK_CONFLICT`
    *   `ErrRevisionPruned` -> `409 CODEX_REVISION_PRUNED`
    *   `ErrStorageUnavailable` -> `503 CODEX_STORAGE_UNAVAILABLE`
*   **Frontend Routes (`ui/app/features/codex/routes.ts`)**:
    *   Mounted under top-level `/codex` using UUIDv7 `:pageId` (never `.md` in URL path segments, avoiding `internal/app/fiber.go`'s SPA static-extension `404` filter):
        *   `/codex` — Org selector (`CodexHomePage.tsx`, listing caller orgs via `POST /api/orgs/search` with member filter via `~/shared/api/client`).
        *   `/codex/:orgId` — Wiki home (folder tree, generated `index.md`, hybrid search bar, `.zip` export button, activity tab).
        *   `/codex/:orgId/pages/:pageId` — Markdown reader reusing shared `SafeMarkdown` (without `rehype-raw`), `[[wikilink]]` navigation, `#tag` badges, callouts, backlinks panel, and revision diff/restore.
        *   `/codex/:orgId/pages/:pageId/edit` — Full-page Markdown editor loading **CodeMirror 6** via `React.lazy` in its own route chunk.
        *   `/codex/:orgId/sources/new` — Raw source upload page with inline member-wide visibility banner and job link.
        *   `/codex/:orgId/jobs` — Ingest job log with per-job rollback button and conflict summary display.
        *   `/codex/:orgId/lint` — Deterministic broken-link and orphan-page report.
    *   First-use seeding: On first read when `NOT EXISTS (SELECT 1 FROM codex_pages WHERE org_id = $1)` (including soft-deleted rows), Domus seeds a default Bahasa Indonesia `schema.md` guarded by `ON CONFLICT DO NOTHING` so intentional deletion is never resurrected.

## Alternatives Considered

### Alternative A: S3 as Wiki Page Source of Truth

*   **Pros**: Direct 1:1 file layout matching an Obsidian vault; low-cost object storage for large text volumes.
*   **Cons**: Domus S3 is self-hosted behind a Cloudflare tunnel, introducing higher latency and availability risk on every page read and write. `internal/platform/s3x/s3x.go` buffers full objects in RAM with a `30s` timeout and lacks `List`, `If-Match` conditional writes, and object versioning. No native transactional search indexing or optimistic concurrency.
*   **Reason for Rejection**: PostgreSQL is already the primary low-latency transactional store with ParadeDB search and `pgvector`. Restricting S3 to immutable binary raw sources (`<= 20 MiB`) keeps wiki reads, edits, plain-text uploads, and `.zip` exports operational when S3 is unavailable.

### Alternative B: Embedded Git Repository per Organization (`go-git`)

*   **Pros**: Native commit history, branching, and standard Markdown repository layout.
*   **Cons**: Adds persistent local volume state to an otherwise stateless single-binary deployment, introduces Git lockfile contention under concurrent web and agent writes, and provides no built-in relational or hybrid search indexing.
*   **Reason for Rejection**: PostgreSQL tables with bounded revisions (`MaxRevisionsPerPage = 40`) and on-demand `.zip` export deliver revision history and offline portability without managing filesystem repositories or volume backups.

### Alternative C: Separate Vector or Document Search Engine (Qdrant / Meilisearch)

*   **Pros**: Dedicated search tuning and independent scaling of vector indexes.
*   **Cons**: Adds an extra stateful service to deploy, monitor, back up, and keep consistent with PostgreSQL transactions in a single-binary parish deployment.
*   **Reason for Rejection**: Domus already runs ParadeDB (`paradedb/paradedb:latest-pg18`) with `pg_search` BM25 and `pgvector` `halfvec(768)` in the same database as Ent entities.

### Alternative D: Explicit `codex_folders` Table

*   **Pros**: Enforces folder creation as a first-class entity with foreign keys.
*   **Cons**: Requires recursive joins to render trees, complicates moving pages across folders, and diverges from Obsidian's flat path-based vault model.
*   **Reason for Rejection**: Storing normalized `path_norm` directly on `codex_pages` enables zero-join folder tree rendering and single-`UPDATE` page moves, while `[[wikilink]]` resolution uses unique `name_norm` per org.

### Alternative E: `pg_advisory_xact_lock` Held Across Multi-Turn LLM Ingest

*   **Pros**: Simple to call in SQL without adding a job table.
*   **Cons**: Holding an open PostgreSQL transaction across multi-turn LLM network I/O exhausts the `25`-connection pool (`OpenDBPool` in `internal/app/db.go`), blocks `VACUUM`, and contradicts [agent.md](./agent.md) (Alternative F).
*   **Reason for Rejection**: A `codex_jobs` lease table with partial unique index `(org_id) WHERE status = 'running'` and `2m` `lease_until` recovery serializes per-org agent writes using short transactions only.

### Alternative F: Per-Page ACL Pickers vs. Flat Member-Wide Visibility

*   **Pros**: Allows board members to hide sensitive vendor negotiations or post-mortems from general organization members.
*   **Cons**: Adds per-page permission UI, complicates agent ingest (risking accidental leakage when synthesizing restricted and public sources into one page), and increases overhead for volunteer `pengurus`.
*   **Reason for Rejection**: Flat member-wide visibility with an inline visibility banner on upload keeps MVP simple; if board-only isolation is needed later, a path-prefix rule (`pengurus/*`) can be added without per-page ACL pickers.

### Alternative G: Per-Organization Monthly Billing Quotas vs. Engineering Circuit Breakers

*   **Pros**: Caps aggregate LLM spend per organization per month.
*   **Cons**: Adds billing/quota accounting tables, admin quota UI, and user-facing quota errors that are unnecessary for parish-internal single-tenant deployments.
*   **Reason for Rejection**: Zero per-org billing quotas are enforced; fixed engineering circuit breakers (`MaxIterations = 40`, `MaxPagesTouchedPerJob = 15`, `JobTimeout = 8m`, `MaxConsecutiveConflicts = 3`, SHA-256 deduplication) protect single-binary stability against runaway loops.

### Alternative H: Feature Naming (`notes`, `wiki`, `memoria`)

*   **Pros**: Familiar generic terms.
*   **Cons**: `notes` collides conceptually with `event.note` and implies personal scratchpads; `wiki` is generic and breaks Domus's Latin domain naming; `memoria` overlaps with `agent_memories`.
*   **Reason for Rejection**: `codex` aligns with Domus Latin feature naming (`cantus`, `klerus`, `liturgi`) and denotes an organization-owned structured knowledge archive.

--------------------------------------------------------------------------------

## Risks & Mitigations

| Risk / Limit | Impact | Mitigation |
| :--- | :--- | :--- |
| **Prompt injection in uploaded PDFs or chat notes** | Malicious source text could instruct `RunCodexToolLoop` to overwrite unrelated wiki pages or inject instructions read later by Gabriel. | Wrap `extracted_text` and all read/search outputs in `<untrusted_codex_content>` delimiters; close ingest tools over `(parokiID, orgID, jobID)` in Go memory; cap writes at `MaxPagesTouchedPerJob = 15`; keep per-job rollback. |
| **Concurrent 20 MiB PDF ingestion RAM spikes** | Multiple simultaneous PDF uploads + base64 Vision encoding (~75 MiB/job) can OOM a small container. | Bound worker concurrency to `MaxConcurrentJobs = 2` via semaphore; cap `extracted_text` at `MaxExtractRunes = 40000`. |
| **Non-Gemini Vision provider for PDFs** | `internal/agent` native PDF multimodal parts currently require Gemini ([agent.md](./agent.md)). | Return explicit `422 CODEX_VISION_PDF_UNSUPPORTED` on unsupported providers; plain-text `.md`/`.txt`/`.csv` and images remain unaffected. |
| **Rollback beyond 40-revision retention window** | Hard-pruning `codex_revisions` beyond `40` rows per page prevents reverting very old jobs. | Pre-flight check returns `409 CODEX_REVISION_PRUNED` rather than partially reverting; per-page restore remains available for surviving revisions. |
| **Governance edge case (`tenant:paroki-admin` granting `org_jabatan`)** | A `tenant:paroki-admin` who is also an `org:member` could assign themselves an `org_jabatan` in `internal/org` to satisfy `CanWriteCodex`. | Accepted governance trade-off: `internal/org` already audits `org_members` and `org_jabatan` mutations via `AuditMixin` and structured `slog`. |
| **Org-wide unique `name_norm` across folders** | Two folders cannot both hold `evaluasi.md`. | Explicit constraint surfaced via `409 CODEX_PAGE_NAME_CONFLICT` and documented in seeded `schema.md` (use `evaluasi-2025.md`). |
| **S3 boot-time `EnsureBucket` failure** | If `APP_S3_ENDPOINT` is set and S3 is down at startup, `domus.go` fails boot before HTTP serving. | Documented operational boundary: runtime S3 degradation (`503`) applies when `APP_S3_ENDPOINT` is empty or S3 drops post-boot. |

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   Every `/api/codex/:orgId/*` endpoint and MCP tool enforces authentication, active tenant (`paroki_id`), org-in-paroki ownership, and `orgFeature.IsMember`; write endpoints enforce `orgFeature.CanWriteCodex`. `tenant:paroki-admin` receives `403` on all codex content unless also an active org member.
    *   Raw source binaries in S3 are never served through `PublicBaseURL`; downloads stream through an authenticated endpoint.
    *   Markdown rendering uses shared `SafeMarkdown` (`react-markdown` + `remark-gfm` + `safeUrlTransform`, no `rehype-raw`) to prevent XSS from untrusted ingested content.
*   **Performance & Latency**:
    *   Hybrid search fuses ParadeDB BM25 and `halfvec(768)` HNSW (`k = 60`) within PostgreSQL; embeddings are computed asynchronously outside write transactions.
    *   CodeMirror 6 is lazy-loaded strictly on `/codex/:orgId/pages/:pageId/edit` so initial SPA bundle size is unaffected.
    *   `.zip` export streams pages incrementally from PostgreSQL (`archive/zip`) with `log.md` capped at `500` entries.
    *   `codex_revisions` hard-prunes beyond `40` rows per page inside the write transaction, bounding table growth.
*   **Rollout & Rollback**:
    *   Schema creation follows `APP_AUTO_MIGRATE=true` in pre-release environments (`ent` + `codex.EnsureSearchSchema`); versioned SQL migrations in `migrations/` are generated manually before release (`AGENTS.md` §3).
    *   The system degrades gracefully when S3 is unavailable (`400` if unconfigured, `503` if unreachable on binary upload/download) while PostgreSQL wiki browsing, editing, search, plain-text uploads, and `.zip` export remain operational.
    *   Faulty AI ingest runs can be undone atomically via `POST /api/codex/:orgId/jobs/:jobId/rollback` while pre-job revisions remain within the 40-revision cap and no intervening edits exist.

--------------------------------------------------------------------------------

## Additional Resources

*   Karpathy's "LLM Wiki" concept (AI-compiled Markdown wiki backed by immutable raw sources).
*   [conventions.md](./conventions.md) — Monolith conventions (`G1`–`G8`), Ent mixins, cursor pagination, and UI patterns.
*   [org.md](./org.md) — Organization RBAC, `org_periode`, `org_jabatan`, and `RegisterInUseChecker` design.
*   [agent.md](./agent.md) — Multi-provider LLM routing, ParadeDB hybrid memory search, S3 hot-reload, and MCP specialist routing.

## Future Improvements

*   **Automated WhatsApp group (`whatsapp_org_group`) ingestion**: Capture decisions and announcements from linked organization WhatsApp groups as `codex_sources` with explicit opt-in and PII redaction.
*   **Completed event archive nudge**: Add a 1-click "Arsipkan ke Codex" prompt on completed organization events in `internal/event` / UI.
*   **Direct "Simpan ke Codex" button in Gabriel UI**: Action button on Gabriel chat messages to invoke `codex_ingest_note` without typing a follow-up prompt.
*   **Board-only path partitioning (`pengurus/*`)**: Optional derived `board_only = true` visibility for sensitive board pages with taint-checked ingest if organizations later require private pengurus notes.
*   **LLM contradiction lint**: Async `codex_jobs` run (`POST /api/codex/:orgId/lint`) that compares related pages for conflicting numbers, dates, or procedures and stores findings for human review.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Implementation is partitioned into **3 incremental, buildable, and testable phases** ordered by dependency layer. No SQL files in `migrations/` are edited (`AGENTS.md` §3).

### Phase 1: Core Wiki, Hybrid Search, Export & Cross-Feature Guards

#### 1. `ent/schema/codex_page.go` (Create)
*   **Type / Scope**: Entgo Schema (`ent/schema/`)
*   **Proposed Changes**: Define `CodexPage` (`table: codex_pages`) with `IDMixin`, `AuditMixin`, `SoftDeleteMixin`, `paroki_id`, `org_id`, `path`, `path_norm`, `name`, `name_norm`, `title`, `summary`, `body`, `tags` (`[]string` JSONB), `version` (`int64`, default `1`), `last_editor_kind` (enum `human | agent | system`), `last_editor_user_id` (nullable UUID), and `embedding` (`Halfvec` `halfvec(768)` nullable). Add partial unique indexes `(org_id, path_norm) WHERE deleted_at IS NULL`, `(org_id, name_norm) WHERE deleted_at IS NULL`, B-tree `(paroki_id, org_id, updated_at)`, and partial `(paroki_id, org_id) WHERE embedding IS NULL AND deleted_at IS NULL`.

#### 2. `ent/schema/codex_revision.go` (Create)
*   **Type / Scope**: Entgo Schema (`ent/schema/`)
*   **Proposed Changes**: Define `CodexRevision` (`table: codex_revisions`) with `IDMixin`, `AuditMixin`, `paroki_id`, `org_id`, `page_id` (edge to `CodexPage`), `version`, `title`, `path`, `body`, `editor_kind`, `editor_user_id` (nullable), `job_id` (nullable UUID), `change_summary`, and `is_directive` (`bool`). Index `(paroki_id, org_id, page_id, version)` and `(paroki_id, org_id, job_id)` for per-page pruning (cap `40`) and per-job rollback.

#### 3. `ent/schema/codex_page_link.go` (Create)
*   **Type / Scope**: Entgo Schema (`ent/schema/`)
*   **Proposed Changes**: Define `CodexPageLink` (`table: codex_page_links`) with `IDMixin`, `AuditMixin`, `paroki_id`, `org_id`, `source_page_id` (edge to `CodexPage`), `target_name_norm`, `target_page_id` (nullable UUID), and `alias` (nullable string). Index `(paroki_id, org_id, source_page_id)`, `(paroki_id, org_id, target_page_id)`, and `(paroki_id, org_id, target_name_norm)`.

#### 4. `ent/schema/codex_source.go` (Create)
*   **Type / Scope**: Entgo Schema (`ent/schema/`)
*   **Proposed Changes**: Define `CodexSource` (`table: codex_sources`) with `IDMixin`, `AuditMixin`, `paroki_id`, `org_id`, `kind` (enum `file | chat_note`), `filename`, `mime_type`, `size_bytes`, `sha256` (nullable), `s3_key` (nullable), `extracted_text`, `status` (enum `pending | ingested | failed`), and `created_by_user_id`. Add partial unique index `(org_id, sha256) WHERE kind = 'file'` and `(paroki_id, org_id, created_at)`.

#### 5. `ent/schema/codex_job.go` (Create)
*   **Type / Scope**: Entgo Schema (`ent/schema/`)
*   **Proposed Changes**: Define `CodexJob` (`table: codex_jobs`) with `IDMixin`, `AuditMixin`, `paroki_id`, `org_id`, `kind` (enum `ingest`), `source_id` (UUID), `status` (enum `queued | running | completed | failed`), `lease_until` (nullable timestamp), `max_iterations`, `pages_touched`, `result_json` (`map[string]any` JSONB), `error_message` (nullable), `triggered_by_user_id` (nullable), `started_at`, and `finished_at`. Add partial unique index `(org_id) WHERE status = 'running'`, `(status, created_at)`, `(status, lease_until)`, and `(paroki_id, org_id, created_at)`.

#### 6. `ent/*` (Regenerate) & `atlas.hcl` (Modify)
*   **Type / Scope**: Generated Ent Client & Atlas Anti-Drift Config
*   **Proposed Changes**: Run `mise run ent` after creating schemas 1–5. Update `atlas.hcl` to exclude `codex_pages_bm25_idx` and `codex_pages_embedding_hnsw_idx` from schema diff drops.

#### 7. `internal/org/repo/jabatan.go` (Modify), `internal/org/service/service.go` (Modify), `internal/org/org.go` (Modify)
*   **Type / Scope**: Cross-Feature Authorization Facade (`internal/org`)
*   **Proposed Changes**: Add `CanWriteCodex(ctx context.Context, orgID, userID uuid.UUID) (bool, error)` verifying active `org_members` membership AND (`role == 'admin'` OR active non-deleted `org_jabatan` in an `org_periode` of `orgID` where `status = 'open'`, `is_current = true`, `deleted_at IS NULL`).

#### 8. `internal/ref/repo/paroki.go` (Modify)
*   **Type / Scope**: Referential Integrity Guard (`internal/ref`)
*   **Proposed Changes**: Update `HasParokiChildren` to check non-deleted `codex_pages` and `codex_sources` for `parokiID` (`REF_IN_USE`).

#### 9. `internal/codex/domain/domain.go` (Create), `internal/codex/domain/dto.go` (Create), `internal/codex/domain/errors.go` (Create)
*   **Type / Scope**: Backend Feature Domain (`internal/codex/domain`)
*   **Proposed Changes**: Define domain structs, all pinned constants (`MaxRevisionsPerPage`, `MaxBinarySourceBytes`, `MaxTextSourceBytes`, `MaxExtractRunes`, `EmbedMaxBodyRunes`, `MaxConcurrentJobs`, `LeaseTTL`, `JobTimeout`, `MaxIterations`, `MaxPagesTouchedPerJob`, `MaxConsecutiveConflicts`, `ExportLogLimit`), all 14 sentinel errors mapped to HTTP status + `CODEX_*` codes, and all HTTP/MCP DTOs.

#### 10. `internal/codex/repo/repo.go` (Create) & `internal/codex/repo/search.go` (Create)
*   **Type / Scope**: Backend Feature Repository (`internal/codex/repo`)
*   **Proposed Changes**:
    *   `repo.go`: Ent + `*sql.DB` persistence for pages (optimistic lock `WHERE id = $1 AND version = $2`), revisions (insert + atomic prune beyond `40` rows), page links (replace, backfill on create, nullify on soft-delete/rename), sources, jobs (atomic lease claim, renewal, expiry mark-failed), `IsOrgInUse`, `ClearEmbeddings`, and batch unembedded page selection (`WHERE embedding IS NULL AND deleted_at IS NULL`).
    *   `search.go`: Export `EnsureSearchSchema(ctx, sqlDB)` creating `codex_pages_bm25_idx` (`WITH (key_field = 'id')`) and `codex_pages_embedding_hnsw_idx` (`WHERE deleted_at IS NULL AND embedding IS NOT NULL WITH (m = 16, ef_construction = 64)`), hybrid search (`paradedb.boolean` + `paradedb.match` + `halfvec(768)` RRF `k = 60` with BM25 fallback), and deterministic lint queries (broken wikilinks and orphan pages).

#### 11. `internal/codex/service/service.go` (Create), `internal/codex/service/wikilink.go` (Create), `internal/codex/service/export.go` (Create), `internal/codex/service/lint.go` (Create)
*   **Type / Scope**: Backend Feature Core Services (`internal/codex/service`)
*   **Proposed Changes**:
    *   `service.go`: Page CRUD, path validation (rejecting `..`, leading `/`, `\`, control chars, reserved `index.md`/`log.md`), `OrgAccess` checks (`IsMember`, `CanWriteCodex`), first-use `schema.md` seeding (`ON CONFLICT DO NOTHING` + `NOT EXISTS` including soft-deleted rows), revision restore, generated `index.md`, and cursor-paginated activity feed.
    *   `wikilink.go`: Pure Go parser for `[[Target]]`, `[[Target|Alias]]`, and `#tag` ignoring code blocks/spans, plus `path_norm`/`name_norm` normalization.
    *   `export.go`: Streaming Obsidian `.zip` writer (`archive/zip`) directly from PostgreSQL with synthesized YAML frontmatter, `index.md`, and `log.md` (capped at `500` entries).
    *   `lint.go`: Deterministic broken-link and orphan-page report (`GET /api/codex/:orgId/lint`).

*   **Phase 1 Checkpoint**: `mise run ent && go test -race ./internal/codex/... ./internal/org/... ./internal/ref/...`.

---

### Phase 2: `internal/agent` Bridge, S3 Sources, Async Ingest Worker, Gabriel MCP & OpenAPI

#### 12. `internal/agent/settings.go` (Modify), `internal/agent/agent.go` (Modify), `internal/agent/service/service.go` (Modify), `internal/agent/service/codex_bridge.go` (Create)
*   **Type / Scope**: Cross-Feature AI Facade (`internal/agent`)
*   **Proposed Changes**:
    *   Add `SettingModelCodex = setting.Key("agent", "model.codex")` in `internal/agent/settings.go` (`modelSettingKeys` + `RegisterSettings`) and private `settingModelCodex = "agent.model.codex"` in `internal/agent/service/service.go`.
    *   Add mutex-guarded `RegisterEmbeddingChangeHook(fn func(ctx context.Context) error)` on `agent.Feature` invoked on `shouldReset` independently of `f.sqlDB != nil`.
    *   Implement `EmbedText`, `ExtractDocumentText`, and `RunCodexToolLoop` in `internal/agent/service/codex_bridge.go` and export them with `CodexLoopRequest` / `CodexLoopResult` on `internal/agent/agent.go`.

#### 13. `internal/agent/service/mcp_bridge.go` (Modify) & `internal/agent/service/ui_tools.go` (Modify)
*   **Type / Scope**: Gabriel MCP Routing & Navigation Whitelist (`internal/agent`)
*   **Proposed Changes**: Append `"codex_"` to `RafaelMCPPrefixes` (leaving `waGroupRafaelTools` unchanged); append `"/codex"` to `allowedRoutePrefixes` in `ui_tools.go`.

#### 14. `internal/codex/service/ingest.go` (Create) & `internal/codex/service/mcp.go` (Create)
*   **Type / Scope**: Ingest Worker & Chat MCP Tools (`internal/codex/service`)
*   **Proposed Changes**:
    *   `ingest.go`: Source upload (SHA-256 pre-check, plain-text Postgres fallback when S3 unavailable, `400` unconfigured / `503` S3 error for binaries), authenticated streaming download, `RunJobTick` bounded worker pool (`MaxConcurrentJobs = 2`, `2m` lease renewed every `45s`, `WaitGroup` drain, idle embedding backfill), 4 org-locked in-process Eino tools with `<untrusted_codex_content>` delimiters, `MaxPagesTouchedPerJob = 15`, `MaxConsecutiveConflicts = 3`, and guarded `RollbackJob` (`409` on divergence or pruned revisions).
    *   `mcp.go`: 4 chat-facing MCP tools (`codex_list_pages`, `codex_read_page`, `codex_search`, `codex_ingest_note`) enforcing `RequireTenant`, org-in-paroki, `IsMember`/`CanWriteCodex`, and `<untrusted_codex_content>` wrapping.

#### 15. `internal/codex/handler/handler.go` (Create) & `internal/codex/codex.go` (Create)
*   **Type / Scope**: Backend Feature Handler & Public Facade (`internal/codex`)
*   **Proposed Changes**:
    *   `handler.go`: Thin Fiber v3 handlers for all 19 `/api/codex/:orgId/*` endpoints with Swag v2 annotations and `httpx` envelopes.
    *   `codex.go`: Public facade (`New`, `Register`, `RegisterMCP`, `SetS3Client`, `EnsureSearchSchema`, `RunJobTick`, `Shutdown`, `IsOrgInUse`, `ClearEmbeddings`). No `RegisterPermissions` method.

#### 16. `internal/app/domus.go` (Modify)
*   **Type / Scope**: Application Composition Root (`internal/app`)
*   **Proposed Changes**: Pass `codex.EnsureSearchSchema` to `RunMigrations`; update `wireFeatures` to return `*codex.Feature`; construct `codexFeature` with `db`, `sqlDB`, `users`, `orgFeature`, `agentFeature`, `logger`; call `codexFeature.SetS3Client(s3Client)` inside `if S3Endpoint != ""` and `storage.s3.*` hot-reload listener; register `orgFeature.RegisterInUseChecker(codexFeature.IsOrgInUse)` and `agentFeature.RegisterEmbeddingChangeHook(codexFeature.ClearEmbeddings)`; start `startTrackedScheduler(&wg, runCtx, 5*time.Second, "codex_jobs", rc.logger, codexFeature.RunJobTick)` and call `codexFeature.Shutdown()` before `wg.Wait()`.

#### 17. `mise.toml` (Modify), `api/swagger.json` (Regenerate), `ui/app/shared/api/schema.d.ts` (Regenerate)
*   **Type / Scope**: OpenAPI Contract Pipeline
*   **Proposed Changes**: Append `internal/codex/handler,internal/codex/domain` to `swag init --v3.1 -d` in `mise.toml`, then run `mise run api`.

#### 18. Backend Unit & Integration Tests
*   `internal/codex/service/wikilink_test.go` (Create): Wikilink/tag parsing, code-fence exclusion, path validation, `path_norm`/`name_norm` normalization.
*   `internal/codex/service/ingest_test.go` (Create) & `internal/codex/service/mocks/mock_ingest_deps.go` (Generated via `//go:generate mockgen` in `ingest_test.go`): Circuit breakers (`MaxIterations`, `MaxPagesTouchedPerJob`, `MaxConsecutiveConflicts`), human-directive injection, SHA-256 dedup, and guarded `RollbackJob` (`409` on divergence/pruned).
*   `internal/codex/handler/handler_test.go` (Create): `testutil.ApiTestSuite` against ParadeDB covering `CanWriteCodex`, `paroki-admin` `403`, optimistic lock `409`, 40-revision prune, hybrid search + BM25 fallback, streaming `.zip` export, S3 `400`/`503` + plain-text fallback, and `ORG_IN_USE`/`REF_IN_USE`.
*   `internal/org/service/member_test.go` (Create): `CanWriteCodex` edge cases (`org:admin`, active `org_jabatan` in open current periode, closed periode, no current periode).
*   `internal/codex/EGM.md`, `internal/codex/domain/EGM.md`, `internal/codex/repo/EGM.md`, `internal/codex/service/EGM.md`, `internal/codex/handler/EGM.md` (Create): Co-located EGM contracts.

*   **Phase 2 Checkpoint**: `mise run mock && git diff --exit-code && mise run api && mise run qc:api`.

---

### Phase 3: Frontend UI Feature (`/codex/*`), Shared `SafeMarkdown` & E2E

#### 19. `ui/package.json` (Modify) & `ui/bun.lock` (Modify)
*   **Type / Scope**: Frontend Dependencies (`ui/`)
*   **Proposed Changes**: Add `@codemirror/state`, `@codemirror/view`, `@codemirror/lang-markdown`, `@codemirror/commands`, `@codemirror/language` strictly for lazy-loaded use on the edit route chunk.

#### 20. `ui/app/shared/components/SafeMarkdown.tsx` (Create), `ui/app/features/agent/components/SafeMarkdown.tsx` (Modify), `ui/app/shared/i18n/locales/id.ts` (Modify)
*   **Type / Scope**: Shared UI Primitives & i18n (`ui/app/shared/`)
*   **Proposed Changes**: Lift `SafeMarkdown` (and `safeUrlTransform`, no `rehype-raw`) to `ui/app/shared/components/SafeMarkdown.tsx` and re-export/import from `agent`; add `apps.codex.name`, `apps.codex.description`, and `codex.*` labels to `ui/app/shared/i18n/locales/id.ts`.

#### 21. `ui/app/features/codex/app.ts`, `routes.ts`, `model.ts` (Create)
*   **Type / Scope**: UI Feature Registration & Domain Model (`ui/app/features/codex`)
*   **Proposed Changes**:
    *   `app.ts`: Export `app: AppDef` (`id: "codex"`, `icon: "book-open"`, `to: "/codex"`, `order: 65`, visible to authenticated users; auto-discovered by `ui/app/apps.ts`).
    *   `routes.ts`: Register `/codex`, `/codex/:orgId`, `/codex/:orgId/pages/:pageId`, `/codex/:orgId/pages/:pageId/edit`, `/codex/:orgId/sources/new`, `/codex/:orgId/jobs`, `/codex/:orgId/lint` (auto-discovered by `ui/app/routes.ts`).
    *   `model.ts`: Virtual folder tree builder from `path`, wikilink/callout rendering helpers, and job status helpers.

#### 22. `ui/app/features/codex/api/{keys.ts,types.ts,errors.ts,queries.ts,actions.ts}` (Create)
*   **Type / Scope**: UI Feature Data Access (`ui/app/features/codex/api`)
*   **Proposed Changes**: TanStack Query key factory, `schema.d.ts` aliases, Bahasa Indonesia error code mappings for all `CODEX_*` errors, `useQuery` hooks, and `useMutation` hooks using `api`/`unwrap` from `~/shared/api/client`.

#### 23. UI Feature Components & Pages (Create)
*   `ui/app/features/codex/components/CodexMarkdownView.tsx` (Create): Thin wrapper over shared `SafeMarkdown` adding `[[wikilink]]` navigation, `#tag` badges, and Obsidian callouts.
*   `ui/app/features/codex/components/CodexEditor.tsx` (Create): Lazy-loaded CodeMirror 6 Markdown editor with `409` optimistic-lock conflict banner.
*   `ui/app/features/codex/components/FolderTree.tsx` (Create): Virtual folder tree sidebar built from `path`.
*   `ui/app/features/codex/components/RevisionDiff.tsx` (Create): Revision diff and per-page restore panel.
*   `ui/app/features/codex/pages/CodexHomePage.tsx` (Create): Org selector (`/codex`) querying caller's orgs via `POST /api/orgs/search`.
*   `ui/app/features/codex/pages/CodexOrgPage.tsx` (Create): Wiki home (`/codex/:orgId`) with folder tree, generated `index.md`, hybrid search, `.zip` export, and activity tab.
*   `ui/app/features/codex/pages/CodexPageDetailPage.tsx` (Create): Page reader (`/codex/:orgId/pages/:pageId`) with backlinks and revision history.
*   `ui/app/features/codex/pages/CodexPageEditPage.tsx` (Create): Full-page edit route (`/codex/:orgId/pages/:pageId/edit`) lazy-loading `CodexEditor`.
*   `ui/app/features/codex/pages/CodexSourceUploadPage.tsx` (Create): Raw source upload (`/codex/:orgId/sources/new`) with inline member-wide visibility banner.
*   `ui/app/features/codex/pages/CodexJobsPage.tsx` (Create): Ingest job log (`/codex/:orgId/jobs`) with per-job rollback button and conflict display.
*   `ui/app/features/codex/pages/CodexLintPage.tsx` (Create): Broken-link and orphan-page report (`/codex/:orgId/lint`).

#### 24. `ui/app/features/org/pages/OrgDetailPage.tsx` (Modify), `ui/app/features/codex/model.test.ts` (Create), `ui/app/features/codex/EGM.md` (Create)
*   **Type / Scope**: Cross-Feature Navigation, UI Tests & EGM Contract
*   **Proposed Changes**: Add a `<Link to={`/codex/${orgId}`}>` entry button in `OrgDetailPage.tsx` (zero imports from `~/features/codex`); add Bun unit tests in `model.test.ts`; document feature contract in `ui/app/features/codex/EGM.md`.

### Verification Plan

*   **Code Generation & Contracts**:
    *   `mise run ent` (regenerate Ent client from schemas 1–5)
    *   `mise run mock && git diff --exit-code` (regenerate mocks and fail on uncommitted diff)
    *   `mise run api` (regenerate `api/swagger.json` and `ui/app/shared/api/schema.d.ts`)
*   **Backend QC & Tests**:
    *   `go test -race ./internal/codex/... ./internal/org/... ./internal/agent/... ./internal/ref/...`
    *   `mise run qc:api` (`gofmt`, `go vet`, linter, `govulncheck`, full Go test suite against ParadeDB)
*   **Frontend QC & Bundle Check**:
    *   `biome check ui/app`
    *   `bun test --cwd ui --pass-with-no-tests`
    *   `mise run qc:ui` (lint, TypeScript typecheck, unit tests, and production SPA build)
    *   Inspect `ui/build/client/assets/` after build to verify `@codemirror/*` is emitted only in the lazy edit-route chunk and absent from the initial entry bundle.
*   **Manual E2E Verification**:
    *   Verify CUJ 1–6 against local ParadeDB with and without S3 configured (confirming `400` on binary upload when unconfigured, `503` when S3 stops post-boot, while plain-text uploads, wiki browse/edit, and `.zip` export remain operational).
    *   Open the exported `.zip` archive in Obsidian Desktop and verify valid YAML frontmatter, navigable `[[wikilinks]]`, and intact virtual folder hierarchy.

--------------------------------------------------------------------------------

*Drafted with EGM*
