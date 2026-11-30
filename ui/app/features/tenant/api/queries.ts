import {
  infiniteQueryOptions,
  queryOptions,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { api, unwrap, unwrapMeta } from "~/shared/api/client";
import { TENANT_ERRORS } from "./errors";
import { tenantKeys } from "./keys";
import type {
  SearchKeuskupanRequest,
  SearchParokiRequest,
  SearchTenantMembersRequest,
  SearchTenantsRequest,
  TenantSearchLingkunganRequest,
  TenantSearchWilayahRequest,
} from "./types";

export function currentTenantQueryOptions() {
  return queryOptions({
    queryKey: tenantKeys.current(),
    queryFn: () => unwrap(api.GET("/tenant/current"), TENANT_ERRORS),
  });
}

export function useCurrentTenant(enabled = true) {
  return useQuery({ ...currentTenantQueryOptions(), enabled });
}

export function useTenants(
  params: Omit<SearchTenantsRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: tenantKeys.list(params),
      initialPageParam: undefined as string | undefined,
      enabled,
      queryFn: ({ pageParam }) =>
        unwrapMeta(
          api.POST("/tenant/tenants/search", {
            body: { ...params, cursor: pageParam, limit: params.limit ?? 20 },
          }),
          TENANT_ERRORS,
        ),
      getNextPageParam: (last) =>
        last.meta?.hasMore ? last.meta.nextCursor : undefined,
    }),
  );
}

export function tenantDetailQueryOptions(id: string) {
  return queryOptions({
    queryKey: tenantKeys.detail(id),
    queryFn: () =>
      unwrap(
        api.GET("/tenant/tenants/{id}", { params: { path: { id } } }),
        TENANT_ERRORS,
      ),
    enabled: Boolean(id),
  });
}

export function useTenantDetail(id: string) {
  return useQuery(tenantDetailQueryOptions(id));
}

export function useTenantMembers(
  tenantId: string,
  params: Omit<SearchTenantMembersRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: tenantKeys.members(tenantId, params),
      initialPageParam: undefined as string | undefined,
      enabled: Boolean(tenantId) && enabled,
      queryFn: ({ pageParam }) =>
        unwrapMeta(
          api.POST("/tenant/tenants/{id}/members/search", {
            params: { path: { id: tenantId } },
            body: { ...params, cursor: pageParam, limit: params.limit ?? 20 },
          }),
          TENANT_ERRORS,
        ),
      getNextPageParam: (last) =>
        last.meta?.hasMore ? last.meta.nextCursor : undefined,
    }),
  );
}

export function useTenantWilayahList(
  params: Omit<TenantSearchWilayahRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: tenantKeys.wilayah(params),
      initialPageParam: undefined as string | undefined,
      enabled,
      queryFn: ({ pageParam }) =>
        unwrapMeta(
          api.POST("/tenant/wilayah/search", {
            body: { ...params, cursor: pageParam, limit: params.limit ?? 50 },
          }),
          TENANT_ERRORS,
        ),
      getNextPageParam: (last) =>
        last.meta?.hasMore ? last.meta.nextCursor : undefined,
    }),
  );
}

export function useTenantWilayahDetail(id: string) {
  return useQuery({
    queryKey: tenantKeys.wilayahDetail(id),
    queryFn: () =>
      unwrap(
        api.GET("/tenant/wilayah/{id}", { params: { path: { id } } }),
        TENANT_ERRORS,
      ),
    enabled: Boolean(id),
  });
}

export function useTenantLingkunganList(
  params: Omit<TenantSearchLingkunganRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: tenantKeys.lingkungan(params),
      initialPageParam: undefined as string | undefined,
      enabled,
      queryFn: ({ pageParam }) =>
        unwrapMeta(
          api.POST("/tenant/lingkungan/search", {
            body: { ...params, cursor: pageParam, limit: params.limit ?? 50 },
          }),
          TENANT_ERRORS,
        ),
      getNextPageParam: (last) =>
        last.meta?.hasMore ? last.meta.nextCursor : undefined,
    }),
  );
}

export function useTenantLingkunganDetail(id: string) {
  return useQuery({
    queryKey: tenantKeys.lingkunganDetail(id),
    queryFn: () =>
      unwrap(
        api.GET("/tenant/lingkungan/{id}", { params: { path: { id } } }),
        TENANT_ERRORS,
      ),
    enabled: Boolean(id),
  });
}

export function useRefKeuskupanOptions(
  params: Omit<SearchKeuskupanRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: tenantKeys.refKeuskupan(params),
      initialPageParam: undefined as string | undefined,
      enabled,
      queryFn: ({ pageParam }) =>
        unwrapMeta(
          api.POST("/ref/keuskupan/search", {
            body: { ...params, cursor: pageParam, limit: params.limit ?? 100 },
          }),
          TENANT_ERRORS,
        ),
      getNextPageParam: (last) =>
        last.meta?.hasMore ? last.meta.nextCursor : undefined,
    }),
  );
}

export function useRefParokiOptions(
  params: Omit<SearchParokiRequest, "cursor"> = {},
  enabled = true,
) {
  return useInfiniteQuery(
    infiniteQueryOptions({
      queryKey: tenantKeys.refParoki(params),
      initialPageParam: undefined as string | undefined,
      enabled,
      queryFn: ({ pageParam }) =>
        unwrapMeta(
          api.POST("/ref/paroki/search", {
            body: { ...params, cursor: pageParam, limit: params.limit ?? 100 },
          }),
          TENANT_ERRORS,
        ),
      getNextPageParam: (last) =>
        last.meta?.hasMore ? last.meta.nextCursor : undefined,
    }),
  );
}
