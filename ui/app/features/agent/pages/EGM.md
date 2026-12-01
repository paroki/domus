# pages

## Overview

Route-level pages for the Gabriel AI chat workspace, individual session view, and agent memory management CRUD screens.

## Interface

- `meta`, `default` (`AgentPage`) [AgentPage.tsx:AgentPage] — Root `/agent` chat workspace page.
- `meta`, `default` (`AgentSessionPage`) [AgentSessionPage.tsx:AgentSessionPage] — Dedicated `/agent/sessions/:sessionId` workspace page bound to a session ID.
- `meta`, `default` (`AgentMemoriesPage`) [AgentMemoriesPage.tsx:AgentMemoriesPage] — Agent memory directory with filtering and deletion (`/agent/memories`).
- `meta`, `default` (`AgentMemoryFormPage`) [AgentMemoryFormPage.tsx:AgentMemoryFormPage] — Create/edit form for agent memories (`/agent/memories/new`, `/agent/memories/:memoryId/edit`).

## Invariants

- None

## Side Effects

- Executes memory create, update, and delete mutations via `mutateAsync` and navigates on completion [AgentMemoriesPage.tsx:AgentMemoriesPage] [AgentMemoryFormPage.tsx:AgentMemoryFormPage].

## Verification

- Run: `npm run typecheck`
