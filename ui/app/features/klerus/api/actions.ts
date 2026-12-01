import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { klerusKeys } from "./keys";
import type {
  CreateKlerusPenugasanRequest,
  CreateKlerusRequest,
  UpdateKlerusPenugasanRequest,
  UpdateKlerusRequest,
} from "./types";

export function useCreateKlerus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateKlerusRequest) =>
      unwrap(api.POST("/klerus", { body })),
    onSuccess: (created) => {
      qc.invalidateQueries({ queryKey: klerusKeys.lists() });
      if (created?.id) {
        qc.setQueryData(klerusKeys.detail(created.id), created);
      }
    },
  });
}

export function useUpdateKlerus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: string; body: UpdateKlerusRequest }) =>
      unwrap(
        api.PATCH("/klerus/{id}", {
          params: { path: { id: vars.id } },
          body: vars.body,
        }),
      ),
    onSuccess: (updated, vars) => {
      qc.invalidateQueries({ queryKey: klerusKeys.lists() });
      qc.invalidateQueries({ queryKey: ["ref"] });
      qc.setQueryData(klerusKeys.detail(vars.id), updated);
    },
  });
}

export function useDeleteKlerus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      unwrapVoid(
        api.DELETE("/klerus/{id}", {
          params: { path: { id } },
        }),
      ),
    onSuccess: (_, id) => {
      qc.invalidateQueries({ queryKey: klerusKeys.lists() });
      qc.invalidateQueries({ queryKey: ["ref"] });
      qc.removeQueries({ queryKey: klerusKeys.detail(id) });
    },
  });
}

export function useCreateKlerusPenugasan() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: {
      klerusId: string;
      body: CreateKlerusPenugasanRequest;
    }) =>
      unwrap(
        api.POST("/klerus/{id}/penugasan", {
          params: { path: { id: vars.klerusId } },
          body: vars.body,
        }),
      ),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: klerusKeys.lists() });
      qc.invalidateQueries({ queryKey: klerusKeys.detail(vars.klerusId) });
      qc.invalidateQueries({ queryKey: klerusKeys.penugasanLists() });
      qc.invalidateQueries({ queryKey: ["ref"] });
    },
  });
}

export function useUpdateKlerusPenugasan() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: {
      klerusId: string;
      penugasanId: string;
      body: UpdateKlerusPenugasanRequest;
    }) =>
      unwrap(
        api.PATCH("/klerus/{id}/penugasan/{penugasanId}", {
          params: {
            path: { id: vars.klerusId, penugasanId: vars.penugasanId },
          },
          body: vars.body,
        }),
      ),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: klerusKeys.lists() });
      qc.invalidateQueries({ queryKey: klerusKeys.detail(vars.klerusId) });
      qc.invalidateQueries({ queryKey: klerusKeys.penugasanLists() });
      qc.invalidateQueries({ queryKey: ["ref"] });
    },
  });
}

export function useDeleteKlerusPenugasan() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { klerusId: string; penugasanId: string }) =>
      unwrapVoid(
        api.DELETE("/klerus/{id}/penugasan/{penugasanId}", {
          params: {
            path: { id: vars.klerusId, penugasanId: vars.penugasanId },
          },
        }),
      ),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: klerusKeys.lists() });
      qc.invalidateQueries({ queryKey: klerusKeys.detail(vars.klerusId) });
      qc.invalidateQueries({ queryKey: klerusKeys.penugasanLists() });
      qc.invalidateQueries({ queryKey: ["ref"] });
    },
  });
}
