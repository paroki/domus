# api

## Overview

API transport, SSE chat streaming, file upload, TanStack Query hooks, error mappings, and TypeScript contracts for the Gabriel AI agent feature.

## Interface

- `useUpdateAgentSession`, `useDeleteAgentSession`, `useCreateAgentMemory`, `useUpdateAgentMemory`, `useDeleteAgentMemory` [actions.ts:useUpdateAgentSession] — Mutation hooks for renaming/deleting agent sessions and managing agent memories.
- `AGENT_ERRORS` [errors.ts:AGENT_ERRORS] — Feature error map (`TENANT_REQUIRED`, `AGENT_PROVIDER_UNAVAILABLE`, `AGENT_PROVIDER_RATE_LIMITED`, `AGENT_SESSION_NOT_FOUND`, `AGENT_SESSION_BUSY`, `AGENT_MEMORY_NOT_FOUND`, `AGENT_S3_UNAVAILABLE`, `VALIDATION_ERROR`, `FORBIDDEN`).
- `AgentFetchResult`, `agentRequest`, `uploadAgentFile` [http.ts:agentRequest] — Authenticated JSON request helper and XHR multipart file uploader (`POST /api/agent/files/upload`) with progress reporting.
- `agentKeys` [keys.ts:agentKeys] — TanStack Query key factory for agent sessions, memories, and providers.
- `agentSessionsQueryOptions`, `useAgentSessions`, `agentSessionQueryOptions`, `useAgentSession`, `agentMemoriesQueryOptions`, `useAgentMemories`, `useAgentProviders` [queries.ts:useAgentSessions] — Query hooks for sessions, session details, memories, and `GET /agent/providers`.
- `StreamAgentChatParams`, `streamAgentChat` [stream.ts:streamAgentChat] — Streaming `POST /api/agent/chat` SSE client parsing frames incrementally via `createSSEParser`.
- `ToolCallRecord`, `SessionResponse`, `MessageResponse`, `SessionDetailResponse`, `UpdateSessionRequest`, `MemoryResponse`, `CreateMemoryRequest`, `UpdateMemoryRequest`, `ProviderModelItem`, `AgentProviderResponse`, `QuestionOption`, `QuestionPayload`, `NavigationPayload`, `PageContextInput`, `ChatAttachmentInput`, `ChatAttachmentMeta`, `UploadAgentFileResponse`, `ChatRequest` [types.ts:ChatRequest] — Request/response DTOs.

## Invariants

- `agentRequest`, `uploadAgentFile`, and `streamAgentChat` attach `X-Keuskupan-Id`, `X-Paroki-Id`, and Tauri native auth headers when present and send `credentials: "include"` [http.ts:agentRequest] [http.ts:uploadAgentFile] [stream.ts:streamAgentChat].
- `streamAgentChat` always releases the `ReadableStreamDefaultReader` lock in a `finally` block [stream.ts:streamAgentChat].

## Side Effects

- Performs `fetch` calls to `/api/agent/*`, `XMLHttpRequest` multipart uploads to `/api/agent/files/upload`, and SSE streaming `POST /api/agent/chat` [http.ts:agentRequest] [http.ts:uploadAgentFile] [stream.ts:streamAgentChat] [queries.ts:useAgentProviders].
- Mutates server state and invalidates TanStack Query caches in session and memory mutation hooks [actions.ts:useUpdateAgentSession].

## Verification

- Run: `npm run typecheck`
