import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, unwrapVoid } from "~/shared/api/client";
import { PLACE_ERRORS } from "./errors";
import { placeKeys } from "./keys";
import type {
  CreatePlaceRequest,
  PlaceApiClient,
  ResolveMapURLRequest,
  UpdatePlaceRequest,
} from "./types";

const placeApi = api as unknown as PlaceApiClient;

export function useCreatePlace() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreatePlaceRequest) =>
      unwrap(placeApi.POST("/places", { body }), PLACE_ERRORS),
    onSuccess: () => qc.invalidateQueries({ queryKey: placeKeys.all }),
  });
}

export function useUpdatePlace(placeId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdatePlaceRequest) =>
      unwrap(
        placeApi.PATCH("/places/{id}", {
          params: { path: { id: placeId } },
          body,
        }),
        PLACE_ERRORS,
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: placeKeys.all }),
        qc.invalidateQueries({ queryKey: ["event"] }),
      ]),
  });
}

export function useDeletePlace() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (placeId: string) =>
      unwrapVoid(
        placeApi.DELETE("/places/{id}", { params: { path: { id: placeId } } }),
        PLACE_ERRORS,
      ),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: placeKeys.all }),
        qc.invalidateQueries({ queryKey: ["event"] }),
      ]),
  });
}

export function useResolveMapURL() {
  return useMutation({
    mutationFn: (body: ResolveMapURLRequest) =>
      unwrap(placeApi.POST("/places/resolve-map-url", { body }), PLACE_ERRORS),
  });
}
