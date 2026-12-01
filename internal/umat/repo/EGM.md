# Umat Repository (`internal/umat/repo`)

## Overview
Provides Ent-backed PostgreSQL data access for households (`Keluarga`), parishioners (`Umat`), sacramental records (`UmatSakramen`), encrypted identity documents (`UmatDokumen`), global reference dictionaries (`UmatReferensi`), and identity-verification lookup queries.

## Interface
- Constructor and transaction wrapper: `Repository`, `New`, `Repository.WithTx` `[repo.go:Repository,New,WithTx]`
- Query filter structs: `KeluargaFilter`, `UmatFilter`, `UmatReferensiInput` `[repo.go:KeluargaFilter,UmatFilter]` `[referensi.go:UmatReferensiInput]`
- Keluarga queries & mutations: `SearchKeluarga`, `FindKeluargaByID`, `CreateKeluarga`, `UpdateKeluarga`, `SoftDeleteKeluarga`, `HasActiveUmatByKeluarga`, `HasActiveNomorKKHash`, `HasActiveNomorRegistrasi`, `NextNomorRegistrasi` `[repo.go:SearchKeluarga,FindKeluargaByID,CreateKeluarga,UpdateKeluarga,SoftDeleteKeluarga,HasActiveUmatByKeluarga,HasActiveNomorKKHash,HasActiveNomorRegistrasi,NextNomorRegistrasi]`
- Umat queries & mutations: `SearchUmat`, `FindUmatByID`, `CreateUmat`, `UpdateUmat`, `SoftDeleteUmat`, `LookupUmat`, `FindUmatBasicByID`, `FindUmatByUserID`, `HasActiveOrgAdminInParoki`, `HasOrgJabatanByUmat`, `HasActiveNIKHash`, `HasActiveUserLink`, `HasActiveNomorInduk`, `NextNomorInduk` `[repo.go:SearchUmat,FindUmatByID,CreateUmat,UpdateUmat,SoftDeleteUmat,LookupUmat,FindUmatBasicByID,FindUmatByUserID,HasActiveOrgAdminInParoki,HasOrgJabatanByUmat,HasActiveNIKHash,HasActiveUserLink,HasActiveNomorInduk,NextNomorInduk]`
- Dokumen queries & mutations: `FindDokumenByID`, `DeleteDokumen`, `ListDokumenByUmatIDs`, `ListDokumenByKeluargaID`, `UpsertDokumen` `[dokumen.go:FindDokumenByID,DeleteDokumen,ListDokumenByUmatIDs,ListDokumenByKeluargaID,UpsertDokumen]`
- Sakramen queries & mutations: `FindSakramenByID`, `FindSakramenByJenis`, `HasSakramenByJenis`, `CreateSakramen`, `UpdateSakramen`, `DeleteSakramen` `[sakramen.go:FindSakramenByID,FindSakramenByJenis,HasSakramenByJenis,CreateSakramen,UpdateSakramen,DeleteSakramen]`
- Referensi queries & mutations: `ListReferensi`, `HasActiveReferensi`, `FindReferensiByID`, `FindReferensiByKeyIncludeDeleted`, `CreateReferensi`, `ReactivateReferensi`, `UpdateReferensi`, `SoftDeleteReferensi`, `IsReferensiCodeInUse` `[referensi.go:ListReferensi,HasActiveReferensi,FindReferensiByID,FindReferensiByKeyIncludeDeleted,CreateReferensi,ReactivateReferensi,UpdateReferensi,SoftDeleteReferensi,IsReferensiCodeInUse]`
- Verification lookups: `FindKeluargaByNomorKKHash`, `FindUmatByNIKHash`, `FindUmatByNameAndBirthDate` `[verify.go:FindKeluargaByNomorKKHash,FindUmatByNIKHash,FindUmatByNameAndBirthDate]`

## Invariants
- All paroki-scoped queries filter by `ParokiIDEQ(parokiID)` and `DeletedAtIsNil()` for soft-deletable entities (`Keluarga`, `Umat`) `[repo.go:SearchKeluarga,FindKeluargaByID,SearchUmat,FindUmatByID]` `[verify.go:FindKeluargaByNomorKKHash,FindUmatByNIKHash,FindUmatByNameAndBirthDate]`
- `LookupUmat` restricts results to non-deleted, non-deceased (`almarhum=false`) parishioners ordered by `(nama ASC, id ASC)` `[repo.go:LookupUmat]`
- `ListDokumenByUmatIDs` and `ListDokumenByKeluargaID` explicitly select metadata columns only and never fetch encrypted `data_enc` blobs `[dokumen.go:ListDokumenByUmatIDs,ListDokumenByKeluargaID]`
- `NextNomorRegistrasi` and `NextNomorInduk` generate zero-padded 6-digit sequences (`KK-<YYYY>-<6-digit>` and `NIU-<YYYY>-<6-digit>`) from active records in the given `parokiID` and `year` `[repo.go:NextNomorRegistrasi,NextNomorInduk,formatNextSequence]`
- `WithTx` rolls back the transaction if `fn` returns an error and commits otherwise `[repo.go:WithTx]`

## Side Effects
- Executes Ent SQL reads, inserts, updates, soft-deletes (`SoftDeleteKeluarga`, `SoftDeleteUmat`, `SoftDeleteReferensi`), and physical hard-deletes (`DeleteDokumen`, `DeleteSakramen`) against the database `[repo.go:CreateKeluarga,UpdateKeluarga,SoftDeleteKeluarga,CreateUmat,UpdateUmat,SoftDeleteUmat]` `[dokumen.go:UpsertDokumen,DeleteDokumen]` `[sakramen.go:CreateSakramen,UpdateSakramen,DeleteSakramen]` `[referensi.go:CreateReferensi,ReactivateReferensi,UpdateReferensi,SoftDeleteReferensi]`

## Verification
- Run: `go test ./internal/umat/repo/...`
