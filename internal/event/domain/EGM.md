# Event Domain

## Overview
Defines domain limits, attachment type constants, request/response DTOs for events, recurring series, media uploads, and RSVPs, plus sentinel errors for the `event` feature.

## Interface
- `[dto.go:MaxRecurrenceOccurrences]` (`52`), `[dto.go:MaxEventAttachments]` (`10`), `[dto.go:MaxEventMediaBytes]` (`20 MiB`): Feature limits for recurrence expansion, attachment count, and media upload size.
- `[dto.go:AttachmentTypeImage]`, `[dto.go:AttachmentTypePDF]`, `[dto.go:AttachmentTypeDocument]`: Allowed attachment type constants (`image`, `pdf`, `document`).
- `[dto.go:EventAttachment]`, `[dto.go:UploadEventMediaResponse]`, `[dto.go:EventRecurrenceInput]`, `[dto.go:EventResponse]`: Event payload, attachment, recurrence, and API response DTOs.
- `[dto.go:EventSearchFilter]`, `[dto.go:SearchEventsRequest]`, `[dto.go:CreateEventRequest]`, `[dto.go:UpdateEventRequest]`: Event search and mutation request DTOs.
- `[dto.go:EventRSVPResponse]`, `[dto.go:UpsertEventRSVPRequest]`, `[dto.go:EventRSVPSummaryResponse]`, `[dto.go:EventRSVPSearchFilter]`, `[dto.go:SearchEventRSVPsRequest]`: RSVP roster, summary, and mutation DTOs.
- `[errors.go:ErrEventNotFound]`, `[errors.go:ErrForbidden]`, `[errors.go:ErrInvalidTimeRange]`, `[errors.go:ErrRSVPClosed]`, `[errors.go:ErrStorageUnconfigured]`: Feature sentinel `errx` errors.
- `[errors.go:ValidationError]`: Constructs a single-field 422 `errx.ValidationError`.

## Invariants
- `[dto.go:EventRecurrenceInput]`: `Freq` is constrained to `daily|weekly|monthly`, `Interval` to `1..12`, and `Count` to `2..52`.
- `[dto.go:EventSearchFilter]`, `[dto.go:CreateEventRequest]`, `[dto.go:UpdateEventRequest]`: `Visibility` is constrained to `public|private`, `Status` to `scheduled|cancelled`, and `Scope` to `single|future`; `EventSearchFilter.EventIDs` and `EventSearchFilter.UserScope` are excluded from JSON (`json:"-"`).
- `[dto.go:UpsertEventRSVPRequest]`, `[dto.go:EventRSVPSearchFilter]`: RSVP `Status` is constrained to `going|maybe|not_going`.
- `[dto.go:SearchEventsRequest]`, `[dto.go:SearchEventRSVPsRequest]`: Pagination `Limit` is constrained to `1..100`.

## Side Effects
- None

## Verification
- Run: `go test ./internal/event/domain/...`
