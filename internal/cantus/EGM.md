# Cantus Feature

## Overview
Feature root wiring the global cross-parish `cantus` catalog (songs, psalms, and BPI entries) across HTTP routes, Casbin RBAC policies, dynamic S3 storage settings, cross-feature lookup/hooks, and MCP tools.

## Interface
- `[cantus.go:SettingS3Endpoint]`, `[cantus.go:SettingS3Region]`, `[cantus.go:SettingS3Bucket]`, `[cantus.go:SettingS3AccessKeyID]`, `[cantus.go:SettingS3SecretAccessKey]`, `[cantus.go:SettingS3PublicBaseURL]`: Dynamic setting keys for S3 storage configuration.
- `[cantus.go:Cantus]`, `[cantus.go:CantusMedia]`, `[cantus.go:PartiturExtractInput]`, `[cantus.go:PartiturExtractOutput]`, `[cantus.go:ExtractedCantusDraft]`, `[cantus.go:PartiturExtractor]`: Re-exported cross-feature DTOs and interfaces from `domain`.
- `[cantus.go:RoleAdmin]`, `[cantus.go:PermCantus]`: Re-exported Casbin role and permission constants.
- `[cantus.go:Feature]`, `[cantus.go:New]`: Feature container and constructor wiring `repo`, `service`, and `handler`.
- `[cantus.go:Feature.Register]`: Mounts `/cantus` HTTP endpoints under the provided Fiber router with auth and global read/write middleware.
- `[cantus.go:Feature.RegisterPermissions]`: Registers the global `cantus:admin` role and read/write Casbin policies (`user:user` read; `cantus:admin` read/write).
- `[cantus.go:Feature.GetCantus]`: Cross-feature read lookup by UUID.
- `[cantus.go:Feature.SetInUseChecker]`, `[cantus.go:Feature.SetPartiturExtractor]`: Cross-feature hook registrations forwarded to `service.Service`.
- `[cantus.go:Feature.RegisterSettings]`: Registers S3 storage setting descriptors and attaches a hot-reload `OnChange` listener.
- `[mcp.go:Feature.RegisterMCP]`, `[mcp.go:MCPSearchInput]`, `[mcp.go:MCPCantusItem]`, `[mcp.go:MCPSearchOutput]`, `[mcp.go:MCPGetInput]`, `[mcp.go:MCPCreateInput]`, `[mcp.go:MCPUpdateInput]`, `[mcp.go:MCPExtractPDFInput]`, `[mcp.go:MCPDeleteInput]`, `[mcp.go:MCPDeleteOutput]`: Registers `cantus_search`, `cantus_get`, `cantus_extract_pdf`, `cantus_create`, `cantus_update`, and `cantus_delete` MCP tools.
- Subdirectories:
  - `./domain/README.md` — Domain constants, DTOs, sentinel errors, and `PartiturExtractor` contract.
  - `./handler/README.md` — Fiber v3 HTTP endpoints, strict JSON decoding, and cursor pagination.
  - `./repo/README.md` — Ent PostgreSQL persistence, keyset search, and soft-delete reactivation.
  - `./service/README.md` — Business logic, S3 media upload/promotion, and SSRF-safe PDF partitur extraction.

## Invariants
- `[cantus.go:Feature.requireWriteMiddleware]`, `[mcp.go:Feature.authorizeMCP]`: All write operations (HTTP and MCP) enforce Casbin `authz.ActionWrite` on `PermCantus` in `authz.DomainGlobal`, returning `domain.ErrCantusForbidden` when denied or when `enforcer` is nil.
- `[mcp.go:Feature.mcpCantusSearch]`: Defaults `Active` filter to `true` when omitted and clamps `Limit` to `[1, httpx.MaxLimit]`.
- `[mcp.go:Feature.mcpCantusGet]`, `[mcp.go:Feature.mcpCantusDelete]`: Require at least one of `cantusId` (valid UUID) or `slug`.
- `[cantus.go:Feature.RegisterSettings]`: Clears the active S3 client (`SetS3Client(nil)`) when all S3 endpoint/bucket/credential/public-URL fields are empty; otherwise builds a path-style `s3x.Client` (`ForcePathStyle: true`).

## Side Effects
- `[cantus.go:Feature.Register]`: Mounts `/cantus` routes on the Fiber router.
- `[cantus.go:Feature.RegisterPermissions]`: Mutates Casbin role registry and policy store via `enforcer.RegisterRole` and `enforcer.AddPermissionForRole`.
- `[cantus.go:Feature.RegisterSettings]`: Registers descriptors in `setting.Store` and subscribes an `OnChange` callback that reinitializes the S3 client on `service.Service`.
- `[mcp.go:Feature.RegisterMCP]`: Registers six tools on the `*mcp.Server`.

## Verification
- Run: `go test ./internal/cantus/...`
