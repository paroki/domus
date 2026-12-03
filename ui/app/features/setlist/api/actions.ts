import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { setlistKeys } from "./keys";
import type {
  CreateSetlistItemRequest,
  CreateSetlistRequest,
  UpdateEventRequest,
  UpdateSetlistItemRequest,
  UpdateSetlistRequest,
} from "./types";

export function useCreateSetlist() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateSetlistRequest) =>
      unwrap(api.POST("/setlists", { body })),
    onSuccess: (created) => {
      qc.invalidateQueries({ queryKey: setlistKeys.lists() });
      if (created?.id) {
        qc.setQueryData(setlistKeys.detail(created.id), created);
      }
    },
  });
}

export function useUpdateSetlist(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateSetlistRequest) =>
      unwrap(
        api.PATCH("/setlists/{id}", {
          params: { path: { id: setlistId } },
          body,
        }),
      ),
    onSuccess: (updated) => {
      qc.invalidateQueries({ queryKey: setlistKeys.lists() });
      qc.invalidateQueries({ queryKey: setlistKeys.detail(setlistId) });
      if (updated) {
        qc.setQueryData(setlistKeys.detail(setlistId), updated);
      }
    },
  });
}

export function useDeleteSetlist() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (setlistId: string) =>
      unwrapVoid(
        api.DELETE("/setlists/{id}", {
          params: { path: { id: setlistId } },
        }),
      ),
    onSuccess: (_, setlistId) => {
      qc.invalidateQueries({ queryKey: setlistKeys.lists() });
      qc.removeQueries({ queryKey: setlistKeys.detail(setlistId) });
      qc.invalidateQueries({ queryKey: ["event"] });
    },
  });
}

export function useCreateSetlistItem(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateSetlistItemRequest) =>
      unwrap(
        api.POST("/setlists/{id}/items", {
          params: { path: { id: setlistId } },
          body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: setlistKeys.detail(setlistId) });
      qc.invalidateQueries({ queryKey: setlistKeys.lists() });
    },
  });
}

export function useUpdateSetlistItem(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { itemId: string; body: UpdateSetlistItemRequest }) =>
      unwrap(
        api.PATCH("/setlists/{id}/items/{itemId}", {
          params: { path: { id: setlistId, itemId: vars.itemId } },
          body: vars.body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: setlistKeys.detail(setlistId) });
      qc.invalidateQueries({ queryKey: setlistKeys.lists() });
    },
  });
}

export function useDeleteSetlistItem(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (itemId: string) =>
      unwrapVoid(
        api.DELETE("/setlists/{id}/items/{itemId}", {
          params: { path: { id: setlistId, itemId } },
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: setlistKeys.detail(setlistId) });
      qc.invalidateQueries({ queryKey: setlistKeys.lists() });
    },
  });
}

export function useUpdateEventSetlist(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (
      body: Pick<UpdateEventRequest, "setlistId" | "clearSetlistId">,
    ) =>
      unwrap(
        api.PATCH("/events/{id}", {
          params: { path: { id: eventId } },
          body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: setlistKeys.all });
      qc.invalidateQueries({ queryKey: ["event", "detail", eventId] });
      qc.invalidateQueries({ queryKey: ["event", "list"] });
    },
  });
}
