import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { api, unwrap, unwrapMeta } from "~/shared/api/client";
import { daftarLaguKeys } from "./keys";
import type { SearchDaftarLaguRequest } from "./types";

export function useDaftarLaguSearch(
  body: Omit<SearchDaftarLaguRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery({
    queryKey: daftarLaguKeys.list(body),
    enabled,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/daftar-lagu/search", {
          body: { ...body, limit: body.limit ?? 20, cursor: pageParam },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useDaftarLaguPickerOptions(enabled = true) {
  return useQuery({
    queryKey: daftarLaguKeys.list({ limit: 100 }),
    enabled,
    queryFn: () =>
      unwrap(
        api.POST("/daftar-lagu/search", {
          body: { limit: 100 },
        }),
      ),
  });
}

export function useDaftarLaguDetail(id?: string, enabled = true) {
  return useQuery({
    queryKey: daftarLaguKeys.detail(id ?? ""),
    enabled: Boolean(id) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/daftar-lagu/{id}", {
          params: { path: { id: id ?? "" } },
        }),
      ),
  });
}

export function useDaftarLaguCantusSearch(q: string, enabled = true) {
  const trimmed = q.trim();
  return useQuery({
    queryKey: daftarLaguKeys.cantusSearch(trimmed),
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

export function useDaftarLaguOrgs(enabled = true) {
  return useQuery({
    queryKey: daftarLaguKeys.orgs(),
    enabled,
    queryFn: () => unwrap(api.POST("/orgs/search", { body: { limit: 100 } })),
  });
}

export function useDaftarLaguSongPartLookups(enabled = true) {
  return useQuery({
    queryKey: daftarLaguKeys.songParts(),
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
