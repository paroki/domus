# Cantus Domain

## Overview
Defines domain constants, authorization identifiers, DTOs, sentinel errors, and the AI partitur extraction interface for the global cross-parish `cantus` catalog.

## Interface
- `[dto.go:RoleAdmin]` (`authz.Role("cantus", "admin")`), `[dto.go:PermCantus]` (`authz.Permission("cantus", "cantus")`): Feature-owned Casbin role and resource permission identifiers.
- `[dto.go:JenisLagu]`, `[dto.go:JenisMazmur]`, `[dto.go:JenisProfan]`: Allowed cantus types (`lagu`, `mazmur`, `profan`).
- `[dto.go:MediaTypeImage]`, `[dto.go:MediaTypePDF]`, `[dto.go:MediaTypeAudio]`, `[dto.go:MediaTypeVideo]`, `[dto.go:MaxCantusMediaBytes]`: Supported media attachment types and 20 MiB upload size ceiling.
- `[dto.go:UploadCantusMediaResponse]`, `[dto.go:CantusMedia]`, `[dto.go:CantusResponse]`: API response and media attachment DTOs.
- `[dto.go:CantusSearchFilter]`, `[dto.go:SearchCantusRequest]`, `[dto.go:CreateCantusRequest]`, `[dto.go:UpdateCantusRequest]`: Catalog search and mutation request DTOs.
- `[dto.go:PartiturExtractInput]`, `[dto.go:ExtractedCantusDraft]`, `[dto.go:PartiturExtractOutput]`, `[dto.go:ExtractPartiturPDFRequest]`, `[dto.go:PartiturExtractor]`: AI Vision PDF partitur extraction contracts.
- `[errors.go:ErrCantusNotFound]`, `[errors.go:ErrCantusCodeConflict]`, `[errors.go:ErrCantusInUse]`, `[errors.go:ErrCantusForbidden]`, `[errors.go:ErrCantusStorageUnconfigured]`, `[errors.go:ErrPartiturExtractFailed]`: Feature sentinel `errx` errors.
- `[errors.go:ValidationError]`: Constructs a field-level validation error via `errx.ValidationError`.

## Invariants
- `[dto.go:MaxCantusMediaBytes]`: Maximum uploaded cantus media size is fixed at 20 MiB (`20 * 1024 * 1024`).
- `[dto.go:CreateCantusRequest]`, `[dto.go:UpdateCantusRequest]`, `[dto.go:CantusSearchFilter]`: `Jenis` struct validation tags constrain values to `lagu`, `mazmur`, or `profan`; `[dto.go:SearchCantusRequest]` constrains `Limit` to `1..100`.
- `[dto.go:PartiturExtractInput]`: Raw PDF `Data` is excluded from JSON serialization (`json:"-"`).

## Side Effects
- None

## Verification
- Run: `go test ./internal/cantus/domain/...`
