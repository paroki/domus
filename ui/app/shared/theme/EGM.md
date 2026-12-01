# theme

## Overview

Theme palette (`green` | `terracotta`) and color mode (`system` | `light` | `dark`) context provider with inline pre-paint initialization script.

## Interface

- `Theme`, `Mode`, `themeInitScript`, `ThemeProvider`, `useTheme` [theme.tsx:ThemeProvider] — Inline `<head>` FOUC-prevention script, React context provider, and consumer hook.

## Invariants

- `useTheme` throws an `Error` if called outside `<ThemeProvider>` [theme.tsx:useTheme].
- `themeInitScript` must remain in sync with `apply` (`domus.theme`, `domus.mode`, and `prefers-color-scheme: dark` resolution) [theme.tsx:themeInitScript].

## Side Effects

- Reads and writes `localStorage` keys `domus.theme` and `domus.mode` (swallowing storage exceptions) [theme.tsx:ThemeProvider].
- Mutates `document.documentElement.dataset.theme` and `document.documentElement.dataset.mode` and subscribes to `matchMedia("(prefers-color-scheme: dark)")` `change` events when `mode === "system"` [theme.tsx:ThemeProvider].

## Verification

- Run: `npm run typecheck`
