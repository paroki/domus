# Org

## Overview
Feature module facade that wires parish organization management, memberships, multi-use invite links, leadership periods (`periode`), position trees (`jabatan`), Casbin role/policy registration, HTTP routes, cross-feature membership helpers, and 6 MCP tools.

## Interface
- `[config.go:Config]`, `[config.go:GetConfig]` — Default invite TTL configuration (`InviteDefaultTTL: 24h`, `InviteMaxTTL: 168h`).
- `[org.go:Organization]`, `[org.go:Member]`, `[org.go:Invite]`, `[org.go:InvitePreview]`, `[org.go:OrgPeriode]`, `[org.go:OrgJabatan]` — Re-exported read-only DTO type aliases for downstream features.
- `[org.go:RoleAdmin]`, `[org.go:RoleMember]`, `[org.go:PermOrgs]`, `[org.go:PermMembers]`, `[org.go:PermInvites]` — Feature-owned Casbin roles (`org:admin`, `org:member`) and resource permissions.
- `[org.go:Option]`, `[org.go:WithUmat]`, `[org.go:WithTenant]`, `[org.go:WithGowaClient]` — Functional options wiring `umat`, `tenant`, and `gowa` adapters.
- `[org.go:Feature]`, `[org.go:New]`, `[org.go:Register]`, `[org.go:RegisterPermissions]`, `[org.go:SetWhatsAppUnlinkHook]` — Feature container, constructor, HTTP route registration, Casbin role/policy registration, and WhatsApp unlink hook.
- `[org.go:GetOrganization]`, `[org.go:IsMember]`, `[org.go:IsAdmin]`, `[org.go:ListUserOrgs]`, `[org.go:ValidateInviteCode]`, `[org.go:RedeemInviteForUser]` — Cross-feature facade methods consumed by `liturgi`, `event`, and auth/onboarding flows.
- `[org.go:LookupActiveBindCode]`, `[org.go:RedeemWhatsAppBindCode]`, `[org.go:GetByWhatsAppGroupJID]`, `[org.go:NotifyWhatsAppGroup]`, `[org.go:CleanupExpiredOrgNotificationLogs]`, `[org.go:EvalWhatsAppReminderWindows]` — WhatsApp group binding, reminder window evaluation, and deduplicated group notification helpers.
- `[mcp.go:RegisterMCP]` — Registers 6 MCP tools (`org_list`, `org_create`, `org_list_members`, `org_create_invite`, `org_redeem_invite`, `org_list_jabatan`) with MCP DTOs (`[mcp.go:MCPOrganization]`, `[mcp.go:MCPOrgMember]`, `[mcp.go:MCPOrgInvite]`, `[mcp.go:MCPOrgJabatan]`, `[mcp.go:MCPRedeemOrgInviteOutput]`, and tool input/output structs).
- Subdirectories:
  - `./domain/README.md` — Org DTOs and sentinel errors.
  - `./repo/README.md` — Ent persistence for organizations, members, invites, periods, and positions.
  - `./service/README.md` — Org business logic, Casbin role sync, invite redemption, and hierarchy validation.
  - `./handler/README.md` — Fiber v3 HTTP endpoints under `/orgs`.

## Invariants
- `[org.go:Register]` guards tenant-scoped `/orgs` routes with `requireTenantMiddleware` and read permission `org:orgs`.
- `[mcp.go:RegisterMCP]` requires an authenticated tenant principal (`requireMCPTenant`) for all tools except `org_redeem_invite` (which only requires an authenticated user), and defaults `org_list_jabatan` to the organization's current period when `periodeId` is omitted.

## Side Effects
- `[org.go:RegisterPermissions]` — Registers `org:admin` and `org:member` role descriptors and writes global Casbin permission policies to `authz.Enforcer`.

## Verification
- Run: `go test ./internal/org/...`
