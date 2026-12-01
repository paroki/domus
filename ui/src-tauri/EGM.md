# src-tauri

## Overview
Tauri v2 native wrapper crate (`domus` / `domus_lib`) packaging the Domus frontend into desktop/mobile binaries with OS keyring storage and deep-link support.

## Interface
- `main()` [build.rs:main] — Cargo build script invoking `tauri_build::build()` to generate Tauri compile-time context and platform manifests.
- `src`: [./src/EGM.md](./src/EGM.md) — Tauri application runner (`run`), binary entrypoint (`main`), and keyring IPC commands (`get_auth_token`, `set_auth_token`, `clear_auth_token`).

## Invariants
- None

## Side Effects
- Emits Cargo build instructions and processes Tauri configuration assets at compile time via `tauri_build::build()` [build.rs:main].

## Verification
- Run: `cargo test`
