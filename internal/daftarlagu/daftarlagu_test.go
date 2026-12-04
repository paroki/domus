package daftarlagu_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/cantus"
	cantusdomain "github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/daftarlagu"
	"github.com/paroki/domus/internal/daftarlagu/domain"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/liturgi"
	liturgidomain "github.com/paroki/domus/internal/liturgi/domain"
	"github.com/paroki/domus/internal/org"
	orgdomain "github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/ref"
	refdomain "github.com/paroki/domus/internal/ref/domain"
	"github.com/paroki/domus/internal/tenant"
	tenantdomain "github.com/paroki/domus/internal/tenant/domain"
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

type DaftarLaguFeatureSuite struct {
	testutil.ApiTestSuite[any]
	client            *ent.Client
	enforcer          *authz.Enforcer
	sender            *stubOTPSender
	userFeature       *user.Feature
	refFeature        *ref.Feature
	tenantFeature     *tenant.Feature
	orgFeature        *org.Feature
	cantusFeature     *cantus.Feature
	eventFeature      *event.Feature
	liturgiFeature    *liturgi.Feature
	daftarLaguFeature *daftarlagu.Feature
}

func TestDaftarLaguFeatureSuite(t *testing.T) {
	suite.Run(t, new(DaftarLaguFeatureSuite))
}

func (s *DaftarLaguFeatureSuite) SetupTest() {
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
	eventCfg := event.Config{
		DefaultVisibility: "public",
		RSVPGracePeriod:   30 * time.Minute,
	}

	s.userFeature = user.New(s.client, s.enforcer, userCfg, slog.New(slog.DiscardHandler), user.WithOTPSender(s.sender))
	s.refFeature = ref.New(s.client, s.enforcer, s.userFeature)
	s.tenantFeature = tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)
	s.orgFeature = org.New(s.client, s.enforcer, s.userFeature, s.refFeature, orgCfg, org.WithTenant(s.tenantFeature))
	s.userFeature.SetInviteJoiner(s.orgFeature)
	s.cantusFeature = cantus.New(s.client, s.enforcer, s.userFeature, s.orgFeature)
	s.eventFeature = event.New(s.client, s.enforcer, s.userFeature, s.orgFeature, eventCfg, event.WithRef(s.refFeature), event.WithTenant(s.tenantFeature))
	s.liturgiFeature = liturgi.New(s.client, s.enforcer, s.userFeature, s.orgFeature, s.eventFeature, liturgi.WithCantus(s.cantusFeature), liturgi.WithRef(s.refFeature), liturgi.WithTenant(s.tenantFeature))
	s.daftarLaguFeature = daftarlagu.New(s.client, s.enforcer, s.userFeature, s.orgFeature, s.cantusFeature)
	s.daftarLaguFeature.SetMusicLeaderChecker(s.liturgiFeature.CanManageDaftarLagu)
	s.cantusFeature.SetInUseChecker(func(ctx context.Context, cantusID uuid.UUID) (bool, error) {
		inLiturgi, lErr := s.liturgiFeature.IsCantusInUse(ctx, cantusID)
		if lErr != nil || inLiturgi {
			return inLiturgi, lErr
		}
		return s.daftarLaguFeature.IsCantusInUse(ctx, cantusID)
	})
	s.orgFeature.RegisterInUseChecker(s.daftarLaguFeature.IsOrgInUse)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.cantusFeature, s.eventFeature, s.liturgiFeature, s.daftarLaguFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.WithFeatures(s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.cantusFeature, s.eventFeature, s.liturgiFeature, s.daftarLaguFeature)
}

func (s *DaftarLaguFeatureSuite) loginViaOTP(email string) {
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

type fixtureIDs struct {
	parokiID uuid.UUID
	korOrgID uuid.UUID
	cantusID uuid.UUID
}

func (s *DaftarLaguFeatureSuite) seedFixture() fixtureIDs {
	ctx := context.Background()
	s.loginViaOTP("super@paroki.org")

	s.Request("/api/ref/keuskupan", http.MethodPost, refdomain.CreateKeuskupanRequest{
		Kode: 1,
		Slug: "kaj-daftar-lagu",
		Nama: "Keuskupan Agung Jakarta",
	})
	s.Created()
	keuskupanID := testutil.DecodeAs[refdomain.KeuskupanResponse](s).Data.ID

	s.Request("/api/ref/paroki", http.MethodPost, refdomain.CreateParokiRequest{
		KeuskupanID: keuskupanID,
		Kode:        1,
		Slug:        "p-daftar-lagu-01",
		Nama:        "Paroki Katedral",
	})
	s.Created()
	parokiID := testutil.DecodeAs[refdomain.ParokiResponse](s).Data.ID

	s.Request("/api/tenant/tenants", http.MethodPost, tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: keuskupanID,
		ParokiID:    &parokiID,
	})
	s.Created()
	tenantID := testutil.DecodeAs[tenantdomain.TenantResponse](s).Data.ID

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", tenantID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "parokiadmin@paroki.org",
		Name:  "Paroki Admin",
		Role:  "admin",
	})
	s.Created()

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", tenantID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "korleader@paroki.org",
		Name:  "Kor Leader",
		Role:  "member",
	})
	s.Created()
	korLeaderID := testutil.DecodeAs[tenantdomain.TenantMemberResponse](s).Data.UserID

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", tenantID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "umat@paroki.org",
		Name:  "Umat Biasa",
		Role:  "member",
	})
	s.Created()
	memberID := testutil.DecodeAs[tenantdomain.TenantMemberResponse](s).Data.UserID

	// Grant parokiAdmin cantus:admin and create a cantus song.
	s.loginViaOTP("parokiadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	parokiAdmin, err := s.userFeature.EnsureUser(ctx, "parokiadmin@paroki.org", "Paroki Admin", "", "email", "parokiadmin@paroki.org")
	s.Require().NoError(err)
	s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(parokiAdmin.ID), cantus.RoleAdmin, authz.DomainGlobal))

	sumber := "PS"
	nomor := "319"
	nada := "G"
	s.Request("/api/cantus", http.MethodPost, cantusdomain.CreateCantusRequest{
		Slug:      "ps-319-datanglah-ya-roh-kudus",
		Jenis:     "lagu",
		Sumber:    &sumber,
		Nomor:     &nomor,
		Judul:     "Datanglah Ya Roh Kudus",
		NadaDasar: &nada,
	})
	s.Created()
	cantusID := testutil.DecodeAs[cantusdomain.CantusResponse](s).Data.ID
	s.Request("/api/orgs", http.MethodPost, orgdomain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "padus-katedral",
		Name:              "Paduan Suara Katedral",
		InitialAdminEmail: "koradmin@paroki.org",
		InitialAdminName:  "Kor Org Admin",
	})
	s.Created()
	korOrgID := testutil.DecodeAs[orgdomain.OrganizationResponse](s).Data.ID

	_, err = s.client.OrgMember.Create().
		SetParokiID(parokiID).
		SetOrgID(korOrgID).
		SetUserID(memberID).
		SetRole("member").
		SetStatus("active").
		Save(ctx)
	s.Require().NoError(err)

	s.Request("/api/liturgi/bidang/kor", http.MethodPatch, liturgidomain.UpdateLiturgiBidangRequest{
		OrgID:        &korOrgID,
		LeaderUserID: &korLeaderID,
	})
	s.OK()

	return fixtureIDs{
		parokiID: parokiID,
		korOrgID: korOrgID,
		cantusID: cantusID,
	}
}

func (s *DaftarLaguFeatureSuite) TestParishAndOrgDaftarLaguAndCantusInUse() {
	fx := s.seedFixture()
	s.SetHeader("X-Paroki-Id", fx.parokiID.String())

	// 1. Ordinary member cannot create a parish-wide daftar lagu (403).
	s.loginViaOTP("umat@paroki.org")
	s.Request("/api/daftar-lagu", http.MethodPost, domain.CreateDaftarLaguRequest{
		Title: "Unauthorized Daftar Lagu",
	})
	s.Forbidden()

	// 2. Kor bidang leader CAN create a parish-wide daftar lagu (201).
	s.loginViaOTP("korleader@paroki.org")
	desc := "Misa Minggu Biasa"
	s.Request("/api/daftar-lagu", http.MethodPost, domain.CreateDaftarLaguRequest{
		Title:       "Daftar Lagu Minggu Biasa",
		Description: &desc,
	})
	s.Created()
	parishDaftarLagu := testutil.DecodeAs[domain.DaftarLaguResponse](s).Data
	s.Equal("Daftar Lagu Minggu Biasa", parishDaftarLagu.Title)
	s.True(parishDaftarLagu.CanManage)
	s.Nil(parishDaftarLagu.OrgID)

	// Add an item with cantusId -> auto-fills judul, sumber, nomor, nadaDasar.
	s.Request("/api/daftar-lagu/"+parishDaftarLagu.ID.String()+"/items", http.MethodPost, domain.CreateDaftarLaguItemRequest{
		Bagian:   "pembuka",
		CantusID: &fx.cantusID,
	})
	s.Created()
	item1 := testutil.DecodeAs[domain.DaftarLaguItemResponse](s).Data
	s.Equal("Datanglah Ya Roh Kudus", item1.Judul)
	s.Require().NotNil(item1.Sumber)
	s.Equal("PS", *item1.Sumber)
	s.Require().NotNil(item1.Nomor)
	s.Equal("319", *item1.Nomor)
	s.Require().NotNil(item1.NadaDasar)
	s.Equal("G", *item1.NadaDasar)
	s.Equal(1, item1.Urutan)

	// Add a custom manual item with explicit urutan=2.
	urutan2 := 2
	s.Request("/api/daftar-lagu/"+parishDaftarLagu.ID.String()+"/items", http.MethodPost, domain.CreateDaftarLaguItemRequest{
		Urutan: &urutan2,
		Bagian: "penutup",
		Judul:  "Tuhan Kasihanilah Kami",
	})
	s.Created()

	// 3. Cantus cannot be deleted while referenced by non-deleted daftar lagu (409 CANTUS_IN_USE).
	s.loginViaOTP("parokiadmin@paroki.org")
	s.Request("/api/cantus/"+fx.cantusID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("CANTUS_IN_USE", s.GetErrorResponse().Error.Code)

	// 4. Org admin creates an org-owned daftar lagu; korLeader cannot manage it (403).
	s.loginViaOTP("koradmin@paroki.org")
	s.Request("/api/daftar-lagu", http.MethodPost, domain.CreateDaftarLaguRequest{
		OrgID: &fx.korOrgID,
		Title: "Latihan Koor Jumat",
	})
	s.Created()
	orgDaftarLagu := testutil.DecodeAs[domain.DaftarLaguResponse](s).Data
	s.Require().NotNil(orgDaftarLagu.OrgID)
	s.Equal(fx.korOrgID, *orgDaftarLagu.OrgID)
	s.Require().NotNil(orgDaftarLagu.OrgName)
	s.Equal("Paduan Suara Katedral", *orgDaftarLagu.OrgName)

	s.loginViaOTP("korleader@paroki.org")
	s.Request("/api/daftar-lagu/"+orgDaftarLagu.ID.String(), http.MethodPatch, domain.UpdateDaftarLaguRequest{
		Title: strPtr("Blocked Update"),
	})
	s.Forbidden()

	// 5. Ordinary member can read detail and search with filters.
	s.loginViaOTP("umat@paroki.org")
	s.Request("/api/daftar-lagu/"+parishDaftarLagu.ID.String(), http.MethodGet, nil)
	s.OK()
	detail := testutil.DecodeAs[domain.DaftarLaguDetailResponse](s).Data
	s.False(detail.CanManage)
	s.Equal(2, detail.ItemCount)
	s.Len(detail.Items, 2)
	s.Equal("pembuka", detail.Items[0].Bagian)
	s.Equal("penutup", detail.Items[1].Bagian)

	parokiWide := true
	s.Request("/api/daftar-lagu/search", http.MethodPost, domain.SearchDaftarLaguRequest{
		Filter: &domain.DaftarLaguSearchFilter{ParokiWideOnly: &parokiWide},
	})
	s.OK()
	parishList := testutil.DecodeAs[[]domain.DaftarLaguResponse](s).Data
	s.Len(parishList, 1)
	s.Equal(parishDaftarLagu.ID, parishList[0].ID)

	myOrgs := true
	s.Request("/api/daftar-lagu/search", http.MethodPost, domain.SearchDaftarLaguRequest{
		Filter: &domain.DaftarLaguSearchFilter{MyOrgsOnly: &myOrgs},
	})
	s.OK()
	orgList := testutil.DecodeAs[[]domain.DaftarLaguResponse](s).Data
	s.Len(orgList, 1)
	s.Equal(orgDaftarLagu.ID, orgList[0].ID)

	// 6. Soft-delete parishDaftarLagu -> cantus can now be deleted (204).
	s.loginViaOTP("parokiadmin@paroki.org")
	s.Request("/api/daftar-lagu/"+parishDaftarLagu.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/cantus/"+fx.cantusID.String(), http.MethodDelete, nil)
	s.NoContent()
}

func strPtr(v string) *string {
	return &v
}
