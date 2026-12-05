# internal/app

## Overview
Application bootstrap and infrastructure wiring package for Domus. Loads and validates environment configuration, initializes structured JSON logging and Sentry telemetry, opens PostgreSQL/Ent pools with ParadeDB/pgvector extension verification, runs SQL or Ent schema migrations, builds the Fiber v3 HTTP/MCP/SPA server, and serves graceful HTTP shutdown.

## Interface
- Configuration and startup validation: `Config`, `StartupOAuthConfig`, `GetConfig(ctx) (Config, error)`, and `ValidateStartupEnv(cfg, oauth, logger) error` `[config.go:Config,config.go:StartupOAuthConfig,config.go:GetConfig,config.go:ValidateStartupEnv]`
- Database pool initialization: `OpenDB(ctx, cfg) (*ent.Client, error)` and `OpenDBPool(ctx, cfg) (*ent.Client, *sql.DB, string, error)` `[db.go:OpenDB,db.go:OpenDBPool]`
- Server lifecycle and feature wiring: `Domus`, `New(cfg, fiber, logger) *Domus`, `(*Domus).Serve(ctx) error`, and `wireFeatures(...)` (wires `event.Feature` with `WithPublicURL`, `WithCrypt`, `WithGowa`, `WithMailer`, `SetPlaceReader`, and `placeFeature.SetEventInUseChecker(eventFeature.HasPublicEventUsingPlace)`) `[domus.go:Domus,domus.go:New,domus.go:Domus.Serve,domus.go:wireFeatures]`
- Feature mounting contract: `Feature` interface (`Register(api fiber.Router)`) `[feature.go:Feature]`
- Fiber HTTP/MCP/SPA assembly: `GetFiber(cfg, logger, features...) *fiber.App` `[fiber.go:GetFiber]`
- Logging and telemetry: `GetLogger(cfg) *slog.Logger` and `InitSentry(cfg) (func(), error)` `[logger.go:GetLogger,sentry.go:InitSentry]`
- Schema migrations: `SchemaHook` and `RunMigrations(ctx, cfg, logger, hooks...) error` `[migrate.go:SchemaHook,migrate.go:RunMigrations]`

## Invariants
- `ValidateStartupEnv` requires a valid `APP_SECRET` (`crypt.New`), rejects partial SMTP auth (`APP_SMTP_USER`/`APP_SMTP_PASS` without pair or `APP_SMTP_HOST`), rejects partial or invalid GOWA config (`APP_GOWA_BASE_URL` required when other `APP_GOWA_*` vars are set, `APP_GOWA_BASIC_USER`/`APP_GOWA_BASIC_PASS` paired), rejects partial or invalid S3 config (`APP_S3_ENDPOINT`, `APP_S3_BUCKET`, `APP_S3_ACCESS_KEY_ID`, `APP_S3_SECRET_ACCESS_KEY` must all be set together), and rejects partial Google/GitHub OAuth2 pairs `[config.go:ValidateStartupEnv,config.go:validateHostWithOptionalAuth,config.go:validateGowaConfig,config.go:validateS3Config,config.go:validateOAuthPair]`
- `OpenDBPool` and `openRawDB` accept only `postgres://` or `postgresql://` URLs and enforce that both `vector` and `pg_search` PostgreSQL extensions are installed `[db.go:OpenDBPool,db.go:requiredPostgresExtensions,db.go:checkPostgresExtensions,migrate.go:openRawDB]`
- `RunMigrations` uses non-destructive `client.Schema.Create` plus `SchemaHook` callbacks when `cfg.AutoMigrate` is `true`, and otherwise applies embedded `migrations.FS` `*.sql` files in sorted order inside per-file transactions with SHA-256 checksum verification against `schema_migrations` `[migrate.go:RunMigrations,migrate.go:runMigrationsFromFS]`
- `GetFiber` sets `WriteTimeout: 0` (to allow long-lived SSE streams), `BodyLimit: 25 MiB`, strict JSON field-name struct validation (`newStructValidator`), CORS allowlist with Tauri origins plus `APP_CORS_ORIGINS`, mounts `/api/health`, feature routes, `/mcp` + `/mcp/*`, and SPA fallback bypassing `/api` and `/mcp` `[fiber.go:GetFiber,fiber.go:mountSPA,fiber.go:allowedCORSOrigins,validator.go:newStructValidator]`
- `(*Domus).Serve` binds `0.0.0.0:<Port>` with a 10-second graceful shutdown timeout and drains `waCoordinator.Shutdown` and `eventFeature.Shutdown` before closing HTTP `[domus.go:Domus.Serve]`

## Side Effects
- Reads process environment variables via `envconfig.Process` `[config.go:GetConfig]`
- Sets the global default `slog` JSON logger writing to `os.Stdout` `[logger.go:GetLogger]`
- Initializes the global `sentry-go` client (with `TracesSampleRate: 0.1`) and captures panics and `>= 500` HTTP errors via `sentryMiddleware` `[sentry.go:InitSentry,sentry.go:sentryMiddleware]`
- Opens PostgreSQL network connections via `pgx`, creates `schema_migrations`, and executes DDL/SQL migrations `[db.go:OpenDBPool,migrate.go:RunMigrations]`
- Starts a TCP HTTP listener on `0.0.0.0:<Port>` and invokes `SetMCPServer` on features implementing the binder interface `[domus.go:Domus.Serve,fiber.go:GetFiber]`

## Verification
- Run: `go test ./internal/app`
