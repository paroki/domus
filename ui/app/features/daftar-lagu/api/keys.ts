import type { SearchDaftarLaguRequest } from "./types";

export const daftarLaguKeys = {
  all: ["daftarLagu"] as const,
  lists: () => [...daftarLaguKeys.all, "list"] as const,
  list: (body: Omit<SearchDaftarLaguRequest, "cursor">) =>
    [...daftarLaguKeys.lists(), body] as const,
  details: () => [...daftarLaguKeys.all, "detail"] as const,
  detail: (id: string) => [...daftarLaguKeys.details(), id] as const,
  cantusSearch: (q: string) =>
    [...daftarLaguKeys.all, "cantus-search", q] as const,
  orgs: () => [...daftarLaguKeys.all, "orgs"] as const,
  songParts: () => [...daftarLaguKeys.all, "song-parts"] as const,
};
