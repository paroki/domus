# Klerus Feature

## Overview
Feature root wiring clergy (`klerus`) profiles and assignments (`penugasan`) across HTTP routes, Casbin RBAC policies, cross-feature reference in-use guards, and MCP tools.

## Interface
- `[klerus.go:Klerus]`, `[klerus.go:KlerusPenugasan]`, `[klerus.go:PermKlerus]`: Re-exported cross-feature DTOs and `klerus:klerus` Casbin permission constant.
- `[klerus.go:Feature]`, `[klerus.go:New]`: Feature container and constructor wiring `repo`, `service` (with `*ref.Feature` as `service.RefPort`), and `handler`.
- `[klerus.go:Feature.Register]`: Mounts `/klerus` HTTP routes under `/api` with auth and global read permission middleware.
- `[klerus.go:Feature.RegisterPermissions]`: Registers `klerus:klerus` policies on `user:user` (read) and `user:super-admin`, `tenant:keuskupan-admin`, `tenant:paroki-admin` (read/write) in `authz.DomainGlobal`.
- `[klerus.go:Feature.GetKlerus]`, `[klerus.go:Feature.IsKeuskupanInUseByKlerus]`, `[klerus.go:Feature.IsKevikepanInUseByKlerus]`, `[klerus.go:Feature.IsParokiInUseByKlerus]`, `[klerus.go:Feature.IsKongregasiInUseByKlerus]`: Cross-feature lookup and reference deletion-guard methods.
- `[mcp.go:Feature.RegisterMCP]`, `[mcp.go:MCPKlerusPenugasanItem]`, `[mcp.go:MCPKlerusItem]`, `[mcp.go:MCPKlerusSearchInput]`, `[mcp.go:MCPKlerusSearchOutput]`, `[mcp.go:MCPKlerusGetInput]`, `[mcp.go:MCPKlerusCreateInput]`, `[mcp.go:MCPKlerusUpdateInput]`, `[mcp.go:MCPKlerusSetPenugasanInput]`: Registers `klerus_search`, `klerus_get`, `klerus_create`, `klerus_update`, and `klerus_set_penugasan` MCP tools.
- Subdirectories:
  - `./domain/README.md` — Clergy constants, display-name formatting, scope-position rules, DTOs, and sentinel errors.
  - `./handler/README.md` — Fiber v3 HTTP endpoints, strict JSON decoding, and cursor pagination.
  - `./repo/README.md` — Ent PostgreSQL persistence, single-leader rotation, and reference in-use queries.
  - `./service/README.md` — Scoped RBAC, validation/normalization, assignment auto-rotation, and `ref` leader write-through sync.

## Invariants
- `[mcp.go:requireMCPActor]`, `[mcp.go:Feature.authorizeMCPRead]`: All MCP tools require an authenticated user (`user.UserContext`); read tools enforce Casbin `PermKlerus` `ActionRead` when `enforcer` is non-nil, while write tools delegate scoped RBAC checks to `service.Service`.
- `[mcp.go:Feature.mcpKlerusSetPenugasan]`: Dispatches to `UpdatePenugasan` when `penugasanId` is provided and to `CreatePenugasan` (requiring `tanggalMulai`) otherwise; dates accept RFC3339 or `YYYY-MM-DD` via `[mcp.go:parseMCPTime]`.
- `[mcp.go:Feature.mcpKlerusSearch]`: Clamps `Limit` to `[1, httpx.MaxLimit]` with default `httpx.DefaultLimit`.

## Side Effects
- `[klerus.go:Feature.Register]`: Mounts `/klerus` routes on the Fiber router.
- `[klerus.go:Feature.RegisterPermissions]`: Writes Casbin role policies into `*authz.Enforcer`.
- `[mcp.go:Feature.RegisterMCP]`: Registers five tools on `*mcp.Server` (no-op if `s == nil`).

## Verification
- Run: `go test ./internal/klerus/...`
