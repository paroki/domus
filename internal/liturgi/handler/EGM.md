# Liturgi Handler

## Overview
Exposes Fiber v3 HTTP endpoints under `/liturgi` for parish liturgical bidang configuration, Mass schedule CRUD/search, officer assignment/response/substitute approval, and liturgical song management.

## Interface
- `[handler.go:Handler]`, `[handler.go:New]`, `[handler.go:Register]` — HTTP handler struct, constructor, and route registration mounting `/liturgi/bidang`, `/liturgi/jadwal`, `/liturgi/jadwal/:eventId/petugas`, and `/liturgi/jadwal/:eventId/lagu`.
- `[handler.go:ListBidang]`, `[handler.go:UpdateBidang]` — `GET /liturgi/bidang` and `PATCH /liturgi/bidang/:roleSlug`.
- `[handler.go:SearchJadwal]`, `[handler.go:GetJadwal]`, `[handler.go:CreateJadwal]`, `[handler.go:UpdateJadwal]`, `[handler.go:DeleteJadwal]` — Mass schedule search (`POST /liturgi/jadwal/search`) and CRUD endpoints.
- `[petugas.go:CreatePetugas]`, `[petugas.go:UpdatePetugas]`, `[petugas.go:RespondPetugas]`, `[petugas.go:ApprovePengganti]`, `[petugas.go:DeletePetugas]` — Officer assignment, response, substitute approval, and deletion endpoints.
- `[lagu.go:CreateLagu]`, `[lagu.go:UpdateLagu]`, `[lagu.go:DeleteLagu]` — Liturgical song CRUD endpoints.

## Invariants
- `[handler.go:Register]` protects all `/liturgi` routes with `authMW`, `requireAuth`, and `requireTenant`, and gates read endpoints with `requireBidangRead` or `requireJadwalRead`.
- `[handler.go:decodeStrictJSON]` rejects unknown JSON fields and trailing tokens (`DisallowUnknownFields`) and runs Fiber's configured `StructValidator`.
- `[handler.go:SearchJadwal]` clamps pagination limits to `[1, httpx.MaxLimit]` (defaulting to `httpx.DefaultLimit`) and encodes cursors from `(StartAt, ID)`.

## Side Effects
- None (delegates persistence and notifications to `internal/liturgi/service`).

## Verification
- Run: `go test ./internal/liturgi/handler/...`
