# Ref Service

## Overview
Implements business logic, multi-tier authorization (`user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin`), soft-delete code reactivation, ecclesial and civil hierarchy validation, coordinate checks, denormalized leader name sync, and hybrid global+parish lookup resolution.

## Interface
- `[service.go:Service]`, `[service.go:New]`, `[service.go:KlerusInUseChecker]`, `[service.go:SetKlerusInUseChecker]` — Service struct, constructor, and optional cross-feature `klerus` referential check hook.
- `[keuskupan.go:SearchKeuskupan]`, `[keuskupan.go:GetKeuskupan]`, `[keuskupan.go:CreateKeuskupan]`, `[keuskupan.go:UpdateKeuskupan]`, `[keuskupan.go:DeleteKeuskupan]`, `[keuskupan.go:SyncKeuskupanUskup]` — Diocese CRUD and bishop name sync.
- `[kevikepan.go:SearchKevikepan]`, `[kevikepan.go:GetKevikepan]`, `[kevikepan.go:CreateKevikepan]`, `[kevikepan.go:UpdateKevikepan]`, `[kevikepan.go:DeleteKevikepan]`, `[kevikepan.go:SyncKevikepanVikep]` — Vicariate CRUD and vikep name sync.
- `[paroki.go:SearchParoki]`, `[paroki.go:GetParoki]`, `[paroki.go:GetParokiByCode]`, `[paroki.go:CreateParoki]`, `[paroki.go:UpdateParoki]`, `[paroki.go:DeleteParoki]`, `[paroki.go:SyncParokiPastor]` — Parish CRUD, code lookup, and pastor name sync.
- `[lookup.go:SearchLookups]`, `[lookup.go:HasActiveLookup]`, `[lookup.go:GetLookup]`, `[lookup.go:CreateLookup]`, `[lookup.go:UpdateLookup]`, `[lookup.go:DeleteLookup]`, `[lookup.go:Bootstrap]` — Hybrid global/parish lookup CRUD, override resolution, and default `kongregasi` seeding.
- `[sipil.go:ValidateKota]`, `[sipil.go:ValidateKecamatan]`, `[sipil.go:ValidateKelurahan]`, `[sipil.go:SearchKota]`, `[sipil.go:GetKota]`, `[sipil.go:CreateKota]`, `[sipil.go:UpdateKota]`, `[sipil.go:DeleteKota]`, `[sipil.go:SearchKecamatan]`, `[sipil.go:GetKecamatan]`, `[sipil.go:CreateKecamatan]`, `[sipil.go:UpdateKecamatan]`, `[sipil.go:DeleteKecamatan]`, `[sipil.go:SearchKelurahan]`, `[sipil.go:GetKelurahan]`, `[sipil.go:CreateKelurahan]`, `[sipil.go:UpdateKelurahan]`, `[sipil.go:DeleteKelurahan]` — Civil geography validation and CRUD.

## Invariants
- `[keuskupan.go:CreateKeuskupan]` and `[keuskupan.go:DeleteKeuskupan]` require `user:super-admin`; `[keuskupan.go:UpdateKeuskupan]`, `[kevikepan.go:CreateKevikepan]`, `[kevikepan.go:UpdateKevikepan]`, `[kevikepan.go:DeleteKevikepan]`, `[paroki.go:CreateParoki]`, and `[paroki.go:DeleteParoki]` require `user:super-admin` or `tenant:keuskupan-admin` for the target diocese (`requireKeuskupanDirectoryWrite`).
- `[paroki.go:UpdateParoki]` restricts `tenant:paroki-admin` callers to profile fields only (blocking `KeuskupanID`, `KevikepanID`, `IndukID`, `Kode`, `KodeResmi`, `StatusParoki`, `Active`) and blocks `tenant:keuskupan-admin` from moving a parish across dioceses.
- `[paroki.go:validateParokiHierarchy]` enforces same-diocese `kevikepanId`/`indukId`, max depth of 1 for `indukId` (no child-of-child or self-reference), and valid `kotaId -> kecamatanId -> kelurahanId` civil ancestry (`validateCivilHierarchy`).
- `[paroki.go:validateCoordinates]` and `[paroki.go:resolveUpdateCoordinates]` require `latitude` (`[-90, 90]`) and `longitude` (`[-180, 180]`) to be provided as a pair and forbid setting coordinates when `clearCoordinates` is `true`.
- `[lookup.go:SearchLookups]` and `[lookup.go:HasActiveLookup]` merge global and parish lookups by `(category, code)` with parish rows overriding global rows; `[lookup.go:DeleteLookup]` blocks deleting global `kongregasi` codes in use by `klerus`.
- `[keuskupan.go:DeleteKeuskupan]`, `[kevikepan.go:DeleteKevikepan]`, `[paroki.go:DeleteParoki]`, `[sipil.go:DeleteKota]`, `[sipil.go:DeleteKecamatan]`, and `[sipil.go:DeleteKelurahan]` return `ErrInUse` if any child or referencing entity exists.

## Side Effects
- `[lookup.go:Bootstrap]` — Idempotently inserts 10 default global `kongregasi` lookup records (`svd`, `msf`, `sj`, `ofmcap`, `ofm`, `osc`, `cm`, `ocarm`, `scj`, `pr`) into the database.
- `[keuskupan.go:CreateKeuskupan]`, `[keuskupan.go:UpdateKeuskupan]`, `[keuskupan.go:DeleteKeuskupan]`, `[keuskupan.go:SyncKeuskupanUskup]`, `[kevikepan.go:CreateKevikepan]`, `[kevikepan.go:UpdateKevikepan]`, `[kevikepan.go:DeleteKevikepan]`, `[kevikepan.go:SyncKevikepanVikep]`, `[paroki.go:CreateParoki]`, `[paroki.go:UpdateParoki]`, `[paroki.go:DeleteParoki]`, `[paroki.go:SyncParokiPastor]`, `[lookup.go:CreateLookup]`, `[lookup.go:UpdateLookup]`, `[lookup.go:DeleteLookup]`, `[sipil.go:CreateKota]`, `[sipil.go:UpdateKota]`, `[sipil.go:DeleteKota]`, `[sipil.go:CreateKecamatan]`, `[sipil.go:UpdateKecamatan]`, `[sipil.go:DeleteKecamatan]`, `[sipil.go:CreateKelurahan]`, `[sipil.go:UpdateKelurahan]`, `[sipil.go:DeleteKelurahan]` — Mutate reference tables via `internal/ref/repo`.

## Verification
- Run: `go test ./internal/ref/service/...`
