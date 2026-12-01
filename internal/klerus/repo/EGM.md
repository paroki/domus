# Klerus Repository

## Overview
Provides Ent-based PostgreSQL persistence for `klerus` profiles and `klerus_penugasan` assignments, including transactions, keyset-paginated search, single-leader rotation updates, and cross-feature in-use checks.

## Interface
- `[repo.go:Repository]`, `[repo.go:New]`, `[repo.go:Repository.WithTx]`: Ent repository struct, constructor, and transaction wrapper.
- `[repo.go:KlerusInput]`, `[repo.go:KlerusUpdateInput]`, `[repo.go:PenugasanInput]`, `[repo.go:PenugasanUpdateInput]`: Repository mutation input structs.
- `[repo.go:Repository.SearchKlerus]`, `[repo.go:Repository.FindKlerusByID]`, `[repo.go:Repository.KodeExistsActive]`, `[repo.go:Repository.UserLinkedActive]`: Active clergy queries and uniqueness checks.
- `[repo.go:Repository.CreateKlerus]`, `[repo.go:Repository.UpdateKlerus]`, `[repo.go:Repository.SoftDeleteKlerus]`: Clergy profile persistence and soft-deletion.
- `[repo.go:Repository.SearchPenugasan]`, `[repo.go:Repository.FindPenugasanByID]`, `[repo.go:Repository.ListActivePenugasanByKlerus]`, `[repo.go:Repository.HasActivePenugasan]`, `[repo.go:Repository.FindActiveSingleLeader]`: Assignment queries and active-leader lookup.
- `[repo.go:Repository.CreatePenugasan]`, `[repo.go:Repository.UpdatePenugasan]`, `[repo.go:Repository.DeletePenugasan]`, `[repo.go:Repository.CloseActiveAssignmentsByKlerus]`, `[repo.go:Repository.ClosePreviousSingleLeader]`: Assignment CRUD, bulk deactivation, and single-leader auto-rotation.
- `[repo.go:Repository.IsKeuskupanInUse]`, `[repo.go:Repository.IsKevikepanInUse]`, `[repo.go:Repository.IsParokiInUse]`, `[repo.go:Repository.IsKongregasiInUse]`: Reference integrity checks for `ref` entities.

## Invariants
- `[repo.go:Repository.SearchKlerus]`, `[repo.go:Repository.FindKlerusByID]`, `[repo.go:Repository.SearchPenugasan]`, `[repo.go:Repository.FindPenugasanByID]`: Filter out soft-deleted clergy (`klerus.DeletedAtIsNil()`).
- `[repo.go:Repository.SearchKlerus]`, `[repo.go:Repository.SearchPenugasan]`: Fetch `limit + 1` rows ordered by `(created_at DESC, id DESC)` to support keyset cursor pagination and `hasMore` detection.
- `[repo.go:Repository.SoftDeleteKlerus]`: Sets both `deleted_at` and `status = nonaktif`.
- `[repo.go:Repository.CloseActiveAssignmentsByKlerus]`, `[repo.go:Repository.ClosePreviousSingleLeader]`: Marks prior active rows `aktif = false` and populates `tanggal_selesai` only when currently nil and `tanggal_mulai <= endDate/newStartDate`.
- `[repo.go:Repository.DeletePenugasan]`: Hard-deletes the `KlerusPenugasan` row.

## Side Effects
- `[repo.go:Repository.WithTx]`: Opens, commits, or rolls back PostgreSQL transactions via `ent.Client.Tx`.
- `[repo.go:Repository.CreateKlerus]`, `[repo.go:Repository.UpdateKlerus]`, `[repo.go:Repository.SoftDeleteKlerus]`: Mutates rows in the `klerus` table.
- `[repo.go:Repository.CreatePenugasan]`, `[repo.go:Repository.UpdatePenugasan]`, `[repo.go:Repository.DeletePenugasan]`, `[repo.go:Repository.CloseActiveAssignmentsByKlerus]`, `[repo.go:Repository.ClosePreviousSingleLeader]`: Mutates or deletes rows in the `klerus_penugasan` table.

## Verification
- Run: `go test ./internal/klerus/repo/...`
