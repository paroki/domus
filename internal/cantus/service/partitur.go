package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent/schema"
	"github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/platform/s3x"
)

const (
	pdfMagicHeader      = "%PDF-"
	partiturFetchWindow = 30 * time.Second
)

// ExtractPartiturPDF fetches a PDF from exactly one source (s3Key, pdfUrl, or base64Data),
// validates size (<= 20 MiB) and %PDF- magic header, and runs the registered AI PartiturExtractor.
func (s *Service) ExtractPartiturPDF(ctx context.Context, actorID uuid.UUID, req domain.ExtractPartiturPDFRequest) (domain.PartiturExtractOutput, error) {
	extractor := s.getPartiturExtractor()
	if extractor == nil {
		return domain.PartiturExtractOutput{}, domain.ErrPartiturExtractFailed
	}

	s3Key := strings.TrimSpace(req.S3Key)
	pdfURL := strings.TrimSpace(req.PDFURL)
	b64Data := strings.TrimSpace(req.Base64Data)

	sourceCount := 0
	if s3Key != "" {
		sourceCount++
	}
	if pdfURL != "" {
		sourceCount++
	}
	if b64Data != "" {
		sourceCount++
	}
	if sourceCount != 1 {
		return domain.PartiturExtractOutput{}, domain.ValidationError("source", "INVALID_SOURCE", "Provide exactly one of s3Key, pdfUrl, or base64Data.")
	}

	filename := strings.TrimSpace(req.Filename)
	var data []byte
	var err error

	switch {
	case s3Key != "":
		data, err = s.fetchPDFFromS3(ctx, actorID, s3Key)
		if filename == "" {
			filename = filepath.Base(s3Key)
		}
	case pdfURL != "":
		data, err = fetchPDFFromURL(ctx, pdfURL)
		if err == nil && filename == "" {
			if u, parseErr := url.Parse(pdfURL); parseErr == nil {
				if base := filepath.Base(u.Path); base != "" && base != "/" && base != "." {
					filename = base
				}
			}
		}
	default:
		data, err = decodeBase64PDF(b64Data)
	}
	if err != nil {
		return domain.PartiturExtractOutput{}, err
	}

	if err := validatePDFBytes("pdf", data); err != nil {
		return domain.PartiturExtractOutput{}, err
	}

	out, err := extractor.ExtractCantusPartitur(ctx, domain.PartiturExtractInput{
		Data:     data,
		Filename: filename,
		Hints:    strings.TrimSpace(req.Hints),
	})
	if err != nil {
		return domain.PartiturExtractOutput{}, err
	}
	if s3Key != "" && out.SourceS3Key == "" {
		out.SourceS3Key = s3Key
	}
	return out, nil
}

func (s *Service) fetchPDFFromS3(ctx context.Context, actorID uuid.UUID, s3Key string) ([]byte, error) {
	if err := validateCantusOrAgentS3Key(actorID, s3Key); err != nil {
		return nil, err
	}
	client := s.getS3Client()
	if client == nil {
		return nil, domain.ErrCantusStorageUnconfigured
	}
	readClient, err := s3ClientForSourceKey(client, s3Key)
	if err != nil {
		return nil, err
	}
	data, _, err := readClient.GetObject(ctx, s3Key)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (s *Service) promoteSourceS3Key(ctx context.Context, actorID uuid.UUID, rawKey, title string) (schema.CantusMediaItem, error) {
	key := strings.TrimSpace(rawKey)
	if err := validateCantusOrAgentS3Key(actorID, key); err != nil {
		return schema.CantusMediaItem{}, err
	}

	if strings.HasPrefix(key, "cantus/") {
		var viewURL, downloadURL string
		if client := s.getS3Client(); client != nil {
			viewURL, downloadURL, _ = client.ResolveURLs(key, time.Hour)
		}
		return schema.CantusMediaItem{
			Type:        domain.MediaTypePDF,
			Title:       title,
			S3Key:       key,
			ViewURL:     viewURL,
			DownloadURL: downloadURL,
		}, nil
	}

	client := s.getS3Client()
	if client == nil {
		return schema.CantusMediaItem{}, domain.ErrCantusStorageUnconfigured
	}

	readClient, err := s3ClientForSourceKey(client, key)
	if err != nil {
		return schema.CantusMediaItem{}, err
	}
	data, _, err := readClient.GetObject(ctx, key)
	if err != nil {
		return schema.CantusMediaItem{}, err
	}
	if err := validatePDFBytes("sourceS3Key", data); err != nil {
		return schema.CantusMediaItem{}, err
	}

	safeName := sanitizePDFFilename(filepath.Base(key))
	now := time.Now().UTC()
	destKey := fmt.Sprintf("cantus/%04d/%02d/%s-%s", now.Year(), now.Month(), uuid.NewString(), safeName)
	if err := client.PutObject(ctx, destKey, data, "application/pdf"); err != nil {
		return schema.CantusMediaItem{}, err
	}
	viewURL, downloadURL, err := client.ResolveURLs(destKey, time.Hour)
	if err != nil {
		return schema.CantusMediaItem{}, err
	}

	return schema.CantusMediaItem{
		Type:        domain.MediaTypePDF,
		Title:       title,
		S3Key:       destKey,
		ViewURL:     viewURL,
		DownloadURL: downloadURL,
	}, nil
}

func s3ClientForSourceKey(client *s3x.Client, key string) (*s3x.Client, error) {
	switch {
	case strings.HasPrefix(key, "agent/"):
		return client.ForBucket("agent")
	case strings.HasPrefix(key, "whatsapp/"):
		return client.ForBucket("whatsapp")
	default:
		return client, nil
	}
}

func validateCantusOrAgentS3Key(actorID uuid.UUID, key string) error {
	if err := validateRelativeS3Key(key); err != nil {
		return err
	}
	switch {
	case strings.HasPrefix(key, "agent/"), strings.HasPrefix(key, "whatsapp/"):
		return validateAgentS3Ownership(actorID, key)
	case strings.HasPrefix(key, "cantus/"):
		return nil
	default:
		return domain.ValidationError("s3Key", "INVALID_S3_KEY", "s3Key must be under agent/, whatsapp/, or cantus/ prefix.")
	}
}

func validateRelativeS3Key(key string) error {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "..") {
		return domain.ValidationError("s3Key", "INVALID_S3_KEY", "s3Key must be a relative key without leading slash or path traversal.")
	}
	return nil
}

func validateAgentS3Ownership(actorID uuid.UUID, key string) error {
	if actorID == uuid.Nil {
		return domain.ErrCantusForbidden
	}
	parts := strings.Split(key, "/")
	// Expected format: (agent|whatsapp)/<paroki_id>/<user_id>/...
	if len(parts) < 4 || (parts[0] != "agent" && parts[0] != "whatsapp") || parts[2] != actorID.String() {
		return domain.ErrCantusForbidden
	}
	return nil
}

func validatePDFBytes(field string, data []byte) error {
	if len(data) == 0 {
		return domain.ValidationError(field, "REQUIRED", "PDF data is required.")
	}
	if len(data) > domain.MaxCantusMediaBytes {
		return domain.ValidationError(field, "FILE_TOO_LARGE", "PDF exceeds 20 MiB maximum size.")
	}
	if !bytes.HasPrefix(data, []byte(pdfMagicHeader)) {
		return domain.ValidationError(field, "INVALID_PDF", "File must be a valid PDF (%PDF- header).")
	}
	return nil
}

func decodeBase64PDF(raw string) ([]byte, error) {
	if idx := strings.Index(raw, ","); idx >= 0 && strings.HasPrefix(strings.ToLower(raw[:idx]), "data:") {
		raw = raw[idx+1:]
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(raw)
		if err != nil {
			return nil, domain.ValidationError("base64Data", "INVALID_BASE64", "Invalid base64 PDF data.")
		}
	}
	return data, nil
}

func fetchPDFFromURL(ctx context.Context, rawURL string) ([]byte, error) {
	if err := validatePublicHTTPURL(rawURL); err != nil {
		return nil, err
	}

	dialer := &net.Dialer{Timeout: 10 * time.Second}
	transport := &http.Transport{
		DialContext: func(dialCtx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(dialCtx, host)
			if err != nil {
				return nil, err
			}
			for _, ipAddr := range ips {
				if !isPublicIP(ipAddr.IP) {
					return nil, errSSRFBlocked
				}
			}
			for _, ipAddr := range ips {
				conn, dialErr := dialer.DialContext(dialCtx, network, net.JoinHostPort(ipAddr.IP.String(), port))
				if dialErr == nil {
					return conn, nil
				}
			}
			return nil, fmt.Errorf("failed to connect to %s", host)
		},
	}

	client := &http.Client{
		Timeout:   partiturFetchWindow,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return validatePublicHTTPURL(req.URL.String())
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, domain.ValidationError("pdfUrl", "INVALID_URL", "Invalid PDF URL.")
	}
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, errSSRFBlocked) {
			return nil, domain.ValidationError("pdfUrl", "SSRF_BLOCKED", "PDF URL points to a restricted or private network address.")
		}
		var valErr *url.Error
		if errors.As(err, &valErr) && errors.Is(valErr.Err, errSSRFBlocked) {
			return nil, domain.ValidationError("pdfUrl", "SSRF_BLOCKED", "PDF URL points to a restricted or private network address.")
		}
		return nil, domain.ValidationError("pdfUrl", "FETCH_FAILED", fmt.Sprintf("Failed to fetch PDF URL: %v", err))
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, domain.ValidationError("pdfUrl", "FETCH_FAILED", fmt.Sprintf("PDF URL returned HTTP %d.", resp.StatusCode))
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, domain.MaxCantusMediaBytes+1))
	if err != nil {
		return nil, domain.ValidationError("pdfUrl", "FETCH_FAILED", fmt.Sprintf("Failed to read PDF URL response: %v", err))
	}
	return data, nil
}

var errSSRFBlocked = errors.New("ssrf blocked")

func validatePublicHTTPURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return domain.ValidationError("pdfUrl", "INVALID_URL", "pdfUrl must use http:// or https:// with a valid host.")
	}
	if port := u.Port(); port != "" && port != "80" && port != "443" {
		return domain.ValidationError("pdfUrl", "SSRF_BLOCKED", "PDF URL port is restricted to 80 or 443.")
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return domain.ValidationError("pdfUrl", "SSRF_BLOCKED", "PDF URL points to a restricted or private host.")
	}
	if ip := net.ParseIP(host); ip != nil {
		if !isPublicIP(ip) {
			return domain.ValidationError("pdfUrl", "SSRF_BLOCKED", "PDF URL points to a restricted or private IP address.")
		}
	}
	return nil
}

func isPublicIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip4 := ip.To4(); ip4 != nil {
		ip = ip4
		// Block 0.0.0.0/8, 100.64.0.0/10 (CGNAT), 192.0.2.0/24 (TEST-NET-1),
		// 198.18.0.0/15 (benchmarking), 198.51.100.0/24 (TEST-NET-2), 203.0.113.0/24 (TEST-NET-3).
		if ip[0] == 0 ||
			(ip[0] == 100 && ip[1] >= 64 && ip[1] <= 127) ||
			(ip[0] == 192 && ip[1] == 0 && ip[2] == 2) ||
			(ip[0] == 198 && (ip[1] == 18 || ip[1] == 19)) ||
			(ip[0] == 198 && ip[1] == 51 && ip[2] == 100) ||
			(ip[0] == 203 && ip[1] == 0 && ip[2] == 113) {
			return false
		}
	}
	return !ip.IsLoopback() &&
		!ip.IsPrivate() &&
		!ip.IsLinkLocalUnicast() &&
		!ip.IsLinkLocalMulticast() &&
		!ip.IsMulticast() &&
		!ip.IsUnspecified()
}

func sanitizePDFFilename(name string) string {
	base := strings.TrimSpace(filepath.Base(name))
	if base == "" || base == "." || base == "/" {
		return "partitur.pdf"
	}
	var b strings.Builder
	for _, r := range base {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), ".-")
	if out == "" {
		return "partitur.pdf"
	}
	if !strings.HasSuffix(strings.ToLower(out), ".pdf") {
		out += ".pdf"
	}
	return out
}

func mediaTitleOrFallback(mediaTitle *string, fallback string) string {
	if mediaTitle != nil {
		if trimmed := strings.TrimSpace(*mediaTitle); trimmed != "" {
			return trimmed
		}
	}
	return strings.TrimSpace(fallback)
}
