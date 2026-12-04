package ref_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/tenantmember"
	"github.com/paroki/domus/ent/umat"
	"github.com/paroki/domus/ent/umatsakramen"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/ref/domain"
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

type RefFeatureSuite struct {
	testutil.ApiTestSuite[any]
	client      *ent.Client
	enforcer    *authz.Enforcer
	sender      *stubOTPSender
	userFeature *user.Feature
	refFeature  *ref.Feature
}

func TestRefFeatureSuite(t *testing.T) {
	suite.Run(t, new(RefFeatureSuite))
}

func (s *RefFeatureSuite) SetupTest() {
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

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.WithFeatures(s.userFeature, s.refFeature)
}

func (s *RefFeatureSuite) loginViaOTP(email string) {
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

func (s *RefFeatureSuite) seedParokiAdmin(keuskupanID, parokiID uuid.UUID, email, name string) *userdomain.UserResponse {
	ctx := context.Background()
	u, err := s.userFeature.EnsureUser(ctx, email, name, "", "email", email)
	s.Require().NoError(err)
	t, err := s.client.Tenant.Create().
		SetScopeType("paroki").
		SetKeuskupanID(keuskupanID).
		SetParokiID(parokiID).
		SetStatus("active").
		Save(ctx)
	s.Require().NoError(err)
	_, err = s.client.TenantMember.Create().
		SetTenantID(t.ID).
		SetUserID(u.ID).
		SetRole(tenantmember.RoleAdmin).
		Save(ctx)
	s.Require().NoError(err)
	s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(u.ID), "tenant:paroki-admin", authz.ParokiDomain(parokiID)))
	return u
}

func (s *RefFeatureSuite) TestKeuskupanCRUD_ReactivationAndDeleteGuard() {
	s.loginViaOTP("admin@paroki.org")

	// Create Keuskupan with mixed-case slug and local phone.
	telepon := "0812-3456-7890"
	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode:    1,
		Slug:    "  KAJ  ",
		Nama:    "Keuskupan Agung Jakarta",
		Telepon: &telepon,
	})
	s.Created()
	created := testutil.DecodeAs[domain.KeuskupanResponse](s).Data
	s.Equal(1, created.Kode)
	s.Equal("kaj", created.Slug)
	s.Require().NotNil(created.Telepon)
	s.Equal("+6281234567890", *created.Telepon)

	// Duplicate kode returns 409 REF_CODE_CONFLICT.
	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode: 1,
		Slug: "kaj",
		Nama: "Duplicate",
	})
	s.Conflict()
	errResp := s.GetErrorResponse()
	s.Equal("REF_CODE_CONFLICT", errResp.Error.Code)

	// Search & Get.
	s.Request("/api/ref/keuskupan/search", http.MethodPost, domain.SearchKeuskupanRequest{Q: "Jakarta"})
	s.OK()
	list := testutil.DecodeAs[[]domain.KeuskupanResponse](s).Data
	s.Len(list, 1)

	s.Request("/api/ref/keuskupan/"+created.ID.String(), http.MethodGet, nil)
	s.OK()

	// Delete & Reactivate.
	s.Request("/api/ref/keuskupan/"+created.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode: 1,
		Slug: "kaj",
		Nama: "KAJ Reactivated",
	})
	s.Created()
	reactivated := testutil.DecodeAs[domain.KeuskupanResponse](s).Data
	s.Equal(created.ID, reactivated.ID)
	s.Equal("KAJ Reactivated", reactivated.Nama)
	s.True(reactivated.Active)

	// Create Paroki under Keuskupan -> DELETE Keuskupan blocked with 409 REF_IN_USE.
	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID: reactivated.ID,
		Kode:        101,
		Slug:        "p-katedral",
		Nama:        "Paroki Katedral",
	})
	s.Created()

	s.Request("/api/ref/keuskupan/"+reactivated.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// Regular user can read but cannot write.
	_, err := s.userFeature.EnsureUser(context.Background(), "viewer@paroki.org", "Viewer", "", "email", "viewer@paroki.org")
	s.Require().NoError(err)
	s.loginViaOTP("viewer@paroki.org")

	s.Request("/api/ref/keuskupan/"+reactivated.ID.String(), http.MethodGet, nil)
	s.OK()
	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode: 2,
		Slug: "kas",
		Nama: "Semarang",
	})
	s.Forbidden()
}

func (s *RefFeatureSuite) TestParokiCRUD_ProfileUpdateAndMemberOnly() {
	s.loginViaOTP("admin@paroki.org")

	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode: 1,
		Slug: "kaj",
		Nama: "KAJ",
	})
	s.Created()
	d := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID: d.ID,
		Kode:        101,
		Slug:        "p-01",
		Nama:        "Paroki Satu",
	})
	s.Created()
	p1 := testutil.DecodeAs[domain.ParokiResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID: d.ID,
		Kode:        102,
		Slug:        "p-02",
		Nama:        "Paroki Dua",
	})
	s.Created()

	// Seed alice@paroki.org as tenant:paroki-admin of p1.
	s.seedParokiAdmin(d.ID, p1.ID, "alice@paroki.org", "Alice")

	// Alice logs in -> GET /api/me includes tenant:paroki-admin in roles.
	s.loginViaOTP("alice@paroki.org")
	s.Request("/api/me", http.MethodGet, nil)
	s.OK()
	me := testutil.DecodeAs[userdomain.UserResponse](s).Data
	s.Require().NotNil(me.ActiveParokiID)
	s.Equal(p1.ID, *me.ActiveParokiID)
	s.Contains(me.Roles, "tenant:paroki-admin")

	// Alice can update profile fields on PATCH /api/ref/paroki/:id.
	newNama := "Paroki Satu Updated"
	s.Request("/api/ref/paroki/"+p1.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{
		Nama: &newNama,
	})
	s.OK()
	updated := testutil.DecodeAs[domain.ParokiResponse](s).Data
	s.Equal(newNama, updated.Nama)

	// Paroki admin cannot change kode on PATCH /:id.
	newKode := 999
	s.Request("/api/ref/paroki/"+p1.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{
		Kode: &newKode,
	})
	s.Forbidden()
	s.Equal("REF_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// memberOnly search returns only p1 for alice.
	memberOnly := true
	s.Request("/api/ref/paroki/search", http.MethodPost, domain.SearchParokiRequest{
		Filter: &domain.ParokiSearchFilter{MemberOnly: &memberOnly},
	})
	s.OK()
	myParoki := testutil.DecodeAs[[]domain.ParokiResponse](s).Data
	s.Len(myParoki, 1)
	s.Equal(p1.ID, myParoki[0].ID)

	// Wilayah under p1 blocks DELETE /api/ref/paroki/:id with 409 REF_IN_USE.
	_, err := s.client.Wilayah.Create().SetParokiID(p1.ID).SetKode(1).SetSlug("z-1").SetNama("Wilayah 1").Save(context.Background())
	s.Require().NoError(err)

	s.loginViaOTP("admin@paroki.org")
	s.Request("/api/ref/paroki/"+p1.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)
}

func (s *RefFeatureSuite) TestParokiDelete_SucceedsWhenUnused() {
	s.loginViaOTP("admin@paroki.org")

	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{Kode: 1, Slug: "kaj", Nama: "KAJ"})
	s.Created()
	d := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{KeuskupanID: d.ID, Kode: 101, Slug: "p-agent", Nama: "Paroki Agent"})
	s.Created()
	p := testutil.DecodeAs[domain.ParokiResponse](s).Data

	s.Request("/api/ref/paroki/"+p.ID.String(), http.MethodDelete, nil)
	s.NoContent()
}

func (s *RefFeatureSuite) TestFacadeHelpers() {
	ctx := context.Background()
	d, err := s.client.Keuskupan.Create().SetKode(1).SetSlug("kaj").SetNama("KAJ").Save(ctx)
	s.Require().NoError(err)
	p1, err := s.client.Paroki.Create().SetKeuskupanID(d.ID).SetKode(101).SetSlug("p1").SetNama("P1").Save(ctx)
	s.Require().NoError(err)

	gotP, err := s.refFeature.GetParoki(ctx, p1.ID)
	s.Require().NoError(err)
	s.Equal(p1.ID, gotP.ID)
}

func (s *RefFeatureSuite) setupTwoParokiWithAliceAdmin() (domain.ParokiResponse, domain.ParokiResponse) {
	s.loginViaOTP("admin@paroki.org")
	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{Kode: 1, Slug: "kaj", Nama: "KAJ"})
	s.Created()
	d := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{KeuskupanID: d.ID, Kode: 101, Slug: "p-01", Nama: "Paroki 1"})
	s.Created()
	p1 := testutil.DecodeAs[domain.ParokiResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{KeuskupanID: d.ID, Kode: 102, Slug: "p-02", Nama: "Paroki 2"})
	s.Created()
	p2 := testutil.DecodeAs[domain.ParokiResponse](s).Data

	s.seedParokiAdmin(d.ID, p1.ID, "alice@paroki.org", "Alice")
	return p1, p2
}

func (s *RefFeatureSuite) TestLookup_HybridGlobalAndParokiOverride() {
	p1, _ := s.setupTwoParokiWithAliceAdmin()

	// SuperAdmin creates global lookup.
	s.Request("/api/ref/lookups", http.MethodPost, domain.CreateLookupRequest{
		Category:  "SACRAMENT",
		Code:      "BAPTISM",
		Label:     "Baptism",
		SortOrder: 1,
		Global:    true,
	})
	s.Created()
	globalRow := testutil.DecodeAs[domain.LookupResponse](s).Data
	s.Nil(globalRow.ParokiID)
	s.Equal("sacrament", globalRow.Category)
	s.Equal("baptism", globalRow.Code)

	// Alice cannot create or update global lookup.
	s.loginViaOTP("alice@paroki.org")
	s.Request("/api/ref/lookups", http.MethodPost, domain.CreateLookupRequest{
		Category: "sacrament",
		Code:     "confirmation",
		Label:    "Confirmation",
		Global:   true,
	})
	s.Forbidden()
	newLabel := "Hacked"
	s.Request("/api/ref/lookups/"+globalRow.ID.String(), http.MethodPatch, domain.UpdateLookupRequest{Label: &newLabel})
	s.Forbidden()

	// Alice creates paroki override for (sacrament, baptism).
	s.Request("/api/ref/lookups", http.MethodPost, domain.CreateLookupRequest{
		Category:  "sacrament",
		Code:      "baptism",
		Label:     "Baptis Paroki",
		SortOrder: 1,
	})
	s.Created()
	parokiRow := testutil.DecodeAs[domain.LookupResponse](s).Data
	s.Require().NotNil(parokiRow.ParokiID)
	s.Equal(p1.ID, *parokiRow.ParokiID)

	// Search scope=all merges and overrides global with paroki row.
	s.Request("/api/ref/lookups/search", http.MethodPost, domain.SearchLookupsRequest{
		Filter: &domain.LookupSearchFilter{Category: "sacrament", Scope: "all"},
	})
	s.OK()
	allRows := testutil.DecodeAs[[]domain.LookupResponse](s).Data
	s.Len(allRows, 1)
	s.Equal("Baptis Paroki", allRows[0].Label)

	// Search scope=global returns global row.
	s.Request("/api/ref/lookups/search", http.MethodPost, domain.SearchLookupsRequest{
		Filter: &domain.LookupSearchFilter{Category: "sacrament", Scope: "global"},
	})
	s.OK()
	globalList := testutil.DecodeAs[[]domain.LookupResponse](s).Data
	s.Len(globalList, 1)
	s.Equal("Baptism", globalList[0].Label)

	// SuperAdmin deletes and recreates global lookup -> reactivates cleanly.
	s.loginViaOTP("admin@paroki.org")
	s.Request("/api/ref/lookups/"+globalRow.ID.String(), http.MethodDelete, nil)
	s.NoContent()
	s.Request("/api/ref/lookups", http.MethodPost, domain.CreateLookupRequest{
		Category: "sacrament",
		Code:     "baptism",
		Label:    "Baptism v2",
		Global:   true,
	})
	s.Created()
	reactivated := testutil.DecodeAs[domain.LookupResponse](s).Data
	s.Equal(globalRow.ID, reactivated.ID)
	s.Equal("Baptism v2", reactivated.Label)
}

func (s *RefFeatureSuite) TestLookup_SearchSortOrder() {
	s.setupTwoParokiWithAliceAdmin()
	s.loginViaOTP("alice@paroki.org")

	for _, tc := range []struct {
		code  string
		order int
	}{
		{code: "third", order: 30},
		{code: "first", order: 10},
		{code: "second", order: 20},
	} {
		s.Request("/api/ref/lookups", http.MethodPost, domain.CreateLookupRequest{
			Category:  "status",
			Code:      tc.code,
			Label:     tc.code,
			SortOrder: tc.order,
		})
		s.Created()
	}

	s.Request("/api/ref/lookups/search", http.MethodPost, domain.SearchLookupsRequest{
		Filter: &domain.LookupSearchFilter{Category: "status"},
	})
	s.OK()
	rows := testutil.DecodeAs[[]domain.LookupResponse](s).Data
	s.Require().Len(rows, 3)
	s.Equal("first", rows[0].Code)
	s.Equal("second", rows[1].Code)
	s.Equal("third", rows[2].Code)
}

func (s *RefFeatureSuite) TestKevikepanCRUD_SearchPaginationReactivationAndRBAC() {
	s.loginViaOTP("admin@paroki.org")

	// Create two Keuskupan.
	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode: 1,
		Slug: "kaj",
		Nama: "Keuskupan Agung Jakarta",
	})
	s.Created()
	kaj := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode: 2,
		Slug: "kas",
		Nama: "Keuskupan Agung Semarang",
	})
	s.Created()
	kas := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	// Facade GetKeuskupan.
	gotKaj, err := s.refFeature.GetKeuskupan(context.Background(), kaj.ID)
	s.Require().NoError(err)
	s.Equal(kaj.ID, gotKaj.ID)
	_, err = s.refFeature.GetKeuskupan(context.Background(), uuid.New())
	s.Require().ErrorIs(err, domain.ErrKeuskupanNotFound)

	// Invalid keuskupanId -> 404 REF_KEUSKUPAN_NOT_FOUND.
	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: uuid.New(),
		Kode:        10,
		Slug:        "pusat",
		Nama:        "Kevikepan Pusat",
	})
	s.NotFound()
	s.Equal("REF_KEUSKUPAN_NOT_FOUND", s.GetErrorResponse().Error.Code)

	// Invalid slug -> 422.
	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: kaj.ID,
		Kode:        10,
		Slug:        "A",
		Nama:        "Kevikepan Pusat",
	})
	s.UnprocessableEntity()

	// Create two Kevikepan under KAJ and one under KAS.
	vikep := "RD. Anton"
	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: kaj.ID,
		Kode:        10,
		Slug:        "  PUSAT ",
		Nama:        " Kevikepan Jakarta Pusat ",
		Vikep:       &vikep,
	})
	s.Created()
	pusat := testutil.DecodeAs[domain.KevikepanResponse](s).Data
	s.Equal(10, pusat.Kode)
	s.Equal("pusat", pusat.Slug)
	s.Equal("Kevikepan Jakarta Pusat", pusat.Nama)
	s.Require().NotNil(pusat.Vikep)
	s.Equal("RD. Anton", *pusat.Vikep)

	// Duplicate (keuskupanId, kode) -> 409 REF_CODE_CONFLICT.
	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: kaj.ID,
		Kode:        10,
		Slug:        "pusat",
		Nama:        "Duplicate",
	})
	s.Conflict()
	s.Equal("REF_CODE_CONFLICT", s.GetErrorResponse().Error.Code)

	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: kaj.ID,
		Kode:        11,
		Slug:        "barat",
		Nama:        "Kevikepan Jakarta Barat",
	})
	s.Created()
	barat := testutil.DecodeAs[domain.KevikepanResponse](s).Data

	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: kas.ID,
		Kode:        10,
		Slug:        "pusat",
		Nama:        "Kevikepan Semarang",
	})
	s.Created()

	// Search with keuskupanId filter + keyset pagination.
	s.Request("/api/ref/kevikepan/search", http.MethodPost, domain.SearchKevikepanRequest{
		Filter: &domain.KevikepanSearchFilter{KeuskupanID: &kaj.ID},
		Limit:  1,
	})
	s.OK()
	p1 := s.PagedResponse()
	s.True(p1.Meta.HasMore)
	s.Require().NotEmpty(p1.Meta.NextCursor)

	s.Request("/api/ref/kevikepan/search", http.MethodPost, domain.SearchKevikepanRequest{
		Filter: &domain.KevikepanSearchFilter{KeuskupanID: &kaj.ID},
		Cursor: p1.Meta.NextCursor,
		Limit:  1,
	})
	s.OK()
	p2 := s.PagedResponse()
	s.False(p2.Meta.HasMore)

	// PATCH clear vikep with "".
	empty := ""
	s.Request("/api/ref/kevikepan/"+pusat.ID.String(), http.MethodPatch, domain.UpdateKevikepanRequest{
		Vikep: &empty,
	})
	s.OK()
	updated := testutil.DecodeAs[domain.KevikepanResponse](s).Data
	s.Nil(updated.Vikep)

	// PATCH kode collision -> 409 REF_CODE_CONFLICT.
	dupKode := 11
	s.Request("/api/ref/kevikepan/"+pusat.ID.String(), http.MethodPatch, domain.UpdateKevikepanRequest{
		Kode: &dupKode,
	})
	s.Conflict()
	s.Equal("REF_CODE_CONFLICT", s.GetErrorResponse().Error.Code)

	// Delete Keuskupan blocked by Kevikepan -> 409 REF_IN_USE.
	s.Request("/api/ref/keuskupan/"+kaj.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// Delete Kevikepan -> 204, then reactivate on Create.
	s.Request("/api/ref/kevikepan/"+barat.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/ref/kevikepan/"+barat.ID.String(), http.MethodGet, nil)
	s.NotFound()

	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: kaj.ID,
		Kode:        11,
		Slug:        "barat",
		Nama:        "Kevikepan Barat Reactivated",
	})
	s.Created()
	reactivated := testutil.DecodeAs[domain.KevikepanResponse](s).Data
	s.Equal(barat.ID, reactivated.ID)
	s.Equal("Kevikepan Barat Reactivated", reactivated.Nama)
	s.True(reactivated.Active)

	// Regular user can read but cannot write.
	_, err = s.userFeature.EnsureUser(context.Background(), "viewer@paroki.org", "Viewer", "", "email", "viewer@paroki.org")
	s.Require().NoError(err)
	s.loginViaOTP("viewer@paroki.org")

	s.Request("/api/ref/kevikepan/"+pusat.ID.String(), http.MethodGet, nil)
	s.OK()
	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: kaj.ID,
		Kode:        12,
		Slug:        "timur",
		Nama:        "Timur",
	})
	s.Forbidden()
}

func (s *RefFeatureSuite) TestSipilCRUD_KotaKecamatanKelurahanHierarchyAndFacade() {
	s.loginViaOTP("admin@paroki.org")

	// Create Kota.
	s.Request("/api/ref/kota", http.MethodPost, domain.CreateKotaRequest{
		Kode: 3171,
		Slug: "kota-jakarta-selatan",
		Nama: "Kota Jakarta Selatan",
	})
	s.Created()
	jaksel := testutil.DecodeAs[domain.KotaResponse](s).Data

	s.Request("/api/ref/kota", http.MethodPost, domain.CreateKotaRequest{
		Kode: 3172,
		Slug: "kota-jakarta-timur",
		Nama: "Kota Jakarta Timur",
	})
	s.Created()
	jaktim := testutil.DecodeAs[domain.KotaResponse](s).Data

	// Create Kecamatan under jaksel.
	s.Request("/api/ref/kecamatan", http.MethodPost, domain.CreateKecamatanRequest{
		KotaID: jaksel.ID,
		Kode:   317101,
		Slug:   "tebet",
		Nama:   "Tebet",
	})
	s.Created()
	tebet := testutil.DecodeAs[domain.KecamatanResponse](s).Data

	// Create Kelurahan under tebet with kodePos validation.
	tooLongPos := "12345678901"
	s.Request("/api/ref/kelurahan", http.MethodPost, domain.CreateKelurahanRequest{
		KecamatanID: tebet.ID,
		Kode:        31710101,
		Slug:        "tebet-barat",
		Nama:        "Tebet Barat",
		KodePos:     &tooLongPos,
	})
	s.UnprocessableEntity()

	kodePos := "12810"
	s.Request("/api/ref/kelurahan", http.MethodPost, domain.CreateKelurahanRequest{
		KecamatanID: tebet.ID,
		Kode:        31710101,
		Slug:        "tebet-barat",
		Nama:        "Tebet Barat",
		KodePos:     &kodePos,
	})
	s.Created()
	tebetBarat := testutil.DecodeAs[domain.KelurahanResponse](s).Data
	s.Require().NotNil(tebetBarat.KodePos)
	s.Equal("12810", *tebetBarat.KodePos)

	// Clear kodePos via PATCH "".
	empty := ""
	s.Request("/api/ref/kelurahan/"+tebetBarat.ID.String(), http.MethodPatch, domain.UpdateKelurahanRequest{
		KodePos: &empty,
	})
	s.OK()
	cleared := testutil.DecodeAs[domain.KelurahanResponse](s).Data
	s.Nil(cleared.KodePos)

	// Facade hierarchy validation.
	ctx := context.Background()
	_, err := s.refFeature.ValidateKota(ctx, jaksel.ID)
	s.Require().NoError(err)
	_, err = s.refFeature.ValidateKecamatan(ctx, jaksel.ID, tebet.ID)
	s.Require().NoError(err)
	_, err = s.refFeature.ValidateKecamatan(ctx, jaktim.ID, tebet.ID)
	s.Require().ErrorIs(err, domain.ErrKecamatanNotFound)
	_, err = s.refFeature.ValidateKelurahan(ctx, tebet.ID, tebetBarat.ID)
	s.Require().NoError(err)
	_, err = s.refFeature.ValidateKelurahan(ctx, uuid.New(), tebetBarat.ID)
	s.Require().ErrorIs(err, domain.ErrKelurahanNotFound)

	// 409 REF_IN_USE guards.
	s.Request("/api/ref/kota/"+jaksel.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	s.Request("/api/ref/kecamatan/"+tebet.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// Delete bottom-up succeeds.
	s.Request("/api/ref/kelurahan/"+tebetBarat.ID.String(), http.MethodDelete, nil)
	s.NoContent()
	s.Request("/api/ref/kecamatan/"+tebet.ID.String(), http.MethodDelete, nil)
	s.NoContent()
	s.Request("/api/ref/kota/"+jaksel.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	// Reactivate Kota.
	s.Request("/api/ref/kota", http.MethodPost, domain.CreateKotaRequest{
		Kode: 3171,
		Slug: "kota-jakarta-selatan",
		Nama: "Jakarta Selatan Reactivated",
	})
	s.Created()
	jakselReactivated := testutil.DecodeAs[domain.KotaResponse](s).Data
	s.Equal(jaksel.ID, jakselReactivated.ID)

	// Regular user can search/get sipil, cannot write.
	_, err = s.userFeature.EnsureUser(context.Background(), "sipil-viewer@paroki.org", "Sipil Viewer", "", "email", "sipil-viewer@paroki.org")
	s.Require().NoError(err)
	s.loginViaOTP("sipil-viewer@paroki.org")

	s.Request("/api/ref/kota/search", http.MethodPost, domain.SearchKotaRequest{Q: "Selatan"})
	s.OK()
	s.Request("/api/ref/kota", http.MethodPost, domain.CreateKotaRequest{
		Kode: 3173,
		Slug: "kota-jakarta-barat",
		Nama: "Jakarta Barat",
	})
	s.Forbidden()
}

func (s *RefFeatureSuite) TestParokiEnrichment_HierarchyClearingAndDeleteGuards() {
	s.loginViaOTP("admin@paroki.org")

	// Setup Keuskupan, Kevikepan, and Sipil hierarchy.
	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{Kode: 1, Slug: "kaj", Nama: "KAJ"})
	s.Created()
	kaj := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{Kode: 2, Slug: "kas", Nama: "KAS"})
	s.Created()
	kas := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{KeuskupanID: kaj.ID, Kode: 10, Slug: "pusat", Nama: "Pusat"})
	s.Created()
	kevKaj := testutil.DecodeAs[domain.KevikepanResponse](s).Data

	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{KeuskupanID: kas.ID, Kode: 11, Slug: "semarang", Nama: "Semarang"})
	s.Created()
	kevKas := testutil.DecodeAs[domain.KevikepanResponse](s).Data

	s.Request("/api/ref/kota", http.MethodPost, domain.CreateKotaRequest{Kode: 3171, Slug: "jakarta-pusat", Nama: "Jakarta Pusat"})
	s.Created()
	kota := testutil.DecodeAs[domain.KotaResponse](s).Data

	s.Request("/api/ref/kecamatan", http.MethodPost, domain.CreateKecamatanRequest{KotaID: kota.ID, Kode: 317101, Slug: "gambir", Nama: "Gambir"})
	s.Created()
	kec := testutil.DecodeAs[domain.KecamatanResponse](s).Data

	s.Request("/api/ref/kelurahan", http.MethodPost, domain.CreateKelurahanRequest{KecamatanID: kec.ID, Kode: 31710101, Slug: "gambir", Nama: "Gambir"})
	s.Created()
	kel := testutil.DecodeAs[domain.KelurahanResponse](s).Data

	// Kevikepan from different Keuskupan -> 422.
	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID: kaj.ID,
		KevikepanID: &kevKas.ID,
		Kode:        100,
		Slug:        "p-bad-kev",
		Nama:        "Bad Kev",
	})
	s.UnprocessableEntity()

	// Seed status_paroki lookup "paroki".
	s.Request("/api/ref/lookups", http.MethodPost, domain.CreateLookupRequest{
		Category: "status_paroki",
		Code:     "paroki",
		Label:    "Paroki",
		Global:   true,
	})
	s.Created()

	// Create parent Paroki with default timezone ("Asia/Makassar").
	lat := -6.1695
	lng := 106.8331
	kodeResmi := "KAJ-001"
	status := "paroki"
	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID:  kaj.ID,
		KevikepanID:  &kevKaj.ID,
		Kode:         101,
		Slug:         "p-katedral",
		KodeResmi:    &kodeResmi,
		Nama:         "Paroki Katedral",
		KotaID:       &kota.ID,
		KecamatanID:  &kec.ID,
		KelurahanID:  &kel.ID,
		Latitude:     &lat,
		Longitude:    &lng,
		StatusParoki: &status,
	})
	s.Created()
	parent := testutil.DecodeAs[domain.ParokiResponse](s).Data
	s.Require().NotNil(parent.KevikepanID)
	s.Equal(kevKaj.ID, *parent.KevikepanID)
	s.Require().NotNil(parent.KodeResmi)
	s.Equal("KAJ-001", *parent.KodeResmi)

	// Search by KevikepanID filter.
	s.Request("/api/ref/paroki/search", http.MethodPost, domain.SearchParokiRequest{
		Filter: &domain.ParokiSearchFilter{KevikepanID: &kevKaj.ID},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.ParokiResponse](s).Data, 1)

	// Delete guards: Kevikepan, Kota, Kecamatan, Kelurahan in use -> 409 REF_IN_USE.
	s.Request("/api/ref/kevikepan/"+kevKaj.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	s.Request("/api/ref/kelurahan/"+kel.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// Create child Paroki under parent.
	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID: kaj.ID,
		IndukID:     &parent.ID,
		Kode:        102,
		Slug:        "p-stasi",
		Nama:        "Stasi Katedral",
	})
	s.Created()
	child := testutil.DecodeAs[domain.ParokiResponse](s).Data

	// 1-level induk_id guard: grandchild -> 422, parent becoming child -> 422, self -> 422.
	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID: kaj.ID,
		IndukID:     &child.ID,
		Kode:        103,
		Slug:        "p-grandchild",
		Nama:        "Grandchild",
	})
	s.UnprocessableEntity()

	s.Request("/api/ref/paroki/"+parent.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{
		IndukID: &child.ID,
	})
	s.UnprocessableEntity()

	s.Request("/api/ref/paroki/"+parent.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{
		IndukID: &parent.ID,
	})
	s.UnprocessableEntity()

	// Delete parent blocked by child Paroki -> 409 REF_IN_USE.
	s.Request("/api/ref/paroki/"+parent.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// Coordinate validation & clearCoordinates.
	badLat := 91.0
	s.Request("/api/ref/paroki/"+parent.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{Latitude: &badLat})
	s.UnprocessableEntity()
	clearTrue := true
	s.Request("/api/ref/paroki/"+parent.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{
		ClearCoordinates: &clearTrue,
		Latitude:         &lat,
	})
	s.UnprocessableEntity()

	// Cascade clear kotaId via uuid.Nil clears kecamatanId & kelurahanId, plus clearCoordinates.
	nilID := uuid.Nil
	s.Request("/api/ref/paroki/"+parent.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{
		KotaID:           &nilID,
		ClearCoordinates: &clearTrue,
	})
	s.OK()
	cleared := testutil.DecodeAs[domain.ParokiResponse](s).Data
	s.Nil(cleared.KotaID)
	s.Nil(cleared.KecamatanID)
	s.Nil(cleared.KelurahanID)
	s.Nil(cleared.Latitude)
	s.Nil(cleared.Longitude)

	// Role boundary: tenant:paroki-admin cannot edit structural fields via PATCH /paroki/:id -> 403 REF_FORBIDDEN.
	s.seedParokiAdmin(kaj.ID, parent.ID, "alice-200@paroki.org", "Alice")

	s.loginViaOTP("alice-200@paroki.org")
	s.Request("/api/ref/paroki/"+parent.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{
		KodeResmi: &kodeResmi,
	})
	s.Forbidden()
	s.Equal("REF_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Paroki admin CAN update profile & domicile fields via PATCH /paroki/:id.
	fax := "+62-21-3456789"
	s.Request("/api/ref/paroki/"+parent.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{
		KotaID:      &kota.ID,
		KecamatanID: &kec.ID,
		KelurahanID: &kel.ID,
		Fax:         &fax,
	})
	s.OK()
	prof := testutil.DecodeAs[domain.ParokiResponse](s).Data
	s.Require().NotNil(prof.Fax)
	s.Equal("+62-21-3456789", *prof.Fax)
	s.Require().NotNil(prof.KelurahanID)
	s.Equal(kel.ID, *prof.KelurahanID)
}

func (s *RefFeatureSuite) TestRefDeleteGuards_UmatReferences() {
	s.loginViaOTP("admin@paroki.org")
	ctx := context.Background()

	// Setup keuskupan, kota, kecamatan, kelurahan, paroki, wilayah, lingkungan.
	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{Kode: 1, Slug: "kaj-guard", Nama: "KAJ Guard"})
	s.Created()
	keuskupan := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	s.Request("/api/ref/kota", http.MethodPost, domain.CreateKotaRequest{Kode: 1, Slug: "jkt-guard", Nama: "Jakarta Guard"})
	s.Created()
	kota := testutil.DecodeAs[domain.KotaResponse](s).Data

	s.Request("/api/ref/kecamatan", http.MethodPost, domain.CreateKecamatanRequest{KotaID: kota.ID, Kode: 10, Slug: "kec-guard", Nama: "Kecamatan Guard"})
	s.Created()
	kec := testutil.DecodeAs[domain.KecamatanResponse](s).Data

	s.Request("/api/ref/kelurahan", http.MethodPost, domain.CreateKelurahanRequest{KecamatanID: kec.ID, Kode: 100, Slug: "kel-guard", Nama: "Kelurahan Guard"})
	s.Created()
	kel := testutil.DecodeAs[domain.KelurahanResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID: keuskupan.ID,
		Kode:        101,
		Slug:        "paroki-guard",
		Nama:        "Paroki Guard",
	})
	s.Created()
	paroki := testutil.DecodeAs[domain.ParokiResponse](s).Data

	wil, err := s.client.Wilayah.Create().SetParokiID(paroki.ID).SetKode(1).SetSlug("w1").SetNama("Wilayah 1").Save(ctx)
	s.Require().NoError(err)

	ling, err := s.client.Lingkungan.Create().SetParokiID(paroki.ID).SetWilayahID(wil.ID).SetKode(1).SetSlug("l1").SetNama("Lingkungan 1").Save(ctx)
	s.Require().NoError(err)

	// Create Keluarga + Umat + UmatSakramen referencing these ref entities.
	keluargaRow, err := s.client.Keluarga.Create().
		SetParokiID(paroki.ID).
		SetNomorRegistrasi("KK-2026-000001").
		SetWilayahID(wil.ID).
		SetLingkunganID(ling.ID).
		SetKotaID(kota.ID).
		SetKecamatanID(kec.ID).
		SetKelurahanID(kel.ID).
		SetNamaKeluarga("Keluarga Guard").
		Save(ctx)
	s.Require().NoError(err)

	umatRow, err := s.client.Umat.Create().
		SetParokiID(paroki.ID).
		SetNomorInduk("NIU-2026-000001").
		SetKeluargaID(keluargaRow.ID).
		SetWilayahID(wil.ID).
		SetLingkunganID(ling.ID).
		SetKotaID(kota.ID).
		SetKecamatanID(kec.ID).
		SetKelurahanID(kel.ID).
		SetNama("Umat Guard").
		SetJenisKelamin(umat.JenisKelaminPria).
		Save(ctx)
	s.Require().NoError(err)

	sakramenRow, err := s.client.UmatSakramen.Create().
		SetParokiID(paroki.ID).
		SetUmatID(umatRow.ID).
		SetJenis(umatsakramen.JenisBaptis).
		SetKeuskupanID(keuskupan.ID).
		SetParokiSakramenID(paroki.ID).
		Save(ctx)
	s.Require().NoError(err)

	// All referenced entities must fail delete with 409 REF_IN_USE.
	s.loginViaOTP("admin@paroki.org")
	for _, path := range []string{
		"/api/ref/kelurahan/" + kel.ID.String(),
		"/api/ref/kecamatan/" + kec.ID.String(),
		"/api/ref/kota/" + kota.ID.String(),
		"/api/ref/paroki/" + paroki.ID.String(),
		"/api/ref/keuskupan/" + keuskupan.ID.String(),
	} {
		s.Request(path, http.MethodDelete, nil)
		s.Conflict()
		s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)
	}

	// Clean up UmatSakramen and soft-delete Umat + Keluarga -> deletes succeed.
	s.Require().NoError(s.client.UmatSakramen.DeleteOneID(sakramenRow.ID).Exec(ctx))
	now := time.Now().UTC()
	s.Require().NoError(s.client.Umat.UpdateOneID(umatRow.ID).SetDeletedAt(now).Exec(ctx))
	s.Require().NoError(s.client.Keluarga.UpdateOneID(keluargaRow.ID).SetDeletedAt(now).Exec(ctx))
	s.Require().NoError(s.client.Lingkungan.UpdateOneID(ling.ID).SetDeletedAt(now).Exec(ctx))
	s.Require().NoError(s.client.Wilayah.UpdateOneID(wil.ID).SetDeletedAt(now).Exec(ctx))

	s.Require().NoError(s.client.Tenant.Update().SetDeletedAt(time.Now().UTC()).Exec(ctx))
	for _, path := range []string{
		"/api/ref/kelurahan/" + kel.ID.String(),
		"/api/ref/kecamatan/" + kec.ID.String(),
		"/api/ref/kota/" + kota.ID.String(),
		"/api/ref/paroki/" + paroki.ID.String(),
		"/api/ref/keuskupan/" + keuskupan.ID.String(),
	} {
		s.Request(path, http.MethodDelete, nil)
		s.NoContent()
	}
}

func (s *RefFeatureSuite) TestKeuskupanAdmin_DirectoryAuthorityAndTenantDeleteGuards() {
	ctx := context.Background()
	s.loginViaOTP("admin@paroki.org")

	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{Kode: 1, Slug: "kaj-ka", Nama: "KAJ"})
	s.Created()
	k1 := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{Kode: 2, Slug: "kbg-ka", Nama: "Bogor"})
	s.Created()
	k2 := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	kAdmin, err := s.userFeature.EnsureUser(ctx, "kadmin@paroki.org", "Keuskupan Admin", "", "email", "kadmin@paroki.org")
	s.Require().NoError(err)
	_, err = s.client.Tenant.Create().SetScopeType("keuskupan").SetKeuskupanID(k1.ID).SetStatus("active").Save(ctx)
	s.Require().NoError(err)
	s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(kAdmin.ID), "tenant:keuskupan-admin", authz.KeuskupanDomain(k1.ID)))

	// DeleteKeuskupan is blocked by active Tenant -> 409 REF_IN_USE
	s.Request("/api/ref/keuskupan/"+k1.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	s.loginViaOTP("kadmin@paroki.org")
	s.SetHeader("X-Keuskupan-Id", k1.ID.String())
	defer s.SetHeader("X-Keuskupan-Id", "")

	// keuskupan-admin can create/update/delete kevikepan in k1
	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: k1.ID,
		Kode:        10,
		Slug:        "vik-pusat",
		Nama:        "Kevikepan Pusat",
	})
	s.Created()
	kev := testutil.DecodeAs[domain.KevikepanResponse](s).Data

	// keuskupan-admin CANNOT create kevikepan in k2 -> 403
	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: k2.ID,
		Kode:        11,
		Slug:        "vik-k2",
		Nama:        "Kevikepan K2",
	})
	s.Forbidden()

	// keuskupan-admin can create and update paroki in k1
	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID: k1.ID,
		KevikepanID: &kev.ID,
		Kode:        101,
		Slug:        "p-ka",
		Nama:        "Paroki KA",
	})
	s.Created()
	par := testutil.DecodeAs[domain.ParokiResponse](s).Data

	s.Request("/api/ref/paroki/"+par.ID.String(), http.MethodPatch, domain.UpdateParokiRequest{
		Nama: new("Paroki KA Updated"),
	})
	s.OK()

	// keuskupan-admin can update their own keuskupan k1, but NOT k2, and CANNOT create/delete keuskupan
	s.Request("/api/ref/keuskupan/"+k1.ID.String(), http.MethodPatch, domain.UpdateKeuskupanRequest{
		Nama: new("Keuskupan K1 Updated"),
	})
	s.OK()
	s.Equal("Keuskupan K1 Updated", testutil.DecodeAs[domain.KeuskupanResponse](s).Data.Nama)

	s.Request("/api/ref/keuskupan/"+k2.ID.String(), http.MethodPatch, domain.UpdateKeuskupanRequest{
		Nama: new("Keuskupan K2 Hacked"),
	})
	s.Forbidden()

	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode: 3,
		Slug: "k3",
		Nama: "Keuskupan K3",
	})
	s.Forbidden()

	s.Request("/api/ref/keuskupan/"+k1.ID.String(), http.MethodDelete, nil)
	s.Forbidden()

	// keuskupan-admin can delete paroki and kevikepan in k1
	s.Request("/api/ref/paroki/"+par.ID.String(), http.MethodDelete, nil)
	s.NoContent()
	s.Request("/api/ref/kevikepan/"+kev.ID.String(), http.MethodDelete, nil)
	s.NoContent()
}

func (s *RefFeatureSuite) TestIssue328_AuditMixin_Enrichment_LookupValidation_And_ExactKodeSearch() {
	// Anonymous/system create leaves created_by/updated_by NULL.
	anonKev, err := s.client.Keuskupan.Create().SetKode(99).SetSlug("anon-k").SetNama("Anon Keuskupan").Save(s.T().Context())
	s.Require().NoError(err)
	s.Nil(anonKev.CreatedBy)
	s.Nil(anonKev.UpdatedBy)

	s.loginViaOTP("admin@paroki.org")
	s.Request("/api/me", http.MethodGet, nil)
	s.OK()
	admin := testutil.DecodeAs[userdomain.UserResponse](s).Data

	// Seed civil hierarchy.
	s.Request("/api/ref/kota", http.MethodPost, domain.CreateKotaRequest{Kode: 3273, Slug: "bandung", Nama: "Bandung"})
	s.Created()
	kota := testutil.DecodeAs[domain.KotaResponse](s).Data

	s.Request("/api/ref/kecamatan", http.MethodPost, domain.CreateKecamatanRequest{KotaID: kota.ID, Kode: 327301, Slug: "coblong", Nama: "Coblong"})
	s.Created()
	kec := testutil.DecodeAs[domain.KecamatanResponse](s).Data

	s.Request("/api/ref/kelurahan", http.MethodPost, domain.CreateKelurahanRequest{KecamatanID: kec.ID, Kode: 32730101, Slug: "dago", Nama: "Dago"})
	s.Created()
	kel := testutil.DecodeAs[domain.KelurahanResponse](s).Data

	// Create Keuskupan with enriched fields.
	lat, lng := -6.9175, 107.6191
	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode:        10,
		Slug:        "k-bdg",
		Nama:        "Keuskupan Bandung",
		KotaID:      &kota.ID,
		KecamatanID: &kec.ID,
		KelurahanID: &kel.ID,
		Fax:         new("022-4201234"),
		Latitude:    &lat,
		Longitude:   &lng,
	})
	s.Created()
	k := testutil.DecodeAs[domain.KeuskupanResponse](s).Data
	s.Require().NotNil(k.KotaID)
	s.Equal(kota.ID, *k.KotaID)
	s.Require().NotNil(k.Fax)
	s.Equal("022-4201234", *k.Fax)

	// Verify AuditMixin populated created_by and updated_by on create.
	kRow, err := s.client.Keuskupan.Get(s.T().Context(), k.ID)
	s.Require().NoError(err)
	s.Require().NotNil(kRow.CreatedBy)
	s.Require().NotNil(kRow.UpdatedBy)
	s.Equal(admin.ID, *kRow.CreatedBy)
	s.Equal(admin.ID, *kRow.UpdatedBy)

	// Civil delete guard: kelurahan referenced by Keuskupan -> 409 REF_IN_USE.
	s.Request("/api/ref/kelurahan/"+kel.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// Update Keuskupan: clearCoordinates + cascadeCivilClear.
	s.Request("/api/ref/keuskupan/"+k.ID.String(), http.MethodPatch, domain.UpdateKeuskupanRequest{
		KotaID:           &uuid.Nil,
		ClearCoordinates: new(true),
	})
	s.OK()
	kUpd := testutil.DecodeAs[domain.KeuskupanResponse](s).Data
	s.Nil(kUpd.KotaID)
	s.Nil(kUpd.KecamatanID)
	s.Nil(kUpd.KelurahanID)
	s.Nil(kUpd.Latitude)
	s.Nil(kUpd.Longitude)

	// Kevikepan enrichment: alamat, telepon, email.
	s.Request("/api/ref/kevikepan", http.MethodPost, domain.CreateKevikepanRequest{
		KeuskupanID: k.ID,
		Kode:        20,
		Slug:        "kev-bdg",
		Nama:        "Kevikepan Bandung",
		Alamat:      new("Jl. Jawa No. 6"),
		Telepon:     new("0224201111"),
		Email:       new("KEV@BDG.OR.ID"),
	})
	s.Created()
	kev := testutil.DecodeAs[domain.KevikepanResponse](s).Data
	s.Require().NotNil(kev.Alamat)
	s.Equal("Jl. Jawa No. 6", *kev.Alamat)
	s.Require().NotNil(kev.Telepon)
	s.Equal("+62224201111", *kev.Telepon)
	s.Require().NotNil(kev.Email)
	s.Equal("kev@bdg.or.id", *kev.Email)

	// status_paroki lookup validation -> 422 when invalid.
	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID:  k.ID,
		Kode:         199,
		Slug:         "p-invalid-status",
		Nama:         "Paroki Invalid Status",
		StatusParoki: new("nonexistent-status"),
	})
	s.UnprocessableEntity()

	// Seed valid status_paroki lookup and create paroki.
	s.Request("/api/ref/lookups", http.MethodPost, domain.CreateLookupRequest{
		Category: "status_paroki",
		Code:     "paroki",
		Label:    "Paroki",
		Global:   true,
	})
	s.Created()
	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID:  k.ID,
		KevikepanID:  &kev.ID,
		Kode:         200,
		Slug:         "p-bdg",
		Nama:         "Paroki Katedral Bandung",
		StatusParoki: new("paroki"),
	})
	s.Created()

	// Exact-match filter.kode / filter.slug / filter.code searches.
	s.Request("/api/ref/keuskupan/search", http.MethodPost, domain.SearchKeuskupanRequest{
		Filter: &domain.KeuskupanSearchFilter{Slug: "K-BDG"},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.KeuskupanResponse](s).Data, 1)

	s.Request("/api/ref/keuskupan/search", http.MethodPost, domain.SearchKeuskupanRequest{
		Filter: &domain.KeuskupanSearchFilter{Kode: new(10)},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.KeuskupanResponse](s).Data, 1)

	s.Request("/api/ref/keuskupan/search", http.MethodPost, domain.SearchKeuskupanRequest{
		Filter: &domain.KeuskupanSearchFilter{Slug: "k-bd"},
	})
	s.OK()
	s.Empty(testutil.DecodeAs[[]domain.KeuskupanResponse](s).Data)

	s.Request("/api/ref/kevikepan/search", http.MethodPost, domain.SearchKevikepanRequest{
		Filter: &domain.KevikepanSearchFilter{Slug: "KEV-BDG"},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.KevikepanResponse](s).Data, 1)

	s.Request("/api/ref/paroki/search", http.MethodPost, domain.SearchParokiRequest{
		Filter: &domain.ParokiSearchFilter{Slug: "P-BDG"},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.ParokiResponse](s).Data, 1)

	s.Request("/api/ref/kota/search", http.MethodPost, domain.SearchKotaRequest{
		Filter: &domain.KotaSearchFilter{Kode: new(3273)},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.KotaResponse](s).Data, 1)

	s.Request("/api/ref/kecamatan/search", http.MethodPost, domain.SearchKecamatanRequest{
		Filter: &domain.KecamatanSearchFilter{Kode: new(327301)},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.KecamatanResponse](s).Data, 1)

	s.Request("/api/ref/kelurahan/search", http.MethodPost, domain.SearchKelurahanRequest{
		Filter: &domain.KelurahanSearchFilter{Kode: new(32730101)},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.KelurahanResponse](s).Data, 1)

	s.Request("/api/ref/lookups/search", http.MethodPost, domain.SearchLookupsRequest{
		Filter: &domain.LookupSearchFilter{Category: "status_paroki", Code: "PAROKI"},
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.LookupResponse](s).Data, 1)
}

func (s *RefFeatureSuite) TestParokiMediaUploadAndProfileImages() {
	s.loginViaOTP("admin@paroki.org")

	s.Request("/api/ref/keuskupan", http.MethodPost, domain.CreateKeuskupanRequest{
		Kode: 92,
		Slug: "kaj-paroki-media",
		Nama: "KAJ Paroki Media",
	})
	s.Created()
	keuskupan := testutil.DecodeAs[domain.KeuskupanResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, domain.CreateParokiRequest{
		KeuskupanID: keuskupan.ID,
		Kode:        920,
		Slug:        "paroki-media-test",
		Nama:        "Paroki Media Test",
	})
	s.Created()
	paroki := testutil.DecodeAs[domain.ParokiResponse](s).Data

	s.seedParokiAdmin(keuskupan.ID, paroki.ID, "padmin-media@paroki.org", "Paroki Admin")
	s.loginViaOTP("padmin-media@paroki.org")

	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52}

	// Unconfigured S3 -> 422 REF_STORAGE_UNCONFIGURED.
	s.RequestMultipart(fmt.Sprintf("/api/ref/paroki/%s/media/upload?kind=logo", paroki.ID), http.MethodPost, "file", "logo.png", pngBytes)
	s.UnprocessableEntity()
	s.Equal("REF_STORAGE_UNCONFIGURED", s.GetErrorResponse().Error.Code)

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
	s.refFeature.SetS3Client(s3Client)
	defer s.refFeature.SetS3Client(nil)

	// Paroki admin uploads logo & cover -> 201, key = parish/<parokiID>/static/<kind>.png.
	s.RequestMultipart(fmt.Sprintf("/api/ref/paroki/%s/media/upload?kind=logo", paroki.ID), http.MethodPost, "file", "logo.png", pngBytes)
	s.Created()
	upLogo := testutil.DecodeAs[domain.UploadParokiMediaResponse](s).Data
	s.Equal(fmt.Sprintf("parish/%s/static/logo.png", paroki.ID), upLogo.S3Key)
	s.Equal(1, putCount)
	s.Equal("/domus-media/"+upLogo.S3Key, lastPutPath)

	s.RequestMultipart(fmt.Sprintf("/api/ref/paroki/%s/media/upload?kind=cover", paroki.ID), http.MethodPost, "file", "cover.png", pngBytes)
	s.Created()
	upCover := testutil.DecodeAs[domain.UploadParokiMediaResponse](s).Data
	s.Equal(fmt.Sprintf("parish/%s/static/cover.png", paroki.ID), upCover.S3Key)

	// Cross-paroki S3 key rejected on PATCH -> 422 INVALID_S3_KEY.
	badKey := fmt.Sprintf("parish/%s/static/logo.png", uuid.New())
	s.Request(fmt.Sprintf("/api/ref/paroki/%s", paroki.ID), http.MethodPatch, domain.UpdateParokiRequest{
		LogoS3Key: &badKey,
	})
	s.UnprocessableEntity()
	s.Equal("INVALID_S3_KEY", s.GetErrorResponse().Error.Details[0].Code)

	// Paroki admin updates own logoS3Key & coverS3Key -> resolved logoUrl & coverUrl returned.
	s.Request(fmt.Sprintf("/api/ref/paroki/%s", paroki.ID), http.MethodPatch, domain.UpdateParokiRequest{
		LogoS3Key:  &upLogo.S3Key,
		CoverS3Key: &upCover.S3Key,
	})
	s.OK()
	patched := testutil.DecodeAs[domain.ParokiResponse](s).Data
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
	s.Request(fmt.Sprintf("/api/ref/paroki/%s", paroki.ID), http.MethodPatch, domain.UpdateParokiRequest{
		LogoS3Key: &empty,
	})
	s.OK()
	cleared := testutil.DecodeAs[domain.ParokiResponse](s).Data
	s.Nil(cleared.LogoS3Key)
	s.Nil(cleared.LogoURL)
	s.Require().NotNil(cleared.CoverS3Key)
}
