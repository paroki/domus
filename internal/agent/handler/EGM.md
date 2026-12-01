# internal/agent/handler

## Overview
Exposes Fiber v3 HTTP endpoints under `/api/agent` for agent readiness status, LLM provider management, chat attachment uploads, SSE streaming chat, conversation session CRUD, and long-term memory CRUD.

## Interface
- Service interfaces `ProviderManager`, `SessionManager`, `MemoryManager`, and `ChatManager` `[handler.go:ProviderManager,handler.go:SessionManager,handler.go:MemoryManager,handler.go:ChatManager]`
- `Handler`, `New(providers, sessions, memories, chat) *Handler`, and `(*Handler).Register(api, authMW, requireAuth, requireTenant, requireAdminRead, requireAdminWrite, requireChatRead, requireChatWrite)` `[handler.go:Handler,handler.go:New,handler.go:Handler.Register]`
- Status endpoint: `(*Handler).GetStatus` (`GET /agent/status`) `[status.go:Handler.GetStatus]`
- Provider endpoints: `ListProviders`, `CreateProvider`, `UpdateProvider`, `DeleteProvider`, and `SyncProviderModels` (`GET/POST /agent/providers`, `PATCH/DELETE /agent/providers/:providerId`, `POST /agent/providers/:providerId/sync-models`) `[provider.go:Handler.ListProviders,provider.go:Handler.CreateProvider,provider.go:Handler.UpdateProvider,provider.go:Handler.DeleteProvider,provider.go:Handler.SyncProviderModels]`
- Chat and upload endpoints: `UploadFile` (`POST /agent/files/upload`) and `Chat` (`POST /agent/chat`, SSE) `[chat.go:Handler.UploadFile,chat.go:Handler.Chat]`
- Session endpoints: `SearchSessions`, `GetSession`, `UpdateSession`, and `DeleteSession` (`POST /agent/sessions/search`, `GET/PATCH/DELETE /agent/sessions/:sessionId`) `[session.go:Handler.SearchSessions,session.go:Handler.GetSession,session.go:Handler.UpdateSession,session.go:Handler.DeleteSession]`
- Memory endpoints: `SearchMemories`, `CreateMemory`, `UpdateMemory`, and `DeleteMemory` (`POST /agent/memories/search`, `POST /agent/memories`, `PATCH/DELETE /agent/memories/:memoryId`) `[memory.go:Handler.SearchMemories,memory.go:Handler.CreateMemory,memory.go:Handler.UpdateMemory,memory.go:Handler.DeleteMemory]`

## Invariants
- All `/agent/*` routes require authentication; provider routes enforce `requireAdminRead`/`requireAdminWrite`, while chat, file upload, session, and memory routes additionally enforce `requireTenant` and `requireChatRead`/`requireChatWrite` `[handler.go:Handler.Register]`
- JSON request bodies are decoded with `decodeStrictJSON` (`DisallowUnknownFields`, single JSON value, and Fiber `StructValidator` check) `[handler.go:decodeJSONOnly,handler.go:decodeStrictJSON]`
- `Chat` runs `PrepareChat` synchronously before setting SSE headers (`text/event-stream`, `X-Accel-Buffering: no`) and entering `SendStreamWriter`, ensuring validation/conflict errors return standard JSON HTTP errors `[chat.go:Handler.Chat]`
- `UploadFile` enforces non-empty payloads and `domain.MaxAgentFileBytes` (20 MiB) via both multipart header size and `io.LimitReader` `[chat.go:Handler.UploadFile]`
- Provider handlers return `domain.ErrProviderUnavailable` when `h.providers` is `nil` `[provider.go:Handler.ListProviders,provider.go:Handler.CreateProvider]`

## Side Effects
- Streams SSE frames (`event: <name>\ndata: <json>\n\n` and `: ping\n\n` keepalives) directly to the HTTP response writer with per-event `Flush()` `[chat.go:Handler.Chat]`
- Delegates state mutations (provider CRUD, model sync, S3 file uploads, session/memory mutations, and agent execution) to injected manager interfaces `[handler.go:Handler]`

## Verification
- Run: `go test ./internal/agent/handler`
