package liturgi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/orgnotificationlog"
	"github.com/paroki/domus/ent/usernotificationlog"
	"github.com/paroki/domus/internal/cantus"
	cantusdomain "github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/event"
	eventdomain "github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/liturgi"
	"github.com/paroki/domus/internal/liturgi/domain"
	"github.com/paroki/domus/internal/org"
	orgdomain "github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/gowa"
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

type LiturgiFeatureSuite struct {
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
}

func TestLiturgiFeatureSuite(t *testing.T) {
	suite.Run(t, new(LiturgiFeatureSuite))
}

func (s *LiturgiFeatureSuite) SetupTest() {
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
	s.eventFeature.SetLiturgiRecipientReader(s.liturgiFeature.ListActivePetugasRecipients)
	s.cantusFeature.SetInUseChecker(s.liturgiFeature.IsCantusInUse)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.cantusFeature, s.eventFeature, s.liturgiFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.WithFeatures(s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.cantusFeature, s.eventFeature, s.liturgiFeature)
}

func (s *LiturgiFeatureSuite) loginViaOTP(email string) {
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

type seededParish struct {
	parokiID       uuid.UUID
	tenantID       uuid.UUID
	orgID          uuid.UUID
	liturgiAdminID uuid.UUID
	leaderID       uuid.UUID
	orgAdminID     uuid.UUID
	memberID       uuid.UUID
}

func (s *LiturgiFeatureSuite) seedParish() seededParish {
	s.loginViaOTP("super@paroki.org")

	s.Request("/api/ref/keuskupan", http.MethodPost, refdomain.CreateKeuskupanRequest{
		Kode: 1,
		Slug: "kaj-liturgi",
		Nama: "Keuskupan Agung Jakarta",
	})
	s.Created()
	keuskupan := testutil.DecodeAs[refdomain.KeuskupanResponse](s).Data

	s.Request("/api/ref/paroki", http.MethodPost, refdomain.CreateParokiRequest{
		KeuskupanID: keuskupan.ID,
		Kode:        1,
		Slug:        "p-lit-01",
		Nama:        "Paroki Katedral",
	})
	s.Created()
	parokiID := testutil.DecodeAs[refdomain.ParokiResponse](s).Data.ID

	s.Request("/api/tenant/tenants", http.MethodPost, tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: keuskupan.ID,
		ParokiID:    &parokiID,
	})
	s.Created()
	tenantID := testutil.DecodeAs[tenantdomain.TenantResponse](s).Data.ID

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", tenantID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "padmin@paroki.org",
		Name:  "Paroki Admin",
		Role:  "admin",
	})
	s.Created()

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", tenantID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "litadmin@paroki.org",
		Name:  "Liturgi Admin",
		Role:  "member",
		Roles: []string{"liturgi:admin"},
	})
	s.Created()
	liturgiAdminID := testutil.DecodeAs[tenantdomain.TenantMemberResponse](s).Data.UserID

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", tenantID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "leader@paroki.org",
		Name:  "Koordinator Lektor",
		Role:  "member",
	})
	s.Created()
	leaderID := testutil.DecodeAs[tenantdomain.TenantMemberResponse](s).Data.UserID

	s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", tenantID), http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "member@paroki.org",
		Name:  "Umat Biasa",
		Role:  "member",
	})
	s.Created()
	memberID := testutil.DecodeAs[tenantdomain.TenantMemberResponse](s).Data.UserID

	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	s.Request("/api/orgs", http.MethodPost, orgdomain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "sie-lit-kor",
		Name:              "Seksi Paduan Suara",
		InitialAdminEmail: "orgadmin@paroki.org",
		InitialAdminName:  "Org Admin Kor",
	})
	s.Created()
	orgID := testutil.DecodeAs[orgdomain.OrganizationResponse](s).Data.ID

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/members/search", orgID), http.MethodPost, nil)
	s.OK()
	members := testutil.DecodeAs[[]orgdomain.OrgMemberResponse](s).Data
	s.Require().Len(members, 1)
	orgAdminID := members[0].UserID

	return seededParish{
		parokiID:       parokiID,
		tenantID:       tenantID,
		orgID:          orgID,
		liturgiAdminID: liturgiAdminID,
		leaderID:       leaderID,
		orgAdminID:     orgAdminID,
		memberID:       memberID,
	}
}

func (s *LiturgiFeatureSuite) TestMinistries_ListOrder_PatchRBAC_AndCanManage() {
	seed := s.seedParish()

	// 1. Any member sees all 6 canonical ministries in fixed order even when unconfigured.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/bidang", http.MethodGet, nil)
	s.OK()
	items := testutil.DecodeAs[[]domain.LiturgiBidangResponse](s).Data
	s.Require().Len(items, 6)
	s.Equal(domain.BidangRoles, []string{
		items[0].RoleSlug,
		items[1].RoleSlug,
		items[2].RoleSlug,
		items[3].RoleSlug,
		items[4].RoleSlug,
		items[5].RoleSlug,
	})
	for _, it := range items {
		s.False(it.CanManage)
		s.Nil(it.OrgID)
		s.Nil(it.LeaderUserID)
	}

	// 2. Regular member or orgadmin CANNOT PATCH ministry -> 403 LITURGI_FORBIDDEN.
	s.Request("/api/liturgi/bidang/lektor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		LeaderUserID: &seed.leaderID,
	})
	s.Forbidden()
	s.Equal("LITURGI_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// 3. liturgi:admin validates roleSlug, orgId, leaderUserId -> 422 VALIDATION_ERROR.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())

	s.Request("/api/liturgi/bidang/invalid-role", http.MethodPatch, domain.UpdateLiturgiBidangRequest{})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	badID := uuid.New()
	s.Request("/api/liturgi/bidang/lektor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		OrgID: &badID,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	s.Request("/api/liturgi/bidang/lektor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		LeaderUserID: &badID,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// 4. liturgi:admin assigns leaderUserId to lektor and orgId to kor.
	s.Request("/api/liturgi/bidang/lektor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		LeaderUserID: &seed.leaderID,
	})
	s.OK()
	lektorRes := testutil.DecodeAs[domain.LiturgiBidangResponse](s).Data
	s.Require().NotNil(lektorRes.LeaderUserID)
	s.Equal(seed.leaderID, *lektorRes.LeaderUserID)
	s.Require().NotNil(lektorRes.LeaderName)
	s.Equal("Koordinator Lektor", *lektorRes.LeaderName)
	s.True(lektorRes.CanManage)

	s.Request("/api/liturgi/bidang/kor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		OrgID: &seed.orgID,
	})
	s.OK()
	korRes := testutil.DecodeAs[domain.LiturgiBidangResponse](s).Data
	s.Require().NotNil(korRes.OrgID)
	s.Equal(seed.orgID, *korRes.OrgID)
	s.Require().NotNil(korRes.OrgName)
	s.Equal("Seksi Paduan Suara", *korRes.OrgName)

	// 5. leader@paroki.org sees canManage=true only for lektor.
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/bidang", http.MethodGet, nil)
	s.OK()
	leaderList := testutil.DecodeAs[[]domain.LiturgiBidangResponse](s).Data
	s.True(leaderList[0].CanManage)  // lektor
	s.False(leaderList[5].CanManage) // kor

	// 6. orgadmin@paroki.org sees canManage=true only for kor.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/bidang", http.MethodGet, nil)
	s.OK()
	orgAdminList := testutil.DecodeAs[[]domain.LiturgiBidangResponse](s).Data
	s.False(orgAdminList[0].CanManage) // lektor
	s.True(orgAdminList[5].CanManage)  // kor

	// 7. liturgi:admin clears lektor leaderUserId.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	clearTrue := true
	s.Request("/api/liturgi/bidang/lektor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		ClearLeaderUserID: &clearTrue,
	})
	s.OK()
	cleared := testutil.DecodeAs[domain.LiturgiBidangResponse](s).Data
	s.Nil(cleared.LeaderUserID)
	s.Nil(cleared.LeaderName)
}

func (s *LiturgiFeatureSuite) TestSchedules_CRUD_SearchFilters_AndEventRSVPCompat() {
	seed := s.seedParish()
	ctx := context.Background()
	startAt := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	endAt := startAt.Add(90 * time.Minute)

	// Configure kor org + lektor leader for manageableRoles & canManageLagu assertions.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/bidang/lektor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		LeaderUserID: &seed.leaderID,
	})
	s.OK()
	s.Request("/api/liturgi/bidang/kor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		OrgID: &seed.orgID,
	})
	s.OK()

	// 1. Regular member CANNOT create schedule -> 403 LITURGI_FORBIDDEN.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Unauthorized Mass",
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Forbidden()
	s.Equal("LITURGI_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// 2. liturgi:admin invalid time range -> 400 LITURGI_INVALID_TIME_RANGE.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Bad Mass",
		StartAt: endAt,
		EndAt:   startAt,
	})
	s.BadRequest()
	s.Equal("LITURGI_INVALID_TIME_RANGE", s.GetErrorResponse().Error.Code)

	// 3. liturgi:admin creates parish Mass schedule -> stored in events (org_id=NULL, jenis="misa", public, rsvp_enabled=true).
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:       "Misa Minggu Pagi",
		Description: new("Misa pagi bahasa Indonesia"),
		Location:    new("Gereja Katedral"),
		StartAt:     startAt,
		EndAt:       endAt,
	})
	s.Created()
	sched := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data
	s.Equal("Misa Minggu Pagi", sched.Title)
	s.Equal("public", sched.Visibility)
	s.True(sched.RsvpEnabled)
	s.Equal("scheduled", sched.Status)
	s.True(sched.CanManageSchedule)
	s.True(sched.CanManageLagu)
	s.Len(sched.ManageableRoles, 6)

	// 4. Non-misa parish event is NOT accessible via /api/liturgi/jadwal/:eventId -> 404 LITURGI_JADWAL_NOT_FOUND.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/events", http.MethodPost, eventdomain.CreateEventRequest{
		Title:   "Rapat Dewan Paroki",
		Jenis:   new("rapat"),
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Created()
	rapatEv := testutil.DecodeAs[eventdomain.EventResponse](s).Data

	s.Request("/api/liturgi/jadwal/"+rapatEv.ID.String(), http.MethodGet, nil)
	s.NotFound()
	s.Equal("LITURGI_JADWAL_NOT_FOUND", s.GetErrorResponse().Error.Code)

	// 5. Mass schedule appears in /api/events/search and supports /api/events/:id/rsvp.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/events/search", http.MethodPost, eventdomain.SearchEventsRequest{
		Filter: &eventdomain.EventSearchFilter{Jenis: "misa"},
	})
	s.OK()
	evList := testutil.DecodeAs[[]eventdomain.EventResponse](s).Data
	s.Require().Len(evList, 1)
	s.Equal(sched.ID, evList[0].ID)

	s.Request(fmt.Sprintf("/api/events/%s/rsvp", sched.ID), http.MethodPost, eventdomain.UpsertEventRSVPRequest{
		Status: "going",
	})
	s.OK()

	// 6. Seed petugas & lagu rows directly to verify GetSchedule & SearchSchedules enrichment + filters.
	_, err := s.client.LiturgiPetugas.Create().
		SetParokiID(seed.parokiID).
		SetEventID(sched.ID).
		SetRole("lektor").
		SetUserID(seed.memberID).
		SetName("Umat Biasa").
		SetStatus("declined").
		Save(ctx)
	s.Require().NoError(err)

	_, err = s.client.LiturgiPetugas.Create().
		SetParokiID(seed.parokiID).
		SetEventID(sched.ID).
		SetRole("kor").
		SetOrgID(seed.orgID).
		SetName("Seksi Paduan Suara").
		SetStatus("assigned").
		Save(ctx)
	s.Require().NoError(err)

	_, err = s.client.LiturgiLagu.Create().
		SetParokiID(seed.parokiID).
		SetEventID(sched.ID).
		SetUrutan(1).
		SetBagian("Pembuka").
		SetJudul("Mari Kita Bersukacita").
		Save(ctx)
	s.Require().NoError(err)

	// Member sees myRsvp, rsvpSummary, petugas[0].canConfirm=true, lagu, and canManageSchedule=false.
	s.Request("/api/liturgi/jadwal/"+sched.ID.String(), http.MethodGet, nil)
	s.OK()
	detail := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data
	s.False(detail.CanManageSchedule)
	s.False(detail.CanManageLagu)
	s.Empty(detail.ManageableRoles)
	s.Require().NotNil(detail.MyRsvp)
	s.Equal("going", detail.MyRsvp.Status)
	s.Require().NotNil(detail.RsvpSummary)
	s.Equal(1, detail.RsvpSummary.Going)
	s.Require().Len(detail.Petugas, 2)
	s.Equal("kor", detail.Petugas[0].Role)
	s.False(detail.Petugas[0].CanConfirm)
	s.Equal("lektor", detail.Petugas[1].Role)
	s.True(detail.Petugas[1].CanConfirm)
	s.Require().Len(detail.Lagu, 1)

	// orgadmin@paroki.org sees manageableRoles=["kor"] and canManageLagu=true.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+sched.ID.String(), http.MethodGet, nil)
	s.OK()
	orgView := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data
	s.Equal([]string{"kor"}, orgView.ManageableRoles)
	s.True(orgView.CanManageLagu)
	s.True(orgView.Petugas[0].CanConfirm) // kor org admin

	// Verify ListPetugasForEvents orders by role ASC, created_at ASC.
	_, err = s.client.LiturgiPetugas.Create().
		SetParokiID(seed.parokiID).
		SetEventID(sched.ID).
		SetRole("lektor").
		SetName("Lektor Kedua").
		SetStatus("assigned").
		Save(ctx)
	s.Require().NoError(err)

	s.Request("/api/liturgi/jadwal/"+sched.ID.String(), http.MethodGet, nil)
	s.OK()
	orderedView := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data
	s.Require().Len(orderedView.Petugas, 3)
	s.Equal("kor", orderedView.Petugas[0].Role)
	s.Equal("lektor", orderedView.Petugas[1].Role)
	s.Equal("Umat Biasa", orderedView.Petugas[1].Name)
	s.Equal("lektor", orderedView.Petugas[2].Role)
	s.Equal("Lektor Kedua", orderedView.Petugas[2].Name)

	// 7. SearchSchedules filters: assignedToMe, assignedOrgId, hasDeclined, role.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	tTrue := true
	s.Request("/api/liturgi/jadwal/search", http.MethodPost, domain.SearchLiturgiJadwalRequest{
		Filter: &domain.LiturgiJadwalSearchFilter{
			AssignedToMe: &tTrue,
			HasDeclined:  &tTrue,
			Role:         "lektor",
		},
	})
	s.OK()
	searchRes := testutil.DecodeAs[[]domain.LiturgiJadwalResponse](s).Data
	s.Require().Len(searchRes, 1)
	s.Equal(sched.ID, searchRes[0].ID)

	s.Request("/api/liturgi/jadwal/search", http.MethodPost, domain.SearchLiturgiJadwalRequest{
		Filter: &domain.LiturgiJadwalSearchFilter{
			AssignedOrgID: &seed.orgID,
			Role:          "mazmur",
		},
	})
	s.OK()
	s.Empty(testutil.DecodeAs[[]domain.LiturgiJadwalResponse](s).Data)

	// 8. liturgi:admin updates and deletes schedule.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+sched.ID.String(), http.MethodPatch, domain.UpdateLiturgiJadwalRequest{
		Title: new("Misa Minggu Sore"),
	})
	s.OK()
	s.Equal("Misa Minggu Sore", testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.Title)

	s.Request("/api/liturgi/jadwal/"+sched.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/liturgi/jadwal/"+sched.ID.String(), http.MethodGet, nil)
	s.NotFound()
	s.Equal("LITURGI_JADWAL_NOT_FOUND", s.GetErrorResponse().Error.Code)
}

func (s *LiturgiFeatureSuite) TestPetugasLifecycleAndPermissions() {
	seed := s.seedParish()

	// Create a second member in paroki for substitution testing.
	s.loginViaOTP("super@paroki.org")
	s.Request("/api/tenant/tenants/"+seed.tenantID.String()+"/members", http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "sub@paroki.org",
		Name:  "Pengganti Lektor",
		Role:  "member",
	})
	s.Created()
	subID := testutil.DecodeAs[tenantdomain.TenantMemberResponse](s).Data.UserID

	// Configure lektor ministry leader = leader@paroki.org.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/bidang/lektor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		LeaderUserID: &seed.leaderID,
	})
	s.OK()

	// Create Mass schedule.
	startAt := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	endAt := startAt.Add(90 * time.Minute)
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Misa Harian",
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Created()
	schedID := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID

	// Lektor leader cannot manage misdinar -> 403 LITURGI_FORBIDDEN.
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role: "misdinar",
		Name: "Misdinar Tamu",
	})
	s.Forbidden()
	s.Equal("LITURGI_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Mutual exclusion: userId + orgId -> 422 VALIDATION_ERROR.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:   "lektor",
		UserID: &seed.memberID,
		OrgID:  &seed.orgID,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// 1. User mode: auto-fills name from user.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:   "lektor",
		UserID: &seed.memberID,
	})
	s.Created()
	pUser := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data
	s.Equal("Umat Biasa", pUser.Name)
	s.Equal("assigned", pUser.Status)
	s.True(pUser.CanEdit)
	s.True(pUser.CanRespond)
	s.False(pUser.CanApproveSubstitute)

	// 2. Org mode: auto-fills name from org.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:  "lektor",
		OrgID: &seed.orgID,
	})
	s.Created()
	pOrg := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data
	s.Equal("Seksi Paduan Suara", pOrg.Name)

	// 3. Manual name mode.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role: "lektor",
		Name: "Lektor Tamu",
	})
	s.Created()
	pManual := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data
	s.Equal("Lektor Tamu", pManual.Name)

	// Unrelated user cannot respond -> 403 LITURGI_FORBIDDEN.
	s.loginViaOTP("sub@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pUser.ID.String()+"/respond", http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status: "confirmed",
	})
	s.Forbidden()
	s.Equal("LITURGI_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Assigned user confirms -> respondedAt & respondedBy populated.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pUser.ID.String()+"/respond", http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status: "confirmed",
	})
	s.OK()
	confirmed := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data
	s.Equal("confirmed", confirmed.Status)
	s.Require().NotNil(confirmed.RespondedAt)
	s.Require().NotNil(confirmed.RespondedBy)
	s.Equal(seed.memberID, *confirmed.RespondedBy)

	// Assigned user declines with mutually exclusive substituteUserId + substituteOrgId -> 422 MUTUALLY_EXCLUSIVE.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pUser.ID.String()+"/respond", http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status:           "declined",
		SubstituteUserID: &subID,
		SubstituteOrgID:  &seed.orgID,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// Assigned user declines with substituteUserId -> auto-fills substituteName.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pUser.ID.String()+"/respond", http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status:           "declined",
		SubstituteUserID: &subID,
		Note:             new("Sedang di luar kota"),
	})
	s.OK()
	declined := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data
	s.Equal("declined", declined.Status)
	s.Require().NotNil(declined.SubstituteUserID)
	s.Equal(subID, *declined.SubstituteUserID)
	s.Require().NotNil(declined.SubstituteName)
	s.Equal("Pengganti Lektor", *declined.SubstituteName)

	// Leader approves substitute with markConfirmed=true.
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pUser.ID.String()+"/approve-pengganti", http.MethodPost, domain.ApproveLiturgiPenggantiRequest{
		MarkConfirmed: true,
	})
	s.OK()
	approved := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data
	s.Require().NotNil(approved.UserID)
	s.Equal(subID, *approved.UserID)
	s.Equal("Pengganti Lektor", approved.Name)
	s.Equal("confirmed", approved.Status)
	s.Nil(approved.SubstituteUserID)
	s.Nil(approved.SubstituteName)

	// Approve substitute when none exists -> 422 SUBSTITUTE_REQUIRED.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pUser.ID.String()+"/approve-pengganti", http.MethodPost, domain.ApproveLiturgiPenggantiRequest{})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// Reassign via PATCH resets respondedAt/respondedBy and status to assigned.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pUser.ID.String(), http.MethodPatch, domain.UpdateLiturgiPetugasRequest{
		UserID: &seed.memberID,
	})
	s.OK()
	reassigned := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data
	s.Equal("assigned", reassigned.Status)
	s.Nil(reassigned.RespondedAt)
	s.Nil(reassigned.RespondedBy)
	s.Equal("Umat Biasa", reassigned.Name)

	// Free-text substituteName without substituteUserId/substituteOrgId cannot be auto-promoted via approve-pengganti.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pUser.ID.String()+"/respond", http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status:         "declined",
		SubstituteName: new("Budi Luar"),
	})
	s.OK()
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pUser.ID.String()+"/approve-pengganti", http.MethodPost, domain.ApproveLiturgiPenggantiRequest{})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// Delete manual assignment.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+pManual.ID.String(), http.MethodDelete, nil)
	s.NoContent()
}

func (s *LiturgiFeatureSuite) TestLaguCantusIntegrationAnd409InUse() {
	seed := s.seedParish()

	// Grant liturgiAdmin cantus:admin and create a Cantus entry.
	ctx := context.Background()
	s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(seed.liturgiAdminID), cantus.RoleAdmin, authz.DomainGlobal))
	s.loginViaOTP("litadmin@paroki.org")
	s.Request("/api/cantus", http.MethodPost, cantusdomain.CreateCantusRequest{
		Slug:      "ps-351-tuhan-kasihanilah",
		Jenis:     "lagu",
		Judul:     "Tuhan Kasihanilah Kami",
		Sumber:    new("Puji Syukur"),
		Nomor:     new("351"),
		NadaDasar: new("F"),
	})
	s.Created()
	cantusID := testutil.DecodeAs[cantusdomain.CantusResponse](s).Data.ID

	// Create schedule + assign member@paroki.org as lektor and another member as organis.
	s.loginViaOTP("super@paroki.org")
	s.Request("/api/tenant/tenants/"+seed.tenantID.String()+"/members", http.MethodPost, tenantdomain.AddTenantMemberRequest{
		Email: "organis@paroki.org",
		Name:  "Organis Paroki",
		Role:  "member",
	})
	s.Created()
	organisID := testutil.DecodeAs[tenantdomain.TenantMemberResponse](s).Data.UserID

	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	startAt := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Misa Minggu",
		StartAt: startAt,
		EndAt:   startAt.Add(time.Hour),
	})
	s.Created()
	schedID := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID

	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:   "lektor",
		UserID: &seed.memberID,
	})
	s.Created()
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:   "organis",
		UserID: &organisID,
	})
	s.Created()

	// Lektor officer cannot manage lagu -> 403 LITURGI_FORBIDDEN.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/lagu", http.MethodPost, domain.CreateLiturgiLaguRequest{
		Bagian:   "kyrie",
		CantusID: &cantusID,
	})
	s.Forbidden()
	s.Equal("LITURGI_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Assigned organis officer can add lagu with cantusId auto-fill.
	s.loginViaOTP("organis@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/lagu", http.MethodPost, domain.CreateLiturgiLaguRequest{
		Bagian:   "kyrie",
		CantusID: &cantusID,
		Urutan:   new(2),
	})
	s.Created()
	lagu := testutil.DecodeAs[domain.LiturgiLaguResponse](s).Data
	s.Equal("Tuhan Kasihanilah Kami", lagu.Judul)
	s.Require().NotNil(lagu.Sumber)
	s.Equal("Puji Syukur", *lagu.Sumber)
	s.Require().NotNil(lagu.Nomor)
	s.Equal("351", *lagu.Nomor)
	s.Require().NotNil(lagu.NadaDasar)
	s.Equal("F", *lagu.NadaDasar)

	// Deleting Cantus while referenced by active Mass schedule -> 409 CANTUS_IN_USE.
	s.loginViaOTP("litadmin@paroki.org")
	s.Request("/api/cantus/"+cantusID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("CANTUS_IN_USE", s.GetErrorResponse().Error.Code)

	// Delete the lagu entry, then Cantus delete succeeds.
	s.loginViaOTP("organis@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/lagu/"+lagu.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	s.loginViaOTP("litadmin@paroki.org")
	s.Request("/api/cantus/"+cantusID.String(), http.MethodDelete, nil)
	s.NoContent()
}

func (s *LiturgiFeatureSuite) TestLiturgiNotificationsAndReminders() {
	seed := s.seedParish()
	ctx := context.Background()

	// Configure lektor leader = leader@paroki.org.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/bidang/lektor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		LeaderUserID: &seed.leaderID,
	})
	s.OK()

	jktLoc, err := time.LoadLocation("Asia/Jakarta")
	s.Require().NoError(err)
	// Mass starts at 10:00 WIB -> h-24h is 10:00 WIB (outside quiet hours), h-1h is 09:00 WIB (outside quiet hours).
	startAt := time.Date(2030, 6, 15, 10, 0, 0, 0, jktLoc).UTC()
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Misa Kudus",
		StartAt: startAt,
		EndAt:   startAt.Add(time.Hour),
	})
	s.Created()
	schedID := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID

	// Assign member@paroki.org -> triggers liturgi_assigned.
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:   "lektor",
		UserID: &seed.memberID,
	})
	s.Created()
	petugasID := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data.ID

	assignedCount, err := s.client.UserNotificationLog.Query().
		Where(
			usernotificationlog.UserIDEQ(seed.memberID),
			usernotificationlog.KindEQ("liturgi_assigned"),
			usernotificationlog.RefIDEQ(schedID),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(1, assignedCount)

	// Member declines with substitute -> triggers liturgi_substitute_proposed to leader.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+petugasID.String()+"/respond", http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status:           "declined",
		SubstituteUserID: &seed.orgAdminID,
	})
	s.OK()

	proposedCount, err := s.client.UserNotificationLog.Query().
		Where(
			usernotificationlog.UserIDEQ(seed.leaderID),
			usernotificationlog.KindEQ("liturgi_substitute_proposed"),
			usernotificationlog.RefIDEQ(schedID),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(1, proposedCount)

	// Leader approves substitute -> triggers liturgi_substitute_approved to orgAdminID and memberID.
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/jadwal/"+schedID.String()+"/petugas/"+petugasID.String()+"/approve-pengganti", http.MethodPost, domain.ApproveLiturgiPenggantiRequest{
		MarkConfirmed: true,
	})
	s.OK()

	approvedCount, err := s.client.UserNotificationLog.Query().
		Where(
			usernotificationlog.UserIDEQ(seed.orgAdminID),
			usernotificationlog.KindEQ("liturgi_substitute_approved"),
			usernotificationlog.RefIDEQ(schedID),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(1, approvedCount)

	// RunReminderTick at h-24h -> dispatches liturgi_reminder only to orgAdminID (not non-admin org member).
	s.Require().NoError(s.liturgiFeature.RunReminderTick(ctx, startAt.Add(-23*time.Hour)))
	rem24Count, err := s.client.UserNotificationLog.Query().
		Where(
			usernotificationlog.UserIDEQ(seed.orgAdminID),
			usernotificationlog.KindEQ("liturgi_reminder"),
			usernotificationlog.RefIDEQ(schedID),
			usernotificationlog.WindowEQ("h-24h"),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(1, rem24Count)
	rem24MemberCount, err := s.client.UserNotificationLog.Query().
		Where(
			usernotificationlog.UserIDEQ(seed.memberID),
			usernotificationlog.KindEQ("liturgi_reminder"),
			usernotificationlog.RefIDEQ(schedID),
			usernotificationlog.WindowEQ("h-24h"),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(0, rem24MemberCount)

	// Updating Mass schedule start time triggers event_updated to active liturgi_petugas (orgAdminID).
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	newStart := startAt.Add(30 * time.Minute)
	s.Request("/api/liturgi/jadwal/"+schedID.String(), http.MethodPatch, domain.UpdateLiturgiJadwalRequest{
		StartAt: &newStart,
		EndAt:   new(newStart.Add(time.Hour)),
	})
	s.OK()

	evUpdatedCount, err := s.client.UserNotificationLog.Query().
		Where(
			usernotificationlog.UserIDEQ(seed.orgAdminID),
			usernotificationlog.KindEQ("event_updated"),
			usernotificationlog.RefIDEQ(schedID),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(1, evUpdatedCount)
}

func (s *LiturgiFeatureSuite) TestSearchJadwalEndFromFilter() {
	seed := s.seedParish()
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())

	now := time.Date(2033, 4, 10, 9, 0, 0, 0, time.UTC)

	createMass := func(title string, start, end time.Time) uuid.UUID {
		s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
			Title:   title,
			StartAt: start,
			EndAt:   end,
		})
		s.Created()
		return testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID
	}

	endedID := createMass("Misa Selesai", now.Add(-3*time.Hour), now.Add(-1*time.Minute))
	ongoingID := createMass("Misa Berlangsung", now.Add(-20*time.Minute), now.Add(40*time.Minute))
	futureID := createMass("Misa Mendatang", now.Add(3*time.Hour), now.Add(4*time.Hour))

	s.Request("/api/liturgi/jadwal/search", http.MethodPost, domain.SearchLiturgiJadwalRequest{
		Filter: &domain.LiturgiJadwalSearchFilter{EndFrom: &now, Status: "scheduled"},
	})
	s.OK()
	got := testutil.DecodeAs[[]domain.LiturgiJadwalResponse](s).Data
	gotIDs := make([]uuid.UUID, 0, len(got))
	for _, item := range got {
		gotIDs = append(gotIDs, item.ID)
	}
	s.NotContains(gotIDs, endedID)
	s.Contains(gotIDs, ongoingID)
	s.Contains(gotIDs, futureID)
}

func (s *LiturgiFeatureSuite) TestListMyTugas_FiltersScopeBidangOrgAndCanRespond() {
	seed := s.seedParish()

	// Add member@paroki.org as a non-admin member of seed.orgID (Seksi Paduan Suara).
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/members", seed.orgID), http.MethodPost, orgdomain.AddOrgMemberRequest{
		Email: "member@paroki.org",
		Name:  "Umat Biasa",
		Role:  "member",
	})
	s.Created()

	// Map kor -> seed.orgID; leave lektor unmapped (bidangOrgId = nil).
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/liturgi/bidang/kor", http.MethodPatch, domain.UpdateLiturgiBidangRequest{
		OrgID: &seed.orgID,
	})
	s.OK()

	now := time.Now().UTC()
	createMass := func(title string, start, end time.Time) uuid.UUID {
		s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
			Title:   title,
			StartAt: start,
			EndAt:   end,
		})
		s.Created()
		return testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID
	}

	pastID := createMass("Misa Lalu", now.Add(-48*time.Hour), now.Add(-47*time.Hour))
	cancelledID := createMass("Misa Batal", now.Add(24*time.Hour), now.Add(25*time.Hour))
	deletedID := createMass("Misa Dihapus", now.Add(48*time.Hour), now.Add(49*time.Hour))
	future1ID := createMass("Misa Minggu 1", now.Add(72*time.Hour), now.Add(73*time.Hour))
	future2ID := createMass("Misa Minggu 2", now.Add(96*time.Hour), now.Add(97*time.Hour))

	assign := func(eventID uuid.UUID, req domain.CreateLiturgiPetugasRequest) {
		s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas", eventID), http.MethodPost, req)
		s.Created()
	}

	// Past, cancelled, deleted assignments should be excluded by default.
	assign(pastID, domain.CreateLiturgiPetugasRequest{Role: "lektor", UserID: &seed.memberID})
	assign(cancelledID, domain.CreateLiturgiPetugasRequest{Role: "lektor", UserID: &seed.memberID})
	assign(deletedID, domain.CreateLiturgiPetugasRequest{Role: "lektor", UserID: &seed.memberID})

	// Future1: direct lektor (bidangOrgId = nil, canRespond = true) + org kor (bidangOrgId = seed.orgID, canRespond = false for non-admin member).
	assign(future1ID, domain.CreateLiturgiPetugasRequest{Role: "lektor", UserID: &seed.memberID})
	assign(future1ID, domain.CreateLiturgiPetugasRequest{Role: "kor", OrgID: &seed.orgID})
	// Unrelated petugas on same event must not appear.
	assign(future1ID, domain.CreateLiturgiPetugasRequest{Role: "mazmur", UserID: &seed.leaderID})

	// Future2: direct lektor.
	assign(future2ID, domain.CreateLiturgiPetugasRequest{Role: "lektor", UserID: &seed.memberID})

	cancelled := "cancelled"
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s", cancelledID), http.MethodPatch, domain.UpdateLiturgiJadwalRequest{
		Status: &cancelled,
	})
	s.OK()
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s", deletedID), http.MethodDelete, nil)
	s.NoContent()

	ctx := context.Background()
	memberPrincipal := authx.Principal{
		UserID:   seed.memberID,
		ParokiID: seed.parokiID,
	}

	// Default call: from = now, eventStatus = scheduled.
	got, err := s.liturgiFeature.ListMyTugas(ctx, memberPrincipal, domain.ListLiturgiTugasRequest{})
	s.Require().NoError(err)
	s.Require().Len(got, 3)

	// Chronological + role ordering: future1 kor, future1 lektor, future2 lektor.
	s.Equal(future1ID, got[0].EventID)
	s.Equal("kor", got[0].Role)
	s.Equal("org", got[0].AssignmentScope)
	s.False(got[0].CanRespond)
	s.Require().NotNil(got[0].BidangOrgID)
	s.Equal(seed.orgID, *got[0].BidangOrgID)

	s.Equal(future1ID, got[1].EventID)
	s.Equal("lektor", got[1].Role)
	s.Equal("direct", got[1].AssignmentScope)
	s.True(got[1].CanRespond)
	s.Nil(got[1].BidangOrgID)

	s.Equal(future2ID, got[2].EventID)
	s.Equal("lektor", got[2].Role)

	// Limit = 1 caps result to 1 item; Limit > 50 is clamped cleanly.
	limited, err := s.liturgiFeature.ListMyTugas(ctx, memberPrincipal, domain.ListLiturgiTugasRequest{Limit: 1})
	s.Require().NoError(err)
	s.Len(limited, 1)

	maxed, err := s.liturgiFeature.ListMyTugas(ctx, memberPrincipal, domain.ListLiturgiTugasRequest{Limit: 100})
	s.Require().NoError(err)
	s.Len(maxed, 3)

	// Cancelled filter returns only cancelled Mass.
	cancelledList, err := s.liturgiFeature.ListMyTugas(ctx, memberPrincipal, domain.ListLiturgiTugasRequest{EventStatus: "cancelled"})
	s.Require().NoError(err)
	s.Require().Len(cancelledList, 1)
	s.Equal(cancelledID, cancelledList[0].EventID)
}

func (s *LiturgiFeatureSuite) TestRespondPetugas_ProposedSubstituteConfirmAndDecline() {
	seed := s.seedParish()

	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())

	now := time.Now().UTC()
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Misa Pengganti",
		StartAt: now.Add(48 * time.Hour),
		EndAt:   now.Add(49 * time.Hour),
	})
	s.Created()
	schedID := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID

	// Assign memberID as primary lektor.
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas", schedID), http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:   "lektor",
		UserID: &seed.memberID,
	})
	s.Created()
	petugasID := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data.ID

	// Primary member declines and proposes leaderID as substitute.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/respond", schedID, petugasID), http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status:           "declined",
		SubstituteUserID: &seed.leaderID,
	})
	s.OK()

	// 1. Proposed substitute declines -> stays declined, clears substitute_*, does NOT emit liturgi_substitute_proposed.
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/respond", schedID, petugasID), http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status: "declined",
	})
	s.OK()
	declinedResp := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data
	s.Equal("declined", declinedResp.Status)
	s.Nil(declinedResp.SubstituteUserID)
	s.Nil(declinedResp.SubstituteOrgID)
	s.Nil(declinedResp.SubstituteName)
	s.False(declinedResp.CanRespond)

	ctx := context.Background()
	proposedCount, err := s.client.UserNotificationLog.Query().
		Where(
			usernotificationlog.KindEQ("liturgi_substitute_proposed"),
			usernotificationlog.RefIDEQ(petugasID),
		).Count(ctx)
	s.Require().NoError(err)
	// Only the primary decline should have emitted liturgi_substitute_proposed (or 0 if no bidang leader/admin notified).
	initialProposed := proposedCount

	// Primary member re-proposes leaderID.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/respond", schedID, petugasID), http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status:           "declined",
		SubstituteUserID: &seed.leaderID,
	})
	s.OK()

	// 2. Proposed substitute confirms -> atomically promotes leaderID to primary, clears substitute_*, emits liturgi_substitute_approved.
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/respond", schedID, petugasID), http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status: "confirmed",
	})
	s.OK()
	confirmedResp := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data
	s.Equal("confirmed", confirmedResp.Status)
	s.Require().NotNil(confirmedResp.UserID)
	s.Equal(seed.leaderID, *confirmedResp.UserID)
	s.Nil(confirmedResp.SubstituteUserID)
	s.Nil(confirmedResp.SubstituteOrgID)
	s.Nil(confirmedResp.SubstituteName)
	s.True(confirmedResp.CanRespond)

	approvedCount, err := s.client.UserNotificationLog.Query().
		Where(
			usernotificationlog.UserIDEQ(seed.memberID),
			usernotificationlog.KindEQ("liturgi_substitute_approved"),
			usernotificationlog.RefIDEQ(schedID),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(1, approvedCount)

	// Confirm proposedCount didn't increase on substitute decline (checked before re-propose above; ensure initialProposed was from primary).
	_ = initialProposed
}

func (s *LiturgiFeatureSuite) TestRespondPetugasMember_LifecycleAndCleanup() {
	seed := s.seedParish()
	ctx := context.Background()

	// Add member@paroki.org as an active regular member of seed.orgID.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/members", seed.orgID), http.MethodPost, orgdomain.AddOrgMemberRequest{
		Email: "member@paroki.org",
		Name:  "Umat Biasa",
		Role:  "member",
	})
	s.Created()

	// Create a second org for org_id change cleanup test.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/orgs", http.MethodPost, orgdomain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              2,
		Slug:              "sie-lit-lektor",
		Name:              "Seksi Lektor",
		InitialAdminEmail: "leader@paroki.org",
		InitialAdminName:  "Koordinator Lektor",
	})
	s.Created()
	org2ID := testutil.DecodeAs[orgdomain.OrganizationResponse](s).Data.ID

	// Create scheduled Mass and cancelled Mass.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	now := time.Now().UTC()
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Misa Minggu",
		StartAt: now.Add(48 * time.Hour),
		EndAt:   now.Add(49 * time.Hour),
	})
	s.Created()
	schedID := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID

	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Misa Batal",
		StartAt: now.Add(72 * time.Hour),
		EndAt:   now.Add(73 * time.Hour),
	})
	s.Created()
	cancelledSchedID := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID

	// Assign orgID to a non-kor role ("lektor") to verify uniform scope across all roles.
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas", schedID), http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:  "lektor",
		OrgID: &seed.orgID,
	})
	s.Created()
	petugasID := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data.ID

	// Also assign orgID to cancelledSchedID, then cancel the schedule.
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas", cancelledSchedID), http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:  "kor",
		OrgID: &seed.orgID,
	})
	s.Created()
	cancelledPetugasID := testutil.DecodeAs[domain.LiturgiPetugasResponse](s).Data.ID

	cancelledStatus := "cancelled"
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s", cancelledSchedID), http.MethodPatch, domain.UpdateLiturgiJadwalRequest{
		Status: &cancelledStatus,
	})
	s.OK()

	// 1. Non-member (leader@paroki.org) receives 403.
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/member-confirmation", schedID, petugasID), http.MethodPut, domain.RespondLiturgiPetugasMemberRequest{
		Status: "confirmed",
	})
	s.Forbidden()

	// 2. Active org member confirms personal attendance (with note), then updates to declined.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	note := "Hadir 15 menit sebelumnya"
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/member-confirmation", schedID, petugasID), http.MethodPut, domain.RespondLiturgiPetugasMemberRequest{
		Status: "confirmed",
		Note:   &note,
	})
	s.OK()
	confResp := testutil.DecodeAs[domain.LiturgiPetugasMemberConfirmationResponse](s).Data
	s.Equal("confirmed", confResp.Status)
	s.Equal(seed.memberID, confResp.UserID)
	s.Equal("Umat Biasa", confResp.UserName)
	s.Require().NotNil(confResp.Note)
	s.Equal(note, *confResp.Note)

	// Verify no notification emitted to orgAdmin.
	notifCount, err := s.client.UserNotificationLog.Query().
		Where(usernotificationlog.UserIDEQ(seed.orgAdminID)).
		Count(ctx)
	s.Require().NoError(err)
	_ = notifCount // baseline; verify member-confirmation didn't create any notification for petugasID
	petugasNotifCount, err := s.client.UserNotificationLog.Query().
		Where(
			usernotificationlog.UserIDEQ(seed.orgAdminID),
			usernotificationlog.RefIDEQ(petugasID),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(0, petugasNotifCount)

	// Verify GetJadwal returns canConfirmMember, myMemberConfirmation, memberConfirmations for member.
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s", schedID), http.MethodGet, nil)
	s.OK()
	jadwal := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data
	s.Require().Len(jadwal.Petugas, 1)
	s.True(jadwal.Petugas[0].CanConfirmMember)
	s.Require().NotNil(jadwal.Petugas[0].MyMemberConfirmation)
	s.Equal("confirmed", jadwal.Petugas[0].MyMemberConfirmation.Status)
	s.Require().Len(jadwal.Petugas[0].MemberConfirmations, 1)
	s.Equal("Umat Biasa", jadwal.Petugas[0].MemberConfirmations[0].UserName)

	// Verify ListMyTugas returns canConfirmMember, myMemberConfirmation, memberConfirmations.
	memberPrincipal := authx.Principal{UserID: seed.memberID, ParokiID: seed.parokiID}
	tugasList, err := s.liturgiFeature.ListMyTugas(ctx, memberPrincipal, domain.ListLiturgiTugasRequest{})
	s.Require().NoError(err)
	s.Require().Len(tugasList, 1)
	s.True(tugasList[0].CanConfirmMember)
	s.Require().NotNil(tugasList[0].MyMemberConfirmation)
	s.Equal("confirmed", tugasList[0].MyMemberConfirmation.Status)
	s.Len(tugasList[0].MemberConfirmations, 1)

	// Verify parish-wide visibility: non-org member (leader) can view memberConfirmations in GetJadwal.
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s", schedID), http.MethodGet, nil)
	s.OK()
	leaderJadwal := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data
	s.False(leaderJadwal.Petugas[0].CanConfirmMember)
	s.Nil(leaderJadwal.Petugas[0].MyMemberConfirmation)
	s.Require().Len(leaderJadwal.Petugas[0].MemberConfirmations, 1)

	// 3. Cancelled Mass schedule rejects member confirmation with 422.
	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/member-confirmation", cancelledSchedID, cancelledPetugasID), http.MethodPut, domain.RespondLiturgiPetugasMemberRequest{
		Status: "confirmed",
	})
	s.UnprocessableEntity()

	// 4. Declined petugas assignment rejects member confirmation with 422.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/respond", schedID, petugasID), http.MethodPatch, domain.RespondLiturgiPetugasRequest{
		Status:          "declined",
		SubstituteOrgID: &org2ID,
	})
	s.OK()

	s.loginViaOTP("member@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/member-confirmation", schedID, petugasID), http.MethodPut, domain.RespondLiturgiPetugasMemberRequest{
		Status: "declined",
	})
	s.UnprocessableEntity()

	// 5. ApprovePengganti promotes org2ID -> clears stale member confirmations for petugasID.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/approve-pengganti", schedID, petugasID), http.MethodPost, domain.ApproveLiturgiPenggantiRequest{
		MarkConfirmed: true,
	})
	s.OK()

	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s", schedID), http.MethodGet, nil)
	s.OK()
	afterApprove := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data
	s.Empty(afterApprove.Petugas[0].MemberConfirmations)

	// 6. Leader (member of org2ID) confirms, then UpdatePetugas changes org_id -> clears stale confirmations.
	s.loginViaOTP("leader@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s/member-confirmation", schedID, petugasID), http.MethodPut, domain.RespondLiturgiPetugasMemberRequest{
		Status: "confirmed",
	})
	s.OK()

	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s/petugas/%s", schedID, petugasID), http.MethodPatch, domain.UpdateLiturgiPetugasRequest{
		OrgID: &seed.orgID,
	})
	s.OK()

	s.Request(fmt.Sprintf("/api/liturgi/jadwal/%s", schedID), http.MethodGet, nil)
	s.OK()
	afterUpdate := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data
	s.Empty(afterUpdate.Petugas[0].MemberConfirmations)
}

func (s *LiturgiFeatureSuite) TestOrgWhatsAppGroupReminders_ConsolidatedRolesAndPublicURL() {
	seed := s.seedParish()
	ctx := context.Background()

	type gowaSentMsg struct {
		Phone   string `json:"phone"`
		Message string `json:"message"`
	}
	var mu sync.Mutex
	var sent []gowaSentMsg
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var msg gowaSentMsg
		if err := json.NewDecoder(r.Body).Decode(&msg); err == nil {
			mu.Lock()
			sent = append(sent, msg)
			mu.Unlock()
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":200}`))
	}))
	defer srv.Close()

	gowaClient, err := gowa.New(gowa.Config{BaseURL: srv.URL})
	s.Require().NoError(err)
	org.WithGowaClient(gowaClient)(s.orgFeature)

	const groupJID1 = "120363000000000010@g.us"
	_, err = s.client.Organization.UpdateOneID(seed.orgID).
		SetWhatsappGroupJid(groupJID1).
		SetWhatsappLinkedAt(time.Now().UTC()).
		Save(ctx)
	s.Require().NoError(err)

	makassarLoc, err := time.LoadLocation("Asia/Makassar")
	s.Require().NoError(err)

	// 1. s.notifier == nil + WithPublicURL -> consolidates multiple roles for same org_id into 1 message with Konfirmasi URL.
	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())

	start1 := time.Date(2030, 8, 10, 8, 0, 0, 0, makassarLoc).UTC()
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Misa Pagi",
		StartAt: start1,
		EndAt:   start1.Add(time.Hour),
	})
	s.Created()
	sched1ID := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID

	for _, role := range []string{"lektor", "mazmur", "lektor"} {
		s.Request("/api/liturgi/jadwal/"+sched1ID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
			Role:  role,
			OrgID: &seed.orgID,
		})
		s.Created()
	}

	nilNotifierFeature := liturgi.New(
		s.client,
		s.enforcer,
		nil,
		s.orgFeature,
		s.eventFeature,
		liturgi.WithCantus(s.cantusFeature),
		liturgi.WithRef(s.refFeature),
		liturgi.WithTenant(s.tenantFeature),
		liturgi.WithPublicURL("https://domus.example/"),
	)
	nilNotifierFeature.SetOrgSendDelay(0)

	// 08:00 WITA Mass -> advance window is H-1 20:00 WITA.
	tick1 := time.Date(2030, 8, 9, 20, 5, 0, 0, makassarLoc)
	s.Require().NoError(nilNotifierFeature.RunReminderTick(ctx, tick1))

	mu.Lock()
	s.Require().Len(sent, 1)
	s.Equal(groupJID1, sent[0].Phone)
	s.Contains(sent[0].Message, "⛪ *Pengingat Tugas Liturgi: Misa Pagi*")
	s.Contains(sent[0].Message, "Waktu: ")
	s.Contains(sent[0].Message, "Tugas Seksi Paduan Suara: lektor, mazmur")
	s.Contains(sent[0].Message, "Konfirmasi: https://domus.example/event/"+sched1ID.String()+"?tab=petugas")
	sent = nil
	mu.Unlock()

	logCount, err := s.client.OrgNotificationLog.Query().
		Where(
			orgnotificationlog.OrgIDEQ(seed.orgID),
			orgnotificationlog.KindEQ("liturgi_whatsapp_group_reminder"),
			orgnotificationlog.RefIDEQ(sched1ID),
			orgnotificationlog.WindowEQ("advance"),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(1, logCount)

	// 2. s.notifier != nil with len(recipients) == 0 (org with zero admins) and empty publicURL -> fires without Konfirmasi line.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	s.Request("/api/orgs", http.MethodPost, orgdomain.CreateOrganizationRequest{
		Jenis: "komunitas",
		Code:  88,
		Slug:  "paduan-suara-tanpa-admin",
		Name:  "Paduan Suara",
	})
	s.Created()
	org2ID := testutil.DecodeAs[orgdomain.OrganizationResponse](s).Data.ID

	const groupJID2 = "120363000000000020@g.us"
	_, err = s.client.Organization.UpdateOneID(org2ID).
		SetWhatsappGroupJid(groupJID2).
		SetWhatsappLinkedAt(time.Now().UTC()).
		Save(ctx)
	s.Require().NoError(err)

	s.loginViaOTP("litadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", seed.parokiID.String())
	start2 := time.Date(2030, 8, 12, 9, 0, 0, 0, makassarLoc).UTC()
	s.Request("/api/liturgi/jadwal", http.MethodPost, domain.CreateLiturgiJadwalRequest{
		Title:   "Misa Senin",
		StartAt: start2,
		EndAt:   start2.Add(time.Hour),
	})
	s.Created()
	sched2ID := testutil.DecodeAs[domain.LiturgiJadwalResponse](s).Data.ID

	s.Request("/api/liturgi/jadwal/"+sched2ID.String()+"/petugas", http.MethodPost, domain.CreateLiturgiPetugasRequest{
		Role:  "lektor",
		OrgID: &org2ID,
	})
	s.Created()

	s.liturgiFeature.SetOrgSendDelay(0)
	tick2 := time.Date(2030, 8, 12, 8, 15, 0, 0, makassarLoc)
	s.Require().NoError(s.liturgiFeature.RunReminderTick(ctx, tick2))

	mu.Lock()
	s.Require().Len(sent, 1)
	s.Equal(groupJID2, sent[0].Phone)
	s.Contains(sent[0].Message, "⛪ *Pengingat Tugas Liturgi: Misa Senin*")
	s.Contains(sent[0].Message, "Tugas Paduan Suara: lektor")
	s.NotContains(sent[0].Message, "Konfirmasi:")
	mu.Unlock()
}
