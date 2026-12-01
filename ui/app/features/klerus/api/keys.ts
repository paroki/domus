import type {
  SearchKlerusPenugasanRequest,
  SearchKlerusRequest,
} from "./types";

export const klerusKeys = {
  all: ["klerus"] as const,
  lists: () => [...klerusKeys.all, "list"] as const,
  list: (body: Omit<SearchKlerusRequest, "cursor">) =>
    [...klerusKeys.lists(), body] as const,
  details: () => [...klerusKeys.all, "detail"] as const,
  detail: (id: string) => [...klerusKeys.details(), id] as const,
  penugasanLists: () => [...klerusKeys.all, "penugasan", "list"] as const,
  penugasanList: (body: Omit<SearchKlerusPenugasanRequest, "cursor">) =>
    [...klerusKeys.penugasanLists(), body] as const,
  kongregasiLookups: () => [...klerusKeys.all, "kongregasi"] as const,
  keuskupanOptions: () => [...klerusKeys.all, "keuskupan"] as const,
  kevikepanOptions: (keuskupanId?: string) =>
    [...klerusKeys.all, "kevikepan", keuskupanId ?? "all"] as const,
  parokiOptions: (keuskupanId?: string) =>
    [...klerusKeys.all, "paroki", keuskupanId ?? "all"] as const,
};
