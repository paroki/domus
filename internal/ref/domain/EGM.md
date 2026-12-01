# Ref Domain

## Overview
Defines request/response DTOs and sentinel errors for ecclesial reference directories (`Keuskupan`, `Kevikepan`, `Paroki`), Indonesian civil geography (`Kota`, `Kecamatan`, `Kelurahan`), and hybrid global/parish-scoped `Lookup` tables.

## Interface
- `[dto.go:KeuskupanResponse]`, `[dto.go:KeuskupanSearchFilter]`, `[dto.go:SearchKeuskupanRequest]`, `[dto.go:CreateKeuskupanRequest]`, `[dto.go:UpdateKeuskupanRequest]` — Diocese (`Keuskupan`) CRUD and search DTOs.
- `[dto.go:KevikepanResponse]`, `[dto.go:KevikepanSearchFilter]`, `[dto.go:SearchKevikepanRequest]`, `[dto.go:CreateKevikepanRequest]`, `[dto.go:UpdateKevikepanRequest]` — Vicariate (`Kevikepan`) CRUD and search DTOs.
- `[dto.go:ParokiResponse]`, `[dto.go:ParokiSearchFilter]`, `[dto.go:SearchParokiRequest]`, `[dto.go:CreateParokiRequest]`, `[dto.go:UpdateParokiRequest]` — Parish (`Paroki`) CRUD and search DTOs.
- `[dto.go:LookupResponse]`, `[dto.go:LookupSearchFilter]`, `[dto.go:SearchLookupsRequest]`, `[dto.go:CreateLookupRequest]`, `[dto.go:UpdateLookupRequest]` — Global and parish-scoped lookup DTOs.
- `[dto.go:KotaResponse]`, `[dto.go:KotaSearchFilter]`, `[dto.go:SearchKotaRequest]`, `[dto.go:CreateKotaRequest]`, `[dto.go:UpdateKotaRequest]` — City/regency (`Kota`) DTOs.
- `[dto.go:KecamatanResponse]`, `[dto.go:KecamatanSearchFilter]`, `[dto.go:SearchKecamatanRequest]`, `[dto.go:CreateKecamatanRequest]`, `[dto.go:UpdateKecamatanRequest]` — District (`Kecamatan`) DTOs.
- `[dto.go:KelurahanResponse]`, `[dto.go:KelurahanSearchFilter]`, `[dto.go:SearchKelurahanRequest]`, `[dto.go:CreateKelurahanRequest]`, `[dto.go:UpdateKelurahanRequest]` — Subdistrict/village (`Kelurahan`) DTOs.
- `[errors.go:ErrKeuskupanNotFound]`, `[errors.go:ErrKevikepanNotFound]`, `[errors.go:ErrKotaNotFound]`, `[errors.go:ErrKecamatanNotFound]`, `[errors.go:ErrKelurahanNotFound]`, `[errors.go:ErrParokiNotFound]`, `[errors.go:ErrLookupNotFound]`, `[errors.go:ErrCodeConflict]`, `[errors.go:ErrInUse]`, `[errors.go:ErrRefForbidden]`, `[errors.go:ValidationError]` — Domain sentinel errors and 422 field validation error constructor.

## Invariants
- `[dto.go:LookupSearchFilter]` constrains `Scope` to `all`, `global`, or `paroki`.

## Side Effects
- None

## Verification
- Run: `go test ./internal/ref/domain/...`
