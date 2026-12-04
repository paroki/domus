import type { SearchPlacesRequest } from "./types";

export const placeKeys = {
  all: ["place"] as const,
  places: (params?: Omit<SearchPlacesRequest, "cursor">) =>
    [...placeKeys.all, "list", params ?? {}] as const,
  place: (placeId: string) => [...placeKeys.all, "detail", placeId] as const,
  orgs: () => [...placeKeys.all, "orgs"] as const,
};
