import type { components } from "~/shared/api/schema";

export type TenantResponse = components["schemas"]["domain.TenantResponse"];
export type CreateTenantRequest =
  components["schemas"]["domain.CreateTenantRequest"];
export type UpdateTenantRequest =
  components["schemas"]["domain.UpdateTenantRequest"];
export type SearchTenantsRequest =
  components["schemas"]["domain.SearchTenantsRequest"];
export type TenantSearchFilter =
  components["schemas"]["domain.TenantSearchFilter"];

export type TenantMemberResponse =
  components["schemas"]["domain.TenantMemberResponse"];
export type AddTenantMemberRequest =
  components["schemas"]["domain.AddTenantMemberRequest"];
export type UpdateTenantMemberRequest =
  components["schemas"]["domain.UpdateTenantMemberRequest"];
export type SearchTenantMembersRequest =
  components["schemas"]["domain.SearchTenantMembersRequest"];
export type TenantMemberSearchFilter =
  components["schemas"]["domain.TenantMemberSearchFilter"];

export type TenantWilayahResponse =
  components["schemas"]["domain.TenantWilayahResponse"];
export type TenantCreateWilayahRequest =
  components["schemas"]["domain.TenantCreateWilayahRequest"];
export type TenantUpdateWilayahRequest =
  components["schemas"]["domain.TenantUpdateWilayahRequest"];
export type TenantSearchWilayahRequest =
  components["schemas"]["domain.TenantSearchWilayahRequest"];
export type TenantWilayahSearchFilter =
  components["schemas"]["domain.TenantWilayahSearchFilter"];

export type TenantLingkunganResponse =
  components["schemas"]["domain.TenantLingkunganResponse"];
export type TenantCreateLingkunganRequest =
  components["schemas"]["domain.TenantCreateLingkunganRequest"];
export type TenantUpdateLingkunganRequest =
  components["schemas"]["domain.TenantUpdateLingkunganRequest"];
export type TenantSearchLingkunganRequest =
  components["schemas"]["domain.TenantSearchLingkunganRequest"];
export type TenantLingkunganSearchFilter =
  components["schemas"]["domain.TenantLingkunganSearchFilter"];

export type RefKeuskupanResponse =
  components["schemas"]["domain.KeuskupanResponse"];
export type RefParokiResponse = components["schemas"]["domain.ParokiResponse"];
export type SearchKeuskupanRequest =
  components["schemas"]["domain.SearchKeuskupanRequest"];
export type SearchParokiRequest =
  components["schemas"]["domain.SearchParokiRequest"];
