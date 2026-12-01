# Domus Blueprint

## System Overview

Domus is a single-binary Go modular monolith (`cmd/domus` + `internal/*`) serving a Fiber v3 HTTP API, a Streamable HTTP MCP server, and an embedded React Router v8 SPA (`ui/app`, packaged for desktop/mobile via Tauri v2 in `ui/src-tauri`). Persistence is backed by PostgreSQL/ParadeDB via Ent ORM (`ent/` + `migrations/`) with `pgvector` (`halfvec(768)`) and `pg_search` (BM25) extensions, AES-256-GCM encryption at rest (`internal/platform/crypt`), and Casbin v3 domain-scoped RBAC (`internal/platform/authz`).

## Local Interface & Invariants

- **Atlas Migration Config** (`atlas.hcl`): Defines `dev_url` defaulting to `ATLAS_DEV_URL` or `docker://paradedb/paradedb:latest-pg18/dev?search_path=public` `[atlas.hcl:dev_url]`, and `local`/`ci` environments reading `ent://ent/schema` into `file://migrations` `[atlas.hcl:env.local]`, `[atlas.hcl:env.ci]`.
- **Atlas Destructive Diff Guard**: Both `local` and `ci` environments skip `drop_column` and `drop_index` during schema diff generation `[atlas.hcl:env.local]`, `[atlas.hcl:env.ci]`.
- **Commitlint Config** (`commitlint.config.ts`): Exports `Configuration` extending `@commitlint/config-conventional` with required scopes `api|ui|deps|release|tools|deploy|docs` and 80-char header/body line limits `[commitlint.config.ts:Configuration]`.

## Subdirectories & System Boundaries

- **docs/designs**: [./docs/designs/SITEMAP.md](./docs/designs/SITEMAP.md) — Canonical EGM technical and feature design specifications.

- **cmd**: [./cmd/EGM.md](./cmd/EGM.md) — Executable CLI entrypoint (`cmd/domus`) exposing Cobra `serve` and `migrate` commands, OS signal handling, and full dependency wiring.
- **e2e**: [./e2e/EGM.md](./e2e/EGM.md) — Cucumber.js + Playwright end-to-end test suite, domain Page Objects (`e2e/pages`), step definitions (`e2e/steps`), and full-stack test harness (`e2e/support`).
- **internal**: [./internal/EGM.md](./internal/EGM.md) — Go vertical feature slices (`agent`, `cantus`, `event`, `klerus`, `liturgi`, `org`, `ref`, `tenant`, `umat`, `user`), application bootstrap (`app`), and shared infrastructure (`platform`).
- **migrations**: [./migrations/EGM.md](./migrations/EGM.md) — Embedded SQL migration filesystem (`embed.FS`) bundled into the Go binary for startup and CLI migrations.
- **testutil**: [./testutil/EGM.md](./testutil/EGM.md) — Shared Fiber v3 HTTP API test suite (`ApiTestSuite`), schema-isolated PostgreSQL/ParadeDB Ent test client helpers, and generated mocks.
- **ui**: [./ui/EGM.md](./ui/EGM.md) — React Router v8 SPA (`ui/app`) with Tailwind CSS v4, Go `embed.FS` distribution (`ui/embed.go`), and Tauri v2 native desktop/mobile wrapper (`ui/src-tauri`).

## Global Invariants

- **Startup Order & Secret Validation**: Environment validation (`APP_SECRET`, OAuth2/SMTP pair completeness) and AES-256-GCM cipher initialization run before Sentry, database migrations, and runtime pool setup `[cmd/domus/serve.go:newServeCmd]`, `[internal/app/config.go:ValidateStartupEnv]`, `[internal/platform/crypt/crypt.go:New]`.
- **Database Extensions & Ent Runtime**: PostgreSQL connections require `vector` and `pg_search` extensions `[internal/app/db.go:OpenDBPool]`, and callers executing Ent mutations must blank-import `ent/runtime` so schema defaults, validators, and audit hooks are wired `[ent/runtime/runtime.go:init]`.
- **Multi-Tenant & RBAC Isolation**: Tenant-scoped HTTP endpoints, MCP tools, and frontend API clients propagate active `X-Keuskupan-Id` and `X-Paroki-Id` headers and enforce Casbin domain policies (`global`, `keuskupan:<id>`, `paroki:<id>`, `org:<id>`) `[internal/platform/authx/principal.go:RequireTenant]`, `[internal/platform/authz/authz.go:Enforcer]`, `[ui/app/shared/api/client.ts:api]`.
- **Encryption & Redaction at Rest/Boundary**: Sensitive PII (`NIK`, `Nomor KK`), LLM provider API keys, and secret settings are encrypted at rest via `crypt.Cipher` `[internal/platform/crypt/crypt.go:Cipher]`, `[internal/agent/providers.go:encryptAPIKey]`, `[internal/platform/setting/setting.go:Store]`; upstream LLM/Telegram errors redact secrets `[internal/agent/driver/driver.go:redactAPIKey]`, `[internal/platform/telegram/telegram.go:Client.redactErr]`.
- **Strict API Envelopes & SPA Embedding**: HTTP responses use mutually exclusive `{ data, meta, error }` envelopes `[internal/platform/httpx/response.go:Envelope.MarshalJSON]`; `ui/` builds with `ssr: false` so `build/client` embeds cleanly into the Go binary `[ui/react-router.config.ts:ssr]`, `[ui/embed.go:DistFS]`.

## Global Side Effects

- **Database & Migrations**: Applies Ent/SQL schema migrations and ParadeDB BM25/HNSW memory search DDL, and reads/writes all 42 Ent entity tables plus `casbin_rules` `[internal/app/migrate.go:RunMigrations]`, `[internal/agent/repo/repo.go:EnsureMemorySearchSchema]`, `[ent/client.go:Open]`.
- **Background Schedulers & Network Servers**: Serves Fiber v3 HTTP/MCP/SPA traffic on `0.0.0.0:<Port>` and runs 1-minute event and liturgy reminder goroutines with 22:00–06:00 local quiet-hour suppression `[internal/app/domus.go:Domus.Serve]`, `[internal/event/service/reminder.go:Service.StartReminderScheduler]`, `[internal/liturgi/service/notification.go:StartReminderScheduler]`.
- **External Integrations**: Executes outbound calls to configured LLM providers, S3-compatible object storage, SMTP mailers, FCM/APNs push endpoints, GOWA WhatsApp, Telegram Bot API, and Sentry `[internal/agent/driver/eino_model.go:Registry.NewChatModel]`, `[internal/platform/s3x/s3x.go:Client]`, `[internal/platform/mailx/mailx.go:Mailer.Send]`, `[internal/platform/pushx/pushx.go:Sender]`, `[internal/platform/gowa/gowa.go:Client]`, `[internal/platform/telegram/telegram.go:Client]`.
- **Client & Native Storage**: Web/Tauri clients persist theme, server URL, and active keuskupan in `localStorage` and store native session Bearer tokens in the OS keyring (`id.paroki.domus` / `session_token`) `[ui/app/shared/theme/theme.tsx:ThemeProvider]`, `[ui/app/shared/api/serverUrl.ts:setServerUrl]`, `[ui/src-tauri/src/lib.rs:set_auth_token]`.

## System Verification

- Go backend & Ent tests: `go test ./...`
- Frontend unit tests & typecheck (from `ui/`): `bun run test` / `bun run typecheck`
- Tauri Rust tests (from `ui/src-tauri/`): `cargo test`
- End-to-end suite (from `e2e/`): `bun run e2e` / `bun run typecheck`
