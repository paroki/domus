package event_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/app"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/org"
	orgdomain "github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/place"
	placedomain "github.com/paroki/domus/internal/place/domain"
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

type EventMCPSuite struct {
	suite.Suite
	client       *ent.Client
	enforcer     *authz.Enforcer
	sender       *stubOTPSender
	userFeature  *user.Feature
	refFeature   *ref.Feature
	orgFeature   *org.Feature
	placeFeature *place.Feature
	eventFeature *event.Feature
	fiberApp     *fiber.App
}

func TestEventMCPSuite(t *testing.T) {
	suite.Run(t, new(EventMCPSuite))
}

func (s *EventMCPSuite) SetupTest() {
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
		DefaultScope:    "paroki",
		RSVPGracePeriod: 30 * time.Minute,
	}

	s.userFeature = user.New(s.client, s.enforcer, userCfg, slog.New(slog.DiscardHandler), user.WithOTPSender(s.sender))
	s.refFeature = ref.New(s.client, s.enforcer, s.userFeature)
	tenantFeature := tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)
	s.orgFeature = org.New(s.client, s.enforcer, s.userFeature, s.refFeature, orgCfg, org.WithTenant(tenantFeature))
	s.userFeature.SetInviteJoiner(s.orgFeature)
	s.eventFeature = event.New(s.client, s.enforcer, s.userFeature, s.orgFeature, eventCfg, event.WithRef(s.refFeature), event.WithTenant(tenantFeature))
	s.placeFeature = place.New(s.client, s.enforcer, s.userFeature, s.orgFeature)
	s.placeFeature.SetEventInUseChecker(s.eventFeature.HasPublicEventUsingPlace)
	s.eventFeature.SetPlaceReader(testEventPlaceAdapter{places: s.placeFeature})
	s.orgFeature.RegisterInUseChecker(s.placeFeature.IsOrgInUse)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, tenantFeature, s.orgFeature, s.eventFeature, s.placeFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.fiberApp = app.GetFiber(app.Config{}, slog.New(slog.DiscardHandler), s.userFeature, s.refFeature, tenantFeature, s.orgFeature, s.eventFeature, s.placeFeature)
}

func (s *EventMCPSuite) loginCookies(email string) []*http.Cookie {
	s.T().Helper()
	reqOTP, _ := json.Marshal(userdomain.RequestOTPRequest{Email: email})
	r1 := httptest.NewRequest(http.MethodPost, "/api/auth/otp", bytes.NewReader(reqOTP))
	r1.Header.Set("Content-Type", "application/json")
	resp1, err := s.fiberApp.Test(r1)
	s.Require().NoError(err)
	defer func() { _ = resp1.Body.Close() }()
	s.Require().Equal(http.StatusOK, resp1.StatusCode)

	verOTP, _ := json.Marshal(userdomain.VerifyOTPRequest{Email: email, Code: s.sender.lastCode})
	r2 := httptest.NewRequest(http.MethodPost, "/api/auth/otp/verify", bytes.NewReader(verOTP))
	r2.Header.Set("Content-Type", "application/json")
	resp2, err := s.fiberApp.Test(r2)
	s.Require().NoError(err)
	defer func() { _ = resp2.Body.Close() }()
	s.Require().Equal(http.StatusOK, resp2.StatusCode)
	return resp2.Cookies()
}

func (s *EventMCPSuite) apiJSON(method, path string, body any, cookies []*http.Cookie, parokiID string, out any) int {
	s.T().Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		s.Require().NoError(err)
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	if parokiID != "" {
		req.Header.Set("X-Paroki-Id", parokiID)
	}
	resp, err := s.fiberApp.Test(req)
	s.Require().NoError(err)
	defer func() { _ = resp.Body.Close() }()
	if out != nil {
		raw, _ := io.ReadAll(resp.Body)
		_ = json.Unmarshal(raw, out)
	}
	return resp.StatusCode
}

func (s *EventMCPSuite) mcpPost(sessionID string, cookies []*http.Cookie, parokiID string, payload any) (*http.Response, string) {
	s.T().Helper()
	raw, err := json.Marshal(payload)
	s.Require().NoError(err)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if sessionID != "" {
		req.Header.Set("Mcp-Session-Id", sessionID)
	}
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	if parokiID != "" {
		req.Header.Set("X-Paroki-Id", parokiID)
	}
	resp, err := s.fiberApp.Test(req)
	s.Require().NoError(err)
	bodyBytes, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp, string(bodyBytes)
}

func (s *EventMCPSuite) initMCPSession(cookies []*http.Cookie, parokiID string) string {
	resp, _ := s.mcpPost("", cookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "event-mcp-test", "version": "1.0.0"},
		},
	})
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	sessionID := resp.Header.Get("Mcp-Session-Id")
	s.Require().NotEmpty(sessionID)

	nResp, _ := s.mcpPost(sessionID, cookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	})
	s.Require().Equal(http.StatusAccepted, nResp.StatusCode)
	return sessionID
}

func (s *EventMCPSuite) TestEventMCP_DiscoveryToolsAndRBAC() {
	superCookies := s.loginCookies("super@paroki.org")

	var dioEnv struct{ Data refdomain.KeuskupanResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/ref/keuskupan", refdomain.CreateKeuskupanRequest{
		Kode: 1,
		Slug: "kaj",
		Nama: "Keuskupan Agung Jakarta",
	}, superCookies, "", &dioEnv))

	var parEnv struct{ Data refdomain.ParokiResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/ref/paroki", refdomain.CreateParokiRequest{
		KeuskupanID: dioEnv.Data.ID,
		Kode:        1,
		Slug:        "p-kaj-01",
		Nama:        "Paroki Katedral",
	}, superCookies, "", &parEnv))
	parokiID := parEnv.Data.ID.String()

	var tenantEnv struct{ Data tenantdomain.TenantResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants", tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: dioEnv.Data.ID,
		ParokiID:    &parEnv.Data.ID,
	}, superCookies, "", &tenantEnv))
	tenantID := tenantEnv.Data.ID.String()

	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "padmin@paroki.org",
		Name:  "Paroki Admin",
		Role:  "admin",
	}, superCookies, "", nil))

	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "outsider@paroki.org",
		Name:  "Paroki User",
		Role:  "member",
	}, superCookies, "", nil))

	pAdminCookies := s.loginCookies("padmin@paroki.org")
	var orgEnv struct {
		Data orgdomain.OrganizationResponse
	}
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/orgs", orgdomain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "omk",
		Name:              "Orang Muda Katolik",
		InitialAdminEmail: "orgadmin@paroki.org",
		InitialAdminName:  "OMK Admin",
	}, pAdminCookies, parokiID, &orgEnv))
	orgID := orgEnv.Data.ID.String()

	orgAdminCookies := s.loginCookies("orgadmin@paroki.org")
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/orgs/"+orgID+"/members", orgdomain.AddOrgMemberRequest{
		Email: "orgmember@paroki.org",
		Name:  "OMK Member",
		Role:  "member",
	}, orgAdminCookies, parokiID, nil))

	// 1. tools/list discovers all 6 event_* tools.
	adminSess := s.initMCPSession(orgAdminCookies, parokiID)
	listResp, listBody := s.mcpPost(adminSess, orgAdminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
	})
	s.Equal(http.StatusOK, listResp.StatusCode)
	for _, toolName := range []string{
		"event_list",
		"event_get",
		"event_create",
		"event_update",
		"event_rsvp",
		"event_list_rsvps",
	} {
		s.Contains(listBody, `"`+toolName+`"`)
	}

	// 2. Missing tenant (user with no paroki membership) returns TENANT_REQUIRED error on tool call.
	_, err := s.userFeature.EnsureUser(context.Background(), "notenant@paroki.org", "No Tenant", "", "email", "notenant@paroki.org")
	s.Require().NoError(err)
	noTenantCookies := s.loginCookies("notenant@paroki.org")
	noTenantSess := s.initMCPSession(noTenantCookies, "")
	_, noTenantBody := s.mcpPost(noTenantSess, noTenantCookies, "", map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_list",
			"arguments": map[string]any{},
		},
	})
	s.Contains(noTenantBody, `"isError":true`)
	s.Contains(noTenantBody, "An active paroki tenant is required.")

	// 3. event_create (public + private) as org:admin.
	// Anchor at 03:00 UTC (10:00 WIB) so startAt/endAt share the same calendar date in UTC and Asia/Jakarta.
	baseDay := time.Now().UTC().Add(48 * time.Hour)
	startAt := time.Date(baseDay.Year(), baseDay.Month(), baseDay.Day(), 3, 0, 0, 0, time.UTC)
	endAt := startAt.Add(2 * time.Hour)
	_, createPubBody := s.mcpPost(adminSess, orgAdminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_create",
			"arguments": map[string]any{
				"orgId":   orgID,
				"title":   "Misa OMK",
				"startAt": startAt.Format(time.RFC3339),
				"endAt":   endAt.Format(time.RFC3339),
			},
		},
	})
	s.Contains(createPubBody, "Misa OMK")

	_, createPrivBody := s.mcpPost(adminSess, orgAdminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      5,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_create",
			"arguments": map[string]any{
				"orgId":   orgID,
				"title":   "Rapat Internal OMK",
				"startAt": startAt.Add(24 * time.Hour).Format(time.RFC3339),
				"endAt":   endAt.Add(24 * time.Hour).Format(time.RFC3339),
				"scope":   "organisasi",
			},
		},
	})
	s.Contains(createPrivBody, "Rapat Internal OMK")

	// Extract public event ID via event_list (including date-only YYYY-MM-DD range).
	_, adminListBody := s.mcpPost(adminSess, orgAdminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      6,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_list",
			"arguments": map[string]any{
				"query": "Misa OMK",
				"from":  startAt.Format(time.DateOnly),
				"to":    endAt.Format(time.DateOnly),
			},
		},
	})
	s.Contains(adminListBody, "Misa OMK")

	// Fetch event ID from REST list for subsequent exact tool calls.
	var evSearchEnv struct{ Data []event.Event }
	s.Equal(http.StatusOK, s.apiJSON(http.MethodPost, "/api/events/search", map[string]any{"q": "Misa OMK"}, orgAdminCookies, parokiID, &evSearchEnv))
	s.Require().Len(evSearchEnv.Data, 1)
	pubEventID := evSearchEnv.Data[0].ID.String()

	var privSearchEnv struct{ Data []event.Event }
	s.Equal(http.StatusOK, s.apiJSON(http.MethodPost, "/api/events/search", map[string]any{"q": "Rapat Internal OMK"}, orgAdminCookies, parokiID, &privSearchEnv))
	s.Require().Len(privSearchEnv.Data, 1)
	privEventID := privSearchEnv.Data[0].ID.String()

	// Create a parish-wide event as paroki admin to verify user-scoped event_list.
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/events", map[string]any{
		"title":   "Misa Paroki Minggu",
		"startAt": startAt.Add(48 * time.Hour).Format(time.RFC3339),
		"endAt":   endAt.Add(48 * time.Hour).Format(time.RFC3339),
	}, pAdminCookies, parokiID, nil))

	// 4. Outsider sees only parish-wide events in event_list (not non-member org events) and gets EVENT_FORBIDDEN on event_rsvp.
	outsiderCookies := s.loginCookies("outsider@paroki.org")
	outsiderSess := s.initMCPSession(outsiderCookies, parokiID)
	_, outsiderListBody := s.mcpPost(outsiderSess, outsiderCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      7,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_list",
			"arguments": map[string]any{},
		},
	})
	s.Contains(outsiderListBody, "Misa Paroki Minggu")
	s.NotContains(outsiderListBody, "Misa OMK")
	s.NotContains(outsiderListBody, "Rapat Internal OMK")

	_, outsiderRSVPBody := s.mcpPost(outsiderSess, outsiderCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      8,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_rsvp",
			"arguments": map[string]any{"eventId": privEventID, "status": "going"},
		},
	})
	s.Contains(outsiderRSVPBody, `"isError":true`)
	s.Contains(outsiderRSVPBody, "You do not have permission to perform this event action.")

	// 5. org:member submits RSVP via event_rsvp, views via event_get & event_list_rsvps.
	memberCookies := s.loginCookies("orgmember@paroki.org")
	memberSess := s.initMCPSession(memberCookies, parokiID)
	_, rsvpBody := s.mcpPost(memberSess, memberCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      9,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_rsvp",
			"arguments": map[string]any{"eventId": pubEventID, "status": "going", "note": "Hadir"},
		},
	})
	s.Contains(rsvpBody, "Hadir")

	_, getBody := s.mcpPost(memberSess, memberCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      10,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_get",
			"arguments": map[string]any{"eventId": pubEventID},
		},
	})
	s.Contains(getBody, "myRsvp")
	s.Contains(getBody, "rsvpSummary")

	_, listRSVPsBody := s.mcpPost(memberSess, memberCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      11,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_list_rsvps",
			"arguments": map[string]any{"eventId": pubEventID},
		},
	})
	s.Contains(listRSVPsBody, "OMK Member")
	s.Contains(listRSVPsBody, `"going":1`)

	// 6. org:admin cancels event via event_update; subsequent event_rsvp returns EVENT_RSVP_CLOSED.
	_, cancelBody := s.mcpPost(adminSess, orgAdminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      12,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_update",
			"arguments": map[string]any{"eventId": pubEventID, "status": "cancelled"},
		},
	})
	s.Contains(cancelBody, `"status":"cancelled"`)

	_, closedBody := s.mcpPost(memberSess, memberCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      13,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_rsvp",
			"arguments": map[string]any{"eventId": pubEventID, "status": "maybe"},
		},
	})
	s.Contains(closedBody, `"isError":true`)
	s.Contains(closedBody, "RSVP is closed for this event.")
}

func (s *EventMCPSuite) TestEventMCPTools_ParishEventAndTimezone() {
	s.loginCookies("super@paroki.org")
	superCookies := s.loginCookies("super@paroki.org")

	var keuEnv struct{ Data refdomain.KeuskupanResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/ref/keuskupan", refdomain.CreateKeuskupanRequest{
		Kode: 2,
		Slug: "kam",
		Nama: "Keuskupan Agung Makassar",
	}, superCookies, "", &keuEnv))

	var parEnv struct{ Data refdomain.ParokiResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/ref/paroki", refdomain.CreateParokiRequest{
		KeuskupanID: keuEnv.Data.ID,
		Kode:        2,
		Slug:        "p-kam-01",
		Nama:        "Paroki Hati Kudus",
	}, superCookies, "", &parEnv))
	parokiID := parEnv.Data.ID.String()

	var tenantEnv struct{ Data tenantdomain.TenantResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants", tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: keuEnv.Data.ID,
		ParokiID:    &parEnv.Data.ID,
		Timezone:    new("Asia/Makassar"),
	}, superCookies, "", &tenantEnv))
	tenantID := tenantEnv.Data.ID.String()

	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "padmin-tz@paroki.org", Name: "Paroki Admin", Role: "admin",
	}, superCookies, "", nil))
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "umat-tz@paroki.org", Name: "Umat Paroki", Role: "member",
	}, superCookies, "", nil))

	// Paroki admin creates a parish-level event with local wall-clock YYYY-MM-DDTHH:MM:SS (Asia/Makassar = +08:00).
	makassarLoc, err := time.LoadLocation("Asia/Makassar")
	s.Require().NoError(err)
	baseDay := time.Now().In(makassarLoc).AddDate(0, 0, 7)
	day1 := baseDay.Format("2006-01-02")
	day2 := baseDay.AddDate(0, 0, 1).Format("2006-01-02")

	padminCookies := s.loginCookies("padmin-tz@paroki.org")
	padminSess := s.initMCPSession(padminCookies, parokiID)

	_, createBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_create",
			"arguments": map[string]any{
				"title":   "Misa Pagi Paroki",
				"startAt": day1 + "T08:00:00",
				"endAt":   day1 + "T09:30:00",
			},
		},
	})
	s.Contains(createBody, "Misa Pagi Paroki")
	s.Contains(createBody, `"timezone":"Asia/Makassar"`)
	s.Contains(createBody, day1+"T08:00:00+08:00")
	s.Contains(createBody, day1+"T09:30:00+08:00")

	// Verify HTTP API stores UTC (08:00 WITA == 00:00 UTC).
	var evSearchEnv struct{ Data []event.Event }
	s.Equal(http.StatusOK, s.apiJSON(http.MethodPost, "/api/events/search", map[string]any{
		"filter": map[string]any{"parokiWideOnly": true},
	}, padminCookies, parokiID, &evSearchEnv))
	s.Require().Len(evSearchEnv.Data, 1)
	s.Nil(evSearchEnv.Data[0].OrgID)
	s.Equal(day1+"T00:00:00Z", evSearchEnv.Data[0].StartAt.UTC().Format(time.RFC3339))

	// Parish member RSVPs via MCP.
	umatCookies := s.loginCookies("umat-tz@paroki.org")
	umatSess := s.initMCPSession(umatCookies, parokiID)
	_, rsvpBody := s.mcpPost(umatSess, umatCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_rsvp",
			"arguments": map[string]any{"eventId": evSearchEnv.Data[0].ID.String(), "status": "going"},
		},
	})
	s.Contains(rsvpBody, `"status":"going"`)

	// MCP event_create, event_list, event_update with jenis.
	_, createJenisBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_create",
			"arguments": map[string]any{
				"title":   "Ibadat Sabda Paroki",
				"jenis":   "ibadat",
				"startAt": day2 + "T18:00:00",
				"endAt":   day2 + "T19:00:00",
			},
		},
	})
	s.Contains(createJenisBody, `"jenis":"ibadat"`)

	_, listJenisBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_list",
			"arguments": map[string]any{"jenis": "ibadat"},
		},
	})
	s.Contains(listJenisBody, "Ibadat Sabda Paroki")
	s.NotContains(listJenisBody, "Misa Pagi Paroki")

	var ibadatSearch struct{ Data []event.Event }
	s.Equal(http.StatusOK, s.apiJSON(http.MethodPost, "/api/events/search", map[string]any{
		"filter": map[string]any{"jenis": "ibadat"},
	}, padminCookies, parokiID, &ibadatSearch))
	s.Require().Len(ibadatSearch.Data, 1)

	_, clearJenisBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      5,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_update",
			"arguments": map[string]any{
				"eventId": ibadatSearch.Data[0].ID.String(),
				"jenis":   "",
			},
		},
	})
	s.NotContains(clearJenisBody, `"jenis":"ibadat"`)

	// MCP recurring event_create + event_list(seriesId) + event_update(applyTo=future).
	day3 := baseDay.AddDate(0, 0, 10).Format("2006-01-02")
	_, recCreateBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      6,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_create",
			"arguments": map[string]any{
				"title":   "Misa Mingguan MCP",
				"startAt": day3 + "T07:00:00",
				"endAt":   day3 + "T08:30:00",
				"recurrence": map[string]any{
					"freq":     "weekly",
					"interval": 1,
					"count":    3,
				},
			},
		},
	})
	s.Contains(recCreateBody, `"seriesCount":3`)

	var recSearch struct{ Data []event.Event }
	s.Equal(http.StatusOK, s.apiJSON(http.MethodPost, "/api/events/search", map[string]any{
		"q": "Misa Mingguan MCP",
	}, padminCookies, parokiID, &recSearch))
	s.Require().Len(recSearch.Data, 3)
	seriesID := recSearch.Data[0].SeriesID.String()

	_, recListBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      7,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_list",
			"arguments": map[string]any{"seriesId": seriesID},
		},
	})
	s.Contains(recListBody, seriesID)

	_, recUpdateBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      8,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_update",
			"arguments": map[string]any{
				"eventId": recSearch.Data[1].ID.String(),
				"title":   "Misa Mingguan MCP Sore",
				"applyTo": "future",
			},
		},
	})
	s.Contains(recUpdateBody, "Misa Mingguan MCP Sore")

	// MCP event_create, event_get, event_list(query matching note), event_update with coverUrl, locationUrl, note, attachments.
	day4 := baseDay.AddDate(0, 0, 14).Format("2006-01-02")
	_, richCreateBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      9,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_create",
			"arguments": map[string]any{
				"title":       "Rapat Liturgi MCP",
				"note":        "Agenda khusus evaluasi misa Natal",
				"locationUrl": "https://maps.example.com/paroki",
				"coverUrl":    "https://cdn.example.com/liturgi.jpg",
				"attachments": []map[string]any{
					{
						"type":    "pdf",
						"title":   "Tata Liturgi",
						"viewUrl": "https://cdn.example.com/tata.pdf",
					},
				},
				"startAt": day4 + "T19:00:00",
				"endAt":   day4 + "T21:00:00",
			},
		},
	})
	s.Contains(richCreateBody, `"locationUrl":"https://maps.example.com/paroki"`)
	s.Contains(richCreateBody, `"coverUrl":"https://cdn.example.com/liturgi.jpg"`)
	s.Contains(richCreateBody, `"note":"Agenda khusus evaluasi misa Natal"`)
	s.Contains(richCreateBody, `"Tata Liturgi"`)

	var richSearch struct{ Data []event.Event }
	s.Equal(http.StatusOK, s.apiJSON(http.MethodPost, "/api/events/search", map[string]any{
		"q": "evaluasi misa Natal",
	}, padminCookies, parokiID, &richSearch))
	s.Require().Len(richSearch.Data, 1)
	richID := richSearch.Data[0].ID.String()

	_, richGetBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      10,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_get",
			"arguments": map[string]any{"eventId": richID},
		},
	})
	s.Contains(richGetBody, `"note":"Agenda khusus evaluasi misa Natal"`)
	s.Contains(richGetBody, `"locationUrl":"https://maps.example.com/paroki"`)

	_, richUpdateBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      11,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_update",
			"arguments": map[string]any{
				"eventId":          richID,
				"clearCover":       true,
				"clearLocationUrl": true,
				"note":             "Notulensi final disetujui",
			},
		},
	})
	s.Contains(richUpdateBody, `"note":"Notulensi final disetujui"`)
	s.NotContains(richUpdateBody, "https://cdn.example.com/liturgi.jpg")
	s.NotContains(richUpdateBody, "https://maps.example.com/paroki")

	// MCP event_create with placeId, event_get returning place, and event_update with clearPlaceId.
	var createdPlace struct{ Data placedomain.PlaceResponse }
	lat, lng := -8.651234, 115.219876
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/places", placedomain.CreatePlaceRequest{
		Visibility: "public",
		Name:       "Kapel MCP",
		Latitude:   &lat,
		Longitude:  &lng,
	}, padminCookies, parokiID, &createdPlace))

	day5 := baseDay.AddDate(0, 0, 21).Format("2006-01-02")
	_, placeCreateBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      12,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_create",
			"arguments": map[string]any{
				"title":   "Ibadat Kapel MCP",
				"placeId": createdPlace.Data.ID.String(),
				"startAt": day5 + "T18:00:00",
				"endAt":   day5 + "T19:00:00",
			},
		},
	})
	s.Contains(placeCreateBody, `"placeId":"`+createdPlace.Data.ID.String()+`"`)
	s.Contains(placeCreateBody, `"location":"Kapel MCP"`)

	var placeSearch struct{ Data []event.Event }
	s.Equal(http.StatusOK, s.apiJSON(http.MethodPost, "/api/events/search", map[string]any{
		"q": "Ibadat Kapel MCP",
	}, padminCookies, parokiID, &placeSearch))
	s.Require().Len(placeSearch.Data, 1)
	placeEvID := placeSearch.Data[0].ID.String()

	_, placeGetBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      13,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "event_get",
			"arguments": map[string]any{"eventId": placeEvID},
		},
	})
	s.Contains(placeGetBody, `"name":"Kapel MCP"`)

	_, placeClearBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      14,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_update",
			"arguments": map[string]any{
				"eventId":      placeEvID,
				"clearPlaceId": true,
			},
		},
	})
	s.NotContains(placeClearBody, `"placeId"`)
	s.Contains(placeClearBody, `"location":"Kapel MCP"`)

	// MCP event_create with byWeekday/weekOfMonth and event_extend with date-only until.
	womFirst := 1
	count2 := 2
	_, nthCreateBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      15,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_create",
			"arguments": map[string]any{
				"title":   "Misa Jumat Pertama MCP",
				"jenis":   "misa",
				"startAt": "2030-05-01T18:00:00",
				"endAt":   "2030-05-01T19:30:00",
				"recurrence": map[string]any{
					"freq":        "monthly",
					"interval":    1,
					"weekOfMonth": womFirst,
					"byWeekday":   []string{"FR"},
					"count":       count2,
				},
			},
		},
	})
	s.Contains(nthCreateBody, `"recurrenceByWeekday":["FR"]`)
	s.Contains(nthCreateBody, `"recurrenceWeekOfMonth":1`)

	var nthSearch struct{ Data []event.Event }
	s.Equal(http.StatusOK, s.apiJSON(http.MethodPost, "/api/events/search", map[string]any{
		"q": "Misa Jumat Pertama MCP",
	}, padminCookies, parokiID, &nthSearch))
	s.Require().Len(nthSearch.Data, 2)

	_, extendBody := s.mcpPost(padminSess, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      16,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "event_extend",
			"arguments": map[string]any{
				"eventId": nthSearch.Data[0].ID.String(),
				"until":   "2030-08-31",
			},
		},
	})
	s.Contains(extendBody, `"addedCount":2`)
	s.Contains(extendBody, `"seriesCount":4`)
	s.Contains(extendBody, "2030-07-05T18:00:00+08:00")
	s.Contains(extendBody, "2030-08-02T18:00:00+08:00")
}
