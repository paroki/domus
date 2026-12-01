# migrations

## Overview
Embeds versioned SQL migration files and `atlas.sum` into the Go binary via `embed.FS`. Currently only `embed.go` exists (no `.sql` DDL files are present yet, so `fs.Glob(FS, "*.sql")` returns empty).

## Interface
- `FS` (`[embed.go:FS]`): Exported `embed.FS` populated with `//go:embed *` bundling all files in `migrations/`.

## Invariants
- `//go:embed *` bundles any SQL migration files and `atlas.sum` added to this directory into `FS` (`[embed.go:FS]`).

## Side Effects
- None

## Verification
- Run: `go test ./...`
