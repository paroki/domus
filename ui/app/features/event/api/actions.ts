import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { eventKeys } from "./keys";
import type {
  CreateEventRequest,
  ExtendEventSeriesRequest,
  UpdateEventRequest,
  UpsertEventRSVPRequest,
} from "./types";

export function useCreateEvent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateEventRequest) =>
      unwrap(api.POST("/events", { body })),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: eventKeys.all }),
        qc.invalidateQueries({ queryKey: ["liturgi"] }),
      ]),
  });
}

export function useUpdateEvent(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateEventRequest) =>
      unwrap(
        api.PATCH("/events/{id}", { params: { path: { id: eventId } }, body }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: eventKeys.all }),
        qc.invalidateQueries({ queryKey: ["liturgi"] }),
      ]),
  });
}

export function useExtendEventSeries(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: ExtendEventSeriesRequest) =>
      unwrap(
        api.POST("/events/{id}/extend", {
          params: { path: { id: eventId } },
          body,
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: eventKeys.all }),
        qc.invalidateQueries({ queryKey: ["liturgi"] }),
      ]),
  });
}

export function useDeleteEvent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      eventId,
      applyTo,
    }: {
      eventId: string;
      applyTo?: "single" | "future";
    }) =>
      unwrapVoid(
        api.DELETE("/events/{id}", {
          params: {
            path: { id: eventId },
            query: applyTo ? { applyTo } : undefined,
          },
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: eventKeys.all }),
        qc.invalidateQueries({ queryKey: ["liturgi"] }),
      ]),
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
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: eventKeys.all }),
        qc.invalidateQueries({ queryKey: ["liturgi"] }),
      ]),
  });
}

export function useDeleteEventRSVP(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () =>
      unwrapVoid(
        api.DELETE("/events/{id}/rsvp", { params: { path: { id: eventId } } }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: eventKeys.all }),
        qc.invalidateQueries({ queryKey: ["liturgi"] }),
      ]),
  });
}

export function useClearEventRSVP() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ eventId }: { eventId: string }) =>
      unwrapVoid(
        api.DELETE("/events/{id}/rsvp", { params: { path: { id: eventId } } }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: eventKeys.all }),
        qc.invalidateQueries({ queryKey: ["liturgi"] }),
      ]),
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
