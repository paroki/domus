# Data Umat (`umat`)

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

## Overview

The Data Umat (`umat`) feature implements a per-parish (`paroki`) tenant Catholic parishioner registry (*Buku Induk Data Umat*) covering:

1.  **Family Cards (`Keluarga`, table `keluarga`)**: Parish household management with church family registration number `nomor_registrasi` (`KK-YYYY-NNNNNN`) and encrypted civil `Nomor KK` (Indonesian Family Card number).
2.  **Individual Parishioner Profiles (`Umat`, table `umat`)**: Parishioner records with church member ID `nomor_induk` (`NIU-YYYY-NNNNNN`), encrypted `NIK` (Indonesian National ID) with blind index, and optional link to `users.id`.
3.  **Sacramental History (`UmatSakramen`, table `umat_sakramen`)**: Records of received sacraments (`baptis`, `komuni_pertama`, `krisma`, `perkawinan`, `imamat`, `perminyakan`, `kematian`).
4.  **Encrypted Identity Documents (`UmatDokumen`, table `umat_dokumen`)**: AES-256-GCM encrypted storage for `KTP` (National ID Card), `KIA` (Child Identity Card), `Kartu Pelajar` (Student ID Card), and `KK` (Family Card) images used in self-service identity verification and census sync (`/me/verify`).
5.  **Global Data Umat Reference Dictionary (`UmatReferensi`, table `umat_referensi`)**: 12 global cross-diocese (`keuskupan`) and cross-parish (`paroki`) reference categories specific to Data Umat.

## The Problem

Parishes maintain sensitive parishioner and household census records containing national identity numbers (`NIK`, `Nomor KK`), identity document scans, and sacramental histories. Storing this PII in plaintext or exposing it to general parish or global administrators creates privacy and compliance risks, while rigid identity-number formats break imports of legacy records or foreign/`KITAS` (Indonesian Temporary Stay Permit) parishioners. The `umat` feature isolates parishioner data behind dedicated `umat:admin` RBAC, application-level AES-256-GCM encryption with HMAC-SHA256 blind indexes ([`G10`](conventions.md)), masked list/MCP projections, and self-service census verification.

## Goals

*   Implement Ent schemas (`ent/schema/`) with partial unique indexes on `(paroki_id, nomor_kk_hash)`, `(paroki_id, nik_hash)`, and `umat_dokumen` (managed via `mise run ent` and `APP_AUTO_MIGRATE=true` in dev/CI/staging; versioned SQL migrations in `migrations/` deferred to release).
*   Encrypt `NIK`, `Nomor KK`, and identity document images via `internal/platform/crypt` (`EncryptString`/`DecryptString`, `EncryptBytes`, `BlindIndex`) while masking PII on all search lists, member summaries, and MCP tools.
*   Provide CRUD and keyset cursor search endpoints conforming to [`api.md`](api.md) for `/api/umat/keluarga`, `/api/umat`, `/api/umat/:id/sakramen`, `/api/umat/referensi`, `/api/umat/dokumen`, and PII-free `/api/umat/lookup`.
*   Enforce least-privilege access via Casbin role `umat:admin` managed through `tenant_members.umat_admin`, with no implicit access for `user:super-admin` or `tenant:paroki-admin` ([`G8`](conventions.md)).
*   Expose masked `umat_*` MCP tools (`umat_search`, `umat_get`, `umat_list_keluarga`, `umat_get_keluarga`, `umat_list_referensi`) and Inductive UI ([`conventions.md`](conventions.md)) mobile-first pages (`/umat`, `/umat/keluarga`, `/umat/referensi`, `/umat/:umatId`).

## Non-Goals

*   Storing legacy `umat.kasri.id` ETL/scraper code, `duk_*` legacy tables, or scraper metadata columns (`original_id`, `scraped_at`) in Domus (owned by the external `scraper` project via Domus REST APIs).
*   Auto-creating `users` login accounts for every imported parishioner row (`umat.user_id` is optional).
*   Direct `umat:admin` upload endpoints for `umat_dokumen` (identity documents are captured through self-service `/me/verify` flows).
*   `Lingkungan` (neighborhood community) dues/fund bookkeeping and sacramental certificate PDF generation (outside MVP scope).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Family Card (`Keluarga`) and Parishioner (`Umat`) Registry Management

*   **Given**: An authenticated user holding `umat:admin` on an active parish tenant (`RequireTenant`).
*   **When**: The admin creates a household via `/umat/keluarga/new` (3-step wizard allowing save from Step 1) or a parishioner via `/umat/new` (3-step wizard), searches records with primary or collapsible mobile *Filter Lanjutan* (Advanced Filters), and views single-record detail pages.
*   **Then**:
    *   `nomor_registrasi` (`KK-YYYY-NNNNNN`) and `nomor_induk` (`NIU-YYYY-NNNNNN`) are auto-generated with transactional collision retry.
    *   `nik` and `nomorKk` are encrypted and blind-indexed; list views return masked values (`************1234`), while single-record `GET` returns decrypted values.
    *   Deletion rejects households with active members or parishioners holding active `org_jabatan` (organization positions) with distinct `409 UMAT_IN_USE` messages.

### CUJ 2: Self-Service Identity Verification and KK Census Sync

*   **Given**: An authenticated parish user completing KTP/KK verification at `/me/verify` backed by `PreviewVerification` and `VerifyAndSyncCensus`.
*   **When**: The user submits OCR-extracted KTP (`nik`) and/or KK data (`user.IdentityExtraction`) with identity document images (`<= 2 MB`).
*   **Then**:
    *   `PreviewVerification` checks whether extracted identity data matches an existing parishioner or conflicts with another user before confirmation.
    *   On confirmation, `VerifyAndSyncCensus` searches `paroki_id` by `nik_hash` (falling back to `LOWER(nama) = LOWER(?) AND tanggal_lahir = ?`) and rejects rows already linked to another user with `409 UMAT_USER_ALREADY_LINKED`.
    *   Unlinked matches bind `user_id` and backfill empty fields (otherwise a new `umat` row is created), household members are synced when KK is included, and binary-encrypted `umat_dokumen` records are stored for access only by the owner, Head of Household, or `umat:admin`.

### CUJ 3: Sacramental History and Global Reference Dictionary Maintenance

*   **Given**: A `umat:admin` recording sacraments on `/umat/:umatId/sakramen/new` and a `user:super-admin` or `tenant:keuskupan-admin` managing global `umat_referensi` entries at `/umat/referensi`.
*   **When**: Sacraments are upserted per `(paroki_id, umat_id, jenis)` or global reference items are created/updated/deleted.
*   **Then**: Categorical fields validate against active `umat_referensi` codes (`1..64` chars), and deleting a `umat_referensi` item still referenced by any active `keluarga` or `umat` in any `paroki` returns `409 UMAT_IN_USE`.

### CUJ 4: PII-Free Lookup and Masked AI Agent Access

*   **Given**: A `tenant:paroki-admin` or `org:admin` selecting a parishioner for `org_jabatan`, or an AI agent with `umat:admin` invoking `umat_*` MCP tools.
*   **When**: The caller posts to `POST /api/umat/lookup` or invokes `umat_search`, `umat_get`, `umat_list_keluarga`, `umat_get_keluarga`, or `umat_list_referensi`.
*   **Then**: `/api/umat/lookup` returns compact PII-free records (max 50, no cursor); unauthorized callers on `/api/umat*` receive `403 UMAT_FORBIDDEN`; and all MCP tools mask `NIK` and `Nomor KK` and never accept raw `NIK`/`Nomor KK` inputs.

## Technical Plan (Architecture)

### Data Model and State

All schemas use shared Ent mixins (`IDMixin`, `AuditMixin`, `SoftDeleteMixin` for soft-deletable entities; see [`conventions.md`](conventions.md)).

*   **`keluarga`** (`ent/schema/keluarga.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Tenant & territory (scalar UUIDs [`G3`](conventions.md)): `paroki_id` (`parokiId`, `uuid.UUID`, required), `wilayah_id` (`wilayahId`, `*uuid.UUID`, parish zone), `lingkungan_id` (`lingkunganId`, `*uuid.UUID`, neighborhood community).
    *   Family Card identity: `nomor_registrasi` (`nomorRegistrasi`, `string`, required, auto-generated `KK-<YYYY>-<6-digit-seq>`), `nomor_kk_enc` (`*string`, AES-256-GCM ciphertext `"enc:v1:..."`), `nomor_kk_hash` (`*string`, 64-char hex HMAC-SHA256 `BlindIndex`), `nama_keluarga` (`namaKeluarga`, `string`, required).
    *   Domicile & socioeconomic status: `alamat` (`alamat`, `*string`), `kota_id` (`kotaId`, `*uuid.UUID`), `kecamatan_id` (`kecamatanId`, `*uuid.UUID`), `kelurahan_id` (`kelurahanId`, `*uuid.UUID`), `kode_pos` (`kodePos`, `*string`), `status_rumah` (`statusRumah`, `*string`), `status_ekonomi` (`statusEkonomi`, `*string`), `aktif` (`aktif`, `bool`, default `true`), `catatan` (`catatan`, `*string`).
    *   Intra-feature edges: `anggota` -> `Umat`, `dokumen` -> `UmatDokumen`.
    *   Indexes: partial unique `keluarga_paroki_nomor_registrasi_active` on `(paroki_id, nomor_registrasi) WHERE deleted_at IS NULL`, partial unique `keluarga_paroki_nomor_kk_hash_active` on `(paroki_id, nomor_kk_hash) WHERE nomor_kk_hash IS NOT NULL AND deleted_at IS NULL`, `(paroki_id, wilayah_id, lingkungan_id, aktif)`, `(paroki_id, nama_keluarga)`, and `(paroki_id, created_at, id)` for keyset pagination.
*   **`umat`** (`ent/schema/umat.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`):
    *   Tenant & relations: `paroki_id` (`parokiId`, `uuid.UUID`, required), `keluarga_id` (`keluargaId`, `*uuid.UUID`, intra-feature edge to `Keluarga`), `wilayah_id` (`wilayahId`, `*uuid.UUID`), `lingkungan_id` (`lingkunganId`, `*uuid.UUID`), `user_id` (`userId`, `*uuid.UUID`, scalar `G3` referencing `users`).
    *   Identity: `nomor_induk` (`nomorInduk`, `string`, required, auto-generated `NIU-<YYYY>-<6-digit-seq>`), `nama` (`nama`, `string`, required), `nama_baptis` (`namaBaptis`, `*string`), `nik_enc` (`*string`, AES-256-GCM), `nik_hash` (`*string`, HMAC-SHA256 `BlindIndex`), `jenis_kelamin` (`jenisKelamin`, `enum`: `pria` | `wanita`), `tempat_lahir` (`tempatLahir`, `*string`), `tanggal_lahir` (`tanggalLahir`, `*string`, `YYYY-MM-DD`), `golongan_darah` (`golonganDarah`, `*string`), `suku` (`suku`, `*string`), `agama` (`agama`, `*string`), `kewarganegaraan` (`kewarganegaraan`, `*string`), `negara` (`negara`, `*string`).
    *   Family & vital status: `hubungan_keluarga` (`hubunganKeluarga`, `*string`), `status_pernikahan` (`statusPernikahan`, `*string`), `almarhum` (`almarhum`, `bool`, default `false`), `tanggal_meninggal` (`tanggalMeninggal`, `*string`, `YYYY-MM-DD`).
    *   Contact & domicile: `alamat` (`alamat`, `*string`), `kota_id` (`kotaId`, `*uuid.UUID`), `kecamatan_id` (`kecamatanId`, `*uuid.UUID`), `kelurahan_id` (`kelurahanId`, `*uuid.UUID`), `telepon` (`telepon`, `*string`, non-unique E.164), `email` (`email`, `*string`, lowercase), `foto_url` (`fotoUrl`, `*string`).
    *   Education & occupation: `pendidikan` (`pendidikan`, `*string`), `jurusan` (`jurusan`, `*string`), `pekerjaan` (`pekerjaan`, `*string`), `profesi` (`profesi`, `*string`), `keterampilan` (`keterampilan`, `*string`), `disabilitas` (`disabilitas`, `*string`), `aktivitas_sosial` (`aktivitasSosial`, `*string`).
    *   Intra-feature edges: `keluarga` -> `Keluarga`, `sakramen` -> `UmatSakramen`, `dokumen` -> `UmatDokumen`.
    *   Indexes: partial unique `(paroki_id, nomor_induk) WHERE deleted_at IS NULL`, partial unique `(paroki_id, nik_hash) WHERE nik_hash IS NOT NULL AND deleted_at IS NULL`, partial unique `(paroki_id, user_id) WHERE user_id IS NOT NULL AND deleted_at IS NULL`, `(paroki_id, keluarga_id)`, `(paroki_id, wilayah_id, lingkungan_id, almarhum)`, `(paroki_id, nama)`, and `(paroki_id, created_at, id)` for keyset pagination.
*   **`umat_sakramen`** (`ent/schema/umat_sakramen.go`, `IDMixin` + `AuditMixin`, hard-delete child row):
    *   Fields (DB / JSON): `paroki_id` (`parokiId`, `uuid.UUID`, required), `umat_id` (`umatId`, `uuid.UUID`, required), `jenis` (`jenis`, `enum`: `baptis` | `komuni_pertama` | `krisma` | `perkawinan` | `imamat` | `perminyakan` | `kematian`), `tanggal` (`tanggal`, `*string`, `YYYY-MM-DD`), `keuskupan_id` (`keuskupanId`, `*uuid.UUID`), `paroki_sakramen_id` (`parokiSakramenId`, `*uuid.UUID`), `keuskupan_nama` (`keuskupanNama`, `*string`), `paroki_nama` (`parokiNama`, `*string`), `buku` (`buku`, `*string`), `nomor` (`nomor`, `*string`), `catatan` (`catatan`, `*string`).
    *   Intra-feature edge: `umat` -> `Umat` (required).
    *   Indexes: `(paroki_id, umat_id, jenis)` unique, `(paroki_id, jenis, tanggal)`.
*   **`umat_dokumen`** (`ent/schema/umat_dokumen.go`, `IDMixin` + `AuditMixin`, hard-delete encrypted child row):
    *   Fields (DB / JSON): `paroki_id` (`parokiId`, `uuid.UUID`, required), `umat_id` (`umatId`, `*uuid.UUID`), `keluarga_id` (`keluargaId`, `*uuid.UUID`), `jenis` (`jenis`, `enum`: `ktp` | `kia` | `kartu_pelajar` | `kk`), `mime_type` (`mimeType`, `enum`: `image/webp` | `image/jpeg` | `image/png`), `size_bytes` (`sizeBytes`, `int`), `data_enc` (`[]byte`, AES-256-GCM ciphertext via `crypt.EncryptBytes`), `uploaded_by` (`uploadedBy`, `uuid.UUID`).
    *   Ownership invariant: each row links exclusively to either `umat_id` (for `ktp`, `kia`, `kartu_pelajar`) or `keluarga_id` (for `kk`), never both or neither (`(umat_id IS NOT NULL) <> (keluarga_id IS NOT NULL)`).
    *   Intra-feature edges: `umat` -> `Umat`, `keluarga` -> `Keluarga`.
    *   Indexes: partial unique `umat_dokumen_paroki_umat_jenis_uq` on `(paroki_id, umat_id, jenis) WHERE umat_id IS NOT NULL`, partial unique `umat_dokumen_paroki_keluarga_jenis_uq` on `(paroki_id, keluarga_id, jenis) WHERE keluarga_id IS NOT NULL`.
*   **`umat_referensi`** (`ent/schema/umat_referensi.go`, `IDMixin` + `AuditMixin` + `SoftDeleteMixin`, global across all `keuskupan` and `paroki` without a `paroki_id` column):
    *   Fields (DB / JSON): `category` (`category`, `string` — one of 12 categories: `agama`, `golongan_darah`, `suku`, `hubungan_keluarga`, `status_pernikahan`, `status_rumah`, `status_ekonomi`, `pendidikan`, `pekerjaan`, `profesi`, `disabilitas`, `aktivitas_sosial`), `code` (`code`, `string`, `1..64` chars matching `^[a-z0-9][a-z0-9_-]{0,63}$`), `label` (`label`, `string`), `sort_order` (`sortOrder`, `int`, default `0`), `active` (`active`, `bool`, default `true`).
    *   Indexes: `(category, code)` unique, `(category, sort_order)`, `(created_at, id)` for keyset pagination.

### HTTP Endpoints (`internal/umat/handler/handler.go`)

*   **Global Data Umat Reference Dictionary (`/api/umat/referensi`, `RequireAuth` — without `RequireTenant`):**

    *   `POST /api/umat/referensi/search` (`200`, `umat:referensi:read`; filters `category`, exact-match `code`, `active`, `q`, cursor pagination)
    *   `GET /api/umat/referensi/:id` (`200`, `umat:referensi:read`)
    *   `POST /api/umat/referensi` (`201`), `PATCH /api/umat/referensi/:id` (`200`), `DELETE /api/umat/referensi/:id` (`204`) — service-level authz: `user:super-admin` or `tenant:keuskupan-admin`
*   **Family Cards (`/api/umat/keluarga`, `RequireAuth` + `RequireTenant`):**

    *   `POST /api/umat/keluarga/search` (`200`, `umat:keluarga:read`; filters `wilayahId`, `lingkunganId`, case-insensitive exact-match `namaKeluarga`, `nomorKk` via blind index, `aktif`, `q`, cursor pagination; returns masked `nomorKkMasked`)
    *   `GET /api/umat/keluarga/:id` (`200`, `umat:keluarga:read`; returns decrypted `nomorKk`, masked `anggota`, and `dokumen` metadata/IDs for preview)
    *   `POST /api/umat/keluarga` (`201`), `PATCH /api/umat/keluarga/:id` (`200`), `DELETE /api/umat/keluarga/:id` (`204`) — `umat:keluarga:write`
*   **Individual Parishioner Profiles (`/api/umat`, `RequireAuth` + `RequireTenant`):**

    *   `POST /api/umat/lookup` (`200`) — PII-free compact lookup (`[]UmatLookupItemResponse`: `{ id, parokiId, nomorInduk, nama, namaBaptis, wilayahId, lingkunganId, userId }`) accepting `LookupUmatRequest` (`{ q, wilayahId, lingkunganId, limit }` max 50, no `cursor` and no cursor metadata; `httpx.OK`). Permitted for active `umat:admin`, `tenant:paroki-admin`, or `org:admin` in that `paroki`.
    *   `POST /api/umat/search` (`200`, `umat:umat:read`; filters `keluargaId`, `wilayahId`, `lingkunganId`, case-insensitive exact-match `nama`, `jenisKelamin`, `agama`, `statusPernikahan`, `almarhum`, `tanggalLahir`, `nik` via blind index, `q`, cursor pagination; returns masked `nikMasked`)
    *   `GET /api/umat/:id` (`200`, `umat:umat:read`; returns decrypted `nik`, `keluarga` summary, `sakramen` list, and `dokumen` metadata/IDs for preview)
    *   `POST /api/umat` (`201`), `PATCH /api/umat/:id` (`200`), `DELETE /api/umat/:id` (`204`) — `umat:umat:write`
*   **Sacramental History (`/api/umat/:id/sakramen`, `RequireAuth` + `RequireTenant`, `umat:umat:write`):**

    *   `POST /api/umat/:id/sakramen` (`201` / `200` upsert per `(paroki_id, umat_id, jenis)`)
    *   `PATCH /api/umat/:id/sakramen/:sakramenId` (`200`; returns `409 UMAT_SAKRAMEN_CONFLICT` if changing `jenis` to a sacrament type already recorded for that parishioner)
    *   `DELETE /api/umat/:id/sakramen/:sakramenId` (`204`, hard-delete)
*   **Encrypted Identity & KK Documents (`/api/umat/dokumen`, `RequireAuth` + `RequireTenant`):**

    *   `GET /api/umat/dokumen/:dokumenId` (`200`, binary image stream with `Cache-Control: no-store, private`) — restricted to the owner (`umat.user_id == caller.UserID`), Head of Household (caller's linked `umat` in that `paroki` shares `keluarga_id` and has `hubungan_keluarga == "kepala-keluarga"`), or active `umat:admin` in that `paroki`.
    *   `DELETE /api/umat/dokumen/:dokumenId` (`204`, hard-delete) — owner, Head of Household, or `umat:admin`.

### Casbin Role and Permissions (`internal/umat/umat.go`)

*   **Registered role (`RegisterRole`):** `umat.RoleAdmin` (`"umat:admin"`, scope `"paroki"`, domain `"paroki:<paroki_id>"`, display name `"Admin Data Umat"`).
*   **Permissions (`RegisterPermissions`):**
    *   `umat:keluarga` (`PermKeluarga`) — `read`/`write` for `umat:admin` on domain `"paroki:<paroki_id>"` (policy registered on `DomainGlobal` — Casbin's global wildcard domain — and evaluated per `paroki:<paroki_id>` in middleware).
    *   `umat:umat` (`PermUmat`) — `read`/`write` for `umat:admin`.
    *   `umat:referensi` (`PermReferensi`) — `read` for `user:super-admin`, `tenant:keuskupan-admin`, `umat:admin`, `user:user`; `write` for `user:super-admin` and `tenant:keuskupan-admin`.
*   **Service-Level Authz Exceptions:** Three endpoint groups bypass `umat:admin` Casbin route middleware via explicit service checks: `/api/umat/referensi` (`POST`/`PATCH`/`DELETE` restricted to `user:super-admin` or `tenant:keuskupan-admin`), `/api/umat/lookup` (`umat:admin`, `tenant:paroki-admin`, or `org:admin`), and `/api/umat/dokumen/:dokumenId` (owner, Head of Household, or `umat:admin`).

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

All `umat_*` MCP tools mask `NIK` and `Nomor KK` (`nikMasked`, `nomorKkMasked`) and never accept raw `NIK`/`Nomor KK` inputs:

*   `umat_search` (`PermUmat:read` + `RequireTenant`)
*   `umat_get` (`PermUmat:read` + `RequireTenant`)
*   `umat_list_keluarga` (`PermKeluarga:read` + `RequireTenant`)
*   `umat_get_keluarga` (`PermKeluarga:read` + `RequireTenant`)
*   `umat_list_referensi` (`PermReferensi:read`; global dictionary without `RequireTenant`)

### UI Routes (`ui/app/features/umat/routes.ts`)

*   `/umat` (`UmatDirectoryPage.tsx`) — parishioner search directory, primary filters + collapsible *Filter Lanjutan* (Advanced Filters) on mobile, shortcuts to `/umat/keluarga` and `/umat/referensi`.
*   `/umat/new` (`UmatCreateWizardPage.tsx`) — 3-step create parishioner wizard.
*   `/umat/:umatId` (`UmatDetailPage.tsx`) — read-first, edit-per-section parishioner profile, manual `TenantMember` account linking (`userId`), encrypted document preview, and sacramental history.
*   `/umat/:umatId/sakramen/new`, `/umat/:umatId/sakramen/:sakramenId` (`UmatSakramenFormPage.tsx`).
*   `/umat/keluarga` (`KeluargaListPage.tsx`), `/umat/keluarga/new` (`KeluargaCreatePage.tsx` — 3-step wizard allowing save from Step 1), `/umat/keluarga/:keluargaId` (`KeluargaDetailPage.tsx`).
*   `/umat/referensi` (`UmatReferensiPage.tsx`), `/umat/referensi/new`, `/umat/referensi/:id` (`UmatReferensiFormPage.tsx`).

### Behavior, Invariants, and Side Effects

*   **Encryption & Blind Index ([`G10`](conventions.md)):**
    *   `nik` and `nomorKk` (`4..32` character trimmed input) are encrypted via `crypt.EncryptString` (`nik_enc`, `nomor_kk_enc`) and indexed via `crypt.BlindIndex` (`nik_hash`, `nomor_kk_hash`).
    *   Document images (`image/webp`, `image/jpeg`, `image/png`, max `2 MB`) are binary-encrypted via `crypt.EncryptBytes` into `umat_dokumen.data_enc` and upserted per `(paroki_id, umat_id, jenis)` or `(paroki_id, keluarga_id, jenis)`.
    *   Masking (`MaskPII`): preserves the last 4 runes (`************1234`) when `len > 4`, and preserves the last 2 runes with a `"****"` prefix (`"****34"`) when `2 <= len <= 4`. Full decryption is returned only on `umat:admin` single-record `GET` (`/api/umat/:id`, `/api/umat/keluarga/:id`), `umat:admin` create/update `POST`/`PATCH` responses (never `/search` or `/lookup`), and `/api/me/umat` (which decrypts the caller's own `nik` and `keluarga.nomorKk` while masking other members' `nik` if returned).
*   **Auto-Generated Church Numbers & Collision Retry:**
    *   `keluarga.nomor_registrasi` (`KK-<YYYY>-<6-digit-seq>`) and `umat.nomor_induk` (`NIU-<YYYY>-<6-digit-seq>`) are generated via transactional collision-retry queries (up to 10 attempts), scanning existing records including soft-deleted rows so retired *Buku Induk* numbers are never reused.
*   **Input Normalization ([`G6`](conventions.md)):**
    *   `tanggal_lahir`, `tanggal_meninggal`, and `sakramen.tanggal` must follow `YYYY-MM-DD`.
    *   `telepon` is normalized to E.164 (non-unique so household members may share a phone number).
    *   `email` is trimmed and lowercased.
    *   Categorical attributes are validated against active `umat_referensi` entries (`code` regex defined in Data Model; `"kepala-keluarga"` must remain seeded and active for Head of Household authorization).
*   **Self-Service Verification & KK Census (`PreviewVerification` / `VerifyAndSyncCensus`):**
    *   `PreviewVerification` evaluates `user.IdentityExtraction` against `paroki_id` (`nik_hash` first, then `LOWER(nama) = LOWER(?) AND tanggal_lahir = ?`) and reports match/conflict status without mutating state.
    *   On confirmation, `VerifyAndSyncCensus` rejects matches linked to another user with `409 UMAT_USER_ALREADY_LINKED`; if unlinked, binds `user_id` and backfills empty fields; if no match exists, creates a new `umat` row and stores `umat_dokumen(jenis="ktp")`.
    *   When a KK is included, it matches/creates `keluarga` by `nomor_kk_hash`, matches/creates all `umat` members from the KK table, links the caller's row to `caller.UserID`, and stores `umat_dokumen(jenis="kk")` (plus `kartu_pelajar` if provided).
*   **Deletion Guards (`409 UMAT_IN_USE`):**
    *   `DELETE /api/umat/keluarga/:id` is rejected if the household still has active `umat` members.
    *   `DELETE /api/umat/:id` is rejected if the parishioner is still referenced by an active `org_jabatan` (checked via an injected `OrgInUseChecker` callback wired to `org.HasActiveJabatanByUmat` in `internal/app` to preserve [`G3`](conventions.md) feature isolation).
    *   `DELETE /api/umat/referensi/:id` is rejected if its `code` is still used by any active `keluarga` or `umat` in any `paroki`.
*   **Isolation & Least-Privilege ([`G5`](conventions.md)/[`G8`](conventions.md)):** `user:super-admin` and `tenant:paroki-admin` have no implicit access to `/api/umat*` (except `/api/umat/lookup` for `tenant:paroki-admin` and `/api/umat/referensi*`) unless granted `umat:admin`, managed via `tenant_members.umat_admin`.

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
| `409` | `UMAT_SAKRAMEN_CONFLICT` | `PATCH` updates `jenis` to a sacrament type that already exists for that parishioner |
| `409` | `UMAT_REFERENSI_CONFLICT` | `(category, code)` combination is already in use |
| `409` | `UMAT_AMBIGUOUS_MATCH` | Multiple active `umat` records match fallback `nama` + `tanggal_lahir` during verification |
| `409` | `UMAT_IN_USE` | `Keluarga` still has active members, `umat` still holds an active `org_jabatan`, or reference `code` is still in use |
| `422` | `VALIDATION_ERROR` | Date not in `YYYY-MM-DD`, phone not in E.164, invalid reference code, or document file `> 2 MB` |

### Dependencies

*   **Upstream dependencies:** `internal/user` (auth middleware, principal, `VerifyConfirmInput`/`SelfUmatProfile`), `internal/ref` (`ValidateKota`, `ValidateKecamatan`, `ValidateKelurahan`, `GetKeuskupan`, `GetParoki`), `internal/tenant` (`WithTenant`: `ValidateWilayahInParoki`, `ValidateLingkunganInParoki`, `HasParokiTenantMember`), `internal/platform/crypt` (AES-256-GCM + `BlindIndex`), `internal/platform/authz`.
*   **Downstream consumers:** `internal/user` (`SetCensusVerifier` for `/api/me/verify/*` and `/api/me/umat`), `internal/org` (`GetBasic` for `org_jabatan.umat_id`), `internal/agent` (MCP tools).

## Alternatives Considered

### Alternative A: Strict 16-Digit Numeric Validation for `nik` and `nomorKk`

*   **Pros**: Enforces the 16-digit Indonesian civil ID format at the API boundary.
*   **Cons**: Blocks legacy parish records, temporary church registration IDs, and foreign/`KITAS` parishioners during bulk import and manual onboarding.
*   **Reason for Rejection**: `nik` and `nomorKk` inputs accept trimmed strings (`4..32` chars) so temporary parish numbers, foreign/`KITAS` IDs, and legacy records remain valid during import.

### Alternative B: Per-Parish `umat_referensi` or Reusing `ref.Lookup` (`lookups`)

*   **Pros**: Per-parish `umat_referensi` allows custom parish codes; reusing `ref.Lookup` (`paroki_id = NULL`) avoids a separate table/CRUD/UI stack.
*   **Cons**: Per-parish tables fragment demographic taxonomies across parishes. Reusing `ref.Lookup` couples Data Umat's 12 census categories to `ref`'s `2..64` char [`G6`](conventions.md) code validation (blocking 1-char blood type codes `"a"`, `"b"`, `"o"`) and mixes global `ref` permissions with `umat:referensi`.
*   **Reason for Rejection**: `umat_referensi` is kept as a dedicated global table (`UNIQUE (category, code)`) with `1..64` char codes and `user:super-admin` / `tenant:keuskupan-admin` write isolation.

### Alternative C: Modal/Drawer CRUD Forms and Unmasked List Projections

*   **Pros**: Keeps users on the directory table without page navigation and shows full `NIK`/`Nomor KK` in search tables.
*   **Cons**: Degrades mobile ergonomics for multi-section census forms and exposes bulk PII in list responses and AI agent tool outputs.
*   **Reason for Rejection**: Dedicated Inductive UI pages (`/umat/keluarga/new`, `/umat/new`, `/umat/:umatId/sakramen/new`) preserve mobile usability, while list endpoints, MCP tools, and printable summaries mask or omit raw civil IDs (`G10`).

### Alternative D: Storing `umat_dokumen` Blobs in `internal/platform/s3x` vs PostgreSQL `BYTEA`

*   **Pros**: Offloading encrypted images (`<= 2 MB`) to `internal/platform/s3x` avoids PostgreSQL WAL and backup bloat.
*   **Cons**: Introduces distributed consistency overhead (orphan S3 objects on rolled-back `VerifyAndSyncCensus` transactions or hard-deletes) and makes S3 a hard runtime dependency for self-service verification.
*   **Reason for Rejection**: `umat_dokumen.data_enc` stores AES-256-GCM ciphertext in PostgreSQL `BYTEA` so census sync and document cleanup remain strictly transactional and single-dependency.

## Risks & Mitigations

*   **Ambiguous Fallback Matching in `VerifyAndSyncCensus`**: Falling back to `LOWER(nama) = LOWER(?) AND tanggal_lahir = ?` when `nik_hash` is absent can match multiple parishioners with identical names and birth dates, risking wrongful `user_id` binding and `umat_dokumen` access. **Mitigation**: Reject ambiguous (`> 1` row) fallback matches with `409` (requiring `nik_hash` or admin linking on `/umat/:umatId`), and add a functional index on `(paroki_id, LOWER(nama), tanggal_lahir)` if fallback volume grows.
*   **Sequence Retry Exhaustion**: Generating `nomor_registrasi` and `nomor_induk` via `ORDER BY DESC LIMIT 1` with up to 10 retries can fail with `409` under heavy concurrent bulk imports. **Mitigation**: Keep retries bounded at 10 for normal parish/scraper concurrency; upgrade to a per-`(paroki_id, year)` atomic counter row only if contention is observed.
*   **PostgreSQL `BYTEA` Storage Growth**: Storing up to `2 MB` encrypted images in `umat_dokumen` increases database size and memory per download. **Mitigation**: Enforce the `2 MB` upload cap and `Cache-Control: no-store, private`; extract blobs to `internal/platform/s3x` if document volume exceeds DB capacity.
*   **Cross-Parish Scan on `umat_referensi` Deletion**: `DELETE /api/umat/referensi/:id` checks 12 unindexed categorical columns across all parishes. **Mitigation**: Prefer deactivating retired codes via `PATCH` (`active: false`) rather than deleting them, avoiding write amplification from 12 partial indexes.

## Non-Functional Requirements

*   **Security & Privacy**: `NIK`, `Nomor KK`, and binary identity documents are encrypted at rest with AES-256-GCM (`internal/platform/crypt`) and indexed with HMAC-SHA256 blind indexes (`G10`). Document streams return `Cache-Control: no-store, private`. `user:super-admin` and `tenant:paroki-admin` have no implicit access to `/api/umat*` PII without `umat:admin` (`G8`).
*   **Performance & Latency**: Partial unique indexes on active `nomor_registrasi`, `nomor_kk_hash`, `nomor_induk`, `nik_hash`, `user_id`, and `umat_dokumen` plus `(paroki_id, created_at, id)` keyset cursor pagination support indexed parishioner lookups without offset-scan overhead, alongside transactional sequence retries (up to 10 attempts).
*   **Rollout & Rollback**: `keluarga`, `umat`, and `umat_referensi` use `SoftDeleteMixin`; `umat_sakramen` and `umat_dokumen` are hard-deleted child tables managed via Ent schema (`APP_AUTO_MIGRATE=true` in dev/CI/staging; versioned SQL migrations in `migrations/` prior to release).

## Additional Resources

*   [Design Sitemap](SITEMAP.md)
*   [Global Conventions](conventions.md)
*   [API Response Standard](api.md)
*   [Domus Blueprint](../../EGM.md)
*   [Reference (`ref`)](ref.md)
*   [Tenant (`tenant`)](tenant.md)
*   [User (`user`)](user.md)
*   [Organization (`org`)](org.md)
*   [AI Agent (`agent`)](agent.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Implemented Files (As-Built Inventory)

1.  **Ent ORM Schemas (`ent/schema/`)**
    *   `ent/schema/keluarga.go` — `Keluarga` entity and partial unique indexes.
    *   `ent/schema/umat.go` — `Umat` entity and partial unique indexes.
    *   `ent/schema/umat_sakramen.go` — `UmatSakramen` child entity.
    *   `ent/schema/umat_dokumen.go` — `UmatDokumen` encrypted binary child entity.
    *   `ent/schema/umat_referensi.go` — `UmatReferensi` global reference entity.
    *   Generated Ent client (`ent/*`, regenerated via `mise run ent`; versioned SQL migrations in `migrations/` deferred until release).
2.  **Go Feature Facade, MCP, & Backend Layers (`internal/umat/`)**
    *   `internal/umat/umat.go` — Feature facade (`New`, `Register`, `RegisterRole`, `RegisterPermissions`, `WithTenant`, `GetBasic`, `GetByUserID`, `PreviewVerification`, `VerifyAndSyncCensus`, `GetSelfProfile`).
    *   `internal/umat/mcp.go`, `internal/umat/mcp_test.go` — Masked `umat_*` MCP tools.
    *   `internal/umat/domain/{dto,errors}.go` — Request/response DTOs, `MaskPII`, and sentinel errors.
    *   `internal/umat/repo/{repo,dokumen,referensi,sakramen,verify}.go` — Ent persistence and query helpers.
    *   `internal/umat/service/{service,keluarga,umat,sakramen,dokumen,referensi,validation,verify}.go` — Business rules, encryption, sequence retries, and census sync.
    *   `internal/umat/handler/{handler,dokumen,referensi,sakramen}.go` — Thin Fiber v3 HTTP handlers and Swag annotations (`api/swagger.json` regenerated via `mise run api`).
    *   `internal/umat/{umat_test,umat_verify_test}.go`, `internal/umat/service/validation_test.go` — Unit and `ApiTestSuite` integration tests.
3.  **Frontend Feature (`ui/app/features/umat/`)**
    *   `ui/app/features/umat/{app,model,routes}.ts`, `ui/app/features/umat/model.test.ts` — App switcher, domain helpers, and route entries.
    *   `ui/app/features/umat/api/{keys,types,errors,queries,actions}.ts` — TanStack Query + `openapi-fetch` client (`ui/app/shared/api/schema.d.ts`).
    *   `ui/app/features/umat/components/{KeluargaSectionCards,UmatForbiddenCard,UmatSectionCards}.tsx` — Feature-scoped UI components.
    *   `ui/app/features/umat/pages/{UmatDirectoryPage,UmatCreateWizardPage,UmatDetailPage,UmatSakramenFormPage,KeluargaListPage,KeluargaCreatePage,KeluargaDetailPage,UmatReferensiPage,UmatReferensiFormPage}.tsx` — Dedicated Inductive UI pages with collapsible `"Filter Lanjutan"` panel on narrow viewports.
4.  **E2E Test Modules (`e2e/`)**
    *   `e2e/pages/umat/umat.page.ts` and `e2e/steps/umat/umat.steps.ts` — Playwright/E2E page objects and step definitions.

### Verification Plan

*   **Typecheck & UI QC**: `bun run --cwd ui typecheck` (or `mise run qc:ui`)
*   **Backend Unit & API Tests**: `go test -race ./internal/umat/...` (and `mise run qc:api`)
*   **E2E/Integration**: `mise run qc:e2e` and `mise run e2e` (covering `/umat`, `/umat/keluarga`, `/umat/referensi`, `/umat/:umatId`, `/api/umat/lookup`, and masked MCP tools)
