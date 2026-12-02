# Event Repository

## Overview
Provides Ent-based PostgreSQL persistence for events, recurring series bulk creation/updates/soft-deletes, RSVPs, attendance summaries, and notification recipient resolution.

## Interface
- `[repo.go:Repository]`, `[repo.go:New]`, `[repo.go:Repository.WithTx]`: Ent repository struct, constructor, and transaction wrapper with rollback error wrapping.
- `[event.go:CreateEventInput]`, `[event.go:SearchEventsInput]`, `[event.go:UpdateEventInput]`: Repository input structs for event creation, search, and partial update.
- `[event.go:Repository.ListScheduledEventsBetween]`: Lists non-deleted scheduled events with `start_at` in `[from, to]`, ordered by `start_at ASC`.
- `[event.go:Repository.ListActiveOrgMemberUserIDs]`, `[event.go:Repository.ListActiveLiturgiPetugasRecipients]`: Resolves active org member user IDs and distinct non-declined `liturgi_petugas` user IDs (expanding org assignments).
- `[event.go:Repository.SearchEvents]`, `[event.go:Repository.FindEventInParoki]`, `[event.go:Repository.ListFutureSeriesEvents]`: Tenant-scoped event queries.
- `[event.go:Repository.CreateEvent]`, `[event.go:Repository.CreateEventsBulk]`, `[event.go:Repository.UpdateEvent]`, `[event.go:Repository.SoftDeleteEvent]`, `[event.go:Repository.SoftDeleteFutureSeriesEvents]`: Event mutation and soft-delete methods.
- `[rsvp.go:RSVPSummaryCounts]`, `[rsvp.go:Repository.UpsertRSVP]`, `[rsvp.go:Repository.DeleteRSVP]`, `[rsvp.go:Repository.FindUserRSVP]`, `[rsvp.go:Repository.FindUserRSVPsForEvents]`: RSVP CRUD and lookup methods.
- `[rsvp.go:Repository.IsParokiTenantMember]`, `[rsvp.go:Repository.IsParokiAdmin]`, `[rsvp.go:Repository.CountActiveParokiTenantMembers]`: Active parish tenant membership/admin queries.
- `[rsvp.go:Repository.ListAttendeeUserIDsForEvent]`, `[rsvp.go:Repository.GetRSVPSummary]`, `[rsvp.go:Repository.GetRSVPSummariesForEvents]`, `[rsvp.go:Repository.SearchRSVPs]`, `[rsvp.go:Repository.LoadUsers]`, `[rsvp.go:Repository.LoadUsersAndOrgMembers]`: RSVP reporting, roster search, and user/org-member hydration.

## Invariants
- `[event.go:Repository.SearchEvents]`: Always scopes by `ParokiIDEQ` and `DeletedAtIsNil`; enforces visibility (`MyOrgsOnly` restricts to `MemberOrgIDs`, `UserScope` restricts to `(OrgIDIsNil() AND VisibilityPublic) OR OrgIDIn(MemberOrgIDs)`, otherwise `VisibilityPublic` OR `OrgIDIn(MemberOrgIDs)`); orders by `(start_at ASC, id ASC)` to match keyset cursor predicates.
- `[event.go:Repository.buildEventCreate]`, `[event.go:Repository.UpdateEvent]`, `[event.go:Repository.SoftDeleteEvent]`: Normalizes all stored timestamps (`StartAt`, `EndAt`, `RsvpDeadline`, `RecurrenceUntil`, `DeletedAt`) to UTC.
- `[event.go:Repository.CreateEventsBulk]`: Inserts all recurring occurrences atomically inside `WithTx`.
- `[rsvp.go:Repository.SearchRSVPs]`: Orders by `(created_at DESC, id DESC)` matching keyset cursor predicates and hydrates matching `ent.User` and `ent.OrgMember` maps.
- `[rsvp.go:Repository.DeleteRSVP]`: Hard-deletes `EventRSVP` rows idempotently by `(event_id, user_id)`.

## Side Effects
- `[repo.go:Repository.WithTx]`: Opens, commits, or rolls back PostgreSQL transactions via `ent.Client.Tx`.
- `[event.go:Repository.CreateEvent]`, `[event.go:Repository.CreateEventsBulk]`, `[event.go:Repository.UpdateEvent]`, `[event.go:Repository.SoftDeleteEvent]`, `[event.go:Repository.SoftDeleteFutureSeriesEvents]`: Mutates rows in the `events` table.
- `[rsvp.go:Repository.UpsertRSVP]`, `[rsvp.go:Repository.DeleteRSVP]`: Inserts, updates, or hard-deletes rows in the `event_rsvps` table.

## Verification
- Run: `go test ./internal/event/repo/...`
