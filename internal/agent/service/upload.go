package service

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/agent/domain"
	"github.com/paroki/domus/internal/platform/authx"
)

var allowedAgentMIMEs = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"text/plain":      ".txt",
	"text/markdown":   ".md",
	"text/csv":        ".csv",
}

var allowedGroupAgentMIMEs = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
}

// UploadFile validates a chat attachment and uploads it to the agent S3 bucket under the tenant/user prefix.
func (s *Service) UploadFile(
	ctx context.Context,
	p authx.Principal,
	filename string,
	data []byte,
) (domain.UploadAgentFileResponse, error) {
	return s.uploadFileWithAllowlist(ctx, p, "agent", "", filename, data, allowedAgentMIMEs, true)
}

// UploadGroupFile validates a WhatsApp group attachment (20 MiB max, strictly image/jpeg, image/png,
// image/webp, or application/pdf) and uploads it to the whatsapp S3 bucket under the tenant/user prefix.
func (s *Service) UploadGroupFile(
	ctx context.Context,
	p authx.Principal,
	filename string,
	data []byte,
) (domain.UploadAgentFileResponse, error) {
	return s.uploadFileWithAllowlist(ctx, p, "whatsapp", "whatsapp", filename, data, allowedGroupAgentMIMEs, false)
}

func (s *Service) uploadFileWithAllowlist(
	ctx context.Context,
	p authx.Principal,
	keyRoot string,
	bucketOverride string,
	filename string,
	data []byte,
	allowlist map[string]string,
	allowTextExtFallback bool,
) (domain.UploadAgentFileResponse, error) {
	client := s.getS3Client()
	if client == nil {
		return domain.UploadAgentFileResponse{}, domain.ErrS3Unavailable
	}
	if bucketOverride != "" {
		var err error
		client, err = client.ForBucket(bucketOverride)
		if err != nil {
			return domain.UploadAgentFileResponse{}, err
		}
	}
	if len(data) == 0 {
		return domain.UploadAgentFileResponse{}, domain.ValidationError("file", "REQUIRED", "File is required.")
	}
	if len(data) > domain.MaxAgentFileBytes {
		return domain.UploadAgentFileResponse{}, domain.ValidationError("file", "FILE_TOO_LARGE", "File exceeds 20 MiB maximum size.")
	}

	mimeType, ext, ok := detectMIMEFromAllowlist(filename, data, allowlist, allowTextExtFallback)
	if !ok {
		return domain.UploadAgentFileResponse{}, domain.ValidationError("file", "INVALID_MIME", "Unsupported file type.")
	}

	now := time.Now().UTC()
	safeName := sanitizeAgentFilename(filename, ext)
	key := fmt.Sprintf("%s/%s/%s/%04d/%02d/%s-%s",
		keyRoot, p.ParokiID.String(), p.UserID.String(), now.Year(), now.Month(), uuid.NewString(), safeName)

	if err := client.PutObject(ctx, key, data, mimeType); err != nil {
		return domain.UploadAgentFileResponse{}, err
	}
	viewURL, downloadURL, err := client.ResolveURLs(key, time.Hour)
	if err != nil {
		return domain.UploadAgentFileResponse{}, err
	}

	displayName := strings.TrimSpace(filepath.Base(filename))
	if displayName == "" || displayName == "." || displayName == "/" {
		displayName = safeName
	}

	return domain.UploadAgentFileResponse{
		Filename:    displayName,
		MimeType:    mimeType,
		SizeBytes:   int64(len(data)),
		S3Key:       key,
		ViewURL:     viewURL,
		DownloadURL: downloadURL,
	}, nil
}

func detectMIMEFromAllowlist(
	filename string,
	data []byte,
	allowlist map[string]string,
	allowTextExtFallback bool,
) (mimeType, ext string, ok bool) {
	detected := http.DetectContentType(data[:min(512, len(data))])
	if semi := strings.IndexByte(detected, ';'); semi >= 0 {
		detected = strings.TrimSpace(detected[:semi])
	}
	if allowTextExtFallback && detected == "text/plain" {
		switch strings.ToLower(filepath.Ext(filename)) {
		case ".md", ".markdown":
			detected = "text/markdown"
		case ".csv":
			detected = "text/csv"
		}
	}
	defaultExt, found := allowlist[detected]
	if !found {
		return "", "", false
	}
	return detected, defaultExt, true
}

func sanitizeAgentFilename(filename, fallbackExt string) string {
	base := strings.TrimSpace(filepath.Base(filename))
	if base == "" || base == "." || base == "/" {
		return "file" + fallbackExt
	}
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(stem) {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlphaNum || r == '_' {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	cleanStem := strings.Trim(b.String(), "-")
	if cleanStem == "" {
		cleanStem = "file"
	}
	if len(cleanStem) > 64 {
		cleanStem = strings.TrimRight(cleanStem[:64], "-")
		if cleanStem == "" {
			cleanStem = "file"
		}
	}
	cleanExt := strings.ToLower(ext)
	if cleanExt == "" || len(cleanExt) > 10 {
		cleanExt = fallbackExt
	}
	return cleanStem + cleanExt
}
