import type { components } from "~/shared/api/schema";

export type Klerus = components["schemas"]["domain.KlerusResponse"];
export type KlerusPenugasan =
  components["schemas"]["domain.KlerusPenugasanResponse"];
export type KlerusSearchFilter =
  components["schemas"]["domain.KlerusSearchFilter"];
export type SearchKlerusRequest =
  components["schemas"]["domain.SearchKlerusRequest"];
export type CreateKlerusRequest =
  components["schemas"]["domain.CreateKlerusRequest"];
export type UpdateKlerusRequest =
  components["schemas"]["domain.UpdateKlerusRequest"];
export type KlerusPenugasanSearchFilter =
  components["schemas"]["domain.KlerusPenugasanSearchFilter"];
export type SearchKlerusPenugasanRequest =
  components["schemas"]["domain.SearchKlerusPenugasanRequest"];
export type CreateKlerusPenugasanRequest =
  components["schemas"]["domain.CreateKlerusPenugasanRequest"];
export type UpdateKlerusPenugasanRequest =
  components["schemas"]["domain.UpdateKlerusPenugasanRequest"];

export type LookupOption = components["schemas"]["domain.LookupResponse"];
export type KeuskupanOption = components["schemas"]["domain.KeuskupanResponse"];
export type KevikepanOption = components["schemas"]["domain.KevikepanResponse"];
export type ParokiOption = components["schemas"]["domain.ParokiResponse"];
