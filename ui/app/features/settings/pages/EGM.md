# pages

## Overview

Route pages for the role-scoped settings hub, system settings hub, channel integrations (Telegram), AI providers, and Gabriel AI agent model/prompt configuration.

## Interface

- `meta`, `default` (`SettingsPage`, `SystemHubPage`) [SettingsPage.tsx:SettingsPage] [SystemHubPage.tsx:SystemHubPage] — Top-level `/settings` launcher hub and `/settings/system` super-admin hub.
- `meta`, `default` (`TelegramPage`) [TelegramPage.tsx:TelegramPage] — System Telegram channel configuration page.
- `meta`, `default` (`AIProviderPage`, `AIProviderFormPage`, `AIAgentPage`) [AIProviderPage.tsx:AIProviderPage] [AIProviderFormPage.tsx:AIProviderFormPage] [AIAgentPage.tsx:AIAgentPage] — AI provider directory, create/edit form, and Gabriel agent model/prompt settings page.

## Invariants

- None

## Side Effects

- Executes AI provider create/update and agent settings update mutations via `mutateAsync` [AIAgentPage.tsx:AIAgentPage] [AIProviderFormPage.tsx:AIProviderFormPage].

## Verification

- Run: `npm run typecheck`
