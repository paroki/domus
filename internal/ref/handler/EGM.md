# Ref Handler

## Overview
Exposes Fiber v3 HTTP endpoints under `/ref/*` for ecclesial directories (`keuskupan`, `kevikepan`, `paroki`), Indonesian civil geography (`kota`, `kecamatan`, `kelurahan`), and hybrid global/parish `lookups`.

## Interface
- `[handler.go:Handler]`, `[handler.go:New]`, `[handler.go:Register]` — Handler struct, constructor, and route registration for `/ref/keuskupan`, `/ref/kevikepan`, `/ref/kota`, `/ref/kecamatan`, `/ref/kelurahan`, `/ref/paroki`, and `/ref/lookups`.
- `[keuskupan.go:SearchKeuskupan]`, `[keuskupan.go:GetKeuskupan]`, `[keuskupan.go:CreateKeuskupan]`, `[keuskupan.go:UpdateKeuskupan]`, `[keuskupan.go:DeleteKeuskupan]` — Diocese search and CRUD endpoints.
- `[kevikepan.go:SearchKevikepan]`, `[kevikepan.go:GetKevikepan]`, `[kevikepan.go:CreateKevikepan]`, `[kevikepan.go:UpdateKevikepan]`, `[kevikepan.go:DeleteKevikepan]` — Vicariate search and CRUD endpoints.
- `[paroki.go:SearchParoki]`, `[paroki.go:GetParoki]`, `[paroki.go:CreateParoki]`, `[paroki.go:UpdateParoki]`, `[paroki.go:DeleteParoki]` — Parish search and CRUD endpoints.
- `[lookup.go:SearchLookups]`, `[lookup.go:GetLookup]`, `[lookup.go:CreateLookup]`, `[lookup.go:UpdateLookup]`, `[lookup.go:DeleteLookup]` — Hybrid lookup search and CRUD endpoints.
- `[sipil.go:SearchKota]`, `[sipil.go:GetKota]`, `[sipil.go:CreateKota]`, `[sipil.go:UpdateKota]`, `[sipil.go:DeleteKota]`, `[sipil.go:SearchKecamatan]`, `[sipil.go:GetKecamatan]`, `[sipil.go:CreateKecamatan]`, `[sipil.go:UpdateKecamatan]`, `[sipil.go:DeleteKecamatan]`, `[sipil.go:SearchKelurahan]`, `[sipil.go:GetKelurahan]`, `[sipil.go:CreateKelurahan]`, `[sipil.go:UpdateKelurahan]`, `[sipil.go:DeleteKelurahan]` — Civil geography search and CRUD endpoints.

## Invariants
- `[handler.go:Register]` protects all `/ref/*` route groups with `authMW` and `requireAuth`, applies read/write middleware on static-permission routes (`keuskupan`, `kota`, `kecamatan`, `kelurahan`), and delegates multi-tier scoped write checks (`kevikepan`, `paroki`, `lookups`, `PATCH /ref/keuskupan/:id`) to `internal/ref/service`.
- `[handler.go:decodeStrictJSON]` rejects unknown JSON fields and trailing tokens (`DisallowUnknownFields`) and executes Fiber's configured `StructValidator`.
- `[handler.go:parseCursorAndLimit]` clamps limits to `[1, httpx.MaxLimit]` (default `httpx.DefaultLimit`) and decodes `(CreatedAt, ID)` cursors.

## Side Effects
- None (delegates persistence to `internal/ref/service`).

## Verification
- Run: `go test ./internal/ref/handler/...`
