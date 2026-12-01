# components

## Overview

Reusable settings UI building blocks for editing grouped key-value settings, managing communication channel credentials, and listing/syncing LLM providers.

## Interface

- `ChannelSettingView` [ChannelSettingView.tsx:ChannelSettingView] — Channel settings editor (Telegram, WhatsApp, S3) with save and secret-clearing support.
- `LLMProvidersSection` [LLMProvidersSection.tsx:LLMProvidersSection] — AI provider list with model-sync and delete actions.
- `SettingGroupCard` [SettingGroupCard.tsx:SettingGroupCard] — Form card rendering typed inputs for a grouped subset of system settings.
- `useSettingsEditor`, `SettingsSubpageShell` [SettingsSubpageShell.tsx:SettingsSubpageShell] — Draft state hook and shared subpage chrome (header, loading/error states, super-admin guard) for system settings pages.

## Invariants

- None

## Side Effects

- Executes settings update, provider delete, and model-sync mutations via `mutateAsync` [ChannelSettingView.tsx:ChannelSettingView] [LLMProvidersSection.tsx:LLMProvidersSection].

## Verification

- Run: `npm run typecheck`
