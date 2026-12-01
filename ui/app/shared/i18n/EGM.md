# i18n

## Overview

i18next initialization module configuring `react-i18next` with the bundled Indonesian (`id`) locale dictionary.

## Interface

- `default` (`i18n`) [index.ts:i18n] — Configured `i18next` singleton initialized with `lng: "id"`, `fallbackLng: "id"`, and `interpolation.escapeValue: false`.
- `locales`: [./locales/EGM.md](./locales/EGM.md) — Bundled Indonesian (`id`) translation dictionary.

## Invariants

- Active and fallback languages are fixed to `"id"` with `escapeValue: false` (React handles DOM escaping) [index.ts:i18n].

## Side Effects

- Mutates the global `i18next` singleton on module import via `i18n.use(initReactI18next).init(...)` [index.ts:i18n].

## Verification

- Run: `npm run typecheck`
