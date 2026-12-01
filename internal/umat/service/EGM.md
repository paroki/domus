# Umat Service (`internal/umat/service`)

## Overview
Implements business logic, field validation, PII encryption/blind-indexing, territorial and lookup validation, Casbin authorization checks, keyset pagination, and identity-verification census synchronization for the `umat` feature.

## Interface
- Constructor & cross-feature port: `RefReader`, `Service`, `New` `[service.go:RefReader,Service,New]`
- Keluarga operations: `Service.SearchKeluarga`, `Service.GetKeluarga`, `Service.CreateKeluarga`, `Service.UpdateKeluarga`, `Service.DeleteKeluarga` `[keluarga.go:SearchKeluarga,GetKeluarga,CreateKeluarga,UpdateKeluarga,DeleteKeluarga]`
- Umat operations: `Service.SearchUmat`, `Service.GetUmat`, `Service.CreateUmat`, `Service.UpdateUmat`, `Service.DeleteUmat`, `Service.LookupUmat`, `Service.GetBasic`, `Service.GetByUserID` `[umat.go:SearchUmat,GetUmat,CreateUmat,UpdateUmat,DeleteUmat,LookupUmat,GetBasic,GetByUserID]`
- Sakramen operations: `Service.UpsertSakramen`, `Service.UpdateSakramen`, `Service.DeleteSakramen` `[sakramen.go:UpsertSakramen,UpdateSakramen,DeleteSakramen]`
- Referensi operations: `Service.SearchReferensi`, `Service.HasActiveReferensi`, `Service.GetReferensi`, `Service.CreateReferensi`, `Service.UpdateReferensi`, `Service.DeleteReferensi` `[referensi.go:SearchReferensi,HasActiveReferensi,GetReferensi,CreateReferensi,UpdateReferensi,DeleteReferensi]`
- Dokumen operations & constants: `MaxDokumenSizeBytes`, `SniffImageMimeType`, `Service.GetDokumen`, `Service.DeleteDokumen` `[dokumen.go:MaxDokumenSizeBytes,SniffImageMimeType,GetDokumen,DeleteDokumen]`
- Verification & self-profile operations: `Service.PreviewVerification`, `Service.VerifyAndSyncCensus`, `Service.GetSelfProfile` `[verify.go:PreviewVerification,VerifyAndSyncCensus,GetSelfProfile]`
- Validation & normalization helpers: `ValidatePII`, `NormalizePhone`, `NormalizeEmail`, `ParseDateYYYYMMDD`, `ValidateDateOrder` `[validation.go:ValidatePII,NormalizePhone,NormalizeEmail,ParseDateYYYYMMDD,ValidateDateOrder]`

## Invariants
- NIK and Nomor KK must be 4..32 UTF-8 runes without ASCII control characters; stored encrypted via `crypt.Cipher` with deterministic blind indexes for uniqueness and search, and masked in all list responses `[validation.go:ValidatePII]` `[keluarga.go:CreateKeluarga,UpdateKeluarga,toKeluargaListItem]` `[umat.go:CreateUmat,UpdateUmat,toUmatListItem]`
- `CreateKeluarga` and `CreateUmat` retry up to 10 times on auto-generated sequence (`nomorRegistrasi` / `nomorInduk`) constraint collisions while immediately surfacing NIK, Nomor KK, or user-link conflicts `[keluarga.go:CreateKeluarga]` `[umat.go:CreateUmat]`
- `DeleteKeluarga` rejects deletion with `domain.ErrInUse` if active `Umat` members reference the household; `DeleteUmat` rejects deletion with `domain.ErrInUse` if active `OrgJabatan` records reference the parishioner; `DeleteReferensi` rejects deletion if any active `Keluarga` or `Umat` uses the code `[keluarga.go:DeleteKeluarga]` `[umat.go:DeleteUmat]` `[referensi.go:DeleteReferensi]`
- `ValidateDateOrder` enforces `tanggalMeninggal >= tanggalLahir`; clearing `almarhum=false` without providing `tanggalMeninggal` clears `tanggalMeninggal` `[validation.go:ValidateDateOrder]` `[umat.go:UpdateUmat]`
- Territorial hierarchy (`wilayahId`/`lingkunganId`) and civil hierarchy (`kotaId`/`kecamatanId`/`kelurahanId`) are validated against `RefReader`, auto-inferring parent `wilayahId` from `lingkunganId` and clearing stale child IDs when parents change or clear `[validation.go:resolveTerritorial,resolveCivilTerritory]`
- `SniffImageMimeType` enforces `0 < len(data) <= MaxDokumenSizeBytes` (2 MiB) and allows only `image/jpeg`, `image/png`, or `image/webp` `[dokumen.go:MaxDokumenSizeBytes,SniffImageMimeType]`
- `GetDokumen` and `DeleteDokumen` authorize only the document owner, a `kepala-keluarga` of the same household, or a `umat:admin` in the active paroki `[dokumen.go:authorizeDokumenAccess]`
- `CreateReferensi`, `UpdateReferensi`, and `DeleteReferensi` require `user:super-admin` (global) or `tenant:keuskupan-admin` (any domain); `CreateReferensi` reactivates soft-deleted `(category, code)` rows `[referensi.go:authorizeReferensiWrite,CreateReferensi]`
- `LookupUmat` permits only `umat:admin`, `tenant:paroki-admin`, or active `org:admin` in the active paroki, clamping limit to `1..50` (default 20) `[umat.go:LookupUmat,canLookupUmat]`
- `UmatDetailResponse.Sakramen` is sorted by canonical sacrament lifecycle rank (`baptis`, `komuni_pertama`, `krisma`, `perkawinan`, `imamat`, `perminyakan`, `kematian`) then `CreatedAt` `[sakramen.go:sakramenLifecycleRank]` `[umat.go:toUmatDetail]`
- `VerifyAndSyncCensus` executes household upsert, member upserts, caller user linking, and encrypted document upserts atomically inside a single repository transaction `[verify.go:VerifyAndSyncCensus]`

## Side Effects
- Mutates `Keluarga`, `Umat`, `UmatSakramen`, `UmatDokumen`, and `UmatReferensi` tables via `repo.Repository` (including transactional writes and hard-deletes of sakramen/dokumen) `[keluarga.go:CreateKeluarga,UpdateKeluarga,DeleteKeluarga]` `[umat.go:CreateUmat,UpdateUmat,DeleteUmat]` `[sakramen.go:UpsertSakramen,UpdateSakramen,DeleteSakramen]` `[dokumen.go:DeleteDokumen]` `[referensi.go:CreateReferensi,UpdateReferensi,DeleteReferensi]` `[verify.go:VerifyAndSyncCensus]`
- Queries Casbin enforcer (`authz.Enforcer`) for role checks and `RefReader` for cross-feature tenant/reference validations `[umat.go:canLookupUmat]` `[dokumen.go:authorizeDokumenAccess]` `[referensi.go:isSuperAdmin,isAnyKeuskupanAdmin]` `[validation.go:resolveTerritorial,resolveCivilTerritory]`

## Verification
- Run: `go test ./internal/umat/service/...`
