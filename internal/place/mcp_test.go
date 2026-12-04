package place_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/app"
	"github.com/paroki/domus/internal/org"
	orgdomain "github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/place"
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

type PlaceMCPSuite struct {
	suite.Suite
	client       *ent.Client
	enforcer     *authz.Enforcer
	sender       *stubOTPSender
	userFeature  *user.Feature
	refFeature   *ref.Feature
	orgFeature   *org.Feature
	placeFeature *place.Feature
	fiberApp     *fiber.App
}

func TestPlaceMCPSuite(t *testing.T) {
	suite.Run(t, new(PlaceMCPSuite))
}

func (s *PlaceMCPSuite) SetupTest() {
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

	s.userFeature = user.New(s.client, s.enforcer, userCfg, slog.New(slog.DiscardHandler), user.WithOTPSender(s.sender))
	s.refFeature = ref.New(s.client, s.enforcer, s.userFeature)
	tenantFeature := tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)
	s.orgFeature = org.New(s.client, s.enforcer, s.userFeature, s.refFeature, orgCfg, org.WithTenant(tenantFeature))
	s.userFeature.SetInviteJoiner(s.orgFeature)
	s.placeFeature = place.New(s.client, s.enforcer, s.userFeature, s.orgFeature)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, tenantFeature, s.orgFeature, s.placeFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.fiberApp = app.GetFiber(app.Config{}, slog.New(slog.DiscardHandler), s.userFeature, s.refFeature, tenantFeature, s.orgFeature, s.placeFeature)
}

func (s *PlaceMCPSuite) loginCookies(email string) []*http.Cookie {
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

func (s *PlaceMCPSuite) apiJSON(method, path string, body any, cookies []*http.Cookie, parokiID string, out any) int {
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

func (s *PlaceMCPSuite) mcpPost(sessionID string, cookies []*http.Cookie, parokiID string, payload any) (*http.Response, string) {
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

func (s *PlaceMCPSuite) initMCPSession(cookies []*http.Cookie, parokiID string) string {
	resp, _ := s.mcpPost("", cookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "place-mcp-test", "version": "1.0.0"},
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

func parseMCPDataJSON(s *PlaceMCPSuite, body string) map[string]any {
	s.T().Helper()
	trimmed := strings.TrimSpace(body)
	if strings.HasPrefix(trimmed, "{") {
		var msg map[string]any
		s.Require().NoError(json.Unmarshal([]byte(trimmed), &msg))
		return msg
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "data: ") {
			var msg map[string]any
			s.Require().NoError(json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &msg))
			return msg
		}
	}
	s.FailNow("no JSON or SSE data: line in response", body)
	return nil
}

func (s *PlaceMCPSuite) TestPlaceMCP_ToolsAndRBAC() {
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

	var tenEnv struct{ Data tenantdomain.TenantResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants", tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: dioEnv.Data.ID,
		ParokiID:    &parEnv.Data.ID,
	}, superCookies, "", &tenEnv))

	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, fmt.Sprintf("/api/tenant/tenants/%s/members", tenEnv.Data.ID), tenantdomain.AddTenantMemberRequest{
		Email: "padmin@paroki.org",
		Name:  "Paroki Admin",
		Role:  "admin",
	}, superCookies, "", nil))

	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, fmt.Sprintf("/api/tenant/tenants/%s/members", tenEnv.Data.ID), tenantdomain.AddTenantMemberRequest{
		Email: "outsider@paroki.org",
		Name:  "Outsider",
		Role:  "member",
	}, superCookies, "", nil))

	padminCookies := s.loginCookies("padmin@paroki.org")
	var orgEnv struct {
		Data orgdomain.OrganizationResponse
	}
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/orgs", orgdomain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "omk",
		Name:              "OMK",
		InitialAdminEmail: "orgadmin@paroki.org",
		InitialAdminName:  "OMK Admin",
	}, padminCookies, parokiID, &orgEnv))
	orgID := orgEnv.Data.ID.String()

	orgAdminCookies := s.loginCookies("orgadmin@paroki.org")
	outsiderCookies := s.loginCookies("outsider@paroki.org")

	// Verify tool discovery: 4 place_* tools, no place_delete.
	padminSession := s.initMCPSession(padminCookies, parokiID)
	listResp, listBody := s.mcpPost(padminSession, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
	})
	s.Equal(http.StatusOK, listResp.StatusCode)
	toolsMsg := parseMCPDataJSON(s, listBody)
	tools := toolsMsg["result"].(map[string]any)["tools"].([]any)
	toolNames := make(map[string]bool)
	for _, t := range tools {
		toolNames[t.(map[string]any)["name"].(string)] = true
	}
	s.True(toolNames["place_list"])
	s.True(toolNames["place_get"])
	s.True(toolNames["place_create"])
	s.True(toolNames["place_update"])
	s.False(toolNames["place_delete"])

	// RequireTenant: user with no active paroki tenant fails.
	_, err := s.userFeature.EnsureUser(context.Background(), "notenant@paroki.org", "No Tenant", "", "email", "notenant@paroki.org")
	s.Require().NoError(err)
	noTenantCookies := s.loginCookies("notenant@paroki.org")
	noTenantSession := s.initMCPSession(noTenantCookies, "")
	_, noTenantBody := s.mcpPost(noTenantSession, noTenantCookies, "", map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "place_list",
			"arguments": map[string]any{},
		},
	})
	noTenantRes := parseMCPDataJSON(s, noTenantBody)["result"].(map[string]any)
	s.Equal(true, noTenantRes["isError"])

	// Paroki admin creates parish-wide place via place_create.
	_, createBody := s.mcpPost(padminSession, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "place_create",
			"arguments": map[string]any{
				"name": "Aula Paroki",
			},
		},
	})
	createRes := parseMCPDataJSON(s, createBody)["result"].(map[string]any)
	s.NotEqual(true, createRes["isError"])
	parishPlaceID := createRes["structuredContent"].(map[string]any)["place"].(map[string]any)["id"].(string)

	// Org admin creates private org place via place_create.
	orgAdminSession := s.initMCPSession(orgAdminCookies, parokiID)
	_, orgCreateBody := s.mcpPost(orgAdminSession, orgAdminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      5,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "place_create",
			"arguments": map[string]any{
				"orgId":      orgID,
				"visibility": "private",
				"name":       "Sekretariat OMK",
			},
		},
	})
	orgCreateRes := parseMCPDataJSON(s, orgCreateBody)["result"].(map[string]any)
	s.NotEqual(true, orgCreateRes["isError"])
	orgPlaceID := orgCreateRes["structuredContent"].(map[string]any)["place"].(map[string]any)["id"].(string)

	// Outsider place_list (UserScope: true) sees parish-wide place only, NOT org private place.
	outsiderSession := s.initMCPSession(outsiderCookies, parokiID)
	_, outsiderListBody := s.mcpPost(outsiderSession, outsiderCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      6,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "place_list",
			"arguments": map[string]any{},
		},
	})
	outsiderListRes := parseMCPDataJSON(s, outsiderListBody)["result"].(map[string]any)
	places := outsiderListRes["structuredContent"].(map[string]any)["places"].([]any)
	s.Len(places, 1)
	s.Equal(parishPlaceID, places[0].(map[string]any)["id"])

	// Outsider place_get on private org place fails.
	_, outsiderGetBody := s.mcpPost(outsiderSession, outsiderCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      7,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "place_get",
			"arguments": map[string]any{"id": orgPlaceID},
		},
	})
	outsiderGetRes := parseMCPDataJSON(s, outsiderGetBody)["result"].(map[string]any)
	s.Equal(true, outsiderGetRes["isError"])

	// Paroki admin updates parish-wide place via place_update.
	_, updateBody := s.mcpPost(padminSession, padminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      8,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "place_update",
			"arguments": map[string]any{
				"id":           parishPlaceID,
				"name":         "Aula Paroki Baru",
				"radiusMeters": 250,
			},
		},
	})
	updateRes := parseMCPDataJSON(s, updateBody)["result"].(map[string]any)
	s.NotEqual(true, updateRes["isError"])
	updatedPlace := updateRes["structuredContent"].(map[string]any)["place"].(map[string]any)
	s.Equal("Aula Paroki Baru", updatedPlace["name"])
	s.Equal(float64(250), updatedPlace["radiusMeters"])

	// Org admin update public -> private triggers PLACE_IN_USE when EventInUseChecker returns true.
	s.placeFeature.SetEventInUseChecker(func(_ context.Context, _, _ uuid.UUID) (bool, error) {
		return true, nil
	})
	_, pubCreateBody := s.mcpPost(orgAdminSession, orgAdminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      9,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "place_create",
			"arguments": map[string]any{
				"orgId":      orgID,
				"visibility": "public",
				"name":       "Lapangan OMK",
			},
		},
	})
	pubPlaceID := parseMCPDataJSON(s, pubCreateBody)["result"].(map[string]any)["structuredContent"].(map[string]any)["place"].(map[string]any)["id"].(string)

	_, downgradeBody := s.mcpPost(orgAdminSession, orgAdminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      10,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "place_update",
			"arguments": map[string]any{
				"id":         pubPlaceID,
				"visibility": "private",
			},
		},
	})
	downgradeRes := parseMCPDataJSON(s, downgradeBody)["result"].(map[string]any)
	s.Equal(true, downgradeRes["isError"])
}
