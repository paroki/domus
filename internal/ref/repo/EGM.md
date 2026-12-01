# Ref Repository

## Overview
Provides Ent-backed persistence, transaction wrapping, soft-delete reactivation, denormalized leader name sync, and cross-table referential-integrity usage checks for `Keuskupan`, `Kevikepan`, `Paroki`, `Lookup`, `Kota`, `Kecamatan`, and `Kelurahan`.

## Interface
- `[repo.go:Repository]`, `[repo.go:New]`, `[repo.go:WithTx]` — Repository struct, constructor, and SQL transaction wrapper.
- `[keuskupan.go:KeuskupanInput]`, `[keuskupan.go:KeuskupanUpdate]`, `[keuskupan.go:SearchKeuskupan]`, `[keuskupan.go:FindKeuskupanByID]`, `[keuskupan.go:FindKeuskupanByKodeIncludeDeleted]`, `[keuskupan.go:CreateKeuskupan]`, `[keuskupan.go:ReactivateKeuskupan]`, `[keuskupan.go:UpdateKeuskupan]`, `[keuskupan.go:SoftDeleteKeuskupan]`, `[keuskupan.go:SyncKeuskupanUskup]`, `[keuskupan.go:HasActiveParokiByKeuskupan]`, `[keuskupan.go:HasParokiByKeuskupan]`, `[keuskupan.go:HasUmatSakramenByKeuskupan]`, `[keuskupan.go:HasTenantByKeuskupan]` — Diocese persistence and usage checks.
- `[kevikepan.go:KevikepanInput]`, `[kevikepan.go:SearchKevikepan]`, `[kevikepan.go:FindKevikepanByID]`, `[kevikepan.go:FindKevikepanByKeuskupanAndKodeIncludeDeleted]`, `[kevikepan.go:CreateKevikepan]`, `[kevikepan.go:ReactivateKevikepan]`, `[kevikepan.go:UpdateKevikepan]`, `[kevikepan.go:SoftDeleteKevikepan]`, `[kevikepan.go:SyncKevikepanVikep]`, `[kevikepan.go:HasKevikepanByKeuskupan]`, `[kevikepan.go:HasParokiByKevikepan]` — Vicariate persistence and usage checks.
- `[paroki.go:ParokiInput]`, `[paroki.go:ParokiUpdate]`, `[paroki.go:SearchParoki]`, `[paroki.go:FindParokiByID]`, `[paroki.go:FindParokiByKode]`, `[paroki.go:FindParokiByKodeIncludeDeleted]`, `[paroki.go:CreateParoki]`, `[paroki.go:ReactivateParoki]`, `[paroki.go:UpdateParoki]`, `[paroki.go:SoftDeleteParoki]`, `[paroki.go:SyncParokiPastor]`, `[paroki.go:HasChildParoki]`, `[paroki.go:HasParokiChildren]` — Parish persistence and cross-module dependency checks.
- `[lookup.go:LookupInput]`, `[lookup.go:ListGlobalLookups]`, `[lookup.go:ListParokiLookups]`, `[lookup.go:FindLookupByID]`, `[lookup.go:FindLookupByKeyIncludeDeleted]`, `[lookup.go:CreateLookup]`, `[lookup.go:ReactivateLookup]`, `[lookup.go:UpdateLookup]`, `[lookup.go:SoftDeleteLookup]` — Global and parish lookup persistence.
- `[sipil.go:KotaInput]`, `[sipil.go:KecamatanInput]`, `[sipil.go:KelurahanInput]`, `[sipil.go:SearchKota]`, `[sipil.go:FindKotaByID]`, `[sipil.go:CreateKota]`, `[sipil.go:ReactivateKota]`, `[sipil.go:UpdateKota]`, `[sipil.go:SoftDeleteKota]`, `[sipil.go:SearchKecamatan]`, `[sipil.go:FindKecamatanByID]`, `[sipil.go:FindKecamatanInKota]`, `[sipil.go:CreateKecamatan]`, `[sipil.go:ReactivateKecamatan]`, `[sipil.go:UpdateKecamatan]`, `[sipil.go:SoftDeleteKecamatan]`, `[sipil.go:SearchKelurahan]`, `[sipil.go:FindKelurahanByID]`, `[sipil.go:FindKelurahanInKecamatan]`, `[sipil.go:CreateKelurahan]`, `[sipil.go:ReactivateKelurahan]`, `[sipil.go:UpdateKelurahan]`, `[sipil.go:SoftDeleteKelurahan]` (plus `Has*` dependency checks across `Keuskupan`, `Paroki`, `Keluarga`, `Umat`) — Civil region CRUD and usage checks.

## Invariants
- `[paroki.go:HasParokiChildren]` checks child `Paroki`, `Wilayah`, `Lingkungan`, `Lookup`, `Organization`, `Event`, `AgentSession`, `AgentMemory`, `Keluarga`, `Umat`, `LiturgiBidang`, `LiturgiPetugas`, `LiturgiLagu`, `Tenant`, and `UmatSakramen` before allowing parish soft-deletion.
- `[paroki.go:SearchParoki]` filters `memberUserID` through active non-deleted `Tenant` rows (`ScopeTypeParoki`) joined with `TenantMember`.
- `[keuskupan.go:SearchKeuskupan]`, `[kevikepan.go:SearchKevikepan]`, `[paroki.go:SearchParoki]`, `[sipil.go:SearchKota]`, `[sipil.go:SearchKecamatan]`, and `[sipil.go:SearchKelurahan]` exclude soft-deleted rows (`DeletedAtIsNil`) and order by `created_at DESC, id DESC`.

## Side Effects
- `[repo.go:WithTx]` — Opens, commits, or rolls back SQL transactions via `ent.Client.Tx`.
- `[keuskupan.go:CreateKeuskupan]`, `[keuskupan.go:UpdateKeuskupan]`, `[keuskupan.go:SoftDeleteKeuskupan]`, `[keuskupan.go:SyncKeuskupanUskup]`, `[kevikepan.go:CreateKevikepan]`, `[kevikepan.go:UpdateKevikepan]`, `[kevikepan.go:SoftDeleteKevikepan]`, `[kevikepan.go:SyncKevikepanVikep]`, `[paroki.go:CreateParoki]`, `[paroki.go:UpdateParoki]`, `[paroki.go:SoftDeleteParoki]`, `[paroki.go:SyncParokiPastor]`, `[lookup.go:CreateLookup]`, `[lookup.go:UpdateLookup]`, `[lookup.go:SoftDeleteLookup]`, `[sipil.go:CreateKota]`, `[sipil.go:UpdateKota]`, `[sipil.go:SoftDeleteKota]`, `[sipil.go:CreateKecamatan]`, `[sipil.go:UpdateKecamatan]`, `[sipil.go:SoftDeleteKecamatan]`, `[sipil.go:CreateKelurahan]`, `[sipil.go:UpdateKelurahan]`, `[sipil.go:SoftDeleteKelurahan]` — Execute Ent mutations against reference tables.

## Verification
- Run: `go test ./internal/ref/repo/...`
