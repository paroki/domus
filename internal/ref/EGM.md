# Ref

## Overview
Feature module facade that wires reference master data for ecclesial directories (`Keuskupan`, `Kevikepan`, `Paroki`), Indonesian civil geography (`Kota`, `Kecamatan`, `Kelurahan`), hybrid global/parish `Lookup` tables, Casbin permissions, HTTP routes, cross-feature validation/sync helpers, and 4 read-only MCP tools.

## Interface
- `[ref.go:Keuskupan]`, `[ref.go:Kevikepan]`, `[ref.go:Kota]`, `[ref.go:Kecamatan]`, `[ref.go:Kelurahan]`, `[ref.go:Paroki]`, `[ref.go:Lookup]`, `[ref.go:KlerusInUseChecker]` — Re-exported read-only DTO and port type aliases for downstream features.
- `[ref.go:PermKeuskupan]`, `[ref.go:PermKevikepan]`, `[ref.go:PermSipil]`, `[ref.go:PermParoki]`, `[ref.go:PermMasterData]` — Feature-owned Casbin resource permission constants.
- `[ref.go:Feature]`, `[ref.go:New]`, `[ref.go:Register]`, `[ref.go:RegisterPermissions]`, `[ref.go:Bootstrap]`, `[ref.go:SetKlerusInUseChecker]` — Feature container, constructor, route/permission registration, lookup seeding, and `klerus` dependency hook.
- `[ref.go:GetKeuskupan]`, `[ref.go:GetKevikepan]`, `[ref.go:ValidateKota]`, `[ref.go:ValidateKecamatan]`, `[ref.go:ValidateKelurahan]`, `[ref.go:GetParoki]`, `[ref.go:GetParokiByCode]`, `[ref.go:HasActiveLookup]`, `[ref.go:SyncKeuskupanUskup]`, `[ref.go:SyncKevikepanVikep]`, `[ref.go:SyncParokiPastor]` — Cross-feature lookup, hierarchy validation, and denormalized leader-name write-through helpers.
- `[mcp.go:RegisterMCP]` — Registers 4 read-only MCP tools (`ref_get_paroki`, `ref_list_paroki`, `ref_list_kevikepan`, `ref_list_lookups`) with MCP DTOs (`[mcp.go:MCPRefParoki]`, `[mcp.go:MCPRefLookup]`, `[mcp.go:MCPRefKevikepan]`, and tool input/output structs).
- Subdirectories:
  - `./domain/README.md` — Ref DTOs and sentinel errors.
  - `./repo/README.md` — Ent persistence and referential-integrity usage checks.
  - `./service/README.md` — Ref business logic, multi-tier authorization, hierarchy validation, and lookup override resolution.
  - `./handler/README.md` — Fiber v3 HTTP endpoints under `/ref/*`.

## Invariants
- `[ref.go:Register]` mounts `/ref/*` routes behind `AuthenticateMiddleware`, `RequireAuth`, and Casbin resource permission middleware.
- `[mcp.go:RegisterMCP]` enforces global Casbin read access (`requireMCPGlobalAccess`) on all 4 tools and additionally requires active tenant context (`requireMCPAccess`) for `ref_get_paroki`, `ref_list_lookups`, and `ref_list_kevikepan` when `keuskupanId` is omitted.

## Side Effects
- `[ref.go:RegisterPermissions]` — Writes global Casbin permission policies for `user:super-admin`, `user:user`, `tenant:keuskupan-admin`, and `tenant:paroki-admin` to `authz.Enforcer`.
- `[ref.go:Bootstrap]` — Seeds default global `kongregasi` lookups into the database.

## Verification
- Run: `go test ./internal/ref/...`
