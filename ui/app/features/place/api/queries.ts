import {
  infiniteQueryOptions,
  queryOptions,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { api, unwrap, unwrapMeta } from "~/shared/api/client";
import { PLACE_ERRORS } from "./errors";
import { placeKeys } from "./keys";
import type { PlaceApiClient, SearchPlacesRequest } from "./types";

const placeApi = api as unknown as PlaceApiClient;

export function placesInfiniteOptions(
  params: Omit<SearchPlacesRequest, "cursor"> = {},
  enabled = true,
) {
  return infiniteQueryOptions({
    queryKey: placeKeys.places(params),
    initialPageParam: undefined as string | undefined,
    enabled,
    networkMode: "offlineFirst",
    queryFn: ({ pageParam }) =>
      unwrapMeta(
        placeApi.POST("/places/search", {
          body: { ...params, cursor: pageParam, limit: params.limit ?? 20 },
        }),
        PLACE_ERRORS,
      ),
    getNextPageParam: (last) =>
      last.meta?.hasMore ? last.meta.nextCursor : undefined,
  });
}

export function usePlaces(
  params: Omit<SearchPlacesRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(placesInfiniteOptions(params, enabled));
}

export function placeDetailOptions(placeId: string, enabled = true) {
  return queryOptions({
    queryKey: placeKeys.place(placeId),
    enabled: Boolean(placeId) && enabled,
    networkMode: "offlineFirst",
    queryFn: () =>
      unwrap(
        placeApi.GET("/places/{id}", { params: { path: { id: placeId } } }),
        PLACE_ERRORS,
      ),
  });
}

export function usePlace(placeId: string, enabled = true) {
  return useQuery(placeDetailOptions(placeId, enabled));
}

export function usePlaceOrgs(enabled = true) {
  return useQuery({
    queryKey: placeKeys.orgs(),
    enabled,
    queryFn: () => unwrap(api.POST("/orgs/search", { body: { limit: 100 } })),
  });
}
