# agent

## Overview

Gabriel AI assistant feature module providing multi-turn SSE chat, tool-call/navigation rendering, session management, and agent memory CRUD.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering the Gabriel AI assistant in `~/apps`.
- `MemoryCategory`, `MEMORY_CATEGORIES`, `MAX_MEMORY_CHARS`, `MAX_CHAT_MESSAGE_CHARS`, `MAX_AGENT_FILE_BYTES`, `MAX_CHAT_ATTACHMENTS`, `AGENT_ACCEPTED_EXTENSIONS`, `formatFileSize`, `isSuperAdmin`, `formatAgentLabel`, `safeUrlTransform`, `getDockSessionKey`, `buildPageContext`, `performAgentNavigate`, `extractQuestionMeta`, `extractNavigationMeta`, `validateMemoryContent`, `extractAttachmentsMeta`, `validateChatMessage`, `isToolErrorContent`, `formatToolJSON`, `SSEFrame`, `SSEParser`, `createSSEParser` [model.ts:createSSEParser] — Pure validation, URL sanitization, SSE frame parsing, metadata extraction, and page-context helpers.
- `default` [routes.ts:default] — Route definitions for `/agent`, `/agent/sessions/:sessionId`, `/agent/memories`, `/agent/memories/new`, and `/agent/memories/:memoryId/edit`.
- `api`: [./api/EGM.md](./api/EGM.md) — Agent HTTP transport, XHR file uploads, SSE chat streaming, query/mutation hooks, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `AgentWorkspace`, `AgentBottomDock`, `ChatComposer`, `ChatTimeline`, `SafeMarkdown`, and `SessionSidebar`.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Route pages for chat workspace, session view, and memory management.

## Invariants

- Chat messages are bounded by `MAX_CHAT_MESSAGE_CHARS` (`16000`), memories by `MAX_MEMORY_CHARS` (`2000`), attachments by `MAX_CHAT_ATTACHMENTS` (`5`), and uploads by `MAX_AGENT_FILE_BYTES` (`20 * 1024 * 1024`) [model.ts:MAX_CHAT_MESSAGE_CHARS] [model.ts:MAX_MEMORY_CHARS] [model.ts:MAX_CHAT_ATTACHMENTS] [model.ts:MAX_AGENT_FILE_BYTES].
- `safeUrlTransform` restricts rendered Markdown links to safe URL schemes [model.ts:safeUrlTransform].

## Side Effects

- `buildPageContext` reads `document.title` and `document.getElementById`, and `performAgentNavigate` interacts with `window.history` / router navigation [model.ts:buildPageContext] [model.ts:performAgentNavigate].

## Verification

- Run: `npm run typecheck`
