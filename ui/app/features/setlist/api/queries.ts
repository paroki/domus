import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { api, unwrap, unwrapMeta } from "~/shared/api/client";
import { setlistKeys } from "./keys";
import type { SearchSetlistsRequest } from "./types";

export function useSetlistSearch(
  body: Omit<SearchSetlistsRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery({
    queryKey: setlistKeys.list(body),
    enabled,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/setlists/search", {
          body: { ...body, limit: body.limit ?? 20, cursor: pageParam },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useSetlistPickerOptions(enabled = true) {
  return useQuery({
    queryKey: setlistKeys.list({ limit: 100 }),
    enabled,
    queryFn: () =>
      unwrap(
        api.POST("/setlists/search", {
          body: { limit: 100 },
        }),
      ),
  });
}

export function useSetlistDetail(id?: string, enabled = true) {
  return useQuery({
    queryKey: setlistKeys.detail(id ?? ""),
    enabled: Boolean(id) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/setlists/{id}", {
          params: { path: { id: id ?? "" } },
        }),
      ),
  });
}

export function useSetlistCantusSearch(q: string, enabled = true) {
  const trimmed = q.trim();
  return useQuery({
    queryKey: setlistKeys.cantusSearch(trimmed),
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

export function useSetlistOrgs(enabled = true) {
  return useQuery({
    queryKey: setlistKeys.orgs(),
    enabled,
    queryFn: () => unwrap(api.POST("/orgs/search", { body: { limit: 100 } })),
  });
}

export function useSetlistSongPartLookups(enabled = true) {
  return useQuery({
    queryKey: setlistKeys.songParts(),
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
