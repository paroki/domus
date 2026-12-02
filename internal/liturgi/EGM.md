# Liturgi

## Overview
Feature module facade that wires parish liturgical ministry (`bidang`) configuration, Mass schedules (`jadwal`), officer assignments (`petugas`), song lists (`lagu`), reminder scheduling, Casbin permissions, HTTP routes, and 8 MCP tools.

## Interface
- `[liturgi.go:RoleAdmin]`, `[liturgi.go:PermJadwal]`, `[liturgi.go:PermBidang]`, `[liturgi.go:PermPetugas]`, `[liturgi.go:PermLagu]` — Re-exported Casbin role and permission constants.
- `[liturgi.go:Option]`, `[liturgi.go:WithCantus]`, `[liturgi.go:WithRef]`, `[liturgi.go:WithTenant]` — Functional options wiring optional `cantus`, `ref`, and `tenant` feature adapters.
- `[liturgi.go:Feature]`, `[liturgi.go:New]`, `[liturgi.go:Register]`, `[liturgi.go:RegisterPermissions]` — Feature container, constructor, HTTP route mounting, and Casbin role/policy registration.
- `[liturgi.go:IsCantusInUse]`, `[liturgi.go:IsOrgInUse]`, `[liturgi.go:ListMyTugas]`, `[liturgi.go:ListActivePetugasRecipients]`, `[liturgi.go:RunReminderTick]`, `[liturgi.go:StartReminderScheduler]` — Cross-feature cantus and org usage queries, personal liturgical duty query, active event recipient expansion, and background reminder scheduler entrypoints.
- `[mcp.go:RegisterMCP]` — Registers 8 MCP tools (`liturgi_list_misa`, `liturgi_list_tugas`, `liturgi_create_misa`, `liturgi_update_misa`, `liturgi_set_petugas`, `liturgi_respond_tugas`, `liturgi_approve_pengganti`, `liturgi_set_lagu`) with MCP DTOs (`[mcp.go:MCPLiturgiPetugas]`, `[mcp.go:MCPLiturgiLagu]`, `[mcp.go:MCPLiturgiJadwal]`, `[mcp.go:MCPLiturgiTugas]`, and tool input/output structs).
- Subdirectories:
  - `./domain/EGM.md` — Liturgi DTOs, canonical bidang/song-part constants, and sentinel errors.
  - `./repo/EGM.md` — Ent persistence queries and mutations for bidang, petugas, and lagu.
  - `./service/EGM.md` — Liturgi business logic, authorization, substitute workflow, and reminder scheduler.
  - `./handler/EGM.md` — Fiber v3 HTTP endpoints under `/liturgi`.

## Invariants
- `[liturgi.go:Register]` enforces authentication and active parish tenant context via `requireTenantMiddleware` on all `/liturgi` endpoints.
- `[mcp.go:RegisterMCP]` requires an active tenant principal (`user.RequireTenant`) in every MCP tool handler and parses/formats timestamps in the resolved parish timezone (`ResolveParokiLocation`).

## Side Effects
- `[liturgi.go:RegisterPermissions]` — Registers `liturgi:admin` role metadata and writes global Casbin role permission policies to `authz.Enforcer`.
- `[liturgi.go:StartReminderScheduler]` — Starts a background goroutine dispatching periodic liturgy reminders.

## Verification
- Run: `go test ./internal/liturgi/...`
