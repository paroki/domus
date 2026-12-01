# Umat Feature (`internal/umat`)

## Overview
Root facade for the parishioner (`umat`), household (`keluarga`), sacramental history (`sakramen`), encrypted identity document (`dokumen`), and global reference dictionary (`referensi`) vertical slice. Wires repository, service, HTTP handler, Casbin roles/policies, cross-feature facade helpers (including census verification sync for `internal/user`), and read-only PII-masked MCP tools.

## Interface
- Re-exported types and Casbin constants: `UmatBasic`, `RoleAdmin`, `PermKeluarga`, `PermUmat`, `PermReferensi` `[umat.go:UmatBasic,RoleAdmin,PermKeluarga,PermUmat,PermReferensi]`
- Constructor & options: `Feature`, `Option`, `WithTenant`, `New` `[umat.go:Feature,Option,WithTenant,New]`
- HTTP & RBAC registration: `Feature.Register`, `Feature.RegisterPermissions` `[umat.go:Register,RegisterPermissions]`
- Cross-feature facade methods: `Feature.GetBasic`, `Feature.GetByUserID`, `Feature.PreviewVerification`, `Feature.VerifyAndSyncCensus`, `Feature.GetSelfProfile` `[umat.go:GetBasic,GetByUserID,PreviewVerification,VerifyAndSyncCensus,GetSelfProfile]`
- MCP tool registration & schemas: `Feature.RegisterMCP` (`umat_search`, `umat_get`, `umat_list_keluarga`, `umat_get_keluarga`, `umat_list_referensi`), `UmatSearchInput`, `MCPUmat`, `UmatSearchOutput`, `UmatGetInput`, `MCPUmatKeluargaSummary`, `MCPUmatSakramen`, `MCPUmatDetail`, `UmatListKeluargaInput`, `MCPKeluarga`, `UmatListKeluargaOutput`, `UmatGetKeluargaInput`, `MCPKeluargaAnggotaSummary`, `MCPKeluargaDetail`, `UmatListReferensiInput`, `MCPReferensiItem`, `UmatListReferensiOutput` `[mcp.go:RegisterMCP,UmatSearchInput,MCPUmat,UmatSearchOutput,UmatGetInput,MCPUmatKeluargaSummary,MCPUmatSakramen,MCPUmatDetail,UmatListKeluargaInput,MCPKeluarga,UmatListKeluargaOutput,UmatGetKeluargaInput,MCPKeluargaAnggotaSummary,MCPKeluargaDetail,UmatListReferensiInput,MCPReferensiItem,UmatListReferensiOutput]`
- Subdirectories:
  - `./domain/README.md` — DTOs, Casbin role/permission constants, reference categories, PII masking, and sentinel errors
  - `./handler/README.md` — Fiber v3 HTTP endpoints under `/api/umat` and `/api/umat/referensi`
  - `./repo/README.md` — Ent-backed PostgreSQL queries and transactional mutations
  - `./service/README.md` — Business logic, validation, PII encryption, authorization, and verification sync

## Invariants
- All MCP tools registered by `RegisterMCP` are strictly read-only and never accept or emit raw unmasked NIK or Nomor KK (`MCPUmat`, `MCPUmatDetail`, `MCPKeluarga`, `MCPKeluargaDetail` expose only masked values) `[mcp.go:RegisterMCP,UmatSearchInput,MCPUmatDetail,UmatListKeluargaInput,MCPKeluargaDetail]`
- `authorizeMCP` enforces authenticated principal, active paroki tenant context, and Casbin `ActionRead` on `ParokiDomain` (or `DomainGlobal` for `PermReferensi`) before executing any MCP tool `[mcp.go:authorizeMCP]`
- `Register` enforces authentication and active paroki tenant context on `/api/umat` endpoints while allowing `/api/umat/referensi` to be accessed globally with `PermReferensi` read permission `[umat.go:Register,requireTenantMiddleware,parokiDomainFromContext]`

## Side Effects
- Registers `umat:admin` role descriptor and global Casbin policies for `umat:admin`, `user:super-admin`, `tenant:keuskupan-admin`, and `user:user` in `authz.Enforcer` `[umat.go:RegisterPermissions]`
- Mounts Fiber HTTP routes onto the shared API router and registers 5 MCP tools onto `mcp.Server` `[umat.go:Register]` `[mcp.go:RegisterMCP]`
- Delegates database mutations, PII encryption, and cross-feature lookups to `./service/README.md`, `tenant.Feature`, and `ref.Feature` `[umat.go:New,VerifyAndSyncCensus]`

## Verification
- Run: `go test ./internal/umat/...`
