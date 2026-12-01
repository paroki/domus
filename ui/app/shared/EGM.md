# shared

## Overview

Cross-feature frontend infrastructure shared across all Domus UI modules, including launcher app-definition types, API/session plumbing, i18n, Tauri platform adapters, theming, UI primitives, and utilities.

## Interface

- `AppDef` [app-def.ts:AppDef] — Launcher entry descriptor (`id`, `path`, `order`, `plate`, `icon`, optional `roles`) registered by each feature's `app.ts`.
- `api`: [./api/EGM.md](./api/EGM.md) — Typed `openapi-fetch` client, generated OpenAPI types, query client factory, Tauri server URL storage/probing, and session/tenant switching hooks.
- `i18n`: [./i18n/EGM.md](./i18n/EGM.md) — i18next initialization and bundled Indonesian (`id`) locale dictionary.
- `platform`: [./platform/EGM.md](./platform/EGM.md) — Runtime platform detection (`web`, `desktop`, `android`, `ios`) and Tauri keyring Bearer token storage.
- `theme`: [./theme/EGM.md](./theme/EGM.md) — Palette (`green` | `terracotta`) and mode (`system` | `light` | `dark`) context provider and pre-paint init script.
- `ui`: [./ui/EGM.md](./ui/EGM.md) — Shared primitives (`Button`, `Card`, `Badge`, `ConfirmDialog`, `UnderConstruction`, `plateBg`) and Inductive UI layout components.
- `util`: [./util/EGM.md](./util/EGM.md) — Invite OTP channel priority, client-side image compression, IANA timezone helpers, and `useDebouncedValue`.

## Invariants

- None

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
