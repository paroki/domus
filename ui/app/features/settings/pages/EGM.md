# pages

## Overview

Route pages for the role-scoped settings hub, system settings hub, channel integrations (Telegram, WhatsApp, S3), AI providers, and Gabriel AI agent model/prompt configuration.

## Interface

- `meta`, `default` (`SettingsPage`, `SystemHubPage`) [SettingsPage.tsx:SettingsPage] [SystemHubPage.tsx:SystemHubPage] — Top-level `/settings` launcher hub and `/settings/system` super-admin hub.
- `meta`, `default` (`TelegramPage`, `WhatsAppPage`, `S3StoragePage`) [TelegramPage.tsx:TelegramPage] [WhatsAppPage.tsx:WhatsAppPage] [S3StoragePage.tsx:S3StoragePage] — System channel and S3 storage configuration pages.
- `meta`, `default` (`AIProviderPage`, `AIProviderFormPage`, `AIAgentPage`) [AIProviderPage.tsx:AIProviderPage] [AIProviderFormPage.tsx:AIProviderFormPage] [AIAgentPage.tsx:AIAgentPage] — AI provider directory, create/edit form, and Gabriel agent model/prompt settings page.

## Invariants

- None

## Side Effects

- Executes AI provider create/update and agent settings update mutations via `mutateAsync` [AIAgentPage.tsx:AIAgentPage] [AIProviderFormPage.tsx:AIProviderFormPage].

## Verification

- Run: `npm run typecheck`
