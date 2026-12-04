import type { SearchEventRSVPsRequest, SearchEventsRequest } from "./types";

export const eventKeys = {
  all: ["event"] as const,
  events: (params?: Omit<SearchEventsRequest, "cursor">) =>
    [...eventKeys.all, "list", params ?? {}] as const,
  event: (eventId: string) => [...eventKeys.all, "detail", eventId] as const,
  rsvpSummary: (eventId: string) =>
    [...eventKeys.all, "rsvp-summary", eventId] as const,
  rsvps: (eventId: string, params?: Omit<SearchEventRSVPsRequest, "cursor">) =>
    [...eventKeys.all, "rsvps", eventId, params ?? {}] as const,
  orgs: () => [...eventKeys.all, "orgs"] as const,
  paroki: () => [...eventKeys.all, "paroki"] as const,
  daftarLaguList: () => [...eventKeys.all, "daftar-lagu-list"] as const,
  eventTypes: () => [...eventKeys.all, "event-types"] as const,
  eventRoles: () => [...eventKeys.all, "event-roles"] as const,
  eventSongParts: () => [...eventKeys.all, "event-song-parts"] as const,
  parokiMembers: (parokiId: string) =>
    [...eventKeys.all, "paroki-members", parokiId] as const,
  orgMembers: (orgId: string) =>
    [...eventKeys.all, "org-members", orgId] as const,
};
