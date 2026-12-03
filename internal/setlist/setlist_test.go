package setlist_test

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
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/liturgi"
	liturgidomain "github.com/paroki/domus/internal/liturgi/domain"
	"github.com/paroki/domus/internal/org"
	orgdomain "github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/ref"
	refdomain "github.com/paroki/domus/internal/ref/domain"
	"github.com/paroki/domus/internal/setlist"
	"github.com/paroki/domus/internal/setlist/domain"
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

type SetlistFeatureSuite struct {
	testutil.ApiTestSuite[any]
	client         *ent.Client
	enforcer       *authz.Enforcer
	sender         *stubOTPSender
	userFeature    *user.Feature
	refFeature     *ref.Feature
	tenantFeature  *tenant.Feature
	orgFeature     *org.Feature
	cantusFeature  *cantus.Feature
	eventFeature   *event.Feature
	liturgiFeature *liturgi.Feature
	setlistFeature *setlist.Feature
}

func TestSetlistFeatureSuite(t *testing.T) {
	suite.Run(t, new(SetlistFeatureSuite))
}

func (s *SetlistFeatureSuite) SetupTest() {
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
	s.cantusFeature = cantus.New(s.client, s.enforcer, s.userFeature)
	s.eventFeature = event.New(s.client, s.enforcer, s.userFeature, s.orgFeature, eventCfg, event.WithRef(s.refFeature), event.WithTenant(s.tenantFeature))
	s.liturgiFeature = liturgi.New(s.client, s.enforcer, s.userFeature, s.orgFeature, s.eventFeature, liturgi.WithCantus(s.cantusFeature), liturgi.WithRef(s.refFeature), liturgi.WithTenant(s.tenantFeature))
	s.setlistFeature = setlist.New(s.client, s.enforcer, s.userFeature, s.orgFeature, s.cantusFeature)
	s.setlistFeature.SetMusicLeaderChecker(s.liturgiFeature.CanManageMusicSetlist)
	s.cantusFeature.SetInUseChecker(func(ctx context.Context, cantusID uuid.UUID) (bool, error) {
		inLiturgi, lErr := s.liturgiFeature.IsCantusInUse(ctx, cantusID)
		if lErr != nil || inLiturgi {
			return inLiturgi, lErr
		}
		return s.setlistFeature.IsCantusInUse(ctx, cantusID)
	})
	s.orgFeature.RegisterInUseChecker(s.setlistFeature.IsOrgInUse)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.cantusFeature, s.eventFeature, s.liturgiFeature, s.setlistFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.WithFeatures(s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.cantusFeature, s.eventFeature, s.liturgiFeature, s.setlistFeature)
}

func (s *SetlistFeatureSuite) loginViaOTP(email string) {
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

func (s *SetlistFeatureSuite) seedFixture() fixtureIDs {
	ctx := context.Background()
	s.loginViaOTP("super@paroki.org")

	s.Request("/api/ref/keuskupan", http.MethodPost, refdomain.CreateKeuskupanRequest{
		Kode: 1,
		Slug: "kaj-setlist",
		Nama: "Keuskupan Agung Jakarta",
	})
	s.Created()
	keuskupanID := testutil.DecodeAs[refdomain.KeuskupanResponse](s).Data.ID

	s.Request("/api/ref/paroki", http.MethodPost, refdomain.CreateParokiRequest{
		KeuskupanID: keuskupanID,
		Kode:        1,
		Slug:        "p-setlist-01",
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

func (s *SetlistFeatureSuite) TestParishAndOrgSetlistsAndCantusInUse() {
	fx := s.seedFixture()
	s.SetHeader("X-Paroki-Id", fx.parokiID.String())

	// 1. Ordinary member cannot create a parish-wide setlist (403).
	s.loginViaOTP("umat@paroki.org")
	s.Request("/api/setlists", http.MethodPost, domain.CreateSetlistRequest{
		Title: "Unauthorized Setlist",
	})
	s.Forbidden()

	// 2. Kor bidang leader CAN create a parish-wide setlist (201).
	s.loginViaOTP("korleader@paroki.org")
	desc := "Misa Minggu Biasa"
	s.Request("/api/setlists", http.MethodPost, domain.CreateSetlistRequest{
		Title:       "Setlist Minggu Biasa",
		Description: &desc,
	})
	s.Created()
	parishSetlist := testutil.DecodeAs[domain.SetlistResponse](s).Data
	s.Equal("Setlist Minggu Biasa", parishSetlist.Title)
	s.True(parishSetlist.CanManage)
	s.Nil(parishSetlist.OrgID)

	// Add an item with cantusId -> auto-fills judul, sumber, nomor, nadaDasar.
	s.Request("/api/setlists/"+parishSetlist.ID.String()+"/items", http.MethodPost, domain.CreateSetlistItemRequest{
		Bagian:   "pembuka",
		CantusID: &fx.cantusID,
	})
	s.Created()
	item1 := testutil.DecodeAs[domain.SetlistItemResponse](s).Data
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
	s.Request("/api/setlists/"+parishSetlist.ID.String()+"/items", http.MethodPost, domain.CreateSetlistItemRequest{
		Urutan: &urutan2,
		Bagian: "penutup",
		Judul:  "Tuhan Kasihanilah Kami",
	})
	s.Created()

	// 3. Cantus cannot be deleted while referenced by non-deleted setlist (409 CANTUS_IN_USE).
	s.loginViaOTP("parokiadmin@paroki.org")
	s.Request("/api/cantus/"+fx.cantusID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("CANTUS_IN_USE", s.GetErrorResponse().Error.Code)

	// 4. Org admin creates an org-owned setlist; korLeader cannot manage it (403).
	s.loginViaOTP("koradmin@paroki.org")
	s.Request("/api/setlists", http.MethodPost, domain.CreateSetlistRequest{
		OrgID: &fx.korOrgID,
		Title: "Latihan Koor Jumat",
	})
	s.Created()
	orgSetlist := testutil.DecodeAs[domain.SetlistResponse](s).Data
	s.Require().NotNil(orgSetlist.OrgID)
	s.Equal(fx.korOrgID, *orgSetlist.OrgID)
	s.Require().NotNil(orgSetlist.OrgName)
	s.Equal("Paduan Suara Katedral", *orgSetlist.OrgName)

	s.loginViaOTP("korleader@paroki.org")
	s.Request("/api/setlists/"+orgSetlist.ID.String(), http.MethodPatch, domain.UpdateSetlistRequest{
		Title: strPtr("Blocked Update"),
	})
	s.Forbidden()

	// 5. Ordinary member can read detail and search with filters.
	s.loginViaOTP("umat@paroki.org")
	s.Request("/api/setlists/"+parishSetlist.ID.String(), http.MethodGet, nil)
	s.OK()
	detail := testutil.DecodeAs[domain.SetlistDetailResponse](s).Data
	s.False(detail.CanManage)
	s.Equal(2, detail.ItemCount)
	s.Len(detail.Items, 2)
	s.Equal("pembuka", detail.Items[0].Bagian)
	s.Equal("penutup", detail.Items[1].Bagian)

	parokiWide := true
	s.Request("/api/setlists/search", http.MethodPost, domain.SearchSetlistsRequest{
		Filter: &domain.SetlistSearchFilter{ParokiWideOnly: &parokiWide},
	})
	s.OK()
	parishList := testutil.DecodeAs[[]domain.SetlistResponse](s).Data
	s.Len(parishList, 1)
	s.Equal(parishSetlist.ID, parishList[0].ID)

	myOrgs := true
	s.Request("/api/setlists/search", http.MethodPost, domain.SearchSetlistsRequest{
		Filter: &domain.SetlistSearchFilter{MyOrgsOnly: &myOrgs},
	})
	s.OK()
	orgList := testutil.DecodeAs[[]domain.SetlistResponse](s).Data
	s.Len(orgList, 1)
	s.Equal(orgSetlist.ID, orgList[0].ID)

	// 6. Soft-delete parishSetlist -> cantus can now be deleted (204).
	s.loginViaOTP("parokiadmin@paroki.org")
	s.Request("/api/setlists/"+parishSetlist.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/cantus/"+fx.cantusID.String(), http.MethodDelete, nil)
	s.NoContent()
}

func strPtr(v string) *string {
	return &v
}
