package event_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/orgnotificationlog"
	enttenant "github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/org"
	orgdomain "github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/place"
	placedomain "github.com/paroki/domus/internal/place/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/s3x"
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

type EventFeatureSuite struct {
	testutil.ApiTestSuite[any]
	client        *ent.Client
	enforcer      *authz.Enforcer
	sender        *stubOTPSender
	waStub        *stubChannelNotif
	userFeature   *user.Feature
	refFeature    *ref.Feature
	tenantFeature *tenant.Feature
	orgFeature    *org.Feature
	placeFeature  *place.Feature
	eventFeature  *event.Feature
}

func TestEventFeatureSuite(t *testing.T) {
	suite.Run(t, new(EventFeatureSuite))
}

func (s *EventFeatureSuite) SetupTest() {
	s.ApiTestSuite.SetupTest()
	s.client = testutil.NewEntClient(s.T())
	enforcer, err := authz.NewEnforcer(s.client)
	s.Require().NoError(err)
	s.enforcer = enforcer
	s.sender = &stubOTPSender{}
	s.waStub = &stubChannelNotif{}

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

	s.userFeature = user.New(s.client, s.enforcer, userCfg, slog.New(slog.DiscardHandler), user.WithOTPSender(s.sender), user.WithChannelNotification("whatsapp", s.waStub))
	s.refFeature = ref.New(s.client, s.enforcer, s.userFeature)
	s.tenantFeature = tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)
	s.orgFeature = org.New(s.client, s.enforcer, s.userFeature, s.refFeature, orgCfg, org.WithTenant(s.tenantFeature))
	s.userFeature.SetInviteJoiner(s.orgFeature)
	s.eventFeature = event.New(s.client, s.enforcer, s.userFeature, s.orgFeature, eventCfg, event.WithRef(s.refFeature), event.WithTenant(s.tenantFeature))
	s.placeFeature = place.New(s.client, s.enforcer, s.userFeature, s.orgFeature)
	s.placeFeature.SetEventInUseChecker(s.eventFeature.HasPublicEventUsingPlace)
	s.eventFeature.SetPlaceReader(testEventPlaceAdapter{places: s.placeFeature})
	s.orgFeature.RegisterInUseChecker(s.placeFeature.IsOrgInUse)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.eventFeature, s.placeFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.WithFeatures(s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.eventFeature, s.placeFeature)
}

type testEventPlaceAdapter struct {
	places *place.Feature
}

func (a testEventPlaceAdapter) GetPlaceForEvent(ctx context.Context, p authx.Principal, placeID uuid.UUID, includeDeleted bool) (*event.PlaceInfo, error) {
	pl, err := a.places.GetPlaceForEvent(ctx, p, placeID, includeDeleted)
	if err != nil {
		return nil, err
	}
	return &event.PlaceInfo{
		ID:           pl.ID,
		OrgID:        pl.OrgID,
		Visibility:   pl.Visibility,
		Name:         pl.Name,
		Address:      pl.Address,
		Latitude:     pl.Latitude,
		Longitude:    pl.Longitude,
		RadiusMeters: pl.RadiusMeters,
		MapURL:       pl.MapURL,
		Deleted:      pl.DeletedAt != nil,
	}, nil
}

func (s *EventFeatureSuite) loginViaOTP(email string) {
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

func (s *EventFeatureSuite) seedParokiAndOrg() (parokiID, orgID uuid.UUID) {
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
	parokiID = testutil.DecodeAs[refdomain.ParokiResponse](s).Data.ID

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
		Email: "outsider@paroki.org",
		Name:  "Paroki User",
		Role:  "member",
	})
	s.Created()

	// Paroki admin creates org with orgadmin@paroki.org as initial admin, then adds orgmember@paroki.org.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	s.Request("/api/orgs", http.MethodPost, orgdomain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "omk",
		Name:              "Orang Muda Katolik",
		InitialAdminEmail: "orgadmin@paroki.org",
		InitialAdminName:  "OMK Admin",
	})
	s.Created()
	orgID = testutil.DecodeAs[orgdomain.OrganizationResponse](s).Data.ID

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgID), http.MethodPost, orgdomain.AddOrgMemberRequest{
		Email: "orgmember@paroki.org",
		Name:  "OMK Member",
		Role:  "member",
	})
	s.Created()

	return parokiID, orgID
}

func (s *EventFeatureSuite) TestEventCRUD_VisibilityAndRBAC() {
	parokiID, orgID := s.seedParokiAndOrg()

	startAt := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	endAt := startAt.Add(2 * time.Hour)
	deadline := startAt.Add(-2 * time.Hour)

	// Missing tenant returns 400 TENANT_REQUIRED for user with no paroki membership.
	_, err := s.userFeature.EnsureUser(context.Background(), "notenant@paroki.org", "No Tenant", "", "email", "notenant@paroki.org")
	s.Require().NoError(err)
	s.loginViaOTP("notenant@paroki.org")
	s.SetHeader("X-Paroki-Id", "")
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{})
	s.BadRequest()
	s.Equal("TENANT_REQUIRED", s.GetErrorResponse().Error.Code)

	// Non-member ref:parish-admin CANNOT create events (403 EVENT_FORBIDDEN).
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Unauthorized Parish Admin Event",
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// org:member CANNOT create events (403 EVENT_FORBIDDEN).
	s.loginViaOTP("orgmember@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Unauthorized Member Event",
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// org:admin creates public and private events; invalid time range returns 400 EVENT_INVALID_TIME_RANGE.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Invalid Range",
		StartAt: endAt,
		EndAt:   startAt,
	})
	s.BadRequest()
	s.Equal("EVENT_INVALID_TIME_RANGE", s.GetErrorResponse().Error.Code)

	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:        &orgID,
		Title:        "Misa OMK",
		Location:     new("Gereja Katedral"),
		StartAt:      startAt,
		EndAt:        endAt,
		RsvpDeadline: &deadline,
	})
	s.Created()
	pubEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Equal("public", pubEv.Visibility)
	s.Equal("scheduled", pubEv.Status)
	s.True(pubEv.RsvpEnabled)
	s.True(pubEv.RsvpOpen)
	s.Equal("omk", pubEv.OrgCode)
	s.Require().NotNil(pubEv.MyOrgRole)
	s.Equal("admin", *pubEv.MyOrgRole)

	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:      &orgID,
		Title:      "Rapat Internal OMK",
		StartAt:    startAt.Add(24 * time.Hour),
		EndAt:      endAt.Add(24 * time.Hour),
		Visibility: "private",
	})
	s.Created()
	privEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Equal("private", privEv.Visibility)

	// Non-member parish user sees ONLY public event in search, and gets 403 on private GET.
	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{})
	s.OK()
	outsiderList := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Len(outsiderList, 1)
	s.Equal(pubEv.ID, outsiderList[0].ID)
	s.Nil(outsiderList[0].MyOrgRole)

	s.Request(fmt.Sprintf("/api/events/%s", privEv.ID), http.MethodGet, nil)
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Non-member ref:parish-admin ALSO sees only public event (no implicit private access).
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{})
	s.OK()
	padminList := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Len(padminList, 1)
	s.Equal(pubEv.ID, padminList[0].ID)

	// org:member sees BOTH public and private events with myOrgRole="member".
	s.loginViaOTP("orgmember@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{})
	s.OK()
	memberList := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Len(memberList, 2)

	s.Request(fmt.Sprintf("/api/events/%s", privEv.ID), http.MethodGet, nil)
	s.OK()
	gotPriv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(gotPriv.MyOrgRole)
	s.Equal("member", *gotPriv.MyOrgRole)

	// org:admin updates & cancels public event, then soft-deletes private event.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	cancelled := "cancelled"
	clearDL := true
	newTitle := "Misa OMK (Cancelled)"
	s.Request(fmt.Sprintf("/api/events/%s", pubEv.ID), http.MethodPatch, domain.UpdateEventRequest{
		Title:             &newTitle,
		Status:            &cancelled,
		ClearRsvpDeadline: &clearDL,
	})
	s.OK()
	updatedPub := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Equal(newTitle, updatedPub.Title)
	s.Equal("cancelled", updatedPub.Status)
	s.Nil(updatedPub.RsvpDeadline)
	s.False(updatedPub.RsvpOpen)

	s.Request(fmt.Sprintf("/api/events/%s", privEv.ID), http.MethodDelete, nil)
	s.NoContent()

	s.Request(fmt.Sprintf("/api/events/%s", privEv.ID), http.MethodGet, nil)
	s.NotFound()
	s.Equal("EVENT_NOT_FOUND", s.GetErrorResponse().Error.Code)
}

func (s *EventFeatureSuite) TestEventRSVP_UpsertDeleteCutoffSummaryAndRoster() {
	parokiID, orgID := s.seedParokiAndOrg()

	// Add a 3rd active member so totalActiveMembers == 3.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/orgs/%s/members", orgID), http.MethodPost, orgdomain.AddOrgMemberRequest{
		Email: "member2@paroki.org",
		Name:  "OMK Member 2",
		Role:  "member",
	})
	s.Created()

	startAt := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	endAt := startAt.Add(2 * time.Hour)

	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Latihan Koor",
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Created()
	ev := testutil.DecodeAs[domain.EventResponse](s).Data

	// Non-member (outsider & ref:parish-admin) cannot RSVP, delete RSVP, or view summary/roster -> 403 EVENT_FORBIDDEN.
	for _, nonMember := range []string{"outsider@paroki.org", "padmin@paroki.org"} {
		s.loginViaOTP(nonMember)
		s.SetHeader("X-Paroki-Id", parokiID.String())
		s.Request(fmt.Sprintf("/api/events/%s/rsvp", ev.ID), http.MethodPost, domain.UpsertEventRSVPRequest{Status: "going"})
		s.Forbidden()
		s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

		s.Request(fmt.Sprintf("/api/events/%s/rsvp", ev.ID), http.MethodDelete, nil)
		s.Forbidden()

		s.Request(fmt.Sprintf("/api/events/%s/rsvps/summary", ev.ID), http.MethodGet, nil)
		s.Forbidden()

		s.Request(fmt.Sprintf("/api/events/%s/rsvps/search", ev.ID), http.MethodPost, domain.SearchEventRSVPsRequest{})
		s.Forbidden()
	}

	// org:member upserts RSVP with note, then updates status and clears note.
	s.loginViaOTP("orgmember@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", ev.ID), http.MethodPost, domain.UpsertEventRSVPRequest{
		Status: "going",
		Note:   new("  Hadir tepat waktu  "),
	})
	s.OK()
	rsvp1 := testutil.DecodeAs[domain.EventRSVPResponse](s).Data
	s.Equal("going", rsvp1.Status)
	s.Require().NotNil(rsvp1.Note)
	s.Equal("Hadir tepat waktu", *rsvp1.Note)
	s.Equal("OMK Member", rsvp1.Name)
	s.Equal("member", rsvp1.OrgRole)

	// Idempotent update clears note when empty string.
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", ev.ID), http.MethodPost, domain.UpsertEventRSVPRequest{
		Status: "maybe",
		Note:   new(""),
	})
	s.OK()
	rsvp1Updated := testutil.DecodeAs[domain.EventRSVPResponse](s).Data
	s.Equal(rsvp1.ID, rsvp1Updated.ID)
	s.Equal("maybe", rsvp1Updated.Status)
	s.Nil(rsvp1Updated.Note)

	// member2 RSVPs "going", orgadmin RSVPs "not_going".
	s.loginViaOTP("member2@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", ev.ID), http.MethodPost, domain.UpsertEventRSVPRequest{
		Status: "going",
		Note:   new("Bawa gitar"),
	})
	s.OK()
	rsvp2 := testutil.DecodeAs[domain.EventRSVPResponse](s).Data
	s.Equal("going", rsvp2.Status)

	// Verify GET /api/events/{id} and POST /api/events/search populate myRsvp & rsvpSummary for org member.
	s.Request(fmt.Sprintf("/api/events/%s", ev.ID), http.MethodGet, nil)
	s.OK()
	gotEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(gotEv.MyRsvp)
	s.Equal("going", gotEv.MyRsvp.Status)
	s.Require().NotNil(gotEv.RsvpSummary)
	s.Equal(1, gotEv.RsvpSummary.Going)
	s.Equal(1, gotEv.RsvpSummary.Maybe)
	s.Equal(0, gotEv.RsvpSummary.NotGoing)
	s.Equal(2, gotEv.RsvpSummary.TotalResponded)
	s.Equal(3, gotEv.RsvpSummary.TotalActiveMembers)
	s.Equal(1, gotEv.RsvpSummary.Unresponded)

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{})
	s.OK()
	searchedEvs := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(searchedEvs, 1)
	s.Require().NotNil(searchedEvs[0].MyRsvp)
	s.Require().NotNil(searchedEvs[0].RsvpSummary)

	// Verify GET /rsvps/summary and POST /rsvps/search filtering + cursor pagination.
	s.Request(fmt.Sprintf("/api/events/%s/rsvps/summary", ev.ID), http.MethodGet, nil)
	s.OK()
	summary := testutil.DecodeAs[domain.EventRSVPSummaryResponse](s).Data
	s.Equal(2, summary.TotalResponded)
	s.Equal(3, summary.TotalActiveMembers)
	s.Equal(1, summary.Unresponded)

	s.Request(fmt.Sprintf("/api/events/%s/rsvps/search", ev.ID), http.MethodPost, domain.SearchEventRSVPsRequest{
		Limit: 1,
	})
	s.OK()
	page1 := testutil.DecodeAs[[]domain.EventRSVPResponse](s)
	s.Len(page1.Data, 1)
	s.True(page1.Meta.HasMore)
	s.NotEmpty(page1.Meta.NextCursor)

	s.Request(fmt.Sprintf("/api/events/%s/rsvps/search", ev.ID), http.MethodPost, domain.SearchEventRSVPsRequest{
		Cursor: page1.Meta.NextCursor,
		Limit:  1,
	})
	s.OK()
	page2 := testutil.DecodeAs[[]domain.EventRSVPResponse](s)
	s.Len(page2.Data, 1)
	s.False(page2.Meta.HasMore)
	s.NotEqual(page1.Data[0].ID, page2.Data[0].ID)

	// Filter by status="going" and q="gitar".
	s.Request(fmt.Sprintf("/api/events/%s/rsvps/search", ev.ID), http.MethodPost, domain.SearchEventRSVPsRequest{
		Q:      "gitar",
		Filter: &domain.EventRSVPSearchFilter{Status: "going"},
	})
	s.OK()
	filtered := testutil.DecodeAs[[]domain.EventRSVPResponse](s).Data
	s.Len(filtered, 1)
	s.Equal(rsvp2.ID, filtered[0].ID)

	// Hard delete RSVP + idempotent 204.
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", ev.ID), http.MethodDelete, nil)
	s.NoContent()
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", ev.ID), http.MethodDelete, nil)
	s.NoContent()

	// Cutoff tests: within grace period (startAt 10m ago, grace 30m) -> allowed!
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	graceStart := time.Now().UTC().Add(-10 * time.Minute)
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Within Grace Period",
		StartAt: graceStart,
		EndAt:   graceStart.Add(2 * time.Hour),
	})
	s.Created()
	graceEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.True(graceEv.RsvpOpen)
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", graceEv.ID), http.MethodPost, domain.UpsertEventRSVPRequest{Status: "going"})
	s.OK()

	// Past grace period (startAt 45m ago) -> 409 EVENT_RSVP_CLOSED.
	pastGraceStart := time.Now().UTC().Add(-45 * time.Minute)
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Past Grace Period",
		StartAt: pastGraceStart,
		EndAt:   pastGraceStart.Add(2 * time.Hour),
	})
	s.Created()
	pastGraceEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.False(pastGraceEv.RsvpOpen)
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", pastGraceEv.ID), http.MethodPost, domain.UpsertEventRSVPRequest{Status: "going"})
	s.Conflict()
	s.Equal("EVENT_RSVP_CLOSED", s.GetErrorResponse().Error.Code)

	// Past rsvpDeadline -> 409 EVENT_RSVP_CLOSED.
	pastDL := time.Now().UTC().Add(-5 * time.Minute)
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:        &orgID,
		Title:        "Past Deadline",
		StartAt:      startAt,
		EndAt:        endAt,
		RsvpDeadline: &pastDL,
	})
	s.Created()
	pastDLEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", pastDLEv.ID), http.MethodPost, domain.UpsertEventRSVPRequest{Status: "going"})
	s.Conflict()
	s.Equal("EVENT_RSVP_CLOSED", s.GetErrorResponse().Error.Code)

	// rsvpEnabled=false -> 409 EVENT_RSVP_CLOSED.
	disabled := false
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:       &orgID,
		Title:       "RSVP Disabled",
		StartAt:     startAt,
		EndAt:       endAt,
		RsvpEnabled: &disabled,
	})
	s.Created()
	disabledEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", disabledEv.ID), http.MethodPost, domain.UpsertEventRSVPRequest{Status: "going"})
	s.Conflict()
	s.Equal("EVENT_RSVP_CLOSED", s.GetErrorResponse().Error.Code)

	// Cancelled event -> 409 EVENT_RSVP_CLOSED on POST & DELETE, but summary/search still work!
	cancelled := "cancelled"
	s.Request(fmt.Sprintf("/api/events/%s", ev.ID), http.MethodPatch, domain.UpdateEventRequest{Status: &cancelled})
	s.OK()
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", ev.ID), http.MethodPost, domain.UpsertEventRSVPRequest{Status: "going"})
	s.Conflict()
	s.Equal("EVENT_RSVP_CLOSED", s.GetErrorResponse().Error.Code)
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", ev.ID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("EVENT_RSVP_CLOSED", s.GetErrorResponse().Error.Code)

	s.Request(fmt.Sprintf("/api/events/%s/rsvps/summary", ev.ID), http.MethodGet, nil)
	s.OK()
	s.Request(fmt.Sprintf("/api/events/%s/rsvps/search", ev.ID), http.MethodPost, domain.SearchEventRSVPsRequest{})
	s.OK()
}

func (s *EventFeatureSuite) TestParishLevelEventsAndOpenRSVP() {
	parokiID, orgID := s.seedParokiAndOrg()
	startAt := time.Now().UTC().Add(24 * time.Hour)
	endAt := startAt.Add(2 * time.Hour)

	// 1. org:admin CANNOT create parish-level event (orgId nil or uuid.Nil) -> 403 EVENT_FORBIDDEN.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:   "Unauthorized Parish Event",
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	nilOrg := uuid.Nil
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &nilOrg,
		Title:   "Unauthorized Nil UUID Parish Event",
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// 2. tenant:paroki-admin CANNOT create private parish-level event -> 422 VALIDATION_ERROR.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:      "Private Parish Event",
		StartAt:    startAt,
		EndAt:      endAt,
		Visibility: "private",
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// 3. tenant:paroki-admin creates public parish-level event.
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:   "Misa Syukur Paroki",
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Created()
	parishEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Nil(parishEv.OrgID)
	s.Equal("public", parishEv.Visibility)
	s.True(parishEv.CanManage)
	s.True(parishEv.CanRsvp)

	// 4. Cannot update parish-level event to private -> 422 VALIDATION_ERROR.
	privVis := "private"
	s.Request(fmt.Sprintf("/api/events/%s", parishEv.ID), http.MethodPatch, domain.UpdateEventRequest{
		Visibility: &privVis,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// 5. org:admin CANNOT update or delete parish-level event -> 403 EVENT_FORBIDDEN.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	newTitle := "Hijack"
	s.Request(fmt.Sprintf("/api/events/%s", parishEv.ID), http.MethodPatch, domain.UpdateEventRequest{Title: &newTitle})
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)
	s.Request(fmt.Sprintf("/api/events/%s", parishEv.ID), http.MethodDelete, nil)
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Create an org event as well to test parokiWideOnly filter.
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Rapat OMK",
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Created()

	// 6. Regular parish member (outsider@paroki.org) can see, RSVP, view summary & roster on parish-level event.
	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	parokiWide := true
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{ParokiWideOnly: &parokiWide},
	})
	s.OK()
	wideList := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(wideList, 1)
	s.Equal(parishEv.ID, wideList[0].ID)
	s.False(wideList[0].CanManage)
	s.True(wideList[0].CanRsvp)

	s.Request(fmt.Sprintf("/api/events/%s/rsvp", parishEv.ID), http.MethodPost, domain.UpsertEventRSVPRequest{
		Status: "going",
		Note:   new("Hadir bersama keluarga"),
	})
	s.OK()
	rsvp := testutil.DecodeAs[domain.EventRSVPResponse](s).Data
	s.Equal("going", rsvp.Status)
	s.Empty(rsvp.OrgRole)

	s.Request(fmt.Sprintf("/api/events/%s/rsvps/summary", parishEv.ID), http.MethodGet, nil)
	s.OK()
	summary := testutil.DecodeAs[domain.EventRSVPSummaryResponse](s).Data
	s.Equal(1, summary.Going)
	// seedParokiAndOrg adds 4 paroki tenant members: padmin, outsider, orgadmin, orgmember.
	s.Equal(4, summary.TotalActiveMembers)
	s.Equal(3, summary.Unresponded)

	s.Request(fmt.Sprintf("/api/events/%s/rsvps/search", parishEv.ID), http.MethodPost, domain.SearchEventRSVPsRequest{})
	s.OK()
	roster := testutil.DecodeAs[[]domain.EventRSVPResponse](s).Data
	s.Require().Len(roster, 1)
	s.Empty(roster[0].Email)
	s.Nil(roster[0].Phone)

	// 7. Non-member of parish (super@paroki.org has no paroki TenantMember row) gets 403 on RSVP endpoints.
	s.loginViaOTP("super@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", parishEv.ID), http.MethodPost, domain.UpsertEventRSVPRequest{Status: "going"})
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// 8. tenant:paroki-admin can update and delete the parish-level event.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	updatedTitle := "Misa Syukur Agung Paroki"
	s.Request(fmt.Sprintf("/api/events/%s", parishEv.ID), http.MethodPatch, domain.UpdateEventRequest{Title: &updatedTitle})
	s.OK()
	s.Equal(updatedTitle, testutil.DecodeAs[domain.EventResponse](s).Data.Title)

	s.Request(fmt.Sprintf("/api/events/%s", parishEv.ID), http.MethodDelete, nil)
	s.NoContent()
}

func (s *EventFeatureSuite) TestEventJenisLookupValidationAndFilter() {
	parokiID, orgID := s.seedParokiAndOrg()
	startAt := time.Now().UTC().Add(24 * time.Hour)
	endAt := startAt.Add(2 * time.Hour)

	// 1. Create custom active event_type lookup for this paroki via tenant:paroki-admin.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/ref/lookups", http.MethodPost, refdomain.CreateLookupRequest{
		Category: "event_type",
		Code:     "ziarah",
		Label:    "Ziarah Rohani",
	})
	s.Created()

	// 2. org:admin creates event with built-in jenis (trimmed & lowercased) and custom lookup jenis.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	misaJenis := "  MISA "
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Misa OMK",
		Jenis:   &misaJenis,
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.Created()
	misaEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(misaEv.Jenis)
	s.Equal("misa", *misaEv.Jenis)

	ziarahJenis := "ziarah"
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Ziarah Gua Maria",
		Jenis:   &ziarahJenis,
		StartAt: startAt.Add(24 * time.Hour),
		EndAt:   endAt.Add(24 * time.Hour),
	})
	s.Created()
	ziarahEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(ziarahEv.Jenis)
	s.Equal("ziarah", *ziarahEv.Jenis)

	// 3. Unknown jenis returns 422 VALIDATION_ERROR.
	badJenis := "tidak-ada"
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Invalid Jenis",
		Jenis:   &badJenis,
		StartAt: startAt,
		EndAt:   endAt,
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// 4. Filter by jenis.
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{Jenis: "ziarah"},
	})
	s.OK()
	filtered := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(filtered, 1)
	s.Equal(ziarahEv.ID, filtered[0].ID)

	// 5. Update jenis and clear jenis with empty string "".
	rapatJenis := "rapat"
	s.Request(fmt.Sprintf("/api/events/%s", misaEv.ID), http.MethodPatch, domain.UpdateEventRequest{
		Jenis: &rapatJenis,
	})
	s.OK()
	updated := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(updated.Jenis)
	s.Equal("rapat", *updated.Jenis)

	emptyJenis := ""
	s.Request(fmt.Sprintf("/api/events/%s", misaEv.ID), http.MethodPatch, domain.UpdateEventRequest{
		Jenis: &emptyJenis,
	})
	s.OK()
	cleared := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Nil(cleared.Jenis)
}

type stubChannelNotif struct {
	calls []struct {
		target  string
		payload user.NotificationPayload
	}
}

func (n *stubChannelNotif) SendNotification(_ context.Context, target string, payload user.NotificationPayload) error {
	n.calls = append(n.calls, struct {
		target  string
		payload user.NotificationPayload
	}{target: target, payload: payload})
	return nil
}

func (s *EventFeatureSuite) TestNotifications_InstantTriggersAndQuietHourReminders() {
	ctx := context.Background()
	parokiID, orgID := s.seedParokiAndOrg()

	member, err := s.userFeature.EnsureUser(ctx, "orgmember@paroki.org", "OMK Member", "", "email", "orgmember@paroki.org")
	s.Require().NoError(err)
	_, err = s.client.User.UpdateOneID(member.ID).
		SetPhone("+6281000000002").
		SetTimezone("Asia/Jakarta").
		Save(ctx)
	s.Require().NoError(err)
	s.waStub.calls = nil

	// 1. Parish-level event (org_id == nil) MUST NOT auto-broadcast event_created
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	parishStart := time.Date(2030, 5, 10, 10, 0, 0, 0, time.UTC)
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:   "Misa Paroki",
		StartAt: parishStart,
		EndAt:   parishStart.Add(2 * time.Hour),
	})
	s.Created()
	s.Len(s.waStub.calls, 0)

	// 2. Org-owned event notifies active org member (excluding creator)
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	orgStart := time.Date(2030, 5, 11, 10, 0, 0, 0, time.UTC)
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Latihan Koor OMK",
		StartAt: orgStart,
		EndAt:   orgStart.Add(2 * time.Hour),
	})
	s.Created()
	orgEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Len(s.waStub.calls, 1)
	s.Equal("+6281000000002", s.waStub.calls[0].target)
	s.Equal("Latihan Koor OMK", s.waStub.calls[0].payload.Title)

	// Member RSVPs "going"
	s.loginViaOTP("orgmember@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", orgEv.ID), http.MethodPost, domain.UpsertEventRSVPRequest{Status: "going"})
	s.OK()

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// 3. Rescheduling StartAt triggers event_updated
	s.waStub.calls = nil
	newStart := orgStart.Add(time.Hour)
	newEnd := newStart.Add(2 * time.Hour)
	s.Request(fmt.Sprintf("/api/events/%s", orgEv.ID), http.MethodPatch, domain.UpdateEventRequest{
		StartAt: &newStart,
		EndAt:   &newEnd,
	})
	s.OK()
	s.Len(s.waStub.calls, 1)
	s.Contains(s.waStub.calls[0].payload.Body, "diperbarui")

	// 4. ReminderScheduler h-24h quiet-hour shift + combined role body
	s.waStub.calls = nil
	jktLoc, err := time.LoadLocation("Asia/Jakarta")
	s.Require().NoError(err)

	quietStartLocal := time.Date(2030, 5, 20, 1, 0, 0, 0, jktLoc)
	quietEv, err := s.client.Event.Create().
		SetParokiID(parokiID).
		SetOrgID(orgID).
		SetCreatedBy(member.ID).
		SetTitle("Misa Tengah Malam").
		SetStartAt(quietStartLocal.UTC()).
		SetEndAt(quietStartLocal.Add(time.Hour).UTC()).
		SetVisibility("public").
		SetStatus("scheduled").
		Save(ctx)
	s.Require().NoError(err)
	_, err = s.client.EventRSVP.Create().SetParokiID(parokiID).SetEventID(quietEv.ID).SetUserID(member.ID).SetStatus("going").Save(ctx)
	s.Require().NoError(err)

	// At 19:30 WIB May 18 -> before shifted 20:00 WIB -> not sent
	s.Require().NoError(s.eventFeature.RunReminderTick(ctx, time.Date(2030, 5, 18, 19, 30, 0, 0, jktLoc)))
	s.Len(s.waStub.calls, 0)

	// At 20:05 WIB May 18 -> sent once
	s.Require().NoError(s.eventFeature.RunReminderTick(ctx, time.Date(2030, 5, 18, 20, 5, 0, 0, jktLoc)))
	s.Len(s.waStub.calls, 1)

	// 5. Cancelling event triggers event_cancelled
	s.waStub.calls = nil
	cancelled := "cancelled"
	s.Request(fmt.Sprintf("/api/events/%s", orgEv.ID), http.MethodPatch, domain.UpdateEventRequest{
		Status: &cancelled,
	})
	s.OK()
	s.Len(s.waStub.calls, 1)
	s.Contains(s.waStub.calls[0].payload.Body, "dibatalkan")
}

func (s *EventFeatureSuite) TestSearchEventsSortedByStartAtAsc() {
	parokiID, _ := s.seedParokiAndOrg()

	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	base := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	// Create in order: middle, earliest, latest — so CreatedAt order != StartAt order.
	for _, tc := range []struct {
		title string
		start time.Time
	}{
		{"Event Tengah", base.Add(2 * time.Hour)},
		{"Event Awal", base.Add(1 * time.Hour)},
		{"Event Akhir", base.Add(3 * time.Hour)},
	} {
		s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
			Title:      tc.title,
			StartAt:    tc.start,
			EndAt:      tc.start.Add(time.Hour),
			Visibility: "public",
		})
		s.Created()
	}

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{Limit: 2})
	s.OK()
	page1 := testutil.DecodeAs[[]domain.EventResponse](s)
	s.Require().Len(page1.Data, 2)
	s.Equal("Event Awal", page1.Data[0].Title)
	s.Equal("Event Tengah", page1.Data[1].Title)
	s.Require().True(page1.Meta.HasMore)
	s.Require().NotEmpty(page1.Meta.NextCursor)

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Cursor: page1.Meta.NextCursor,
		Limit:  2,
	})
	s.OK()
	page2 := testutil.DecodeAs[[]domain.EventResponse](s)
	s.Require().Len(page2.Data, 1)
	s.Equal("Event Akhir", page2.Data[0].Title)
	s.False(page2.Meta.HasMore)
}

func (s *EventFeatureSuite) TestRecurringEventsCreationAndValidation() {
	ctx := context.Background()
	parokiID, orgID := s.seedParokiAndOrg()
	member, err := s.userFeature.EnsureUser(ctx, "orgmember-rec@paroki.org", "OMK Member", "", "email", "orgmember-rec@paroki.org")
	s.Require().NoError(err)
	_, err = s.client.User.UpdateOneID(member.ID).
		SetPhone("+6281000000099").
		SetTimezone("Asia/Makassar").
		Save(ctx)
	s.Require().NoError(err)
	_, err = s.client.OrgMember.Create().
		SetParokiID(parokiID).
		SetOrgID(orgID).
		SetUserID(member.ID).
		SetRole("member").
		SetStatus("active").
		Save(ctx)
	s.Require().NoError(err)

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	loc, err := time.LoadLocation("Asia/Makassar")
	s.Require().NoError(err)

	// 1. Weekly series with count=4 and relative rsvpDeadline (-2h) emits only 1 creation notification.
	s.waStub.calls = nil
	start1 := time.Date(2030, 6, 1, 9, 0, 0, 0, loc)
	end1 := time.Date(2030, 6, 1, 11, 0, 0, 0, loc)
	deadline1 := start1.Add(-2 * time.Hour)
	count4 := 4

	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:        &orgID,
		Title:        "Latihan Koor Mingguan",
		StartAt:      start1,
		EndAt:        end1,
		Visibility:   "public",
		RsvpDeadline: &deadline1,
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "weekly",
			Interval: 1,
			Count:    &count4,
		},
	})
	s.Created()
	first := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(first.SeriesID)
	s.Require().NotNil(first.SeriesIndex)
	s.Require().NotNil(first.SeriesCount)
	s.Equal(1, *first.SeriesIndex)
	s.Equal(4, *first.SeriesCount)
	s.Require().NotNil(first.RecurrenceFreq)
	s.Equal("weekly", *first.RecurrenceFreq)
	s.Require().NotNil(first.RecurrenceInterval)
	s.Equal(1, *first.RecurrenceInterval)

	// Only 1 notification for the entire series.
	s.Len(s.waStub.calls, 1)
	s.Contains(s.waStub.calls[0].payload.Body, "Kegiatan berulang")

	// Search by seriesId returns all 4 occurrences in chronological order.
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: first.SeriesID},
		Limit:  10,
	})
	s.OK()
	seriesRes := testutil.DecodeAs[[]domain.EventResponse](s)
	s.Require().Len(seriesRes.Data, 4)
	for i, occ := range seriesRes.Data {
		s.Equal(i+1, *occ.SeriesIndex)
		s.Equal(4, *occ.SeriesCount)
		expectedStart := start1.AddDate(0, 0, i*7).UTC()
		s.True(occ.StartAt.Equal(expectedStart), "occurrence %d start mismatch", i+1)
		s.Require().NotNil(occ.RsvpDeadline)
		s.True(occ.RsvpDeadline.Equal(expectedStart.Add(-2 * time.Hour)))
	}

	// 2. Monthly series with until spanning 3 occurrences.
	startMonthly := time.Date(2030, 7, 15, 18, 0, 0, 0, loc)
	untilMonthly := time.Date(2030, 9, 15, 18, 0, 0, 0, loc)
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:      &orgID,
		Title:      "Rapat Bulanan",
		StartAt:    startMonthly,
		EndAt:      startMonthly.Add(90 * time.Minute),
		Visibility: "public",
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "monthly",
			Interval: 1,
			Until:    &untilMonthly,
		},
	})
	s.Created()
	monthlyFirst := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(monthlyFirst.SeriesID)
	s.Equal(3, *monthlyFirst.SeriesCount)
	s.Require().NotNil(monthlyFirst.RecurrenceUntil)

	// 3. Validation errors (422) for invalid recurrence payloads.
	count1 := 1
	count53 := 53
	untilTooMany := start1.AddDate(0, 0, 60)
	invalidCases := []domain.EventRecurrenceInput{
		{Freq: "yearly", Count: &count4},
		{Freq: "weekly", Interval: 13, Count: &count4},
		{Freq: "weekly", Count: &count1},
		{Freq: "weekly", Count: &count53},
		{Freq: "weekly"},
		{Freq: "weekly", Count: &count4, Until: &untilMonthly},
		{Freq: "daily", Interval: 1, Until: &untilTooMany},
	}
	for _, rec := range invalidCases {
		rc := rec
		s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
			OrgID:      &orgID,
			Title:      "Invalid Series",
			StartAt:    start1,
			EndAt:      end1,
			Visibility: "public",
			Recurrence: &rc,
		})
		s.UnprocessableEntity()
	}
}

func (s *EventFeatureSuite) TestRecurringEventsScopeSingleAndFuture() {
	parokiID, orgID := s.seedParokiAndOrg()
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	loc, err := time.LoadLocation("Asia/Makassar")
	s.Require().NoError(err)

	start1 := time.Date(2030, 10, 1, 9, 0, 0, 0, loc)
	end1 := time.Date(2030, 10, 1, 10, 0, 0, 0, loc)
	count4 := 4

	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:      &orgID,
		Title:      "Doa Rosario",
		StartAt:    start1,
		EndAt:      end1,
		Visibility: "public",
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "daily",
			Interval: 1,
			Count:    &count4,
		},
	})
	s.Created()
	first := testutil.DecodeAs[domain.EventResponse](s).Data

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: first.SeriesID},
		Limit:  10,
	})
	s.OK()
	occ := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(occ, 4)

	// 1. Update #2 with applyTo=single: only #2 changes.
	singleTitle := "Doa Rosario Khusus"
	s.Request(fmt.Sprintf("/api/events/%s", occ[1].ID), http.MethodPatch, domain.UpdateEventRequest{
		Title:   &singleTitle,
		ApplyTo: "single",
	})
	s.OK()

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: first.SeriesID},
		Limit:  10,
	})
	s.OK()
	afterSingle := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Equal("Doa Rosario", afterSingle[0].Title)
	s.Equal("Doa Rosario Khusus", afterSingle[1].Title)
	s.Equal("Doa Rosario", afterSingle[2].Title)

	// 2. Update #2 with ?applyTo=future: shift time-of-day by +30m and duration to 90m; #1 unchanged, #2..#4 keep their own dates.
	futureTitle := "Doa Rosario Sore"
	shiftedStart2 := time.Date(2030, 10, 2, 9, 30, 0, 0, loc)
	shiftedEnd2 := time.Date(2030, 10, 2, 11, 0, 0, 0, loc)
	s.Request(fmt.Sprintf("/api/events/%s?applyTo=future", occ[1].ID), http.MethodPatch, domain.UpdateEventRequest{
		Title:   &futureTitle,
		StartAt: &shiftedStart2,
		EndAt:   &shiftedEnd2,
	})
	s.OK()

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: first.SeriesID},
		Limit:  10,
	})
	s.OK()
	afterFuture := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(afterFuture, 4)
	s.Equal("Doa Rosario", afterFuture[0].Title)
	s.True(afterFuture[0].StartAt.Equal(start1.UTC()))
	for i := 1; i < 4; i++ {
		s.Equal("Doa Rosario Sore", afterFuture[i].Title)
		expectedStart := time.Date(2030, 10, 1+i, 9, 30, 0, 0, loc).UTC()
		expectedEnd := time.Date(2030, 10, 1+i, 11, 0, 0, 0, loc).UTC()
		s.True(afterFuture[i].StartAt.Equal(expectedStart), "occ %d start mismatch", i+1)
		s.True(afterFuture[i].EndAt.Equal(expectedEnd), "occ %d end mismatch", i+1)
	}

	// 3. Delete #4 with applyTo=single, then #2 with applyTo=future -> only #1 remains.
	s.Request(fmt.Sprintf("/api/events/%s?applyTo=single", occ[3].ID), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: first.SeriesID},
		Limit:  10,
	})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.EventResponse](s).Data, 3)

	s.Request(fmt.Sprintf("/api/events/%s?applyTo=future", occ[1].ID), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: first.SeriesID},
		Limit:  10,
	})
	s.OK()
	remaining := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(remaining, 1)
	s.Equal(occ[0].ID, remaining[0].ID)
}

func (s *EventFeatureSuite) TestEventMediaUploadRBACAndValidation() {
	parokiID, _ := s.seedParokiAndOrg()

	// Regular member cannot upload event media -> 403 EVENT_FORBIDDEN.
	s.loginViaOTP("orgmember@paroki.org")
	s.SetHeader("X-Paroki-ID", parokiID.String())
	pdfBytes := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
	s.RequestMultipart("/api/events/media/upload", http.MethodPost, "file", "rundown.pdf", pdfBytes)
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Org admin can upload when S3 is configured.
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
	s.eventFeature.SetS3Client(s3Client)
	defer s.eventFeature.SetS3Client(nil)

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-ID", parokiID.String())
	s.RequestMultipart("/api/events/media/upload", http.MethodPost, "file", "Rundown Rapat 2026!.pdf", pdfBytes)
	s.Created()
	upRes := testutil.DecodeAs[domain.UploadEventMediaResponse](s).Data
	s.Equal("pdf", upRes.Type)
	s.Equal("application/pdf", upRes.MimeType)
	s.True(strings.HasPrefix(upRes.S3Key, fmt.Sprintf("events/%s/", parokiID.String())))
	s.Contains(upRes.S3Key, "rundown-rapat-2026.pdf")
	s.Contains(upRes.ViewURL, "X-Amz-Signature=")
	s.Contains(upRes.DownloadURL, "response-content-disposition=attachment")
	s.Equal(1, putCount)
	s.Equal("/domus-media/"+upRes.S3Key, lastPutPath)

	// Disallowed MIME (HTML) -> 422 VALIDATION_ERROR.
	s.RequestMultipart("/api/events/media/upload", http.MethodPost, "file", "evil.html", []byte("<html><script>alert(1)</script></html>"))
	s.UnprocessableEntity()
	errRes := s.GetErrorResponse()
	s.Equal("VALIDATION_ERROR", errRes.Error.Code)
	s.Require().NotEmpty(errRes.Error.Details)
	s.Equal("INVALID_MIME", errRes.Error.Details[0].Code)

	// File exceeding 20 MiB -> 422 FILE_TOO_LARGE.
	tooBig := make([]byte, domain.MaxEventMediaBytes+1)
	copy(tooBig, "%PDF-1.4\n")
	s.RequestMultipart("/api/events/media/upload", http.MethodPost, "file", "huge.pdf", tooBig)
	s.UnprocessableEntity()
	errRes = s.GetErrorResponse()
	s.Equal("VALIDATION_ERROR", errRes.Error.Code)
	s.Require().NotEmpty(errRes.Error.Details)
	s.Equal("FILE_TOO_LARGE", errRes.Error.Details[0].Code)
}

func (s *EventFeatureSuite) TestEventCoverNoteLocationURLAttachmentsAndClearing() {
	parokiID, orgID := s.seedParokiAndOrg()

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-ID", parokiID.String())

	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	end := start.Add(2 * time.Hour)

	// Reject non-http/https URL on locationUrl and coverUrl.
	badLocURL := "javascript:alert(1)"
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:       &orgID,
		Title:       "Bad URL Event",
		LocationURL: &badLocURL,
		StartAt:     start,
		EndAt:       end,
	})
	s.UnprocessableEntity()
	s.Equal("INVALID_URL", s.GetErrorResponse().Error.Details[0].Code)

	badCoverURL := "ftp://example.com/cover.png"
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:    &orgID,
		Title:    "Bad Cover Event",
		CoverURL: &badCoverURL,
		StartAt:  start,
		EndAt:    end,
	})
	s.UnprocessableEntity()
	s.Equal("INVALID_URL", s.GetErrorResponse().Error.Details[0].Code)

	// Reject > 10 attachments.
	tooMany := make([]domain.EventAttachment, domain.MaxEventAttachments+1)
	for i := range tooMany {
		tooMany[i] = domain.EventAttachment{
			Type:    "pdf",
			Title:   fmt.Sprintf("Doc %d", i+1),
			ViewURL: "https://example.com/doc.pdf",
		}
	}
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:       &orgID,
		Title:       "Too Many Attachments",
		Attachments: tooMany,
		StartAt:     start,
		EndAt:       end,
	})
	s.UnprocessableEntity()
	s.Equal("TOO_MANY_ATTACHMENTS", s.GetErrorResponse().Error.Details[0].Code)

	// Create event with cover, note, locationUrl, and attachment.
	note := "Notulensi rapat: bahas anggaran Paskah."
	locURL := "https://maps.google.com/?q=Gereja+Katedral"
	coverURL := "https://cdn.example.com/cover.jpg"
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:       &orgID,
		Title:       "Rapat DPP",
		Note:        &note,
		LocationURL: &locURL,
		CoverURL:    &coverURL,
		Attachments: []domain.EventAttachment{
			{
				Type:        "pdf",
				Title:       "Proposal Anggaran",
				ViewURL:     "https://cdn.example.com/proposal.pdf",
				DownloadURL: "https://cdn.example.com/proposal.pdf?dl=1",
				MimeType:    "application/pdf",
				SizeBytes:   1234,
			},
		},
		StartAt:    start,
		EndAt:      end,
		Visibility: "public",
	})
	s.Created()
	created := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(created.Note)
	s.Equal(note, *created.Note)
	s.Require().NotNil(created.LocationURL)
	s.Equal(locURL, *created.LocationURL)
	s.Require().NotNil(created.CoverURL)
	s.Equal(coverURL, *created.CoverURL)
	s.Require().Len(created.Attachments, 1)
	s.Equal("Proposal Anggaran", created.Attachments[0].Title)

	// Search by q matching note.
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Q: "anggaran Paskah",
	})
	s.OK()
	found := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(found, 1)
	s.Equal(created.ID, found[0].ID)

	// Clear cover, note, locationUrl, and attachments via PATCH.
	clearTrue := true
	emptyAtts := []domain.EventAttachment{}
	s.Request(fmt.Sprintf("/api/events/%s", created.ID), http.MethodPatch, domain.UpdateEventRequest{
		ClearCover:       &clearTrue,
		ClearNote:        &clearTrue,
		ClearLocationUrl: &clearTrue,
		Attachments:      &emptyAtts,
	})
	s.OK()
	cleared := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Nil(cleared.CoverURL)
	s.Nil(cleared.Note)
	s.Nil(cleared.LocationURL)
	s.Empty(cleared.Attachments)

	// Recurring applyTo=future copies locationUrl/coverUrl but keeps per-occurrence note when note is omitted.
	count2 := 2
	note1 := "Catatan Pertemuan 1"
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Latihan Koor",
		Note:    &note1,
		StartAt: start,
		EndAt:   end,
		Recurrence: &domain.EventRecurrenceInput{
			Freq:  "weekly",
			Count: &count2,
		},
	})
	s.Created()
	seriesFirst := testutil.DecodeAs[domain.EventResponse](s).Data

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: seriesFirst.SeriesID},
		Limit:  10,
	})
	s.OK()
	occ := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(occ, 2)

	note2 := "Catatan Pertemuan 2"
	s.Request(fmt.Sprintf("/api/events/%s", occ[1].ID), http.MethodPatch, domain.UpdateEventRequest{
		Note:    &note2,
		ApplyTo: "single",
	})
	s.OK()

	newLocURL := "https://meet.example.com/koor"
	s.Request(fmt.Sprintf("/api/events/%s?applyTo=future", occ[0].ID), http.MethodPatch, domain.UpdateEventRequest{
		LocationURL: &newLocURL,
	})
	s.OK()

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: seriesFirst.SeriesID},
		Limit:  10,
	})
	s.OK()
	afterFuture := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(afterFuture, 2)
	s.Require().NotNil(afterFuture[0].LocationURL)
	s.Equal(newLocURL, *afterFuture[0].LocationURL)
	s.Require().NotNil(afterFuture[1].LocationURL)
	s.Equal(newLocURL, *afterFuture[1].LocationURL)
	s.Require().NotNil(afterFuture[1].Note)
	s.Equal(note2, *afterFuture[1].Note)
}

func (s *EventFeatureSuite) TestEventICSExportAndVisibility() {
	parokiID, orgID := s.seedParokiAndOrg()

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-ID", parokiID.String())

	start := time.Date(2031, 5, 10, 10, 0, 0, 0, time.UTC)
	end := time.Date(2031, 5, 10, 12, 0, 0, 0, time.UTC)
	desc := "Rapat koordinasi; bawa laporan, ya."
	loc := "Aula Paroki, Lt. 2"
	locURL := "https://maps.example.com/aula"

	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:       &orgID,
		Title:       "Rapat Koordinasi",
		Description: &desc,
		Location:    &loc,
		LocationURL: &locURL,
		StartAt:     start,
		EndAt:       end,
		Visibility:  "private",
	})
	s.Created()
	privEvent := testutil.DecodeAs[domain.EventResponse](s).Data

	// Member/admin can export .ics.
	s.Request(fmt.Sprintf("/api/events/%s/ics", privEvent.ID), http.MethodGet, nil)
	s.OK()
	s.Contains(s.HttpResponse.Header.Get("Content-Type"), "text/calendar")
	s.Contains(s.HttpResponse.Header.Get("Content-Disposition"), fmt.Sprintf(`filename="event-%s.ics"`, privEvent.ID.String()))
	icsBody, err := io.ReadAll(s.HttpResponse.Body)
	s.Require().NoError(err)
	icsText := string(icsBody)
	s.Contains(icsText, "BEGIN:VCALENDAR\r\n")
	s.Contains(icsText, "BEGIN:VEVENT\r\n")
	s.Contains(icsText, fmt.Sprintf("UID:%s@domus\r\n", privEvent.ID.String()))
	s.Contains(icsText, "DTSTART:20310510T100000Z\r\n")
	s.Contains(icsText, "DTEND:20310510T120000Z\r\n")
	s.Contains(icsText, "SUMMARY:Rapat Koordinasi\r\n")
	s.Contains(icsText, "LOCATION:Aula Paroki\\, Lt. 2\r\n")
	s.Contains(icsText, "URL:https://maps.example.com/aula\r\n")
	s.Contains(icsText, "Tautan Lokasi: https://maps.example.com/aula")
	s.Contains(icsText, "END:VEVENT\r\nEND:VCALENDAR\r\n")

	// Non-member gets 403 EVENT_FORBIDDEN on private org event .ics.
	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-ID", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/ics", privEvent.ID), http.MethodGet, nil)
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)
}

func (s *EventFeatureSuite) TestSearchEventsEndFromFilter() {
	parokiID, _ := s.seedParokiAndOrg()

	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-ID", parokiID.String())

	now := time.Date(2032, 6, 15, 10, 0, 0, 0, time.UTC)

	createEv := func(title string, start, end time.Time) uuid.UUID {
		s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
			Title:   title,
			StartAt: start,
			EndAt:   end,
		})
		s.Created()
		return testutil.DecodeAs[domain.EventResponse](s).Data.ID
	}

	endedID := createEv("Ended Event", now.Add(-2*time.Hour), now.Add(-1*time.Minute))
	ongoingID := createEv("Ongoing Event", now.Add(-30*time.Minute), now.Add(30*time.Minute))
	futureID := createEv("Future Event", now.Add(2*time.Hour), now.Add(3*time.Hour))

	// endFrom=now includes ongoing + future, excludes ended.
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{EndFrom: &now, Status: "scheduled"},
	})
	s.OK()
	got := testutil.DecodeAs[[]domain.EventResponse](s).Data
	gotIDs := make([]uuid.UUID, 0, len(got))
	for _, ev := range got {
		gotIDs = append(gotIDs, ev.ID)
	}
	s.NotContains(gotIDs, endedID)
	s.Contains(gotIDs, ongoingID)
	s.Contains(gotIDs, futureID)

	// Existing from=now (start_at >= now) still excludes ongoing.
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{From: &now, Status: "scheduled"},
	})
	s.OK()
	fromGot := testutil.DecodeAs[[]domain.EventResponse](s).Data
	fromIDs := make([]uuid.UUID, 0, len(fromGot))
	for _, ev := range fromGot {
		fromIDs = append(fromIDs, ev.ID)
	}
	s.NotContains(fromIDs, endedID)
	s.NotContains(fromIDs, ongoingID)
	s.Contains(fromIDs, futureID)
}

func (s *EventFeatureSuite) TestOrgWhatsAppGroupReminders_NotifierNilEmptyRecipientsAndCleanup() {
	ctx := context.Background()
	parokiID, orgID := s.seedParokiAndOrg()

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

	const groupJID = "120363000000000001@g.us"
	_, err = s.client.Organization.UpdateOneID(orgID).
		SetWhatsappGroupJid(groupJID).
		SetWhatsappLinkedAt(time.Now().UTC()).
		Save(ctx)
	s.Require().NoError(err)

	makassarLoc, err := time.LoadLocation("Asia/Makassar")
	s.Require().NoError(err)

	// 1. s.notifier == nil + WithPublicURL -> org WhatsApp reminder fires with RSVP URL.
	ev1Start := time.Date(2030, 7, 10, 14, 0, 0, 0, makassarLoc)
	ev1, err := s.client.Event.Create().
		SetParokiID(parokiID).
		SetOrgID(orgID).
		SetCreatedBy(uuid.New()).
		SetTitle("Rapat Dewan OMK").
		SetLocation("Aula Paroki").
		SetStartAt(ev1Start.UTC()).
		SetEndAt(ev1Start.Add(2 * time.Hour).UTC()).
		SetVisibility("public").
		SetStatus("scheduled").
		Save(ctx)
	s.Require().NoError(err)

	nilNotifierFeature := event.New(
		s.client,
		s.enforcer,
		nil,
		s.orgFeature,
		event.Config{DefaultVisibility: "public", RSVPGracePeriod: 30 * time.Minute},
		event.WithRef(s.refFeature),
		event.WithTenant(s.tenantFeature),
		event.WithPublicURL("https://domus.example/"),
	)
	nilNotifierFeature.SetOrgSendDelay(0)

	// Tick at 10:05 WITA -> inside advance window (>= 10:00, < 13:00) and within 15h lookahead.
	tick1 := time.Date(2030, 7, 10, 10, 5, 0, 0, makassarLoc)
	s.Require().NoError(nilNotifierFeature.RunReminderTick(ctx, tick1))

	mu.Lock()
	s.Require().Len(sent, 1)
	s.Equal(groupJID, sent[0].Phone)
	s.Contains(sent[0].Message, "📅 *Pengingat Kegiatan: Rapat Dewan OMK*")
	s.Contains(sent[0].Message, "Waktu: ")
	s.Contains(sent[0].Message, "Lokasi: Aula Paroki")
	s.Contains(sent[0].Message, "RSVP: https://domus.example/event/"+ev1.ID.String())
	sent = nil
	mu.Unlock()

	logCount, err := s.client.OrgNotificationLog.Query().
		Where(
			orgnotificationlog.OrgIDEQ(orgID),
			orgnotificationlog.KindEQ("event_whatsapp_group_reminder"),
			orgnotificationlog.RefIDEQ(ev1.ID),
			orgnotificationlog.WindowEQ("advance"),
		).Count(ctx)
	s.Require().NoError(err)
	s.Equal(1, logCount)

	// 2. s.notifier != nil with len(recipients) == 0 and empty publicURL -> fires without RSVP URL line.
	ev2Start := time.Date(2030, 7, 10, 15, 0, 0, 0, makassarLoc)
	ev2, err := s.client.Event.Create().
		SetParokiID(parokiID).
		SetOrgID(orgID).
		SetCreatedBy(uuid.New()).
		SetTitle("Latihan Koor").
		SetStartAt(ev2Start.UTC()).
		SetEndAt(ev2Start.Add(time.Hour).UTC()).
		SetVisibility("public").
		SetStatus("scheduled").
		Save(ctx)
	s.Require().NoError(err)

	s.eventFeature.SetOrgSendDelay(0)
	// Tick at 14:15 WITA -> h-1h for ev2; ev1 already started so skipped.
	tick2 := time.Date(2030, 7, 10, 14, 15, 0, 0, makassarLoc)
	s.Require().NoError(s.eventFeature.RunReminderTick(ctx, tick2))

	mu.Lock()
	s.Require().Len(sent, 1)
	s.Equal(groupJID, sent[0].Phone)
	s.Contains(sent[0].Message, "📅 *Pengingat Kegiatan: Latihan Koor*")
	s.NotContains(sent[0].Message, "Lokasi:")
	s.NotContains(sent[0].Message, "RSVP:")
	mu.Unlock()

	_ = ev2

	// 3. Hourly cleanup throttling (at most once per hour for 7-day expired org_notification_logs).
	cleanupTick := time.Date(2030, 8, 1, 10, 0, 0, 0, time.UTC)
	expiredID := uuid.New()
	_, err = s.client.OrgNotificationLog.Create().
		SetOrgID(orgID).
		SetParokiID(parokiID).
		SetKind("event_whatsapp_group_reminder").
		SetRefID(expiredID).
		SetEventStartAt(cleanupTick.Add(-8 * 24 * time.Hour)).
		SetWindow("advance").
		SetSentAt(cleanupTick.Add(-8 * 24 * time.Hour)).
		Save(ctx)
	s.Require().NoError(err)

	cleanupFeature := event.New(
		s.client,
		s.enforcer,
		nil,
		s.orgFeature,
		event.Config{DefaultVisibility: "public", RSVPGracePeriod: 30 * time.Minute},
		event.WithRef(s.refFeature),
		event.WithTenant(s.tenantFeature),
	)
	cleanupFeature.SetOrgSendDelay(0)

	// First tick runs cleanup -> deletes expiredID.
	s.Require().NoError(cleanupFeature.RunReminderTick(ctx, cleanupTick))
	exists, err := s.client.OrgNotificationLog.Query().Where(orgnotificationlog.RefIDEQ(expiredID)).Exist(ctx)
	s.Require().NoError(err)
	s.False(exists)

	// Insert another expired row; tick at +30m MUST NOT clean up (throttled).
	expired2ID := uuid.New()
	_, err = s.client.OrgNotificationLog.Create().
		SetOrgID(orgID).
		SetParokiID(parokiID).
		SetKind("event_whatsapp_group_reminder").
		SetRefID(expired2ID).
		SetEventStartAt(cleanupTick.Add(-8 * 24 * time.Hour)).
		SetWindow("advance").
		SetSentAt(cleanupTick.Add(-8 * 24 * time.Hour)).
		Save(ctx)
	s.Require().NoError(err)

	s.Require().NoError(cleanupFeature.RunReminderTick(ctx, cleanupTick.Add(30*time.Minute)))
	exists, err = s.client.OrgNotificationLog.Query().Where(orgnotificationlog.RefIDEQ(expired2ID)).Exist(ctx)
	s.Require().NoError(err)
	s.True(exists)

	// Tick at +61m -> >= 1h elapsed -> cleans up expired2ID.
	s.Require().NoError(cleanupFeature.RunReminderTick(ctx, cleanupTick.Add(61*time.Minute)))
	exists, err = s.client.OrgNotificationLog.Query().Where(orgnotificationlog.RefIDEQ(expired2ID)).Exist(ctx)
	s.Require().NoError(err)
	s.False(exists)
}

func (s *EventFeatureSuite) TestSetlistLinkage() {
	parokiID, orgID := s.seedParokiAndOrg()
	setlistID := uuid.New()
	setlistMissing := false
	s.eventFeature.SetSetlistReader(func(_ context.Context, pID, sID uuid.UUID) (string, error) {
		if !setlistMissing && pID == parokiID && sID == setlistID {
			return "Setlist Paskah", nil
		}
		return "", domain.ErrEventNotFound
	})

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	start := time.Date(2031, 4, 1, 9, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)

	// 1. Unknown setlistId returns 422 VALIDATION_ERROR.
	unknownID := uuid.New()
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:      &orgID,
		Title:      "Latihan Paskah",
		StartAt:    start,
		EndAt:      end,
		Visibility: "public",
		SetlistID:  &unknownID,
	})
	s.UnprocessableEntity()

	// 2. Valid setlistId on recurring series populates setlistId & setlistTitle.
	count2 := 2
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:      &orgID,
		Title:      "Latihan Paskah",
		StartAt:    start,
		EndAt:      end,
		Visibility: "public",
		SetlistID:  &setlistID,
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "weekly",
			Interval: 1,
			Count:    &count2,
		},
	})
	s.Created()
	created := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(created.SetlistID)
	s.Equal(setlistID, *created.SetlistID)
	s.Require().NotNil(created.SetlistTitle)
	s.Equal("Setlist Paskah", *created.SetlistTitle)

	// IsSetlistInUse returns true while linked to upcoming scheduled event.
	inUse, err := s.eventFeature.IsSetlistInUse(context.Background(), parokiID, setlistID)
	s.Require().NoError(err)
	s.True(inUse)

	// GetEvent & SearchEvents resolve setlistTitle.
	s.Request("/api/events/"+created.ID.String(), http.MethodGet, nil)
	s.OK()
	fetched := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(fetched.SetlistTitle)
	s.Equal("Setlist Paskah", *fetched.SetlistTitle)

	// TOCTOU fallback: if setlistReader returns not found, GetEvent still succeeds with nil SetlistTitle.
	setlistMissing = true
	s.Request("/api/events/"+created.ID.String(), http.MethodGet, nil)
	s.OK()
	toctouFetched := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(toctouFetched.SetlistID)
	s.Nil(toctouFetched.SetlistTitle)
	setlistMissing = false

	// ClearSetlistID with applyTo: "future" clears across all future occurrences.
	clearSL := true
	s.Request("/api/events/"+created.ID.String(), http.MethodPatch, domain.UpdateEventRequest{
		ClearSetlistID: &clearSL,
		ApplyTo:        "future",
	})
	s.OK()
	updated := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Nil(updated.SetlistID)
	s.Nil(updated.SetlistTitle)

	inUseAfterClear, err := s.eventFeature.IsSetlistInUse(context.Background(), parokiID, setlistID)
	s.Require().NoError(err)
	s.False(inUseAfterClear)

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: created.SeriesID},
		Limit:  10,
	})
	s.OK()
	seriesRows := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(seriesRows, 2)
	for _, row := range seriesRows {
		s.Nil(row.SetlistID)
		s.Nil(row.SetlistTitle)
	}

	// 3. MusicLeaderChecker allows setlist-only PATCH on parish-wide Mass, rejects other fields.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	misa := "misa"
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:      "Misa Minggu",
		Jenis:      &misa,
		StartAt:    start,
		EndAt:      end,
		Visibility: "public",
	})
	s.Created()
	misaID := testutil.DecodeAs[domain.EventResponse](s).Data.ID

	s.eventFeature.SetMusicLeaderChecker(func(_ context.Context, p authx.Principal) (bool, error) {
		return p.ParokiID == parokiID, nil
	})
	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Non-setlist field mutation is still forbidden.
	s.Request("/api/events/"+misaID.String(), http.MethodPatch, domain.UpdateEventRequest{
		Title:     new("Hijacked Title"),
		SetlistID: &setlistID,
	})
	s.Forbidden()

	// Setlist-only mutation succeeds for MusicLeaderChecker.
	s.Request("/api/events/"+misaID.String(), http.MethodPatch, domain.UpdateEventRequest{
		SetlistID: &setlistID,
	})
	s.OK()
	misaUpdated := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(misaUpdated.SetlistID)
	s.Equal(setlistID, *misaUpdated.SetlistID)
}

func (s *EventFeatureSuite) TestPlaceIntegration() {
	parokiID, orgID := s.seedParokiAndOrg()

	// Create a second org (orgB); outsider@paroki.org is already seeded by seedParokiAndOrg.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/orgs", http.MethodPost, orgdomain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              2,
		Slug:              "omk-b",
		Name:              "OMK St. Lukas",
		InitialAdminEmail: "orgbadmin@paroki.org",
		InitialAdminName:  "OMK B Admin",
	})
	s.Created()
	orgBID := testutil.DecodeAs[orgdomain.OrganizationResponse](s).Data.ID

	// Paroki admin creates a parish-wide public place (coords only, no mapUrl -> auto Google Maps URL).
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	lat1, lng1 := -8.650000, 115.216667
	s.Request("/api/places", http.MethodPost, placedomain.CreatePlaceRequest{
		Visibility: "public",
		Name:       "Gereja Katedral",
		Latitude:   &lat1,
		Longitude:  &lng1,
	})
	s.Created()
	parishPlace := testutil.DecodeAs[placedomain.PlaceResponse](s).Data

	// Org admin creates Org X public place (with explicit mapUrl) and Org X private place.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	mapURLX := "https://maps.example.com/aula-x"
	lat2, lng2 := -8.660000, 115.220000
	s.Request("/api/places", http.MethodPost, placedomain.CreatePlaceRequest{
		OrgID:      &orgID,
		Visibility: "public",
		Name:       "Aula OMK",
		Latitude:   &lat2,
		Longitude:  &lng2,
		MapURL:     &mapURLX,
	})
	s.Created()
	orgPublicPlace := testutil.DecodeAs[placedomain.PlaceResponse](s).Data

	lat3, lng3 := -8.670000, 115.230000
	s.Request("/api/places", http.MethodPost, placedomain.CreatePlaceRequest{
		OrgID:      &orgID,
		Visibility: "private",
		Name:       "Sekretariat OMK",
		Latitude:   &lat3,
		Longitude:  &lng3,
	})
	s.Created()
	orgPrivatePlace := testutil.DecodeAs[placedomain.PlaceResponse](s).Data

	// Org B admin creates Org B public place.
	s.loginViaOTP("orgbadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places", http.MethodPost, placedomain.CreatePlaceRequest{
		OrgID:      &orgBID,
		Visibility: "public",
		Name:       "Ruang Lukas",
	})
	s.Created()
	orgBPlace := testutil.DecodeAs[placedomain.PlaceResponse](s).Data

	start := time.Date(2031, 5, 1, 9, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)

	// 1. Parish-wide event cannot attach org-owned place (422).
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:      "Misa Paroki Bad Place",
		StartAt:    start,
		EndAt:      end,
		Visibility: "public",
		PlaceID:    &orgPublicPlace.ID,
	})
	s.UnprocessableEntity()

	// Parish-wide event attaches parish-wide place -> auto-fills location & Google Maps URL.
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:      "Misa Paroki",
		StartAt:    start,
		EndAt:      end,
		Visibility: "public",
		PlaceID:    &parishPlace.ID,
	})
	s.Created()
	parishEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(parishEv.PlaceID)
	s.Equal(parishPlace.ID, *parishEv.PlaceID)
	s.Require().NotNil(parishEv.Location)
	s.Equal("Gereja Katedral", *parishEv.Location)
	s.Require().NotNil(parishEv.LocationURL)
	s.Equal("https://www.google.com/maps/search/?api=1&query=-8.650000,115.216667", *parishEv.LocationURL)

	// 2. Org event attachment scope matrix & snapshot overrides.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Org X event cannot attach Org B place (422).
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:      &orgID,
		Title:      "Cross Org Event",
		StartAt:    start,
		EndAt:      end,
		Visibility: "public",
		PlaceID:    &orgBPlace.ID,
	})
	s.UnprocessableEntity()

	// Public org X event cannot attach private place (422).
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:      &orgID,
		Title:      "Public Event Private Place",
		StartAt:    start,
		EndAt:      end,
		Visibility: "public",
		PlaceID:    &orgPrivatePlace.ID,
	})
	s.UnprocessableEntity()

	// Explicit location/locationUrl override snapshot while keeping placeId.
	customLoc := "Aula Lantai 2"
	customURL := "https://custom.example.com/map"
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:       &orgID,
		Title:       "Rapat OMK Override",
		Location:    &customLoc,
		LocationURL: &customURL,
		StartAt:     start,
		EndAt:       end,
		Visibility:  "public",
		PlaceID:     &orgPublicPlace.ID,
	})
	s.Created()
	overrideEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(overrideEv.PlaceID)
	s.Equal(orgPublicPlace.ID, *overrideEv.PlaceID)
	s.Equal("Aula Lantai 2", *overrideEv.Location)
	s.Equal("https://custom.example.com/map", *overrideEv.LocationURL)

	// Switching place public -> private while referenced by public event is blocked (409).
	privVis := "private"
	s.Request("/api/places/"+orgPublicPlace.ID.String(), http.MethodPatch, placedomain.UpdatePlaceRequest{
		Visibility: &privVis,
	})
	s.Conflict()

	// Private org X event CAN attach private place.
	count2 := 2
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:      &orgID,
		Title:      "Rapat Internal OMK",
		StartAt:    start,
		EndAt:      end,
		Visibility: "private",
		PlaceID:    &orgPrivatePlace.ID,
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "weekly",
			Interval: 1,
			Count:    &count2,
		},
	})
	s.Created()
	privSeries := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Equal("Sekretariat OMK", *privSeries.Location)

	// SearchEvents returns placeId only (place == nil).
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: privSeries.SeriesID},
		Limit:  10,
	})
	s.OK()
	searched := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(searched, 2)
	for _, row := range searched {
		s.Require().NotNil(row.PlaceID)
		s.Nil(row.Place)
	}

	// PATCH validation: placeId != nil && clearPlaceId == true -> 422.
	clearTrue := true
	s.Request("/api/events/"+privSeries.ID.String(), http.MethodPatch, domain.UpdateEventRequest{
		PlaceID:      &orgPublicPlace.ID,
		ClearPlaceID: &clearTrue,
	})
	s.UnprocessableEntity()

	// PATCH validation: private -> public with private place -> 422 (also with applyTo: future).
	pubVis := "public"
	s.Request("/api/events/"+privSeries.ID.String(), http.MethodPatch, domain.UpdateEventRequest{
		Visibility: &pubVis,
		ApplyTo:    "future",
	})
	s.UnprocessableEntity()

	// PATCH switching placeId with applyTo: future overwrites location/locationUrl from new place.
	s.Request("/api/events/"+privSeries.ID.String(), http.MethodPatch, domain.UpdateEventRequest{
		PlaceID:    &orgPublicPlace.ID,
		Visibility: &pubVis,
		ApplyTo:    "future",
	})
	s.OK()
	switched := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Equal(orgPublicPlace.ID, *switched.PlaceID)
	s.Equal("Aula OMK", *switched.Location)
	s.Equal(mapURLX, *switched.LocationURL)

	// PATCH clearPlaceId: true clears placeId and retains location/locationUrl.
	s.Request("/api/events/"+searched[1].ID.String(), http.MethodPatch, domain.UpdateEventRequest{
		ClearPlaceID: &clearTrue,
	})
	s.OK()
	cleared := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Nil(cleared.PlaceID)
	s.Nil(cleared.Place)
	s.Require().NotNil(cleared.Location)
	s.Equal("Aula OMK", *cleared.Location)

	// Soft-delete parishPlace -> GET /api/events/:id still returns place with deleted: true, and ICS has GEO:.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places/"+parishPlace.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	s.Request("/api/events/"+parishEv.ID.String(), http.MethodGet, nil)
	s.OK()
	parishEvAfter := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(parishEvAfter.Place)
	s.True(parishEvAfter.Place.Deleted)
	s.Equal("Gereja Katedral", parishEvAfter.Place.Name)

	s.Request("/api/events/"+parishEv.ID.String()+"/ics", http.MethodGet, nil)
	s.OK()
	icsBody1, err := io.ReadAll(s.HttpResponse.Body)
	s.Require().NoError(err)
	s.Contains(string(icsBody1), "GEO:-8.650000;115.216667")

	// Defense-in-depth redaction: if a public event points to a private place (simulated via direct DB update),
	// non-member caller gets Place == nil and no GEO: in ICS.
	err = s.client.Event.UpdateOneID(overrideEv.ID).SetPlaceID(orgPrivatePlace.ID).Exec(context.Background())
	s.Require().NoError(err)

	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events/"+overrideEv.ID.String(), http.MethodGet, nil)
	s.OK()
	redactedEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(redactedEv.PlaceID)
	s.Nil(redactedEv.Place)

	s.Request("/api/events/"+overrideEv.ID.String()+"/ics", http.MethodGet, nil)
	s.OK()
	icsBody2, err := io.ReadAll(s.HttpResponse.Body)
	s.Require().NoError(err)
	s.NotContains(string(icsBody2), "GEO:")
}

func (s *EventFeatureSuite) assertValidationFieldError(expectedField, expectedCode string) {
	s.UnprocessableEntity()
	errResp := s.GetErrorResponse()
	s.Equal("VALIDATION_ERROR", errResp.Error.Code)
	s.Require().NotEmpty(errResp.Error.Details)
	s.Equal(expectedField, errResp.Error.Details[0].Field)
	s.Equal(expectedCode, errResp.Error.Details[0].Code)
}

func (s *EventFeatureSuite) TestRecurrencePatternsAndDST() {
	parokiID, orgID := s.seedParokiAndOrg()
	wita, err := time.LoadLocation("Asia/Makassar")
	s.Require().NoError(err)

	// Configure parish timezone to Asia/Makassar (WITA).
	_, err = s.client.Tenant.Update().Where(enttenant.ParokiIDEQ(parokiID)).SetTimezone("Asia/Makassar").Save(context.Background())
	s.Require().NoError(err)
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// 1. Monthly nth-weekday: 1st FR (Misa Jumat Pertama), interval=1, count=4.
	// Start on Wednesday 2026-05-06 -> snaps forward to 2026-06-05 (1st Friday of June), then Jul 3, Aug 7, Sep 4.
	c4 := 4
	wom1 := 1
	misaJenis := "misa"
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:   "Misa Jumat Pertama",
		Jenis:   &misaJenis,
		StartAt: time.Date(2026, 5, 6, 18, 0, 0, 0, wita),
		EndAt:   time.Date(2026, 5, 6, 19, 30, 0, 0, wita),
		Recurrence: &domain.EventRecurrenceInput{
			Freq:        "monthly",
			Interval:    1,
			WeekOfMonth: &wom1,
			ByWeekday:   []string{"fr"},
			Count:       &c4,
		},
	})
	s.Created()
	misa1 := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().Equal([]string{"FR"}, misa1.RecurrenceByWeekday)
	s.Require().NotNil(misa1.RecurrenceWeekOfMonth)
	s.Equal(1, *misa1.RecurrenceWeekOfMonth)
	s.Require().NotNil(misa1.SeriesID)

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: misa1.SeriesID},
		Limit:  10,
	})
	s.OK()
	misaRows := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(misaRows, 4)
	expectedFridays := []string{"2026-06-05", "2026-07-03", "2026-08-07", "2026-09-04"}
	for i, row := range misaRows {
		s.Equal(expectedFridays[i], row.StartAt.In(wita).Format("2006-01-02"))
		s.Equal("18:00", row.StartAt.In(wita).Format("15:04"))
		s.Equal(i+1, *row.SeriesIndex)
		s.Equal(4, *row.SeriesCount)
	}

	// 2. Monthly nth-weekday: -1 SU (Last Sunday), count=3.
	c3 := 3
	womLast := -1
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:   "Doa Minggu Terakhir",
		StartAt: time.Date(2026, 5, 1, 9, 0, 0, 0, wita),
		EndAt:   time.Date(2026, 5, 1, 10, 0, 0, 0, wita),
		Recurrence: &domain.EventRecurrenceInput{
			Freq:        "monthly",
			Interval:    1,
			WeekOfMonth: &womLast,
			ByWeekday:   []string{"SU"},
			Count:       &c3,
		},
	})
	s.Created()
	lastSun := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: lastSun.SeriesID},
		Limit:  10,
	})
	s.OK()
	lastSunRows := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(lastSunRows, 3)
	s.Equal("2026-05-31", lastSunRows[0].StartAt.In(wita).Format("2006-01-02"))
	s.Equal("2026-06-28", lastSunRows[1].StartAt.In(wita).Format("2006-01-02"))
	s.Equal("2026-07-26", lastSunRows[2].StartAt.In(wita).Format("2006-01-02"))

	// 3. Weekly multi-day (TU, TH) with Monday start_at -> forward snapping + canonical Monday-first deduped sort.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Latihan Koor",
		StartAt: time.Date(2026, 5, 4, 19, 0, 0, 0, wita), // Monday
		EndAt:   time.Date(2026, 5, 4, 21, 0, 0, 0, wita),
		Recurrence: &domain.EventRecurrenceInput{
			Freq:      "weekly",
			Interval:  1,
			ByWeekday: []string{"TH", "tu", "TH"},
			Count:     &c4,
		},
	})
	s.Created()
	koor := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Equal([]string{"TU", "TH"}, koor.RecurrenceByWeekday)
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: koor.SeriesID},
		Limit:  10,
	})
	s.OK()
	koorRows := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(koorRows, 4)
	expectedKoor := []string{"2026-05-05", "2026-05-07", "2026-05-12", "2026-05-14"}
	for i, row := range koorRows {
		s.Equal(expectedKoor[i], row.StartAt.In(wita).Format("2006-01-02"))
	}

	// 4. Monthly day-of-month clamping: Jan 31 -> Feb 28 -> Mar 31 -> Apr 30.
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Evaluasi Akhir Bulan",
		StartAt: time.Date(2026, 1, 31, 10, 0, 0, 0, wita),
		EndAt:   time.Date(2026, 1, 31, 11, 0, 0, 0, wita),
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "monthly",
			Interval: 1,
			Count:    &c4,
		},
	})
	s.Created()
	clamp := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: clamp.SeriesID},
		Limit:  10,
	})
	s.OK()
	clampRows := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(clampRows, 4)
	expectedClamp := []string{"2026-01-31", "2026-02-28", "2026-03-31", "2026-04-30"}
	for i, row := range clampRows {
		s.Equal(expectedClamp[i], row.StartAt.In(wita).Format("2006-01-02"))
	}

	// 5. DST wall-clock preservation (America/New_York across 2026-03-08 spring-forward).
	_, err = s.client.Tenant.Update().Where(enttenant.ParokiIDEQ(parokiID)).SetTimezone("America/New_York").Save(context.Background())
	s.Require().NoError(err)
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	nyLoc, err := time.LoadLocation("America/New_York")
	s.Require().NoError(err)
	c2 := 2
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		Title:   "DST Sunday Service",
		StartAt: time.Date(2026, 3, 1, 10, 0, 0, 0, nyLoc),
		EndAt:   time.Date(2026, 3, 1, 11, 0, 0, 0, nyLoc),
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "weekly",
			Interval: 1,
			Count:    &c2,
		},
	})
	s.Created()
	dstEv := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: dstEv.SeriesID},
		Limit:  10,
	})
	s.OK()
	dstRows := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(dstRows, 2)
	s.Equal("10:00", dstRows[0].StartAt.In(nyLoc).Format("15:04"))
	s.Equal("10:00", dstRows[1].StartAt.In(nyLoc).Format("15:04"))
}

func (s *EventFeatureSuite) TestRecurrenceValidationMatrix() {
	parokiID, orgID := s.seedParokiAndOrg()
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	start := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Hour)
	end := start.Add(time.Hour)
	postCreate := func(rec *domain.EventRecurrenceInput) {
		s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
			OrgID:      &orgID,
			Title:      "Validation Test",
			StartAt:    start,
			EndAt:      end,
			Recurrence: rec,
		})
	}

	c2 := 2
	c1 := 1
	c53 := 53
	wom1 := 1
	womBad := 5

	postCreate(&domain.EventRecurrenceInput{Freq: "yearly", Count: &c2})
	s.assertValidationFieldError("recurrence.freq", "INVALID_RECURRENCE_FREQ")

	postCreate(&domain.EventRecurrenceInput{Freq: "daily", Interval: 13, Count: &c2})
	s.assertValidationFieldError("recurrence.interval", "INVALID_RECURRENCE_INTERVAL")

	postCreate(&domain.EventRecurrenceInput{Freq: "daily"})
	s.assertValidationFieldError("recurrence", "INVALID_RECURRENCE_END")

	u1 := start.Add(24 * time.Hour)
	postCreate(&domain.EventRecurrenceInput{Freq: "daily", Count: &c2, Until: &u1})
	s.assertValidationFieldError("recurrence", "INVALID_RECURRENCE_END")

	postCreate(&domain.EventRecurrenceInput{Freq: "daily", Count: &c1})
	s.assertValidationFieldError("recurrence.count", "INVALID_RECURRENCE_COUNT")

	postCreate(&domain.EventRecurrenceInput{Freq: "daily", Count: &c53})
	s.assertValidationFieldError("recurrence.count", "INVALID_RECURRENCE_COUNT")

	uTooShort := start.Add(time.Hour)
	postCreate(&domain.EventRecurrenceInput{Freq: "daily", Until: &uTooShort})
	s.assertValidationFieldError("recurrence.until", "INVALID_RECURRENCE_RANGE")

	uTooLong := start.AddDate(0, 0, 60)
	postCreate(&domain.EventRecurrenceInput{Freq: "daily", Until: &uTooLong})
	s.assertValidationFieldError("recurrence.until", "RECURRENCE_LIMIT_EXCEEDED")

	postCreate(&domain.EventRecurrenceInput{Freq: "daily", ByWeekday: []string{"MO"}, Count: &c2})
	s.assertValidationFieldError("recurrence.byWeekday", "INVALID_RECURRENCE_RULE")

	postCreate(&domain.EventRecurrenceInput{Freq: "daily", WeekOfMonth: &wom1, Count: &c2})
	s.assertValidationFieldError("recurrence.weekOfMonth", "INVALID_RECURRENCE_RULE")

	postCreate(&domain.EventRecurrenceInput{Freq: "weekly", WeekOfMonth: &wom1, Count: &c2})
	s.assertValidationFieldError("recurrence.weekOfMonth", "INVALID_RECURRENCE_RULE")

	postCreate(&domain.EventRecurrenceInput{Freq: "weekly", ByWeekday: []string{"XX"}, Count: &c2})
	s.assertValidationFieldError("recurrence.byWeekday", "INVALID_RECURRENCE_WEEKDAY")

	postCreate(&domain.EventRecurrenceInput{Freq: "monthly", WeekOfMonth: &womBad, ByWeekday: []string{"MO"}, Count: &c2})
	s.assertValidationFieldError("recurrence.weekOfMonth", "INVALID_RECURRENCE_WEEK_OF_MONTH")

	postCreate(&domain.EventRecurrenceInput{Freq: "monthly", WeekOfMonth: &wom1, ByWeekday: []string{"MO", "TU"}, Count: &c2})
	s.assertValidationFieldError("recurrence.byWeekday", "INVALID_RECURRENCE_WEEKDAY")

	postCreate(&domain.EventRecurrenceInput{Freq: "monthly", ByWeekday: []string{"MO"}, Count: &c2})
	s.assertValidationFieldError("recurrence.byWeekday", "INVALID_RECURRENCE_RULE")

	// Non-recurring event extend -> 422 EVENT_NOT_RECURRING.
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "One-Off",
		StartAt: start,
		EndAt:   end,
	})
	s.Created()
	oneOff := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Request("/api/events/"+oneOff.ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{Count: &c2})
	s.UnprocessableEntity()
	s.Equal("EVENT_NOT_RECURRING", s.GetErrorResponse().Error.Code)

	// Create valid series for extend validation checks.
	postCreate(&domain.EventRecurrenceInput{Freq: "weekly", Count: &c2})
	s.Created()
	ser := testutil.DecodeAs[domain.EventResponse](s).Data

	// Unauthorized user -> 403 EVENT_FORBIDDEN.
	s.loginViaOTP("orgmember@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events/"+ser.ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{Count: &c2})
	s.Forbidden()
	s.Equal("EVENT_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Extend validation errors.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events/"+ser.ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{})
	s.assertValidationFieldError("count", "INVALID_RECURRENCE_END")

	zero := 0
	s.Request("/api/events/"+ser.ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{Count: &zero})
	s.assertValidationFieldError("count", "INVALID_RECURRENCE_COUNT")

	s.Request("/api/events/"+ser.ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{Count: &c53})
	s.assertValidationFieldError("count", "INVALID_RECURRENCE_COUNT")

	// expectedSeriesCount mismatch -> 409 SERIES_CHANGED.
	wrongCount := 99
	s.Request("/api/events/"+ser.ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{
		Count:               &c1,
		ExpectedSeriesCount: &wrongCount,
	})
	s.Conflict()
	s.Equal("SERIES_CHANGED", s.GetErrorResponse().Error.Code)
}

func (s *EventFeatureSuite) TestExtendSeriesLifecycleAndConcurrency() {
	parokiID, orgID := s.seedParokiAndOrg()
	wita, err := time.LoadLocation("Asia/Makassar")
	s.Require().NoError(err)

	_, err = s.client.Tenant.Update().Where(enttenant.ParokiIDEQ(parokiID)).SetTimezone("Asia/Makassar").Save(context.Background())
	s.Require().NoError(err)

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// Create monthly series with interval=2, Jan 31 (far future) using until, with note.
	note := "Original Note"
	baseStart := time.Date(2030, 1, 31, 18, 0, 0, 0, wita)
	baseEnd := time.Date(2030, 1, 31, 19, 30, 0, 0, wita)
	untilInit := time.Date(2030, 5, 31, 23, 59, 59, 0, wita)
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Monthly Clamped Interval 2",
		Note:    &note,
		StartAt: baseStart,
		EndAt:   baseEnd,
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "monthly",
			Interval: 2,
			Until:    &untilInit,
		},
	})
	s.Created()
	first := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(first.RecurrenceUntil)
	s.Require().Equal(3, *first.SeriesCount) // Jan 31, Mar 31, May 31

	// Future edit: shift time to 20:00 and update title on occurrence 2..3.
	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: first.SeriesID},
		Limit:  10,
	})
	s.OK()
	initialRows := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(initialRows, 3)

	newTitle := "Monthly Shifted"
	shiftedStart := time.Date(2030, 3, 31, 20, 0, 0, 0, wita)
	shiftedEnd := time.Date(2030, 3, 31, 21, 30, 0, 0, wita)
	s.Request("/api/events/"+initialRows[1].ID.String(), http.MethodPatch, domain.UpdateEventRequest{
		Title:   &newTitle,
		StartAt: &shiftedStart,
		EndAt:   &shiftedEnd,
		ApplyTo: "future",
	})
	s.OK()

	// Crosses midnight on applyTo=future -> 422 CROSSES_MIDNIGHT (top-level error.code) and atomic rollback.
	crossStart := time.Date(2030, 3, 31, 23, 30, 0, 0, wita)
	crossEnd := time.Date(2030, 4, 1, 1, 0, 0, 0, wita)
	s.Request("/api/events/"+initialRows[1].ID.String(), http.MethodPatch, domain.UpdateEventRequest{
		StartAt: &crossStart,
		EndAt:   &crossEnd,
		ApplyTo: "future",
	})
	s.UnprocessableEntity()
	s.Equal("CROSSES_MIDNIGHT", s.GetErrorResponse().Error.Code)

	// Shift occurrence 3 (May 31) earlier to 09:00 via single edit before soft-deleting it:
	// proves calendar-date watermark prevents resurrecting May 31 at template's 20:00.
	earlyStart := time.Date(2030, 5, 31, 9, 0, 0, 0, wita)
	earlyEnd := time.Date(2030, 5, 31, 10, 30, 0, 0, wita)
	s.Request("/api/events/"+initialRows[2].ID.String(), http.MethodPatch, domain.UpdateEventRequest{
		StartAt: &earlyStart,
		EndAt:   &earlyEnd,
		ApplyTo: "single",
	})
	s.OK()

	// Soft-delete occurrence 3 (May 31 09:00) -> series_count becomes 2, calendar-date watermark May 31 preserved.
	s.Request("/api/events/"+initialRows[2].ID.String()+"?applyTo=single", http.MethodDelete, nil)
	s.NoContent()

	// Extend by count=1 -> new row has nil recurrence_until, skips notifyEventCreated, inherits 20:00 & "Monthly Shifted", omits note, and produces Jul 31 (NOT May 31!).
	notifBefore := len(s.waStub.calls)
	c1 := 1
	exp2 := 2
	s.Request("/api/events/"+initialRows[0].ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{
		Count:               &c1,
		ExpectedSeriesCount: &exp2,
	})
	s.Created()
	extResp := testutil.DecodeAs[domain.ExtendEventSeriesResponse](s).Data
	s.Equal(notifBefore, len(s.waStub.calls)) // notifyEventCreated skipped!
	s.Equal(1, extResp.AddedCount)
	s.Equal(3, extResp.SeriesCount)
	s.Require().Len(extResp.Events, 1)
	extEv := extResp.Events[0]
	s.Equal("Monthly Shifted", extEv.Title)
	s.Nil(extEv.Note)
	s.Nil(extEv.RecurrenceUntil)
	s.Equal(4, *extEv.SeriesIndex)
	s.Equal(3, *extEv.SeriesCount)
	s.Equal("2030-07-31 20:00", extEv.StartAt.In(wita).Format("2006-01-02 15:04"))

	// Verify active row 1 keeps its historical recurrence_until (no historical fan-out) and has series_count == 3.
	s.Request("/api/events/"+initialRows[0].ID.String(), http.MethodGet, nil)
	s.OK()
	refreshedFirst := testutil.DecodeAs[domain.EventResponse](s).Data
	s.NotNil(refreshedFirst.RecurrenceUntil)
	s.Equal(3, *refreshedFirst.SeriesCount)

	// Concurrent extend calls -> advisory lock serializes without duplicate series_index or dates.
	token := s.Cookies
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			payload, _ := json.Marshal(domain.ExtendEventSeriesRequest{Count: &c1})
			req := httptest.NewRequest(http.MethodPost, "/api/events/"+initialRows[0].ID.String()+"/extend", strings.NewReader(string(payload)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Paroki-Id", parokiID.String())
			for _, ck := range token {
				req.AddCookie(ck)
			}
			resp, rerr := s.App.Test(req)
			if rerr == nil {
				statuses[idx] = resp.StatusCode
				_ = resp.Body.Close()
			}
		}(i)
	}
	wg.Wait()
	s.Equal(http.StatusCreated, statuses[0])
	s.Equal(http.StatusCreated, statuses[1])

	s.Request("/api/events/search", http.MethodPost, domain.SearchEventsRequest{
		Filter: &domain.EventSearchFilter{SeriesID: first.SeriesID},
		Limit:  20,
	})
	s.OK()
	afterConcurrent := testutil.DecodeAs[[]domain.EventResponse](s).Data
	s.Require().Len(afterConcurrent, 5)
	seenIdx := map[int]bool{}
	seenDate := map[string]bool{}
	for _, r := range afterConcurrent {
		s.False(seenIdx[*r.SeriesIndex])
		seenIdx[*r.SeriesIndex] = true
		d := r.StartAt.In(wita).Format("2006-01-02")
		s.False(seenDate[d])
		seenDate[d] = true
		s.Equal(5, *r.SeriesCount)
	}

	// Lapsed series (all rows in the past): extend jumps to next matching date > now.
	pastStart := time.Date(2020, 1, 1, 10, 0, 0, 0, wita)
	pastEnd := time.Date(2020, 1, 1, 11, 0, 0, 0, wita)
	c2 := 2
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Lapsed Weekly",
		StartAt: pastStart,
		EndAt:   pastEnd,
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "weekly",
			Interval: 1,
			Count:    &c2,
		},
	})
	s.Created()
	lapsed := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Request("/api/events/"+lapsed.ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{Count: &c1})
	s.Created()
	lapsedExt := testutil.DecodeAs[domain.ExtendEventSeriesResponse](s).Data
	s.Require().Len(lapsedExt.Events, 1)
	s.True(lapsedExt.Events[0].StartAt.After(time.Now().UTC()))

	// MaxSeriesActiveRows = 260 cap check: create 52 daily, extend 4x52 = 260, then +1 -> 422 RECURRENCE_LIMIT_EXCEEDED.
	c52 := 52
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:   &orgID,
		Title:   "Cap Test",
		StartAt: time.Now().UTC().Add(24 * time.Hour).Truncate(time.Hour),
		EndAt:   time.Now().UTC().Add(25 * time.Hour).Truncate(time.Hour),
		Recurrence: &domain.EventRecurrenceInput{
			Freq:     "daily",
			Interval: 1,
			Count:    &c52,
		},
	})
	s.Created()
	capEv := testutil.DecodeAs[domain.EventResponse](s).Data
	for i := 0; i < 4; i++ {
		s.Request("/api/events/"+capEv.ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{Count: &c52})
		s.Created()
	}
	s.Request("/api/events/"+capEv.ID.String()+"/extend", http.MethodPost, domain.ExtendEventSeriesRequest{Count: &c1})
	s.assertValidationFieldError("count", "RECURRENCE_LIMIT_EXCEEDED")
}
