package org_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/organization"
	"github.com/paroki/domus/ent/orginvite"
	"github.com/paroki/domus/ent/orgmember"
	"github.com/paroki/domus/ent/orgnotificationlog"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/liturgi"
	"github.com/paroki/domus/internal/org"
	"github.com/paroki/domus/internal/org/domain"
	orgrepo "github.com/paroki/domus/internal/org/repo"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/ref"
	refdomain "github.com/paroki/domus/internal/ref/domain"
	"github.com/paroki/domus/internal/tenant"
	tenantdomain "github.com/paroki/domus/internal/tenant/domain"
	"github.com/paroki/domus/internal/umat"
	umatdomain "github.com/paroki/domus/internal/umat/domain"
	"github.com/paroki/domus/internal/user"
	userdomain "github.com/paroki/domus/internal/user/domain"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/suite"
)

type stubOTPSender struct {
	lastCode string
}

func (s *stubOTPSender) SendOTP(_ context.Context, _, _, code string) error {
	s.lastCode = code
	return nil
}

type OrgFeatureSuite struct {
	testutil.ApiTestSuite[any]
	client        *ent.Client
	enforcer      *authz.Enforcer
	sender        *stubOTPSender
	userFeature   *user.Feature
	refFeature    *ref.Feature
	tenantFeature *tenant.Feature
	umatFeature   *umat.Feature
	orgFeature    *org.Feature
}

func TestOrgFeatureSuite(t *testing.T) {
	suite.Run(t, new(OrgFeatureSuite))
}

func (s *OrgFeatureSuite) SetupTest() {
	s.ApiTestSuite.SetupTest()
	s.client = testutil.NewEntClient(s.T())
	enforcer, err := authz.NewEnforcer(s.client)
	s.Require().NoError(err)
	s.enforcer = enforcer
	s.sender = &stubOTPSender{}

	userCfg := user.Config{
		SuperAdminEmail: "super@paroki.org",
		SuperAdminName:  "Super Admin",
		OTPTTL:          5 * time.Minute,
		OTPMaxAttempts:  5,
		OTPCooldown:     60 * time.Second,
		SessionTTL:      24 * time.Hour,
		CookieName:      "domus_session",
	}
	orgCfg := org.Config{
		InviteDefaultTTL: 24 * time.Hour,
		InviteMaxTTL:     168 * time.Hour,
	}

	cipher, err := crypt.New("test-secret-key-at-least-32-bytes!!")
	s.Require().NoError(err)

	s.userFeature = user.New(s.client, s.enforcer, userCfg, slog.New(slog.DiscardHandler), user.WithOTPSender(s.sender))
	s.refFeature = ref.New(s.client, s.enforcer, s.userFeature)
	s.tenantFeature = tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)
	s.umatFeature = umat.New(s.client, s.enforcer, s.userFeature, s.refFeature, cipher, umat.WithTenant(s.tenantFeature))
	s.orgFeature = org.New(s.client, s.enforcer, s.userFeature, s.refFeature, orgCfg, org.WithUmat(s.umatFeature), org.WithTenant(s.tenantFeature))
	eventFeature := event.New(s.client, s.enforcer, s.userFeature, s.orgFeature, event.Config{})
	liturgiFeature := liturgi.New(s.client, s.enforcer, s.userFeature, s.orgFeature, eventFeature)
	s.orgFeature.RegisterInUseChecker(eventFeature.IsOrgInUse)
	s.orgFeature.RegisterInUseChecker(liturgiFeature.IsOrgInUse)
	s.userFeature.SetInviteJoiner(s.orgFeature)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, s.tenantFeature, s.umatFeature, s.orgFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.WithFeatures(s.userFeature, s.refFeature, s.tenantFeature, s.umatFeature, s.orgFeature)
}

func (s *OrgFeatureSuite) loginViaOTP(email string) {
	s.ClearCookies()
	s.Request("/api/auth/otp", http.MethodPost, userdomain.RequestOTPRequest{Email: email})
	s.OK()
	s.Request("/api/auth/otp/verify", http.MethodPost, userdomain.VerifyOTPRequest{
		Email: email,
		Code:  s.sender.lastCode,
	})
	s.OK()
	s.Cookies = s.HttpResponse.Cookies()
}

func (s *OrgFeatureSuite) seedParokiWithAdmin(parokiAdminEmail string) (parokiID, wilayahID, lingkunganID, parokiAdminUserID uuid.UUID) {
	s.loginViaOTP("super@paroki.org")

	s.Request("/api/ref/keuskupan", http.MethodPost, refdomain.CreateKeuskupanRequest{
		Kode: 1,
		Slug: "kaj",
		Nama: "Keuskupan Agung Jakarta",
	})
	s.Created()
	keuskupan := testutil.DecodeAs[refdomain.KeuskupanResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, refdomain.CreateParokiRequest{
		KeuskupanID: keuskupan.ID,
		Kode:        1,
		Slug:        "p-kaj-01",
		Nama:        "Paroki Katedral",
	})
	s.Created()
	paroki := testutil.DecodeAs[refdomain.ParokiResponse](s).Data
	parokiID = paroki.ID

	s.Request("/api/tenant/tenants", http.MethodPost, tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: keuskupan.ID,
		ParokiID:    &parokiID,
	})
	s.Created()
	pTenant := testutil.DecodeAs[tenantdomain.TenantResponse](s).Data

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", pTenant.ID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: parokiAdminEmail,
		Name:  "Paroki Admin",
		Role:  "admin",
	})
	s.Created()
	pm := testutil.DecodeAs[tenantdomain.TenantMemberResponse](s).Data
	parokiAdminUserID = pm.UserID

	s.loginViaOTP(parokiAdminEmail)

	s.Request("/api/tenant/wilayah", http.MethodPost, tenantdomain.TenantCreateWilayahRequest{
		Kode: 1,
		Slug: "wil-01",
		Nama: "Wilayah 1",
	})
	s.Created()
	wilayahID = testutil.DecodeAs[tenantdomain.TenantWilayahResponse](s).Data.ID

	s.Request("/api/tenant/lingkungan", http.MethodPost, tenantdomain.TenantCreateLingkunganRequest{
		WilayahID: wilayahID,
		Kode:      1,
		Slug:      "ling-01",
		Nama:      "Lingkungan 1",
	})
	s.Created()
	lingkunganID = testutil.DecodeAs[tenantdomain.TenantLingkunganResponse](s).Data.ID

	return parokiID, wilayahID, lingkunganID, parokiAdminUserID
}

func (s *OrgFeatureSuite) TestOrgCRUD_SearchGetUpdateDeleteAndReactivation() {
	parokiID, wilayahID, lingkunganID, _ := s.seedParokiWithAdmin("padmin@paroki.org")

	// Regular paroki member (not tenant:paroki-admin) cannot create org.
	plainUser, err := s.userFeature.EnsureUser(context.Background(), "plain@paroki.org", "Plain User", "", "email", "plain@paroki.org")
	s.Require().NoError(err)
	_, err = s.tenantFeature.EnsureParokiTenantMember(context.Background(), parokiID, plainUser.ID)
	s.Require().NoError(err)
	s.loginViaOTP("plain@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Code: 1,
		Slug: "sec-1",
		Name: "Seksi 1",
	})
	s.Forbidden()
	s.Equal("ORG_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Paroki admin creates parent org with initialAdminEmail onboarding.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis:             "struktural",
		Code:              1,
		Slug:              "  DPP-01  ",
		Name:              "Dewan Pastoral Paroki",
		WilayahID:         &wilayahID,
		LingkunganID:      &lingkunganID,
		InitialAdminEmail: "orgadmin@paroki.org",
		InitialAdminName:  "Org Admin",
	})
	s.Created()
	parent := testutil.DecodeAs[domain.OrganizationResponse](s).Data
	s.Equal(1, parent.Code)
	s.Equal("dpp-01", parent.Slug)
	s.Equal("struktural", parent.Jenis)
	s.Nil(parent.MyRole)

	// Duplicate active code returns 409 ORG_CODE_CONFLICT.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Code: 1,
		Slug: "dpp-01-dup",
		Name: "Dup",
	})
	s.Conflict()
	s.Equal("ORG_CODE_CONFLICT", s.GetErrorResponse().Error.Code)

	// Duplicate active slug returns 409 ORG_SLUG_CONFLICT.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Code: 99,
		Slug: "dpp-01",
		Name: "Dup Slug",
	})
	s.Conflict()
	s.Equal("ORG_SLUG_CONFLICT", s.GetErrorResponse().Error.Code)

	// Create child org under parent.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		ParentID: &parent.ID,
		Jenis:    "komunitas",
		Code:     2,
		Slug:     "sek-lit",
		Name:     "Seksi Liturgi",
	})
	s.Created()
	child := testutil.DecodeAs[domain.OrganizationResponse](s).Data
	s.Require().NotNil(child.ParentID)
	s.Equal(parent.ID, *child.ParentID)

	// Deleting parent with active child returns 409 ORG_IN_USE.
	s.Request(fmt.Sprintf("/api/orgs/%s", parent.ID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("ORG_IN_USE", s.GetErrorResponse().Error.Code)

	// org:admin (not parish-admin) can GET (with myRole="admin"), PATCH, and search with myOrgsOnly=true.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s", parent.ID), http.MethodGet, nil)
	s.OK()
	gotParent := testutil.DecodeAs[domain.OrganizationResponse](s).Data
	s.Require().NotNil(gotParent.MyRole)
	s.Equal("admin", *gotParent.MyRole)

	newName := "DPP Inti"
	s.Request(fmt.Sprintf("/api/orgs/%s", parent.ID), http.MethodPatch, domain.UpdateOrganizationRequest{
		Name: &newName,
	})
	s.OK()
	s.Equal("DPP Inti", testutil.DecodeAs[domain.OrganizationResponse](s).Data.Name)

	myOnly := true
	s.Request("/api/orgs/search", http.MethodPost, domain.SearchOrganizationsRequest{
		Filter: &domain.OrganizationSearchFilter{MyOrgsOnly: &myOnly},
	})
	s.OK()
	searchRes := testutil.DecodeAs[[]domain.OrganizationResponse](s).Data
	s.Len(searchRes, 1)
	s.Equal(parent.ID, searchRes[0].ID)

	// Parish admin deletes child then parent -> 204, then reactivates code "sek-lit".
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s", child.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Request(fmt.Sprintf("/api/orgs/%s", parent.ID), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis: "komunitas",
		Code:  2,
		Slug:  "sek-lit",
		Name:  "Seksi Liturgi Baru",
	})
	s.Created()
	reactivated := testutil.DecodeAs[domain.OrganizationResponse](s).Data
	s.Equal(child.ID, reactivated.ID)
	s.Equal("Seksi Liturgi Baru", reactivated.Name)
}

func (s *OrgFeatureSuite) TestOrgMemberCRUD_LeastPrivilegeCasbinAndLastAdminGuard() {
	parokiID, _, _, parokiAdminID := s.seedParokiWithAdmin("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Create org without initial admin.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis: "komunitas",
		Code:  1,
		Slug:  "sek-kom",
		Name:  "Seksi Komsos",
	})
	s.Created()
	orgRow := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	// Parish admin is NOT an org member yet -> cannot view roster (403 ORG_FORBIDDEN).
	s.Request(fmt.Sprintf("/api/orgs/%s/members/search", orgRow.ID), http.MethodPost, domain.SearchOrgMembersRequest{})
	s.Forbidden()
	s.Equal("ORG_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Parish admin cannot appoint "member" without being org:admin (403 ORG_FORBIDDEN).
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgRow.ID), http.MethodPost, domain.AddOrgMemberRequest{
		Email: "member1@paroki.org",
		Name:  "Member 1",
		Role:  "member",
	})
	s.Forbidden()
	s.Equal("ORG_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Parish admin self-assigns as org:admin -> 201.
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgRow.ID), http.MethodPost, domain.AddOrgMemberRequest{
		UserID: &parokiAdminID,
		Role:   "admin",
	})
	s.Created()

	// Duplicate add by org:admin returns 409 ORG_MEMBER_ALREADY_EXISTS.
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgRow.ID), http.MethodPost, domain.AddOrgMemberRequest{
		UserID: &parokiAdminID,
		Role:   "admin",
	})
	s.Conflict()
	s.Equal("ORG_MEMBER_ALREADY_EXISTS", s.GetErrorResponse().Error.Code)

	// Now parish admin IS org:admin -> can search roster and onboard a member with existing user name preservation.
	_, err := s.userFeature.EnsureUser(context.Background(), "member1@paroki.org", "Original Name", "", "email", "member1@paroki.org")
	s.Require().NoError(err)

	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgRow.ID), http.MethodPost, domain.AddOrgMemberRequest{
		Email: "member1@paroki.org",
		Name:  "Ignored Override Name",
		Role:  "member",
	})
	s.Created()
	mem1 := testutil.DecodeAs[domain.OrgMemberResponse](s).Data
	s.Equal("Original Name", mem1.Name)
	s.Equal("member", mem1.Role)

	s.Request(fmt.Sprintf("/api/orgs/%s/members/search", orgRow.ID), http.MethodPost, domain.SearchOrgMembersRequest{
		Q: "Original",
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.OrgMemberResponse](s).Data, 1)

	// Last admin guard on PATCH (demote or deactivate) and DELETE.
	memberRole := "member"
	s.Request(fmt.Sprintf("/api/orgs/%s/members/%s", orgRow.ID, parokiAdminID), http.MethodPatch, domain.UpdateOrgMemberRequest{
		Role: &memberRole,
	})
	s.Conflict()
	s.Equal("ORG_LAST_ADMIN_REQUIRED", s.GetErrorResponse().Error.Code)

	inactiveStatus := "inactive"
	s.Request(fmt.Sprintf("/api/orgs/%s/members/%s", orgRow.ID, parokiAdminID), http.MethodPatch, domain.UpdateOrgMemberRequest{
		Status: &inactiveStatus,
	})
	s.Conflict()
	s.Equal("ORG_LAST_ADMIN_REQUIRED", s.GetErrorResponse().Error.Code)

	s.Request(fmt.Sprintf("/api/orgs/%s/members/%s", orgRow.ID, parokiAdminID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("ORG_LAST_ADMIN_REQUIRED", s.GetErrorResponse().Error.Code)

	// Set member1 inactive -> Casbin roles revoked.
	s.Request(fmt.Sprintf("/api/orgs/%s/members/%s", orgRow.ID, mem1.UserID), http.MethodPatch, domain.UpdateOrgMemberRequest{
		Status: &inactiveStatus,
	})
	s.OK()
	updatedMem1 := testutil.DecodeAs[domain.OrgMemberResponse](s).Data
	s.Equal("inactive", updatedMem1.Status)

	hasMemRole, err := s.enforcer.HasRoleInDomain(authz.UserSubject(mem1.UserID), org.RoleMember, authz.OrgDomain(orgRow.ID))
	s.Require().NoError(err)
	s.False(hasMemRole)

	// Reactivate member1 and test self-leave.
	activeStatus := "active"
	s.Request(fmt.Sprintf("/api/orgs/%s/members/%s", orgRow.ID, mem1.UserID), http.MethodPatch, domain.UpdateOrgMemberRequest{
		Status: &activeStatus,
	})
	s.OK()

	s.loginViaOTP("member1@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/members/%s", orgRow.ID, mem1.UserID), http.MethodDelete, nil)
	s.NoContent()
}

func (s *OrgFeatureSuite) TestOrgFacadeHelpersAndRefDeleteGuards() {
	parokiID, wilayahID, lingkunganID, parokiAdminID := s.seedParokiWithAdmin("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis:              "komunitas",
		Code:               1,
		Slug:               "org-ling-01",
		Name:               "Pengurus Lingkungan 1",
		WilayahID:          &wilayahID,
		LingkunganID:       &lingkunganID,
		InitialAdminUserID: &parokiAdminID,
	})
	s.Created()
	orgRow := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	ctx := context.Background()
	got, err := s.orgFeature.GetOrganization(ctx, parokiID, orgRow.ID)
	s.Require().NoError(err)
	s.Equal(orgRow.ID, got.ID)

	isMem, err := s.orgFeature.IsMember(ctx, orgRow.ID, parokiAdminID)
	s.Require().NoError(err)
	s.True(isMem)

	isAdm, err := s.orgFeature.IsAdmin(ctx, orgRow.ID, parokiAdminID)
	s.Require().NoError(err)
	s.True(isAdm)

	list, err := s.orgFeature.ListUserOrgs(ctx, parokiID, parokiAdminID)
	s.Require().NoError(err)
	s.Len(list, 1)
	s.Equal(orgRow.ID, list[0].ID)

	// Lingkungan & Wilayah cannot be deleted while referenced by non-deleted Organization.
	s.Request(fmt.Sprintf("/api/tenant/lingkungan/%s", lingkunganID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("TENANT_IN_USE", s.GetErrorResponse().Error.Code)

	s.Request(fmt.Sprintf("/api/tenant/wilayah/%s", wilayahID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("TENANT_IN_USE", s.GetErrorResponse().Error.Code)
}

type stubOAuthProvider struct {
	info userdomain.OAuthUserInfo
}

func (p *stubOAuthProvider) Name() string { return "stub" }

func (p *stubOAuthProvider) AuthCodeURL(state, redirectURI string) string {
	return fmt.Sprintf("https://stub.example/auth?state=%s&redirect_uri=%s", url.QueryEscape(state), url.QueryEscape(redirectURI))
}

func (p *stubOAuthProvider) Exchange(_ context.Context, _, _ string) (userdomain.OAuthUserInfo, error) {
	return p.info, nil
}

func (s *OrgFeatureSuite) TestOrgInvites_LifecycleRedeemAndGuestOnboarding() {
	parokiID, _, _, parokiAdminID := s.seedParokiWithAdmin("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Create org with separate initial org:admin.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "sek-omk",
		Name:              "Seksi OMK",
		InitialAdminEmail: "omkadmin@paroki.org",
		InitialAdminName:  "OMK Admin",
	})
	s.Created()
	orgRow := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	// Non-member ref:parish-admin CANNOT create, search, or revoke invites (403 ORG_FORBIDDEN).
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgRow.ID), http.MethodPost, domain.CreateOrgInviteRequest{})
	s.Forbidden()
	s.Equal("ORG_FORBIDDEN", s.GetErrorResponse().Error.Code)

	s.Request(fmt.Sprintf("/api/orgs/%s/invites/search", orgRow.ID), http.MethodPost, domain.SearchOrgInvitesRequest{})
	s.Forbidden()
	s.Equal("ORG_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Login as org:admin.
	s.loginViaOTP("omkadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// TTL exceeding InviteMaxTTL (168h) returns 422 VALIDATION_ERROR.
	tooLongTTL := 169 * 3600
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgRow.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		TTLSeconds: &tooLongTTL,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// Create single-use member invite.
	maxOne := 1
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgRow.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Role:    "member",
		MaxUses: &maxOne,
	})
	s.Created()
	inv1 := testutil.DecodeAs[domain.OrgInviteResponse](s).Data
	s.Len(inv1.Code, 8)
	s.Regexp(`^[a-z0-9]{8}$`, inv1.Code)
	s.Equal("member", inv1.Role)
	s.Equal(0, inv1.UsedCount)

	// Create revocable invite & revoke it.
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgRow.ID), http.MethodPost, domain.CreateOrgInviteRequest{})
	s.Created()
	invRevoked := testutil.DecodeAs[domain.OrgInviteResponse](s).Data
	s.Request(fmt.Sprintf("/api/orgs/%s/invites/%s", orgRow.ID, invRevoked.ID), http.MethodDelete, nil)
	s.NoContent()

	// Search invites filtered by status.
	s.Request(fmt.Sprintf("/api/orgs/%s/invites/search", orgRow.ID), http.MethodPost, domain.SearchOrgInvitesRequest{
		Filter: &domain.OrgInviteSearchFilter{Status: "active"},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.OrgInviteResponse](s).Data, 1)

	// Public preview works without auth for active and revoked invites.
	s.ClearCookies()
	s.SetHeader("X-Paroki-Id", "")
	s.Request(fmt.Sprintf("/api/orgs/invites/%s", invRevoked.Code), http.MethodGet, nil)
	s.OK()
	revPreview := testutil.DecodeAs[domain.OrgInvitePreviewResponse](s).Data
	s.False(revPreview.Valid)
	s.Equal("revoked", revPreview.Status)

	s.Request(fmt.Sprintf("/api/orgs/invites/%s", inv1.Code), http.MethodGet, nil)
	s.OK()
	actPreview := testutil.DecodeAs[domain.OrgInvitePreviewResponse](s).Data
	s.True(actPreview.Valid)
	s.Equal("active", actPreview.Status)
	s.Equal(orgRow.ID, actPreview.OrgID)
	s.Equal(parokiID, actPreview.ParokiID)

	// Unauthenticated guest OTP onboarding with inv1 (unregistered user).
	s.Request("/api/auth/otp", http.MethodPost, userdomain.RequestOTPRequest{
		Email:      "guest1@paroki.org",
		InviteCode: inv1.Code,
	})
	s.OK()
	s.Request("/api/auth/otp/verify", http.MethodPost, userdomain.VerifyOTPRequest{
		Email:      "guest1@paroki.org",
		Code:       s.sender.lastCode,
		InviteCode: inv1.Code,
		Name:       "Guest Satu",
	})
	s.OK()
	otpSess := testutil.DecodeAs[userdomain.AuthSessionResponse](s).Data
	s.Require().NotNil(otpSess.ActiveParokiID)
	s.Equal(parokiID, *otpSess.ActiveParokiID)
	s.Cookies = s.HttpResponse.Cookies()

	// Second user trying to redeem exhausted inv1 gets 409 ORG_INVITE_MAX_USES_REACHED.
	s.loginViaOTP("padmin@paroki.org")
	s.Request(fmt.Sprintf("/api/orgs/invites/%s/redeem", inv1.Code), http.MethodPost, nil)
	s.Conflict()
	s.Equal("ORG_INVITE_MAX_USES_REACHED", s.GetErrorResponse().Error.Code)

	// Preview of inv1 now shows exhausted & valid=false.
	s.ClearCookies()
	s.Request(fmt.Sprintf("/api/orgs/invites/%s", inv1.Code), http.MethodGet, nil)
	s.OK()
	exhPreview := testutil.DecodeAs[domain.OrgInvitePreviewResponse](s).Data
	s.False(exhPreview.Valid)
	s.Equal("exhausted", exhPreview.Status)

	// Idempotent redeem by an already-active member does NOT increment used_count.
	s.loginViaOTP("omkadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	maxTwo := 2
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgRow.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Role:    "member",
		MaxUses: &maxTwo,
	})
	s.Created()
	invMulti := testutil.DecodeAs[domain.OrgInviteResponse](s).Data

	s.loginViaOTP("guest1@paroki.org")
	s.Request(fmt.Sprintf("/api/orgs/invites/%s/redeem", invMulti.Code), http.MethodPost, nil)
	s.OK()
	redeemRes := testutil.DecodeAs[domain.RedeemOrgInviteResponse](s).Data
	s.Equal(parokiID, redeemRes.ParokiID)
	s.Equal("member", redeemRes.Membership.Role)

	s.loginViaOTP("omkadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/invites/search", orgRow.ID), http.MethodPost, domain.SearchOrgInvitesRequest{})
	s.OK()
	for _, it := range testutil.DecodeAs[[]domain.OrgInviteResponse](s).Data {
		if it.ID == invMulti.ID {
			s.Equal(0, it.UsedCount)
		}
	}

	// Expired invite returns 410 ORG_INVITE_EXPIRED.
	expiredInv, err := s.client.OrgInvite.Create().
		SetParokiID(parokiID).
		SetOrgID(orgRow.ID).
		SetCode("expired12345").
		SetRole(orginvite.RoleMember).
		SetExpiresAt(time.Now().UTC().Add(-1 * time.Hour)).
		SetCreatedBy(parokiAdminID).
		Save(context.Background())
	s.Require().NoError(err)

	s.Request("/api/auth/otp", http.MethodPost, userdomain.RequestOTPRequest{
		Email:      "guest2@paroki.org",
		InviteCode: expiredInv.Code,
	})
	s.Equal(http.StatusGone, s.HttpResponse.StatusCode)
	s.Equal("ORG_INVITE_EXPIRED", s.GetErrorResponse().Error.Code)

	// OAuth guest onboarding with inviteCode.
	s.loginViaOTP("omkadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgRow.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Role: "admin",
	})
	s.Created()
	invOAuth := testutil.DecodeAs[domain.OrgInviteResponse](s).Data

	s.userFeature.RegisterOAuthProvider(&stubOAuthProvider{
		info: userdomain.OAuthUserInfo{
			Subject:       "stub-sub-1",
			Email:         "oauthguest@paroki.org",
			EmailVerified: true,
			Name:          "OAuth Guest",
		},
	})

	s.ClearCookies()
	s.SetHeader("X-Paroki-Id", "")
	s.Request(fmt.Sprintf("/api/auth/stub?redirect=/org/join/%s&inviteCode=%s", invOAuth.Code, invOAuth.Code), http.MethodGet, nil)
	s.Equal(http.StatusFound, s.HttpResponse.StatusCode)
	s.Cookies = s.HttpResponse.Cookies()

	var stateVal string
	for _, ck := range s.Cookies {
		if ck.Name == "domus_oauth_state" {
			stateVal = ck.Value
		}
	}
	s.Require().NotEmpty(stateVal)

	s.Request(fmt.Sprintf("/api/auth/stub/callback?code=authcode&state=%s", url.QueryEscape(stateVal)), http.MethodGet, nil)
	s.Equal(http.StatusFound, s.HttpResponse.StatusCode)
	s.Cookies = s.HttpResponse.Cookies()

	// Verify oauthguest is now an active org:admin.
	s.Request("/api/me", http.MethodGet, nil)
	s.OK()
	me := testutil.DecodeAs[userdomain.UserResponse](s).Data
	isAdm, err := s.orgFeature.IsAdmin(context.Background(), orgRow.ID, me.ID)
	s.Require().NoError(err)
	s.True(isAdm)
}

func (s *OrgFeatureSuite) TestIssue94_ReactivationInactiveMemberCycleMaxUsesAndOTPPhone() {
	parokiID, _, _, parokiAdminID := s.seedParokiWithAdmin("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	ctx := context.Background()

	// Pre-create an existing user with a distinct display name.
	existingUser, err := s.userFeature.EnsureUser(ctx, "budi@paroki.org", "Budi Santoso", "", "email", "budi@paroki.org")
	s.Require().NoError(err)

	// Create org with InitialAdminEmail (omitting InitialAdminName) -> preserves Budi's name.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "org-cycle-a",
		Name:              "Org A",
		InitialAdminEmail: "budi@paroki.org",
	})
	s.Created()
	orgA := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	budiAfterCreate, err := s.client.User.Get(ctx, existingUser.ID)
	s.Require().NoError(err)
	s.Equal("Budi Santoso", budiAfterCreate.Name)

	// Demote & deactivate Budi's OrgMember row, then soft-delete Org A.
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgA.ID), http.MethodPost, domain.AddOrgMemberRequest{
		UserID: &parokiAdminID,
		Role:   "admin",
	})
	s.Created()
	memberRole := "member"
	inactiveStatus := "inactive"
	s.Request(fmt.Sprintf("/api/orgs/%s/members/%s", orgA.ID, existingUser.ID), http.MethodPatch, domain.UpdateOrgMemberRequest{
		Role:   &memberRole,
		Status: &inactiveStatus,
	})
	s.OK()
	s.Request(fmt.Sprintf("/api/orgs/%s", orgA.ID), http.MethodDelete, nil)
	s.NoContent()

	// Reactivate Org A with InitialAdminEmail -> existing OrgMember row must become active admin.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "org-cycle-a",
		Name:              "Org A Reactivated",
		InitialAdminEmail: "budi@paroki.org",
	})
	s.Created()
	reactivatedA := testutil.DecodeAs[domain.OrganizationResponse](s).Data
	s.Equal(orgA.ID, reactivatedA.ID)

	budiMember, err := s.client.OrgMember.Query().
		Where(orgmember.OrgIDEQ(orgA.ID), orgmember.UserIDEQ(existingUser.ID)).
		Only(ctx)
	s.Require().NoError(err)
	s.Equal(orgmember.RoleAdmin, budiMember.Role)
	s.Equal(orgmember.StatusActive, budiMember.Status)

	// Add a member, deactivate them, then re-add via Email (no Name) -> reactivates & preserves name.
	memUser, err := s.userFeature.EnsureUser(ctx, "siti@paroki.org", "Siti Rahayu", "", "email", "siti@paroki.org")
	s.Require().NoError(err)
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgA.ID), http.MethodPost, domain.AddOrgMemberRequest{
		UserID: &memUser.ID,
		Role:   "member",
	})
	s.Created()
	s.Request(fmt.Sprintf("/api/orgs/%s/members/%s", orgA.ID, memUser.ID), http.MethodPatch, domain.UpdateOrgMemberRequest{
		Status: &inactiveStatus,
	})
	s.OK()

	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgA.ID), http.MethodPost, domain.AddOrgMemberRequest{
		Email: "siti@paroki.org",
		Role:  "member",
	})
	s.Created()
	readded := testutil.DecodeAs[domain.OrgMemberResponse](s).Data
	s.Equal("active", readded.Status)
	sitiAfter, err := s.client.User.Get(ctx, memUser.ID)
	s.Require().NoError(err)
	s.Equal("Siti Rahayu", sitiAfter.Name)

	// Cyclic parentId rejection: A -> B -> C, then patching A.parentId = C fails with 422 INVALID_PARENT.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis:    "komunitas",
		Code:     2,
		Slug:     "org-cycle-b",
		Name:     "Org B",
		ParentID: &orgA.ID,
	})
	s.Created()
	orgB := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis:    "komunitas",
		Code:     3,
		Slug:     "org-cycle-c",
		Name:     "Org C",
		ParentID: &orgB.ID,
	})
	s.Created()
	orgC := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	s.Request(fmt.Sprintf("/api/orgs/%s", orgA.ID), http.MethodPatch, domain.UpdateOrganizationRequest{
		ParentID: &orgC.ID,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// Atomic IncrementOrgInviteUsedCount max_uses boundary check.
	maxOne := 1
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgA.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Role:    "member",
		MaxUses: &maxOne,
	})
	s.Created()
	inv := testutil.DecodeAs[domain.OrgInviteResponse](s).Data

	r := orgrepo.New(s.client)
	s.Require().NoError(r.IncrementOrgInviteUsedCount(ctx, inv.ID, &maxOne))
	err = r.IncrementOrgInviteUsedCount(ctx, inv.ID, &maxOne)
	s.Require().ErrorIs(err, domain.ErrInviteMaxUsesReached)

	// VerifyOTP guest invite onboarding normalizes and validates req.Phone.
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgA.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Role: "member",
	})
	s.Created()
	openInv := testutil.DecodeAs[domain.OrgInviteResponse](s).Data

	s.ClearCookies()
	s.SetHeader("X-Paroki-Id", "")
	s.Request("/api/auth/otp", http.MethodPost, userdomain.RequestOTPRequest{
		Email:      "phoneguest@paroki.org",
		InviteCode: openInv.Code,
	})
	s.OK()

	badPhone := "not-a-phone"
	s.Request("/api/auth/otp/verify", http.MethodPost, userdomain.VerifyOTPRequest{
		Email:      "phoneguest@paroki.org",
		Code:       s.sender.lastCode,
		InviteCode: openInv.Code,
		Name:       "Phone Guest",
		Phone:      &badPhone,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	localPhone := "081234567890"
	s.Request("/api/auth/otp/verify", http.MethodPost, userdomain.VerifyOTPRequest{
		Email:      "phoneguest@paroki.org",
		Code:       s.sender.lastCode,
		InviteCode: openInv.Code,
		Name:       "Phone Guest",
		Phone:      &localPhone,
	})
	s.OK()
	sess := testutil.DecodeAs[userdomain.AuthSessionResponse](s).Data
	s.Require().NotNil(sess.User.Phone)
	s.Equal("+6281234567890", *sess.User.Phone)
}

func (s *OrgFeatureSuite) TestDeleteOrganization_InUseWithEvent() {
	parokiID, _, _, parokiAdminID := s.seedParokiWithAdmin("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis: "komunitas",
		Code:  1,
		Slug:  "sek-evt",
		Name:  "Seksi Acara",
	})
	s.Created()
	orgRow := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	ctx := context.Background()
	startAt := time.Now().UTC().Add(24 * time.Hour)
	ev, err := s.client.Event.Create().
		SetParokiID(parokiID).
		SetOrgID(orgRow.ID).
		SetCreatedBy(parokiAdminID).
		SetTitle("Rapat Persiapan").
		SetStartAt(startAt).
		SetEndAt(startAt.Add(time.Hour)).
		Save(ctx)
	s.Require().NoError(err)

	// Active Event blocks organization deletion with 409 ORG_IN_USE.
	s.Request(fmt.Sprintf("/api/orgs/%s", orgRow.ID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("ORG_IN_USE", s.GetErrorResponse().Error.Code)

	// Soft-deleted Event does not block organization deletion.
	err = s.client.Event.UpdateOneID(ev.ID).
		SetDeletedAt(time.Now().UTC()).
		Exec(ctx)
	s.Require().NoError(err)

	// Active LiturgiBidang referencing orgRow.ID blocks deletion with 409 ORG_IN_USE.
	bidangRow, err := s.client.LiturgiBidang.Create().
		SetParokiID(parokiID).
		SetRole("kor").
		SetOrgID(orgRow.ID).
		Save(ctx)
	s.Require().NoError(err)

	s.Request(fmt.Sprintf("/api/orgs/%s", orgRow.ID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("ORG_IN_USE", s.GetErrorResponse().Error.Code)

	err = s.client.LiturgiBidang.DeleteOneID(bidangRow.ID).Exec(ctx)
	s.Require().NoError(err)

	// Active LiturgiPetugas referencing orgRow.ID on a non-deleted Event blocks deletion with 409 ORG_IN_USE.
	parishEv, err := s.client.Event.Create().
		SetParokiID(parokiID).
		SetCreatedBy(parokiAdminID).
		SetTitle("Misa Paroki").
		SetStartAt(startAt).
		SetEndAt(startAt.Add(time.Hour)).
		Save(ctx)
	s.Require().NoError(err)
	petugasRow, err := s.client.LiturgiPetugas.Create().
		SetParokiID(parokiID).
		SetEventID(parishEv.ID).
		SetRole("kor").
		SetOrgID(orgRow.ID).
		SetName(orgRow.Name).
		Save(ctx)
	s.Require().NoError(err)

	s.Request(fmt.Sprintf("/api/orgs/%s", orgRow.ID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("ORG_IN_USE", s.GetErrorResponse().Error.Code)

	err = s.client.LiturgiPetugas.DeleteOneID(petugasRow.ID).Exec(ctx)
	s.Require().NoError(err)

	s.Request(fmt.Sprintf("/api/orgs/%s", orgRow.ID), http.MethodDelete, nil)
	s.NoContent()
}

func (s *OrgFeatureSuite) TestOrgJabatan_Hierarchy_Cycle_AutoSync_Rangkap_AndInUseGuards() {
	ctx := context.Background()
	parokiID, _, _, _ := s.seedParokiWithAdmin("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Create org with org:admin.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "sek-komsos",
		Name:              "Seksi Komsos",
		InitialAdminEmail: "komsosadmin@paroki.org",
		InitialAdminName:  "Komsos Admin",
	})
	s.Created()
	orgRow := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	// Create two periods.
	s.loginViaOTP("komsosadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/periode", orgRow.ID), http.MethodPost, domain.CreateOrgPeriodeRequest{
		Kode:           "2025-2027",
		Nama:           "Periode 2025-2027",
		TanggalMulai:   "2025-01-01",
		TanggalSelesai: "2027-12-31",
		IsCurrent:      true,
	})
	s.Created()
	p1 := testutil.DecodeAs[domain.OrgPeriodeResponse](s).Data

	s.Request(fmt.Sprintf("/api/orgs/%s/periode", orgRow.ID), http.MethodPost, domain.CreateOrgPeriodeRequest{
		Kode:           "2028-2030",
		Nama:           "Periode 2028-2030",
		TanggalMulai:   "2028-01-01",
		TanggalSelesai: "2030-12-31",
	})
	s.Created()
	p2 := testutil.DecodeAs[domain.OrgPeriodeResponse](s).Data

	// Seed users + umat records for auto-sync & conflict tests.
	u1, err := s.userFeature.EnsureUser(ctx, "u1@paroki.org", "User Satu", "", "email", "u1@paroki.org")
	s.Require().NoError(err)
	_, err = s.tenantFeature.EnsureParokiTenantMember(ctx, parokiID, u1.ID)
	s.Require().NoError(err)
	u2, err := s.userFeature.EnsureUser(ctx, "u2@paroki.org", "User Dua", "", "email", "u2@paroki.org")
	s.Require().NoError(err)
	_, err = s.tenantFeature.EnsureParokiTenantMember(ctx, parokiID, u2.ID)
	s.Require().NoError(err)
	outsider, err := s.userFeature.EnsureUser(ctx, "outsider@paroki.org", "Outsider", "", "email", "outsider@paroki.org")
	s.Require().NoError(err)
	_, err = s.tenantFeature.EnsureParokiTenantMember(ctx, parokiID, outsider.ID)
	s.Require().NoError(err)

	// Add u2 as org:member for RBAC checks.
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgRow.ID), http.MethodPost, domain.AddOrgMemberRequest{
		UserID: &u2.ID,
		Role:   "member",
	})
	s.Created()

	// Create Umat records as tenant:paroki-admin (who also has umat:admin? assign umat:admin to padmin).
	pAdminUser, err := s.userFeature.EnsureUser(ctx, "padmin@paroki.org", "Paroki Admin", "", "email", "padmin@paroki.org")
	s.Require().NoError(err)
	s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(pAdminUser.ID), umat.RoleAdmin, authz.ParokiDomain(parokiID)))
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	s.Request("/api/umat", http.MethodPost, umatdomain.CreateUmatRequest{
		Nama:         "Umat Satu",
		JenisKelamin: "pria",
		UserID:       &u1.ID,
	})
	s.Created()
	um1 := testutil.DecodeAs[umatdomain.UmatDetailResponse](s).Data

	s.Request("/api/umat", http.MethodPost, umatdomain.CreateUmatRequest{
		Nama:         "Umat Tanpa Akun",
		JenisKelamin: "wanita",
	})
	s.Created()
	um2 := testutil.DecodeAs[umatdomain.UmatDetailResponse](s).Data

	s.Request("/api/umat", http.MethodPost, umatdomain.CreateUmatRequest{
		Nama:         "Umat Lain",
		JenisKelamin: "pria",
	})
	s.Created()
	um3 := testutil.DecodeAs[umatdomain.UmatDetailResponse](s).Data

	// Switch back to org:admin.
	s.loginViaOTP("komsosadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// 1. Auto-sync userId -> umatId + nama.
	urutan1 := 1
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan", orgRow.ID), http.MethodPost, domain.CreateOrgJabatanRequest{
		PeriodeID: p1.ID,
		Jabatan:   "Ketua",
		UserID:    &u1.ID,
		Urutan:    &urutan1,
	})
	s.Created()
	ketua := testutil.DecodeAs[domain.OrgJabatanResponse](s).Data
	s.Require().NotNil(ketua.UserID)
	s.Equal(u1.ID, *ketua.UserID)
	s.Require().NotNil(ketua.UmatID)
	s.Equal(um1.ID, *ketua.UmatID)
	s.Require().NotNil(ketua.Nama)
	s.Equal("User Satu", *ketua.Nama)

	// 2. Auto-sync umatId -> userId + nama, plus rangkap jabatan (u1 holds 2nd position in same period).
	urutan2 := 2
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan", orgRow.ID), http.MethodPost, domain.CreateOrgJabatanRequest{
		PeriodeID: p1.ID,
		ParentID:  &ketua.ID,
		Jabatan:   "Koordinator Media",
		UmatID:    &um1.ID,
		Urutan:    &urutan2,
	})
	s.Created()
	rangkap := testutil.DecodeAs[domain.OrgJabatanResponse](s).Data
	s.Require().NotNil(rangkap.UserID)
	s.Equal(u1.ID, *rangkap.UserID)
	s.Require().NotNil(rangkap.Nama)
	s.Equal("Umat Satu", *rangkap.Nama)

	// 3. Conflict: u1.ID + um3.ID -> 422 VALIDATION_ERROR.
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan", orgRow.ID), http.MethodPost, domain.CreateOrgJabatanRequest{
		PeriodeID: p1.ID,
		Jabatan:   "Conflict",
		UserID:    &u1.ID,
		UmatID:    &um3.ID,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// 4. Child under rangkap + manual nama + vacant position.
	urutan3 := 3
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan", orgRow.ID), http.MethodPost, domain.CreateOrgJabatanRequest{
		PeriodeID: p1.ID,
		ParentID:  &rangkap.ID,
		Jabatan:   "Editor Video",
		UmatID:    &um2.ID,
		Urutan:    &urutan3,
	})
	s.Created()
	child := testutil.DecodeAs[domain.OrgJabatanResponse](s).Data
	s.Nil(child.UserID)
	s.Require().NotNil(child.UmatID)
	s.Equal(um2.ID, *child.UmatID)
	s.Require().NotNil(child.Nama)
	s.Equal("Umat Tanpa Akun", *child.Nama)

	urutan4 := 4
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan", orgRow.ID), http.MethodPost, domain.CreateOrgJabatanRequest{
		PeriodeID: p1.ID,
		Jabatan:   "Penasihat",
		Nama:      new("Bpk. Anton"),
		Urutan:    &urutan4,
	})
	s.Created()
	manual := testutil.DecodeAs[domain.OrgJabatanResponse](s).Data
	s.Require().NotNil(manual.Nama)
	s.Equal("Bpk. Anton", *manual.Nama)

	// 5. Cycle detection: setting ketua.parentId = child.ID -> 422; self-parent -> 422; cross-period -> 422.
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/%s", orgRow.ID, ketua.ID), http.MethodPatch, domain.UpdateOrgJabatanRequest{
		ParentID: &child.ID,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/%s", orgRow.ID, ketua.ID), http.MethodPatch, domain.UpdateOrgJabatanRequest{
		ParentID: &ketua.ID,
	})
	s.UnprocessableEntity()

	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan", orgRow.ID), http.MethodPost, domain.CreateOrgJabatanRequest{
		PeriodeID: p2.ID,
		ParentID:  &ketua.ID,
		Jabatan:   "Cross Period",
	})
	s.UnprocessableEntity()

	// 6. Search ordered by urutan ASC.
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/search", orgRow.ID), http.MethodPost, domain.SearchOrgJabatanRequest{
		Filter: &domain.OrgJabatanSearchFilter{PeriodeID: &p1.ID},
	})
	s.OK()
	listed := testutil.DecodeAs[[]domain.OrgJabatanResponse](s).Data
	s.Require().Len(listed, 4)
	s.Equal(ketua.ID, listed[0].ID)
	s.Equal(rangkap.ID, listed[1].ID)
	s.Equal(child.ID, listed[2].ID)
	s.Equal(manual.ID, listed[3].ID)

	// 7. RBAC: org:member can read, cannot write; outsider cannot read.
	s.loginViaOTP("u2@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/search", orgRow.ID), http.MethodPost, domain.SearchOrgJabatanRequest{})
	s.OK()
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/%s", orgRow.ID, ketua.ID), http.MethodGet, nil)
	s.OK()
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan", orgRow.ID), http.MethodPost, domain.CreateOrgJabatanRequest{
		PeriodeID: p1.ID,
		Jabatan:   "Denied",
	})
	s.Forbidden()
	s.Equal("ORG_FORBIDDEN", s.GetErrorResponse().Error.Code)

	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/search", orgRow.ID), http.MethodPost, domain.SearchOrgJabatanRequest{})
	s.Forbidden()

	// 8. Delete guards: 409 ORG_IN_USE on period with active OrgJabatan, and on parent OrgJabatan with children.
	s.loginViaOTP("komsosadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p1.ID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("ORG_IN_USE", s.GetErrorResponse().Error.Code)

	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/%s", orgRow.ID, ketua.ID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("ORG_IN_USE", s.GetErrorResponse().Error.Code)

	// Delete leaf -> parent -> root -> period succeeds.
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/%s", orgRow.ID, child.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/%s", orgRow.ID, rangkap.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/%s", orgRow.ID, manual.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Request(fmt.Sprintf("/api/orgs/%s/jabatan/%s", orgRow.ID, ketua.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p1.ID), http.MethodDelete, nil)
	s.NoContent()
}

func (s *OrgFeatureSuite) TestOrgPeriode_CRUD_Overlap_IsCurrent_Reactivation_RBAC_AndInUse() {
	parokiID, _, _, _ := s.seedParokiWithAdmin("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Create org with separate initial org:admin.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "sek-liturgi",
		Name:              "Seksi Liturgi",
		InitialAdminEmail: "liturgiadmin@paroki.org",
		InitialAdminName:  "Liturgi Admin",
	})
	s.Created()
	orgRow := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	// Create a non-member paroki user and an org:member.
	outsider, err := s.userFeature.EnsureUser(context.Background(), "outsider@paroki.org", "Outsider", "", "email", "outsider@paroki.org")
	s.Require().NoError(err)
	_, err = s.tenantFeature.EnsureParokiTenantMember(context.Background(), parokiID, outsider.ID)
	s.Require().NoError(err)

	s.loginViaOTP("liturgiadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgRow.ID), http.MethodPost, domain.AddOrgMemberRequest{
		Email: "member@paroki.org",
		Name:  "Liturgi Member",
		Role:  "member",
	})
	s.Created()

	// Invalid date range returns 422 VALIDATION_ERROR.
	s.Request(fmt.Sprintf("/api/orgs/%s/periode", orgRow.ID), http.MethodPost, domain.CreateOrgPeriodeRequest{
		Kode:           "bad-range",
		Nama:           "Bad Range",
		TanggalMulai:   "2026-12-31",
		TanggalSelesai: "2026-01-01",
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// Create first period (2025-2026) as isCurrent=true.
	s.Request(fmt.Sprintf("/api/orgs/%s/periode", orgRow.ID), http.MethodPost, domain.CreateOrgPeriodeRequest{
		Kode:           "2025-2026",
		Nama:           "Periode 2025-2026",
		TanggalMulai:   "2025-01-01",
		TanggalSelesai: "2026-12-31",
		IsCurrent:      true,
	})
	s.Created()
	p1 := testutil.DecodeAs[domain.OrgPeriodeResponse](s).Data
	s.True(p1.IsCurrent)
	s.Equal("open", p1.Status)

	// Duplicate kode returns 409 ORG_CODE_CONFLICT.
	s.Request(fmt.Sprintf("/api/orgs/%s/periode", orgRow.ID), http.MethodPost, domain.CreateOrgPeriodeRequest{
		Kode:           "2025-2026",
		Nama:           "Duplicate",
		TanggalMulai:   "2027-01-01",
		TanggalSelesai: "2027-12-31",
	})
	s.Conflict()
	s.Equal("ORG_CODE_CONFLICT", s.GetErrorResponse().Error.Code)

	// Overlapping date range returns 409 ORG_PERIODE_OVERLAP.
	s.Request(fmt.Sprintf("/api/orgs/%s/periode", orgRow.ID), http.MethodPost, domain.CreateOrgPeriodeRequest{
		Kode:           "overlap-2026",
		Nama:           "Overlap",
		TanggalMulai:   "2026-06-01",
		TanggalSelesai: "2027-05-31",
	})
	s.Conflict()
	s.Equal("ORG_PERIODE_OVERLAP", s.GetErrorResponse().Error.Code)

	// Create second period (2027-2028) with isCurrent=true -> atomically clears p1.isCurrent.
	s.Request(fmt.Sprintf("/api/orgs/%s/periode", orgRow.ID), http.MethodPost, domain.CreateOrgPeriodeRequest{
		Kode:           "2027-2028",
		Nama:           "Periode 2027-2028",
		TanggalMulai:   "2027-01-01",
		TanggalSelesai: "2028-12-31",
		IsCurrent:      true,
	})
	s.Created()
	p2 := testutil.DecodeAs[domain.OrgPeriodeResponse](s).Data
	s.True(p2.IsCurrent)

	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p1.ID), http.MethodGet, nil)
	s.OK()
	s.False(testutil.DecodeAs[domain.OrgPeriodeResponse](s).Data.IsCurrent)

	// PATCH p1 isCurrent=true -> atomically clears p2.isCurrent; PATCH overlapping dates -> 409 ORG_PERIODE_OVERLAP.
	tVal := true
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p1.ID), http.MethodPatch, domain.UpdateOrgPeriodeRequest{
		IsCurrent: &tVal,
	})
	s.OK()
	s.True(testutil.DecodeAs[domain.OrgPeriodeResponse](s).Data.IsCurrent)

	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p2.ID), http.MethodGet, nil)
	s.OK()
	s.False(testutil.DecodeAs[domain.OrgPeriodeResponse](s).Data.IsCurrent)

	overlapEnd := "2027-06-01"
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p1.ID), http.MethodPatch, domain.UpdateOrgPeriodeRequest{
		TanggalSelesai: &overlapEnd,
	})
	s.Conflict()
	s.Equal("ORG_PERIODE_OVERLAP", s.GetErrorResponse().Error.Code)

	// Search ordered by tanggal_mulai DESC, id DESC.
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/search", orgRow.ID), http.MethodPost, domain.SearchOrgPeriodeRequest{})
	s.OK()
	listed := testutil.DecodeAs[[]domain.OrgPeriodeResponse](s).Data
	s.Require().Len(listed, 2)
	s.Equal(p2.ID, listed[0].ID)
	s.Equal(p1.ID, listed[1].ID)

	// RBAC: org:member can read (search/get) but cannot write (403 ORG_FORBIDDEN).
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/search", orgRow.ID), http.MethodPost, domain.SearchOrgPeriodeRequest{})
	s.OK()
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p1.ID), http.MethodGet, nil)
	s.OK()
	s.Request(fmt.Sprintf("/api/orgs/%s/periode", orgRow.ID), http.MethodPost, domain.CreateOrgPeriodeRequest{
		Kode:           "2029-2030",
		Nama:           "Denied",
		TanggalMulai:   "2029-01-01",
		TanggalSelesai: "2030-12-31",
	})
	s.Forbidden()
	s.Equal("ORG_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// RBAC: non-member paroki user gets 403 ORG_FORBIDDEN on read & write.
	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/search", orgRow.ID), http.MethodPost, domain.SearchOrgPeriodeRequest{})
	s.Forbidden()
	s.Equal("ORG_FORBIDDEN", s.GetErrorResponse().Error.Code)
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p1.ID), http.MethodGet, nil)
	s.Forbidden()
	s.Equal("ORG_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Soft-delete p1 and reactivate with the same kode; tenant:paroki-admin can also manage & delete org.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Organization with active OrgPeriode cannot be deleted (409 ORG_IN_USE).
	s.Request(fmt.Sprintf("/api/orgs/%s", orgRow.ID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("ORG_IN_USE", s.GetErrorResponse().Error.Code)

	// Soft-delete p1, then reactivate with same kode.
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p1.ID), http.MethodDelete, nil)
	s.NoContent()

	s.Request(fmt.Sprintf("/api/orgs/%s/periode", orgRow.ID), http.MethodPost, domain.CreateOrgPeriodeRequest{
		Kode:           "2025-2026",
		Nama:           "Periode 2025-2026 Reactivated",
		TanggalMulai:   "2025-01-01",
		TanggalSelesai: "2026-12-31",
		Status:         "closed",
	})
	s.Created()
	reactivated := testutil.DecodeAs[domain.OrgPeriodeResponse](s).Data
	s.Equal(p1.ID, reactivated.ID)
	s.Equal("closed", reactivated.Status)
	s.False(reactivated.IsCurrent)

	// Delete both periods -> organization delete succeeds (204).
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, reactivated.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Request(fmt.Sprintf("/api/orgs/%s/periode/%s", orgRow.ID, p2.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Request(fmt.Sprintf("/api/orgs/%s", orgRow.ID), http.MethodDelete, nil)
	s.NoContent()
}

func (s *OrgFeatureSuite) TestOrgInvites_CustomCodesConflictAndReuse() {
	parokiID, _, _, _ := s.seedParokiWithAdmin("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Create two orgs to verify global uniqueness across orgs.
	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Code:              1,
		Slug:              "ORG-A",
		Name:              "Org Alpha",
		Jenis:             "komunitas",
		InitialAdminEmail: "admina@paroki.org",
		InitialAdminName:  "Admin Alpha",
	})
	s.Created()
	orgA := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Code:              2,
		Slug:              "ORG-B",
		Name:              "Org Beta",
		Jenis:             "komunitas",
		InitialAdminEmail: "adminb@paroki.org",
		InitialAdminName:  "Admin Beta",
	})
	s.Created()
	orgB := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	s.loginViaOTP("admina@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Invalid custom codes return 422 VALIDATION_ERROR on field "code" (INVALID_CODE).
	for _, bad := range []string{"ab", "-abc", "bad code!", strings.Repeat("a", 33)} {
		s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgA.ID), http.MethodPost, domain.CreateOrgInviteRequest{
			Code: bad,
		})
		s.UnprocessableEntity()
		errResp := s.GetErrorResponse().Error
		s.Equal("VALIDATION_ERROR", errResp.Code)
		s.Require().NotEmpty(errResp.Details)
		s.Equal("code", errResp.Details[0].Field)
		s.Equal("INVALID_CODE", errResp.Details[0].Code)
	}

	// Custom code is normalized (trimmed + lowercased).
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgA.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Code: "  PKRBT1937  ",
		Role: "member",
	})
	s.Created()
	invCustom := testutil.DecodeAs[domain.OrgInviteResponse](s).Data
	s.Equal("pkrbt1937", invCustom.Code)

	// Second custom code "melayani".
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgA.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Code: "melayani",
		Role: "member",
	})
	s.Created()
	invMelayani := testutil.DecodeAs[domain.OrgInviteResponse](s).Data
	s.Equal("melayani", invMelayani.Code)

	// Active duplicate in same org -> 409 ORG_INVITE_CODE_CONFLICT.
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgA.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Code: "Pkrbt1937",
	})
	s.Conflict()
	s.Equal("ORG_INVITE_CODE_CONFLICT", s.GetErrorResponse().Error.Code)

	// Active duplicate in another org -> 409 ORG_INVITE_CODE_CONFLICT.
	s.loginViaOTP("adminb@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgB.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Code: "MELAYANI",
	})
	s.Conflict()
	s.Equal("ORG_INVITE_CODE_CONFLICT", s.GetErrorResponse().Error.Code)

	// Case-insensitive preview and redeem.
	s.ClearCookies()
	s.SetHeader("X-Paroki-Id", "")
	s.Request("/api/orgs/invites/MeLaYaNi", http.MethodGet, nil)
	s.OK()
	preview := testutil.DecodeAs[domain.OrgInvitePreviewResponse](s).Data
	s.Equal("melayani", preview.Code)
	s.Equal(orgA.ID, preview.OrgID)
	s.True(preview.Valid)

	_, err := s.userFeature.EnsureUser(context.Background(), "redeemer@paroki.org", "Redeemer", "", "email", "redeemer@paroki.org")
	s.Require().NoError(err)
	s.loginViaOTP("redeemer@paroki.org")
	s.Request("/api/orgs/invites/MELAYANI/redeem", http.MethodPost, nil)
	s.OK()
	redeemed := testutil.DecodeAs[domain.RedeemOrgInviteResponse](s).Data
	s.Equal(orgA.ID, redeemed.Organization.ID)

	// Case-insensitive OTP onboarding.
	s.ClearCookies()
	s.SetHeader("X-Paroki-Id", "")
	s.Request("/api/auth/otp", http.MethodPost, userdomain.RequestOTPRequest{
		Email:      "otpcase@paroki.org",
		InviteCode: "  PkRbT1937 ",
	})
	s.OK()
	s.Request("/api/auth/otp/verify", http.MethodPost, userdomain.VerifyOTPRequest{
		Email:      "otpcase@paroki.org",
		Code:       s.sender.lastCode,
		Name:       "OTP Case",
		InviteCode: "PkRbT1937",
	})
	s.OK()

	// Spaces in invite code are stripped on create, preview, and OTP onboarding.
	s.loginViaOTP("admina@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgA.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Code: "24 maret 2016",
		Role: "member",
	})
	s.Created()
	invSpaced := testutil.DecodeAs[domain.OrgInviteResponse](s).Data
	s.Equal("24maret2016", invSpaced.Code)

	s.ClearCookies()
	s.SetHeader("X-Paroki-Id", "")
	s.Request("/api/orgs/invites/24%20Maret%202016", http.MethodGet, nil)
	s.OK()
	s.Equal("24maret2016", testutil.DecodeAs[domain.OrgInvitePreviewResponse](s).Data.Code)

	s.Request("/api/auth/otp", http.MethodPost, userdomain.RequestOTPRequest{
		Email:      "otpspaced@paroki.org",
		InviteCode: "24 maret 2016",
	})
	s.OK()
	s.Request("/api/auth/otp/verify", http.MethodPost, userdomain.VerifyOTPRequest{
		Email:      "otpspaced@paroki.org",
		Code:       s.sender.lastCode,
		Name:       "OTP Spaced",
		InviteCode: "24 Maret 2016",
	})
	s.OK()

	// Reuse after revoke: revoke "pkrbt1937" on orgA, then reuse on orgB -> succeeds and resolves to latest (orgB).
	s.loginViaOTP("admina@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/invites/%s", orgA.ID, invCustom.ID), http.MethodDelete, nil)
	s.NoContent()

	s.loginViaOTP("adminb@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgB.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Code: "pkrbt1937",
	})
	s.Created()
	reusedRevoked := testutil.DecodeAs[domain.OrgInviteResponse](s).Data
	s.Equal(orgB.ID, reusedRevoked.OrgID)

	s.Request("/api/orgs/invites/PKRBT1937", http.MethodGet, nil)
	s.OK()
	s.Equal(orgB.ID, testutil.DecodeAs[domain.OrgInvitePreviewResponse](s).Data.OrgID)

	// Reuse after expire: seed an expired row, then create active row with same code.
	ctx := context.Background()
	_, err = s.client.OrgInvite.Create().
		SetParokiID(parokiID).
		SetOrgID(orgA.ID).
		SetCode("reusable-exp").
		SetRole(orginvite.RoleMember).
		SetExpiresAt(time.Now().UTC().Add(-1 * time.Hour)).
		SetCreatedBy(uuid.New()).
		Save(ctx)
	s.Require().NoError(err)

	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgB.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Code: "reusable-exp",
	})
	s.Created()
	s.Equal("reusable-exp", testutil.DecodeAs[domain.OrgInviteResponse](s).Data.Code)

	// Reuse after exhaust: seed an exhausted row (max_uses=1, used_count=1), then create active row with same code.
	maxOne := 1
	_, err = s.client.OrgInvite.Create().
		SetParokiID(parokiID).
		SetOrgID(orgA.ID).
		SetCode("reusable-exh").
		SetRole(orginvite.RoleMember).
		SetMaxUses(maxOne).
		SetUsedCount(1).
		SetExpiresAt(time.Now().UTC().Add(24 * time.Hour)).
		SetCreatedBy(uuid.New()).
		Save(ctx)
	s.Require().NoError(err)

	s.Request(fmt.Sprintf("/api/orgs/%s/invites", orgB.ID), http.MethodPost, domain.CreateOrgInviteRequest{
		Code: "reusable-exh",
	})
	s.Created()
	s.Equal("reusable-exh", testutil.DecodeAs[domain.OrgInviteResponse](s).Data.Code)
}

func (s *OrgFeatureSuite) TestWhatsAppBindingPromptUnlinkAndNotifier() {
	parokiID, _, _, _ := s.seedParokiWithAdmin("parokiadmin-wa@paroki.org")

	// Create an org admin user and a non-admin member user (ensured as paroki tenant members).
	ctx := context.Background()
	adminUser, err := s.userFeature.EnsureUser(ctx, "admin-wa@paroki.org", "Admin WA", "", "email", "admin-wa@paroki.org")
	s.Require().NoError(err)
	memberUser, err := s.userFeature.EnsureUser(ctx, "member-wa@paroki.org", "Member WA", "", "email", "member-wa@paroki.org")
	s.Require().NoError(err)
	_, err = s.tenantFeature.EnsureParokiTenantMember(ctx, parokiID, memberUser.ID)
	s.Require().NoError(err)

	// Paroki admin creates two organizations.
	s.SetHeader("X-Paroki-Id", "")
	s.loginViaOTP("parokiadmin-wa@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Code:               201,
		Slug:               "omk-wa",
		Name:               "OMK WhatsApp",
		InitialAdminUserID: &adminUser.ID,
	})
	s.Created()
	orgA := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Code:               202,
		Slug:               "koor-wa",
		Name:               "Koor WhatsApp",
		InitialAdminUserID: &adminUser.ID,
	})
	s.Created()
	orgB := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	// Org admin adds non-admin member to orgA.
	s.loginViaOTP("admin-wa@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgA.ID), http.MethodPost, domain.AddOrgMemberRequest{
		UserID: &memberUser.ID,
		Role:   "member",
	})
	s.Created()

	// Non-admin member cannot generate bind code (403).
	s.loginViaOTP("member-wa@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/whatsapp/bind-code", orgA.ID), http.MethodPost, nil)
	s.Forbidden()

	// Org admin generates bind code (200) -> DOMUS- + 6 chars, overwrites on regenerate.
	s.loginViaOTP("admin-wa@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/whatsapp/bind-code", orgA.ID), http.MethodPost, nil)
	s.OK()
	code1 := testutil.DecodeAs[domain.WhatsAppBindCodeResponse](s).Data
	s.True(strings.HasPrefix(code1.Code, "DOMUS-"))
	s.Len(code1.Code, 12)
	s.Equal("@Gabriel /link "+code1.Code, code1.Command)

	s.Request(fmt.Sprintf("/api/orgs/%s/whatsapp/bind-code", orgA.ID), http.MethodPost, nil)
	s.OK()
	code2 := testutil.DecodeAs[domain.WhatsAppBindCodeResponse](s).Data
	s.True(strings.HasPrefix(code2.Code, "DOMUS-"))

	// Old code1 was overwritten.
	_, _, err = s.orgFeature.LookupActiveBindCode(ctx, code1.Code)
	s.ErrorIs(err, domain.ErrWhatsAppBindCodeInvalid)

	// New code2 resolves to orgA.
	foundOrgID, foundParokiID, err := s.orgFeature.LookupActiveBindCode(ctx, code2.Code)
	s.Require().NoError(err)
	s.Equal(orgA.ID, foundOrgID)
	s.Equal(parokiID, foundParokiID)

	// Non-admin cannot redeem code2.
	_, _, _, err = s.orgFeature.RedeemWhatsAppBindCode(ctx, code2.Code, "120363000111@g.us", memberUser.ID)
	s.ErrorIs(err, domain.ErrForbidden)

	// Expired code fails with ErrWhatsAppBindCodeInvalid.
	_, err = s.client.Organization.UpdateOneID(orgA.ID).
		SetWhatsappBindCodeExpiresAt(time.Now().UTC().Add(-1 * time.Minute)).
		Save(ctx)
	s.Require().NoError(err)
	_, _, _, err = s.orgFeature.RedeemWhatsAppBindCode(ctx, code2.Code, "120363000111@g.us", adminUser.ID)
	s.ErrorIs(err, domain.ErrWhatsAppBindCodeInvalid)

	// Re-generate fresh code and redeem by org admin.
	s.Request(fmt.Sprintf("/api/orgs/%s/whatsapp/bind-code", orgA.ID), http.MethodPost, nil)
	s.OK()
	code3 := testutil.DecodeAs[domain.WhatsAppBindCodeResponse](s).Data

	redeemedOrgID, redeemedParokiID, redeemedName, err := s.orgFeature.RedeemWhatsAppBindCode(ctx, code3.Code, "120363000111@g.us", adminUser.ID)
	s.Require().NoError(err)
	s.Equal(orgA.ID, redeemedOrgID)
	s.Equal(parokiID, redeemedParokiID)
	s.Equal("OMK WhatsApp", redeemedName)

	// GetByWhatsAppGroupJID resolves orgA.
	gotByJID, err := s.orgFeature.GetByWhatsAppGroupJID(ctx, "120363000111@g.us")
	s.Require().NoError(err)
	s.Equal(orgA.ID, gotByJID.ID)
	s.Require().NotNil(gotByJID.WhatsAppGroupJID)
	s.Equal("120363000111@g.us", *gotByJID.WhatsAppGroupJID)

	// Generating bind code on already-linked org returns 409 WHATSAPP_GROUP_ALREADY_LINKED.
	s.Request(fmt.Sprintf("/api/orgs/%s/whatsapp/bind-code", orgA.ID), http.MethodPost, nil)
	s.Conflict()
	s.Equal("WHATSAPP_GROUP_ALREADY_LINKED", s.GetErrorResponse().Error.Code)

	// Redeeming orgB's code with the same group JID fails with ErrWhatsAppGroupAlreadyLinked.
	s.Request(fmt.Sprintf("/api/orgs/%s/whatsapp/bind-code", orgB.ID), http.MethodPost, nil)
	s.OK()
	codeB := testutil.DecodeAs[domain.WhatsAppBindCodeResponse](s).Data
	_, _, _, err = s.orgFeature.RedeemWhatsAppBindCode(ctx, codeB.Code, "120363000111@g.us", adminUser.ID)
	s.ErrorIs(err, domain.ErrWhatsAppGroupAlreadyLinked)

	// Prompt validation: 2000 runes succeeds, 2001 runes returns 422 WHATSAPP_PROMPT_TOO_LONG.
	okPrompt := strings.Repeat("🙏", 2000)
	s.Request(fmt.Sprintf("/api/orgs/%s", orgA.ID), http.MethodPatch, domain.UpdateOrganizationRequest{
		WhatsAppAgentPrompt: &okPrompt,
	})
	s.OK()
	updatedOrgA := testutil.DecodeAs[domain.OrganizationResponse](s).Data
	s.Require().NotNil(updatedOrgA.WhatsAppAgentPrompt)
	s.Equal(okPrompt, *updatedOrgA.WhatsAppAgentPrompt)

	tooLongPrompt := strings.Repeat("🙏", 2001)
	s.Request(fmt.Sprintf("/api/orgs/%s", orgA.ID), http.MethodPatch, domain.UpdateOrganizationRequest{
		WhatsAppAgentPrompt: &tooLongPrompt,
	})
	s.UnprocessableEntity()
	s.Equal("WHATSAPP_PROMPT_TOO_LONG", s.GetErrorResponse().Error.Code)

	// NotifyWhatsAppGroup: transient 500 -> 1 retry -> 200; dedup; permanent 400 -> no retry, dedup row retained.
	var calls atomic.Int32
	var mode atomic.Int32 // 0: 500 then 200; 1: always 400
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if mode.Load() == 1 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":"BAD_REQUEST"}`))
			return
		}
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"INTERNAL_ERROR"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":200}`))
	}))
	defer srv.Close()

	gowaClient, err := gowa.New(gowa.Config{BaseURL: srv.URL})
	s.Require().NoError(err)
	org.WithGowaClient(gowaClient)(s.orgFeature)

	refID := uuid.New()
	eventStart := time.Now().UTC().Add(2 * time.Hour).Truncate(time.Second)

	sent, err := s.orgFeature.NotifyWhatsAppGroup(ctx, orgA.ID, "event_whatsapp_group_reminder", refID, eventStart, "advance", "Pengingat rapat")
	s.Require().NoError(err)
	s.True(sent)
	s.Equal(int32(2), calls.Load())

	// Second call with same key is deduplicated (0 HTTP calls).
	sent, err = s.orgFeature.NotifyWhatsAppGroup(ctx, orgA.ID, "event_whatsapp_group_reminder", refID, eventStart, "advance", "Pengingat rapat")
	s.Require().NoError(err)
	s.False(sent)
	s.Equal(int32(2), calls.Load())

	// Permanent 400 on h-1h window: no retry (1 HTTP call), error returned, dedup row NOT deleted.
	mode.Store(1)
	sent, err = s.orgFeature.NotifyWhatsAppGroup(ctx, orgA.ID, "event_whatsapp_group_reminder", refID, eventStart, "h-1h", "Pengingat 1 jam")
	s.Require().Error(err)
	s.False(sent)
	s.Equal(int32(3), calls.Load())

	count, err := s.client.OrgNotificationLog.Query().
		Where(orgnotificationlog.OrgIDEQ(orgA.ID), orgnotificationlog.WindowEQ("h-1h")).
		Count(ctx)
	s.Require().NoError(err)
	s.Equal(1, count)

	// Subsequent call on h-1h is deduplicated (0 HTTP calls).
	sent, err = s.orgFeature.NotifyWhatsAppGroup(ctx, orgA.ID, "event_whatsapp_group_reminder", refID, eventStart, "h-1h", "Pengingat 1 jam")
	s.Require().NoError(err)
	s.False(sent)
	s.Equal(int32(3), calls.Load())

	// CleanupExpiredOrgNotificationLogs removes rows older than cutoff.
	deleted, err := s.orgFeature.CleanupExpiredOrgNotificationLogs(ctx, time.Now().UTC().Add(time.Hour))
	s.Require().NoError(err)
	s.GreaterOrEqual(deleted, 2)

	// Register unlink hook and test DELETE /api/orgs/:id/whatsapp.
	var unlinked []uuid.UUID
	s.orgFeature.SetWhatsAppUnlinkHook(func(_ context.Context, _ uuid.UUID, oid uuid.UUID) error {
		unlinked = append(unlinked, oid)
		return nil
	})

	s.Request(fmt.Sprintf("/api/orgs/%s/whatsapp", orgA.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Equal([]uuid.UUID{orgA.ID}, unlinked)

	rowA, err := s.client.Organization.Get(ctx, orgA.ID)
	s.Require().NoError(err)
	s.Nil(rowA.WhatsappGroupJid)
	s.Nil(rowA.WhatsappLinkedAt)
	s.Nil(rowA.WhatsappBindCode)
	s.Nil(rowA.WhatsappBindCodeExpiresAt)

	// Soft-deleting orgB clears its WhatsApp bind code and invokes unlink hook.
	s.loginViaOTP("parokiadmin-wa@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s", orgB.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Equal([]uuid.UUID{orgA.ID, orgB.ID}, unlinked)

	rowB, err := s.client.Organization.Query().Where(organization.IDEQ(orgB.ID)).Only(ctx)
	s.Require().NoError(err)
	s.NotNil(rowB.DeletedAt)
	s.Nil(rowB.WhatsappGroupJid)
	s.Nil(rowB.WhatsappBindCode)
	s.Nil(rowB.WhatsappBindCodeExpiresAt)
}

func (s *OrgFeatureSuite) TestOrgMediaUploadAndProfileImages() {
	ctx := context.Background()
	s.loginViaOTP("super@paroki.org")

	s.Request("/api/ref/keuskupan", http.MethodPost, refdomain.CreateKeuskupanRequest{Kode: 91, Slug: "kaj-media", Nama: "KAJ Media"})
	s.Created()
	keuskupan := testutil.DecodeAs[refdomain.KeuskupanResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, refdomain.CreateParokiRequest{
		KeuskupanID: keuskupan.ID,
		Kode:        910,
		Slug:        "paroki-media",
		Nama:        "Paroki Media",
	})
	s.Created()
	paroki := testutil.DecodeAs[refdomain.ParokiResponse](s).Data

	s.Request("/api/tenant/tenants", http.MethodPost, tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: keuskupan.ID,
		ParokiID:    &paroki.ID,
	})
	s.Created()
	t := testutil.DecodeAs[tenantdomain.TenantResponse](s).Data

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", t.ID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "parokiadmin-media@paroki.org",
		Name:  "Paroki Admin Media",
		Role:  "admin",
	})
	s.Created()

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", t.ID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "member-media@paroki.org",
		Name:  "Plain Member",
		Role:  "member",
	})
	s.Created()

	s.loginViaOTP("parokiadmin-media@paroki.org")
	s.SetHeader("X-Paroki-Id", paroki.ID.String())

	s.Request("/api/orgs", http.MethodPost, domain.CreateOrganizationRequest{
		Jenis: "komunitas",
		Code:  101,
		Slug:  "omk-media",
		Name:  "OMK Media",
	})
	s.Created()
	org1 := testutil.DecodeAs[domain.OrganizationResponse](s).Data

	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52}

	// Unconfigured S3 -> 422 ORG_STORAGE_UNCONFIGURED.
	s.RequestMultipart(fmt.Sprintf("/api/orgs/%s/media/upload?kind=logo", org1.ID), http.MethodPost, "file", "logo.png", pngBytes)
	s.UnprocessableEntity()
	s.Equal("ORG_STORAGE_UNCONFIGURED", s.GetErrorResponse().Error.Code)

	var putCount int
	var lastPutPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			putCount++
			lastPutPath = r.URL.Path
			_, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	s3Client, err := s3x.New(s3x.Config{
		Endpoint:        srv.URL,
		Region:          "us-east-1",
		Bucket:          "domus-media",
		AccessKeyID:     "AKIA123",
		SecretAccessKey: "secret123",
		ForcePathStyle:  true,
	})
	s.Require().NoError(err)
	s.orgFeature.SetS3Client(s3Client)
	defer s.orgFeature.SetS3Client(nil)

	// Non-admin member cannot upload -> 403.
	s.loginViaOTP("member-media@paroki.org")
	s.SetHeader("X-Paroki-Id", paroki.ID.String())
	s.RequestMultipart(fmt.Sprintf("/api/orgs/%s/media/upload?kind=logo", org1.ID), http.MethodPost, "file", "logo.png", pngBytes)
	s.Forbidden()

	// Paroki admin uploads logo -> 201, key = orgs/<orgID>/static/logo.png.
	s.loginViaOTP("parokiadmin-media@paroki.org")
	s.SetHeader("X-Paroki-Id", paroki.ID.String())
	s.RequestMultipart(fmt.Sprintf("/api/orgs/%s/media/upload?kind=logo", org1.ID), http.MethodPost, "file", "logo.png", pngBytes)
	s.Created()
	upLogo := testutil.DecodeAs[domain.UploadOrgMediaResponse](s).Data
	s.Equal("logo", upLogo.Kind)
	s.Equal(fmt.Sprintf("orgs/%s/static/logo.png", org1.ID), upLogo.S3Key)
	s.Equal("image/png", upLogo.MimeType)
	s.Contains(upLogo.ViewURL, "X-Amz-Signature=")
	s.Equal(1, putCount)
	s.Equal("/domus-media/"+upLogo.S3Key, lastPutPath)

	// Invalid MIME -> 422 INVALID_MIME.
	s.RequestMultipart(fmt.Sprintf("/api/orgs/%s/media/upload?kind=cover", org1.ID), http.MethodPost, "file", "evil.html", []byte("<html>nope</html>"))
	s.UnprocessableEntity()
	s.Equal("INVALID_MIME", s.GetErrorResponse().Error.Details[0].Code)

	// Invalid kind -> 422 INVALID_KIND.
	s.RequestMultipart(fmt.Sprintf("/api/orgs/%s/media/upload?kind=banner", org1.ID), http.MethodPost, "file", "cover.png", pngBytes)
	s.UnprocessableEntity()
	s.Equal("INVALID_KIND", s.GetErrorResponse().Error.Details[0].Code)

	// Upload cover -> 201, key = orgs/<orgID>/static/cover.png.
	s.RequestMultipart(fmt.Sprintf("/api/orgs/%s/media/upload?kind=cover", org1.ID), http.MethodPost, "file", "cover.png", pngBytes)
	s.Created()
	upCover := testutil.DecodeAs[domain.UploadOrgMediaResponse](s).Data
	s.Equal(fmt.Sprintf("orgs/%s/static/cover.png", org1.ID), upCover.S3Key)

	// Cross-org S3 key rejected on PATCH -> 422 INVALID_S3_KEY.
	badKey := fmt.Sprintf("orgs/%s/static/logo.png", uuid.New())
	s.Request(fmt.Sprintf("/api/orgs/%s", org1.ID), http.MethodPatch, domain.UpdateOrganizationRequest{
		LogoS3Key: &badKey,
	})
	s.UnprocessableEntity()
	s.Equal("INVALID_S3_KEY", s.GetErrorResponse().Error.Details[0].Code)

	// Save valid logoS3Key and coverS3Key -> resolved logoUrl and coverUrl returned.
	s.Request(fmt.Sprintf("/api/orgs/%s", org1.ID), http.MethodPatch, domain.UpdateOrganizationRequest{
		LogoS3Key:  &upLogo.S3Key,
		CoverS3Key: &upCover.S3Key,
	})
	s.OK()
	patched := testutil.DecodeAs[domain.OrganizationResponse](s).Data
	s.Require().NotNil(patched.LogoS3Key)
	s.Equal(upLogo.S3Key, *patched.LogoS3Key)
	s.Require().NotNil(patched.LogoURL)
	s.Contains(*patched.LogoURL, upLogo.S3Key)
	s.Require().NotNil(patched.CoverS3Key)
	s.Equal(upCover.S3Key, *patched.CoverS3Key)
	s.Require().NotNil(patched.CoverURL)
	s.Contains(*patched.CoverURL, upCover.S3Key)

	// Clear logoS3Key with empty string.
	empty := ""
	s.Request(fmt.Sprintf("/api/orgs/%s", org1.ID), http.MethodPatch, domain.UpdateOrganizationRequest{
		LogoS3Key: &empty,
	})
	s.OK()
	cleared := testutil.DecodeAs[domain.OrganizationResponse](s).Data
	s.Nil(cleared.LogoS3Key)
	s.Nil(cleared.LogoURL)
	s.Require().NotNil(cleared.CoverS3Key)
	_ = ctx
}
