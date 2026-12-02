package tenant_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/tenant/domain"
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

type TenantSuite struct {
	testutil.ApiTestSuite[any]
	client        *ent.Client
	enforcer      *authz.Enforcer
	sender        *stubOTPSender
	userFeature   *user.Feature
	refFeature    *ref.Feature
	tenantFeature *tenant.Feature
	kodeSeq       int
}

func TestTenantSuite(t *testing.T) {
	suite.Run(t, new(TenantSuite))
}

func (s *TenantSuite) SetupTest() {
	s.ApiTestSuite.SetupTest()
	s.client = testutil.NewEntClient(s.T())
	enforcer, err := authz.NewEnforcer(s.client)
	s.Require().NoError(err)
	s.enforcer = enforcer
	s.sender = &stubOTPSender{}

	userCfg := user.Config{
		SuperAdminEmail: "admin@paroki.org",
		SuperAdminName:  "Super Admin",
		OTPTTL:          5 * time.Minute,
		OTPMaxAttempts:  5,
		OTPCooldown:     60 * time.Second,
		SessionTTL:      24 * time.Hour,
		CookieName:      "domus_session",
	}
	s.userFeature = user.New(s.client, s.enforcer, userCfg, slog.New(slog.DiscardHandler), user.WithOTPSender(s.sender))
	s.refFeature = ref.New(s.client, s.enforcer, s.userFeature)
	s.tenantFeature = tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, s.tenantFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.WithFeatures(s.userFeature, s.refFeature, s.tenantFeature)
}

func (s *TenantSuite) loginViaOTP(email string) {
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

func (s *TenantSuite) seedRefHierarchy(suffix string) (*ent.Keuskupan, *ent.Paroki) {
	ctx := context.Background()
	s.kodeSeq++
	kode := s.kodeSeq
	k, err := s.client.Keuskupan.Create().
		SetKode(kode).
		SetSlug("keuskupan-" + suffix).
		SetNama("Keuskupan " + suffix).
		SetEmail("keuskupan-" + suffix + "@paroki.org").
		Save(ctx)
	s.Require().NoError(err)

	p, err := s.client.Paroki.Create().
		SetKeuskupanID(k.ID).
		SetKode(kode).
		SetSlug("paroki-" + suffix).
		SetNama("Paroki " + suffix).
		Save(ctx)
	s.Require().NoError(err)
	return k, p
}

func (s *TenantSuite) TestTenantCRUD_KeuskupanAndParoki() {
	ctx := context.Background()
	k, p := s.seedRefHierarchy("crud")
	k2, _ := s.seedRefHierarchy("other")

	regularUser, err := s.userFeature.EnsureUser(ctx, "user-crud@paroki.org", "Regular User", "", "email", "user-crud@paroki.org")
	s.Require().NoError(err)
	kAdminUser, err := s.userFeature.EnsureUser(ctx, "kadmin-crud@paroki.org", "Keuskupan Admin", "", "email", "kadmin-crud@paroki.org")
	s.Require().NoError(err)
	pAdminUser, err := s.userFeature.EnsureUser(ctx, "padmin-crud@paroki.org", "Paroki Admin", "", "email", "padmin-crud@paroki.org")
	s.Require().NoError(err)

	// Regular user cannot create keuskupan tenant -> 403
	s.loginViaOTP(regularUser.Email)
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "keuskupan",
		KeuskupanID: k.ID,
	})
	s.Forbidden()
	s.Equal("TENANT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Super-admin creates keuskupan tenant -> 201
	s.loginViaOTP("admin@paroki.org")
	// Invalid timezone -> 422
	badTZ := "Invalid/Zone"
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "keuskupan",
		KeuskupanID: k.ID,
		Timezone:    &badTZ,
	})
	s.UnprocessableEntity()

	// parokiId set on keuskupan tenant -> 422
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "keuskupan",
		KeuskupanID: k.ID,
		ParokiID:    &p.ID,
	})
	s.UnprocessableEntity()

	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "keuskupan",
		KeuskupanID: k.ID,
	})
	s.Created()
	kTenant := testutil.DecodeAs[domain.TenantResponse](s).Data
	s.Equal("keuskupan", kTenant.ScopeType)
	s.Equal(k.ID, kTenant.KeuskupanID)
	s.Nil(kTenant.ParokiID)
	s.Equal("active", kTenant.Status)
	s.Equal("Asia/Makassar", kTenant.Timezone)
	s.Equal(k.Slug, kTenant.Kode)
	s.Equal(k.Nama, kTenant.Nama)
	s.True(kTenant.CanManage)

	// Duplicate keuskupan tenant -> 409 TENANT_ALREADY_EXISTS
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "keuskupan",
		KeuskupanID: k.ID,
	})
	s.Conflict()
	s.Equal("TENANT_ALREADY_EXISTS", s.GetErrorResponse().Error.Code)

	// Assign keuskupan-admin on k
	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", kTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID: &kAdminUser.ID,
		Role:   "admin",
	})
	s.Created()

	// Keuskupan admin creates paroki tenant under k -> 201
	s.loginViaOTP(kAdminUser.Email)
	// Mismatched keuskupanId -> 422
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: k2.ID,
		ParokiID:    &p.ID,
	})
	s.UnprocessableEntity()

	wita := "Asia/Makassar"
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: k.ID,
		ParokiID:    &p.ID,
		Timezone:    &wita,
	})
	s.Created()
	pTenant := testutil.DecodeAs[domain.TenantResponse](s).Data
	s.Equal("paroki", pTenant.ScopeType)
	s.Equal(k.ID, pTenant.KeuskupanID)
	s.Require().NotNil(pTenant.ParokiID)
	s.Equal(p.ID, *pTenant.ParokiID)
	s.Equal(p.Slug, pTenant.Kode)
	s.Equal(p.Nama, pTenant.Nama)
	s.Require().NotNil(pTenant.KeuskupanNama)
	s.Equal(k.Nama, *pTenant.KeuskupanNama)

	// Assign paroki-admin on pTenant
	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", pTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID: &pAdminUser.ID,
		Role:   "admin",
	})
	s.Created()

	// Regular user can search and get tenants with canManage=false
	s.loginViaOTP(regularUser.Email)
	s.Request("/api/tenant/tenants/search", http.MethodPost, domain.SearchTenantsRequest{
		Q: p.Slug,
	})
	s.OK()
	paged := s.PagedResponse()
	s.Require().Len(paged.Data, 1)
	s.Require().NotNil(paged.Meta)
	s.False(paged.Meta.HasMore)

	s.Request("/api/tenant/tenants/"+pTenant.ID.String(), http.MethodGet, nil)
	s.OK()
	gotP := testutil.DecodeAs[domain.TenantResponse](s).Data
	s.False(gotP.CanManage)

	// Paroki admin can update operational profile, cannot change status -> 403
	s.loginViaOTP(pAdminUser.Email)
	wib := "Asia/Jakarta"
	logo := "https://cdn.example.org/logo.png"
	s.Request("/api/tenant/tenants/"+pTenant.ID.String(), http.MethodPatch, domain.UpdateTenantRequest{
		Timezone: &wib,
		LogoURL:  &logo,
	})
	s.OK()
	updatedP := testutil.DecodeAs[domain.TenantResponse](s).Data
	s.Equal("Asia/Jakarta", updatedP.Timezone)

	suspended := "suspended"
	s.Request("/api/tenant/tenants/"+pTenant.ID.String(), http.MethodPatch, domain.UpdateTenantRequest{
		Status: &suspended,
	})
	s.Forbidden()

	// Keuskupan admin can suspend paroki tenant, cannot suspend keuskupan tenant
	s.loginViaOTP(kAdminUser.Email)
	s.Request("/api/tenant/tenants/"+pTenant.ID.String(), http.MethodPatch, domain.UpdateTenantRequest{
		Status: &suspended,
	})
	s.OK()
	s.Equal("suspended", testutil.DecodeAs[domain.TenantResponse](s).Data.Status)

	s.Request("/api/tenant/tenants/"+kTenant.ID.String(), http.MethodPatch, domain.UpdateTenantRequest{
		Status: &suspended,
	})
	s.Forbidden()

	// Super-admin cannot delete keuskupan tenant while paroki tenant exists -> 409 TENANT_IN_USE
	s.loginViaOTP("admin@paroki.org")
	s.Request("/api/tenant/tenants/"+kTenant.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("TENANT_IN_USE", s.GetErrorResponse().Error.Code)

	// Paroki tenant blocked by Wilayah -> 409 TENANT_IN_USE
	w, err := s.client.Wilayah.Create().SetParokiID(p.ID).SetKode(1).SetSlug("wil-1").SetNama("Wilayah 1").Save(ctx)
	s.Require().NoError(err)
	s.Request("/api/tenant/tenants/"+pTenant.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("TENANT_IN_USE", s.GetErrorResponse().Error.Code)

	// Soft-delete Wilayah, then delete paroki tenant, then delete keuskupan tenant
	s.Require().NoError(s.client.Wilayah.UpdateOneID(w.ID).SetDeletedAt(time.Now().UTC()).Exec(ctx))
	s.Request("/api/tenant/tenants/"+pTenant.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/tenant/tenants/"+kTenant.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	// Reactivate keuskupan tenant -> 201 with same ID
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "keuskupan",
		KeuskupanID: k.ID,
	})
	s.Created()
	reactivated := testutil.DecodeAs[domain.TenantResponse](s).Data
	s.Equal(kTenant.ID, reactivated.ID)
	s.Equal("active", reactivated.Status)
}

func (s *TenantSuite) TestTenantCurrent_ParokiAndKeuskupan() {
	ctx := context.Background()
	k, p := s.seedRefHierarchy("curr")

	s.loginViaOTP("admin@paroki.org")
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "keuskupan",
		KeuskupanID: k.ID,
	})
	s.Created()

	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: k.ID,
		ParokiID:    &p.ID,
	})
	s.Created()

	// Regular user without tenant/keuskupan context -> 400 TENANT_REQUIRED
	regularUser, err := s.userFeature.EnsureUser(ctx, "user-curr@paroki.org", "Regular", "", "email", "user-curr@paroki.org")
	s.Require().NoError(err)
	s.loginViaOTP(regularUser.Email)
	s.Request("/api/tenant/current", http.MethodGet, nil)
	s.BadRequest()
	s.Equal("TENANT_REQUIRED", s.GetErrorResponse().Error.Code)

	s.loginViaOTP("admin@paroki.org")
	// With X-Paroki-Id header -> resolves parish tenant
	s.SetHeader("X-Paroki-Id", p.ID.String())
	s.Request("/api/tenant/current", http.MethodGet, nil)
	s.OK()
	currP := testutil.DecodeAs[domain.TenantResponse](s).Data
	s.Equal("paroki", currP.ScopeType)
	s.Equal(p.ID, *currP.ParokiID)

	// Update current parish tenant
	wit := "Asia/Jayapura"
	s.Request("/api/tenant/current", http.MethodPatch, domain.UpdateTenantRequest{
		Timezone: &wit,
	})
	s.OK()
	s.Equal("Asia/Jayapura", testutil.DecodeAs[domain.TenantResponse](s).Data.Timezone)

	tz, err := s.tenantFeature.GetParokiTimezone(ctx, p.ID)
	s.Require().NoError(err)
	s.Equal("Asia/Jayapura", tz)
}

func (s *TenantSuite) TestTenantMembers_DelegationAndCasbinSync() {
	ctx := context.Background()
	k, p := s.seedRefHierarchy("mem")

	s.loginViaOTP("admin@paroki.org")
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "keuskupan",
		KeuskupanID: k.ID,
	})
	s.Created()
	kTenant := testutil.DecodeAs[domain.TenantResponse](s).Data

	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: k.ID,
		ParokiID:    &p.ID,
	})
	s.Created()
	pTenant := testutil.DecodeAs[domain.TenantResponse](s).Data

	u1, err := s.userFeature.EnsureUser(ctx, "u1-mem@paroki.org", "User 1", "", "email", "u1-mem@paroki.org")
	s.Require().NoError(err)
	u2, err := s.userFeature.EnsureUser(ctx, "u2-mem@paroki.org", "User 2", "", "email", "u2-mem@paroki.org")
	s.Require().NoError(err)
	u3, err := s.userFeature.EnsureUser(ctx, "u3-mem@paroki.org", "User 3", "", "email", "u3-mem@paroki.org")
	s.Require().NoError(err)

	// Reject umatAdmin/liturgiAdmin on keuskupan tenant -> 422
	trueVal := true
	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", kTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID:    &u1.ID,
		Role:      "admin",
		UmatAdmin: &trueVal,
	})
	s.UnprocessableEntity()

	// Add keuskupan admin -> syncs tenant:keuskupan-admin
	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", kTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID: &u1.ID,
		Role:   "admin",
	})
	s.Created()
	hasKRole, err := s.enforcer.HasRoleInDomain(authz.UserSubject(u1.ID), tenant.RoleKeuskupanAdmin, authz.KeuskupanDomain(k.ID))
	s.Require().NoError(err)
	s.True(hasKRole)

	// Cannot remove or demote last keuskupan admin -> 409 TENANT_LAST_ADMIN_REQUIRED
	memberRole := "member"
	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members/%s", kTenant.ID, u1.ID), http.MethodPatch, domain.UpdateTenantMemberRequest{
		Role: &memberRole,
	})
	s.Conflict()
	s.Equal("TENANT_LAST_ADMIN_REQUIRED", s.GetErrorResponse().Error.Code)

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members/%s", kTenant.ID, u1.ID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("TENANT_LAST_ADMIN_REQUIRED", s.GetErrorResponse().Error.Code)

	// Paroki members: add admin (u1) and umatAdmin (u2)
	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", pTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID: &u1.ID,
		Role:   "admin",
	})
	s.Created()
	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", pTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID:    &u2.ID,
		Role:      "member",
		UmatAdmin: &trueVal,
	})
	s.Created()

	hasUmatRole, err := s.enforcer.HasRoleInDomain(authz.UserSubject(u2.ID), "umat:admin", authz.ParokiDomain(p.ID))
	s.Require().NoError(err)
	s.True(hasUmatRole)

	// u2 (umat:admin) can delegate umatAdmin to u3, but cannot grant role=admin or liturgiAdmin -> 403
	s.loginViaOTP(u2.Email)
	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", pTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID: &u3.ID,
		Role:   "admin",
	})
	s.Forbidden()

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", pTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID:       &u3.ID,
		Role:         "member",
		LiturgiAdmin: &trueVal,
	})
	s.Forbidden()

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", pTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID:    &u3.ID,
		Role:      "member",
		UmatAdmin: &trueVal,
	})
	s.Created()

	// Facade membership & active checks
	isKMem, err := s.tenantFeature.IsKeuskupanMember(ctx, k.ID, u1.ID)
	s.Require().NoError(err)
	s.True(isKMem)

	hasPMem, err := s.tenantFeature.HasParokiTenantMember(ctx, p.ID, u3.ID)
	s.Require().NoError(err)
	s.True(hasPMem)

	activeK, err := s.tenantFeature.HasActiveTenantForKeuskupan(ctx, k.ID)
	s.Require().NoError(err)
	s.True(activeK)

	activeP, err := s.tenantFeature.HasActiveTenantForParoki(ctx, p.ID)
	s.Require().NoError(err)
	s.True(activeP)

	listed, err := s.tenantFeature.ListTenantMembers(ctx, authx.Principal{
		UserID: u1.ID,
		Roles:  []string{user.RoleSuperAdmin},
	}, pTenant.ID, "", "", 10)
	s.Require().NoError(err)
	s.Len(listed, 3)
}

func (s *TenantSuite) TestTerritory_WilayahAndLingkungan() {
	ctx := context.Background()
	k, p := s.seedRefHierarchy("terr")

	s.loginViaOTP("admin@paroki.org")
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "keuskupan",
		KeuskupanID: k.ID,
	})
	s.Created()
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: k.ID,
		ParokiID:    &p.ID,
	})
	s.Created()
	pTenant := testutil.DecodeAs[domain.TenantResponse](s).Data

	regularUser, err := s.userFeature.EnsureUser(ctx, "user-terr@paroki.org", "Regular", "", "email", "user-terr@paroki.org")
	s.Require().NoError(err)
	pAdminUser, err := s.userFeature.EnsureUser(ctx, "padmin-terr@paroki.org", "Paroki Admin", "", "email", "padmin-terr@paroki.org")
	s.Require().NoError(err)

	_, err = s.tenantFeature.EnsureParokiTenantMember(ctx, p.ID, regularUser.ID)
	s.Require().NoError(err)

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", pTenant.ID), http.MethodPost, domain.AddTenantMemberRequest{
		UserID: &pAdminUser.ID,
		Role:   "admin",
	})
	s.Created()

	// Regular user cannot create wilayah -> 403
	s.loginViaOTP(regularUser.Email)
	s.SetHeader("X-Paroki-Id", p.ID.String())
	s.Request("/api/tenant/wilayah", http.MethodPost, domain.TenantCreateWilayahRequest{
		Kode: 1,
		Slug: "wil-utara",
		Nama: "Wilayah Utara",
	})
	s.Forbidden()

	// Paroki admin creates wilayah -> 201
	s.loginViaOTP(pAdminUser.Email)
	s.SetHeader("X-Paroki-Id", p.ID.String())
	s.Request("/api/tenant/wilayah", http.MethodPost, domain.TenantCreateWilayahRequest{
		Kode: 1,
		Slug: "Wil Utara",
		Nama: "Wilayah Utara",
	})
	s.Created()
	w := testutil.DecodeAs[domain.TenantWilayahResponse](s).Data
	s.Equal(1, w.Kode)
	s.Equal("wil-utara", w.Slug)

	// Duplicate kode -> 409 TENANT_CODE_CONFLICT
	s.Request("/api/tenant/wilayah", http.MethodPost, domain.TenantCreateWilayahRequest{
		Kode: 1,
		Slug: "wil-utara",
		Nama: "Dup",
	})
	s.Conflict()
	s.Equal("TENANT_CODE_CONFLICT", s.GetErrorResponse().Error.Code)

	// Create lingkungan under w -> 201
	s.Request("/api/tenant/lingkungan", http.MethodPost, domain.TenantCreateLingkunganRequest{
		WilayahID: w.ID,
		Kode:      1,
		Slug:      "ling-1",
		Nama:      "Lingkungan Satu",
	})
	s.Created()
	l := testutil.DecodeAs[domain.TenantLingkunganResponse](s).Data

	// Regular user can read wilayah & lingkungan
	s.loginViaOTP(regularUser.Email)
	s.SetHeader("X-Paroki-Id", p.ID.String())
	s.Request("/api/tenant/wilayah/search", http.MethodPost, domain.TenantSearchWilayahRequest{})
	s.OK()
	wPaged := s.PagedResponse()
	s.Len(wPaged.Data, 1)

	s.Request("/api/tenant/lingkungan/"+l.ID.String(), http.MethodGet, nil)
	s.OK()

	// Exact-match filter.slug search on wilayah & lingkungan
	s.Request("/api/tenant/wilayah/search", http.MethodPost, domain.TenantSearchWilayahRequest{
		Filter: &domain.TenantWilayahSearchFilter{Slug: "WIL-UTARA"},
	})
	s.OK()
	s.Len(s.PagedResponse().Data, 1)

	s.Request("/api/tenant/wilayah/search", http.MethodPost, domain.TenantSearchWilayahRequest{
		Filter: &domain.TenantWilayahSearchFilter{Slug: "wil-ut"},
	})
	s.OK()
	s.Empty(s.PagedResponse().Data)

	s.Request("/api/tenant/lingkungan/search", http.MethodPost, domain.TenantSearchLingkunganRequest{
		Filter: &domain.TenantLingkunganSearchFilter{Slug: "LING-1"},
	})
	s.OK()
	s.Len(s.PagedResponse().Data, 1)

	// Paroki admin cannot delete wilayah while lingkungan exists -> 409 TENANT_IN_USE
	s.loginViaOTP(pAdminUser.Email)
	s.SetHeader("X-Paroki-Id", p.ID.String())
	s.Request("/api/tenant/wilayah/"+w.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("TENANT_IN_USE", s.GetErrorResponse().Error.Code)

	// Delete lingkungan, then delete wilayah, then reactivate wilayah
	s.Request("/api/tenant/lingkungan/"+l.ID.String(), http.MethodDelete, nil)
	s.NoContent()
	s.Request("/api/tenant/wilayah/"+w.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/tenant/wilayah", http.MethodPost, domain.TenantCreateWilayahRequest{
		Kode: 1,
		Slug: "wil-utara",
		Nama: "Wilayah Utara Reborn",
	})
	s.Created()
	reborn := testutil.DecodeAs[domain.TenantWilayahResponse](s).Data
	s.Equal(w.ID, reborn.ID)
	s.Equal("Wilayah Utara Reborn", reborn.Nama)
}

func (s *TenantSuite) TestDeleteTenant_RevokesCasbinAndSuspendedGetCurrent() {
	ctx := context.Background()
	k, p := s.seedRefHierarchy("del")
	adminUser, err := s.userFeature.EnsureUser(ctx, "padmin-del@paroki.org", "Admin Del", "", "email", "")
	s.Require().NoError(err)

	s.loginViaOTP("admin@paroki.org")

	// Onboard paroki tenant and add admin member
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: k.ID,
		ParokiID:    &p.ID,
	})
	s.Created()
	t := testutil.DecodeAs[domain.TenantResponse](s).Data

	roleAdmin := "admin"
	s.Request("/api/tenant/tenants/"+t.ID.String()+"/members", http.MethodPost, domain.AddTenantMemberRequest{
		UserID: &adminUser.ID,
		Role:   roleAdmin,
	})
	s.Created()

	hasRole, err := s.enforcer.HasRoleInDomain(authz.UserSubject(adminUser.ID), tenant.RoleParokiAdmin, authz.ParokiDomain(p.ID))
	s.Require().NoError(err)
	s.True(hasRole)

	// Suspend tenant -> GetCurrentTenant returns 403 TENANT_SUSPENDED
	suspended := "suspended"
	s.Request("/api/tenant/tenants/"+t.ID.String(), http.MethodPatch, domain.UpdateTenantRequest{
		Status: &suspended,
	})
	s.OK()

	s.SetHeader("X-Paroki-Id", p.ID.String())
	s.Request("/api/tenant/current", http.MethodGet, nil)
	s.Forbidden()
	s.Equal("TENANT_SUSPENDED", s.GetErrorResponse().Error.Code)
	s.SetHeader("X-Paroki-Id", "")

	// Delete tenant -> revokes Casbin role and deletes tenant_members
	s.Request("/api/tenant/tenants/"+t.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	hasRole, err = s.enforcer.HasRoleInDomain(authz.UserSubject(adminUser.ID), tenant.RoleParokiAdmin, authz.ParokiDomain(p.ID))
	s.Require().NoError(err)
	s.False(hasRole)

	// Reactivate tenant -> old member is gone
	s.Request("/api/tenant/tenants", http.MethodPost, domain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: k.ID,
		ParokiID:    &p.ID,
	})
	s.Created()
	reborn := testutil.DecodeAs[domain.TenantResponse](s).Data
	s.Equal(t.ID, reborn.ID)

	s.Request("/api/tenant/tenants/"+reborn.ID.String()+"/members/search", http.MethodPost, domain.SearchTenantMembersRequest{})
	s.OK()
	s.Empty(s.PagedResponse().Data)
}
