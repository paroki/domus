import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { liturgiKeys } from "./keys";
import type {
  ApproveLiturgiPenggantiRequest,
  CreateLiturgiJadwalRequest,
  CreateLiturgiLaguRequest,
  CreateLiturgiPetugasRequest,
  RespondLiturgiPetugasMemberRequest,
  RespondLiturgiPetugasRequest,
  UpdateLiturgiBidangRequest,
  UpdateLiturgiJadwalRequest,
  UpdateLiturgiLaguRequest,
  UpdateLiturgiPetugasRequest,
  UpsertEventRSVPRequest,
} from "./types";

export function useUpdateLiturgiBidang() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      roleSlug,
      body,
    }: {
      roleSlug: string;
      body: UpdateLiturgiBidangRequest;
    }) =>
      unwrap(
        api.PATCH("/liturgi/bidang/{roleSlug}", {
          params: { path: { roleSlug } },
          body,
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useCreateLiturgiJadwal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateLiturgiJadwalRequest) =>
      unwrap(api.POST("/liturgi/jadwal", { body })),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useUpdateLiturgiJadwal(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateLiturgiJadwalRequest) =>
      unwrap(
        api.PATCH("/liturgi/jadwal/{eventId}", {
          params: { path: { eventId } },
          body,
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useDeleteLiturgiJadwal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (eventId: string) =>
      unwrapVoid(
        api.DELETE("/liturgi/jadwal/{eventId}", {
          params: { path: { eventId } },
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useCreateLiturgiPetugas(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateLiturgiPetugasRequest) =>
      unwrap(
        api.POST("/liturgi/jadwal/{eventId}/petugas", {
          params: { path: { eventId } },
          body,
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useUpdateLiturgiPetugas(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      petugasId,
      body,
    }: {
      petugasId: string;
      body: UpdateLiturgiPetugasRequest;
    }) =>
      unwrap(
        api.PATCH("/liturgi/jadwal/{eventId}/petugas/{petugasId}", {
          params: { path: { eventId, petugasId } },
          body,
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useDeleteLiturgiPetugas(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (petugasId: string) =>
      unwrapVoid(
        api.DELETE("/liturgi/jadwal/{eventId}/petugas/{petugasId}", {
          params: { path: { eventId, petugasId } },
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useRespondLiturgiPetugas(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      petugasId,
      body,
    }: {
      petugasId: string;
      body: RespondLiturgiPetugasRequest;
    }) =>
      unwrap(
        api.PATCH("/liturgi/jadwal/{eventId}/petugas/{petugasId}/respond", {
          params: { path: { eventId, petugasId } },
          body,
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: liturgiKeys.all }),
        qc.invalidateQueries({ queryKey: ["event"] }),
      ]),
  });
}

export function useSyncLiturgiAutoRsvp(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpsertEventRSVPRequest) =>
      unwrap(
        api.POST("/events/{id}/rsvp", {
          params: { path: { id: eventId } },
          body,
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: liturgiKeys.all }),
        qc.invalidateQueries({ queryKey: ["event"] }),
      ]),
  });
}

export function useRespondLiturgiPetugasFeed() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      eventId,
      petugasId,
      body,
    }: {
      eventId: string;
      petugasId: string;
      body: RespondLiturgiPetugasRequest;
    }) =>
      unwrap(
        api.PATCH("/liturgi/jadwal/{eventId}/petugas/{petugasId}/respond", {
          params: { path: { eventId, petugasId } },
          body,
        }),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: liturgiKeys.all }),
        qc.invalidateQueries({ queryKey: ["event"] }),
      ]),
  });
}

export function useRespondLiturgiPetugasMember(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      petugasId,
      body,
    }: {
      petugasId: string;
      body: RespondLiturgiPetugasMemberRequest;
    }) =>
      unwrap(
        api.PUT(
          "/liturgi/jadwal/{eventId}/petugas/{petugasId}/member-confirmation",
          {
            params: { path: { eventId, petugasId } },
            body,
          },
        ),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: liturgiKeys.all }),
        qc.invalidateQueries({ queryKey: ["event"] }),
      ]),
  });
}

export function useRespondLiturgiPetugasMemberFeed() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      eventId,
      petugasId,
      body,
    }: {
      eventId: string;
      petugasId: string;
      body: RespondLiturgiPetugasMemberRequest;
    }) =>
      unwrap(
        api.PUT(
          "/liturgi/jadwal/{eventId}/petugas/{petugasId}/member-confirmation",
          {
            params: { path: { eventId, petugasId } },
            body,
          },
        ),
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: liturgiKeys.all }),
        qc.invalidateQueries({ queryKey: ["event"] }),
      ]),
  });
}

export function useApproveLiturgiPengganti(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      petugasId,
      body,
    }: {
      petugasId: string;
      body: ApproveLiturgiPenggantiRequest;
    }) =>
      unwrap(
        api.POST(
          "/liturgi/jadwal/{eventId}/petugas/{petugasId}/approve-pengganti",
          {
            params: { path: { eventId, petugasId } },
            body,
          },
        ),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useCreateLiturgiLagu(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateLiturgiLaguRequest) =>
      unwrap(
        api.POST("/liturgi/jadwal/{eventId}/lagu", {
          params: { path: { eventId } },
          body,
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useUpdateLiturgiLagu(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      laguId,
      body,
    }: {
      laguId: string;
      body: UpdateLiturgiLaguRequest;
    }) =>
      unwrap(
        api.PATCH("/liturgi/jadwal/{eventId}/lagu/{laguId}", {
          params: { path: { eventId, laguId } },
          body,
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useDeleteLiturgiLagu(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (laguId: string) =>
      unwrapVoid(
        api.DELETE("/liturgi/jadwal/{eventId}/lagu/{laguId}", {
          params: { path: { eventId, laguId } },
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useUpsertLiturgiRSVP(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpsertEventRSVPRequest) =>
      unwrap(
        api.POST("/events/{id}/rsvp", {
          params: { path: { id: eventId } },
          body,
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}

export function useDeleteLiturgiRSVP(eventId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () =>
      unwrapVoid(
        api.DELETE("/events/{id}/rsvp", {
          params: { path: { id: eventId } },
        }),
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: liturgiKeys.all }),
  });
}
