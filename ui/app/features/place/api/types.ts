import type { ApiEnvelope } from "~/shared/api/client";
import type { components } from "~/shared/api/schema";

export type OrganizationResponse =
  components["schemas"]["domain.OrganizationResponse"];

export interface PlaceResponse {
  id: string;
  parokiId: string;
  orgId?: string;
  orgCode?: string;
  orgName?: string;
  orgJenis?: string;
  visibility: "public" | "private";
  name: string;
  address?: string;
  latitude?: number;
  longitude?: number;
  radiusMeters: number;
  mapUrl?: string;
  notes?: string;
  canManage: boolean;
  createdBy?: string;
  updatedBy?: string;
  createdAt: string;
  updatedAt: string;
  deletedAt?: string;
}

export interface PlaceSearchFilter {
  orgId?: string;
  parokiWideOnly?: boolean;
  visibility?: "public" | "private";
  myOrgsOnly?: boolean;
}

export interface SearchPlacesRequest {
  q?: string;
  filter?: PlaceSearchFilter;
  cursor?: string;
  limit?: number;
}

export interface CreatePlaceRequest {
  orgId?: string;
  visibility?: "public" | "private";
  name: string;
  address?: string;
  latitude?: number;
  longitude?: number;
  radiusMeters?: number;
  mapUrl?: string;
  notes?: string;
}

export interface UpdatePlaceRequest {
  visibility?: "public" | "private";
  name?: string;
  address?: string;
  clearAddress?: boolean;
  latitude?: number;
  longitude?: number;
  clearCoordinates?: boolean;
  radiusMeters?: number;
  mapUrl?: string;
  clearMapUrl?: boolean;
  notes?: string;
  clearNotes?: boolean;
}

export interface ResolveMapURLRequest {
  url: string;
}

export interface ResolveMapURLResponse {
  resolvedUrl: string;
  latitude: number;
  longitude: number;
}

export interface PlaceFetchResult<T> {
  data?: ApiEnvelope<T>;
  error?: unknown;
  response: Response;
}

export interface PlaceApiClient {
  POST(
    path: "/places/search",
    init: { body: SearchPlacesRequest },
  ): Promise<PlaceFetchResult<PlaceResponse[]>>;
  POST(
    path: "/places",
    init: { body: CreatePlaceRequest },
  ): Promise<PlaceFetchResult<PlaceResponse>>;
  POST(
    path: "/places/resolve-map-url",
    init: { body: ResolveMapURLRequest },
  ): Promise<PlaceFetchResult<ResolveMapURLResponse>>;
  GET(
    path: "/places/{id}",
    init: { params: { path: { id: string } } },
  ): Promise<PlaceFetchResult<PlaceResponse>>;
  PATCH(
    path: "/places/{id}",
    init: { params: { path: { id: string } }; body: UpdatePlaceRequest },
  ): Promise<PlaceFetchResult<PlaceResponse>>;
  DELETE(
    path: "/places/{id}",
    init: { params: { path: { id: string } } },
  ): Promise<{ data?: unknown; error?: unknown; response: Response }>;
}
