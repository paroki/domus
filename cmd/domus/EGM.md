# cmd/domus

## Overview
Executable CLI entrypoint (`package main`) for the Domus backend service. Uses Cobra to expose `serve` and `migrate` subcommands, handles OS termination signals, and wires application configuration, database migrations, Casbin authorization, settings, domain features, and background reminder schedulers into the Fiber HTTP server.

## Interface
- `main()` (`[main.go:main]`): CLI entrypoint with Swaggo API annotations (`@title Domus API`, `@version 0.1.0`, `@BasePath /api`); executes `run()`, logs fatal errors as JSON to `os.Stderr`, and exits with code `1`.
- `newRootCmd()` (`[main.go:newRootCmd]`): Builds the root `domus` Cobra command using build metadata (`[main.go:version]`, `[main.go:commit]`, `[main.go:date]`), `SilenceUsage: true`, `SilenceErrors: true`, and attaches `serve` and `migrate` subcommands.
- `run()` (`[main.go:run]`): Creates a signal-aware context (`os.Interrupt`, `syscall.SIGTERM`) and runs `newRootCmd().ExecuteContext(ctx)`.
- `newMigrateCmd()` (`[migrate.go:newMigrateCmd]`): Defines `domus migrate` to load `app.Config` and execute `app.RunMigrations` with `agent.EnsureMemorySearchSchema`.
- `newServeCmd()` (`[serve.go:newServeCmd]`): Defines `domus serve` to validate startup env, initialize encryption, Sentry, migrations, DB pool, Casbin enforcer, optional SMTP OTP mailer, domain features (`user`, `ref`, `klerus`, `tenant`, `umat`, `cantus`, `org`, `event`, `liturgi`, `setting`, `agent`), authz/setting registrations, bootstraps, reminder schedulers, and the Fiber HTTP server.

## Invariants
- Startup environment validation (`app.ValidateStartupEnv`) and cipher creation (`crypt.New`) must succeed before Sentry initialization, migrations, or opening the database pool (`[serve.go:newServeCmd]`).
- Database migrations (`app.RunMigrations` with `agent.EnsureMemorySearchSchema`) execute before opening the runtime DB pool and constructing feature services (`[serve.go:newServeCmd]`).
- Feature cross-dependencies (`SetKlerusInUseChecker`, `SetParokiTenantDirectory`, `SetInviteJoiner`, `SetInUseChecker`, `SetIdentityExtractor`, `SetCensusVerifier`, `SetPartiturExtractor`) are wired before `authz.RegisterFeatures`, `setting.RegisterFeatures`, `settingStore.Load`, and `Bootstrap` calls (`[serve.go:newServeCmd]`).
- The SMTP OTP sender is attached to `userFeature` only when `strings.TrimSpace(cfg.SMTPHost) != ""` (`[serve.go:newServeCmd]`).
- `settingFeature` enforces authentication (`AuthenticateMiddleware`, `RequireAuth`) and `user.PermUsers` read/write permissions (`[serve.go:newServeCmd]`).

## Side Effects
- Registers OS signal notifications for `os.Interrupt` and `syscall.SIGTERM` (`[main.go:run]`).
- Writes JSON error output to `os.Stderr` and calls `os.Exit(1)` on fatal error (`[main.go:main]`).
- Applies database migrations and ensures memory search schema via `app.RunMigrations` (`[migrate.go:newMigrateCmd]`, `[serve.go:newServeCmd]`).
- Initializes Sentry reporting and flushes pending events on exit (`[serve.go:newServeCmd]`).
- Opens a PostgreSQL connection pool via `app.OpenDBPool` and closes it on shutdown (`[serve.go:newServeCmd]`).
- Initializes an SMTP mailer when `cfg.SMTPHost` is non-empty (`[serve.go:newServeCmd]`).
- Mutates database and Casbin policy state during `authz.RegisterFeatures`, `settingStore.Load`, `userFeature.Bootstrap`, and `refFeature.Bootstrap` (`[serve.go:newServeCmd]`).
- Starts background reminder schedulers for `eventFeature` and `liturgiFeature` on a 1-minute interval (`[serve.go:newServeCmd]`).
- Binds and serves HTTP traffic via `app.New(cfg, fiberApp, logger).Serve(ctx)` (`[serve.go:newServeCmd]`).

## Verification
- Run: `go test ./...`
