# api

## Overview

TanStack Query hooks, RSVP/media mutations, error mapping, and TypeScript DTOs for the parish events API.

## Interface

- `useCreateEvent`, `useUpdateEvent`, `useExtendEventSeries`, `useDeleteEvent`, `useUpsertEventRSVP`, `useDeleteEventRSVP`, `UploadEventMediaInput`, `useUploadEventMedia` [actions.ts:useCreateEvent] — Mutations for `POST /events`, `PATCH /events/{id}`, `POST /events/{id}/extend`, `DELETE /events/{id}`, `POST /events/{id}/rsvp`, `DELETE /events/{id}/rsvp`, and multipart `POST /events/media/upload`.
- `EVENT_ERRORS`, `resolveEventError` [errors.ts:EVENT_ERRORS] — Feature error codes (`EVENT_NOT_FOUND`, `EVENT_FORBIDDEN`, `EVENT_INVALID_TIME_RANGE`, `EVENT_RSVP_CLOSED`, `EVENT_NOT_RECURRING`, `SERIES_CHANGED`, `RECURRENCE_LIMIT_EXCEEDED`, `EVENT_STORAGE_UNCONFIGURED`, `PLACE_NOT_FOUND`, `PLACE_FORBIDDEN`, `TENANT_REQUIRED`) and resolver (including `ApiError.details`).
- `eventKeys` [keys.ts:eventKeys] — TanStack Query key factory for events, RSVPs, summaries, and lookup options.
- `eventsInfiniteOptions`, `useEvents`, `eventDetailOptions`, `useEvent`, `eventRSVPSummaryOptions`, `useEventRSVPSummary`, `eventRSVPsInfiniteOptions`, `useEventRSVPs`, `useEventOrgs`, `useActiveParoki`, `useEventTypeLookups`, `useEventRoleLookups`, `useEventSongPartLookups`, `useParokiMembersForEvent`, `useOrgMembersForEvent` [queries.ts:useEvents] — Query hooks covering `/events/*`, `/tenant/current`, `/orgs/search`, `/ref/lookups/search`, and member searches.
- `EventResponse`, `EventAttachment`, `UploadEventMediaResponse`, `SearchEventsRequest`, `EventSearchFilter`, `CreateEventRequest`, `EventRecurrenceInput`, `UpdateEventRequest`, `ExtendEventSeriesRequest`, `ExtendEventSeriesResponse`, `EventRSVPResponse`, `UpsertEventRSVPRequest`, `EventRSVPSummaryResponse`, `SearchEventRSVPsRequest`, `EventRSVPSearchFilter`, `OrganizationResponse` [types.ts:EventResponse] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/events/*`, `/tenant/*`, `/orgs/*`, and `/ref/lookups/search` (including `FormData` multipart media uploads) and invalidates event query caches on mutation [actions.ts:useCreateEvent] [actions.ts:useUploadEventMedia] [queries.ts:useEvents].

## Verification

- Run: `npm run typecheck`
