# Klerus Domain

## Overview
Defines domain constants, Casbin permission identifier, liturgical display-name formatting, scope-to-position rules, single-leader rotation predicates, request/response DTOs, and sentinel errors for clergy (`klerus`) profiles and assignments (`penugasan`).

## Interface
- `[dto.go:PermKlerus]` (`authz.Permission("klerus", "klerus")`): Casbin permission identifier for the klerus feature.
- `[dto.go:TahbisanDiakon]`, `[dto.go:TahbisanImam]`, `[dto.go:TahbisanUskup]`, `[dto.go:JenisDiosesan]`, `[dto.go:JenisReligius]`, `[dto.go:StatusAktif]`, `[dto.go:StatusCutiStudi]`, `[dto.go:StatusEmeritus]`, `[dto.go:StatusWafat]`, `[dto.go:StatusNonaktif]`: Clergy ordination, type, and lifecycle status constants.
- `[dto.go:ScopeKeuskupan]`, `[dto.go:ScopeKevikepan]`, `[dto.go:ScopeParoki]`, `[dto.go:JabatanUskup]`, `[dto.go:JabatanVikjen]`, `[dto.go:JabatanSekjen]`, `[dto.go:JabatanEkonom]`, `[dto.go:JabatanVikep]`, `[dto.go:JabatanPastorKepala]`, `[dto.go:JabatanPastorRekan]`, `[dto.go:JabatanAdministratorParoki]`, `[dto.go:JabatanDiakon]`, `[dto.go:JabatanLainnya]`: Assignment scope and position constants.
- `[dto.go:KongregasiSingkatan]`: Formats a kongregasi lookup code into its canonical display abbreviation (falling back to uppercase).
- `[dto.go:FormatNamaTampilan]`: Computes the dynamic liturgical display name (`Mgr.`, `RD. ..., Pr`, `RP. ...`, `Diakon ...`).
- `[dto.go:IsValidScopeJabatan]`, `[dto.go:IsSingleLeaderJabatan]`: Validates `(scopeType, jabatan)` pairings and identifies auto-rotating single-leader positions.
- `[dto.go:KlerusPenugasanResponse]`, `[dto.go:KlerusResponse]`, `[dto.go:KlerusSearchFilter]`, `[dto.go:SearchKlerusRequest]`, `[dto.go:CreateKlerusRequest]`, `[dto.go:UpdateKlerusRequest]`, `[dto.go:KlerusPenugasanSearchFilter]`, `[dto.go:SearchKlerusPenugasanRequest]`, `[dto.go:CreateKlerusPenugasanRequest]`, `[dto.go:UpdateKlerusPenugasanRequest]`: Profile and assignment DTOs.
- `[errors.go:ErrKlerusNotFound]`, `[errors.go:ErrKlerusPenugasanNotFound]`, `[errors.go:ErrKlerusCodeConflict]`, `[errors.go:ErrKlerusUserAlreadyLinked]`, `[errors.go:ErrKlerusInUse]`, `[errors.go:ErrKlerusForbidden]`, `[errors.go:ValidationError]`: Sentinel errors and field-level validation helper.

## Invariants
- `[dto.go:IsValidScopeJabatan]`: Allowed positions are strictly partitioned by scope (`keuskupan`: `uskup|vikjen|sekjen|ekonom|lainnya`; `kevikepan`: `vikep|lainnya`; `paroki`: `pastor_kepala|pastor_rekan|administrator_paroki|diakon|lainnya`).
- `[dto.go:IsSingleLeaderJabatan]`: Single-leader auto-rotating positions are `keuskupan/uskup`, `kevikepan/vikep`, and `paroki/(pastor_kepala|administrator_paroki)`.
- `[dto.go:FormatNamaTampilan]`: Diocesan priests (`imam` + `diosesan`) always format as `RD. <nama>, Pr`; religious priests format as `RP. <nama>[, <singkatan>]`; bishops format as `Mgr. <nama>[, <singkatan>]`.

## Side Effects
- None

## Verification
- Run: `go test ./internal/klerus/domain/...`
