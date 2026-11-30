import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { sessionKeys } from "~/shared/api/session";
import { TENANT_ERRORS } from "./errors";
import { tenantKeys } from "./keys";
import type {
  AddTenantMemberRequest,
  CreateTenantRequest,
  TenantCreateLingkunganRequest,
  TenantCreateWilayahRequest,
  TenantUpdateLingkunganRequest,
  TenantUpdateWilayahRequest,
  UpdateTenantMemberRequest,
  UpdateTenantRequest,
} from "./types";

export function useCreateTenant() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateTenantRequest) =>
      unwrap(api.POST("/tenant/tenants", { body }), TENANT_ERRORS),
    onSuccess: async () => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: tenantKeys.all }),
        qc.invalidateQueries({ queryKey: sessionKeys.me }),
      ]);
    },
  });
}

export function useUpdateTenant(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateTenantRequest) =>
      unwrap(
        api.PATCH("/tenant/tenants/{id}", {
          params: { path: { id } },
          body,
        }),
        TENANT_ERRORS,
      ),
    onSuccess: async () => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: tenantKeys.all }),
        qc.invalidateQueries({ queryKey: sessionKeys.me }),
      ]);
    },
  });
}

export function useDeleteTenant() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      unwrapVoid(
        api.DELETE("/tenant/tenants/{id}", {
          params: { path: { id } },
        }),
        TENANT_ERRORS,
      ),
    onSuccess: async () => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: tenantKeys.all }),
        qc.invalidateQueries({ queryKey: sessionKeys.me }),
      ]);
    },
  });
}

export function useAddTenantMember(tenantId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: AddTenantMemberRequest) =>
      unwrap(
        api.POST("/tenant/tenants/{id}/members", {
          params: { path: { id: tenantId } },
          body,
        }),
        TENANT_ERRORS,
      ),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: tenantKeys.members(tenantId) }),
  });
}

export function useUpdateTenantMember(tenantId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      userId,
      body,
    }: {
      userId: string;
      body: UpdateTenantMemberRequest;
    }) =>
      unwrap(
        api.PATCH("/tenant/tenants/{id}/members/{userId}", {
          params: { path: { id: tenantId, userId } },
          body,
        }),
        TENANT_ERRORS,
      ),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: tenantKeys.members(tenantId) }),
  });
}

export function useDeleteTenantMember(tenantId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (userId: string) =>
      unwrapVoid(
        api.DELETE("/tenant/tenants/{id}/members/{userId}", {
          params: { path: { id: tenantId, userId } },
        }),
        TENANT_ERRORS,
      ),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: tenantKeys.members(tenantId) }),
  });
}

export function useCreateTenantWilayah() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: TenantCreateWilayahRequest) =>
      unwrap(api.POST("/tenant/wilayah", { body }), TENANT_ERRORS),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: [...tenantKeys.all, "wilayah"] }),
  });
}

export function useUpdateTenantWilayah(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: TenantUpdateWilayahRequest) =>
      unwrap(
        api.PATCH("/tenant/wilayah/{id}", {
          params: { path: { id } },
          body,
        }),
        TENANT_ERRORS,
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: [...tenantKeys.all, "wilayah"] }),
        qc.invalidateQueries({ queryKey: tenantKeys.wilayahDetail(id) }),
      ]),
  });
}

export function useDeleteTenantWilayah() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      unwrapVoid(
        api.DELETE("/tenant/wilayah/{id}", { params: { path: { id } } }),
        TENANT_ERRORS,
      ),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: [...tenantKeys.all, "wilayah"] }),
  });
}

export function useCreateTenantLingkungan() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: TenantCreateLingkunganRequest) =>
      unwrap(api.POST("/tenant/lingkungan", { body }), TENANT_ERRORS),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: [...tenantKeys.all, "lingkungan"] }),
  });
}

export function useUpdateTenantLingkungan(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: TenantUpdateLingkunganRequest) =>
      unwrap(
        api.PATCH("/tenant/lingkungan/{id}", {
          params: { path: { id } },
          body,
        }),
        TENANT_ERRORS,
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: [...tenantKeys.all, "lingkungan"] }),
        qc.invalidateQueries({ queryKey: tenantKeys.lingkunganDetail(id) }),
      ]),
  });
}

export function useDeleteTenantLingkungan() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      unwrapVoid(
        api.DELETE("/tenant/lingkungan/{id}", { params: { path: { id } } }),
        TENANT_ERRORS,
      ),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: [...tenantKeys.all, "lingkungan"] }),
  });
}
