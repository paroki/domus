# Klerus Service

## Overview
Implements business logic for clergy profiles and assignments: scoped RBAC (`user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`), slug generation, E.164 phone/email normalization, kongregasi lookup validation, single-leader auto-rotation, and write-through synchronization of leader display names to the `ref` feature.

## Interface
- `[service.go:RefPort]`: Cross-feature port for validating `keuskupan`/`kevikepan`/`paroki`/global `kongregasi` lookups and syncing unit leader display names (`SyncKeuskupanUskup`, `SyncKevikepanVikep`, `SyncParokiPastor`).
- `[service.go:Service]`, `[service.go:New]`: Service struct and constructor backed by `*repo.Repository`, `*authz.Enforcer`, and `RefPort`.
- `[service.go:Service.SearchKlerus]`, `[service.go:Service.GetKlerus]`, `[service.go:Service.CreateKlerus]`, `[service.go:Service.UpdateKlerus]`, `[service.go:Service.DeleteKlerus]`: Clergy profile queries and mutations.
- `[service.go:Service.SearchPenugasan]`, `[service.go:Service.CreatePenugasan]`, `[service.go:Service.UpdatePenugasan]`, `[service.go:Service.DeletePenugasan]`: Assignment queries, mutations, and leader rotation/sync.
- `[service.go:Service.IsKeuskupanInUseByKlerus]`, `[service.go:Service.IsKevikepanInUseByKlerus]`, `[service.go:Service.IsParokiInUseByKlerus]`, `[service.go:Service.IsKongregasiInUseByKlerus]`: Reference in-use checks exposed for `ref` deletion guards.

## Invariants
- `[service.go:Service.requireKlerusProfileWrite]`: Creating, updating, or deleting a clergy profile requires `user:super-admin` or `tenant:keuskupan-admin` for the clergy's `keuskupanId` (and new `keuskupanId` when reassigned).
- `[service.go:Service.requirePenugasanWrite]`: Mutating assignments requires `user:super-admin`, `tenant:keuskupan-admin` for the unit's resolved `keuskupanId`, or `tenant:paroki-admin` for `paroki`-scoped assignments.
- `[service.go:Service.normalizeAndValidateKongregasi]`: Clears `kongregasi` for `diosesan` clergy; requires an active global `kongregasi` lookup code for `religius` clergy.
- `[service.go:normalizeKode]`, `[service.go:Service.generateUniqueKode]`, `[service.go:normalizePhonePtr]`, `[service.go:normalizeEmailPtr]`: Enforces `^[a-z0-9][a-z0-9_-]{1,63}$` unique active `kode` (auto-slugified if omitted), normalizes Indonesian `0...`/`62...` phones to E.164, and validates emails via `mail.ParseAddress`.
- `[service.go:Service.UpdateKlerus]`: Setting status to `wafat` or `emeritus` atomically closes all active assignments in `repo.WithTx` and re-syncs affected single-leader reference units; changing `nama`, `tahbisan`, `jenis`, or `kongregasi` re-syncs all active single-leader units.
- `[service.go:Service.DeleteKlerus]`: Rejects deletion with `domain.ErrKlerusInUse` if any active assignment exists.
- `[service.go:Service.CreatePenugasan]`, `[service.go:Service.UpdatePenugasan]`: Validates `(scopeType, jabatan)` and `tanggalSelesai >= tanggalMulai`; auto-closes previous active single-leader assignments inside `repo.WithTx` before persisting, then syncs leader display names via `[service.go:Service.syncUnitLeader]`.

## Side Effects
- `[service.go:Service.CreateKlerus]`, `[service.go:Service.UpdateKlerus]`, `[service.go:Service.DeleteKlerus]`, `[service.go:Service.CreatePenugasan]`, `[service.go:Service.UpdatePenugasan]`, `[service.go:Service.DeletePenugasan]`: Persists mutations to PostgreSQL via `repo.Repository`.
- `[service.go:Service.syncUnitLeader]`: Performs write-through updates to `ref` (`SyncKeuskupanUskup`, `SyncKevikepanVikep`, `SyncParokiPastor`) whenever single-leader assignments or leader display names change.

## Verification
- Run: `go test ./internal/klerus/service/...`
