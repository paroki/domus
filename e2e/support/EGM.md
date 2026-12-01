# E2E Support & Harness Infrastructure

## Overview

Provides the E2E runtime configuration, typed HTTP API test client, Cucumber `DomusWorld`, PostgreSQL-backed auth/bootstrap helpers, Playwright & coverage lifecycle hooks, mock OpenAI-compatible LLM server, mock SMTP server, and full-stack Go API + React Router UI process manager.

## Interface

- `config` (`[config.ts:config]`): Resolves repo/report/coverage paths, ports (`APP_PORT=18080`, `UI_PORT=15173`), `E2E_API_URL`, `E2E_UI_URL`, `E2E_AUTO_START`, `APP_DB_URL`, `APP_SECRET`, and Super Admin seed credentials.
- `TestClient` (`[test-client.ts:TestClient]`): Lightweight `fetch`-based JSON API client supporting `setToken`, `setParokiId` (`X-Paroki-Id`), `request`, `get`, `post`, `put`, `patch`, and `delete`.
- `DomusWorld` (`[world.ts:DomusWorld]`): Custom Cucumber `World` registered via `setWorldConstructor`; holds Playwright `context`/`page`, `AppPages`, `TestClient`, and per-scenario active tenant/org/event/liturgi/cantus/mockLlm state.
- Auth & fixture bootstrappers (`[auth.ts:SessionCookie]`, `[auth.ts:AuthSession]`, `[auth.ts:loginAsUser]`, `[auth.ts:loginAsSuperAdmin]`, `[auth.ts:bootstrapParokiAdminSession]`, `[auth.ts:ensureParokiTenantMember]`, `[auth.ts:bootstrapOrgAdminSession]`, `[auth.ts:bootstrapOrgMemberSession]`, `[auth.ts:seedOtpCode]`): Directly insert users/sessions/OTPs in PostgreSQL (`bun` `SQL`) and bootstrap hierarchical parish/tenant/org fixtures via `TestClient`.
- Cucumber hooks (`[hooks.ts:BeforeAll]`, `[hooks.ts:Before]`, `[hooks.ts:After]`, `[hooks.ts:AfterAll]`): Manage mock servers, Go/UI server startup, Chromium browser & per-scenario contexts, role tag hooks (`@super-admin`, `@authenticated`, `@paroki-admin`, `@org-admin`, `@org-member`), Istanbul UI coverage collection, and `go tool covdata` API coverage export.
- `startMockLLMServer` / `stopMockLLMServer` (`[mock-llm.ts:startMockLLMServer]`, `[mock-llm.ts:stopMockLLMServer]`): Local HTTP mock OpenAI `/v1` server handling `/models`, `/embeddings`, and streaming/non-streaming `/chat/completions` with deterministic supervisor/MCP/UI tool routing, `[SLOW_STREAM]`, and `[ECHO_CONTEXT]`.
- `startMockSMTPServer` / `stopMockSMTPServer` (`[mock-smtp.ts:startMockSMTPServer]`, `[mock-smtp.ts:stopMockSMTPServer]`): Local TCP ESMTP sink on `127.0.0.1:0` accepting OTP emails without external delivery.
- `startServers` / `stopServers` (`[servers.ts:startServers]`, `[servers.ts:stopServers]`): Resets PostgreSQL `public` schema, enables `vector` and `pg_search` extensions, spawns Go API (`go run -cover ./cmd/domus serve`) and Vite/React Router UI (`react-router dev`), polls health endpoints, and terminates process groups on shutdown.

## Invariants

- `hooks.ts` sets the global Cucumber step timeout to `30_000` ms and `BeforeAll` timeout to `90_000` ms (`[hooks.ts:setDefaultTimeout]`, `[hooks.ts:BeforeAll]`).
- `loginAsUser` hashes session tokens with SHA-256 (`sha256Hex`) in `user_sessions` and returns a `domus_session` cookie scoped to `domain: "localhost"`, `httpOnly: true`, `sameSite: "Lax"` (`[auth.ts:loginAsUser]`).
- `seedOtpCode` deletes existing OTP rows for `(channel, target)` before inserting the SHA-256 hashed OTP expiring in 5 minutes (`[auth.ts:seedOtpCode]`).
- `startServers` skips server startup and DB reset when `E2E_AUTO_START=false` (`[config.ts:config]`, `[servers.ts:startServers]`).
- `stopServers` sends `SIGTERM` to detached process groups (`-proc.pid`) and escalates to `SIGKILL` after 5 seconds (`[servers.ts:stopServers]`).

## Side Effects

- **Destructive DB Reset**: `startServers` executes `DROP SCHEMA IF EXISTS public CASCADE`, recreates `public`, and installs `vector` and `pg_search` extensions against `APP_DB_URL` (`[servers.ts:startServers]`).
- **Direct DB Writes**: `loginAsUser` and `seedOtpCode` write directly to `users`, `user_accounts`, `user_sessions`, and `user_otps` (`[auth.ts:loginAsUser]`, `[auth.ts:seedOtpCode]`).
- **Subprocesses & Ports**: Spawns Go API (`APP_PORT`), React Router UI (`UI_PORT`), Chromium browser, and ephemeral local HTTP/TCP mock LLM and SMTP servers (`[hooks.ts:BeforeAll]`, `[servers.ts:startServers]`, `[mock-llm.ts:startMockLLMServer]`, `[mock-smtp.ts:startMockSMTPServer]`).
- **Disk I/O**: Writes server logs to `e2e/reports/logs/`, Istanbul UI coverage to `coverage/` and `e2e/reports/coverage/`, and runs `go tool covdata textfmt` to generate `coverage/api-e2e.txt` (`[hooks.ts:AfterAll]`, `[servers.ts:startServers]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
