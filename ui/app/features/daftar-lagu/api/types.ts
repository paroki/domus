import type { components } from "~/shared/api/schema";

type Schemas = components["schemas"];

export type DaftarLagu = Schemas["domain.DaftarLaguResponse"];
export type DaftarLaguDetail = Schemas["domain.DaftarLaguDetailResponse"];
export type DaftarLaguItem = Schemas["domain.DaftarLaguItemResponse"];
export type SearchDaftarLaguRequest = Schemas["domain.SearchDaftarLaguRequest"];
export type DaftarLaguSearchFilter = Schemas["domain.DaftarLaguSearchFilter"];
export type CreateDaftarLaguRequest = Schemas["domain.CreateDaftarLaguRequest"];
export type UpdateDaftarLaguRequest = Schemas["domain.UpdateDaftarLaguRequest"];
export type CreateDaftarLaguItemRequest =
  Schemas["domain.CreateDaftarLaguItemRequest"];
export type UpdateDaftarLaguItemRequest =
  Schemas["domain.UpdateDaftarLaguItemRequest"];

export type CantusItem = Schemas["domain.CantusResponse"];
export type Organization = Schemas["domain.OrganizationResponse"];
export type Lookup = Schemas["domain.LookupResponse"];
export type UpdateEventRequest = Schemas["domain.UpdateEventRequest"];
