package liturgi_test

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
	"github.com/paroki/domus/internal/cantus"
	cantusdomain "github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/liturgi"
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

type LiturgiMCPSuite struct {
	suite.Suite
	client         *ent.Client
	enforcer       *authz.Enforcer
	sender         *stubOTPSender
	userFeature    *user.Feature
	refFeature     *ref.Feature
	orgFeature     *org.Feature
	cantusFeature  *cantus.Feature
	eventFeature   *event.Feature
	liturgiFeature *liturgi.Feature
	fiberApp       *fiber.App
}

func TestLiturgiMCPSuite(t *testing.T) {
	suite.Run(t, new(LiturgiMCPSuite))
}

func (s *LiturgiMCPSuite) SetupTest() {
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
	tenantFeature := tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)
	s.orgFeature = org.New(s.client, s.enforcer, s.userFeature, s.refFeature, orgCfg, org.WithTenant(tenantFeature))
	s.userFeature.SetInviteJoiner(s.orgFeature)
	s.cantusFeature = cantus.New(s.client, s.enforcer, s.userFeature, s.orgFeature)
	s.eventFeature = event.New(s.client, s.enforcer, s.userFeature, s.orgFeature, eventCfg, event.WithRef(s.refFeature), event.WithTenant(tenantFeature))
	s.liturgiFeature = liturgi.New(s.client, s.enforcer, s.userFeature, s.orgFeature, s.eventFeature, liturgi.WithCantus(s.cantusFeature), liturgi.WithRef(s.refFeature), liturgi.WithTenant(tenantFeature))
	s.cantusFeature.SetInUseChecker(s.liturgiFeature.IsCantusInUse)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, tenantFeature, s.orgFeature, s.cantusFeature, s.eventFeature, s.liturgiFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.fiberApp = app.GetFiber(app.Config{}, slog.New(slog.DiscardHandler), s.userFeature, s.refFeature, tenantFeature, s.orgFeature, s.cantusFeature, s.eventFeature, s.liturgiFeature)
}

func (s *LiturgiMCPSuite) loginCookies(email string) []*http.Cookie {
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

func (s *LiturgiMCPSuite) apiJSON(method, path string, body any, cookies []*http.Cookie, parokiID string, out any) int {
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

func (s *LiturgiMCPSuite) mcpPost(sessionID string, cookies []*http.Cookie, parokiID string, payload any) (*http.Response, string) {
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

func (s *LiturgiMCPSuite) initMCPSession(cookies []*http.Cookie, parokiID string) string {
	resp, _ := s.mcpPost("", cookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "liturgi-mcp-test", "version": "1.0.0"},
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

func (s *LiturgiMCPSuite) callTool(sessionID string, cookies []*http.Cookie, parokiID string, id int, name string, args map[string]any, out any) {
	s.T().Helper()
	resp, raw := s.mcpPost(sessionID, cookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      name,
			"arguments": args,
		},
	})
	s.Require().Equal(http.StatusOK, resp.StatusCode, raw)
	var rpc struct {
		Result struct {
			IsError           bool            `json:"isError"`
			StructuredContent json.RawMessage `json:"structuredContent"`
			Content           []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	s.Require().NoError(json.Unmarshal([]byte(raw), &rpc), raw)
	s.Require().False(rpc.Result.IsError, raw)
	if out != nil {
		if len(rpc.Result.StructuredContent) > 0 {
			s.Require().NoError(json.Unmarshal(rpc.Result.StructuredContent, out), string(rpc.Result.StructuredContent))
		} else if len(rpc.Result.Content) > 0 {
			s.Require().NoError(json.Unmarshal([]byte(rpc.Result.Content[0].Text), out), rpc.Result.Content[0].Text)
		}
	}
}

func (s *LiturgiMCPSuite) TestLiturgiMCP_All9ToolsAndTimezoneNormalization() {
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
		Timezone:    new("Asia/Jakarta"),
	}, superCookies, "", &tenantEnv))
	tenantID := tenantEnv.Data.ID.String()

	var adminMemberEnv struct {
		Data tenantdomain.TenantMemberResponse
	}
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "padmin@paroki.org",
		Name:  "Paroki Admin",
		Role:  "admin",
	}, superCookies, "", &adminMemberEnv))

	var lektorEnv struct {
		Data tenantdomain.TenantMemberResponse
	}
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "lektor@paroki.org",
		Name:  "Lektor Satu",
		Role:  "member",
	}, superCookies, "", &lektorEnv))

	var subEnv struct {
		Data tenantdomain.TenantMemberResponse
	}
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "sub@paroki.org",
		Name:  "Lektor Pengganti",
		Role:  "member",
	}, superCookies, "", &subEnv))

	ctx := context.Background()
	s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(adminMemberEnv.Data.UserID), cantus.RoleAdmin, authz.DomainGlobal))
	adminCookies := s.loginCookies("padmin@paroki.org")

	var orgEnv struct {
		Data orgdomain.OrganizationResponse
	}
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/orgs", orgdomain.CreateOrganizationRequest{
		Code:              1,
		Slug:              "kor-katedral",
		Name:              "Paduan Suara Katedral",
		Jenis:             "komunitas",
		InitialAdminEmail: "koradmin@paroki.org",
		InitialAdminName:  "Kor Admin",
	}, adminCookies, parokiID, &orgEnv))

	// Create a Cantus entry for liturgi_set_lagu cantusId auto-fill.

	var cantusEnv struct{ Data cantusdomain.CantusResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/cantus", cantusdomain.CreateCantusRequest{
		Slug:      "ps-565-datanglah",
		Jenis:     "lagu",
		Judul:     "Datanglah Ya Roh Pencipta",
		Sumber:    new("Puji Syukur"),
		Nomor:     new("565"),
		NadaDasar: new("D"),
	}, adminCookies, "", &cantusEnv))

	adminSession := s.initMCPSession(adminCookies, parokiID)

	// 2. liturgi_create_misa (wall-clock in Asia/Jakarta -> +07:00)
	var sched liturgi.MCPLiturgiJadwal
	s.callTool(adminSession, adminCookies, parokiID, 11, "liturgi_create_misa", map[string]any{
		"title":   "Misa Minggu Pagi",
		"startAt": "2030-07-07T08:00:00",
		"endAt":   "2030-07-07T09:30:00",
	}, &sched)
	s.Equal("Asia/Jakarta", sched.Timezone)
	s.Equal("2030-07-07T08:00:00+07:00", sched.StartAt)

	// 3. liturgi_update_misa
	var updatedSched liturgi.MCPLiturgiJadwal
	s.callTool(adminSession, adminCookies, parokiID, 12, "liturgi_update_misa", map[string]any{
		"eventId": sched.ID,
		"title":   "Misa Minggu Pagi II",
	}, &updatedSched)
	s.Equal("Misa Minggu Pagi II", updatedSched.Title)

	// 4. liturgi_list_misa
	var listOut liturgi.LiturgiListJadwalOutput
	s.callTool(adminSession, adminCookies, parokiID, 13, "liturgi_list_misa", map[string]any{
		"query": "Pagi II",
	}, &listOut)
	s.Require().Len(listOut.Schedules, 1)
	s.Equal(sched.ID, listOut.Schedules[0].ID)

	// 5. liturgi_set_petugas (set create)
	var petOut liturgi.MCPLiturgiPetugas
	s.callTool(adminSession, adminCookies, parokiID, 14, "liturgi_set_petugas", map[string]any{
		"action":  "set",
		"eventId": sched.ID,
		"role":    "lektor",
		"userId":  lektorEnv.Data.UserID.String(),
	}, &petOut)
	s.Equal("Lektor Satu", petOut.Name)

	// 6. liturgi_respond_tugas (lektor declines with substitute)
	lektorCookies := s.loginCookies("lektor@paroki.org")
	lektorSession := s.initMCPSession(lektorCookies, parokiID)
	var respOut liturgi.MCPLiturgiPetugas
	s.callTool(lektorSession, lektorCookies, parokiID, 15, "liturgi_respond_tugas", map[string]any{
		"eventId":          sched.ID,
		"petugasId":        petOut.ID,
		"status":           "declined",
		"substituteUserId": subEnv.Data.UserID.String(),
	}, &respOut)
	s.Equal("declined", respOut.Status)
	s.Require().NotNil(respOut.SubstituteName)
	s.Equal("Lektor Pengganti", *respOut.SubstituteName)

	// 7. liturgi_approve_pengganti
	var appOut liturgi.MCPLiturgiPetugas
	s.callTool(adminSession, adminCookies, parokiID, 16, "liturgi_approve_pengganti", map[string]any{
		"eventId":       sched.ID,
		"petugasId":     petOut.ID,
		"markConfirmed": true,
	}, &appOut)
	s.Equal("confirmed", appOut.Status)
	s.Equal("Lektor Pengganti", appOut.Name)

	// 8. liturgi_set_lagu (set with cantusId auto-fill)
	var laguOut liturgi.MCPLiturgiLagu
	s.callTool(adminSession, adminCookies, parokiID, 17, "liturgi_set_lagu", map[string]any{
		"action":   "set",
		"eventId":  sched.ID,
		"bagian":   "pembuka",
		"cantusId": cantusEnv.Data.ID.String(),
	}, &laguOut)
	s.Equal("Datanglah Ya Roh Pencipta", laguOut.Judul)

	// 8b. liturgi_set_lagu supports pater-noster and custom section names
	var paterOut liturgi.MCPLiturgiLagu
	s.callTool(adminSession, adminCookies, parokiID, 1701, "liturgi_set_lagu", map[string]any{
		"action":  "set",
		"eventId": sched.ID,
		"bagian":  "pater-noster",
		"judul":   "Bapa Kami (Putut)",
	}, &paterOut)
	s.Equal("pater-noster", paterOut.Bagian)

	var customOut liturgi.MCPLiturgiLagu
	s.callTool(adminSession, adminCookies, parokiID, 1702, "liturgi_set_lagu", map[string]any{
		"action":  "set",
		"eventId": sched.ID,
		"bagian":  "Malam Kudus",
		"judul":   "Malam Kudus",
	}, &customOut)
	s.Equal("Malam Kudus", customOut.Bagian)

	// 8c. liturgi_set_lagu batch mode via items[] (create, custom section, and partial error reporting)
	var batchOut liturgi.LiturgiSetLaguBatchOutput
	s.callTool(adminSession, adminCookies, parokiID, 1703, "liturgi_set_lagu", map[string]any{
		"eventId": sched.ID,
		"items": []map[string]any{
			{
				"bagian": "penutup",
				"judul":  "Hai Dunia Gembiralah",
				"urutan": 12,
			},
			{
				"bagian": "   ",
				"judul":  "Invalid Bagian",
			},
		},
	}, &batchOut)
	s.Equal(1, batchOut.Succeeded)
	s.Equal(1, batchOut.Failed)
	s.Require().Len(batchOut.Results, 2)
	s.Require().NotNil(batchOut.Results[0].Lagu)
	s.Equal("penutup", batchOut.Results[0].Lagu.Bagian)
	s.NotEmpty(batchOut.Results[1].Error)

	// Verify populated petugas & lagu via liturgi_list_misa
	var getOut liturgi.LiturgiListJadwalOutput
	s.callTool(adminSession, adminCookies, parokiID, 18, "liturgi_list_misa", map[string]any{
		"query": "Pagi II",
	}, &getOut)
	s.Require().Len(getOut.Schedules, 1)
	s.Require().Len(getOut.Schedules[0].Petugas, 1)
	s.Require().Len(getOut.Schedules[0].Lagu, 4)

	// Remove lagu & petugas via action="remove"
	var delOut liturgi.LiturgiDeleteOutput
	s.callTool(adminSession, adminCookies, parokiID, 19, "liturgi_set_lagu", map[string]any{
		"action":  "remove",
		"eventId": sched.ID,
		"laguId":  laguOut.ID,
	}, &delOut)
	s.True(delOut.Deleted)

	s.callTool(adminSession, adminCookies, parokiID, 20, "liturgi_set_petugas", map[string]any{
		"action":    "remove",
		"eventId":   sched.ID,
		"petugasId": petOut.ID,
	}, &delOut)
	s.True(delOut.Deleted)
}

func (s *LiturgiMCPSuite) TestLiturgiMCP_ListTugasAndRespondTugasSubstitute() {
	superCookies := s.loginCookies("super@paroki.org")

	var dioEnv struct{ Data refdomain.KeuskupanResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/ref/keuskupan", refdomain.CreateKeuskupanRequest{
		Kode: 2,
		Slug: "kaj-tugas",
		Nama: "Keuskupan Agung Jakarta",
	}, superCookies, "", &dioEnv))

	var parEnv struct{ Data refdomain.ParokiResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/ref/paroki", refdomain.CreateParokiRequest{
		KeuskupanID: dioEnv.Data.ID,
		Kode:        2,
		Slug:        "p-kaj-02",
		Nama:        "Paroki Blok B",
	}, superCookies, "", &parEnv))
	parokiID := parEnv.Data.ID.String()

	var tenantEnv struct{ Data tenantdomain.TenantResponse }
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants", tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: dioEnv.Data.ID,
		ParokiID:    &parEnv.Data.ID,
		Timezone:    new("Asia/Jakarta"),
	}, superCookies, "", &tenantEnv))
	tenantID := tenantEnv.Data.ID.String()

	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "padmin2@paroki.org",
		Name:  "Paroki Admin 2",
		Role:  "admin",
	}, superCookies, "", nil))

	var lektorEnv struct {
		Data tenantdomain.TenantMemberResponse
	}
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "lektor2@paroki.org",
		Name:  "Lektor Dua",
		Role:  "member",
	}, superCookies, "", &lektorEnv))

	var subEnv struct {
		Data tenantdomain.TenantMemberResponse
	}
	s.Equal(http.StatusCreated, s.apiJSON(http.MethodPost, "/api/tenant/tenants/"+tenantID+"/members", tenantdomain.AddTenantMemberRequest{
		Email: "sub2@paroki.org",
		Name:  "Pengganti Dua",
		Role:  "member",
	}, superCookies, "", &subEnv))

	adminCookies := s.loginCookies("padmin2@paroki.org")
	adminSession := s.initMCPSession(adminCookies, parokiID)

	lektorCookies := s.loginCookies("lektor2@paroki.org")
	lektorSession := s.initMCPSession(lektorCookies, parokiID)

	subCookies := s.loginCookies("sub2@paroki.org")
	subSession := s.initMCPSession(subCookies, parokiID)

	// 1. Verify tools/list contract: liturgi_list_tugas & liturgi_respond_tugas present, liturgi_respond_petugas removed, assignedToMe omitted from liturgi_list_misa.
	listResp, listRaw := s.mcpPost(adminSession, adminCookies, parokiID, map[string]any{
		"jsonrpc": "2.0",
		"id":      100,
		"method":  "tools/list",
	})
	s.Require().Equal(http.StatusOK, listResp.StatusCode, listRaw)
	var toolsList struct {
		Result struct {
			Tools []struct {
				Name        string `json:"name"`
				InputSchema struct {
					Properties map[string]any `json:"properties"`
				} `json:"inputSchema"`
			} `json:"tools"`
		} `json:"result"`
	}
	s.Require().NoError(json.Unmarshal([]byte(listRaw), &toolsList), listRaw)

	toolMap := make(map[string]map[string]any)
	for _, t := range toolsList.Result.Tools {
		toolMap[t.Name] = t.InputSchema.Properties
	}
	s.Contains(toolMap, "liturgi_list_tugas")
	s.Contains(toolMap, "liturgi_respond_tugas")
	s.NotContains(toolMap, "liturgi_respond_petugas")
	s.NotContains(toolMap["liturgi_list_misa"], "assignedToMe")

	// Seed a past, cancelled, and future Mass schedule.
	now := time.Now().UTC()
	createMisa := func(title string, start, end time.Time) liturgi.MCPLiturgiJadwal {
		var out liturgi.MCPLiturgiJadwal
		s.callTool(adminSession, adminCookies, parokiID, 101, "liturgi_create_misa", map[string]any{
			"title":   title,
			"startAt": start.Format(time.RFC3339),
			"endAt":   end.Format(time.RFC3339),
		}, &out)
		return out
	}

	past := createMisa("Misa Lampau", now.Add(-48*time.Hour), now.Add(-47*time.Hour))
	cancelled := createMisa("Misa Dibatalkan", now.Add(24*time.Hour), now.Add(25*time.Hour))
	future := createMisa("Misa Minggu Depan", now.Add(72*time.Hour), now.Add(73*time.Hour))

	s.callTool(adminSession, adminCookies, parokiID, 102, "liturgi_update_misa", map[string]any{
		"eventId": cancelled.ID,
		"status":  "cancelled",
	}, nil)

	lektorID := lektorEnv.Data.UserID.String()
	subID := subEnv.Data.UserID.String()

	// Assign lektor to past, cancelled, and future; also assign sub as mazmur on future (unrelated to lektor).
	for _, evID := range []string{past.ID, cancelled.ID, future.ID} {
		s.callTool(adminSession, adminCookies, parokiID, 103, "liturgi_set_petugas", map[string]any{
			"action":  "set",
			"eventId": evID,
			"role":    "lektor",
			"userId":  lektorID,
		}, nil)
	}
	s.callTool(adminSession, adminCookies, parokiID, 104, "liturgi_set_petugas", map[string]any{
		"action":  "set",
		"eventId": future.ID,
		"role":    "mazmur",
		"userId":  subID,
	}, nil)

	// 2. liturgi_list_tugas for lektor: defaults from=now, eventStatus="scheduled", omits lagu & unrelated petugas.
	var tugasRaw map[string]any
	s.callTool(lektorSession, lektorCookies, parokiID, 105, "liturgi_list_tugas", map[string]any{
		"limit": 100,
	}, &tugasRaw)
	tugasSlice, ok := tugasRaw["tugas"].([]any)
	s.Require().True(ok)
	s.Require().Len(tugasSlice, 1)
	firstMap := tugasSlice[0].(map[string]any)
	s.NotContains(firstMap, "lagu")
	s.NotContains(firstMap, "petugas")
	s.Equal(future.ID, firstMap["eventId"])
	s.Equal("lektor", firstMap["role"])
	s.Equal(true, firstMap["canRespond"])
	petugasID := firstMap["petugasId"].(string)

	// 3. Lektor declines proposing subID, then subID confirms via liturgi_respond_tugas and is promoted.
	s.callTool(lektorSession, lektorCookies, parokiID, 106, "liturgi_respond_tugas", map[string]any{
		"eventId":          future.ID,
		"petugasId":        petugasID,
		"status":           "declined",
		"substituteUserId": subID,
	}, nil)

	var promoted liturgi.MCPLiturgiPetugas
	s.callTool(subSession, subCookies, parokiID, 107, "liturgi_respond_tugas", map[string]any{
		"eventId":   future.ID,
		"petugasId": petugasID,
		"status":    "confirmed",
	}, &promoted)
	s.Equal("confirmed", promoted.Status)
	s.Require().NotNil(promoted.UserID)
	s.Equal(subID, *promoted.UserID)
	s.Nil(promoted.SubstituteUserID)
}
