import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { api, unwrap, unwrapMeta } from "~/shared/api/client";
import { klerusKeys } from "./keys";
import type {
  SearchKlerusPenugasanRequest,
  SearchKlerusRequest,
} from "./types";

export function useKlerusSearch(
  body: Omit<SearchKlerusRequest, "cursor">,
  enabled = true,
) {
  return useInfiniteQuery({
    queryKey: klerusKeys.list(body),
    enabled,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/klerus/search", {
          body: { ...body, limit: body.limit ?? 20, cursor: pageParam },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useKlerusDetail(id?: string, enabled = true) {
  return useQuery({
    queryKey: klerusKeys.detail(id ?? ""),
    enabled: Boolean(id) && enabled,
    queryFn: () =>
      unwrap(
        api.GET("/klerus/{id}", {
          params: { path: { id: id ?? "" } },
        }),
      ),
  });
}

export function useKlerusPenugasanSearch(
  body: Omit<SearchKlerusPenugasanRequest, "cursor">,
  enabled = true,
) {
  return useInfiniteQuery({
    queryKey: klerusKeys.penugasanList(body),
    enabled,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        api.POST("/klerus/penugasan/search", {
          body: { ...body, limit: body.limit ?? 50, cursor: pageParam },
        }),
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function useKongregasiLookups(enabled = true) {
  return useQuery({
    queryKey: klerusKeys.kongregasiLookups(),
    enabled,
    queryFn: async () => {
      const res = await unwrapMeta(
        api.POST("/ref/lookups/search", {
          body: { filter: { category: "kongregasi" }, limit: 100 },
        }),
      );
      return res.data;
    },
  });
}

export function useKeuskupanOptions(enabled = true) {
  return useQuery({
    queryKey: klerusKeys.keuskupanOptions(),
    enabled,
    queryFn: async () => {
      const res = await unwrapMeta(
        api.POST("/ref/keuskupan/search", {
          body: { filter: { active: true }, limit: 100 },
        }),
      );
      return res.data;
    },
  });
}

export function useKevikepanOptions(keuskupanId?: string, enabled = true) {
  return useQuery({
    queryKey: klerusKeys.kevikepanOptions(keuskupanId),
    enabled,
    queryFn: async () => {
      const res = await unwrapMeta(
        api.POST("/ref/kevikepan/search", {
          body: {
            filter: {
              active: true,
              ...(keuskupanId ? { keuskupanId } : {}),
            },
            limit: 100,
          },
        }),
      );
      return res.data;
    },
  });
}

export function useParokiOptions(keuskupanId?: string, enabled = true) {
  return useQuery({
    queryKey: klerusKeys.parokiOptions(keuskupanId),
    enabled,
    queryFn: async () => {
      const res = await unwrapMeta(
        api.POST("/ref/paroki/search", {
          body: {
            filter: {
              active: true,
              ...(keuskupanId ? { keuskupanId } : {}),
            },
            limit: 100,
          },
        }),
      );
      return res.data;
    },
  });
}
