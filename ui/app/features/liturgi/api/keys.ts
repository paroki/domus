import type { SearchLiturgiJadwalRequest } from "./types";

export const liturgiKeys = {
  all: ["liturgi"] as const,
  bidang: () => ["liturgi", "bidang"] as const,
  jadwalList: (params: Omit<SearchLiturgiJadwalRequest, "cursor"> = {}) =>
    ["liturgi", "jadwal", params] as const,
  jadwal: (eventId: string) => ["liturgi", "jadwal", eventId] as const,
  paroki: (parokiId: string) => ["liturgi", "paroki", parokiId] as const,
  orgs: () => ["liturgi", "orgs"] as const,
  parokiMembers: (parokiId: string, q = "") =>
    ["liturgi", "parokiMembers", parokiId, q] as const,
  songPartLookups: () => ["liturgi", "lookups", "liturgi_song_part"] as const,
  cantusSearch: (q = "") => ["liturgi", "cantusSearch", q] as const,
};
