package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/ref/domain"
)

// UploadParokiMedia validates permissions, kind, image MIME/size, and uploads a parish logo or cover to S3.
// S3 object path: parish/<paroki_id>/static/<kind><ext>.
func (s *Service) UploadParokiMedia(
	ctx context.Context,
	p authx.Principal,
	parokiID uuid.UUID,
	kind string,
	data []byte,
) (domain.UploadParokiMediaResponse, error) {
	existing, err := s.repo.FindParokiByID(ctx, parokiID)
	if ent.IsNotFound(err) {
		return domain.UploadParokiMediaResponse{}, domain.ErrParokiNotFound
	}
	if err != nil {
		return domain.UploadParokiMediaResponse{}, err
	}

	if !s.isSuperAdmin(p) {
		isKeuskupanAdm, err := s.isKeuskupanAdmin(p, existing.KeuskupanID)
		if err != nil {
			return domain.UploadParokiMediaResponse{}, err
		}
		if !isKeuskupanAdm {
			isParokiAdm, err := s.isParokiAdmin(p, parokiID)
			if err != nil {
				return domain.UploadParokiMediaResponse{}, err
			}
			if !isParokiAdm {
				return domain.UploadParokiMediaResponse{}, domain.ErrRefForbidden
			}
		}
	}

	normKind := strings.ToLower(strings.TrimSpace(kind))
	if normKind != "logo" && normKind != "cover" {
		return domain.UploadParokiMediaResponse{}, domain.ValidationError("kind", "INVALID_KIND", "Kind must be logo or cover.")
	}

	client := s.getS3Client()
	if client == nil {
		return domain.UploadParokiMediaResponse{}, domain.ErrStorageUnconfigured
	}
	if len(data) == 0 {
		return domain.UploadParokiMediaResponse{}, domain.ValidationError("file", "REQUIRED", "File is required.")
	}
	if len(data) > domain.MaxParokiMediaBytes {
		return domain.UploadParokiMediaResponse{}, domain.ValidationError("file", "FILE_TOO_LARGE", "File exceeds 10 MiB maximum size.")
	}

	mimeType, ext, ok := s3x.DetectImageMIME(data)
	if !ok {
		return domain.UploadParokiMediaResponse{}, domain.ValidationError("file", "INVALID_MIME", "Only JPEG, PNG, or WebP images are supported.")
	}

	key := fmt.Sprintf("parish/%s/static/%s%s", parokiID.String(), normKind, ext)
	if err := client.PutObject(ctx, key, data, mimeType); err != nil {
		return domain.UploadParokiMediaResponse{}, err
	}
	viewURL, downloadURL, err := client.ResolveURLs(key, time.Hour)
	if err != nil {
		return domain.UploadParokiMediaResponse{}, err
	}

	return domain.UploadParokiMediaResponse{
		Kind:        normKind,
		S3Key:       key,
		ViewURL:     viewURL,
		DownloadURL: downloadURL,
		MimeType:    mimeType,
		SizeBytes:   int64(len(data)),
	}, nil
}

func validateParokiS3Key(field string, parokiID uuid.UUID, raw *string) (*string, error) {
	trimmed := trimOptString(raw)
	if trimmed == nil || *trimmed == "" {
		return trimmed, nil
	}
	expectedPrefix := fmt.Sprintf("parish/%s/static/", parokiID.String())
	if !strings.HasPrefix(*trimmed, expectedPrefix) {
		return nil, domain.ValidationError(field, "INVALID_S3_KEY", "S3 key must belong to this parish.")
	}
	return trimmed, nil
}
