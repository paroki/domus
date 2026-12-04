package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/paroki/domus/internal/place/domain"
	"github.com/paroki/domus/internal/platform/authx"
)

const (
	mapResolveTimeout   = 3 * time.Second
	mapMaxRedirects     = 3
	errCodeUnsupported  = "unsupported redirect target"
	errCodeTooManyHops  = "too many redirects"
	errCodeBlockedIPMsg = "blocked destination IP address"
)

var (
	errUnsupportedRedirect = errors.New(errCodeUnsupported)
	errTooManyRedirects    = errors.New(errCodeTooManyHops)
	errBlockedIP           = errors.New(errCodeBlockedIPMsg)

	reBangCoords  = regexp.MustCompile(`!3d(-?\d+(?:\.\d+)?)!4d(-?\d+(?:\.\d+)?)`)
	reQueryCoords = regexp.MustCompile(`^\s*(-?\d+(?:\.\d+)?)\s*,\s*(-?\d+(?:\.\d+)?)\s*$`)
	reAtCoords    = regexp.MustCompile(`@(-?\d+(?:\.\d+)?),(-?\d+(?:\.\d+)?)`)
)

// ResolveMapURL validates, safely resolves redirects via HEAD, and extracts coordinates from a Google Maps URL.
func (s *Service) ResolveMapURL(ctx context.Context, p authx.Principal, rawURL string) (domain.ResolveMapURLResponse, error) {
	isParokiAdm, err := s.isParokiAdmin(ctx, p)
	if err != nil {
		return domain.ResolveMapURLResponse{}, err
	}
	if !isParokiAdm {
		isAnyOrgAdm, err := s.isAnyOrgAdminInParoki(ctx, p)
		if err != nil {
			return domain.ResolveMapURLResponse{}, err
		}
		if !isAnyOrgAdm {
			return domain.ResolveMapURLResponse{}, domain.ErrForbidden
		}
	}

	parsed, err := validateAllowedMapURL(rawURL)
	if err != nil {
		return domain.ResolveMapURLResponse{}, domain.ErrUnsupportedMapURL
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, parsed.String(), nil)
	if err != nil {
		return domain.ResolveMapURLResponse{}, domain.ErrUnsupportedMapURL
	}

	resp, err := s.mapHTTPClient.Do(req)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		if errors.Is(err, errUnsupportedRedirect) || errors.Is(err, errTooManyRedirects) || errors.Is(err, errBlockedIP) {
			return domain.ResolveMapURLResponse{}, domain.ErrUnsupportedMapURL
		}
		return domain.ResolveMapURLResponse{}, domain.ErrMapResolveFailed
	}

	if resp.StatusCode == http.StatusMethodNotAllowed || (resp.StatusCode >= 400 && resp.StatusCode < 500) {
		return domain.ResolveMapURLResponse{}, domain.ErrUnsupportedMapURL
	}
	if resp.StatusCode >= 500 {
		return domain.ResolveMapURLResponse{}, domain.ErrMapResolveFailed
	}

	finalURL := parsed.String()
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	if _, err := validateAllowedMapURL(finalURL); err != nil {
		return domain.ResolveMapURLResponse{}, domain.ErrUnsupportedMapURL
	}

	lat, lng, ok := ParseGoogleMapsCoords(finalURL)
	if !ok {
		return domain.ResolveMapURLResponse{}, domain.ErrUnsupportedMapURL
	}

	return domain.ResolveMapURLResponse{
		ResolvedURL: finalURL,
		Latitude:    lat,
		Longitude:   lng,
	}, nil
}

// ParseGoogleMapsCoords extracts (latitude, longitude) from a Google Maps URL using priority:
// (1) !3d<lat>!4d<lng>, (2) ?q= / ?ll= / ?query=<lat>,<lng>, (3) @<lat>,<lng>.
func ParseGoogleMapsCoords(rawURL string) (float64, float64, bool) {
	if m := reBangCoords.FindStringSubmatch(rawURL); len(m) == 3 {
		if lat, lng, ok := parseValidCoordPair(m[1], m[2]); ok {
			return lat, lng, true
		}
	}

	if u, err := url.Parse(rawURL); err == nil {
		q := u.Query()
		for _, key := range []string{"q", "ll", "query"} {
			if val := q.Get(key); val != "" {
				if m := reQueryCoords.FindStringSubmatch(val); len(m) == 3 {
					if lat, lng, ok := parseValidCoordPair(m[1], m[2]); ok {
						return lat, lng, true
					}
				}
			}
		}
	}

	if m := reAtCoords.FindStringSubmatch(rawURL); len(m) == 3 {
		if lat, lng, ok := parseValidCoordPair(m[1], m[2]); ok {
			return lat, lng, true
		}
	}

	return 0, 0, false
}

func parseValidCoordPair(latStr, lngStr string) (float64, float64, bool) {
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil || math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
		return 0, 0, false
	}
	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil || math.IsNaN(lng) || math.IsInf(lng, 0) || lng < -180 || lng > 180 {
		return 0, 0, false
	}
	return lat, lng, true
}

func validateAllowedMapURL(rawURL string) (*url.URL, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil, errors.New("empty URL")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return nil, errors.New("https scheme required")
	}
	if u.User != nil {
		return nil, errors.New("userinfo not allowed")
	}
	if port := u.Port(); port != "" && port != "443" {
		return nil, errors.New("non-standard port not allowed")
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "maps.app.goo.gl", "maps.google.com":
		return u, nil
	case "goo.gl", "google.com", "www.google.com":
		if !strings.HasPrefix(u.Path, "/maps") {
			return nil, errors.New("path must start with /maps")
		}
		return u, nil
	default:
		return nil, fmt.Errorf("host %q not allowlisted", host)
	}
}

func newSafeMapHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: mapResolveTimeout}
	return &http.Client{
		Timeout: mapResolveTimeout,
		Transport: &http.Transport{
			DialContext:       safeDialContext(dialer),
			DisableKeepAlives: true,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > mapMaxRedirects {
				return errTooManyRedirects
			}
			if _, err := validateAllowedMapURL(req.URL.String()); err != nil {
				return fmt.Errorf("%w: %v", errUnsupportedRedirect, err)
			}
			return nil
		},
	}
}

func safeDialContext(dialer *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		if len(ips) == 0 {
			return nil, errors.New("no resolved IP addresses")
		}
		for _, ipAddr := range ips {
			if isBlockedIP(ipAddr.IP) {
				return nil, fmt.Errorf("%w: %s", errBlockedIP, ipAddr.IP.String())
			}
		}
		// Dial the first validated IP directly to prevent DNS rebinding.
		target := net.JoinHostPort(ips[0].IP.String(), port)
		return dialer.DialContext(ctx, network, target)
	}
}

func isBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	return !addr.IsValid() ||
		addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified()
}
