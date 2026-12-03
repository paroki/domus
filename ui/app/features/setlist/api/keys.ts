import type { SearchSetlistsRequest } from "./types";

export const setlistKeys = {
  all: ["setlist"] as const,
  lists: () => [...setlistKeys.all, "list"] as const,
  list: (body: Omit<SearchSetlistsRequest, "cursor">) =>
    [...setlistKeys.lists(), body] as const,
  details: () => [...setlistKeys.all, "detail"] as const,
  detail: (id: string) => [...setlistKeys.details(), id] as const,
  cantusSearch: (q: string) =>
    [...setlistKeys.all, "cantus-search", q] as const,
  orgs: () => [...setlistKeys.all, "orgs"] as const,
  songParts: () => [...setlistKeys.all, "song-parts"] as const,
};
