package service

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent/schema"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/platform/authx"
)

type eventMIMEMapping struct {
	attachmentType string
	ext            string
}

var eventAllowedMIME = map[string]eventMIMEMapping{
	"image/jpeg":      {attachmentType: domain.AttachmentTypeImage, ext: ".jpg"},
	"image/png":       {attachmentType: domain.AttachmentTypeImage, ext: ".png"},
	"image/webp":      {attachmentType: domain.AttachmentTypeImage, ext: ".webp"},
	"application/pdf": {attachmentType: domain.AttachmentTypePDF, ext: ".pdf"},
	"text/plain":      {attachmentType: domain.AttachmentTypeDocument, ext: ".txt"},
	"text/csv":        {attachmentType: domain.AttachmentTypeDocument, ext: ".csv"},
	"text/markdown":   {attachmentType: domain.AttachmentTypeDocument, ext: ".md"},
	"text/rtf":        {attachmentType: domain.AttachmentTypeDocument, ext: ".rtf"},
	"application/rtf": {attachmentType: domain.AttachmentTypeDocument, ext: ".rtf"},
	"application/msword": {
		attachmentType: domain.AttachmentTypeDocument,
		ext:            ".doc",
	},
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": {
		attachmentType: domain.AttachmentTypeDocument,
		ext:            ".docx",
	},
	"application/vnd.ms-excel": {
		attachmentType: domain.AttachmentTypeDocument,
		ext:            ".xls",
	},
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": {
		attachmentType: domain.AttachmentTypeDocument,
		ext:            ".xlsx",
	},
	"application/vnd.ms-powerpoint": {
		attachmentType: domain.AttachmentTypeDocument,
		ext:            ".ppt",
	},
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": {
		attachmentType: domain.AttachmentTypeDocument,
		ext:            ".pptx",
	},
	"application/vnd.oasis.opendocument.text": {
		attachmentType: domain.AttachmentTypeDocument,
		ext:            ".odt",
	},
	"application/vnd.oasis.opendocument.spreadsheet": {
		attachmentType: domain.AttachmentTypeDocument,
		ext:            ".ods",
	},
}

var eventExtMIMEFallback = map[string]string{
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".ppt":  "application/vnd.ms-powerpoint",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".odt":  "application/vnd.oasis.opendocument.text",
	".ods":  "application/vnd.oasis.opendocument.spreadsheet",
	".csv":  "text/csv",
	".md":   "text/markdown",
	".txt":  "text/plain",
	".rtf":  "application/rtf",
}

// UploadMedia validates permissions, file MIME/size, and uploads an event cover or attachment to S3.
func (s *Service) UploadMedia(
	ctx context.Context,
	p authx.Principal,
	filename, title string,
	data []byte,
) (domain.UploadEventMediaResponse, error) {
	allowed, err := s.canUploadEventMedia(ctx, p)
	if err != nil {
		return domain.UploadEventMediaResponse{}, err
	}
	if !allowed {
		return domain.UploadEventMediaResponse{}, domain.ErrForbidden
	}

	client := s.getS3Client()
	if client == nil {
		return domain.UploadEventMediaResponse{}, domain.ErrStorageUnconfigured
	}
	if len(data) == 0 {
		return domain.UploadEventMediaResponse{}, domain.ValidationError("file", "REQUIRED", "File is required.")
	}
	if len(data) > domain.MaxEventMediaBytes {
		return domain.UploadEventMediaResponse{}, domain.ValidationError("file", "FILE_TOO_LARGE", "File exceeds 20 MiB maximum size.")
	}

	attType, mimeType, ext, ok := detectEventMIME(filename, data)
	if !ok {
		return domain.UploadEventMediaResponse{}, domain.ValidationError("file", "INVALID_MIME", "Unsupported file type.")
	}

	now := time.Now().UTC()
	safeName := sanitizeEventFilename(filename, ext)
	key := fmt.Sprintf("events/%s/%04d/%02d/%s-%s", p.ParokiID.String(), now.Year(), now.Month(), uuid.NewString(), safeName)
	if err := client.PutObject(ctx, key, data, mimeType); err != nil {
		return domain.UploadEventMediaResponse{}, err
	}
	viewURL, downloadURL, err := client.ResolveURLs(key, time.Hour)
	if err != nil {
		return domain.UploadEventMediaResponse{}, err
	}

	resolvedTitle := strings.TrimSpace(title)
	if resolvedTitle == "" {
		resolvedTitle = strings.TrimSpace(filepath.Base(filename))
	}

	return domain.UploadEventMediaResponse{
		Type:        attType,
		Title:       resolvedTitle,
		S3Key:       key,
		ViewURL:     viewURL,
		DownloadURL: downloadURL,
		MimeType:    mimeType,
		SizeBytes:   int64(len(data)),
	}, nil
}

func (s *Service) canUploadEventMedia(ctx context.Context, p authx.Principal) (bool, error) {
	if isParokiAdm, err := s.isParokiAdmin(ctx, p); err != nil {
		return false, err
	} else if isParokiAdm {
		return true, nil
	}

	if isLiturgiAdm, err := s.isLiturgiAdmin(ctx, p); err != nil {
		return false, err
	} else if isLiturgiAdm {
		return true, nil
	}

	if s.orgs == nil {
		return false, nil
	}
	myOrgs, err := s.orgs.ListUserOrgs(ctx, p.ParokiID, p.UserID)
	if err != nil {
		return false, err
	}
	for _, o := range myOrgs {
		isAdm, err := s.isOrgAdmin(ctx, p, o.ID)
		if err != nil {
			return false, err
		}
		if isAdm {
			return true, nil
		}
	}
	return false, nil
}

func detectEventMIME(filename string, data []byte) (attType, mimeType, ext string, ok bool) {
	detected := http.DetectContentType(data[:min(512, len(data))])
	if semi := strings.IndexByte(detected, ';'); semi >= 0 {
		detected = strings.TrimSpace(detected[:semi])
	}
	fileExt := strings.ToLower(filepath.Ext(filename))
	if detected == "application/octet-stream" || detected == "application/zip" {
		if fallback, found := eventExtMIMEFallback[fileExt]; found {
			detected = fallback
		}
	} else if detected == "text/plain" && (fileExt == ".csv" || fileExt == ".md") {
		detected = eventExtMIMEFallback[fileExt]
	}
	m, found := eventAllowedMIME[detected]
	if !found {
		return "", "", "", false
	}
	return m.attachmentType, detected, m.ext, true
}

func sanitizeEventFilename(filename, fallbackExt string) string {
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
		cleanStem = cleanStem[:64]
	}
	cleanExt := strings.ToLower(ext)
	if cleanExt == "" {
		cleanExt = fallbackExt
	}
	return cleanStem + cleanExt
}

func validateHTTPURL(field string, raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		empty := ""
		return &empty, nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, domain.ValidationError(field, "INVALID_URL", "URL must use http:// or https://.")
	}
	return &trimmed, nil
}

func validateEventS3Key(field string, parokiID uuid.UUID, raw *string) (*string, error) {
	trimmed := trimOptString(raw)
	if trimmed == nil || *trimmed == "" {
		return trimmed, nil
	}
	expectedPrefix := fmt.Sprintf("events/%s/", parokiID)
	if !strings.HasPrefix(*trimmed, expectedPrefix) {
		return nil, domain.ValidationError(field, "INVALID_S3_KEY", "S3 key must belong to the active parish.")
	}
	return trimmed, nil
}

func validateAndConvertAttachments(parokiID uuid.UUID, items []domain.EventAttachment) ([]schema.EventAttachmentItem, error) {
	if len(items) > domain.MaxEventAttachments {
		return nil, domain.ValidationError("attachments", "TOO_MANY_ATTACHMENTS", "Maximum 10 attachments are allowed per event.")
	}
	if len(items) == 0 {
		return []schema.EventAttachmentItem{}, nil
	}
	out := make([]schema.EventAttachmentItem, 0, len(items))
	for i, item := range items {
		t := strings.ToLower(strings.TrimSpace(item.Type))
		switch t {
		case domain.AttachmentTypeImage, domain.AttachmentTypePDF, domain.AttachmentTypeDocument:
		default:
			return nil, domain.ValidationError(fmt.Sprintf("attachments[%d].type", i), "INVALID_ATTACHMENT_TYPE", "Attachment type must be image, pdf, or document.")
		}
		title := strings.TrimSpace(item.Title)
		if title == "" {
			return nil, domain.ValidationError(fmt.Sprintf("attachments[%d].title", i), "REQUIRED", "Attachment title is required.")
		}
		viewURL, err := validateHTTPURL(fmt.Sprintf("attachments[%d].viewUrl", i), &item.ViewURL)
		if err != nil {
			return nil, err
		}
		if viewURL == nil || *viewURL == "" {
			return nil, domain.ValidationError(fmt.Sprintf("attachments[%d].viewUrl", i), "REQUIRED", "Attachment viewUrl is required.")
		}
		var downloadURL string
		if strings.TrimSpace(item.DownloadURL) != "" {
			d, err := validateHTTPURL(fmt.Sprintf("attachments[%d].downloadUrl", i), &item.DownloadURL)
			if err != nil {
				return nil, err
			}
			downloadURL = *d
		}
		s3Key := strings.TrimSpace(item.S3Key)
		if s3Key != "" {
			if _, err := validateEventS3Key(fmt.Sprintf("attachments[%d].s3Key", i), parokiID, &s3Key); err != nil {
				return nil, err
			}
		}
		out = append(out, schema.EventAttachmentItem{
			Type:        t,
			Title:       title,
			S3Key:       s3Key,
			ViewURL:     *viewURL,
			DownloadURL: downloadURL,
			MimeType:    strings.TrimSpace(item.MimeType),
			SizeBytes:   item.SizeBytes,
		})
	}
	return out, nil
}

// BuildEventICS generates an RFC 5545 iCalendar (.ics) payload for eventID, enforcing event visibility.
func (s *Service) BuildEventICS(ctx context.Context, p authx.Principal, eventID uuid.UUID) ([]byte, error) {
	ev, err := s.GetEvent(ctx, p, eventID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format("20060102T150405Z")
	dtStart := ev.StartAt.UTC().Format("20060102T150405Z")
	dtEnd := ev.EndAt.UTC().Format("20060102T150405Z")

	var lines []string
	lines = append(lines,
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//Domus//Parish Events//EN",
		"CALSCALE:GREGORIAN",
		"METHOD:PUBLISH",
		"BEGIN:VEVENT",
		"UID:"+ev.ID.String()+"@domus",
		"DTSTAMP:"+now,
		"DTSTART:"+dtStart,
		"DTEND:"+dtEnd,
		"SUMMARY:"+escapeICSText(ev.Title),
	)

	var descParts []string
	if ev.Description != nil && strings.TrimSpace(*ev.Description) != "" {
		descParts = append(descParts, strings.TrimSpace(*ev.Description))
	}
	if ev.LocationURL != nil && strings.TrimSpace(*ev.LocationURL) != "" {
		descParts = append(descParts, "Tautan Lokasi: "+strings.TrimSpace(*ev.LocationURL))
	}
	if len(descParts) > 0 {
		lines = append(lines, "DESCRIPTION:"+escapeICSText(strings.Join(descParts, "\n\n")))
	}
	if ev.Location != nil && strings.TrimSpace(*ev.Location) != "" {
		lines = append(lines, "LOCATION:"+escapeICSText(strings.TrimSpace(*ev.Location)))
	}
	if ev.Place != nil && ev.Place.Latitude != nil && ev.Place.Longitude != nil {
		lines = append(lines, fmt.Sprintf("GEO:%.6f;%.6f", *ev.Place.Latitude, *ev.Place.Longitude))
	}
	if ev.LocationURL != nil && strings.TrimSpace(*ev.LocationURL) != "" {
		lines = append(lines, "URL:"+strings.TrimSpace(*ev.LocationURL))
	}
	if ev.Status == "cancelled" {
		lines = append(lines, "STATUS:CANCELLED")
	} else {
		lines = append(lines, "STATUS:CONFIRMED")
	}
	lines = append(lines, "END:VEVENT", "END:VCALENDAR", "")

	return []byte(strings.Join(lines, "\r\n")), nil
}

func escapeICSText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}
