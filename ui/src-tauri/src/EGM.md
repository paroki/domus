# src

## Overview
Rust core entrypoint and Tauri IPC command layer for the Domus desktop/mobile native shell, providing OS-native keyring credential storage and deep-link/opener plugin wiring.

## Interface
- `run()` [lib.rs:run] — Configures and launches the Tauri application builder with `tauri_plugin_opener`, `tauri_plugin_deep_link`, and registered auth token IPC commands.
- `get_auth_token()` [lib.rs:get_auth_token] — Tauri command reading the session token from the OS keyring (`Option<String>`).
- `set_auth_token(token: String)` [lib.rs:set_auth_token] — Tauri command persisting a session token into the OS keyring.
- `clear_auth_token()` [lib.rs:clear_auth_token] — Tauri command removing the session token from the OS keyring.
- `main()` [main.rs:main] — Binary entrypoint delegating to `domus_lib::run()`.

## Invariants
- All keyring operations target service `"id.paroki.domus"` and user `"session_token"` [lib.rs:KEYRING_SERVICE] [lib.rs:KEYRING_USER].
- Missing keyring entries (`keyring::Error::NoEntry`) resolve to `Ok(None)` in `get_auth_token` [lib.rs:get_auth_token] and `Ok(())` in `clear_auth_token` [lib.rs:clear_auth_token] rather than returning errors.
- Release builds on Windows suppress the console window via `#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]` [main.rs:main].

## Side Effects
- Reads, writes, and deletes credentials in the host OS native keyring via `keyring::Entry` [lib.rs:get_auth_token] [lib.rs:set_auth_token] [lib.rs:clear_auth_token].
- Initializes Tauri runtime plugins (`tauri_plugin_opener`, `tauri_plugin_deep_link`) and runs the native GUI event loop, panicking on startup failure [lib.rs:run].

## Verification
- Run: `cargo test`
