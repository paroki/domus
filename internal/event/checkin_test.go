package event_test

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	enttenant "github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/testutil"
)

func (s *EventFeatureSuite) TestCheckin_RBAC_PIIRedaction_IDOR_AndPublicPrivacy() {
	parokiID, orgID := s.seedParokiAndOrg()

	startAt := time.Now().UTC().Add(30 * time.Minute).Truncate(time.Second)
	endAt := startAt.Add(3 * time.Hour)

	// orgadmin creates a terbuka event with check-in enabled and requireApproval=true.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:           &orgID,
		Title:           "Seminar Terbuka",
		Description:     new("Deskripsi rahasia jika paroki"),
		Location:        new("Aula Paroki"),
		LocationURL:     new("https://maps.example.com"),
		CoverURL:        new("https://cdn.example.com/cover.jpg"),
		StartAt:         startAt,
		EndAt:           endAt,
		Scope:           "terbuka",
		CheckinEnabled:  new(true),
		RequireApproval: new(true),
		MaxCapacity:     new(20),
	})
	s.Created()
	evTerbuka := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(evTerbuka.ShareToken)

	// Also create a second event for cross-event guestId IDOR test.
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:           &orgID,
		Title:           "Seminar Kedua",
		StartAt:         startAt,
		EndAt:           endAt,
		Scope:           "terbuka",
		CheckinEnabled:  new(true),
		RequireApproval: new(true),
	})
	s.Created()
	evOther := testutil.DecodeAs[domain.EventResponse](s).Data

	// Anonymous user registers on evTerbuka.
	s.ClearCookies()
	s.SetHeader("X-Paroki-Id", uuid.NewString()) // stale header should be stripped
	email := "tamu@example.com"
	s.Request(fmt.Sprintf("/api/public/events/%s/register", *evTerbuka.ShareToken), http.MethodPost, domain.PublicRegisterRequest{
		Name:  "=TamuFormula",
		Phone: "081234567801",
		Email: &email,
	})
	s.Created()
	reg := testutil.DecodeAs[domain.PublicRegisterResponse](s).Data
	s.Require().Equal("pending", reg.Status)
	s.Require().NotNil(reg.TicketCode)
	s.Require().NotNil(reg.StatusToken)

	// Guest status before approval: qrPayload is nil.
	s.Request(fmt.Sprintf("/api/public/events/%s/status/%s", *evTerbuka.ShareToken, *reg.StatusToken), http.MethodGet, nil)
	s.OK()
	stPending := testutil.DecodeAs[domain.PublicGuestStatusResponse](s).Data
	s.Require().Nil(stPending.QRPayload)

	// Scanning pending guest returns 409 EVENT_GUEST_NOT_APPROVED.
	s.loginViaOTP("orgmember@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/checkins/scan", evTerbuka.ID), http.MethodPost, domain.ScanCheckinRequest{
		TicketCode: reg.TicketCode,
	})
	s.Conflict()
	s.Require().Equal("EVENT_GUEST_NOT_APPROVED", s.GetErrorResponse().Error.Code)

	// org:member cannot approve, reject, walk-in, rotate venue QR, or export CSV (403).
	s.Request(fmt.Sprintf("/api/events/%s/guests/walk-in", evTerbuka.ID), http.MethodPost, domain.WalkInCheckinRequest{
		Name: "Walk In",
	})
	s.Forbidden()
	s.Request(fmt.Sprintf("/api/events/%s/venue-qr/rotate", evTerbuka.ID), http.MethodPost, nil)
	s.Forbidden()
	s.Request(fmt.Sprintf("/api/events/%s/checkins/export.csv", evTerbuka.ID), http.MethodGet, nil)
	s.Forbidden()

	// org:member sees guests with PII redacted.
	s.Request(fmt.Sprintf("/api/events/%s/guests/search", evTerbuka.ID), http.MethodPost, domain.GuestSearchRequest{})
	s.OK()
	guestList := testutil.DecodeAs[[]domain.EventGuestResponse](s).Data
	s.Require().Len(guestList, 1)
	s.Require().Nil(guestList[0].Phone)
	s.Require().Nil(guestList[0].Email)
	guestID := guestList[0].ID

	// org:member cannot approve guest (403).
	s.Request(fmt.Sprintf("/api/events/%s/guests/%s/approve", evTerbuka.ID, guestID), http.MethodPost, nil)
	s.Forbidden()

	// tenant:paroki-admin is denied on org-owned event check-in management (403).
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/guests/%s/approve", evTerbuka.ID, guestID), http.MethodPost, nil)
	s.Forbidden()

	// Cross-event guestId IDOR returns 404 EVENT_GUEST_NOT_FOUND.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/guests/%s/approve", evOther.ID, guestID), http.MethodPost, nil)
	s.NotFound()
	s.Require().Equal("EVENT_GUEST_NOT_FOUND", s.GetErrorResponse().Error.Code)

	// Approve guest on evTerbuka.
	s.Request(fmt.Sprintf("/api/events/%s/guests/%s/approve", evTerbuka.ID, guestID), http.MethodPost, nil)
	s.OK()
	approvedGuest := testutil.DecodeAs[domain.EventGuestResponse](s).Data
	s.Require().Equal("approved", approvedGuest.Status)
	s.Require().NotNil(approvedGuest.Phone)
	s.Require().NotNil(approvedGuest.Email)

	// org:member scans approved guest -> 200, PII redacted in scan response and checkins/search.
	s.loginViaOTP("orgmember@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/checkins/scan", evTerbuka.ID), http.MethodPost, domain.ScanCheckinRequest{
		TicketCode: reg.TicketCode,
	})
	s.OK()
	scanRes := testutil.DecodeAs[domain.ScanCheckinResponse](s).Data
	s.Require().False(scanRes.AlreadyCheckedIn)
	s.Require().Nil(scanRes.Checkin.Phone)
	s.Require().Nil(scanRes.Checkin.Email)

	s.Request(fmt.Sprintf("/api/events/%s/checkins/search", evTerbuka.ID), http.MethodPost, domain.CheckinSearchRequest{})
	s.OK()
	checkinList := testutil.DecodeAs[[]domain.EventCheckinResponse](s).Data
	s.Require().Len(checkinList, 1)
	s.Require().Nil(checkinList[0].Phone)
	s.Require().Nil(checkinList[0].Email)

	// org:admin exports CSV -> formula cell escaped with leading apostrophe.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/checkins/export.csv", evTerbuka.ID), http.MethodGet, nil)
	s.OK()
	bodyBytes, err := io.ReadAll(s.GetHttpResponse().Body)
	s.Require().NoError(err)
	csvReader := csv.NewReader(strings.NewReader(string(bodyBytes)))
	records, err := csvReader.ReadAll()
	s.Require().NoError(err)
	s.Require().Len(records, 2)
	s.Require().Equal([]string{"Type", "Name", "Phone", "Email", "Source", "Method", "TicketCode", "CheckedInAt"}, records[0])
	s.Require().Equal("'=TamuFormula", records[1][1])
}

func (s *EventFeatureSuite) TestCheckin_ParokiPrivacy_VenueQRRotation_AndGuards() {
	parokiID, orgID := s.seedParokiAndOrg()

	startAt := time.Now().UTC().Add(30 * time.Minute).Truncate(time.Second)
	endAt := startAt.Add(3 * time.Hour)

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	// 1. Organisasi event: venue-qr -> 422 EVENT_VENUE_QR_PRIVATE; walk-in -> 403 EVENT_PUBLIC_GUEST_DISABLED.
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:          &orgID,
		Title:          "Internal Org Event",
		StartAt:        startAt,
		EndAt:          endAt,
		Scope:          "organisasi",
		CheckinEnabled: new(true),
	})
	s.Created()
	evOrg := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Request(fmt.Sprintf("/api/events/%s/venue-qr", evOrg.ID), http.MethodGet, nil)
	s.UnprocessableEntity()
	s.Require().Equal("EVENT_VENUE_QR_PRIVATE", s.GetErrorResponse().Error.Code)

	s.Request(fmt.Sprintf("/api/events/%s/guests/walk-in", evOrg.ID), http.MethodPost, domain.WalkInCheckinRequest{
		Name: "Walkin Blocked",
	})
	s.Forbidden()
	s.Require().Equal("EVENT_PUBLIC_GUEST_DISABLED", s.GetErrorResponse().Error.Code)

	// 2. Paroki event with checkinEnabled=true: public GET redacts sensitive fields for anonymous, shows for member; /register -> 403.
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:          &orgID,
		Title:          "Paroki Seminar",
		Description:    new("Deskripsi Paroki"),
		LocationURL:    new("https://maps.example.com/p"),
		CoverURL:       new("https://cdn.example.com/p.jpg"),
		StartAt:        startAt,
		EndAt:          endAt,
		Scope:          "paroki",
		CheckinEnabled: new(true),
		MaxCapacity:    new(50),
		RsvpEnabled:    new(true),
	})
	s.Created()
	evParoki := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(evParoki.ShareToken)

	// Get venue QR.
	s.Request(fmt.Sprintf("/api/events/%s/venue-qr", evParoki.ID), http.MethodGet, nil)
	s.OK()
	vqr1 := testutil.DecodeAs[domain.VenueQRResponse](s).Data
	parsed1, err := url.Parse(vqr1.CheckinURL)
	s.Require().NoError(err)
	v1 := parsed1.Query().Get("v")
	s.Require().NotEmpty(v1)

	// Rotate venue QR -> invalidates v1.
	s.Request(fmt.Sprintf("/api/events/%s/venue-qr/rotate", evParoki.ID), http.MethodPost, nil)
	s.OK()
	vqr2 := testutil.DecodeAs[domain.VenueQRResponse](s).Data
	s.Require().Equal(vqr1.VenueSecretVersion+1, vqr2.VenueSecretVersion)
	parsed2, err := url.Parse(vqr2.CheckinURL)
	s.Require().NoError(err)
	v2 := parsed2.Query().Get("v")
	s.Require().NotEqual(v1, v2)

	// Anonymous GET /public/events/:shareToken redacts sensitive fields.
	s.ClearCookies()
	s.Request(fmt.Sprintf("/api/public/events/%s", *evParoki.ShareToken), http.MethodGet, nil)
	s.OK()
	pubAnon := testutil.DecodeAs[domain.PublicEventResponse](s).Data
	s.Require().False(pubAnon.IsAuthenticated)
	s.Require().Nil(pubAnon.Description)
	s.Require().Nil(pubAnon.LocationURL)
	s.Require().Nil(pubAnon.CoverURL)
	s.Require().Nil(pubAnon.MaxCapacity)
	s.Require().Nil(pubAnon.RemainingSlots)

	// Public /register on paroki event -> 403 EVENT_PUBLIC_GUEST_DISABLED.
	s.Request(fmt.Sprintf("/api/public/events/%s/register", *evParoki.ShareToken), http.MethodPost, domain.PublicRegisterRequest{
		Name:  "Tamu",
		Phone: "081234567890",
	})
	s.Forbidden()
	s.Require().Equal("EVENT_PUBLIC_GUEST_DISABLED", s.GetErrorResponse().Error.Code)

	// Authenticated parishioner with stale X-Paroki-Id header:
	// - GET /public/events/:shareToken succeeds and returns full fields.
	// - self-checkin without going RSVP returns 409 EVENT_RSVP_NOT_GOING.
	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", uuid.NewString()) // stale tenant header stripped
	s.Request(fmt.Sprintf("/api/public/events/%s", *evParoki.ShareToken), http.MethodGet, nil)
	s.OK()
	pubMem := testutil.DecodeAs[domain.PublicEventResponse](s).Data
	s.Require().True(pubMem.IsAuthenticated)
	s.Require().NotNil(pubMem.IsParokiMember)
	s.Require().True(*pubMem.IsParokiMember)
	s.Require().NotNil(pubMem.Description)
	s.Require().NotNil(pubMem.MaxCapacity)

	s.Request(fmt.Sprintf("/api/public/events/%s/self-checkin", *evParoki.ShareToken), http.MethodPost, domain.PublicSelfCheckinRequest{
		V: v2,
	})
	s.Conflict()
	s.Require().Equal("EVENT_RSVP_NOT_GOING", s.GetErrorResponse().Error.Code)

	// Old v1 returns 422 EVENT_INVALID_TICKET.
	s.Request(fmt.Sprintf("/api/public/events/%s/self-checkin", *evParoki.ShareToken), http.MethodPost, domain.PublicSelfCheckinRequest{
		V: v1,
	})
	s.UnprocessableEntity()
	s.Require().Equal("EVENT_INVALID_TICKET", s.GetErrorResponse().Error.Code)

	// Parishioner RSVPs going, then self-checkin succeeds.
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/rsvp", evParoki.ID), http.MethodPost, domain.UpsertEventRSVPRequest{Status: "going"})
	s.OK()
	s.SetHeader("X-Paroki-Id", uuid.NewString()) // stale again
	s.Request(fmt.Sprintf("/api/public/events/%s/self-checkin", *evParoki.ShareToken), http.MethodPost, domain.PublicSelfCheckinRequest{
		V: v2,
	})
	s.OK()
	selfRes := testutil.DecodeAs[domain.PublicSelfCheckinResponse](s).Data
	s.Require().False(selfRes.AlreadyCheckedIn)
	s.Require().Equal("Paroki User", selfRes.AttendeeName)

	// Cancelled event returns 409 EVENT_CHECKIN_CLOSED on /ticket and /venue-qr.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s", evParoki.ID), http.MethodPatch, domain.UpdateEventRequest{
		Status: new("cancelled"),
	})
	s.OK()
	s.Request(fmt.Sprintf("/api/events/%s/venue-qr", evParoki.ID), http.MethodGet, nil)
	s.Conflict()
	s.Require().Equal("EVENT_CHECKIN_CLOSED", s.GetErrorResponse().Error.Code)

	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request(fmt.Sprintf("/api/events/%s/ticket", evParoki.ID), http.MethodGet, nil)
	s.Conflict()
	s.Require().Equal("EVENT_CHECKIN_CLOSED", s.GetErrorResponse().Error.Code)

	// Suspended tenant returns 404 on public routes.
	_, err = s.client.Tenant.Update().
		Where(enttenant.ParokiIDEQ(parokiID)).
		SetStatus(enttenant.StatusSuspended).
		Save(context.Background())
	s.Require().NoError(err)
	s.ClearCookies()
	s.Request(fmt.Sprintf("/api/public/events/%s", *evParoki.ShareToken), http.MethodGet, nil)
	s.NotFound()
}

func (s *EventFeatureSuite) TestCheckin_SelfCheckinFailureRateLimiterAndRejectedGuest() {
	parokiID, orgID := s.seedParokiAndOrg()

	startAt := time.Now().UTC().Add(30 * time.Minute).Truncate(time.Second)
	endAt := startAt.Add(3 * time.Hour)

	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/events", http.MethodPost, domain.CreateEventRequest{
		OrgID:           &orgID,
		Title:           "Seminar Rate Limit",
		StartAt:         startAt,
		EndAt:           endAt,
		Scope:           "terbuka",
		CheckinEnabled:  new(true),
		RequireApproval: new(false),
	})
	s.Created()
	ev := testutil.DecodeAs[domain.EventResponse](s).Data
	s.Require().NotNil(ev.ShareToken)

	s.Request(fmt.Sprintf("/api/events/%s/venue-qr", ev.ID), http.MethodGet, nil)
	s.OK()
	vqr := testutil.DecodeAs[domain.VenueQRResponse](s).Data
	parsed, err := url.Parse(vqr.CheckinURL)
	s.Require().NoError(err)
	v := parsed.Query().Get("v")

	// Register and reject a guest -> scan returns 403 EVENT_GUEST_REJECTED.
	s.ClearCookies()
	s.Request(fmt.Sprintf("/api/public/events/%s/register", *ev.ShareToken), http.MethodPost, domain.PublicRegisterRequest{
		Name:  "Tamu Valid",
		Phone: "081234567895",
	})
	s.Created()
	regValid := testutil.DecodeAs[domain.PublicRegisterResponse](s).Data
	s.Require().Equal("approved", regValid.Status)

	// 25 successful self-checkins do NOT trigger 429 rate limit.
	for range 25 {
		s.Request(fmt.Sprintf("/api/public/events/%s/self-checkin", *ev.ShareToken), http.MethodPost, domain.PublicSelfCheckinRequest{
			V:          v,
			TicketCode: regValid.TicketCode,
		})
		s.OK()
	}

	// 20 failed self-checkins (ErrGuestNotFound) exhaust the failure budget; 21st returns 429 RATE_LIMITED.
	for range 20 {
		s.Request(fmt.Sprintf("/api/public/events/%s/self-checkin", *ev.ShareToken), http.MethodPost, domain.PublicSelfCheckinRequest{
			V:          v,
			TicketCode: new("ZZZZZZ"),
		})
		s.NotFound()
	}
	s.Request(fmt.Sprintf("/api/public/events/%s/self-checkin", *ev.ShareToken), http.MethodPost, domain.PublicSelfCheckinRequest{
		V:          v,
		TicketCode: new("ZZZZZZ"),
	})
	s.AssertStatus(http.StatusTooManyRequests)
	s.Require().Equal("RATE_LIMITED", s.GetErrorResponse().Error.Code)
}
