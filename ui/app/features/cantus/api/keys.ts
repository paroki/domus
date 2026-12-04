import type { SearchCantusRequest, SearchCantusSetlistRequest } from "./types";

export const cantusKeys = {
  all: ["cantus"] as const,
  lists: () => [...cantusKeys.all, "list"] as const,
  list: (body: SearchCantusRequest) => [...cantusKeys.lists(), body] as const,
  details: () => [...cantusKeys.all, "detail"] as const,
  detail: (id: string) => [...cantusKeys.details(), id] as const,
  setlistLists: () => [...cantusKeys.all, "setlist-list"] as const,
  setlistList: (body: Omit<SearchCantusSetlistRequest, "cursor">) =>
    [...cantusKeys.setlistLists(), body] as const,
  setlistDetails: () => [...cantusKeys.all, "setlist-detail"] as const,
  setlistDetail: (id: string) => [...cantusKeys.setlistDetails(), id] as const,
  setlistOrgs: () => [...cantusKeys.all, "setlist-orgs"] as const,
  setlistSongParts: () => [...cantusKeys.all, "setlist-song-parts"] as const,
  setlistCantusSearch: (q: string) =>
    [...cantusKeys.all, "setlist-cantus-search", q] as const,
};
