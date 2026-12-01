# Settings Page Objects

## Overview

Provides Playwright Page Object Models for AI Agent model/prompt settings (`AIAgentSettingsPage`), AI provider deletion conflict checks (`AIProviderSettingsPage`), and system/integration settings (`SystemSettingsPage`).

## Interface

- `AIAgentSettingsPage` (`[ai-agent.page.ts:AIAgentSettingsPage]`): Extends `BasePage`; exposes model routing and persona prompt management (`expectLoaded`, `expectAllAgentControlsVisible`, `bindModels`, `customizeGabrielPrompt`, `resetGabrielPromptToDefault`).
- `AIProviderSettingsPage` (`[ai-provider.page.ts:AIProviderSettingsPage]`): Extends `BasePage`; exposes AI provider settings verification (`expectLoaded`, `deleteProviderExpectConflict`).
- `SystemSettingsPage` (`[system-settings.page.ts:SystemSettingsPage]`): Extends `BasePage`; exposes system settings launcher and channel checks (`expectLoaded`, `expectForbiddenBanner`, `openLauncherItem`, `expectChannelGroupsVisible`, `expectNoRawAgentKeysInChannels`), provider configuration/sync (`configureProvider`, `syncProviderModels`, `expectProviderModelsCatalog`), and agent/embedding card configuration (`configureAgentCard`, `expectAgentCardValues`, `resetAgentInstruction`, `configureEmbeddingCard`, `saveAgentConfig`, `saveEmbeddingConfig`).

## Invariants

- `AIAgentSettingsPage.expectAllAgentControlsVisible` verifies model routing inputs for all 8 agent keys (`gabriel`, `mikael`, `rafael`, `yosef`, `gregorius`, `sesilia`, `memory_extractor`, `embedding`) and `"Ubah Prompt"` buttons for 7 prompt agents (`[ai-agent.page.ts:expectAllAgentControlsVisible]`).
- `AIAgentSettingsPage.bindModels`, `customizeGabrielPrompt`, and `resetGabrielPromptToDefault` wait for `PATCH /api/settings` HTTP `200` (`[ai-agent.page.ts:bindModels]`, `[ai-agent.page.ts:customizeGabrielPrompt]`, `[ai-agent.page.ts:resetGabrielPromptToDefault]`).
- `AIProviderSettingsPage.deleteProviderExpectConflict` asserts `DELETE /api/agent/providers/*` returns HTTP `409` and displays an alert containing `"sedang digunakan"` (`[ai-provider.page.ts:deleteProviderExpectConflict]`).
- `SystemSettingsPage.expectNoRawAgentKeysInChannels` asserts zero `[id^="setting-agent."]` inputs exist in the Channels tab (`[system-settings.page.ts:expectNoRawAgentKeysInChannels]`).
- `SystemSettingsPage.configureProvider` caches created provider UUIDs in memory (`providerIds`) from `POST /api/agent/providers` (`201`) so subsequent `configureAgentCard` / `configureEmbeddingCard` calls resolve provider slugs to IDs (`[system-settings.page.ts:configureProvider]`, `[system-settings.page.ts:providerIds]`).

## Side Effects

- Mutates AI providers, synced model catalogs, agent model bindings, persona prompts, and embedding settings via browser interactions and waits for backend API responses (`[ai-agent.page.ts:AIAgentSettingsPage]`, `[ai-provider.page.ts:AIProviderSettingsPage]`, `[system-settings.page.ts:SystemSettingsPage]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
