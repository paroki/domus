import type {
  CheckinSearchRequest,
  GuestSearchRequest,
  SearchEventRSVPsRequest,
  SearchEventsRequest,
} from "./types";

export const eventKeys = {
  all: ["event"] as const,
  events: (params?: Omit<SearchEventsRequest, "cursor">) =>
    [...eventKeys.all, "list", params ?? {}] as const,
  event: (eventId: string) => [...eventKeys.all, "detail", eventId] as const,
  rsvpSummary: (eventId: string) =>
    [...eventKeys.all, "rsvp-summary", eventId] as const,
  rsvps: (eventId: string, params?: Omit<SearchEventRSVPsRequest, "cursor">) =>
    [...eventKeys.all, "rsvps", eventId, params ?? {}] as const,
  ticket: (eventId: string) => [...eventKeys.all, "ticket", eventId] as const,
  guests: (eventId: string, params?: Omit<GuestSearchRequest, "cursor">) =>
    [...eventKeys.all, "guests", eventId, params ?? {}] as const,
  checkinSummary: (eventId: string) =>
    [...eventKeys.all, "checkin-summary", eventId] as const,
  checkins: (eventId: string, params?: Omit<CheckinSearchRequest, "cursor">) =>
    [...eventKeys.all, "checkins", eventId, params ?? {}] as const,
  venueQR: (eventId: string) =>
    [...eventKeys.all, "venue-qr", eventId] as const,
  publicEvent: (shareToken: string) =>
    [...eventKeys.all, "public-event", shareToken] as const,
  publicGuestStatus: (shareToken: string, statusToken: string) =>
    [...eventKeys.all, "public-guest-status", shareToken, statusToken] as const,
  orgs: () => [...eventKeys.all, "orgs"] as const,
  paroki: () => [...eventKeys.all, "paroki"] as const,
  setlistOptions: () => [...eventKeys.all, "setlist-options"] as const,
  eventTypes: () => [...eventKeys.all, "event-types"] as const,
  eventRoles: () => [...eventKeys.all, "event-roles"] as const,
  eventSongParts: () => [...eventKeys.all, "event-song-parts"] as const,
  parokiMembers: (parokiId: string) =>
    [...eventKeys.all, "paroki-members", parokiId] as const,
  orgMembers: (orgId: string) =>
    [...eventKeys.all, "org-members", orgId] as const,
};
