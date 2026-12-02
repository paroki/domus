import {
  infiniteQueryOptions,
  queryOptions,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { api, unwrap, unwrapMeta } from "~/shared/api/client";
import { useMe } from "~/shared/api/session";
import { liturgiKeys } from "./keys";
import type { SearchLiturgiJadwalRequest } from "./types";

export function liturgiBidangOptions(enabled = true) {
  return queryOptions({
    queryKey: liturgiKeys.bidang(),
    enabled,
    networkMode: "offlineFirst",
    queryFn: () => unwrap(api.GET("/liturgi/bidang")),
  });
}

export function useLiturgiBidang(enabled = true) {
  return useQuery(liturgiBidangOptions(enabled));
}

export function liturgiJadwalInfiniteOptions(
  params: Omit<SearchLiturgiJadwalRequest, "cursor"> = {},
  enabled = true,
) {
  return infiniteQueryOptions({
    queryKey: liturgiKeys.jadwalList(params),
    initialPageParam: undefined as string | undefined,
    enabled,
    networkMode: "offlineFirst",
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/liturgi/jadwal/search", {
          body: { ...params, cursor: pageParam, limit: params.limit ?? 20 },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useLiturgiJadwalList(
  params: Omit<SearchLiturgiJadwalRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(liturgiJadwalInfiniteOptions(params, enabled));
}

export function liturgiJadwalDetailOptions(eventId: string, enabled = true) {
  return queryOptions({
    queryKey: liturgiKeys.jadwal(eventId),
    enabled: Boolean(eventId) && enabled,
    networkMode: "offlineFirst",
    queryFn: () =>
      unwrap(
        api.GET("/liturgi/jadwal/{eventId}", {
          params: { path: { eventId } },
        }),
      ),
  });
}

export function useLiturgiJadwal(eventId: string, enabled = true) {
  return useQuery(liturgiJadwalDetailOptions(eventId, enabled));
}

export function useActiveParoki() {
  const { data: me } = useMe();
  const parokiId = me?.activeParokiId ?? "";
  return useQuery({
    queryKey: liturgiKeys.paroki(parokiId),
    enabled: Boolean(parokiId),
    queryFn: () => unwrap(api.GET("/tenant/current")),
  });
}

export function useLiturgiOrgs(enabled = true) {
  return useQuery({
    queryKey: liturgiKeys.orgs(),
    enabled,
    queryFn: () => unwrap(api.POST("/orgs/search", { body: { limit: 100 } })),
  });
}

export function useLiturgiParokiMembers(
  parokiId: string,
  q = "",
  enabled = true,
) {
  return useQuery({
    queryKey: liturgiKeys.parokiMembers(parokiId, q),
    enabled: Boolean(parokiId) && enabled,
    queryFn: async () => {
      const t = await unwrap(api.GET("/tenant/current"));
      if (!t?.id) return [];
      return unwrap(
        api.POST("/tenant/tenants/{id}/members/search", {
          params: { path: { id: t.id } },
          body: {
            q: q.trim() || undefined,
            limit: 100,
          },
        }),
      );
    },
  });
}

export function useLiturgiSongPartLookups(enabled = true) {
  return useQuery({
    queryKey: liturgiKeys.songPartLookups(),
    enabled,
    queryFn: () =>
      unwrap(
        api.POST("/ref/lookups/search", {
          body: {
            filter: { category: "liturgi_song_part", active: true },
            limit: 50,
          },
        }),
      ),
  });
}

export function useLiturgiCantusSearch(q = "", enabled = true) {
  const trimmed = q.trim();
  return useQuery({
    queryKey: liturgiKeys.cantusSearch(trimmed),
    enabled,
    queryFn: () =>
      unwrap(
        api.POST("/cantus/search", {
          body: {
            q: trimmed || undefined,
            filter: { status: "published" },
            limit: 20,
          },
        }),
      ),
  });
}
