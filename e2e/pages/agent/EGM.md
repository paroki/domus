# Agent Workspace Page Object

## Overview

Provides the Playwright Page Object Model for the AI Agent workspace (`/agent`, `/agent/sessions/:id`), AI memory management (`/agent/memories`), and the floating bottom assistant dock.

## Interface

- `AgentWorkspacePage` (`[agent-workspace.page.ts:AgentWorkspacePage]`): Extends `BasePage`; exposes chat messaging (`expectLoaded`, `sendMessage`, `expectHandoff`, `expectToolBadge`, `expectAssistantReply`, `expectSessionUrlAndReload`, `sendSlowStreamAndAbort`, `clickQuickReplyOption`), session sidebar actions (`renameActiveSession`, `deleteActiveSession`), memory CRUD/filtering (`openMemoryDrawer`, `addMemory`, `searchMemory`, `editMemory`, `deleteMemory`, `filterMemoryByCategory`), and bottom dock helpers (`openBottomDock`, `expectBottomDockOpen`, `sendDockMessage`, `expectDockReply`, `clickDockOpenFull`).

## Invariants

- Session URLs must match `/\/agent\/sessions\/[0-9a-f-]+$/` before reload verification or after opening full workspace from the dock (`[agent-workspace.page.ts:expectSessionUrlAndReload]`, `[agent-workspace.page.ts:clickDockOpenFull]`).
- Aborting a slow stream via `"Hentikan"` must detach the stop button, restore `"Kirim"`, and render zero `main` `role="alert"` banners (`[agent-workspace.page.ts:sendSlowStreamAndAbort]`).
- Memory mutations wait for exact backend HTTP status codes: `POST /api/agent/memories` (`201`), `PATCH /api/agent/memories/*` (`200`), and `DELETE /api/agent/memories/*` (`204`) (`[agent-workspace.page.ts:addMemory]`, `[agent-workspace.page.ts:editMemory]`, `[agent-workspace.page.ts:deleteMemory]`).
- Sending a dock message waits for `POST /api/agent/chat` returning HTTP `200` (`[agent-workspace.page.ts:sendDockMessage]`).

## Side Effects

- Mutates Playwright browser page state via navigation, reloads, clicks, form fills, and API-backed session/memory create, update, and delete actions (`[agent-workspace.page.ts:AgentWorkspacePage]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
