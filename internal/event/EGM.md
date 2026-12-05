# Event Feature

## Overview
Feature root wiring parish-level and organization-owned event management (`scope: "organisasi" | "paroki" | "terbuka"`), RSVP tracking, QR check-in, public guest registration, recurring series, S3 media attachments, `.ics` export, background reminder scheduling, Casbin RBAC policies, and timezone-aware MCP tools.

## Interface
- `[config.go:Config]`, `[config.go:GetConfig]`: Default feature configuration (`DefaultScope: "paroki"`, `RSVPGracePeriod: 30m`).
- `[event.go:MaxRecurrenceOccurrences]`, `[event.go:MaxSeriesActiveRows]`, `[event.go:MaxSeriesTotalRows]`, `[event.go:MaxEventAttachments]`, `[event.go:MaxEventMediaBytes]`: Re-exported limits.
- `[event.go:Event]`, `[event.go:EventAttachment]`, `[event.go:UploadEventMediaResponse]`, `[event.go:RSVP]`, `[event.go:RSVPSummary]`, `[event.go:SearchEventsRequest]`, `[event.go:EventSearchFilter]`, `[event.go:EventRecurrenceInput]`, `[event.go:CreateEventRequest]`, `[event.go:UpdateEventRequest]`, `[event.go:ExtendEventSeriesRequest]`, `[event.go:ExtendEventSeriesResponse]`, `[event.go:ErrEventNotFound]`, `[event.go:ErrForbidden]`, `[event.go:ErrInvalidTimeRange]`, `[event.go:ErrNotRecurring]`, `[event.go:ErrSeriesChanged]`, `[event.go:ErrCrossesMidnight]`: Re-exported cross-feature DTOs and errors.
- `[event.go:PermEvents]`, `[event.go:PermRSVPs]`: Casbin resource permissions (`event:events`, `event:rsvps`).
- `[event.go:Option]`, `[event.go:WithRef]`, `[event.go:WithTenant]`, `[event.go:WithPublicURL]`, `[event.go:WithCrypt]`, `[event.go:WithGowa]`, `[event.go:WithMailer]`, `[event.go:Feature]`, `[event.go:New]`: Feature constructor and functional options wiring `org`, `ref`, `tenant`, `user`, `crypt`, `gowa`, and `mailx` adapters.
- `[event.go:Feature.Register]`, `[event.go:Feature.RegisterPermissions]`, `[event.go:Feature.Shutdown]`, `[event.go:Feature.SetS3Client]`, `[event.go:Feature.SetLiturgiRecipientReader]`, `[event.go:Feature.SetSetlistReader]`, `[event.go:Feature.SetMusicLeaderChecker]`, `[event.go:Feature.SetPlaceReader]`: Route mounting, Casbin policy seeding, graceful async-notification drain, S3/liturgi/cantus/place callbacks.
- `[event.go:Feature.SearchEvents]`, `[event.go:Feature.GetEvent]`, `[event.go:Feature.CreateEvent]`, `[event.go:Feature.ExtendEventSeries]`, `[event.go:Feature.UpdateEvent]`, `[event.go:Feature.DeleteEvent]`, `[event.go:Feature.UpsertRSVP]`, `[event.go:Feature.IsSetlistInUse]`, `[event.go:Feature.HasPublicEventUsingPlace]`, `[event.go:Feature.IsOrgInUse]`, `[event.go:Feature.RunReminderTick]`, `[event.go:Feature.StartReminderScheduler]`: Cross-feature Go APIs and reminder scheduler controls.
- `[mcp.go:Feature.RegisterMCP]`, `[mcp.go:MCPEvent]`, `[mcp.go:MCPEventRSVP]`, `[mcp.go:MCPEventRSVPSummary]`, `[mcp.go:EventListInput]`, `[mcp.go:EventListOutput]`, `[mcp.go:EventGetInput]`, `[mcp.go:MCPEventRecurrenceInput]`, `[mcp.go:EventCreateInput]`, `[mcp.go:EventUpdateInput]`, `[mcp.go:EventExtendInput]`, `[mcp.go:EventExtendOutput]`, `[mcp.go:EventRSVPInput]`, `[mcp.go:EventListRSVPsInput]`, `[mcp.go:EventListRSVPsOutput]`: Registers `event_list`, `event_get`, `event_create`, `event_update`, `event_extend`, `event_rsvp`, and `event_list_rsvps` MCP tools (`event_create` accepts `byWeekday`/`weekOfMonth`, `event_extend` appends occurrences to an existing series).
- Subdirectories:
  - `./domain/EGM.md` — Event/RSVP/check-in/guest/public DTOs, limits, and sentinel errors.
  - `./handler/EGM.md` — Fiber v3 HTTP endpoints (`/events/*` and `/public/events/:shareToken/*`), cursor pagination, CSV export, and `.ics` download handler.
  - `./repo/EGM.md` — Ent PostgreSQL persistence for events, series, RSVPs, guests, check-ins, and recipient lookups.
  - `./service/EGM.md` — Business logic, RBAC/`scope`, QR check-in & public guest registration, recurrence expansion, S3 uploads, `.ics` builder, and reminder scheduler.

## Invariants
- `[event.go:requireTenantMiddleware]`, `[mcp.go:requireMCPTenant]`: Both HTTP routes and MCP tools require an authenticated user with an active parish tenant context.
- `[event.go:Feature.RegisterPermissions]`: Grants `event:events` read to `user:user`/`org:member`, `event:events` read/write to `tenant:paroki-admin`/`org:admin`, and `event:rsvps` read/write to all four roles in `authz.DomainGlobal`.
- `[mcp.go:parseMCPTimestampInLocation]`, `[mcp.go:toMCPEvent]`: Parses local wall-clock MCP timestamps (`YYYY-MM-DDTHH:MM:SS`, `YYYY-MM-DDTHH:MM`, `YYYY-MM-DD`) in the active parish timezone (converting to UTC for storage) and formats returned event timestamps in the parish timezone with explicit RFC3339 offset.
- `[mcp.go:Feature.mcpEventList]`: Sets `UserScope: true` so `event_list` returns only `paroki`/`terbuka` events and `organisasi` events of organizations the caller belongs to.

## Side Effects
- `[event.go:Feature.Register]`: Mounts `/events` and `/public/events/:shareToken` routes on the Fiber router.
- `[event.go:Feature.RegisterPermissions]`: Writes Casbin role policies into `*authz.Enforcer`.
- `[event.go:Feature.StartReminderScheduler]`: Spawns a background goroutine for periodic reminder ticks.
- `[mcp.go:Feature.RegisterMCP]`: Registers seven tools on `*mcp.Server`.

## Verification
- Run: `go test ./internal/event/...`
