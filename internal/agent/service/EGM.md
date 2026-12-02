# internal/agent/service

## Overview
Orchestrates the Domus multi-agent AI assistant (`Gabriel` Frontdesk supervisor delegating to `Mikael`, `Rafael`, `Yosef`, `Gregorius`, and `Sesilia` via Eino ADK), MCP tool bridging, session/memory lifecycle, S3 attachment uploads, async memory extraction, and multimodal vision OCR extraction for identity documents and cantus partitur PDFs.

## Interface
- Core service and dependency wiring: `ChatModelFactory`, `Service`, `New(r, db, drivers, cipher, settings, logger) *Service`, `(*Service).SetMCPServer`, `SetChatModelFactory`, `SetS3Client`, and `GetStatus` `[service.go:ChatModelFactory,service.go:Service,service.go:New,service.go:Service.SetMCPServer,service.go:Service.SetChatModelFactory,service.go:Service.SetS3Client,service.go:Service.GetStatus]`
- Chat orchestration: `ChatTurnPrep`, `(*Service).PrepareChat`, and `(*Service).ExecuteChatStream` `[chat.go:ChatTurnPrep,chat.go:Service.PrepareChat,chat.go:Service.ExecuteChatStream]`
- Supervisor streaming and prompt construction: `StreamEvent`, `PromptContext`, `BuildGenModelInput`, and `ProjectHistory` `[supervisor.go:StreamEvent,prompts_builder.go:PromptContext,prompts_builder.go:BuildGenModelInput,history.go:ProjectHistory]`
- Session management: `(*Service).SearchSessions`, `GetSession`, `UpdateSession`, and `DeleteSession` `[session.go:Service.SearchSessions,session.go:Service.GetSession,session.go:Service.UpdateSession,session.go:Service.DeleteSession]`
- Memory management and internal tools: `(*Service).SearchMemories`, `CreateMemory`, `UpdateMemory`, `DeleteMemory`, and `NewMemoryTools` (`agent_remember`, `agent_forget`) `[memory.go:Service.SearchMemories,memory.go:Service.CreateMemory,memory.go:Service.UpdateMemory,memory.go:Service.DeleteMemory,memory_tools.go:NewMemoryTools]`
- MCP tool partitioning: `MCPToolSet`, `LoadMCPTools`, and per-agent routing constants `GabrielAllowedMCPTools`, `MikaelMCPPrefixes`, `RafaelMCPPrefixes`, `YosefMCPPrefixes`, `YosefSharedMCPTools`, `GregoriusMCPPrefixes`, `GregoriusExcluded`, `SesiliaMCPPrefixes`, `SesiliaSharedTools` `[mcp_bridge.go:MCPToolSet,mcp_bridge.go:LoadMCPTools,mcp_bridge.go:MikaelMCPPrefixes]`
- Internal UI tools: `TurnMetaRecorder` (`SetQuestion`, `SetNavigation`, `Snapshot`), `IsSafeInternalPath`, and `NewUITools` (`agent_ask_user`, `agent_navigate`) `[ui_tools.go:TurnMetaRecorder,ui_tools.go:IsSafeInternalPath,ui_tools.go:NewUITools]`
- File upload and vision OCR: `(*Service).UploadFile`, `(*Service).ExtractIdentityDocument`, and `(*Service).ExtractCantusPartitur` `[upload.go:Service.UploadFile,vision.go:Service.ExtractIdentityDocument,vision.go:Service.ExtractCantusPartitur]`

## Invariants
- Per-session busy lock (`busySessions` guarded by `sessionMu`) allows at most one active chat turn per session, returning `domain.ErrSessionBusy` unless the previous turn is in graceful `cancelling` state; the lock is released only after persistence finishes `[chat.go:Service.acquireSessionLock,chat.go:Service.ExecuteChatStream]`
- Chat messages are capped at `maxChatMessageRunes` (16,000), attachments at `domain.MaxChatAttachments` (5) with S3 keys strictly prefixed by `agent/<parokiID>/<userID>/` and free of `.`/`..` traversal segments, and memory content at `maxMemoryRunes` (2,000) `[chat.go:Service.PrepareChat,chat.go:validateChatAttachments,memory.go:validateMemoryContent]`
- `ProjectHistory` retains at most `maxHistoryMessages` (40) messages, folds `tool` rows into `[Tool <name>]: ...` assistant notes truncated to `maxToolNoteRunes` (300), and coalesces consecutive user turns `[history.go:ProjectHistory]`
- `BuildGenModelInput` injects persona text and runtime context directly as a `schema.SystemMessage` (bypassing Eino `{Var}` template parsing) and enforces Bahasa Indonesia replies and parish timezone rules (`defaultParokiTimezone` = `Asia/Makassar`) `[prompts_builder.go:BuildGenModelInput]`
- Only the supervisor (`gabriel`) emits user-facing `token` SSE deltas; specialist sub-agents are capped at `MaxIterations: 6` and Gabriel at `MaxIterations: 8`, with `mikael` owning all `event_*` schedules (including Mass events) and `gregorius` owning liturgical duties/petugas coordination `[supervisor.go:buildSupervisorRunner,supervisor.go:consumeStreamMessage]`
- `IsSafeInternalPath` restricts `agent_navigate` paths to `/` or allowlisted SPA prefixes (`/org`, `/event`, `/umat`, `/liturgi`, `/cantus`, `/klerus`, `/me`, `/users`, `/settings`), rejecting schemes, protocol-relative URLs, and control characters `[ui_tools.go:IsSafeInternalPath,ui_tools.go:allowedRoutePrefixes]`
- `UploadFile` sniffs MIME types from file bytes (`http.DetectContentType`) and restricts uploads to `allowedAgentMIMEs` (`pdf`, `jpeg`, `png`, `webp`, `plain`, `markdown`, `csv`) `[upload.go:UploadFile,upload.go:detectAgentFileMIME]`
- `ExtractIdentityDocument` and `ExtractCantusPartitur` resolve `agent.model.vision` with fallback to `agent.model.gabriel`, strip markdown JSON fences, and reject empty/malformed extractions with `domain.ErrVerifyExtractionFailed` or `cantusdomain.ErrPartiturExtractFailed` `[vision.go:Service.ExtractIdentityDocument,vision.go:Service.ExtractCantusPartitur]`

## Side Effects
- Creates/updates sessions, appends chat messages, and persists/deletes long-term memories in PostgreSQL via `repo.Repository` and `ent.Client` `[chat.go:Service.ExecuteChatStream,session.go:Service.UpdateSession,memory.go:Service.CreateMemory]`
- Opens in-process MCP client sessions (`mcpx.ConnectInMemory`) to invoke parish domain tools under the caller's `authx.Principal` `[chat.go:Service.ExecuteChatStream,mcp_bridge.go:mcpToolAdapter.InvokableRun]`
- Uploads and downloads attachment objects and generates presigned URLs via `s3x.Client` `[upload.go:Service.UploadFile,chat.go:Service.buildUserChatMessage,session.go:Service.GetSession]`
- Spawns bounded background goroutines (`extractSem` capacity 2, 15s timeout) after completed chat turns to extract and store deduplicated memories via LLM `[extractor.go:Service.dispatchMemoryExtraction,extractor.go:Service.runMemoryExtraction]`
- Emits SSE `StreamEvent` frames (`session`, `agent_transfer`, `tool_start`, `tool_end`, `question`, `navigate`, `token`, `ping`, `done`, `error`) and runs a 15-second keepalive ticker bounded by `chatTurnTimeout` (3 minutes) `[chat.go:Service.ExecuteChatStream,supervisor.go:newToolEventMiddleware,ui_tools.go:NewUITools]`

## Verification
- Run: `go test ./internal/agent/service`
