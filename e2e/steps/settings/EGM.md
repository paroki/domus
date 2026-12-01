# Settings Step Definitions

## Overview

Registers Cucumber BDD step definitions for system settings, AI provider configuration/sync, AI agent model bindings, persona prompt customization/reset, and in-use provider deletion protection (`agent-settings.feature`).

## Interface

- Cucumber step definitions (`[agent-settings.steps.ts:When]`, `[agent-settings.steps.ts:Then]`): Registers settings and AI configuration steps delegating to `this.pages.settings`, `this.pages.aiAgent`, and `this.pages.aiProvider`.

## Invariants

- `When("I configure provider {string} with key {string} and mock LLM base URL")` requires `this.mockLlmBaseUrl` to be defined (`[agent-settings.steps.ts:When]`).

## Side Effects

- Mutates AI providers, synced model catalogs, agent model bindings, and Gabriel persona prompt settings via browser interactions (`[agent-settings.steps.ts:When]`, `[agent-settings.steps.ts:Then]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
