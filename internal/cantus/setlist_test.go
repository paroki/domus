package cantus_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/app"
	"github.com/paroki/domus/internal/cantus"
	"github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/org"
	orgdomain "github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/mcpx"
	"github.com/paroki/domus/internal/ref"
	refdomain "github.com/paroki/domus/internal/ref/domain"
	"github.com/paroki/domus/internal/tenant"
	tenantdomain "github.com/paroki/domus/internal/tenant/domain"
	"github.com/paroki/domus/internal/user"
	userdomain "github.com/paroki/domus/internal/user/domain"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/suite"
)

type stubSetlistOTPSender struct {
	lastCode string
}

func (s *stubSetlistOTPSender) SendOTP(_ context.Context, _, _, code string) error {
	s.lastCode = code
	return nil
}

type CantusSetlistSuite struct {
	testutil.ApiTestSuite[any]
	client        *ent.Client
	enforcer      *authz.Enforcer
	sender        *stubSetlistOTPSender
	userFeature   *user.Feature
	refFeature    *ref.Feature
	tenantFeature *tenant.Feature
	orgFeature    *org.Feature
	cantusFeature *cantus.Feature
	musicLeaders  map[uuid.UUID]bool
	inUseSetlists map[uuid.UUID]bool
}

func TestCantusSetlistSuite(t *testing.T) {
	suite.Run(t, new(CantusSetlistSuite))
}

func (s *CantusSetlistSuite) SetupTest() {
	s.ApiTestSuite.SetupTest()
	s.client = testutil.NewEntClient(s.T())
	enforcer, err := authz.NewEnforcer(s.client)
	s.Require().NoError(err)
	s.enforcer = enforcer
	s.sender = &stubSetlistOTPSender{}
	s.musicLeaders = make(map[uuid.UUID]bool)
	s.inUseSetlists = make(map[uuid.UUID]bool)

	userCfg := user.Config{
		SuperAdminEmail: "super-setlist@paroki.org",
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
	s.tenantFeature = tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)
	s.orgFeature = org.New(s.client, s.enforcer, s.userFeature, s.refFeature, orgCfg, org.WithTenant(s.tenantFeature))
	s.userFeature.SetInviteJoiner(s.orgFeature)
	s.cantusFeature = cantus.New(s.client, s.enforcer, s.userFeature, s.orgFeature)
	s.cantusFeature.SetMusicLeaderChecker(func(_ context.Context, p authx.Principal) (bool, error) {
		return s.musicLeaders[p.UserID], nil
	})
	s.cantusFeature.SetSetlistInUseChecker(func(_ context.Context, _, setlistID uuid.UUID) (bool, error) {
		return s.inUseSetlists[setlistID], nil
	})

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.cantusFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.WithFeatures(s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.cantusFeature)
}

func (s *CantusSetlistSuite) loginViaOTP(email string) {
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

type setlistFixture struct {
	paroki1ID     uuid.UUID
	paroki2ID     uuid.UUID
	korOrgID      uuid.UUID
	otherOrgID    uuid.UUID
	parokiAdmin   string
	cantusAdmin   string
	orgAdmin      string
	musicLeader   string
	regularUser   string
	pubCantusID   uuid.UUID
	draftCantusID uuid.UUID
}

func (s *CantusSetlistSuite) seedFixture() setlistFixture {
	ctx := context.Background()
	s.loginViaOTP("super-setlist@paroki.org")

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
		Nama:        "Paroki St. Yakobus",
	})
	s.Created()
	paroki1ID := testutil.DecodeAs[refdomain.ParokiResponse](s).Data.ID

	s.Request("/api/ref/paroki", http.MethodPost, refdomain.CreateParokiRequest{
		KeuskupanID: keuskupanID,
		Kode:        2,
		Slug:        "p-setlist-02",
		Nama:        "Paroki St. Paulus",
	})
	s.Created()
	paroki2ID := testutil.DecodeAs[refdomain.ParokiResponse](s).Data.ID

	s.Request("/api/tenant/tenants", http.MethodPost, tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: keuskupanID,
		ParokiID:    &paroki1ID,
	})
	s.Created()
	tenant1ID := testutil.DecodeAs[tenantdomain.TenantResponse](s).Data.ID

	s.Request("/api/tenant/tenants", http.MethodPost, tenantdomain.CreateTenantRequest{
		ScopeType:   "paroki",
		KeuskupanID: keuskupanID,
		ParokiID:    &paroki2ID,
	})
	s.Created()
	tenant2ID := testutil.DecodeAs[tenantdomain.TenantResponse](s).Data.ID

	parokiAdminEmail := "paroki-admin@paroki.org"
	cantusAdminEmail := "cantus-admin@paroki.org"
	orgAdminEmail := "org-admin@paroki.org"
	musicLeaderEmail := "music-leader@paroki.org"
	memberEmail := "member@paroki.org"

	for _, email := range []string{parokiAdminEmail, cantusAdminEmail, orgAdminEmail, musicLeaderEmail, memberEmail} {
		_, err := s.userFeature.EnsureUser(ctx, email, email, "", "email", email)
		s.Require().NoError(err)
	}

	addMember := func(tid uuid.UUID, email, role string) {
		s.Request(fmt.Sprintf("/api/tenant/tenants/%s/members", tid), http.MethodPost, tenantdomain.AddTenantMemberRequest{
			Email: email,
			Name:  email,
			Role:  role,
		})
		s.Created()
	}
	addMember(tenant1ID, parokiAdminEmail, "admin")
	addMember(tenant1ID, cantusAdminEmail, "member")
	addMember(tenant1ID, orgAdminEmail, "member")
	addMember(tenant1ID, musicLeaderEmail, "member")
	addMember(tenant1ID, memberEmail, "member")

	cantusAdminUser, err := s.client.User.Query().All(ctx)
	s.Require().NoError(err)
	for _, u := range cantusAdminUser {
		switch u.Email {
		case cantusAdminEmail:
			s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(u.ID), cantus.RoleAdmin, authz.DomainGlobal))
		case musicLeaderEmail:
			s.musicLeaders[u.ID] = true
		}
	}

	// Create org in paroki1
	s.loginViaOTP(parokiAdminEmail)
	s.SetHeader("X-Paroki-Id", paroki1ID.String())
	s.Request("/api/orgs", http.MethodPost, orgdomain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "koor-sisilia",
		Name:              "Koor St. Sisilia",
		InitialAdminEmail: orgAdminEmail,
		InitialAdminName:  "Org Admin",
	})
	s.Created()
	korOrgID := testutil.DecodeAs[orgdomain.OrganizationResponse](s).Data.ID

	// Create org in paroki2
	s.loginViaOTP("super-setlist@paroki.org")
	addMember(tenant2ID, parokiAdminEmail, "admin")
	s.loginViaOTP(parokiAdminEmail)
	s.SetHeader("X-Paroki-Id", paroki2ID.String())
	s.Request("/api/orgs", http.MethodPost, orgdomain.CreateOrganizationRequest{
		Jenis:             "komunitas",
		Code:              1,
		Slug:              "koor-paulus",
		Name:              "Koor Paulus",
		InitialAdminEmail: parokiAdminEmail,
		InitialAdminName:  "Paroki Admin",
	})
	s.Created()
	otherOrgID := testutil.DecodeAs[orgdomain.OrganizationResponse](s).Data.ID

	// Switch back to paroki1
	s.SetHeader("X-Paroki-Id", paroki1ID.String())

	// Create published and draft cantus songs as cantusAdmin
	s.loginViaOTP(cantusAdminEmail)
	sumber := "PS"
	nomor := "PS-319"
	nada := "1=D"
	lirik := "Bait 1: Datanglah ya Tuhan"
	s.Request("/api/cantus", http.MethodPost, domain.CreateCantusRequest{
		Slug:      "ps-319-datanglah",
		Jenis:     "lagu",
		Sumber:    &sumber,
		Nomor:     &nomor,
		Judul:     "Datanglah Ya Tuhan",
		NadaDasar: &nada,
		Lirik:     &lirik,
		Meta:      map[string]any{"refrain": "Datanglah"},
	})
	s.Created()
	pubCantusID := testutil.DecodeAs[domain.CantusResponse](s).Data.ID

	draftStatus := "draft"
	draftLirik := "Draft secret lyrics"
	s.Request("/api/cantus", http.MethodPost, domain.CreateCantusRequest{
		Slug:   "draft-song",
		Jenis:  "lagu",
		Judul:  "Draft Song",
		Lirik:  &draftLirik,
		Status: &draftStatus,
	})
	s.Created()
	draftCantusID := testutil.DecodeAs[domain.CantusResponse](s).Data.ID

	return setlistFixture{
		paroki1ID:     paroki1ID,
		paroki2ID:     paroki2ID,
		korOrgID:      korOrgID,
		otherOrgID:    otherOrgID,
		parokiAdmin:   parokiAdminEmail,
		cantusAdmin:   cantusAdminEmail,
		orgAdmin:      orgAdminEmail,
		musicLeader:   musicLeaderEmail,
		regularUser:   memberEmail,
		pubCantusID:   pubCantusID,
		draftCantusID: draftCantusID,
	}
}

func (s *CantusSetlistSuite) TestHybridTenancyAndAuthzMatrix() {
	fx := s.seedFixture()

	// User without paroki membership and without X-Paroki-Id gets 400 TENANT_REQUIRED on /cantus/setlists/search
	noTenantEmail := "notenant@paroki.org"
	_, err := s.userFeature.EnsureUser(context.Background(), noTenantEmail, "No Tenant", "", "email", noTenantEmail)
	s.Require().NoError(err)
	delete(s.Headers, "X-Paroki-Id")
	s.loginViaOTP(noTenantEmail)
	s.Request("/api/cantus/setlists/search", http.MethodPost, domain.SearchCantusSetlistRequest{})
	s.BadRequest()
	errResp := s.GetErrorResponse()
	s.Equal("TENANT_REQUIRED", errResp.Error.Code)

	// Catalog remains tenant-free
	s.Request("/api/cantus/search", http.MethodPost, domain.SearchCantusRequest{})
	s.OK()

	// Restore active paroki header for tenant-scoped requests
	s.SetHeader("X-Paroki-Id", fx.paroki1ID.String())

	// cantus:admin has NO implicit write permission on parish setlists
	s.loginViaOTP(fx.cantusAdmin)
	s.Request("/api/cantus/setlists", http.MethodPost, domain.CreateCantusSetlistRequest{
		Title: "Unauthorized Cantus Admin Setlist",
	})
	s.Forbidden()
	s.Equal("CANTUS_SETLIST_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Cross-tenant orgId rejected with 422 BEFORE authz
	s.loginViaOTP(fx.parokiAdmin)
	s.Request("/api/cantus/setlists", http.MethodPost, domain.CreateCantusSetlistRequest{
		OrgID: &fx.otherOrgID,
		Title: "Cross Tenant Org Setlist",
	})
	s.UnprocessableEntity()

	// paroki-admin cannot create org-owned setlist (no bypass)
	s.Request("/api/cantus/setlists", http.MethodPost, domain.CreateCantusSetlistRequest{
		OrgID: &fx.korOrgID,
		Title: "Org Setlist by Paroki Admin",
	})
	s.Forbidden()

	// paroki-admin CAN create parish-wide setlist
	s.Request("/api/cantus/setlists", http.MethodPost, domain.CreateCantusSetlistRequest{
		Title: "Misa Minggu Biasa",
	})
	s.Created()
	parishSetlistID := testutil.DecodeAs[domain.CantusSetlistResponse](s).Data.ID

	// musicLeader CAN create parish-wide setlist
	s.loginViaOTP(fx.musicLeader)
	s.Request("/api/cantus/setlists", http.MethodPost, domain.CreateCantusSetlistRequest{
		Title: "Misa Sore Music Leader",
	})
	s.Created()

	// orgAdmin CANNOT create parish-wide setlist
	s.loginViaOTP(fx.orgAdmin)
	s.Request("/api/cantus/setlists", http.MethodPost, domain.CreateCantusSetlistRequest{
		Title: "Parish Setlist by Org Admin",
	})
	s.Forbidden()

	// orgAdmin CAN create org-owned setlist
	s.Request("/api/cantus/setlists", http.MethodPost, domain.CreateCantusSetlistRequest{
		OrgID: &fx.korOrgID,
		Title: "Latihan Koor Sisilia",
	})
	s.Created()
	orgSetlistID := testutil.DecodeAs[domain.CantusSetlistResponse](s).Data.ID

	// paroki-admin CANNOT update or delete org-owned setlist
	s.loginViaOTP(fx.parokiAdmin)
	newTitle := "Hijack"
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s", orgSetlistID), http.MethodPatch, domain.UpdateCantusSetlistRequest{
		Title: &newTitle,
	})
	s.Forbidden()

	// regularUser can read both parish and org setlists
	s.loginViaOTP(fx.regularUser)
	s.Request("/api/cantus/setlists/search", http.MethodPost, domain.SearchCantusSetlistRequest{})
	s.OK()
	list := testutil.DecodeAs[[]domain.CantusSetlistResponse](s)
	s.Len(list.Data, 3)

	s.Request(fmt.Sprintf("/api/cantus/setlists/%s", parishSetlistID), http.MethodGet, nil)
	s.OK()
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s", orgSetlistID), http.MethodGet, nil)
	s.OK()
}

func (s *CantusSetlistSuite) TestItemsHydrationReorderCloneAndDeleteGuards() {
	fx := s.seedFixture()
	s.loginViaOTP(fx.parokiAdmin)

	s.Request("/api/cantus/setlists", http.MethodPost, domain.CreateCantusSetlistRequest{
		Title: "Misa Paskah",
	})
	s.Created()
	setlistID := testutil.DecodeAs[domain.CantusSetlistResponse](s).Data.ID

	// Reorder empty setlist is a valid no-op
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s/items/reorder", setlistID), http.MethodPost, domain.ReorderCantusSetlistItemsRequest{
		ItemIDs: []uuid.UUID{},
	})
	s.OK()

	// Add published catalog item (auto-fills judul, sumber, nomor, nadaDasar)
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s/items", setlistID), http.MethodPost, domain.CreateCantusSetlistItemRequest{
		Bagian:   "pembuka",
		CantusID: &fx.pubCantusID,
	})
	s.Created()
	item1 := testutil.DecodeAs[domain.CantusSetlistItemResponse](s).Data
	s.Equal("Datanglah Ya Tuhan", item1.Judul)
	s.Equal(1, item1.Urutan)

	// Add draft catalog item & custom song
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s/items", setlistID), http.MethodPost, domain.CreateCantusSetlistItemRequest{
		Bagian:   "komuni",
		CantusID: &fx.draftCantusID,
	})
	s.Created()
	item2 := testutil.DecodeAs[domain.CantusSetlistItemResponse](s).Data

	s.Request(fmt.Sprintf("/api/cantus/setlists/%s/items", setlistID), http.MethodPost, domain.CreateCantusSetlistItemRequest{
		Bagian: "penutup",
		Judul:  "Lagu Penutup Kustom",
	})
	s.Created()
	item3 := testutil.DecodeAs[domain.CantusSetlistItemResponse](s).Data

	// Hydrated GET as regular user: published item has lirik & meta; draft item omits lirik
	s.loginViaOTP(fx.regularUser)
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s", setlistID), http.MethodGet, nil)
	s.OK()
	detail := testutil.DecodeAs[domain.CantusSetlistDetailResponse](s).Data
	s.Len(detail.Items, 3)
	s.NotNil(detail.Items[0].Lirik)
	s.NotNil(detail.Items[0].Meta)
	s.Nil(detail.Items[1].Lirik)
	s.Nil(detail.Items[2].Lirik)

	// Hydrated GET as cantus:admin: draft item IS hydrated
	s.loginViaOTP(fx.cantusAdmin)
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s", setlistID), http.MethodGet, nil)
	s.OK()
	adminDetail := testutil.DecodeAs[domain.CantusSetlistDetailResponse](s).Data
	s.NotNil(adminDetail.Items[1].Lirik)

	// Reorder invalid permutation -> 422
	s.loginViaOTP(fx.parokiAdmin)
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s/items/reorder", setlistID), http.MethodPost, domain.ReorderCantusSetlistItemsRequest{
		ItemIDs: []uuid.UUID{item1.ID, item1.ID, item3.ID},
	})
	s.UnprocessableEntity()

	// Reorder valid permutation -> urutan 1, 2, 3
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s/items/reorder", setlistID), http.MethodPost, domain.ReorderCantusSetlistItemsRequest{
		ItemIDs: []uuid.UUID{item3.ID, item2.ID, item1.ID},
	})
	s.OK()
	reordered := testutil.DecodeAs[[]domain.CantusSetlistItemResponse](s).Data
	s.Len(reordered, 3)
	s.Equal(item3.ID, reordered[0].ID)
	s.Equal(1, reordered[0].Urutan)
	s.Equal(item1.ID, reordered[2].ID)
	s.Equal(3, reordered[2].Urutan)

	// Clone to org scope as paroki-admin -> 403
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s/clone", setlistID), http.MethodPost, domain.CloneCantusSetlistRequest{
		OrgID: &fx.korOrgID,
	})
	s.Forbidden()

	// Clone parish-wide with default title
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s/clone", setlistID), http.MethodPost, domain.CloneCantusSetlistRequest{})
	s.Created()
	cloned := testutil.DecodeAs[domain.CantusSetlistDetailResponse](s).Data
	s.Equal("Misa Paskah (Salinan)", cloned.Title)
	s.Len(cloned.Items, 3)

	// Catalog delete guard: pubCantusID is in use -> 409 CANTUS_IN_USE
	s.loginViaOTP(fx.cantusAdmin)
	s.Request(fmt.Sprintf("/api/cantus/%s", fx.pubCantusID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("CANTUS_IN_USE", s.GetErrorResponse().Error.Code)

	// Setlist delete guard when referenced by event -> 409 CANTUS_SETLIST_IN_USE
	s.loginViaOTP(fx.parokiAdmin)
	s.inUseSetlists[setlistID] = true
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s", setlistID), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("CANTUS_SETLIST_IN_USE", s.GetErrorResponse().Error.Code)

	// Soft-delete both setlists -> catalog song can now be deleted
	s.inUseSetlists[setlistID] = false
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s", setlistID), http.MethodDelete, nil)
	s.NoContent()
	s.Request(fmt.Sprintf("/api/cantus/setlists/%s", cloned.ID), http.MethodDelete, nil)
	s.NoContent()

	s.loginViaOTP(fx.cantusAdmin)
	s.Request(fmt.Sprintf("/api/cantus/%s", fx.pubCantusID), http.MethodDelete, nil)
	s.NoContent()
}

func (s *CantusSetlistSuite) TestSetlistMCPTools() {
	fx := s.seedFixture()
	ctx := context.Background()

	mcpServer := mcp.NewServer(&mcp.Implementation{Name: "domus-test", Version: "1.0.0"}, nil)
	s.cantusFeature.RegisterMCP(mcpServer)

	t1, t2 := mcp.NewInMemoryTransports()
	serverSession, err := mcpServer.Connect(ctx, t1, nil)
	s.Require().NoError(err)
	defer func() { _ = serverSession.Close() }()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	clientSession, err := mcpClient.Connect(ctx, t2, nil)
	s.Require().NoError(err)
	defer func() { _ = clientSession.Close() }()

	// Resolve parokiAdmin principal via userFeature
	s.loginViaOTP(fx.parokiAdmin)
	parokiAdminRow, err := s.client.User.Query().All(ctx)
	s.Require().NoError(err)
	var adminID uuid.UUID
	for _, u := range parokiAdminRow {
		if u.Email == fx.parokiAdmin {
			adminID = u.ID
			break
		}
	}
	s.Require().NotEqual(uuid.Nil, adminID)

	// Verify app.GetFiber compiles and mounts cleanly
	_ = app.GetFiber(app.Config{}, slog.New(slog.DiscardHandler), s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.cantusFeature)

	// Verify tools are registered via ListTools
	toolsRes, err := clientSession.ListTools(ctx, nil)
	s.Require().NoError(err)
	names := make(map[string]bool)
	for _, tool := range toolsRes.Tools {
		names[tool.Name] = true
	}
	for _, expected := range []string{
		"cantus_setlist_search",
		"cantus_setlist_get",
		"cantus_setlist_create",
		"cantus_setlist_clone",
		"cantus_setlist_set_item",
		"cantus_setlist_reorder",
	} {
		s.True(names[expected], "expected MCP tool %s to be registered", expected)
	}

	// End-to-end tool invocation with parokiAdmin principal
	adminCtx := authx.WithPrincipal(ctx, authx.Principal{UserID: adminID, ParokiID: fx.paroki1ID})
	adminSess, err := mcpx.ConnectInMemory(adminCtx, mcpServer)
	s.Require().NoError(err)
	defer func() { _ = adminSess.Close() }()

	createRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name: "cantus_setlist_create",
		Arguments: map[string]any{
			"title": "MCP Misa Minggu",
		},
	})
	s.Require().NoError(err)
	s.False(createRes.IsError)

	searchRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name:      "cantus_setlist_search",
		Arguments: map[string]any{"q": "MCP Misa"},
	})
	s.Require().NoError(err)
	s.False(searchRes.IsError)
}
