# api

## Overview

TanStack Query hooks, RSVP/media/check-in/public mutations, error mapping, and TypeScript DTOs for the parish events API.

## Interface

- `useCreateEvent`, `useUpdateEvent`, `useExtendEventSeries`, `useDeleteEvent`, `useUpsertEventRSVP`, `useDeleteEventRSVP`, `useClearEventRSVP`, `UploadEventMediaInput`, `useUploadEventMedia`, `useApproveGuest`, `useRejectGuest`, `useWalkInCheckin`, `useScanCheckin`, `useRotateVenueQR`, `usePublicRegister`, `usePublicSelfCheckin` [actions.ts:useCreateEvent] — Mutations for `/events/*` (CRUD, extend, RSVP, multipart media upload, guest moderation, walk-in, QR scan, venue QR rotation) and `/public/events/{shareToken}/*` (`register`, `self-checkin`).
- `EVENT_ERRORS`, `resolveEventError` [errors.ts:EVENT_ERRORS] — Feature error codes (`EVENT_NOT_FOUND`, `EVENT_FORBIDDEN`, `EVENT_INVALID_TIME_RANGE`, `EVENT_RSVP_CLOSED`, `EVENT_NOT_RECURRING`, `SERIES_CHANGED`, `RECURRENCE_LIMIT_EXCEEDED`, `CROSSES_MIDNIGHT`, `EVENT_STORAGE_UNCONFIGURED`, `PLACE_NOT_FOUND`, `PLACE_FORBIDDEN`, `TENANT_REQUIRED`, `EVENT_CAPACITY_FULL`, `EVENT_CHECKIN_CLOSED`, `EVENT_REGISTRATION_CLOSED`, `EVENT_RSVP_NOT_GOING`, `EVENT_ALREADY_CHECKED_IN`, `EVENT_GUEST_NOT_FOUND`, `EVENT_GUEST_NOT_APPROVED`, `EVENT_GUEST_REJECTED`, `EVENT_GUEST_CONFLICT`, `EVENT_INVALID_TICKET`, `EVENT_PUBLIC_GUEST_DISABLED`, `EVENT_VENUE_QR_PRIVATE`) and resolver (including `ApiError.details`).
- `eventKeys` [keys.ts:eventKeys] — TanStack Query key factory for events, RSVPs, check-ins, guests, tickets, venue QRs, public events, and lookup options.
- `eventsInfiniteOptions`, `useEvents`, `eventDetailOptions`, `useEvent`, `eventRSVPSummaryOptions`, `useEventRSVPSummary`, `eventRSVPsInfiniteOptions`, `useEventRSVPs`, `useEventOrgs`, `useActiveParoki`, `useEventSetlistOptions`, `useEventTypeLookups`, `useEventRoleLookups`, `useEventSongPartLookups`, `useParokiMembersForEvent`, `useOrgMembersForEvent`, `useEventTicket`, `useEventCheckinSummary`, `useEventGuests`, `useEventCheckins`, `useVenueQR`, `usePublicEvent`, `usePublicGuestStatus` [queries.ts:useEvents] — Query hooks covering `/events/*`, `/public/events/{shareToken}/*`, `/tenant/current`, `/orgs/search`, `/ref/lookups/search`, and member searches.
- `EventResponse`, `EventAttachment`, `UploadEventMediaResponse`, `SearchEventsRequest`, `EventSearchFilter`, `CreateEventRequest`, `EventRecurrenceInput`, `UpdateEventRequest`, `ExtendEventSeriesRequest`, `ExtendEventSeriesResponse`, `EventRSVPResponse`, `UpsertEventRSVPRequest`, `EventRSVPSummaryResponse`, `SearchEventRSVPsRequest`, `EventRSVPSearchFilter`, `OrganizationResponse`, `EventTicketResponse`, `CheckinSummaryResponse`, `EventGuestResponse`, `GuestSearchFilter`, `GuestSearchRequest`, `RejectGuestRequest`, `WalkInCheckinRequest`, `WalkInCheckinResponse`, `ScanCheckinRequest`, `ScanCheckinResponse`, `EventCheckinResponse`, `CheckinSearchRequest`, `VenueQRResponse`, `PublicEventResponse`, `PublicRegisterRequest`, `PublicRegisterResponse`, `PublicGuestStatusResponse`, `PublicSelfCheckinRequest`, `PublicSelfCheckinResponse` [types.ts:EventResponse] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/events/*`, `/public/events/*`, `/tenant/*`, `/orgs/*`, and `/ref/lookups/search` (including `FormData` multipart media uploads) and invalidates event/check-in/public query caches on mutation [actions.ts:useCreateEvent] [actions.ts:useUploadEventMedia] [queries.ts:useEvents].

## Verification

- Run: `npm run typecheck`
