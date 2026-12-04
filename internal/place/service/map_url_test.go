package service

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/place/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubOrgReader struct {
	orgs  []OrgInfo
	admin map[uuid.UUID]bool
}

func (s *stubOrgReader) GetOrganization(_ context.Context, _, orgID uuid.UUID) (*OrgInfo, error) {
	for i := range s.orgs {
		if s.orgs[i].ID == orgID {
			return &s.orgs[i], nil
		}
	}
	return nil, errors.New("not found")
}

func (s *stubOrgReader) IsMember(_ context.Context, orgID, _ uuid.UUID) (bool, error) {
	return s.admin[orgID], nil
}

func (s *stubOrgReader) IsAdmin(_ context.Context, orgID, _ uuid.UUID) (bool, error) {
	return s.admin[orgID], nil
}

func (s *stubOrgReader) ListUserOrgs(_ context.Context, _, _ uuid.UUID) ([]OrgInfo, error) {
	return s.orgs, nil
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestParseGoogleMapsCoords(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantOK  bool
		wantLat float64
		wantLng float64
	}{
		{
			name:    "priority 1 !3d!4d over @lat,lng",
			url:     "https://www.google.com/maps/place/Katedral/@-6.170000,106.830000,17z/data=!3m1!4b1!4m6!3m5!1s0x0:0x0!8m2!3d-6.169214!4d106.833041",
			wantOK:  true,
			wantLat: -6.169214,
			wantLng: 106.833041,
		},
		{
			name:    "priority 2 ?q=lat,lng over @lat,lng",
			url:     "https://maps.google.com/maps/@-6.100000,106.700000,15z?q=-6.200000,106.816666",
			wantOK:  true,
			wantLat: -6.2,
			wantLng: 106.816666,
		},
		{
			name:    "priority 2 ?ll=lat,lng",
			url:     "https://maps.google.com/?ll=-7.79558,110.36949",
			wantOK:  true,
			wantLat: -7.79558,
			wantLng: 110.36949,
		},
		{
			name:    "priority 2 ?query=lat,lng",
			url:     "https://www.google.com/maps/search/?api=1&query=-6.917464,107.619123",
			wantOK:  true,
			wantLat: -6.917464,
			wantLng: 107.619123,
		},
		{
			name:    "priority 3 @lat,lng",
			url:     "https://www.google.com/maps/@-6.1753924,106.8271528,17z",
			wantOK:  true,
			wantLat: -6.1753924,
			wantLng: 106.8271528,
		},
		{
			name:   "ftid only without coordinates",
			url:    "https://www.google.com/maps?ftid=0x2e69f436b8c94b07:0x6f6d5c1e1e1e1e1e",
			wantOK: false,
		},
		{
			name:   "out of range latitude",
			url:    "https://www.google.com/maps/@95.0,106.8,17z",
			wantOK: false,
		},
		{
			name:   "non-numeric q parameter",
			url:    "https://www.google.com/maps?q=Gereja+Katedral+Jakarta",
			wantOK: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lat, lng, ok := ParseGoogleMapsCoords(tc.url)
			assert.Equal(t, tc.wantOK, ok)
			if tc.wantOK {
				assert.InDelta(t, tc.wantLat, lat, 1e-7)
				assert.InDelta(t, tc.wantLng, lng, 1e-7)
			}
		})
	}
}

func TestValidateAllowedMapURL(t *testing.T) {
	allowed := []string{
		"https://maps.app.goo.gl/abc123",
		"https://goo.gl/maps/xyz789",
		"https://maps.google.com/?q=-6.2,106.8",
		"https://google.com/maps/@-6.2,106.8,17z",
		"https://www.google.com/maps/place/Test",
	}
	for _, u := range allowed {
		_, err := validateAllowedMapURL(u)
		assert.NoError(t, err, "expected allowed: %s", u)
	}

	rejected := []string{
		"",
		"http://maps.app.goo.gl/abc123",
		"https://evil.com/maps/@-6.2,106.8,17z",
		"https://consent.google.com/m?continue=https://maps.google.com",
		"https://google.com/search?q=maps",
		"https://www.google.com/images",
		"https://goo.gl/other",
		"https://maps.google.com:8443/?q=-6.2,106.8",
		"https://user:pass@maps.google.com/?q=-6.2,106.8",
	}
	for _, u := range rejected {
		_, err := validateAllowedMapURL(u)
		assert.Error(t, err, "expected rejected: %s", u)
	}
}

func TestIsBlockedIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1",
		"::1",
		"10.0.0.1",
		"172.16.0.1",
		"192.168.1.1",
		"169.254.169.254",
		"fe80::1",
		"0.0.0.0",
		"224.0.0.1",
	}
	for _, raw := range blocked {
		ip := net.ParseIP(raw)
		assert.True(t, isBlockedIP(ip), "expected blocked IP: %s", raw)
	}

	allowed := []string{
		"8.8.8.8",
		"142.250.190.78",
		"2001:4860:4860::8888",
	}
	for _, raw := range allowed {
		ip := net.ParseIP(raw)
		assert.False(t, isBlockedIP(ip), "expected allowed IP: %s", raw)
	}
}

func TestResolveMapURL(t *testing.T) {
	orgID := uuid.New()
	principal := authx.Principal{
		UserID:   uuid.New(),
		ParokiID: uuid.New(),
	}

	t.Run("forbidden when neither paroki admin nor org admin", func(t *testing.T) {
		svc := New(nil, nil, &stubOrgReader{
			orgs:  []OrgInfo{{ID: orgID, Name: "OMK"}},
			admin: map[uuid.UUID]bool{orgID: false},
		})
		_, err := svc.ResolveMapURL(context.Background(), principal, "https://maps.app.goo.gl/abc")
		require.ErrorIs(t, err, domain.ErrForbidden)
	})

	t.Run("resolves redirect via HEAD and extracts coordinates", func(t *testing.T) {
		svc := New(nil, nil, &stubOrgReader{
			orgs:  []OrgInfo{{ID: orgID, Name: "OMK"}},
			admin: map[uuid.UUID]bool{orgID: true},
		})
		client := newSafeMapHTTPClient()
		client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodHead, r.Method)
			if r.URL.Host == "maps.app.goo.gl" {
				return &http.Response{
					StatusCode: http.StatusFound,
					Header:     http.Header{"Location": []string{"https://www.google.com/maps/place/Test/@-6.1692,106.8330,17z"}},
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    r,
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    r,
			}, nil
		})
		svc.SetMapHTTPClient(client)

		res, err := svc.ResolveMapURL(context.Background(), principal, "https://maps.app.goo.gl/abc")
		require.NoError(t, err)
		assert.Equal(t, "https://www.google.com/maps/place/Test/@-6.1692,106.8330,17z", res.ResolvedURL)
		assert.InDelta(t, -6.1692, res.Latitude, 1e-6)
		assert.InDelta(t, 106.8330, res.Longitude, 1e-6)
	})

	t.Run("rejects redirect to consent.google.com with 422", func(t *testing.T) {
		svc := New(nil, nil, &stubOrgReader{
			orgs:  []OrgInfo{{ID: orgID, Name: "OMK"}},
			admin: map[uuid.UUID]bool{orgID: true},
		})
		client := newSafeMapHTTPClient()
		client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusFound,
				Header:     http.Header{"Location": []string{"https://consent.google.com/m?continue=https://maps.google.com"}},
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    r,
			}, nil
		})
		svc.SetMapHTTPClient(client)

		_, err := svc.ResolveMapURL(context.Background(), principal, "https://maps.app.goo.gl/abc")
		require.ErrorIs(t, err, domain.ErrUnsupportedMapURL)
	})

	t.Run("rejects 405 Method Not Allowed with 422", func(t *testing.T) {
		svc := New(nil, nil, &stubOrgReader{
			orgs:  []OrgInfo{{ID: orgID, Name: "OMK"}},
			admin: map[uuid.UUID]bool{orgID: true},
		})
		client := newSafeMapHTTPClient()
		client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusMethodNotAllowed,
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    r,
			}, nil
		})
		svc.SetMapHTTPClient(client)

		_, err := svc.ResolveMapURL(context.Background(), principal, "https://maps.app.goo.gl/abc")
		require.ErrorIs(t, err, domain.ErrUnsupportedMapURL)
	})

	t.Run("rejects >3 redirects with 422", func(t *testing.T) {
		svc := New(nil, nil, &stubOrgReader{
			orgs:  []OrgInfo{{ID: orgID, Name: "OMK"}},
			admin: map[uuid.UUID]bool{orgID: true},
		})
		client := newSafeMapHTTPClient()
		client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusFound,
				Header:     http.Header{"Location": []string{"https://maps.app.goo.gl/next"}},
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    r,
			}, nil
		})
		svc.SetMapHTTPClient(client)

		_, err := svc.ResolveMapURL(context.Background(), principal, "https://maps.app.goo.gl/abc")
		require.ErrorIs(t, err, domain.ErrUnsupportedMapURL)
	})

	t.Run("returns 502 on transient network error", func(t *testing.T) {
		svc := New(nil, nil, &stubOrgReader{
			orgs:  []OrgInfo{{ID: orgID, Name: "OMK"}},
			admin: map[uuid.UUID]bool{orgID: true},
		})
		client := newSafeMapHTTPClient()
		client.Transport = roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, context.DeadlineExceeded
		})
		svc.SetMapHTTPClient(client)

		_, err := svc.ResolveMapURL(context.Background(), principal, "https://maps.app.goo.gl/abc")
		require.ErrorIs(t, err, domain.ErrMapResolveFailed)
	})
}
