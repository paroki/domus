# Event Repository

## Overview
Provides Ent-based PostgreSQL persistence for events, recurring series bulk creation/updates/soft-deletes, RSVPs, public guest registrations, attendance check-ins, capacity locking, and notification recipient resolution.

## Interface
- `[repo.go:Repository]`, `[repo.go:New]`, `[repo.go:Repository.WithTx]`: Ent repository struct, constructor, and transaction wrapper with rollback error wrapping.
- `[event.go:CreateEventInput]` (includes `RecurrenceByWeekday`, `RecurrenceWeekOfMonth`), `[event.go:SearchEventsInput]`, `[event.go:UpdateEventInput]`, `[event.go:SeriesAnchorAndWatermark]`: Repository input/query structs for event creation, search, partial update, and series anchor/watermark lookups.
- `[event.go:Repository.ListScheduledEventsBetween]`: Lists non-deleted scheduled events with `start_at` in `[from, to]`, ordered by `start_at ASC`.
- `[event.go:Repository.ListActiveOrgMemberUserIDs]`, `[event.go:Repository.ListActiveLiturgiPetugasRecipients]`: Resolves active org member user IDs and distinct non-declined `liturgi_petugas` user IDs (expanding org assignments).
- `[event.go:Repository.SearchEvents]`, `[event.go:Repository.FindEventInParoki]`, `[event.go:Repository.ListFutureSeriesEvents]`, `[event.go:Repository.GetSeriesAnchorAndWatermark]`, `[event.go:Repository.GetLatestActiveInSeries]`: Tenant-scoped event and series anchor/watermark queries.
- `[event.go:Repository.AcquireSeriesLock]`: Acquires a transaction-scoped PostgreSQL advisory lock (`pg_advisory_xact_lock`) keyed by `series_id`.
- `[event.go:Repository.CreateEvent]`, `[event.go:Repository.CreateEventsBulk]`, `[event.go:Repository.ExtendSeriesTx]`, `[event.go:Repository.UpdateEvent]`, `[event.go:Repository.SoftDeleteEvent]`, `[event.go:Repository.SoftDeleteFutureSeriesEvents]`: Event mutation, transactional series extension, and soft-delete methods.
- `[event.go:Repository.HasPublicEventUsingPlace]`, `[event.go:Repository.CountCommitted]`: Checks whether non-`organisasi` events reference a place, and counts committed attendees (`going` RSVPs + approved guests).
- `[checkin.go:Repository.AcquireCapacityLock]`, `[checkin.go:CreateEventGuestInput]`, `[checkin.go:Repository.CreateGuest]`, `[checkin.go:Repository.GetGuestInEvent]`, `[checkin.go:Repository.GetGuestByIDInEvent]`, `[checkin.go:Repository.FindGuestByPhoneOrEmail]`, `[checkin.go:Repository.FindGuestByTicketCode]`, `[checkin.go:Repository.ApproveGuest]`, `[checkin.go:Repository.RejectGuest]`, `[checkin.go:Repository.UpdateGuestLastNotifiedAt]`, `[checkin.go:Repository.RotateVenueSecretVersion]`: Capacity advisory locking, guest CRUD/moderation, and venue secret rotation.
- `[checkin.go:Repository.HasUserCheckin]`, `[checkin.go:Repository.GetUserCheckin]`, `[checkin.go:Repository.HasGuestCheckin]`, `[checkin.go:Repository.GetGuestCheckin]`, `[checkin.go:Repository.GetGuestCheckinsMap]`, `[checkin.go:Repository.CheckinUser]`, `[checkin.go:Repository.CheckinGuest]`, `[checkin.go:Repository.GetCheckinSummary]`, `[checkin.go:Repository.SearchGuests]`, `[checkin.go:CheckinRow]`, `[checkin.go:Repository.SearchCheckins]`, `[checkin.go:Repository.ListCheckinsBatch]`: Check-in recording, summary aggregation, guest/check-in cursor search, and CSV batch listing.
- `[rsvp.go:RSVPSummaryCounts]`, `[rsvp.go:Repository.UpsertRSVP]`, `[rsvp.go:Repository.DeleteRSVP]`, `[rsvp.go:Repository.FindUserRSVP]`, `[rsvp.go:Repository.FindUserRSVPsForEvents]`: RSVP CRUD and lookup methods.
- `[rsvp.go:Repository.IsParokiTenantMember]`, `[rsvp.go:Repository.IsParokiAdmin]`, `[rsvp.go:Repository.CountActiveParokiTenantMembers]`: Active parish tenant membership/admin queries.
- `[rsvp.go:Repository.ListAttendeeUserIDsForEvent]`, `[rsvp.go:Repository.GetRSVPSummary]`, `[rsvp.go:Repository.GetRSVPSummariesForEvents]`, `[rsvp.go:Repository.SearchRSVPs]`, `[rsvp.go:Repository.LoadUsers]`, `[rsvp.go:Repository.LoadUsersAndOrgMembers]`: RSVP reporting, roster search, and user/org-member hydration.

## Invariants
- `[event.go:Repository.SearchEvents]`: Always scopes by `ParokiIDEQ` and `DeletedAtIsNil`; enforces `scope` visibility (`MyOrgsOnly` restricts to `MemberOrgIDs`, `UserScope` restricts to `ScopeIn("paroki", "terbuka") OR OrgIDIn(MemberOrgIDs)`, otherwise `ScopeIn("paroki", "terbuka") OR OrgIDIn(MemberOrgIDs)`); orders by `(start_at ASC, id ASC)` to match keyset cursor predicates.
- `[event.go:Repository.buildEventCreate]`, `[event.go:Repository.UpdateEvent]`, `[event.go:Repository.SoftDeleteEvent]`: Normalizes all stored timestamps (`StartAt`, `EndAt`, `RsvpDeadline`, `RecurrenceUntil`, `DeletedAt`) to UTC.
- `[event.go:Repository.CreateEventsBulk]`: Inserts all recurring occurrences atomically inside `WithTx`.
- `[event.go:Repository.ExtendSeriesTx]`, `[event.go:Repository.SoftDeleteEvent]`, `[event.go:Repository.SoftDeleteFutureSeriesEvents]`: Acquire `AcquireSeriesLock` (`pg_advisory_xact_lock`) inside the caller's transaction before mutating series rows and recomputing `series_count` across active rows (without rewriting `recurrence_until` on historical rows).
- `[checkin.go:Repository.AcquireCapacityLock]`: Acquires a transaction-scoped `pg_advisory_xact_lock` keyed by `eventID` before checking `max_capacity` and inserting `going` RSVPs, approved guests, or walk-in check-ins.
- `[rsvp.go:Repository.SearchRSVPs]`: Orders by `(created_at DESC, id DESC)` matching keyset cursor predicates and hydrates matching `ent.User` and `ent.OrgMember` maps.
- `[rsvp.go:Repository.DeleteRSVP]`: Hard-deletes `EventRSVP` rows idempotently by `(event_id, user_id)`.

## Side Effects
- `[repo.go:Repository.WithTx]`: Opens, commits, or rolls back PostgreSQL transactions via `ent.Client.Tx`.
- `[event.go:Repository.CreateEvent]`, `[event.go:Repository.CreateEventsBulk]`, `[event.go:Repository.ExtendSeriesTx]`, `[event.go:Repository.UpdateEvent]`, `[event.go:Repository.SoftDeleteEvent]`, `[event.go:Repository.SoftDeleteFutureSeriesEvents]`: Mutates rows in the `events` table (with `AcquireSeriesLock` acquiring `pg_advisory_xact_lock`).
- `[rsvp.go:Repository.UpsertRSVP]`, `[rsvp.go:Repository.DeleteRSVP]`: Inserts, updates, or hard-deletes rows in the `event_rsvps` table.
- `[checkin.go:Repository.CreateGuest]`, `[checkin.go:Repository.ApproveGuest]`, `[checkin.go:Repository.RejectGuest]`, `[checkin.go:Repository.CheckinUser]`, `[checkin.go:Repository.CheckinGuest]`, `[checkin.go:Repository.RotateVenueSecretVersion]`: Mutates rows in `event_guests`, `event_checkins`, and `events`.

## Verification
- Run: `go test ./internal/event/repo/...`
