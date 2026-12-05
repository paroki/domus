import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { eventKeys } from "./keys";
import type {
  CreateEventRequest,
  ExtendEventSeriesRequest,
  PublicRegisterRequest,
  PublicSelfCheckinRequest,
  RejectGuestRequest,
  ScanCheckinRequest,
  UpdateEventRequest,
  UpsertEventRSVPRequest,
  WalkInCheckinRequest,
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

export function useApproveGuest(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (guestId: string) =>
      unwrap(
        api.POST("/events/{id}/guests/{guestId}/approve", {
          params: { path: { id: eventId, guestId } },
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({
          queryKey: [...eventKeys.all, "guests", eventId],
        }),
        qc.invalidateQueries({ queryKey: eventKeys.checkinSummary(eventId) }),
        qc.invalidateQueries({ queryKey: eventKeys.event(eventId) }),
      ]),
  });
}

export function useRejectGuest(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      guestId,
      body,
    }: {
      guestId: string;
      body?: RejectGuestRequest;
    }) =>
      unwrap(
        api.POST("/events/{id}/guests/{guestId}/reject", {
          params: { path: { id: eventId, guestId } },
          body: body ?? {},
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({
          queryKey: [...eventKeys.all, "guests", eventId],
        }),
        qc.invalidateQueries({ queryKey: eventKeys.checkinSummary(eventId) }),
        qc.invalidateQueries({ queryKey: eventKeys.event(eventId) }),
      ]),
  });
}

export function useWalkInCheckin(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: WalkInCheckinRequest) =>
      unwrap(
        api.POST("/events/{id}/guests/walk-in", {
          params: { path: { id: eventId } },
          body,
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({
          queryKey: [...eventKeys.all, "guests", eventId],
        }),
        qc.invalidateQueries({
          queryKey: [...eventKeys.all, "checkins", eventId],
        }),
        qc.invalidateQueries({ queryKey: eventKeys.checkinSummary(eventId) }),
        qc.invalidateQueries({ queryKey: eventKeys.event(eventId) }),
      ]),
  });
}

export function useScanCheckin(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: ScanCheckinRequest) =>
      unwrap(
        api.POST("/events/{id}/checkins/scan", {
          params: { path: { id: eventId } },
          body,
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({
          queryKey: [...eventKeys.all, "guests", eventId],
        }),
        qc.invalidateQueries({
          queryKey: [...eventKeys.all, "checkins", eventId],
        }),
        qc.invalidateQueries({ queryKey: eventKeys.checkinSummary(eventId) }),
        qc.invalidateQueries({ queryKey: eventKeys.event(eventId) }),
      ]),
  });
}

export function useRotateVenueQR(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () =>
      unwrap(
        api.POST("/events/{id}/venue-qr/rotate", {
          params: { path: { id: eventId } },
        }),
      ),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: eventKeys.venueQR(eventId) }),
  });
}

export function usePublicRegister(shareToken: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: PublicRegisterRequest) =>
      unwrap(
        api.POST("/public/events/{shareToken}/register", {
          params: { path: { shareToken } },
          body,
        }),
      ),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: eventKeys.publicEvent(shareToken) }),
  });
}

export function usePublicSelfCheckin(shareToken: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: PublicSelfCheckinRequest) =>
      unwrap(
        api.POST("/public/events/{shareToken}/self-checkin", {
          params: { path: { shareToken } },
          body,
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: eventKeys.publicEvent(shareToken) }),
        qc.invalidateQueries({
          queryKey: [...eventKeys.all, "public-guest-status", shareToken],
        }),
        qc.invalidateQueries({ queryKey: [...eventKeys.all, "ticket"] }),
      ]),
  });
}
