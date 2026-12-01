# platform

## Overview

Runtime environment detection (Web SPA vs Tauri desktop/Android/iOS) and native Bearer token caching backed by Tauri OS keyring IPC commands.

## Interface

- `TauriInvokeFn`, `setAuthStorageInvokeForTest`, `getAuthTokenSync`, `hydrateAuthToken`, `setAuthToken`, `clearAuthToken` [authStorage.ts:hydrateAuthToken] — Synchronous in-memory token cache and async Tauri keyring persistence wrappers (`get_auth_token`, `set_auth_token`, `clear_auth_token`).
- `RuntimePlatform`, `isTauri`, `getPlatform` [runtime.ts:isTauri] — Runtime detection inspecting `window.__TAURI_INTERNALS__` and `navigator.userAgent`.

## Invariants

- All auth storage reads/writes are no-ops returning `null` or `void` when `isTauri()` is false (Web SPA relies on cookies) [authStorage.ts:getAuthTokenSync] [authStorage.ts:hydrateAuthToken] [authStorage.ts:setAuthToken].
- `setAuthToken` ignores empty/whitespace-only tokens [authStorage.ts:setAuthToken].
- `isTauri()` returns `false` when `window` is undefined (SSR/Node) [runtime.ts:isTauri].

## Side Effects

- Mutates module-level `cachedToken` and `invokeOverride` state [authStorage.ts:setAuthToken] [authStorage.ts:setAuthStorageInvokeForTest].
- Dynamically imports `@tauri-apps/api/core` and invokes Tauri IPC commands `get_auth_token`, `set_auth_token`, and `clear_auth_token` [authStorage.ts:hydrateAuthToken] [authStorage.ts:setAuthToken] [authStorage.ts:clearAuthToken].

## Verification

- Run: `npm run typecheck`
