import {
  queryOptions,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { api, unwrap, unwrapMeta } from "~/shared/api/client";
import { cantusKeys } from "./keys";
import type { SearchCantusRequest, SearchCantusSetlistRequest } from "./types";

export function useCantusSearch(
  body: Omit<SearchCantusRequest, "cursor">,
  enabled = true,
) {
  return useInfiniteQuery({
    queryKey: cantusKeys.list(body),
    enabled,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/cantus/search", {
          body: { ...body, limit: body.limit ?? 20, cursor: pageParam },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useCantusDetail(id?: string, enabled = true) {
  return useQuery({
    queryKey: cantusKeys.detail(id ?? ""),
    enabled: Boolean(id) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/cantus/{id}", {
          params: { path: { id: id ?? "" } },
        }),
      ),
  });
}

export function useCantusSetlistSearch(
  body: Omit<SearchCantusSetlistRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery({
    queryKey: cantusKeys.setlistList(body),
    enabled,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/cantus/setlists/search", {
          body: { ...body, limit: body.limit ?? 20, cursor: pageParam },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useCantusSetlistPickerOptions(enabled = true) {
  return useQuery({
    queryKey: cantusKeys.setlistList({ limit: 100 }),
    enabled,
    queryFn: () =>
      unwrap(
        api.POST("/cantus/setlists/search", {
          body: { limit: 100 },
        }),
      ),
  });
}

export function cantusSetlistDetailQueryOptions(id: string, enabled = true) {
  return queryOptions({
    queryKey: cantusKeys.setlistDetail(id),
    enabled: Boolean(id) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/cantus/setlists/{id}", {
          params: { path: { id } },
        }),
      ),
  });
}

export function useCantusSetlistDetail(id?: string, enabled = true) {
  return useQuery(cantusSetlistDetailQueryOptions(id ?? "", enabled));
}

export function useCantusSetlistOrgs(enabled = true) {
  return useQuery({
    queryKey: cantusKeys.setlistOrgs(),
    enabled,
    queryFn: () => unwrap(api.POST("/orgs/search", { body: { limit: 100 } })),
  });
}

export function useCantusSetlistSongPartLookups(enabled = true) {
  return useQuery({
    queryKey: cantusKeys.setlistSongParts(),
    enabled,
    queryFn: () =>
      unwrap(
        api.POST("/ref/lookups/search", {
          body: {
            filter: { category: "liturgi_song_part", active: true },
            limit: 100,
          },
        }),
      ),
  });
}

export function useCantusSetlistCatalogSearch(q: string, enabled = true) {
  const trimmed = q.trim();
  return useQuery({
    queryKey: cantusKeys.setlistCantusSearch(trimmed),
    enabled: enabled && trimmed.length >= 2,
    queryFn: () =>
      unwrap(
        api.POST("/cantus/search", {
          body: {
            q: trimmed,
            filter: { status: "published" },
            limit: 12,
          },
        }),
      ),
  });
}
