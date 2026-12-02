# AI Agent (`agent`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The AI Agent (`agent`) feature provides an interactive parish AI assistant in the Web UI and Native Client for all authenticated Domus users via the full workspace (`/agent`, `/agent/sessions/:sessionId`) and the contextual Collapsible Bottom Chat Dock (`AgentBottomDock.tsx` in `AppShell.tsx`). Super Admins manage LLM Provider credentials (`gemini`, `anthropic`, `openai`, `openrouter`) at `/settings/system/ai-provider`, plus model routing (`agent.model.*`) and persona prompts (`agent.prompt.*`) at `/settings/system/ai-agent`.

## The Problem

Parish staff and parishioners navigate multiple domain modules (events, liturgy schedules, hymn catalogs, clergy directories, parishioner registries, organizations, and reference lookups) to complete routine administrative and pastoral tasks. Performing cross-module queries, drafting schedules, or extracting data from scanned identity documents and PDF sheet music requires manual context switching and repetitive data entry.

To solve this, Domus integrates an Eino-based multi-agent supervisor architecture (**Gabriel**) that delegates domain queries in parallel to five specialist sub-agents (**Mikael**, **Rafael**, **Yosef**, **Gregorius**, **Sesilia**) over an in-process MCP bridge, backed by ParadeDB hybrid RAG long-term user memory (`agent_memories`), S3 multimodal attachments, and cross-feature AI Vision facades (`ExtractIdentityDocument`, `ExtractCantusPartitur`).

## Goals

*   Allow Super Admins to manage `AgentProvider` credentials (encrypted with AES-256-GCM via `internal/platform/crypt`), sync upstream model catalogs (`DiscoverModels`), configure per-agent model routing (`agent.model.*`), and customize persona prompts (`agent.prompt.*`).
*   Orchestrate multi-agent conversations using Eino (`cloudwego/eino` + `eino/adk` + `eino-ext`) with **Gabriel** (Front Desk / Supervisor) delegating in parallel (*Flat Supervisor*) to **Mikael**, **Rafael**, **Yosef**, **Gregorius**, and **Sesilia** through an in-process `*mcp.ClientSession` adapter that enforces caller `UserContext`, Casbin, and tenant isolation.
*   Provide SSE streaming chat (`POST /api/agent/chat`), readiness status (`GET /api/agent/status`), session management, and internal UI tools (`agent_remember`, `agent_forget`, `agent_ask_user`, `agent_navigate`) plus Eino Skill Middleware (`internal/agent/skills/user-onboarding/SKILL.md`).
*   Persist full conversation traces (`agent_sessions`, `agent_messages`) and long-term user memory (`agent_memories`) with ParadeDB hybrid RAG (`pg_search` BM25 + `pgvector` `halfvec(768)` RRF `k=60`, with automatic BM25-only fallback) and asynchronous post-turn extraction.
*   Support multimodal chat attachments (`POST /api/agent/files/upload` to S3) and expose cross-feature AI Vision facades (`ExtractIdentityDocument` for `user`, `ExtractCantusPartitur` for `cantus`).

## Non-Goals

*   External channel integrations (Telegram Bot and GOWA WhatsApp) — deferred beyond Web MVP.
*   Manual multi-persona selector in the UI (users always enter via **Gabriel**).
*   Generic parish document RAG table (`agent_documents`); domain lookups remain routed through each feature's MCP tools.
*   Frontend AI SDK libraries (`@ai-sdk/react` is not used).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Super Admin Configures LLM Providers and Agent Routing

*   **Given**: An authenticated `user:super-admin` navigates to `/settings/system/ai-provider` and `/settings/system/ai-agent`.
*   **When**: The admin creates or updates an `AgentProvider` (`gemini`, `anthropic`, `openai`, or `openrouter`), runs `POST /api/agent/providers/:providerId/sync-models`, and sets `agent.model.gabriel` (plus optional specialist, `memory_extractor`, `vision`, and `embedding` models and `agent.prompt.*` overrides).
*   **Then**: The API key is stored encrypted (`"enc:v1:..."`) and never returned in plaintext, upstream models are cached in `agent_providers.models`, `GET /api/agent/status` returns `{ enabled: true }`, and deleting a provider referenced by any `agent.model.*` setting is rejected with `409 AGENT_PROVIDER_IN_USE`.

### CUJ 2: Parishioner Runs Multi-Agent Streaming Chat and UI Actions

*   **Given**: An authenticated `user:user` with an active `paroki` opens `/agent`, `/agent/sessions/:sessionId`, or the Collapsible Bottom Chat Dock (`AgentBottomDock.tsx`), optionally attaching files uploaded via `POST /api/agent/files/upload`.
*   **When**: The user submits a message to `POST /api/agent/chat` (including `pageContext: { path, title }` when using the dock).
*   **Then**: The server validates inputs and acquires the in-memory session lock before opening the SSE stream, injects parish timezone/time/entity context and retrieved memories via `BuildGenModelInput`, routes tool calls via **Gabriel** and specialist sub-agents over in-process MCP, streams `session`, `agent_transfer`, `token`, `tool_start`, `tool_end`, `question`, `navigate`, and `done` events, persists full traces to `agent_messages`, and updates the URL on `session`.

### CUJ 3: Long-Term User Memory Recall and Management

*   **Given**: An authenticated `user:user` has an active `paroki` and prior chat turns or manual memory entries.
*   **When**: The user chats with **Gabriel** (triggering `PrepareChat` preference loading, hybrid RRF/BM25 search, `agent_remember`/`agent_forget`, and async post-turn extraction) or visits `/agent/memories`, `/agent/memories/new`, and `/agent/memories/:memoryId/edit`.
*   **Then**: Memories remain strictly isolated to `(paroki_id, user_id)`, hybrid RRF search falls back automatically to BM25-only when 768d embeddings are disabled or unavailable, and CRUD operations via `/api/agent/memories*` recompute embeddings when `agent.model.embedding` is configured.

### CUJ 4: Cross-Feature AI Vision Extraction

*   **Given**: `agent.model.vision` (or fallback `agent.model.gabriel`) is configured and wired into `user` and `cantus` in `cmd/domus/serve.go`.
*   **When**: `user` calls `ExtractIdentityDocument` or `cantus` calls `ExtractCantusPartitur` with document/PDF input.
*   **Then**: The `agent` vision facade invokes the configured multimodal LLM and returns structured `user.IdentityExtraction` or `cantus.PartiturExtractOutput`, mapping upstream provider failures to 4xx errors (`422 VERIFY_EXTRACTION_FAILED` on identity extraction failure).

## Technical Plan (Architecture)

### High-Level Architecture

```text
Web UI / Native Client (/agent, /agent/sessions/:id, AgentBottomDock, /settings/system/ai-*)
  │  HTTP JSON + SSE (POST /api/agent/chat)
  ▼
internal/agent/handler/handler.go (AuthenticateMiddleware + RequireAuth [+ RequireTenant])
  │
  ▼
internal/agent/service/
  ├── PrepareChat -> Session Lock -> ExecuteChatStream (Eino adk.NewRunner, EnableStreaming: true)
  │     └── Gabriel (Flat Supervisor, MaxIterations: 8, patchtoolcalls, skill middleware)
  │           ├── Internal UI Tools: agent_remember, agent_forget, agent_ask_user, agent_navigate
  │           ├── Mikael    -> event_*
  │           ├── Rafael    -> org_*, ref_*, tenant_*, user_*, klerus_*
  │           ├── Yosef     -> umat_* + shared read-only territorial tools
  │           ├── Gregorius -> liturgi_* (except liturgi_set_lagu)
  │           └── Sesilia   -> cantus_* + liturgi_list_misa/liturgi_set_lagu
  │                   │
  │                   ▼ In-Process MCP Bridge (mcpx.ConnectInMemory -> *mcp.ClientSession)
  │                 Domus Feature MCP Servers (full UserContext + Casbin + Tenant isolation)
  ├── Hybrid RAG Memory (agent_memories: ParadeDB BM25 + pgvector halfvec(768) RRF k=60)
  ├── Async Post-Turn Memory Extractor (agent.model.memory_extractor)
  ├── S3 Attachment Upload (s3x.Client, hot-reloaded via storage.s3.*)
  └── Vision Facades (ExtractIdentityDocument, ExtractCantusPartitur)
```

### Data Model & State

#### `agent_providers` (`ent/schema/agent_provider.go`)

Mixins: `IDMixin`, `AuditMixin` (hard-delete).

| Field (DB / JSON) | Type | Constraints / Default |
| --- | --- | --- |
| `name` / `name` | `string` | `NotEmpty()` |
| `description` / `description` | `string` | Default `""` |
| `provider` / `provider` | `enum` | `gemini` \| `anthropic` \| `openai` \| `openrouter` |
| `api_key` / *(never exposed)* | `string` | `NotEmpty()`, encrypted via `crypt.Cipher` (`"enc:v1:..."`) |
| `base_url` / `baseUrl` | `string` | Default `""` |
| `models` / `models` | `JSON []AgentProviderModel` | Default `[]`; item: `{ id, name, capabilities? }` |

#### `agent_sessions` (`ent/schema/agent_session.go`)

Mixins: `IDMixin`, `AuditMixin`, `SoftDeleteMixin` (Primary Entity G1/G2).

| Field (DB / JSON) | Type | Constraints / Default |
| --- | --- | --- |
| `paroki_id` / `parokiId` | `uuid.UUID` | Required |
| `user_id` / `userId` | `uuid.UUID` | Required |
| `title` / `title` | `string` | Default `"Percakapan Baru"` |
| `provider_id` / `providerId` | `*uuid.UUID` | Optional, nillable (per-session Gabriel model override) |
| `model_id` / `modelId` | `*string` | Optional, nillable |
| `last_message_at` / `lastMessageAt` | `time.Time` | Default `time.Now().UTC()` |

*   **Edges:** `messages` -> `AgentMessage` (intra-feature).
*   **Indexes:** `(paroki_id, user_id, last_message_at)`.

#### `agent_messages` (`ent/schema/agent_message.go`)

Mixins: `IDMixin`, `AuditMixin` (Child Entity G1).

| Field (DB / JSON) | Type | Constraints / Default |
| --- | --- | --- |
| `session_id` / `sessionId` | `uuid.UUID` | Required, edge `session` -> `AgentSession` |
| `paroki_id` / `parokiId` | `uuid.UUID` | Required |
| `user_id` / `userId` | `uuid.UUID` | Required |
| `agent_name` / `agentName` | `string` | Default `"gabriel"` (`gabriel` \| `mikael` \| `rafael` \| `yosef` \| `gregorius` \| `sesilia`) |
| `role` / `role` | `enum` | `user` \| `assistant` \| `tool` |
| `content` / `content` | `text` | Default `""` |
| `tool_calls` / `toolCalls` | `JSON []ToolCallRecord` | Optional (`{ id, name, arguments? }`) |
| `tool_call_id` / `toolCallId` | `*string` | Optional, nillable (required for `role = "tool"`) |
| `tool_name` / `toolName` | `*string` | Optional, nillable |
| `meta` / `meta` | `JSON map[string]any` | Optional (`attachments`, `question`, `navigation`) |

*   **Indexes:** `(session_id, created_at)`, `(paroki_id, user_id, created_at)`.

#### `agent_memories` (`ent/schema/agent_memory.go` + custom Atlas SQL)

Mixins: `IDMixin`, `AuditMixin` (Hard Delete G1/G2).

| Field (DB / JSON) | Type | Constraints / Default |
| --- | --- | --- |
| `paroki_id` / `parokiId` | `uuid.UUID` | Required |
| `user_id` / `userId` | `uuid.UUID` | Required |
| `category` / `category` | `enum` | `preference` \| `fact` \| `context`, default `fact` |
| `content` / `content` | `text` | `NotEmpty()` (max `2,000` characters) |
| `source_session_id` / `sourceSessionId` | `*uuid.UUID` | Optional, nillable |
| `embedding` *(custom SQL)* | `halfvec(768) NULL` | Outside Ent schema; accessed via `*sql.DB` (`agent.WithSQLDB`) |

*   **Indexes:**
    *   Ent B-tree: `(paroki_id, user_id, created_at)`.
    *   ParadeDB BM25 (custom SQL): `USING bm25 (id, content, category, paroki_id, user_id) WITH (key_field = 'id')`.
    *   pgvector HNSW (custom SQL): `USING hnsw (embedding halfvec_cosine_ops) WITH (m = 16, ef_construction = 64) WHERE embedding IS NOT NULL`.
*   **Anti-Drift & Test Harness:** `atlas.hcl` prevents `atlas migrate diff` from dropping the `embedding` column and ParadeDB indexes; `agent.EnsureMemorySearchSchema(ctx, sqlDB)` provides idempotent DDL for `testutil.NewEntClientWithDB`.

### HTTP Endpoints (`internal/agent/handler/handler.go`)

All endpoints under `/api/agent` pass through `AuthenticateMiddleware` + `RequireAuth`.

| Method & Path | Middleware / Authz | Status | Contract Summary |
| --- | --- | --- | --- |
| `GET /api/agent/status` | `RequireAuth` (no `RequireTenant`) | `200` | Returns `AgentStatusResponse` (`{ enabled: bool }`) indicating whether `agent.model.gabriel` and its provider are ready. |
| `GET /api/agent/providers` | `agent:providers` (`read`, `"*"`) | `200` | Lists `AgentProviderResponse` (`hasApiKey`, `apiKeyMasked`, never plaintext key). |
| `POST /api/agent/providers` | `agent:providers` (`write`, `"*"`) | `201` | Creates a provider + best-effort model catalog auto-sync. |
| `PATCH /api/agent/providers/:providerId` | `agent:providers` (`write`, `"*"`) | `200` | Updates a provider + re-syncs models if credentials changed. |
| `DELETE /api/agent/providers/:providerId` | `agent:providers` (`write`, `"*"`) | `204` | Deletes a provider (`409 AGENT_PROVIDER_IN_USE` if referenced by `agent.model.*`). |
| `POST /api/agent/providers/:providerId/sync-models` | `agent:providers` (`write`, `"*"`) | `200` | Syncs the model catalog from the upstream provider (`SyncProviderModelsResponse`). |
| `POST /api/agent/files/upload` | `RequireTenant` + `agent:chat` (`write`) | `201` | Uploads `multipart/form-data` attachment (`file`, max `20 MiB`) to S3 `agent/<paroki_id>/<user_id>/<yyyy>/<mm>/<uuid>-<filename>`; returns `UploadAgentFileResponse` (`filename`, `mimeType`, `sizeBytes`, `s3Key`, `viewUrl`, `downloadUrl`). |
| `POST /api/agent/chat` | `RequireTenant` + `agent:chat` (`write`) | `200` SSE | Request `ChatRequest`: `{ sessionId?, message, attachments?: []ChatAttachmentInput, retry?: bool, pageContext?: { path, title? } }`. `ChatAttachmentInput` accepts only `{ filename, mimeType, sizeBytes, s3Key }` (`decodeStrictJSON` rejects unknown fields). Responds with `text/event-stream`. |
| `POST /api/agent/sessions/search` | `RequireTenant` + `agent:chat` (`read`) | `200` | Lists caller's `(paroki_id, user_id)` sessions with cursor pagination (default `-lastMessageAt`). |
| `GET /api/agent/sessions/:sessionId` | `RequireTenant` + `agent:chat` (`read`) | `200` | Session details + chronological message history (`agentName`, `toolCalls`, `toolCallId`, `toolName`, `meta`). |
| `PATCH /api/agent/sessions/:sessionId` | `RequireTenant` + `agent:chat` (`write`) | `200` | Updates `title` or overrides `providerId`/`modelId` (pass `""` to clear back to `NULL`). |
| `DELETE /api/agent/sessions/:sessionId` | `RequireTenant` + `agent:chat` (`write`) | `204` | Soft-deletes session (`deleted_at = NOW()`). |
| `POST /api/agent/memories/search` | `RequireTenant` + `agent:chat` (`read`) | `200` | Searches/lists `(paroki_id, user_id)` `agent_memories`: filters by `category`, uses `(createdAt, id)` cursor when `q == ""`, or RRF/BM25 scoring (max `limit` `100`, `hasMore: false`) when `q != ""`. |
| `POST /api/agent/memories` | `RequireTenant` + `agent:chat` (`write`) | `201` | Manually creates a memory (`content` max `2,000` chars, `category`) + computes 768d embedding if enabled. |
| `PATCH /api/agent/memories/:memoryId` | `RequireTenant` + `agent:chat` (`write`) | `200` | Updates `content`/`category` + recomputes 768d embedding if enabled. |
| `DELETE /api/agent/memories/:memoryId` | `RequireTenant` + `agent:chat` (`write`) | `204` | Hard-deletes a specific memory. |

### SSE Stream Events (`POST /api/agent/chat`)

Headers: `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no`. Comment keepalive `: ping\n\n` every `15s`.

*   `session`: `{ sessionId, title, isNew }`
*   `agent_transfer`: `{ from, to }`
*   `token`: `{ agent, delta }` (only supervisor `"gabriel"` / root emits user-facing tokens)
*   `tool_start`: `{ agent, toolCallId, toolName, args }`
*   `tool_end`: `{ agent, toolCallId, toolName, isError, output }` (`output` truncated to max `2,000` runes)
*   `question`: `{ question, options: [{ label, value, description? }], multiSelect, allowCustom }`
*   `navigate`: `{ path, label, description?, autoRedirect }`
*   `done`: `{ sessionId, messageId, agent }`
*   `error`: `{ code, message }`

### Multi-Agent MCP Tool Routing (`internal/agent/service/mcp_bridge.go`)

Per-sub-agent tool mappings are defined as Go constants (never hardcoded in DB prompts):

*   **Gabriel (Supervisor):** internal tools (`agent_remember`, `agent_forget`, `agent_ask_user`, `agent_navigate`) + `skill` middleware + 5 sub-agent wrappers (`adk.NewAgentTool`, `EmitInternalEvents: true`). `GabrielAllowedMCPTools` is empty.
*   **Mikael (`mikael`):** `event_` prefix (`event_list`, `event_get`, `event_create`, `event_update`, `event_rsvp`, `event_list_rsvps`).
*   **Rafael (`rafael`):** `org_`, `ref_`, `tenant_`, `user_`, `klerus_` prefixes.
*   **Yosef (`yosef`):** `umat_` prefix + shared read-only territorial tools (`ref_get_paroki`, `ref_list_wilayah`, `ref_list_lingkungan`, `tenant_get_current`, `tenant_list_wilayah`, `tenant_list_lingkungan`).
*   **Gregorius (`gregorius`):** `liturgi_` prefix excluding `liturgi_set_lagu` (`liturgi_list_misa`, `liturgi_list_tugas`, `liturgi_create_misa`, `liturgi_update_misa`, `liturgi_set_petugas`, `liturgi_respond_tugas`, `liturgi_approve_pengganti`).
    *   Personal duty queries use `liturgi_list_tugas` and responses use `liturgi_respond_tugas`; when declining with a named substitute, Gabriel delegates candidate lookup to Rafael (`org_list_members` with `bidangOrgId`) and confirms with the user before submitting.
*   **Sesilia (`sesilia`):** `cantus_` prefix (`cantus_search`, `cantus_get`, `cantus_extract_pdf`, `cantus_create`, `cantus_update`, `cantus_delete`) + shared (`liturgi_list_misa`, `liturgi_set_lagu`).

### Go Facade (`internal/agent/agent.go`)

*   Re-exported permissions: `PermProviders` (`"agent:providers"`), `PermChat` (`"agent:chat"`).
*   Constructor & options: `New(drivers, logger, opts...)` with `WithDB`, `WithSQLDB`, `WithUsers`, `WithCipher`, `WithSettings`.
*   Lifecycle & wiring: `Register(api)`, `RegisterPermissions(ctx, e)`, `RegisterSettings(s)`, `SetMCPServer(s)`, `MCPServer()`, `SetS3Client(c *s3x.Client)`, `SetChatModelFactory(fn)`, `SQLDB()`, `Drivers()`, `EnsureMemorySearchSchema(ctx, sqlDB)`.
*   Cross-feature AI Vision facades:
    *   `ExtractIdentityDocument(ctx, user.IdentityExtractInput) (user.IdentityExtraction, error)`
    *   `ExtractCantusPartitur(ctx, cantus.PartiturExtractInput) (cantus.PartiturExtractOutput, error)`

### Runtime Settings (`internal/agent/settings.go`)

Registered via `RegisterSettings(s *setting.Store)`:

*   **Model Routing (`AI Agent — Model Routing`, format `<providerUUID>:<modelId>`):**
    *   `agent.model.gabriel` (required to enable chat)
    *   `agent.model.mikael`, `agent.model.rafael`, `agent.model.yosef`, `agent.model.gregorius`, `agent.model.sesilia`, `agent.model.memory_extractor`, `agent.model.vision` (optional, falls back to `agent.model.gabriel`)
    *   `agent.model.embedding` (optional 768-dimensional model; empty = BM25-only)
*   **Persona Prompts (`AI Agent — Persona Prompts`, `Multiline: true`, defaults from `//go:embed` `internal/agent/prompts/*.md`):**
    *   `agent.prompt.gabriel`, `agent.prompt.mikael`, `agent.prompt.rafael`, `agent.prompt.yosef`, `agent.prompt.gregorius`, `agent.prompt.sesilia`, `agent.prompt.memory_extractor`
*   **S3 Hot-Reload Listener:** `OnChange` reads the 6 `storage.s3.*` keys (`endpoint`, `region`, `bucket`, `access_key_id`, `secret_access_key`, `public_base_url`) and calls `f.SetS3Client(client)` (or `nil` if empty/partial; S3 validation is owned by `cantus`/`event`).

### UI Routes (`ui/app/features/agent/routes.ts` & Settings)

*   `/agent` (`AgentPage.tsx`) — new chat workspace.
*   `/agent/sessions/:sessionId` (`AgentSessionPage.tsx`) — specific session chat workspace (URL synced when SSE `session` event arrives).
*   `/agent/memories` (`AgentMemoriesPage.tsx`) — user memory list & search (replaces drawer).
*   `/agent/memories/new` & `/agent/memories/:memoryId/edit` (`AgentMemoryFormPage.tsx`) — create & edit memory.
*   `/settings/system/ai-provider` (+ `/new`, `/:id`) (`AIProviderPage.tsx`) — LLM Provider CRUD & Sync Models.
*   `/settings/system/ai-agent` (`AIAgentPage.tsx`) — model routing & persona prompt configuration.
*   **Global Bottom Chat Dock (`AgentBottomDock.tsx` in `AppShell.tsx`):** rendered on all non-`/agent*` routes when `me?.activeParokiId` is active, stores `activeSessionId` per `paroki` in `localStorage` (`domus:agent:dockSession:<parokiId>`), and sends `pageContext: { path, title }`.
*   **Safe Markdown & Dialogs:** Frontend uses `react-markdown` + `remark-gfm` without `rehype-raw`; internal `/...` links render via React Router `<Link>`. Session delete confirmation uses `ConfirmDialog`. `ChatComposer.tsx` and `ChatTimeline.tsx` wire file upload and attachment rendering.

### Behavior, Invariants & Side Effects

1.  **Casbin & Tenant Isolation:**
    *   `agent:providers` (`read`/`write` on domain `"*"`) is restricted to `user:super-admin`.
    *   `agent:chat` (`read`/`write` on domain `"*"`) is granted to `user:user`; all chat, file upload, session, and memory endpoints enforce `RequireTenant` and filter strictly to the caller's `(paroki_id, user_id)` (`deleted_at IS NULL` for `agent_sessions`).
    *   `GET /api/agent/status` requires only `RequireAuth` (without `RequireTenant`) so `/onboarding` can check AI readiness before the user finishes selecting a `paroki`.
2.  **Pre-Stream Validation & Session Locking (`PrepareChat` -> `ExecuteChatStream`):**
    *   All validation (`message` max `16,000` chars, `attachments` max `5` items validated for prefix `agent/<paroki_id>/<user_id>/` and no `..`, `agent.model.gabriel` readiness, session ownership) and `authx.Principal` extraction complete before `c.SendStreamWriter`.
    *   An in-memory `sessionId` lock rejects concurrent requests on the same session with `409 AGENT_SESSION_BUSY` (waiting for completion if the session is currently `cancelling`), and releases in the outermost `defer` **after** message persistence finishes.
    *   When `req.Retry == true` and the session's last message has `role == "user"` with identical content, `SkipAppendUser = true` prevents duplicating the `user` message in the DB.
3.  **Eino Runner, Streaming & Cancellation:**
    *   Uses classic `*schema.Message` (`model.ToolCallingChatModel`), `patchtoolcalls.New` first in `Handlers`, `skill.NewMiddleware` on **Gabriel**, `MaxIterations: 8` (Gabriel) and `6` (sub-agents), and `adk.NewRunner(..., EnableStreaming: true)`.
    *   Closes every stream chunk (`defer mv.MessageStream.Close()`) and in-memory MCP client (`defer clientSession.Close()`).
    *   Turn timeout is `chatTurnTimeout = 3m`. Client disconnect (`w.Flush()` error) triggers `adk.WithCancel()` (`CancelAfterToolCalls`, `3s` timeout, `WithRecursive()`): partial `assistant` text is discarded, while completed `tool` cycles are still persisted.
4.  **Dual Representation & Prompt Assembly:**
    *   `agent_messages` stores full `user`, `assistant`, and `tool` messages for audit/UI. `ProjectHistory` projects a sliding window (default 40 messages) into clean `user` <-> `assistant` pairs (merging consecutive `user` messages) to prevent Gemini `missing thought_signature` errors and cross-provider tool declaration conflicts.
    *   `BuildGenModelInput` assembles a two-layer system message (static persona text + `Runtime Context` block: `UserName`, `UserTimezone`, `ParokiName`, `ParokiTimezone` from `tenants.timezone` falling back to `"Asia/Makassar"`, `UserRoles`, parish-offset `CurrentTime` + weekday name, `PageContext` with active entity resolution for `/org/:id`, `/event/:id`, `/liturgi/:id`, `/umat/keluarga/:id`, `/umat/:id`, `/cantus/:id`, mandatory Indonesian language rule, timezone rules, and `RetrievedMemories`).
5.  **Internal UI Tools (`internal/agent/service/ui_tools.go`):**
    *   `agent_ask_user`: 2-6 options (`label` max 80 chars), emits SSE `question`, saves to `agent_messages.meta.question` (falling back to `content = question` if text is empty), stateless per turn without checkpoint interrupts.
    *   `agent_navigate`: validates a safe relative path (`/` without `//`, `://`, or control chars) against the prefix whitelist: `/`, `/org`, `/event`, `/umat`, `/liturgi`, `/cantus`, `/klerus`, `/me`, `/users`, `/settings`. Emits SSE `navigate` and saves to `agent_messages.meta.navigation`.
6.  **Hybrid RAG Memory & Async Extractor:**
    *   `PrepareChat` always loads up to `5` most recent `category = "preference"` memories owned by `(paroki_id, user_id)` (deduplicated against `Q: msg` search results).
    *   When `agent.model.embedding` is configured (768d: `OutputDimensionality = 768` for Gemini, `Dimensions = 768` for OpenAI/OpenRouter), search runs RRF (`k=60`) over BM25 (`paradedb.match`) and `halfvec(768)` HNSW cosine similarity. If empty, failed, or dimension != 768, it automatically falls back to BM25-only.
    *   Changing `agent.model.embedding` in `OnChange` executes `UPDATE "agent_memories" SET "embedding" = NULL` only when `initialized && prevEmbeddingModel != "" && prevEmbeddingModel != nextEmbedding`.
    *   A bounded async worker extracts post-turn facts/preferences using `agent.model.memory_extractor`; failures are logged via `slog.Warn`.
7.  **Side Effects & Guards:**
    *   `DELETE /api/agent/providers/:providerId` is rejected with `409 AGENT_PROVIDER_IN_USE` if `providerId` is bound to any `agent.model.*` setting.
    *   `HasParokiChildren` in `internal/ref/repo/paroki.go` checks `AgentSession` (`deleted_at IS NULL`) and `AgentMemory` to block parish deletion (`409 REF_IN_USE`).
    *   Uploaded files are stored under S3 prefix `agent/<paroki_id>/<user_id>/<yyyy>/<mm>/<uuid>-<sanitized_filename>` (MIME whitelist: PDF, JPEG/PNG/WebP, TXT/MD/CSV; max `20 MiB`).
    *   Anti-circular Vision hooks: `agent.ExtractIdentityDocument` and `agent.ExtractCantusPartitur` are injected into `user` and `cantus` in `cmd/domus/serve.go`.

### Errors & Edge Cases

| HTTP | Domain Code | Sentinel / Condition |
| --- | --- | --- |
| `400` | `BAD_REQUEST` | Invalid JSON body or unknown fields (`decodeStrictJSON`). |
| `400` | `TENANT_REQUIRED` | Tenant-scoped endpoint called without an active `paroki`. |
| `400` | `AGENT_PROVIDER_UNAVAILABLE` | `ErrProviderUnavailable` — `agent.model.gabriel` not configured, empty API key, or provider unreachable. |
| `400` | `AGENT_PROVIDER_AUTH_FAILED` | `ErrProviderAuthFailed` — upstream provider returned `401`/`403` (also propagated from `SyncProviderModels`). |
| `400` | `AGENT_PROVIDER_REQUEST_INVALID` | `ErrProviderRequestInvalid` — payload/parameters rejected upstream (`400`/`422`). |
| `400` | `AGENT_PROVIDER_OVERLOADED` | `ErrProviderOverloaded` — upstream provider `5xx` / overload. |
| `400` | `AGENT_S3_UNAVAILABLE` | `ErrS3Unavailable` — S3 not configured during `POST /api/agent/files/upload`. |
| `403` | `FORBIDDEN` | Caller lacks Casbin permission (`agent:providers` / `agent:chat`) or attachment `s3Key` does not belong to `(paroki_id, user_id)`. |
| `404` | `AGENT_PROVIDER_NOT_FOUND` | `ErrProviderNotFound`. |
| `404` | `AGENT_SESSION_NOT_FOUND` | `ErrSessionNotFound` (including another user/paroki's session or soft-deleted session). |
| `404` | `AGENT_MEMORY_NOT_FOUND` | `ErrMemoryNotFound` (including another user/paroki's memory). |
| `409` | `AGENT_PROVIDER_IN_USE` | `ErrProviderInUse` — provider is still bound to an `agent.model.*` setting. |
| `409` | `AGENT_SESSION_BUSY` | `ErrSessionBusy` — session is currently processing an active streaming turn. |
| `422` | `VALIDATION_ERROR` | Empty `message` with no `attachments`, `message > 16,000` chars, `content > 2,000` chars, `attachments > 5`, file `> 20 MiB`, disallowed MIME type, or `s3Key` containing `..`. |
| `422` | `VERIFY_EXTRACTION_FAILED` | `ErrVerifyExtractionFailed` — identity document extraction failed. |
| `429` | `AGENT_PROVIDER_RATE_LIMITED` | `ErrProviderRateLimited` — upstream provider quota/rate limit exceeded. |

### Dependencies

*   Platform: `internal/platform/{authx,authz,crypt,errx,httpx,mcpx,s3x,setting}`.
*   Features: `internal/user` (auth middleware, `UserContext`, `IdentityExtractInput`/`IdentityExtraction`), `internal/cantus` (`PartiturExtractInput`/`PartiturExtractOutput`), `internal/ref` (`HasParokiChildren` delete guard), plus MCP tools from `event`, `org`, `ref`, `tenant`, `user`, `umat`, `klerus`, `liturgi`, `cantus`.

## Alternatives Considered

### Alternative A: Eino `AgenticModel` (`*schema.AgenticMessage`) Instead of Classic `*schema.Message`

*   **Pros**: Unified agentic message abstraction across future providers.
*   **Cons**: `anthropic` and `openrouter` drivers do not yet support `*schema.AgenticMessage`, blocking multi-provider routing.
*   **Reason for Rejection**: Rejected by author: classic `*schema.Message` (`model.ToolCallingChatModel`) is required for full support across `gemini`, `anthropic`, `openai`, and `openrouter`.

### Alternative B: Separate `mark3labs/mcp-go` Client Library for Tool Bridging

*   **Pros**: Out-of-the-box Eino MCP wrapper availability.
*   **Cons**: Introduces a duplicate MCP SDK dependency alongside `github.com/modelcontextprotocol/go-sdk/mcp` and risks bypassing `user.UserContext(ctx)` and Casbin/tenant isolation.
*   **Reason for Rejection**: Rejected by author: using `mcpx.ConnectInMemory` directly over the official `github.com/modelcontextprotocol/go-sdk/mcp` SDK avoids duplicate dependencies and guarantees zero authorization bypasses.

### Alternative C: Assembling Admin Prompt Overrides in `ChatModelAgentConfig.Instruction`

*   **Pros**: Fewer lines of prompt assembly code.
*   **Cons**: Eino parses `{...}` braces in `Instruction` as f-string template placeholders, causing runtime failures when admin-authored prompts contain literal braces.
*   **Reason for Rejection**: Rejected by author: assembling `agent.prompt.*` overrides inside `BuildGenModelInput` prevents unintended template interpolation.

### Alternative D: Propagating Upstream LLM Errors as HTTP 5xx

*   **Pros**: Mirrors upstream HTTP 5xx status codes directly.
*   **Cons**: Triggers false 5xx alerts in `sentryMiddleware` whenever external LLM providers rate-limit or experience transient overload.
*   **Reason for Rejection**: Rejected by author: all upstream LLM failures map to 4xx (`400` / `429`) so `sentryMiddleware` does not fire false server-error alerts.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**:
    *   `agent_providers.api_key` is encrypted at rest with AES-256-GCM (`crypt.Cipher`, `"enc:v1:..."`) and never exposed in API responses (`hasApiKey`, `apiKeyMasked` only).
    *   All chat, session, attachment, and memory queries strictly filter by `(paroki_id, user_id)`. Attachment `s3Key` validation enforces prefix ownership and rejects `..` traversal.
    *   Frontend markdown rendering disables raw HTML (`react-markdown` + `remark-gfm` without `rehype-raw`), and `agent_navigate` enforces a relative-path prefix whitelist.
*   **Performance & Latency**:
    *   SSE streams emit `: ping\n\n` every `15s`, cap turns at `chatTurnTimeout = 3m`, cap iterations (`MaxIterations: 8` for Gabriel, `6` for sub-agents), and truncate `tool_end.output` to `2,000` runes.
    *   `ProjectHistory` bounds LLM prompt context to a 40-message sliding window, while ParadeDB BM25 + HNSW (`m = 16, ef_construction = 64`) accelerates memory retrieval.
*   **Rollout & Rollback**:
    *   Feature availability is gated dynamically by `agent.model.gabriel` readiness (`GET /api/agent/status`). Clearing `agent.model.embedding` falls back cleanly to BM25-only without breaking chat. `atlas.hcl` protects custom `embedding` and ParadeDB indexes during schema migrations.

--------------------------------------------------------------------------------

### Additional Resources

*   [Engineering Governance Manual](../../EGM.md)
*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [User (`user`)](./user.md)
*   [Reference (`ref`)](./ref.md)
*   [Tenant (`tenant`)](./tenant.md)
*   [Organization (`org`)](./org.md)
*   [Event (`event`)](./event.md)
*   [Cantus (`cantus`)](./cantus.md)
*   [Liturgi (`liturgi`)](./liturgi.md)
*   [Data Umat (`umat`)](./umat.md)
*   [Klerus (`klerus`)](./klerus.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/{agent_provider,agent_session,agent_message,agent_memory}.go` (Implemented)

*   **Type / Scope**: Ent Go Schemas & Atlas Custom SQL
*   **Proposed Changes**: Define `AgentProvider`, `AgentSession` (with `SoftDeleteMixin`), `AgentMessage`, and `AgentMemory` tables, edges, and indexes, alongside `atlas.hcl` anti-drift configuration and `EnsureMemorySearchSchema` for `halfvec(768)` and ParadeDB BM25/HNSW indexes.

#### 2. `internal/agent/{agent.go,providers.go,settings.go}` (Implemented)

*   **Type / Scope**: Go Feature Facade & Runtime Settings
*   **Proposed Changes**: Export permissions (`PermProviders`, `PermChat`), feature lifecycle (`New`, `Register`, `RegisterPermissions`, `RegisterSettings`, `SetMCPServer`, `SetS3Client`, `SetChatModelFactory`), S3 hot-reload listener, and Vision facades (`ExtractIdentityDocument`, `ExtractCantusPartitur`).

#### 3. `internal/agent/{domain,driver,handler,repo,service,prompts,skills}/` (Implemented)

*   **Type / Scope**: Go Backend Feature Layers
*   **Proposed Changes**: Implement HTTP endpoints and SSE streaming (`handler.go`), provider drivers (`gemini`, `anthropic`, `openai`, `openrouter`), Eino flat supervisor orchestration (`Gabriel` + 5 sub-agents), in-process MCP bridge (`mcp_bridge.go`), internal UI tools (`ui_tools.go`), hybrid RAG memory + async extractor, embedded persona prompts (`prompts/*.md`), and embedded onboarding skill (`skills/user-onboarding/SKILL.md`).

#### 4. `ui/app/features/agent/{routes.ts,model.ts,api/,components/,pages/}` (Implemented)

*   **Type / Scope**: React TypeScript Frontend Feature
*   **Proposed Changes**: Implement `/agent`, `/agent/sessions/:sessionId`, `/agent/memories`, `/agent/memories/new`, `/agent/memories/:memoryId/edit`, `AgentBottomDock.tsx`, `ChatComposer.tsx`, `ChatTimeline.tsx`, SSE client with `AbortController`, and safe markdown rendering.

#### 5. `ui/app/features/settings/pages/{AIProviderPage,AIAgentPage}.tsx` & `ui/app/shell/AppShell.tsx` (Implemented)

*   **Type / Scope**: React TypeScript Settings & Shell Integration
*   **Proposed Changes**: Provide `/settings/system/ai-provider` and `/settings/system/ai-agent` admin UIs, and mount `AgentBottomDock.tsx` in `AppShell.tsx` on non-`/agent*` routes when `me?.activeParokiId` is active.

### Verification Plan

*   **Compilation/Build**: `go build ./...` and `cd ui && pnpm run typecheck`
*   **Unit Tests**: `go test ./internal/agent/...` and `cd ui && pnpm test -- features/agent`
*   **E2E/Integration**: Verify provider CRUD & model sync, SSE chat streaming with multi-agent tool delegation, `409 AGENT_SESSION_BUSY` locking, ParadeDB hybrid RRF/BM25 memory retrieval, S3 attachment upload, and Vision extraction hooks against PostgreSQL/ParadeDB.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
