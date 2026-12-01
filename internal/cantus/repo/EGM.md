# Cantus Repository

## Overview
Provides Ent-based PostgreSQL persistence for the global `cantus` catalog, including transactions, keyset-paginated search, soft deletion, and in-place reactivation by slug.

## Interface
- `[repo.go:Repository]`, `[repo.go:New]`: Ent-backed repository struct and constructor.
- `[repo.go:Repository.WithTx]`: Executes a callback inside an Ent database transaction with rollback on error.
- `[repo.go:Repository.FindByID]`: Queries a non-deleted `ent.Cantus` by UUID.
- `[repo.go:Repository.FindBySlug]`: Queries a non-deleted `ent.Cantus` by exact slug.
- `[repo.go:Repository.FindBySlugIncludeDeleted]`: Queries the most recently updated `ent.Cantus` by slug including soft-deleted rows.
- `[repo.go:Repository.Search]`: Searches non-deleted `ent.Cantus` rows with free-text query, structured filters, and `(created_at DESC, id DESC)` keyset pagination.
- `[repo.go:CreateParams]`, `[repo.go:Repository.Create]`: Inserts a new `ent.Cantus` row.
- `[repo.go:Repository.Reactivate]`: Clears `deleted_at` and overwrites all fields on a soft-deleted `ent.Cantus` row.
- `[repo.go:UpdateParams]`, `[repo.go:Repository.Update]`: Partially updates fields on an existing `ent.Cantus` row (empty strings/slices/maps clear nullable columns).
- `[repo.go:Repository.SoftDelete]`: Sets `deleted_at` on a `ent.Cantus` row.

## Invariants
- `[repo.go:Repository.FindByID]`, `[repo.go:Repository.FindBySlug]`, `[repo.go:Repository.Search]`: All active reads filter by `cantus.DeletedAtIsNil()`.
- `[repo.go:Repository.Search]`: Orders strictly by `(created_at DESC, id DESC)` to match keyset cursor predicates; escapes `%`, `_`, and `\` via `[repo.go:escapeLike]` before `CAST(kredit AS TEXT) ILIKE` and uses `sqljson.ValueContains` for JSON tag filtering.
- `[repo.go:Repository.Update]`: Passing a non-nil pointer to an empty string or an empty non-nil map/slice explicitly clears the corresponding nullable Ent column.

## Side Effects
- `[repo.go:Repository.WithTx]`: Begins, commits, or rolls back a PostgreSQL transaction via `ent.Client.Tx`.
- `[repo.go:Repository.Create]`, `[repo.go:Repository.Reactivate]`, `[repo.go:Repository.Update]`, `[repo.go:Repository.SoftDelete]`: Mutates rows in the `cantus` table.

## Verification
- Run: `go test ./internal/cantus/repo/...`
