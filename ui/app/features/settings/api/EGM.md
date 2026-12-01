# api

## Overview

TanStack Query hooks, mutations, error mappings, and DTOs for system settings (`/settings`) and AI LLM provider configuration (`/agent/providers`).

## Interface

- `useUpdateSettings`, `useCreateAgentProvider`, `useUpdateAgentProvider`, `useDeleteAgentProvider`, `useSyncProviderModels` [actions.ts:useUpdateSettings] — Mutations for `PATCH /settings`, `POST/PATCH/DELETE /agent/providers`, and `POST /agent/providers/{providerId}/sync-models`.
- `SETTING_ERRORS` [errors.ts:SETTING_ERRORS] — Feature error map (`FORBIDDEN`, `SETTING_KEY_UNKNOWN`, `SETTING_VALIDATION_ERROR`, `AGENT_PROVIDER_NOT_FOUND`, `AGENT_PROVIDER_IN_USE`, `AGENT_PROVIDER_EMBEDDING_UNSUPPORTED`, `AGENT_PROVIDER_UNAVAILABLE`).
- `settingsKeys` [keys.ts:settingsKeys] — TanStack Query key factory for settings and agent providers.
- `settingsQueryOptions`, `useSettings`, `agentProvidersQueryOptions`, `useAgentProviders` [queries.ts:useSettings] — Query hooks for `GET /settings` and `GET /agent/providers`.
- `SettingResponse`, `UpdateSettingsRequest`, `ProviderModelItem`, `SyncProviderModelsResponse`, `AgentProviderResponse`, `CreateAgentProviderRequest`, `UpdateAgentProviderRequest` [types.ts:SettingResponse] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/settings` and `/agent/providers/*` and invalidates `settingsKeys` caches on mutation [actions.ts:useUpdateSettings] [queries.ts:useSettings].

## Verification

- Run: `npm run typecheck`
