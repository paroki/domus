import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { cantusKeys } from "./keys";
import type {
  CloneCantusSetlistRequest,
  CreateCantusRequest,
  CreateCantusSetlistItemRequest,
  CreateCantusSetlistRequest,
  ReorderCantusSetlistItemsRequest,
  UpdateCantusRequest,
  UpdateCantusSetlistItemRequest,
  UpdateCantusSetlistRequest,
  UpdateEventRequest,
} from "./types";

export function useCreateCantus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateCantusRequest) =>
      unwrap(api.POST("/cantus", { body })),
    onSuccess: (created) => {
      qc.invalidateQueries({ queryKey: cantusKeys.lists() });
      if (created?.id) {
        qc.setQueryData(cantusKeys.detail(created.id), created);
      }
    },
  });
}

export function useUpdateCantus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: string; body: UpdateCantusRequest }) =>
      unwrap(
        api.PATCH("/cantus/{id}", {
          params: { path: { id: vars.id } },
          body: vars.body,
        }),
      ),
    onSuccess: (updated, vars) => {
      qc.invalidateQueries({ queryKey: cantusKeys.lists() });
      qc.setQueryData(cantusKeys.detail(vars.id), updated);
    },
  });
}

export function useDeleteCantus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      unwrapVoid(
        api.DELETE("/cantus/{id}", {
          params: { path: { id } },
        }),
      ),
    onSuccess: (_, id) => {
      qc.invalidateQueries({ queryKey: cantusKeys.lists() });
      qc.removeQueries({ queryKey: cantusKeys.detail(id) });
    },
  });
}

export interface UploadCantusMediaInput {
  file: File;
  title?: string;
}

export function useUploadCantusMedia() {
  return useMutation({
    mutationFn: (input: UploadCantusMediaInput) => {
      const formData = new FormData();
      formData.append("file", input.file);
      if (input.title?.trim()) {
        formData.append("title", input.title.trim());
      }
      return unwrap(
        api.POST("/cantus/media/upload", {
          body: formData as never,
          bodySerializer: (b) => b as unknown as FormData,
        }),
      );
    },
  });
}

export function useCreateCantusSetlist() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateCantusSetlistRequest) =>
      unwrap(api.POST("/cantus/setlists", { body })),
    onSuccess: (created) => {
      qc.invalidateQueries({ queryKey: cantusKeys.setlistLists() });
      if (created?.id) {
        qc.setQueryData(cantusKeys.setlistDetail(created.id), created);
      }
    },
  });
}

export function useUpdateCantusSetlist(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateCantusSetlistRequest) =>
      unwrap(
        api.PATCH("/cantus/setlists/{id}", {
          params: { path: { id: setlistId } },
          body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: cantusKeys.setlistLists() });
      qc.invalidateQueries({ queryKey: cantusKeys.setlistDetail(setlistId) });
    },
  });
}

export function useDeleteCantusSetlist() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (setlistId: string) =>
      unwrapVoid(
        api.DELETE("/cantus/setlists/{id}", {
          params: { path: { id: setlistId } },
        }),
      ),
    onSuccess: (_, setlistId) => {
      qc.invalidateQueries({ queryKey: cantusKeys.setlistLists() });
      qc.removeQueries({ queryKey: cantusKeys.setlistDetail(setlistId) });
    },
  });
}

export function useCloneCantusSetlist(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CloneCantusSetlistRequest) =>
      unwrap(
        api.POST("/cantus/setlists/{id}/clone", {
          params: { path: { id: setlistId } },
          body,
        }),
      ),
    onSuccess: (cloned) => {
      qc.invalidateQueries({ queryKey: cantusKeys.setlistLists() });
      if (cloned?.id) {
        qc.setQueryData(cantusKeys.setlistDetail(cloned.id), cloned);
      }
    },
  });
}

export function useCreateCantusSetlistItem(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateCantusSetlistItemRequest) =>
      unwrap(
        api.POST("/cantus/setlists/{id}/items", {
          params: { path: { id: setlistId } },
          body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: cantusKeys.setlistDetail(setlistId) });
      qc.invalidateQueries({ queryKey: cantusKeys.setlistLists() });
    },
  });
}

export function useUpdateCantusSetlistItem(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: {
      itemId: string;
      body: UpdateCantusSetlistItemRequest;
    }) =>
      unwrap(
        api.PATCH("/cantus/setlists/{id}/items/{itemId}", {
          params: { path: { id: setlistId, itemId: vars.itemId } },
          body: vars.body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: cantusKeys.setlistDetail(setlistId) });
      qc.invalidateQueries({ queryKey: cantusKeys.setlistLists() });
    },
  });
}

export function useDeleteCantusSetlistItem(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (itemId: string) =>
      unwrapVoid(
        api.DELETE("/cantus/setlists/{id}/items/{itemId}", {
          params: { path: { id: setlistId, itemId } },
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: cantusKeys.setlistDetail(setlistId) });
      qc.invalidateQueries({ queryKey: cantusKeys.setlistLists() });
    },
  });
}

export function useReorderCantusSetlistItems(setlistId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: ReorderCantusSetlistItemsRequest) =>
      unwrap(
        api.POST("/cantus/setlists/{id}/items/reorder", {
          params: { path: { id: setlistId } },
          body,
        }),
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: cantusKeys.setlistDetail(setlistId) });
      qc.invalidateQueries({ queryKey: cantusKeys.setlistLists() });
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
      qc.invalidateQueries({ queryKey: cantusKeys.setlistLists() });
      qc.invalidateQueries({ queryKey: ["event", "detail", eventId] });
      qc.invalidateQueries({ queryKey: ["event", "list"] });
    },
  });
}
