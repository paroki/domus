import type { components } from "~/shared/api/schema";

export type EventResponse = components["schemas"]["domain.EventResponse"];
export type EventAttachment = components["schemas"]["domain.EventAttachment"];
export type UploadEventMediaResponse =
  components["schemas"]["domain.UploadEventMediaResponse"];
export type SearchEventsRequest =
  components["schemas"]["domain.SearchEventsRequest"];
export type EventSearchFilter =
  components["schemas"]["domain.EventSearchFilter"];
export type CreateEventRequest =
  components["schemas"]["domain.CreateEventRequest"];
export type EventRecurrenceInput =
  components["schemas"]["domain.EventRecurrenceInput"];
export type UpdateEventRequest =
  components["schemas"]["domain.UpdateEventRequest"];
export type ExtendEventSeriesRequest =
  components["schemas"]["domain.ExtendEventSeriesRequest"];
export type ExtendEventSeriesResponse =
  components["schemas"]["domain.ExtendEventSeriesResponse"];

export type EventRSVPResponse =
  components["schemas"]["domain.EventRSVPResponse"];
export type UpsertEventRSVPRequest =
  components["schemas"]["domain.UpsertEventRSVPRequest"];
export type EventRSVPSummaryResponse =
  components["schemas"]["domain.EventRSVPSummaryResponse"];
export type SearchEventRSVPsRequest =
  components["schemas"]["domain.SearchEventRSVPsRequest"];
export type EventRSVPSearchFilter =
  components["schemas"]["domain.EventRSVPSearchFilter"];

export type OrganizationResponse =
  components["schemas"]["domain.OrganizationResponse"];

export type EventTicketResponse =
  components["schemas"]["domain.EventTicketResponse"];
export type CheckinSummaryResponse =
  components["schemas"]["domain.CheckinSummaryResponse"];
export type EventGuestResponse =
  components["schemas"]["domain.EventGuestResponse"];
export type GuestSearchFilter =
  components["schemas"]["domain.GuestSearchFilter"];
export type GuestSearchRequest =
  components["schemas"]["domain.GuestSearchRequest"];
export type RejectGuestRequest =
  components["schemas"]["domain.RejectGuestRequest"];
export type WalkInCheckinRequest =
  components["schemas"]["domain.WalkInCheckinRequest"];
export type WalkInCheckinResponse =
  components["schemas"]["domain.WalkInCheckinResponse"];
export type ScanCheckinRequest =
  components["schemas"]["domain.ScanCheckinRequest"];
export type ScanCheckinResponse =
  components["schemas"]["domain.ScanCheckinResponse"];
export type EventCheckinResponse =
  components["schemas"]["domain.EventCheckinResponse"];
export type CheckinSearchRequest =
  components["schemas"]["domain.CheckinSearchRequest"];
export type VenueQRResponse = components["schemas"]["domain.VenueQRResponse"];
export type PublicEventResponse =
  components["schemas"]["domain.PublicEventResponse"];
export type PublicRegisterRequest =
  components["schemas"]["domain.PublicRegisterRequest"];
export type PublicRegisterResponse =
  components["schemas"]["domain.PublicRegisterResponse"];
export type PublicGuestStatusResponse =
  components["schemas"]["domain.PublicGuestStatusResponse"];
export type PublicSelfCheckinRequest =
  components["schemas"]["domain.PublicSelfCheckinRequest"];
export type PublicSelfCheckinResponse =
  components["schemas"]["domain.PublicSelfCheckinResponse"];
