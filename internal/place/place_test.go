package place_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/org"
	orgdomain "github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/place"
	"github.com/paroki/domus/internal/place/domain"
	"github.com/paroki/domus/internal/platform/authx"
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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type PlaceFeatureSuite struct {
	testutil.ApiTestSuite[any]
	client        *ent.Client
	enforcer      *authz.Enforcer
	sender        *stubOTPSender
	userFeature   *user.Feature
	refFeature    *ref.Feature
	tenantFeature *tenant.Feature
	orgFeature    *org.Feature
	placeFeature  *place.Feature
}

func TestPlaceFeatureSuite(t *testing.T) {
	suite.Run(t, new(PlaceFeatureSuite))
}

func (s *PlaceFeatureSuite) SetupTest() {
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

	s.userFeature = user.New(s.client, s.enforcer, userCfg, slog.New(slog.DiscardHandler), user.WithOTPSender(s.sender))
	s.refFeature = ref.New(s.client, s.enforcer, s.userFeature)
	s.tenantFeature = tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)
	s.orgFeature = org.New(s.client, s.enforcer, s.userFeature, s.refFeature, orgCfg, org.WithTenant(s.tenantFeature))
	s.userFeature.SetInviteJoiner(s.orgFeature)
	s.placeFeature = place.New(s.client, s.enforcer, s.userFeature, s.orgFeature)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.placeFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))

	s.WithFeatures(s.userFeature, s.refFeature, s.tenantFeature, s.orgFeature, s.placeFeature)
}

func (s *PlaceFeatureSuite) loginViaOTP(email string) {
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

func (s *PlaceFeatureSuite) seedParokiAndOrg() (parokiID, orgID uuid.UUID) {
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

func (s *PlaceFeatureSuite) TestParishWidePlaceCRUDAndAuthz() {
	parokiID, _ := s.seedParokiAndOrg()

	// Super-admin without tenant:paroki-admin cannot create parish-wide place (no super-admin bypass).
	s.loginViaOTP("super@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places", http.MethodPost, domain.CreatePlaceRequest{
		Name: "Aula Paroki",
	})
	s.Forbidden()

	// Org admin cannot create parish-wide place.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places", http.MethodPost, domain.CreatePlaceRequest{
		Name: "Aula Paroki",
	})
	s.Forbidden()

	// Paroki admin cannot create private parish-wide place.
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places", http.MethodPost, domain.CreatePlaceRequest{
		Name:       "Aula Rahasia",
		Visibility: "private",
	})
	s.UnprocessableEntity()

	// Paroki admin creates parish-wide place.
	lat, lng := -6.169214, 106.833041
	addr := "Jl. Katedral No. 7"
	s.Request("/api/places", http.MethodPost, domain.CreatePlaceRequest{
		Name:      "Gereja Katedral",
		Address:   &addr,
		Latitude:  &lat,
		Longitude: &lng,
	})
	s.Created()
	created := testutil.DecodeAs[domain.PlaceResponse](s).Data
	s.Equal("Gereja Katedral", created.Name)
	s.Equal("public", created.Visibility)
	s.Equal(100, created.RadiusMeters)
	s.Nil(created.OrgID)
	s.True(created.CanManage)

	// Regular user can GET it (with CanManage: false).
	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places/"+created.ID.String(), http.MethodGet, nil)
	s.OK()
	got := testutil.DecodeAs[domain.PlaceResponse](s).Data
	s.False(got.CanManage)

	// Regular user cannot PATCH or DELETE it.
	newName := "Hacked"
	s.Request("/api/places/"+created.ID.String(), http.MethodPatch, domain.UpdatePlaceRequest{Name: &newName})
	s.Forbidden()
	s.Request("/api/places/"+created.ID.String(), http.MethodDelete, nil)
	s.Forbidden()

	// Paroki admin updates and unconditionally soft-deletes even when EventInUseChecker returns true.
	s.placeFeature.SetEventInUseChecker(func(_ context.Context, _, _ uuid.UUID) (bool, error) {
		return true, nil
	})
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	updatedName := "Katedral Utama"
	s.Request("/api/places/"+created.ID.String(), http.MethodPatch, domain.UpdatePlaceRequest{Name: &updatedName})
	s.OK()
	s.Equal("Katedral Utama", testutil.DecodeAs[domain.PlaceResponse](s).Data.Name)

	s.Request("/api/places/"+created.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	// Direct GET returns 404 after soft-delete.
	s.Request("/api/places/"+created.ID.String(), http.MethodGet, nil)
	s.NotFound()

	// GetPlaceForEvent with includeDeleted=true still reads the soft-deleted place.
	userObj, err := s.client.User.Query().All(context.Background())
	s.Require().NoError(err)
	p := authx.Principal{UserID: userObj[0].ID, ParokiID: parokiID}
	deletedPlace, err := s.placeFeature.GetPlaceForEvent(context.Background(), p, created.ID, true)
	s.Require().NoError(err)
	s.Equal(created.ID, deletedPlace.ID)
	s.NotNil(deletedPlace.DeletedAt)
}

func (s *PlaceFeatureSuite) TestOrgOwnedPlaceVisibilityDowngradeAndImmutability() {
	parokiID, orgID := s.seedParokiAndOrg()

	// Org admin creates a public org place.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places", http.MethodPost, domain.CreatePlaceRequest{
		OrgID:      &orgID,
		Visibility: "public",
		Name:       "Ruang OMK",
	})
	s.Created()
	p := testutil.DecodeAs[domain.PlaceResponse](s).Data
	s.Require().NotNil(p.OrgID)
	s.Equal(orgID, *p.OrgID)

	// IsOrgInUse is true.
	inUse, err := s.placeFeature.IsOrgInUse(context.Background(), orgID)
	s.Require().NoError(err)
	s.True(inUse)

	// orgId is immutable (unknown field rejected on PATCH).
	s.Request("/api/places/"+p.ID.String(), http.MethodPatch, map[string]any{
		"orgId": uuid.New().String(),
		"name":  "Updated",
	})
	s.BadRequest()

	// Visibility downgrade public -> private blocked with 409 PLACE_IN_USE when EventInUseChecker returns true.
	s.placeFeature.SetEventInUseChecker(func(_ context.Context, _, _ uuid.UUID) (bool, error) {
		return true, nil
	})
	priv := "private"
	s.Request("/api/places/"+p.ID.String(), http.MethodPatch, domain.UpdatePlaceRequest{
		Visibility: &priv,
	})
	s.Conflict()
	errResp := s.GetErrorResponse()
	s.Require().NotNil(errResp.Error)
	s.Equal("PLACE_IN_USE", errResp.Error.Code)

	// When EventInUseChecker returns false, downgrade succeeds.
	s.placeFeature.SetEventInUseChecker(func(_ context.Context, _, _ uuid.UUID) (bool, error) {
		return false, nil
	})
	s.Request("/api/places/"+p.ID.String(), http.MethodPatch, domain.UpdatePlaceRequest{
		Visibility: &priv,
	})
	s.OK()

	// Outsider gets 403 PLACE_FORBIDDEN on direct GET and does not see it in search.
	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places/"+p.ID.String(), http.MethodGet, nil)
	s.Forbidden()
	s.Equal("PLACE_FORBIDDEN", s.GetErrorResponse().Error.Code)

	s.Request("/api/places/search", http.MethodPost, domain.SearchPlacesRequest{})
	s.OK()
	s.Empty(testutil.DecodeAs[[]domain.PlaceResponse](s).Data)

	// Org member can GET and see it in search.
	s.loginViaOTP("orgmember@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places/"+p.ID.String(), http.MethodGet, nil)
	s.OK()

	s.Request("/api/places/search", http.MethodPost, domain.SearchPlacesRequest{})
	s.OK()
	s.Len(testutil.DecodeAs[[]domain.PlaceResponse](s).Data, 1)

	// Org admin deletes place -> IsOrgInUse becomes false.
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places/"+p.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	inUse, err = s.placeFeature.IsOrgInUse(context.Background(), orgID)
	s.Require().NoError(err)
	s.False(inUse)
}

func (s *PlaceFeatureSuite) TestSearchPaginationDescCreatedAt() {
	parokiID, _ := s.seedParokiAndOrg()
	s.loginViaOTP("padmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())

	for i := 1; i <= 3; i++ {
		s.Request("/api/places", http.MethodPost, domain.CreatePlaceRequest{
			Name: fmt.Sprintf("Place %d", i),
		})
		s.Created()
		time.Sleep(2 * time.Millisecond)
	}

	s.Request("/api/places/search", http.MethodPost, domain.SearchPlacesRequest{Limit: 2})
	s.OK()
	page1 := testutil.DecodeAs[[]domain.PlaceResponse](s)
	s.Len(page1.Data, 2)
	s.Require().NotNil(page1.Meta)
	s.True(page1.Meta.HasMore)
	s.NotEmpty(page1.Meta.NextCursor)
	s.Equal("Place 3", page1.Data[0].Name)
	s.Equal("Place 2", page1.Data[1].Name)

	s.Request("/api/places/search", http.MethodPost, domain.SearchPlacesRequest{
		Limit:  2,
		Cursor: page1.Meta.NextCursor,
	})
	s.OK()
	page2 := testutil.DecodeAs[[]domain.PlaceResponse](s)
	s.Len(page2.Data, 1)
	s.Equal("Place 1", page2.Data[0].Name)
	if page2.Meta != nil {
		s.False(page2.Meta.HasMore)
	}
}

func (s *PlaceFeatureSuite) TestResolveMapURLHandler() {
	parokiID, _ := s.seedParokiAndOrg()

	// Regular member gets 403.
	s.loginViaOTP("outsider@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places/resolve-map-url", http.MethodPost, domain.ResolveMapURLRequest{
		URL: "https://maps.app.goo.gl/abc",
	})
	s.Forbidden()

	// Org admin succeeds with mocked transport.
	s.placeFeature.SetMapHTTPClient(&http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    r,
			}, nil
		}),
	})
	s.loginViaOTP("orgadmin@paroki.org")
	s.SetHeader("X-Paroki-Id", parokiID.String())
	s.Request("/api/places/resolve-map-url", http.MethodPost, domain.ResolveMapURLRequest{
		URL: "https://www.google.com/maps/@-6.1753924,106.8271528,17z",
	})
	s.OK()
	res := testutil.DecodeAs[domain.ResolveMapURLResponse](s).Data
	s.InDelta(-6.1753924, res.Latitude, 1e-6)
	s.InDelta(106.8271528, res.Longitude, 1e-6)

	// Disallowed URL returns 422 PLACE_UNSUPPORTED_MAP_URL.
	s.Request("/api/places/resolve-map-url", http.MethodPost, domain.ResolveMapURLRequest{
		URL: "https://evil.com/maps/@-6.1,106.8,17z",
	})
	s.UnprocessableEntity()
	s.Equal("PLACE_UNSUPPORTED_MAP_URL", s.GetErrorResponse().Error.Code)

	// Transient network error returns 502 PLACE_MAP_RESOLVE_FAILED.
	s.placeFeature.SetMapHTTPClient(&http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, context.DeadlineExceeded
		}),
	})
	s.Request("/api/places/resolve-map-url", http.MethodPost, domain.ResolveMapURLRequest{
		URL: "https://maps.app.goo.gl/timeout",
	})
	s.Require().Equal(http.StatusBadGateway, s.HttpResponse.StatusCode)
	s.Equal("PLACE_MAP_RESOLVE_FAILED", s.GetErrorResponse().Error.Code)
}
