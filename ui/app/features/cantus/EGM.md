# cantus

## Overview

Liturgical songbook (`Cantus`) feature module for searching, viewing, creating, editing, and attaching media to parish liturgical hymns and psalms.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Cantus in `~/apps`.
- `ROLE_CANTUS_ADMIN`, `CANTUS_MEDIA_ACCEPT`, `CANTUS_JENIS_OPTIONS`, `CANTUS_SUMBER_SUGGESTIONS`, `CANTUS_KATEGORI_SUGGESTIONS`, `CANTUS_SIKLUS_OPTIONS`, `CANTUS_MEDIA_TYPES`, `CantusActiveFilter`, `CantusDirectoryFilters`, `isCantusAdmin`, `cantusJenisLabel`, `slugifyCantus`, `MazmurMetaForm`, `parseMazmurMeta`, `buildMazmurMeta`, `LaguMetaForm`, `parseLaguMeta`, `buildLaguMeta`, `parseCantusDirectoryFilters`, `validateCantusSlug`, `validateCantusMediaURL`, `normalizeTagList`, `CantusKreditForm`, `parseCantusKredit`, `buildCantusKredit`, `cleanCantusMediaList`, `defaultCantusMediaTitleFromFilename` [model.ts:isCantusAdmin] — Role guard (`cantus:admin`), filter parsing, slug/media URL validation, and structured metadata builders.
- `default` [routes.ts:default] — Route definitions for `/cantus`, `/cantus/new`, and `/cantus/:cantusId`.
- `api`: [./api/EGM.md](./api/EGM.md) — Cantus search/detail queries, CRUD/media upload mutations, error mapping, and DTOs.
- `components`: [./components/EGM.md](./components/EGM.md) — `CantusForbiddenCard`, `CantusMediaUploadButton`, and `CantusSectionCards`.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Directory, creation wizard, and song detail pages.

## Invariants

- Songbook write operations require `ROLE_CANTUS_ADMIN` (`"cantus:admin"`) checked via `isCantusAdmin` [model.ts:ROLE_CANTUS_ADMIN] [model.ts:isCantusAdmin].
- Liturgical cycle options are constrained to `["A", "B", "C", "I", "II"]` and media types to `["image", "pdf", "audio", "video"]` [model.ts:CANTUS_SIKLUS_OPTIONS] [model.ts:CANTUS_MEDIA_TYPES].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
