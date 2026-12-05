import {
  infiniteQueryOptions,
  queryOptions,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { api, unwrap, unwrapMeta } from "~/shared/api/client";
import { eventKeys } from "./keys";
import type {
  CheckinSearchRequest,
  GuestSearchRequest,
  SearchEventRSVPsRequest,
  SearchEventsRequest,
} from "./types";

export function eventsInfiniteOptions(
  params: Omit<SearchEventsRequest, "cursor"> = {},
  enabled = true,
) {
  return infiniteQueryOptions({
    queryKey: eventKeys.events(params),
    initialPageParam: undefined as string | undefined,
    enabled,
    networkMode: "offlineFirst",
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/events/search", {
          body: { ...params, cursor: pageParam, limit: params.limit ?? 20 },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useEvents(
  params: Omit<SearchEventsRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(eventsInfiniteOptions(params, enabled));
}

export function eventDetailOptions(eventId: string, enabled = true) {
  return queryOptions({
    queryKey: eventKeys.event(eventId),
    enabled: Boolean(eventId) && enabled,
    networkMode: "offlineFirst",
    queryFn: () =>
      unwrap(api.GET("/events/{id}", { params: { path: { id: eventId } } })),
  });
}

export function useEvent(eventId: string, enabled = true) {
  return useQuery(eventDetailOptions(eventId, enabled));
}

export function eventRSVPSummaryOptions(eventId: string, enabled = true) {
  return queryOptions({
    queryKey: eventKeys.rsvpSummary(eventId),
    enabled: Boolean(eventId) && enabled,
    networkMode: "offlineFirst",
    queryFn: () =>
      unwrap(
        api.GET("/events/{id}/rsvps/summary", {
          params: { path: { id: eventId } },
        }),
      ),
  });
}

export function useEventRSVPSummary(eventId: string, enabled = true) {
  return useQuery(eventRSVPSummaryOptions(eventId, enabled));
}

export function eventRSVPsInfiniteOptions(
  eventId: string,
  params: Omit<SearchEventRSVPsRequest, "cursor"> = {},
  enabled = true,
) {
  return infiniteQueryOptions({
    queryKey: eventKeys.rsvps(eventId, params),
    initialPageParam: undefined as string | undefined,
    enabled: Boolean(eventId) && enabled,
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/events/{id}/rsvps/search", {
          params: { path: { id: eventId } },
          body: { ...params, cursor: pageParam, limit: params.limit ?? 30 },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useEventRSVPs(
  eventId: string,
  params: Omit<SearchEventRSVPsRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(eventRSVPsInfiniteOptions(eventId, params, enabled));
}

export function useEventOrgs(enabled = true) {
  return useQuery({
    queryKey: eventKeys.orgs(),
    enabled,
    queryFn: () => unwrap(api.POST("/orgs/search", { body: { limit: 100 } })),
  });
}

export function useActiveParoki(enabled = true) {
  return useQuery({
    queryKey: eventKeys.paroki(),
    enabled,
    queryFn: () => unwrap(api.GET("/tenant/current")),
  });
}

export function useEventSetlistOptions(enabled = true) {
  return useQuery({
    queryKey: eventKeys.setlistOptions(),
    enabled,
    queryFn: () =>
      unwrap(api.POST("/cantus/setlists/search", { body: { limit: 100 } })),
  });
}

export function useEventTypeLookups(enabled = true) {
  return useQuery({
    queryKey: eventKeys.eventTypes(),
    enabled,
    queryFn: () =>
      unwrap(
        api.POST("/ref/lookups/search", {
          body: {
            filter: { category: "event_type", active: true },
            limit: 100,
          },
        }),
      ),
  });
}

export function useEventRoleLookups(enabled = true) {
  return useQuery({
    queryKey: eventKeys.eventRoles(),
    enabled,
    queryFn: () =>
      unwrap(
        api.POST("/ref/lookups/search", {
          body: {
            filter: { category: "event_role", active: true },
            limit: 100,
          },
        }),
      ),
  });
}

export function useEventSongPartLookups(enabled = true) {
  return useQuery({
    queryKey: eventKeys.eventSongParts(),
    enabled,
    queryFn: () =>
      unwrap(
        api.POST("/ref/lookups/search", {
          body: {
            filter: { category: "event_song_part", active: true },
            limit: 100,
          },
        }),
      ),
  });
}

export function useParokiMembersForEvent(parokiId: string, enabled = true) {
  return useQuery({
    queryKey: eventKeys.parokiMembers(parokiId),
    enabled: Boolean(parokiId) && enabled,
    queryFn: async () => {
      const t = await unwrap(api.GET("/tenant/current"));
      if (!t?.id) return [];
      return unwrap(
        api.POST("/tenant/tenants/{id}/members/search", {
          params: { path: { id: t.id } },
          body: { limit: 100 },
        }),
      );
    },
  });
}

export function useOrgMembersForEvent(orgId: string, enabled = true) {
  return useQuery({
    queryKey: eventKeys.orgMembers(orgId),
    enabled: Boolean(orgId) && enabled,
    queryFn: () =>
      unwrap(
        api.POST("/orgs/{id}/members/search", {
          params: { path: { id: orgId } },
          body: { filter: { status: "active" }, limit: 100 },
        }),
      ),
  });
}

export function useEventTicket(eventId: string, enabled = true) {
  return useQuery({
    queryKey: eventKeys.ticket(eventId),
    enabled: Boolean(eventId) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/events/{id}/ticket", {
          params: { path: { id: eventId } },
        }),
      ),
  });
}

export function useEventCheckinSummary(eventId: string, enabled = true) {
  return useQuery({
    queryKey: eventKeys.checkinSummary(eventId),
    enabled: Boolean(eventId) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/events/{id}/checkins/summary", {
          params: { path: { id: eventId } },
        }),
      ),
  });
}

export function useEventGuests(
  eventId: string,
  params: Omit<GuestSearchRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery({
    queryKey: eventKeys.guests(eventId, params),
    initialPageParam: undefined as string | undefined,
    enabled: Boolean(eventId) && enabled,
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/events/{id}/guests/search", {
          params: { path: { id: eventId } },
          body: { ...params, cursor: pageParam, limit: params.limit ?? 30 },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useEventCheckins(
  eventId: string,
  params: Omit<CheckinSearchRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery({
    queryKey: eventKeys.checkins(eventId, params),
    initialPageParam: undefined as string | undefined,
    enabled: Boolean(eventId) && enabled,
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/events/{id}/checkins/search", {
          params: { path: { id: eventId } },
          body: { ...params, cursor: pageParam, limit: params.limit ?? 30 },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useVenueQR(eventId: string, enabled = true) {
  return useQuery({
    queryKey: eventKeys.venueQR(eventId),
    enabled: Boolean(eventId) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/events/{id}/venue-qr", {
          params: { path: { id: eventId } },
        }),
      ),
  });
}

export function usePublicEvent(shareToken: string, enabled = true) {
  return useQuery({
    queryKey: eventKeys.publicEvent(shareToken),
    enabled: Boolean(shareToken) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/public/events/{shareToken}", {
          params: { path: { shareToken } },
        }),
      ),
  });
}

export function usePublicGuestStatus(
  shareToken: string,
  statusToken: string,
  enabled = true,
) {
  return useQuery({
    queryKey: eventKeys.publicGuestStatus(shareToken, statusToken),
    enabled: Boolean(shareToken) && Boolean(statusToken) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/public/events/{shareToken}/status/{statusToken}", {
          params: { path: { shareToken, statusToken } },
        }),
      ),
  });
}
