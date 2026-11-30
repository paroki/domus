import type {
  SearchKeuskupanRequest,
  SearchParokiRequest,
  SearchTenantMembersRequest,
  SearchTenantsRequest,
  TenantSearchLingkunganRequest,
  TenantSearchWilayahRequest,
} from "./types";

export const tenantKeys = {
  all: ["tenant"] as const,
  current: () => [...tenantKeys.all, "current"] as const,
  list: (params?: Omit<SearchTenantsRequest, "cursor">) =>
    [...tenantKeys.all, "list", params ?? {}] as const,
  detail: (id: string) => [...tenantKeys.all, "detail", id] as const,
  members: (
    tenantId: string,
    params?: Omit<SearchTenantMembersRequest, "cursor">,
  ) => [...tenantKeys.all, "members", tenantId, params ?? {}] as const,
  wilayah: (params?: Omit<TenantSearchWilayahRequest, "cursor">) =>
    [...tenantKeys.all, "wilayah", params ?? {}] as const,
  wilayahDetail: (id: string) =>
    [...tenantKeys.all, "wilayah-detail", id] as const,
  lingkungan: (params?: Omit<TenantSearchLingkunganRequest, "cursor">) =>
    [...tenantKeys.all, "lingkungan", params ?? {}] as const,
  lingkunganDetail: (id: string) =>
    [...tenantKeys.all, "lingkungan-detail", id] as const,
  refKeuskupan: (params?: Omit<SearchKeuskupanRequest, "cursor">) =>
    [...tenantKeys.all, "ref-keuskupan", params ?? {}] as const,
  refParoki: (params?: Omit<SearchParokiRequest, "cursor">) =>
    [...tenantKeys.all, "ref-paroki", params ?? {}] as const,
};
