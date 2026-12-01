# Data Umat (`umat`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

The Data Umat (`umat`) feature implements a per-parish tenant Catholic parishioner registry (*Buku Induk Data Umat*) covering:
1.  **Family Cards (`Keluarga`, table `keluarga`)**: Parish household management with church family registration number `nomor_registrasi` (`KK-YYYY-NNNNNN`) and encrypted civil `Nomor KK`.
2.  **Individual Parishioner Profiles (`Umat`, table `umat`)**: Parishioner records with church member ID `nomor_induk` (`NIU-YYYY-NNNNNN`), encrypted `NIK` with blind index, and optional link to `users.id`.
3.  **Sacramental History (`UmatSakramen`, table `umat_sakramen`)**: Records of received sacraments (`baptis`, `komuni_pertama`, `krisma`, `perkawinan`, `imamat`, `perminyakan`, `kematian`).
4.  **Encrypted Identity Documents (`UmatDokumen`, table `umat_dokumen`)**: AES-256-GCM encrypted storage for KTP, KIA, Kartu Pelajar, and KK images used in self-service identity verification and KK census (`/me/verify`).
5.  **Global Data Umat Reference Dictionary (`UmatReferensi`, table `umat_referensi`)**: 12 global cross-diocese/cross-parish reference categories specific to Data Umat.

## The Problem

Parishes maintain sensitive parishioner and household census records containing national identity numbers (`NIK`, `Nomor KK`), identity document scans, and sacramental histories. Storing this PII in plaintext or exposing it to general parish/global administrators creates privacy and compliance risks, while rigid identity-number formats break imports of legacy records or foreign/KITAS parishioners. The `umat` feature isolates parishioner data behind dedicated `umat:admin` RBAC, application-level AES-256-GCM encryption with HMAC-SHA256 blind indexes (`G10`), masked list/MCP projections, and self-service census verification.

## Goals

*   Implement Ent schemas and Atlas migrations for `keluarga`, `umat`, `umat_sakramen`, `umat_dokumen`, and `umat_referensi` with partial unique indexes on `(paroki_id, nomor_kk_hash)`, `(paroki_id, nik_hash)`, and `umat_dokumen`.
*   Encrypt `NIK`, `Nomor KK`, and identity document images via `internal/platform/crypt` (`EncryptString`/`DecryptString`, `EncryptBytes`, `BlindIndex`) while masking PII on all search lists, member summaries, and MCP tools.
*   Provide CRUD and keyset cursor search endpoints conforming to `api.md` for `/api/umat/keluarga`, `/api/umat`, `/api/umat/:id/sakramen`, `/api/umat/referensi`, `/api/umat/dokumen`, and PII-free `/api/umat/lookup`.
*   Enforce least-privilege access via Casbin role `umat:admin` managed through `tenant_members.umat_admin`, with no implicit access for `user:super-admin` or `tenant:paroki-admin` (`G8`).
*   Expose masked `umat_*` MCP tools (`umat_search`, `umat_get`, `umat_list_keluarga`, `umat_get_keluarga`, `umat_list_referensi`) and Inductive mobile-first UI pages (`/umat`, `/umat/keluarga`, `/umat/referensi`, `/umat/:umatId`).

## Non-Goals

*   Storing `umat.kasri.id` ETL/scraper code, `duk_*` tables, or scraper metadata columns (`original_id`, `scraped_at`) in Domus (owned entirely by the `scraper` project via Domus REST APIs).
*   Auto-creating `users` login accounts for every imported parishioner row (`umat.user_id` is optional).
*   `Lingkungan` dues/fund bookkeeping and sacramental certificate PDF generation (outside MVP scope).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Family Card (`Keluarga`) and Parishioner (`Umat`) Registry Management

*   **Given**: An authenticated user holding `umat:admin` on an active parish tenant (`RequireTenant`).
*   **When**: The admin creates a household via `/umat/keluarga/new` (3-step wizard allowing save from Step 1) or a parishioner via `/umat/new` (3-step wizard), searches records with primary or collapsible mobile *Filter Lanjutan* filters, and views single-record detail pages.
*   **Then**: `nomor_registrasi` (`KK-YYYY-NNNNNN`) and `nomor_induk` (`NIU-YYYY-NNNNNN`) are auto-generated with transactional retry; `nik` and `nomorKk` are encrypted and blind-indexed; list views return only masked values (`************1234`) while single-record `GET` returns decrypted values; and deletion rejects households with active members or parishioners holding active `org_jabatan` with distinct `409 UMAT_IN_USE` messages.

### CUJ 2: Self-Service Identity Verification and KK Census Sync

*   **Given**: An authenticated parish user completing KTP/KK verification at `/me/verify` backed by `PreviewVerification` and `VerifyAndSyncCensus`.
*   **When**: The user submits KTP (`nik`) and/or KK data with identity document images (`<= 2 MB`).
*   **Then**: KTP matching searches `paroki_id` by `nik_hash` (falling back to `LOWER(nama) = LOWER(?) AND tanggal_lahir = ?`), rejects rows already linked to another user with `409 UMAT_USER_ALREADY_LINKED`, binds `user_id` and backfills empty fields or creates a new `umat` row, syncs household members when KK is included, and stores binary-encrypted `umat_dokumen` records accessible only to the owner, Head of Household, or `umat:admin`.

### CUJ 3: Sacramental History and Global Reference Dictionary Maintenance

*   **Given**: A `umat:admin` recording sacraments on `/umat/:umatId/sakramen/new` and a `user:super-admin` or `tenant:keuskupan-admin` managing global `umat_referensi` entries at `/umat/referensi`.
*   **When**: Sacraments are upserted per `(paroki_id, umat_id, jenis)` or global reference items are created/updated/deleted.
*   **Then**: Categorical fields validate against active `umat_referensi` codes (`1..64` chars matching `^[a-z0-9][a-z0-9_-]{0,63}$`), and deleting a `umat_referensi` item still referenced by any active `keluarga` or `umat` in any `paroki` returns `409 UMAT_IN_USE`.

### CUJ 4: PII-Free Lookup and Masked AI Agent Access

*   **Given**: A `tenant:paroki-admin` or `org:admin` selecting a parishioner for `org_jabatan`, or an AI agent with `umat:admin` invoking `umat_*` MCP tools.
*   **When**: The caller posts to `POST /api/umat/lookup` or invokes `umat_search`, `umat_get`, `umat_list_keluarga`, `umat_get_keluarga`, or `umat_list_referensi`.
*   **Then**: `/api/umat/lookup` returns compact PII-free records (max 50, no cursor); unauthorized callers on `/api/umat*` receive `403 UMAT_FORBIDDEN`; and all MCP tools strictly mask `NIK` and `Nomor KK` and never accept raw `NIK`/`Nomor KK` inputs.

## Technical Plan (Architecture)

### Data Model and State

*   **`keluarga`** (`ent/schema/keluarga.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Tenant & territory (scalar UUIDs `G3`): `paroki_id` (`parokiId`, `uuid.UUID`, required), `wilayah_id` (`wilayahId`, `*uuid.UUID`), `lingkungan_id` (`lingkunganId`, `*uuid.UUID`).
    *   Family Card identity: `nomor_registrasi` (`nomorRegistrasi`, `string`, required, auto-generated `KK-<YYYY>-<6-digit-seq>`), `nomor_kk_enc` (`*string`, AES-256-GCM ciphertext `"enc:v1:..."`), `nomor_kk_hash` (`*string`, 64-char hex HMAC-SHA256 `BlindIndex`), `nama_keluarga` (`namaKeluarga`, `string`, required).
    *   Domicile & socioeconomic status: `alamat` (`alamat`, `*string`), `kota_id` (`kotaId`, `*uuid.UUID`), `kecamatan_id` (`kecamatanId`, `*uuid.UUID`), `kelurahan_id` (`kelurahanId`, `*uuid.UUID`), `kode_pos` (`kodePos`, `*string`), `status_rumah` (`statusRumah`, `*string`), `status_ekonomi` (`statusEkonomi`, `*string`), `aktif` (`aktif`, `bool`, default `true`), `catatan` (`catatan`, `*string`).
    *   Intra-feature edges: `anggota` -> `Umat`, `dokumen` -> `UmatDokumen`.
    *   Indexes: partial unique `keluarga_paroki_nomor_registrasi_active` on `(paroki_id, nomor_registrasi) WHERE deleted_at IS NULL`, partial unique `keluarga_paroki_nomor_kk_hash_active` on `(paroki_id, nomor_kk_hash) WHERE nomor_kk_hash IS NOT NULL AND deleted_at IS NULL`, `(paroki_id, wilayah_id, lingkungan_id, aktif)`, `(paroki_id, nama_keluarga)`.
*   **`umat`** (`ent/schema/umat.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Tenant & relations: `paroki_id` (`parokiId`, `uuid.UUID`, required), `keluarga_id` (`keluargaId`, `*uuid.UUID`, intra-feature edge to `Keluarga`), `wilayah_id` (`wilayahId`, `*uuid.UUID`), `lingkungan_id` (`lingkunganId`, `*uuid.UUID`), `user_id` (`userId`, `*uuid.UUID`, scalar `G3` referencing `users`).
    *   Identity: `nomor_induk` (`nomorInduk`, `string`, required, auto-generated `NIU-<YYYY>-<6-digit-seq>`), `nama` (`nama`, `string`, required), `nama_baptis` (`namaBaptis`, `*string`), `nik_enc` (`*string`, AES-256-GCM), `nik_hash` (`*string`, HMAC-SHA256 `BlindIndex`), `jenis_kelamin` (`jenisKelamin`, `enum`: `pria` | `wanita`), `tempat_lahir` (`tempatLahir`, `*string`), `tanggal_lahir` (`tanggalLahir`, `*string`, `YYYY-MM-DD`), `golongan_darah` (`golonganDarah`, `*string`), `suku` (`suku`, `*string`), `agama` (`agama`, `*string`), `kewarganegaraan` (`kewarganegaraan`, `*string`), `negara` (`negara`, `*string`).
    *   Family & vital status: `hubungan_keluarga` (`hubunganKeluarga`, `*string`), `status_pernikahan` (`statusPernikahan`, `*string`), `almarhum` (`almarhum`, `bool`, default `false`), `tanggal_meninggal` (`tanggalMeninggal`, `*string`, `YYYY-MM-DD`).
    *   Contact & domicile: `alamat` (`alamat`, `*string`), `kota_id` (`kotaId`, `*uuid.UUID`), `kecamatan_id` (`kecamatanId`, `*uuid.UUID`), `kelurahan_id` (`kelurahanId`, `*uuid.UUID`), `telepon` (`telepon`, `*string`, non-unique E.164), `email` (`email`, `*string`, lowercase), `foto_url` (`fotoUrl`, `*string`).
    *   Education & occupation: `pendidikan` (`pendidikan`, `*string`), `jurusan` (`jurusan`, `*string`), `pekerjaan` (`pekerjaan`, `*string`), `profesi` (`profesi`, `*string`), `keterampilan` (`keterampilan`, `*string`), `disabilitas` (`disabilitas`, `*string`), `aktivitas_sosial` (`aktivitasSosial`, `*string`).
    *   Intra-feature edges: `keluarga` -> `Keluarga`, `sakramen` -> `UmatSakramen`, `dokumen` -> `UmatDokumen`.
    *   Indexes: partial unique `(paroki_id, nomor_induk) WHERE deleted_at IS NULL`, partial unique `(paroki_id, nik_hash) WHERE nik_hash IS NOT NULL AND deleted_at IS NULL`, partial unique `(paroki_id, user_id) WHERE user_id IS NOT NULL AND deleted_at IS NULL`, `(paroki_id, keluarga_id)`, `(paroki_id, wilayah_id, lingkungan_id, almarhum)`, `(paroki_id, nama)`.
*   **`umat_sakramen`** (`ent/schema/umat_sakramen.go`, `IDMixin` + `AuditMixin`, hard-delete child row):
    *   Fields (DB / JSON): `paroki_id` (`parokiId`, `uuid.UUID`, required), `umat_id` (`umatId`, `uuid.UUID`, required), `jenis` (`jenis`, `enum`: `baptis` | `komuni_pertama` | `krisma` | `perkawinan` | `imamat` | `perminyakan` | `kematian`), `tanggal` (`tanggal`, `*string`, `YYYY-MM-DD`), `keuskupan_id` (`keuskupanId`, `*uuid.UUID`), `paroki_sakramen_id` (`parokiSakramenId`, `*uuid.UUID`), `keuskupan_nama` (`keuskupanNama`, `*string`), `paroki_nama` (`parokiNama`, `*string`), `buku` (`buku`, `*string`), `nomor` (`nomor`, `*string`), `catatan` (`catatan`, `*string`).
    *   Intra-feature edge: `umat` -> `Umat` (required).
    *   Indexes: `(paroki_id, umat_id, jenis)` unique, `(paroki_id, jenis, tanggal)`.
*   **`umat_dokumen`** (`ent/schema/umat_dokumen.go`, `IDMixin` + `AuditMixin`, hard-delete encrypted child row):
    *   Fields (DB / JSON): `paroki_id` (`parokiId`, `uuid.UUID`, required), `umat_id` (`umatId`, `*uuid.UUID`), `keluarga_id` (`keluargaId`, `*uuid.UUID`), `jenis` (`jenis`, `enum`: `ktp` | `kia` | `kartu_pelajar` | `kk`), `mime_type` (`mimeType`, `enum`: `image/webp` | `image/jpeg` | `image/png`), `size_bytes` (`sizeBytes`, `int`), `data_enc` (`[]byte`, AES-256-GCM ciphertext via `crypt.EncryptBytes`), `uploaded_by` (`uploadedBy`, `uuid.UUID`).
    *   Intra-feature edges: `umat` -> `Umat`, `keluarga` -> `Keluarga`.
    *   Indexes: partial unique `umat_dokumen_paroki_umat_jenis_uq` on `(paroki_id, umat_id, jenis) WHERE umat_id IS NOT NULL`, partial unique `umat_dokumen_paroki_keluarga_jenis_uq` on `(paroki_id, keluarga_id, jenis) WHERE keluarga_id IS NOT NULL`.
*   **`umat_referensi`** (`ent/schema/umat_referensi.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`, 100% global across all `keuskupan` and `paroki` without a `paroki_id` column):
    *   Fields (DB / JSON): `category` (`category`, `string` — one of 12 categories: `agama`, `golongan_darah`, `suku`, `hubungan_keluarga`, `status_pernikahan`, `status_rumah`, `status_ekonomi`, `pendidikan`, `pekerjaan`, `profesi`, `disabilitas`, `aktivitas_sosial`), `code` (`code`, `string`, `^[a-z0-9][a-z0-9_-]{0,63}$`), `label` (`label`, `string`), `sort_order` (`sortOrder`, `int`, default `0`), `active` (`active`, `bool`, default `true`).
    *   Indexes: `(category, code)` unique, `(category, sort_order)`.

### HTTP Endpoints (`internal/umat/handler/handler.go`)

*   **Global Data Umat Reference Dictionary (`/api/umat/referensi`, `RequireAuth` — without `RequireTenant`):**
    *   `POST /api/umat/referensi/search` (`200`, `umat:referensi:read`; filters `category`, exact-match `code`, `active`, `q`, cursor pagination)
    *   `GET /api/umat/referensi/:id` (`200`, `umat:referensi:read`)
    *   `POST /api/umat/referensi` (`201`), `PATCH /api/umat/referensi/:id` (`200`), `DELETE /api/umat/referensi/:id` (`204`) — service-level authz: `user:super-admin` or `tenant:keuskupan-admin`
*   **Family Cards (`/api/umat/keluarga`, `RequireAuth` + `RequireTenant`):**
    *   `POST /api/umat/keluarga/search` (`200`, `umat:keluarga:read`; filters `wilayahId`, `lingkunganId`, case-insensitive exact-match `namaKeluarga`, `nomorKk` via blind index, `aktif`, `q`, cursor pagination; returns masked `nomorKkMasked`)
    *   `GET /api/umat/keluarga/:id` (`200`, `umat:keluarga:read`; returns decrypted `nomorKk` + masked `anggota`)
    *   `POST /api/umat/keluarga` (`201`), `PATCH /api/umat/keluarga/:id` (`200`), `DELETE /api/umat/keluarga/:id` (`204`) — `umat:keluarga:write`
*   **Individual Parishioner Profiles (`/api/umat`, `RequireAuth` + `RequireTenant`):**
    *   `POST /api/umat/lookup` (`200`) — PII-free compact lookup (`[]UmatLookupItemResponse`: `{ id, parokiId, nomorInduk, nama, namaBaptis, wilayahId, lingkunganId, userId }`) accepting `LookupUmatRequest` (`{ q, wilayahId, lingkunganId, limit }` max 50, no `cursor` and no cursor metadata; `httpx.OK`). Permitted for active `umat:admin`, `tenant:paroki-admin`, or `org:admin` in that `paroki`.
    *   `POST /api/umat/search` (`200`, `umat:umat:read`; filters `keluargaId`, `wilayahId`, `lingkunganId`, case-insensitive exact-match `nama`, `jenisKelamin`, `agama`, `statusPernikahan`, `almarhum`, `tanggalLahir`, `nik` via blind index, `q`, cursor pagination; returns masked `nikMasked`)
    *   `GET /api/umat/:id` (`200`, `umat:umat:read`; returns decrypted `nik`, `keluarga` summary, and `sakramen` list)
    *   `POST /api/umat` (`201`), `PATCH /api/umat/:id` (`200`), `DELETE /api/umat/:id` (`204`) — `umat:umat:write`
*   **Sacramental History (`/api/umat/:id/sakramen`, `RequireAuth` + `RequireTenant`, `umat:umat:write`):**
    *   `POST /api/umat/:id/sakramen` (`201` / `200` upsert per `(paroki_id, umat_id, jenis)`)
    *   `PATCH /api/umat/:id/sakramen/:sakramenId` (`200`)
    *   `DELETE /api/umat/:id/sakramen/:sakramenId` (`204`, hard-delete)
*   **Encrypted Identity & KK Documents (`/api/umat/dokumen`, `RequireAuth` + `RequireTenant`):**
    *   `GET /api/umat/dokumen/:dokumenId` (`200`, binary image stream with `Cache-Control: no-store, private`) — restricted to the owner (`umat.user_id == caller.UserID`), Head of Household (`keluarga_id` matches and `hubungan_keluarga == "kepala-keluarga"`), or active `umat:admin` in that `paroki`.
    *   `DELETE /api/umat/dokumen/:dokumenId` (`204`, hard-delete) — owner, Head of Household, or `umat:admin`.

### Casbin Role and Permissions (`internal/umat/umat.go`)

*   **Registered role (`RegisterRole`):** `umat.RoleAdmin` (`"umat:admin"`, scope `"paroki"`, domain `"paroki:<paroki_id>"`, display name `"Admin Data Umat"`).
*   **Permissions (`RegisterPermissions`):**
    *   `umat:keluarga` (`PermKeluarga`) — `read`/`write` for `umat:admin` on domain `"paroki:<paroki_id>"` (policy registered on `DomainGlobal`, evaluated per `paroki:<paroki_id>` in middleware).
    *   `umat:umat` (`PermUmat`) — `read`/`write` for `umat:admin`.
    *   `umat:referensi` (`PermReferensi`) — `read` for `user:super-admin`, `tenant:keuskupan-admin`, `umat:admin`, `user:user`; `write` for `user:super-admin` and `tenant:keuskupan-admin`.

### Cross-Feature Go Facade (`internal/umat/umat.go`)

*   **Re-exported type:** `UmatBasic = domain.UmatLookupItemResponse`
*   **Option:** `WithTenant(t *tenant.Feature)`
*   **Exported methods on `*Feature`:**
    *   `GetBasic(ctx, parokiID, umatID) (*UmatBasic, error)`
    *   `GetByUserID(ctx, parokiID, userID) (*UmatBasic, error)`
    *   `PreviewVerification(ctx, parokiID, userID, extraction) (user.VerifyPreviewResult, error)`
    *   `VerifyAndSyncCensus(ctx, in) (user.VerifyConfirmResult, error)`
    *   `GetSelfProfile(ctx, parokiID, userID) (*user.SelfUmatProfile, error)`

### MCP Tools (`internal/umat/mcp.go`, `RegisterMCP`)

All `umat_*` MCP tools always mask `NIK` and `Nomor KK` (`nikMasked`, `nomorKkMasked`) and never accept raw `NIK`/`Nomor KK` inputs:
*   `umat_search` (`PermUmat:read` + `RequireTenant`)
*   `umat_get` (`PermUmat:read` + `RequireTenant`)
*   `umat_list_keluarga` (`PermKeluarga:read` + `RequireTenant`)
*   `umat_get_keluarga` (`PermKeluarga:read` + `RequireTenant`)
*   `umat_list_referensi` (`PermReferensi:read` + `RequireTenant`; requires `category` parameter)

### UI Routes (`ui/app/features/umat/routes.ts`)

*   `/umat` (`UmatDirectoryPage.tsx`) — parishioner search directory, primary filters + collapsible *Filter Lanjutan* (Advanced Filters) on mobile, shortcuts to `/umat/keluarga` and `/umat/referensi`.
*   `/umat/new` (`UmatCreateWizardPage.tsx`) — 3-step create parishioner wizard.
*   `/umat/:umatId` (`UmatDetailPage.tsx`) — read-first, edit-per-section parishioner profile, manual `TenantMember` account linking (`userId`), encrypted document preview, and sacramental history.
*   `/umat/:umatId/sakramen/new`, `/umat/:umatId/sakramen/:sakramenId` (`UmatSakramenFormPage.tsx`).
*   `/umat/keluarga` (`KeluargaListPage.tsx`), `/umat/keluarga/new` (`KeluargaCreatePage.tsx` — 3-step wizard allowing save from Step 1), `/umat/keluarga/:keluargaId` (`KeluargaDetailPage.tsx`).
*   `/umat/referensi` (`UmatReferensiPage.tsx`), `/umat/referensi/new`, `/umat/referensi/:id` (`UmatReferensiFormPage.tsx`).

### Behavior, Invariants, and Side Effects

*   **Encryption & Blind Index (`G10`):**
    *   `nik` and `nomorKk` (flexible `4..32` character input) are encrypted via `crypt.EncryptString` (`nik_enc`, `nomor_kk_enc`) and indexed via `crypt.BlindIndex` (`nik_hash`, `nomor_kk_hash`).
    *   Document images (`image/webp`, `image/jpeg`, `image/png`, max `2 MB`) are binary-encrypted via `crypt.EncryptBytes` into `umat_dokumen.data_enc` and upserted per `(paroki_id, umat_id, jenis)` or `(paroki_id, keluarga_id, jenis)`.
    *   Masking (`MaskPII`): retains only the last 4 digits (`************1234`) on all list endpoints, member summaries, and MCP tools. Full decryption is returned only on `GET /api/umat/:id`, `GET /api/umat/keluarga/:id`, `POST`/`PATCH`, and `/api/me/umat`.
*   **Auto-Generated Church Numbers & Concurrency Resilience:**
    *   `keluarga.nomor_registrasi` (`KK-<YYYY>-<6-digit-seq>`) and `umat.nomor_induk` (`NIU-<YYYY>-<6-digit-seq>`) are generated via `ORDER BY DESC LIMIT 1` with transactional retries (up to 10 attempts) on concurrent collisions.
*   **Input Normalization (`G6`):**
    *   `tanggal_lahir`, `tanggal_meninggal`, and `sakramen.tanggal` must follow `YYYY-MM-DD`.
    *   `telepon` is normalized to E.164 (non-unique so household members may share a phone number).
    *   `email` is trimmed and lowercased.
    *   Categorical attributes are validated against active `umat_referensi` entries (`code` regex `^[a-z0-9][a-z0-9_-]{0,63}$`, length `1..64`).
*   **Self-Service Verification & KK Census (`PreviewVerification` / `VerifyAndSyncCensus`):**
    *   When a KTP (`nik`) is provided: searches `paroki_id` by `nik_hash` (falling back to `LOWER(nama) = LOWER(?) AND tanggal_lahir = ?`); if already linked to another user, rejects with `409 UMAT_USER_ALREADY_LINKED`; if unlinked, binds `user_id` and backfills empty fields; if no match exists, creates a new `umat` row and stores `umat_dokumen(jenis="ktp")`.
    *   When a KK is included: matches/creates `keluarga` by `nomor_kk_hash`, matches/creates all `umat` members from the KK table, links the caller's row to `caller.UserID`, and stores `umat_dokumen(jenis="kk")` (plus `kartu_pelajar` if provided).
*   **Deletion Guards (`409 UMAT_IN_USE`):**
    *   `DELETE /api/umat/keluarga/:id` is rejected if the household still has active `umat` members.
    *   `DELETE /api/umat/:id` is rejected if the parishioner is still referenced by an active `org_jabatan` (checked directly via Ent in `internal/umat/repo/`).
    *   `DELETE /api/umat/referensi/:id` is rejected if its `code` is still used by any active `keluarga` or `umat` in any `paroki`.
*   **Isolation & Least-Privilege (`G5`/`G8`):** `user:super-admin` and `tenant:paroki-admin` have no implicit access to `/api/umat*` (except `/api/umat/lookup` for `tenant:paroki-admin` and `/api/umat/referensi*`) unless granted `umat:admin`, managed via `tenant_members.umat_admin`.

### Errors and Edge Cases

| HTTP | Error Code | Condition |
| --- | --- | --- |
| `400` | `TENANT_REQUIRED` | Parish-scoped endpoint or MCP tool called without an active `paroki` context |
| `400` | `BAD_REQUEST` / `INVALID_CURSOR` | Invalid JSON payload, invalid UUID, or malformed cursor pagination token |
| `403` | `UMAT_FORBIDDEN` / `FORBIDDEN` | Caller lacks `umat:admin` on the active `paroki` or attempts to access another user's document |
| `404` | `UMAT_KELUARGA_NOT_FOUND` | Family Card (`keluarga`) not found in the active `paroki` |
| `404` | `UMAT_NOT_FOUND` | Parishioner (`umat`) not found in the active `paroki` |
| `404` | `UMAT_SAKRAMEN_NOT_FOUND` | Sacramental record not found |
| `404` | `UMAT_DOKUMEN_NOT_FOUND` | Encrypted document not found |
| `404` | `UMAT_REFERENSI_NOT_FOUND` | Data Umat reference dictionary item not found |
| `409` | `UMAT_KK_CONFLICT` | `nomor_kk_hash` is already registered to another active `keluarga` in the same `paroki` |
| `409` | `UMAT_NIK_CONFLICT` | `nik_hash` is already registered to another active `umat` in the same `paroki` |
| `409` | `UMAT_REGISTRASI_CONFLICT` | `nomor_registrasi` is already used by another active `keluarga` in the same `paroki` |
| `409` | `UMAT_NOMOR_INDUK_CONFLICT` | `nomor_induk` is already used by another active `umat` in the same `paroki` |
| `409` | `UMAT_USER_ALREADY_LINKED` | `user_id` is already linked to another active `umat` in the same `paroki` |
| `409` | `UMAT_SAKRAMEN_CONFLICT` | Sacrament type already exists for that parishioner |
| `409` | `UMAT_REFERENSI_CONFLICT` | `(category, code)` combination is already in use |
| `409` | `UMAT_IN_USE` | `Keluarga` still has active members, `umat` still holds an active `org_jabatan`, or reference `code` is still in use |
| `422` | `VALIDATION_ERROR` | Date not in `YYYY-MM-DD`, phone not in E.164, invalid reference code, or document file `> 2 MB` |

### Dependencies

*   **Upstream dependencies:** `internal/user` (auth middleware, principal, `VerifyConfirmInput`/`SelfUmatProfile`), `internal/ref` (`ValidateKota`, `ValidateKecamatan`, `ValidateKelurahan`, `GetKeuskupan`, `GetParoki`), `internal/tenant` (`WithTenant`: `ValidateWilayahInParoki`, `ValidateLingkunganInParoki`, `HasParokiTenantMember`), `internal/platform/crypt` (AES-256-GCM + `BlindIndex`), `internal/platform/authz`.
*   **Downstream consumers:** `internal/user` (`SetCensusVerifier` for `/api/me/verify/*` and `/api/me/umat`), `internal/org` (`GetBasic` for `org_jabatan.umat_id`), `internal/agent` (MCP tools).

## Alternatives Considered

### Alternative A: Strict 16-Digit Numeric Validation for `nik` and `nomorKk`

*   **Pros**: Enforces standard Indonesian civil ID format strictly at the API boundary.
*   **Cons**: Blocks legacy parish records, temporary church registration IDs, and foreign/KITAS parishioners during bulk import and manual onboarding.
*   **Reason for Rejection**: Rejected by author: `nik` and `nomorKk` inputs accept flexibly trimmed strings (`4..32` chars) so temporary parish numbers, foreign/KITAS IDs, and legacy records remain valid during import.

### Alternative B: Per-Parish Scoped `umat_referensi` with `paroki_id`

*   **Pros**: Allows individual parishes to define custom demographic reference codes independently.
*   **Cons**: Fragments demographic taxonomies across parishes, breaks diocese-wide aggregation, and duplicates seed maintenance.
*   **Reason for Rejection**: Rejected by author: `umat_referensi` is 100% global without a `paroki_id` column (`UNIQUE (category, code)`), with mutations restricted to `user:super-admin` or `tenant:keuskupan-admin` and `code` regex allowing `1..64` chars (supporting single-letter blood type codes `"a"`, `"b"`, `"o"`).

### Alternative C: Modal/Drawer CRUD Forms and Unmasked List Projections

*   **Pros**: Keeps users on the directory table without page navigation and shows full `NIK`/`Nomor KK` in search tables.
*   **Cons**: Degrades mobile ergonomics for multi-section census forms and exposes bulk PII in list responses and AI agent tool outputs.
*   **Reason for Rejection**: Rejected by author: all create/edit forms live on dedicated Inductive UI pages (`/umat/keluarga/new`, `/umat/new`, `/umat/:umatId/sakramen/new`), while list endpoints, MCP tools, and printable summaries mask or omit raw civil IDs (`G10`).

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: `NIK`, `Nomor KK`, and binary identity documents are encrypted at rest with AES-256-GCM (`internal/platform/crypt`) and indexed with HMAC-SHA256 blind indexes (`G10`). Document streams return `Cache-Control: no-store, private`. `user:super-admin` and `tenant:paroki-admin` have no implicit access to `/api/umat*` PII without `umat:admin` (`G8`).
*   **Performance & Latency**: Partial unique indexes on active `nomor_registrasi`, `nomor_kk_hash`, `nomor_induk`, `nik_hash`, `user_id`, and `umat_dokumen` plus keyset cursor pagination support fast parishioner lookups and concurrent sequence generation with up to 10 transactional retries.
*   **Rollout & Rollback**: `keluarga`, `umat`, and `umat_referensi` use `SoftDeleteMixin`; `umat_sakramen` and `umat_dokumen` are hard-deleted child tables managed via Atlas migrations.

--------------------------------------------------------------------------------

### Additional Resources

*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Engineering Guidelines Manual](../../EGM.md)
*   [Reference (`ref`)](ref.md)
*   [Tenant (`tenant`)](tenant.md)
*   [User (`user`)](user.md)
*   [Organization (`org`)](org.md)
*   [AI Agent (`agent`)](agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `ent/schema/{keluarga,umat,umat_sakramen,umat_dokumen,umat_referensi}.go` (Implemented)

*   **Type / Scope**: Ent ORM Schemas and Atlas Migrations
*   **Proposed Changes**: Define `keluarga`, `umat`, `umat_sakramen`, `umat_dokumen`, and `umat_referensi` tables with partial unique indexes on `(paroki_id, nomor_kk_hash)`, `(paroki_id, nik_hash)`, and `umat_dokumen`.

#### 2. `internal/umat/umat.go` and `internal/umat/mcp.go` (Implemented)

*   **Type / Scope**: Go Feature Facade, Casbin Role/Permissions, and MCP Tools
*   **Proposed Changes**: Register `umat:admin` role and `umat:{keluarga,umat,referensi}` permissions, export `GetBasic`, `GetByUserID`, `PreviewVerification`, `VerifyAndSyncCensus`, `GetSelfProfile`, and register masked `umat_*` MCP tools.

#### 3. `internal/umat/{handler,domain,service,repo}/*` (Implemented)

*   **Type / Scope**: Go HTTP Handlers, Domain DTOs/Errors, Services, and Repositories
*   **Proposed Changes**: Implement `/api/umat/*` CRUD, keyset cursor search, PII-free `/api/umat/lookup`, AES-256-GCM encryption + blind indexing, transactional sequence retries, self-service verification sync, and `409 UMAT_IN_USE` guards.

#### 4. `ui/app/features/umat/routes.ts` and `ui/app/features/umat/pages/*` (Implemented)

*   **Type / Scope**: TypeScript React Frontend Routes and Pages
*   **Proposed Changes**: Implement `/umat`, `/umat/new`, `/umat/:umatId`, `/umat/:umatId/sakramen/*`, `/umat/keluarga*` (including 3-step `KeluargaCreatePage.tsx`), and `/umat/referensi*` with mobile-first collapsible *Filter Lanjutan*.

### Verification Plan

*   **Compilation/Build**: `pnpm --dir ui typecheck`
*   **Unit Tests**: `go test ./internal/umat/...` (covering `EncryptString`/`DecryptString`, `BlindIndex`, sequence retries, RBAC, and delete guards)
*   **E2E/Integration**: End-to-end tests for `/umat`, `/umat/keluarga`, `/umat/referensi`, `/umat/:umatId`, `/api/umat/lookup`, and masked MCP tools.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
