import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { daftarLaguKeys } from "./keys";
import type {
  CreateDaftarLaguItemRequest,
  CreateDaftarLaguRequest,
  UpdateDaftarLaguItemRequest,
  UpdateDaftarLaguRequest,
  UpdateEventRequest,
} from "./types";

export function useCreateDaftarLagu() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateDaftarLaguRequest) =>
      unwrap(api.POST("/daftar-lagu", { body })),
    onSuccess: (created) => {
      qc.invalidateQueries({ queryKey: daftarLaguKeys.lists() });
      if (created?.id) {
        qc.setQueryData(daftarLaguKeys.detail(created.id), created);
      }
    },
  });
}

export function useUpdateDaftarLagu(daftarLaguId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateDaftarLaguRequest) =>
      unwrap(
        api.PATCH("/daftar-lagu/{id}", {
          params: { path: { id: daftarLaguId } },
          body,
        }),
      ),
    onSuccess: (updated) => {
      qc.invalidateQueries({ queryKey: daftarLaguKeys.lists() });
      qc.invalidateQueries({ queryKey: daftarLaguKeys.detail(daftarLaguId) });
      if (updated) {
        qc.setQueryData(daftarLaguKeys.detail(daftarLaguId), updated);
      }
    },
  });
}

export function useDeleteDaftarLagu() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (daftarLaguId: string) =>
      unwrapVoid(
        api.DELETE("/daftar-lagu/{id}", {
          params: { path: { id: daftarLaguId } },
        }),
      ),
    onSuccess: (_, daftarLaguId) => {
      qc.invalidateQueries({ queryKey: daftarLaguKeys.lists() });
      qc.removeQueries({ queryKey: daftarLaguKeys.detail(daftarLaguId) });
      qc.invalidateQueries({ queryKey: ["event"] });
    },
  });
}

export function useCreateDaftarLaguItem(daftarLaguId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateDaftarLaguItemRequest) =>
      unwrap(
        api.POST("/daftar-lagu/{id}/items", {
          params: { path: { id: daftarLaguId } },
          body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: daftarLaguKeys.detail(daftarLaguId) });
      qc.invalidateQueries({ queryKey: daftarLaguKeys.lists() });
    },
  });
}

export function useUpdateDaftarLaguItem(daftarLaguId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { itemId: string; body: UpdateDaftarLaguItemRequest }) =>
      unwrap(
        api.PATCH("/daftar-lagu/{id}/items/{itemId}", {
          params: { path: { id: daftarLaguId, itemId: vars.itemId } },
          body: vars.body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: daftarLaguKeys.detail(daftarLaguId) });
      qc.invalidateQueries({ queryKey: daftarLaguKeys.lists() });
    },
  });
}

export function useDeleteDaftarLaguItem(daftarLaguId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (itemId: string) =>
      unwrapVoid(
        api.DELETE("/daftar-lagu/{id}/items/{itemId}", {
          params: { path: { id: daftarLaguId, itemId } },
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: daftarLaguKeys.detail(daftarLaguId) });
      qc.invalidateQueries({ queryKey: daftarLaguKeys.lists() });
    },
  });
}

export function useUpdateEventDaftarLagu(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (
      body: Pick<UpdateEventRequest, "daftarLaguId" | "clearDaftarLaguId">,
    ) =>
      unwrap(
        api.PATCH("/events/{id}", {
          params: { path: { id: eventId } },
          body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: daftarLaguKeys.all });
      qc.invalidateQueries({ queryKey: ["event", "detail", eventId] });
      qc.invalidateQueries({ queryKey: ["event", "list"] });
    },
  });
}
