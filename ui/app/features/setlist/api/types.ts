import type { components } from "~/shared/api/schema";

type Schemas = components["schemas"];

export type Setlist = Schemas["domain.SetlistResponse"];
export type SetlistDetail = Schemas["domain.SetlistDetailResponse"];
export type SetlistItem = Schemas["domain.SetlistItemResponse"];
export type SearchSetlistsRequest = Schemas["domain.SearchSetlistsRequest"];
export type SetlistSearchFilter = Schemas["domain.SetlistSearchFilter"];
export type CreateSetlistRequest = Schemas["domain.CreateSetlistRequest"];
export type UpdateSetlistRequest = Schemas["domain.UpdateSetlistRequest"];
export type CreateSetlistItemRequest =
  Schemas["domain.CreateSetlistItemRequest"];
export type UpdateSetlistItemRequest =
  Schemas["domain.UpdateSetlistItemRequest"];

export type CantusItem = Schemas["domain.CantusResponse"];
export type Organization = Schemas["domain.OrganizationResponse"];
export type Lookup = Schemas["domain.LookupResponse"];
export type UpdateEventRequest = Schemas["domain.UpdateEventRequest"];
