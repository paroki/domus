# Event Domain

## Overview
Defines domain limits, attachment type constants, request/response DTOs for events, recurring series, media uploads, RSVPs, QR check-in, public guest registration, and sentinel errors for the `event` feature.

## Interface
- `[dto.go:MaxRecurrenceOccurrences]` (`52`), `[dto.go:MaxSeriesActiveRows]` (`260`), `[dto.go:MaxSeriesTotalRows]` (`1000`), `[dto.go:MaxEventAttachments]` (`10`), `[dto.go:MaxEventMediaBytes]` (`20 MiB`): Feature limits for recurrence expansion, series row caps, attachment count, and media upload size.
- `[dto.go:AttachmentTypeImage]`, `[dto.go:AttachmentTypePDF]`, `[dto.go:AttachmentTypeDocument]`: Allowed attachment type constants (`image`, `pdf`, `document`).
- `[dto.go:EventAttachment]`, `[dto.go:UploadEventMediaResponse]`, `[dto.go:EventRecurrenceInput]`, `[dto.go:EventPlaceSummary]`, `[dto.go:EventResponse]`: Event payload, attachment, recurrence, place summary, and API response DTOs (including `Scope`, `CanRsvp`, `CanScanCheckin`, `ShareToken`, `CheckinEnabled`, `RequireApproval`, `MaxCapacity`, `CommittedCount`, `CheckedInCount`, `VenueSecretVersion`).
- `[dto.go:EventSearchFilter]`, `[dto.go:SearchEventsRequest]`, `[dto.go:CreateEventRequest]`, `[dto.go:UpdateEventRequest]`, `[dto.go:ExtendEventSeriesRequest]`, `[dto.go:ExtendEventSeriesResponse]`: Event search, creation, mutation, and series extension DTOs (`EventResponse` includes `RecurrenceByWeekday` / `recurrence_by_weekday` and `RecurrenceWeekOfMonth` / `recurrence_week_of_month`).
- `[dto.go:EventRSVPResponse]`, `[dto.go:UpsertEventRSVPRequest]`, `[dto.go:EventRSVPSummaryResponse]`, `[dto.go:EventRSVPSearchFilter]`, `[dto.go:SearchEventRSVPsRequest]`: RSVP roster, summary, and mutation DTOs.
- `[dto.go:EventTicketResponse]`, `[dto.go:GuestSearchFilter]`, `[dto.go:GuestSearchRequest]`, `[dto.go:EventGuestResponse]`, `[dto.go:RejectGuestRequest]`, `[dto.go:WalkInCheckinRequest]`, `[dto.go:WalkInCheckinResponse]`, `[dto.go:ScanCheckinRequest]`, `[dto.go:ScanCheckinResponse]`, `[dto.go:CheckinSummaryResponse]`, `[dto.go:CheckinSearchRequest]`, `[dto.go:EventCheckinResponse]`, `[dto.go:VenueQRResponse]`: Ticket, guest moderation, walk-in, QR scan, check-in roster/summary, and venue QR DTOs.
- `[dto.go:PublicEventResponse]`, `[dto.go:PublicRegisterRequest]`, `[dto.go:PublicRegisterResponse]`, `[dto.go:PublicGuestStatusResponse]`, `[dto.go:PublicSelfCheckinRequest]`, `[dto.go:PublicSelfCheckinResponse]`: Unauthenticated/hybrid `/public/events/:shareToken` DTOs.
- `[errors.go:ErrEventNotFound]`, `[errors.go:ErrForbidden]`, `[errors.go:ErrInvalidTimeRange]`, `[errors.go:ErrRSVPClosed]`, `[errors.go:ErrStorageUnconfigured]`, `[errors.go:ErrNotRecurring]`, `[errors.go:ErrSeriesChanged]`, `[errors.go:ErrCrossesMidnight]`, `[errors.go:ErrCapacityFull]`, `[errors.go:ErrCheckinClosed]`, `[errors.go:ErrRegistrationClosed]`, `[errors.go:ErrRSVPNotGoing]`, `[errors.go:ErrAlreadyCheckedIn]`, `[errors.go:ErrGuestNotFound]`, `[errors.go:ErrGuestNotApproved]`, `[errors.go:ErrGuestRejected]`, `[errors.go:ErrGuestConflict]`, `[errors.go:ErrInvalidTicket]`, `[errors.go:ErrPublicGuestDisabled]`, `[errors.go:ErrVenueQRPrivate]`: Feature sentinel `errx` errors.
- `[errors.go:ValidationError]`: Constructs a single-field 422 `errx.ValidationError`.

## Invariants
- `[dto.go:EventRecurrenceInput]`: `Freq` is constrained to `daily|weekly|monthly`, `Interval` to `1..12`, `Count` to `2..52`, `ByWeekday` to `MO..SU`, and `WeekOfMonth` to `1..4` or `-1` (persisted as `recurrence_by_weekday` and `recurrence_week_of_month`).
- `[dto.go:ExtendEventSeriesRequest]`: `Count` is constrained to `1..52` (mutually exclusive with `Until`), with optional `ExpectedSeriesCount` precondition.
- `[dto.go:EventSearchFilter]`, `[dto.go:CreateEventRequest]`, `[dto.go:UpdateEventRequest]`: `Scope` is constrained to `organisasi|paroki|terbuka`, `Status` to `scheduled|cancelled`, and `ApplyTo` to `single|future`; `EventSearchFilter.EventIDs` and `EventSearchFilter.UserScope` are excluded from JSON (`json:"-"`).
- `[dto.go:UpsertEventRSVPRequest]`, `[dto.go:EventRSVPSearchFilter]`: RSVP `Status` is constrained to `going|maybe|not_going`.
- `[dto.go:SearchEventsRequest]`, `[dto.go:SearchEventRSVPsRequest]`: Pagination `Limit` is constrained to `1..100`.

## Side Effects
- None

## Verification
- Run: `go test ./internal/event/domain/...`
