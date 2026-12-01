# settings

## Overview

System and administrative settings feature module providing role-filtered settings hubs, channel/storage editors (Telegram, WhatsApp, S3), AI LLM provider management, and Gabriel AI agent configuration.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry restricted to roles `["user:super-admin", "tenant:keuskupan-admin", "tenant:paroki-admin"]`.
- `ROLE_SUPER_ADMIN`, `ROLE_KEUSKUPAN_ADMIN`, `ROLE_PAROKI_ADMIN`, `SettingsHubItem`, `SETTINGS_HUBS`, `getVisibleSettingsHubs`, `SettingsLauncherItem`, `SETTINGS_LAUNCHERS`, `AGENT_MODEL_KEYS`, `AGENT_PROMPT_KEYS`, `CHANNEL_GROUP_NAMES`, `LLMProviderType`, `LLMProviderDef`, `LLM_PROVIDERS`, `getProviderLabel`, `isSuperAdmin`, `SettingGroup`, `groupSettings`, `buildClearValues`, `parseProviderModels`, `filterModelsByCapability`, `findChannelGroup`, `indexSettingsByKey`, `buildSettingsDraft`, `ProviderModelOption`, `buildProviderModelOptions`, `parseModelSelection` [model.ts:getVisibleSettingsHubs] — Role-based hub filtering, settings grouping/draft builders, and LLM provider/model capability parsers.
- `default` [routes.ts:default] — Route definitions for `/settings` and `/settings/system/*` (`telegram`, `whatsapp`, `ai-provider`, `ai-agent`, `s3`).
- `api`: [./api/EGM.md](./api/EGM.md) — Settings and AI provider query/mutation hooks, error mappings, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `ChannelSettingView`, `LLMProvidersSection`, `SettingGroupCard`, and `SettingsSubpageShell`.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Settings hub, system hub, channel/S3, AI provider, and AI agent pages.

## Invariants

- Launcher visibility requires `user:super-admin`, `tenant:keuskupan-admin`, or `tenant:paroki-admin` [app.ts:app]; system settings subpages require `ROLE_SUPER_ADMIN` (`"user:super-admin"`) [model.ts:isSuperAdmin].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
