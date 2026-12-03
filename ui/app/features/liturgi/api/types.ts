import type { components } from "~/shared/api/schema";

type Schemas = components["schemas"];

export type LiturgiBidang = Schemas["domain.LiturgiBidangResponse"];
export type UpdateLiturgiBidangRequest =
  Schemas["domain.UpdateLiturgiBidangRequest"];

export type LiturgiJadwal = Schemas["domain.LiturgiJadwalResponse"];
export type LiturgiPetugas = Schemas["domain.LiturgiPetugasResponse"];
export type LiturgiPetugasMemberConfirmation =
  Schemas["domain.LiturgiPetugasMemberConfirmationResponse"];
export type LiturgiLagu = Schemas["domain.LiturgiLaguResponse"];
export type LiturgiRSVP = Schemas["domain.LiturgiRSVPResponse"];
export type LiturgiRSVPSummary = Schemas["domain.LiturgiRSVPSummaryResponse"];

export type SearchLiturgiJadwalRequest =
  Schemas["domain.SearchLiturgiJadwalRequest"];
export type LiturgiJadwalSearchFilter =
  Schemas["domain.LiturgiJadwalSearchFilter"];
export type CreateLiturgiJadwalRequest =
  Schemas["domain.CreateLiturgiJadwalRequest"];
export type UpdateLiturgiJadwalRequest =
  Schemas["domain.UpdateLiturgiJadwalRequest"];

export type CreateLiturgiPetugasRequest =
  Schemas["domain.CreateLiturgiPetugasRequest"];
export type UpdateLiturgiPetugasRequest =
  Schemas["domain.UpdateLiturgiPetugasRequest"];
export type RespondLiturgiPetugasRequest =
  Schemas["domain.RespondLiturgiPetugasRequest"];
export type RespondLiturgiPetugasMemberRequest =
  Schemas["domain.RespondLiturgiPetugasMemberRequest"];
export type ApproveLiturgiPenggantiRequest =
  Schemas["domain.ApproveLiturgiPenggantiRequest"];

export type CreateLiturgiLaguRequest =
  Schemas["domain.CreateLiturgiLaguRequest"];
export type UpdateLiturgiLaguRequest =
  Schemas["domain.UpdateLiturgiLaguRequest"];

export type UpsertEventRSVPRequest = Schemas["domain.UpsertEventRSVPRequest"];

export type Paroki = Schemas["domain.ParokiResponse"];
export type ParokiMember = Schemas["domain.TenantMemberResponse"];
export type Organization = Schemas["domain.OrganizationResponse"];
export type Lookup = Schemas["domain.LookupResponse"];

export type CantusItem = Schemas["domain.CantusResponse"];
export type SearchCantusRequest = Schemas["domain.SearchCantusRequest"];
