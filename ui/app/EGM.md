# app

## Overview

React Router v8 SPA application root wiring Sentry client telemetry, feature launcher/route auto-discovery, TanStack Query, theme initialization, Tauri deep-link OAuth hydration, and error boundaries.

## Interface

- `apps` [apps.ts:apps] — Eagerly globbed and order-sorted array of launcher `AppDef` entries from `./features/*/app.ts`.
- Client entrypoint [entry.client.tsx:Sentry.init] — Initializes `@sentry/react-router` (tracing & session replay) and hydrates `<HydratedRouter onError={Sentry.sentryOnError} />` inside `<StrictMode>`.
- `links`, `Layout`, `default` (`App`), `ErrorBoundary` [root.tsx:App] — Document shell (`<html lang="id">` with inline `themeInitScript`), `QueryClientProvider` + `ThemeProvider` root, Tauri auth-token hydration & `domus://auth?code=...` deep-link handler, and route error boundary.
- `default` [routes.ts:default] — React Router `RouteConfig` mounting public routes (`/login`, `/org/join`, `/org/join/:code`, `/e/:shareToken`, `/e/:shareToken/status/:statusToken`, `/e/:shareToken/checkin`), `RequireAuth` layout (`/onboarding`), and `AppShell` layout (`/` + `/event/:eventId` + all `./features/*/routes.ts`).
- `features`: [./features/EGM.md](./features/EGM.md) — Vertical domain feature modules (`agent`, `cantus`, `event`, `klerus`, `liturgi`, `org`, `ref`, `settings`, `tenant`, `umat`, `user`).
- `shared`: [./shared/EGM.md](./shared/EGM.md) — Shared API client, i18n, Tauri platform adapters, theme provider, UI primitives, and utilities.
- `shell`: [./shell/EGM.md](./shell/EGM.md) — Authenticated `AppShell`, `Header`, `ThemeToggle`, `HomePage`, and `HomeEventFeeds`.

## Invariants

- In Tauri (`isTauri()`), `<Outlet />` is withheld until `hydrateAuthToken()` settles (`tauriReady`) so initial API requests carry the keyring Bearer token [root.tsx:App].
- Deep-link handling processes only `domus://auth` URLs with a non-empty `code` query parameter and deduplicates codes per mount via `handledCodes` [root.tsx:App].
- All authenticated routes sit inside `RequireAuth`, and all main workspace routes (except `/onboarding`) sit inside `AppShell` [routes.ts:default].
- Feature routes and launcher entries are auto-discovered via `import.meta.glob` (`./features/*/routes.ts` and `./features/*/app.ts`) [routes.ts:default] [apps.ts:apps].

## Side Effects

- Initializes Sentry browser SDK (`APP_SENTRY_UI_DSN`, `APP_SENTRY_ENVIRONMENT`, `APP_SENTRY_RELEASE`) and hydrates `document` [entry.client.tsx:Sentry.init].
- Imports `~/shared/i18n` for global i18next initialization and injects `themeInitScript` into `<head>` [root.tsx:Layout].
- Hydrates OS keyring tokens (`hydrateAuthToken`), subscribes to `@tauri-apps/plugin-deep-link` (`getCurrent`, `onOpenUrl`), exchanges OAuth codes (`exchangeOAuthCode`), invalidates `sessionKeys.me`, and navigates to `"/"` [root.tsx:App].

## Verification

- Run: `npm run typecheck`
