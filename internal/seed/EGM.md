# Seed

## Overview
Master reference data seeder for Indonesian civil geography (`kota`, `kecamatan`, `kelurahan`), global lookups (`status_paroki`), ecclesial hierarchy (`keuskupan`, `kevikepan`, `paroki`), parish territory (`wilayah`, `lingkungan`), and `umat_referensi`. Snapshot files (`.json.gz` or `.json`, exported from the `scraper` project) are uploaded manually by a superadmin via UI or supplied via CLI `--file` — no archive is committed to git or embedded in the binary.

## Interface
- `[feature.go:PermMasterData]` — Casbin permission `seed:master-data`, granted exclusively to `user.RoleSuperAdmin`.
- `[feature.go:NewFeature]` — HTTP `app.Feature` + `authz.PermissionRegistrar` exposing `GET /api/seed` (live DB counts + running progress) and `POST /api/seed` (`multipart/form-data` file upload with `atomic.Bool` concurrency guard).
- `[seed.go:Snapshot]`, `[seed.go:Options]`, `[seed.go:Progress]`, `[seed.go:Report]` — Snapshot container, execution options (`Update`, `Logger`, `OnProgress`), step progress, and affected-row summary.
- `[seed.go:DecodeAuto]`, `[seed.go:DecodeGzip]`, `[seed.go:DecodeFile]` — Decodes gzipped (`.json.gz`) or plain `.json` snapshots with a 64 MiB decompressed safety limit.
- `[seed.go:RunSnapshot]` — Executes batched transactional seeding in dependency order with per-table progress callbacks.

## Invariants
- Triggered manually only (superadmin UI `/settings/system/seed` upload or CLI `domus seed --file <path> [--update]`); never runs automatically on `domus serve` startup.
- Default mode (`Options.Update == false`) is strictly insert-only (`ON CONFLICT DO NOTHING`) so live admin edits are never overwritten; `Options.Update == true` enables `ON CONFLICT DO UPDATE`.
- Natural keys (`kode`, `code`) match `scraper.exporters.domus` slugs for idempotent reconciliation with future `domus:umat` exports.
- Snapshot archives are never committed to the Domus repository.

## Side Effects
- `[seed.go:RunSnapshot]` — Mutates `kota`, `kecamatan`, `kelurahan`, `lookups`, `keuskupan`, `kevikepan`, `paroki`, `wilayah`, `lingkungan`, and `umat_referensi` tables inside a single PostgreSQL transaction.

## Verification
- Run: `go test -race ./internal/seed/...`
