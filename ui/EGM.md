# ui

## Overview
Domus frontend workspace combining the React Router v8 SPA (`app/`), Vite + Tailwind CSS v4 build/proxy configuration, Go `embed.FS` static asset distribution (`embed.go`), and the Tauri v2 native desktop/mobile wrapper (`src-tauri/`).

## Interface
- `DistFS()` [embed.go:DistFS] — Go helper returning the embedded SPA client filesystem rooted at `build/client` (`//go:embed all:build/client`).
- `default` [react-router.config.ts:ssr] — React Router build config running in SPA mode (`ssr: false`).
- `default` [vite.config.ts:defineConfig] — Vite configuration with Tailwind CSS, React Router, Istanbul coverage (`requireEnv: true`), Sentry source-map upload, and dev proxies for `/api` and `/mcp`.
- `app`: [./app/EGM.md](./app/EGM.md) — React Router SPA root, feature auto-discovery, shared infrastructure, authenticated shell, and 11 vertical domain feature modules.
- `src-tauri`: [./src-tauri/EGM.md](./src-tauri/EGM.md) — Tauri v2 Rust crate wrapping the frontend with OS keyring IPC commands (`get_auth_token`, `set_auth_token`, `clear_auth_token`), opener, and deep-link plugins.

## Invariants
- `react-router.config.ts` enforces SPA mode (`ssr: false`) so `build/client` can be embedded into the Go binary via `embed.go` [react-router.config.ts:ssr] [embed.go:DistFS].
- Vite exposes only `VITE_*` and `APP_SENTRY_*` environment variables to client bundles (`envPrefix: ["VITE_", "APP_SENTRY_"]`) so backend secrets are never bundled [vite.config.ts:envPrefix].
- Sentry source-map upload is disabled unless `APP_SENTRY_AUTH_TOKEN` is set, and uploaded `.map` files under `build/client/**/*.map` are deleted after upload [vite.config.ts:sentryVitePlugin].

## Side Effects
- Dev server proxies `/api` and `/mcp` requests to `process.env.VITE_API_TARGET ?? "http://127.0.0.1:8080"` [vite.config.ts:server].
- Release builds with `APP_SENTRY_AUTH_TOKEN` upload source maps to Sentry (`org: "doyolabs"`, `project: "domus-ui"`) and remove generated `.map` files from `build/client/` [vite.config.ts:sentryVitePlugin].

## Verification
- Run: `npm run typecheck` (frontend) and `cd src-tauri && cargo test` (Tauri native shell)
