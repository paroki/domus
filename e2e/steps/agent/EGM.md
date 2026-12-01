# Agent Workspace Step Definitions

## Overview

Registers Cucumber BDD step definitions for AI Assistant workspace scenarios (`agent-workspace.feature`), including mock-LLM provider setup, chat streaming/handoff/tool badge assertions, stream abort, session lifecycle, AI memory CRUD, quick replies, and the bottom assistant dock.

## Interface

- Cucumber step definitions (`[agent-workspace.steps.ts:Given]`, `[agent-workspace.steps.ts:When]`, `[agent-workspace.steps.ts:Then]`): Side-effect module registering `Given("AI provider and agent models are configured with mock LLM")` and UI interaction/assertion steps delegating to `this.pages.agent.workspace`.

## Invariants

- `Given("AI provider and agent models are configured with mock LLM")` requires `this.mockLlmBaseUrl` to be set and asserts HTTP `201` on `POST /agent/providers`, HTTP `200` on `POST /agent/providers/:id/sync-models`, and HTTP `200` on `PATCH /settings` (`[agent-workspace.steps.ts:Given]`).

## Side Effects

- Creates an `"E2E OpenAI"` provider, syncs models, and patches all 8 `agent.model.*` settings via Super Admin `TestClient` API calls (`[agent-workspace.steps.ts:Given]`).
- Mutates browser/application state via `AgentWorkspacePage` interactions (`[agent-workspace.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
