import type { components } from "~/shared/api/schema";

type Schemas = components["schemas"];

export type RoleDescriptor = Schemas["authz.RoleDescriptor"];
export type User = Schemas["domain.UserResponse"];
export type AuthProviders = Schemas["domain.AuthProvidersResponse"];
export type Keuskupan = Schemas["domain.KeuskupanResponse"];
export type Paroki = Schemas["domain.ParokiResponse"];
export type ParokiMember = Schemas["domain.TenantMemberResponse"];
export type AddParokiMemberRequest = Schemas["domain.AddTenantMemberRequest"];
export type UpdateParokiMemberRequest =
  Schemas["domain.UpdateTenantMemberRequest"];
export type SearchParokiMembersRequest =
  Schemas["domain.SearchTenantMembersRequest"];
export type Tenant = Schemas["domain.TenantResponse"];
export type CreateTenantRequest = Schemas["domain.CreateTenantRequest"];
export type SearchTenantsRequest = Schemas["domain.SearchTenantsRequest"];
export type TenantMember = Schemas["domain.TenantMemberResponse"];
export type AddTenantMemberRequest = Schemas["domain.AddTenantMemberRequest"];
export type UpdateTenantMemberRequest =
  Schemas["domain.UpdateTenantMemberRequest"];
export type SearchTenantMembersRequest =
  Schemas["domain.SearchTenantMembersRequest"];
export type Organization = Schemas["domain.OrganizationResponse"];
export type OrgMember = Schemas["domain.OrgMemberResponse"];
export type AddOrgMemberRequest = Schemas["domain.AddOrgMemberRequest"];
export type UpdateOrgMemberRequest = Schemas["domain.UpdateOrgMemberRequest"];
export type SearchOrgMembersRequest = Schemas["domain.SearchOrgMembersRequest"];
export type Lookup = Schemas["domain.LookupResponse"];
export type AuthSession = Schemas["domain.AuthSessionResponse"];
export type RequestOTPRequest = Schemas["domain.RequestOTPRequest"];
export type RequestOTPResponse = Schemas["domain.RequestOTPResponse"];
export type VerifyOTPRequest = Schemas["domain.VerifyOTPRequest"];
export type UpdateMeRequest = Schemas["domain.UpdateMeRequest"];
export type SwitchSessionParokiRequest =
  Schemas["domain.SwitchSessionParokiRequest"];
export type UserSession = Schemas["domain.UserSessionResponse"];
export type SearchSessionsRequest =
  Schemas["github_com_paroki_domus_internal_user_domain.SearchSessionsRequest"];
export type UserAccount = Schemas["domain.UserAccountResponse"];
export type SearchAccountsRequest = Schemas["domain.SearchAccountsRequest"];
export type SearchUsersRequest = Schemas["domain.SearchUsersRequest"];
export type AdminCreateUserRequest = Schemas["domain.AdminCreateUserRequest"];
export type AdminUpdateUserRequest = Schemas["domain.AdminUpdateUserRequest"];
export type LinkAccountOTPRequest = Schemas["domain.LinkAccountOTPRequest"];
export type VerifyLinkAccountRequest =
  Schemas["domain.VerifyLinkAccountRequest"];
export type TelegramLinkTokenResponse =
  Schemas["domain.TelegramLinkTokenResponse"];
export type UserToken = Schemas["domain.UserTokenResponse"];
export type CreateUserTokenRequest = Schemas["domain.CreateUserTokenRequest"];
export type CreateUserTokenResponse = Schemas["domain.CreateUserTokenResponse"];
export type SearchTokensRequest = Schemas["domain.SearchTokensRequest"];
export type VAPIDPublicKeyResponse = Schemas["domain.VAPIDPublicKeyResponse"];
export type SubscribePushRequest = Schemas["domain.SubscribePushRequest"];
export type UnsubscribePushRequest = Schemas["domain.UnsubscribePushRequest"];

export type ExtractedKTP = Schemas["domain.ExtractedKTP"];
export type ExtractedKK = Schemas["domain.ExtractedKK"];
export type ExtractedKKMember = Schemas["domain.ExtractedKKMember"];
export type IdentityExtraction = Schemas["domain.IdentityExtraction"];
export type VerifyExtractResponse = Schemas["domain.VerifyExtractResponse"];
export type VerifyConfirmResult = Schemas["domain.VerifyConfirmResult"];
export type SelfUmatProfile = Schemas["domain.SelfUmatProfile"];
export type SelfUmatInfo = Schemas["domain.SelfUmatInfo"];
export type SelfKeluargaInfo = Schemas["domain.SelfKeluargaInfo"];
export type SelfDokumenMeta = Schemas["domain.SelfDokumenMeta"];
export type WilayahOption = Schemas["domain.TenantWilayahResponse"];
export type LingkunganOption = Schemas["domain.TenantLingkunganResponse"];
