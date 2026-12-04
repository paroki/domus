import type { components } from "~/shared/api/schema";

export type Cantus = components["schemas"]["domain.CantusResponse"];
export type CantusMedia = components["schemas"]["domain.CantusMedia"];
export type CantusSearchFilter =
  components["schemas"]["domain.CantusSearchFilter"];
export type SearchCantusRequest =
  components["schemas"]["domain.SearchCantusRequest"];
export type CreateCantusRequest =
  components["schemas"]["domain.CreateCantusRequest"];
export type UpdateCantusRequest =
  components["schemas"]["domain.UpdateCantusRequest"];
export type UploadCantusMediaResponse =
  components["schemas"]["domain.UploadCantusMediaResponse"];

export type CantusSetlist =
  components["schemas"]["domain.CantusSetlistResponse"];
export type CantusSetlistDetail =
  components["schemas"]["domain.CantusSetlistDetailResponse"];
export type CantusSetlistItem =
  components["schemas"]["domain.CantusSetlistItemResponse"];
export type CantusSetlistSearchFilter =
  components["schemas"]["domain.CantusSetlistSearchFilter"];
export type SearchCantusSetlistRequest =
  components["schemas"]["domain.SearchCantusSetlistRequest"];
export type CreateCantusSetlistRequest =
  components["schemas"]["domain.CreateCantusSetlistRequest"];
export type UpdateCantusSetlistRequest =
  components["schemas"]["domain.UpdateCantusSetlistRequest"];
export type CloneCantusSetlistRequest =
  components["schemas"]["domain.CloneCantusSetlistRequest"];
export type CreateCantusSetlistItemRequest =
  components["schemas"]["domain.CreateCantusSetlistItemRequest"];
export type UpdateCantusSetlistItemRequest =
  components["schemas"]["domain.UpdateCantusSetlistItemRequest"];
export type ReorderCantusSetlistItemsRequest =
  components["schemas"]["domain.ReorderCantusSetlistItemsRequest"];
export type UpdateEventRequest =
  components["schemas"]["domain.UpdateEventRequest"];
