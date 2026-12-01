# components

## Overview

Interactive UI components for the Gabriel AI assistant, including the full workspace, persistent bottom dock, chat timeline, composer, safe Markdown renderer, and session sidebar.

## Interface

- `AgentBottomDock` [AgentBottomDock.tsx:AgentBottomDock] — Collapsible bottom chat dock rendered on non-agent routes with streaming responses and per-tenant session persistence.
- `AgentWorkspace` [AgentWorkspace.tsx:AgentWorkspace] — Full-screen chat workspace combining session sidebar, timeline, composer, model selector, and SSE streaming orchestration.
- `ChatComposer` [ChatComposer.tsx:ChatComposer] — Message input with file attachment upload, attachment limits, and responsive submit behavior.
- `LiveToolCall`, `LiveTransfer`, `AgentAvatar`, `ChatTimeline` [ChatTimeline.tsx:ChatTimeline] — Message timeline rendering assistant Markdown, live tool calls, agent transfers, interactive questions, and navigation cards.
- `SafeMarkdown` [SafeMarkdown.tsx:SafeMarkdown] — GFM Markdown renderer using `safeUrlTransform` and code-block copy buttons.
- `SessionSidebar` [SessionSidebar.tsx:SessionSidebar] — Session history list with inline rename, delete confirmation, and mobile drawer keyboard handling.

## Invariants

- `SafeMarkdown` sanitizes links through `safeUrlTransform` to prevent unsafe URL schemes [SafeMarkdown.tsx:SafeMarkdown].
- Streaming requests in `AgentBottomDock` and `AgentWorkspace` are guarded by `AbortController` so active streams can be cancelled on stop/unmount [AgentBottomDock.tsx:AgentBottomDock] [AgentWorkspace.tsx:AgentWorkspace].

## Side Effects

- Reads/writes `window.localStorage` for dock/workspace session state and manipulates `window.history` / `window.location` on session navigation [AgentBottomDock.tsx:AgentBottomDock] [AgentWorkspace.tsx:AgentWorkspace].
- Registers and cleans up `document` / `window` event listeners and media-query listeners [AgentBottomDock.tsx:AgentBottomDock] [ChatComposer.tsx:ChatComposer] [SessionSidebar.tsx:SessionSidebar].
- Writes to `navigator.clipboard` for message/code copy actions [ChatTimeline.tsx:ChatTimeline] [SafeMarkdown.tsx:SafeMarkdown].
- Executes SSE streaming chat requests and session rename/delete mutations [AgentBottomDock.tsx:AgentBottomDock] [AgentWorkspace.tsx:AgentWorkspace] [SessionSidebar.tsx:SessionSidebar].

## Verification

- Run: `npm run typecheck`
