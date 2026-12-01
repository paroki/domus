import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { eventKeys } from "./keys";
import type {
  CreateEventRequest,
  UpdateEventRequest,
  UpsertEventRSVPRequest,
} from "./types";

export function useCreateEvent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateEventRequest) =>
      unwrap(api.POST("/events", { body })),
    onSuccess: () => qc.invalidateQueries({ queryKey: eventKeys.all }),
  });
}

export function useUpdateEvent(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateEventRequest) =>
      unwrap(
        api.PATCH("/events/{id}", { params: { path: { id: eventId } }, body }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: eventKeys.all }),
  });
}

export function useDeleteEvent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      eventId,
      scope,
    }: {
      eventId: string;
      scope?: "single" | "future";
    }) =>
      unwrapVoid(
        api.DELETE("/events/{id}", {
          params: {
            path: { id: eventId },
            query: scope ? { scope } : undefined,
          },
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: eventKeys.all }),
  });
}

export function useUpsertEventRSVP() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      eventId,
      body,
    }: {
      eventId: string;
      body: UpsertEventRSVPRequest;
    }) =>
      unwrap(
        api.POST("/events/{id}/rsvp", {
          params: { path: { id: eventId } },
          body,
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: eventKeys.all }),
  });
}

export function useDeleteEventRSVP(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () =>
      unwrapVoid(
        api.DELETE("/events/{id}/rsvp", { params: { path: { id: eventId } } }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: eventKeys.all }),
  });
}

export interface UploadEventMediaInput {
  file: File;
  title?: string;
}

export function useUploadEventMedia() {
  return useMutation({
    mutationFn: (input: UploadEventMediaInput) => {
      const formData = new FormData();
      formData.append("file", input.file);
      if (input.title?.trim()) {
        formData.append("title", input.title.trim());
      }
      return unwrap(
        api.POST("/events/media/upload", {
          body: formData as never,
          bodySerializer: (b) => b as unknown as FormData,
        }),
      );
    },
  });
}
