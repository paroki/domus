# Liturgi Domain

## Overview
Defines the domain types, Casbin role/permission identifiers, canonical liturgical bidang/song-part vocabularies, HTTP request/response DTOs, and sentinel errors for the parish liturgy feature.

## Interface
- `[dto.go:RoleAdmin]`, `[dto.go:PermJadwal]`, `[dto.go:PermBidang]`, `[dto.go:PermPetugas]`, `[dto.go:PermLagu]` — Feature-owned Casbin role (`liturgi:admin`) and resource permission identifiers.
- `[dto.go:BidangRoles]`, `[dto.go:IsValidBidangRole]` — Canonical ordered slice of the 6 liturgical bidang role slugs (`lektor`, `mazmur`, `pembagi-komuni`, `misdinar`, `organis`, `kor`) and membership validator.
- `[dto.go:DefaultSongParts]`, `[dto.go:IsValidSongPartSlug]`, `[dto.go:IsDefaultSongPart]` — Canonical default liturgical song part slugs and slug format validator (`^[a-z0-9][a-z0-9_-]{1,63}$`).
- `[dto.go:LiturgiBidangResponse]`, `[dto.go:UpdateLiturgiBidangRequest]` — Bidang configuration DTOs.
- `[dto.go:LiturgiJadwalResponse]`, `[dto.go:LiturgiJadwalSearchFilter]`, `[dto.go:SearchLiturgiJadwalRequest]`, `[dto.go:CreateLiturgiJadwalRequest]`, `[dto.go:UpdateLiturgiJadwalRequest]` — Parish Mass schedule DTOs.
- `[dto.go:ListLiturgiTugasRequest]`, `[dto.go:LiturgiTugasResponse]` — Caller-scoped personal liturgical duty listing DTOs.
- `[dto.go:LiturgiRSVPResponse]`, `[dto.go:LiturgiRSVPSummaryResponse]` — Embedded Mass RSVP response DTOs.
- `[dto.go:LiturgiPetugasResponse]`, `[dto.go:CreateLiturgiPetugasRequest]`, `[dto.go:UpdateLiturgiPetugasRequest]`, `[dto.go:RespondLiturgiPetugasRequest]`, `[dto.go:ApproveLiturgiPenggantiRequest]` — Officer assignment, response, and substitute approval DTOs.
- `[dto.go:LiturgiLaguResponse]`, `[dto.go:CreateLiturgiLaguRequest]`, `[dto.go:UpdateLiturgiLaguRequest]` — Liturgical song entry DTOs.
- `[errors.go:ErrJadwalNotFound]`, `[errors.go:ErrPetugasNotFound]`, `[errors.go:ErrLaguNotFound]`, `[errors.go:ErrForbidden]`, `[errors.go:ErrInvalidTimeRange]`, `[errors.go:ValidationError]` — Domain sentinel errors and 422 field validation error constructor.

## Invariants
- `[dto.go:BidangRoles]` maintains a fixed canonical ordering of exactly 6 liturgical bidang slugs validated by `[dto.go:IsValidBidangRole]`.
- `[dto.go:IsValidSongPartSlug]` enforces lowercase alphanumeric/hyphen/underscore slugs of length 2–64 (`songPartSlugRe`).

## Side Effects
- None

## Verification
- Run: `go test ./internal/liturgi/domain/...`
