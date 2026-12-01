# Umat Domain (`internal/umat/domain`)

## Overview
Defines the data transfer objects (DTOs), Casbin role/permission constants, reference lookup category whitelist, deterministic PII masking helper, and sentinel domain errors for the parishioner (`umat`), household (`keluarga`), sacramental history (`sakramen`), identity document (`dokumen`), and reference dictionary (`referensi`) feature.

## Interface
- Casbin roles and permissions: `RoleAdmin` (`umat:admin`), `PermKeluarga` (`umat:keluarga`), `PermUmat` (`umat:umat`), `PermReferensi` (`umat:referensi`) `[dto.go:RoleAdmin,PermKeluarga,PermUmat,PermReferensi]`
- Referensi categories: `AllowedReferensiCategories`, `IsAllowedReferensiCategory` `[dto.go:AllowedReferensiCategories,IsAllowedReferensiCategory]`
- PII masking: `MaskPII` `[dto.go:MaskPII]`
- Keluarga DTOs: `KeluargaListItemResponse`, `KeluargaAnggotaSummary`, `KeluargaDetailResponse`, `KeluargaSearchFilter`, `SearchKeluargaRequest`, `CreateKeluargaRequest`, `UpdateKeluargaRequest` `[dto.go:KeluargaListItemResponse,KeluargaAnggotaSummary,KeluargaDetailResponse,KeluargaSearchFilter,SearchKeluargaRequest,CreateKeluargaRequest,UpdateKeluargaRequest]`
- Umat DTOs: `UmatKeluargaSummary`, `UmatListItemResponse`, `UmatDetailResponse`, `UmatSearchFilter`, `SearchUmatRequest`, `CreateUmatRequest`, `UpdateUmatRequest`, `UmatLookupItemResponse`, `LookupUmatRequest` `[dto.go:UmatKeluargaSummary,UmatListItemResponse,UmatDetailResponse,UmatSearchFilter,SearchUmatRequest,CreateUmatRequest,UpdateUmatRequest,UmatLookupItemResponse,LookupUmatRequest]`
- Sakramen DTOs: `UmatSakramenResponse`, `UpsertUmatSakramenRequest`, `UpdateUmatSakramenRequest` `[dto.go:UmatSakramenResponse,UpsertUmatSakramenRequest,UpdateUmatSakramenRequest]`
- Referensi DTOs: `UmatReferensiResponse`, `UmatReferensiSearchFilter`, `SearchUmatReferensiRequest`, `CreateUmatReferensiRequest`, `UpdateUmatReferensiRequest` `[dto.go:UmatReferensiResponse,UmatReferensiSearchFilter,SearchUmatReferensiRequest,CreateUmatReferensiRequest,UpdateUmatReferensiRequest]`
- Dokumen DTOs: `UmatDokumenMetaResponse` `[dto.go:UmatDokumenMetaResponse]`
- Sentinel errors and validation helper: `ErrForbidden`, `ErrKeluargaNotFound`, `ErrUmatNotFound`, `ErrSakramenNotFound`, `ErrDokumenNotFound`, `ErrKKConflict`, `ErrNIKConflict`, `ErrRegistrasiConflict`, `ErrNomorIndukConflict`, `ErrUserAlreadyLinked`, `ErrInUse`, `ErrSakramenConflict`, `ErrReferensiNotFound`, `ErrReferensiConflict`, `ValidationError` `[errors.go:ErrForbidden,ErrKeluargaNotFound,ErrUmatNotFound,ErrSakramenNotFound,ErrDokumenNotFound,ErrKKConflict,ErrNIKConflict,ErrRegistrasiConflict,ErrNomorIndukConflict,ErrUserAlreadyLinked,ErrInUse,ErrSakramenConflict,ErrReferensiNotFound,ErrReferensiConflict,ValidationError]`

## Invariants
- `AllowedReferensiCategories` is fixed to 12 Data Umat lookup categories (`agama`, `golongan_darah`, `suku`, `hubungan_keluarga`, `status_pernikahan`, `status_rumah`, `status_ekonomi`, `pendidikan`, `pekerjaan`, `profesi`, `disabilitas`, `aktivitas_sosial`) `[dto.go:AllowedReferensiCategories]`
- `MaskPII` preserves at most the last 4 runes when `len(runes) > 4` (masking all preceding runes with `*`), preserves the last 2 runes with `"****"` prefix when `2 <= len <= 4`, and returns `""` for empty input `[dto.go:MaskPII]`
- Struct validation tags constrain `JenisKelamin` to `pria|wanita`, `UpsertUmatSakramenRequest.Jenis` / `UpdateUmatSakramenRequest.Jenis` to the 7 sacrament kinds, `SearchKeluargaRequest.Limit` / `SearchUmatRequest.Limit` / `SearchUmatReferensiRequest.Limit` to `1..100`, and `LookupUmatRequest.Limit` to `1..50` `[dto.go:CreateUmatRequest,UpsertUmatSakramenRequest,SearchKeluargaRequest,SearchUmatRequest,LookupUmatRequest]`
- `UmatLookupItemResponse` and list responses (`KeluargaListItemResponse`, `UmatListItemResponse`, `KeluargaAnggotaSummary`, `UmatKeluargaSummary`) never include raw unmasked NIK or Nomor KK fields `[dto.go:UmatLookupItemResponse,KeluargaListItemResponse,UmatListItemResponse]`

## Side Effects
- None

## Verification
- Run: `go test ./internal/umat/domain/...`
