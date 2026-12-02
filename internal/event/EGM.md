# Event Feature

## Overview
Feature root wiring parish-level and organization-owned event management, RSVP tracking, recurring series, S3 media attachments, `.ics` export, background reminder scheduling, Casbin RBAC policies, and timezone-aware MCP tools.

## Interface
- `[config.go:Config]`, `[config.go:GetConfig]`: Default feature configuration (`DefaultVisibility: "public"`, `RSVPGracePeriod: 30m`).
- `[event.go:MaxRecurrenceOccurrences]`, `[event.go:MaxEventAttachments]`, `[event.go:MaxEventMediaBytes]`, `[event.go:SettingS3Endpoint]`, `[event.go:SettingS3Region]`, `[event.go:SettingS3Bucket]`, `[event.go:SettingS3AccessKeyID]`, `[event.go:SettingS3SecretAccessKey]`, `[event.go:SettingS3PublicBaseURL]`: Re-exported limits and S3 storage setting keys.
- `[event.go:Event]`, `[event.go:EventAttachment]`, `[event.go:UploadEventMediaResponse]`, `[event.go:RSVP]`, `[event.go:RSVPSummary]`, `[event.go:SearchEventsRequest]`, `[event.go:EventSearchFilter]`, `[event.go:EventRecurrenceInput]`, `[event.go:CreateEventRequest]`, `[event.go:UpdateEventRequest]`, `[event.go:ErrEventNotFound]`, `[event.go:ErrForbidden]`, `[event.go:ErrInvalidTimeRange]`: Re-exported cross-feature DTOs and errors.
- `[event.go:PermEvents]`, `[event.go:PermRSVPs]`: Casbin resource permissions (`event:events`, `event:rsvps`).
- `[event.go:Option]`, `[event.go:WithRef]`, `[event.go:WithTenant]`, `[event.go:Feature]`, `[event.go:New]`: Feature constructor and functional options wiring `org`, `ref`, `tenant`, and `user` adapters.
- `[event.go:Feature.Register]`, `[event.go:Feature.RegisterPermissions]`, `[event.go:Feature.RegisterSettings]`, `[event.go:Feature.SetS3Client]`, `[event.go:Feature.SetLiturgiRecipientReader]`: Route mounting, Casbin policy seeding, S3 settings hot-reload, test injection, and liturgi Mass-recipient callback.
- `[event.go:Feature.SearchEvents]`, `[event.go:Feature.GetEvent]`, `[event.go:Feature.CreateEvent]`, `[event.go:Feature.UpdateEvent]`, `[event.go:Feature.DeleteEvent]`, `[event.go:Feature.RunReminderTick]`, `[event.go:Feature.StartReminderScheduler]`: Cross-feature Go APIs and reminder scheduler controls.
- `[mcp.go:Feature.RegisterMCP]`, `[mcp.go:MCPEvent]`, `[mcp.go:MCPEventRSVP]`, `[mcp.go:MCPEventRSVPSummary]`, `[mcp.go:EventListInput]`, `[mcp.go:EventListOutput]`, `[mcp.go:EventGetInput]`, `[mcp.go:MCPEventRecurrenceInput]`, `[mcp.go:EventCreateInput]`, `[mcp.go:EventUpdateInput]`, `[mcp.go:EventRSVPInput]`, `[mcp.go:EventListRSVPsInput]`, `[mcp.go:EventListRSVPsOutput]`: Registers `event_list`, `event_get`, `event_create`, `event_update`, `event_rsvp`, and `event_list_rsvps` MCP tools.
- Subdirectories:
  - `./domain/EGM.md` — Event/RSVP DTOs, limits, and sentinel errors.
  - `./handler/EGM.md` — Fiber v3 HTTP endpoints, cursor pagination, and `.ics` download handler.
  - `./repo/EGM.md` — Ent PostgreSQL persistence for events, series, RSVPs, and recipient lookups.
  - `./service/EGM.md` — Business logic, RBAC/visibility, recurrence expansion, S3 uploads, `.ics` builder, and reminder scheduler.

## Invariants
- `[event.go:requireTenantMiddleware]`, `[mcp.go:requireMCPTenant]`: Both HTTP routes and MCP tools require an authenticated user with an active parish tenant context.
- `[event.go:Feature.RegisterPermissions]`: Grants `event:events` read to `user:user`/`org:member`, `event:events` read/write to `tenant:paroki-admin`/`org:admin`, and `event:rsvps` read/write to all four roles in `authz.DomainGlobal`.
- `[mcp.go:parseMCPTimestampInLocation]`, `[mcp.go:toMCPEvent]`: Parses local wall-clock MCP timestamps (`YYYY-MM-DDTHH:MM:SS`, `YYYY-MM-DDTHH:MM`, `YYYY-MM-DD`) in the active parish timezone (converting to UTC for storage) and formats returned event timestamps in the parish timezone with explicit RFC3339 offset.
- `[mcp.go:Feature.mcpEventList]`: Sets `UserScope: true` so `event_list` returns only public parish-wide events (`OrgID == nil`) and events of organizations the caller belongs to.
- `[event.go:Feature.RegisterSettings]`: Clears S3 client when all S3 settings are empty; otherwise creates a path-style `s3x.Client` (`ForcePathStyle: true`).

## Side Effects
- `[event.go:Feature.Register]`: Mounts `/events` routes on the Fiber router.
- `[event.go:Feature.RegisterPermissions]`: Writes Casbin role policies into `*authz.Enforcer`.
- `[event.go:Feature.RegisterSettings]`: Registers S3 descriptors and hot-reload callback on `*setting.Store`.
- `[event.go:Feature.StartReminderScheduler]`: Spawns a background goroutine for periodic reminder ticks.
- `[mcp.go:Feature.RegisterMCP]`: Registers six tools on `*mcp.Server`.

## Verification
- Run: `go test ./internal/event/...`
