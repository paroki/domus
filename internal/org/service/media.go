package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/s3x"
)

// UploadMedia validates permissions, kind, image MIME/size, and uploads an org logo or cover to S3.
// S3 object path: orgs/<org_id>/static/<kind><ext>.
func (s *Service) UploadMedia(
	ctx context.Context,
	p authx.Principal,
	orgID uuid.UUID,
	kind string,
	data []byte,
) (domain.UploadOrgMediaResponse, error) {
	if _, err := s.repo.FindOrgInParoki(ctx, p.ParokiID, orgID); ent.IsNotFound(err) {
		return domain.UploadOrgMediaResponse{}, domain.ErrOrgNotFound
	} else if err != nil {
		return domain.UploadOrgMediaResponse{}, err
	}

	isOrgAdm, err := s.isOrgAdmin(p, orgID)
	if err != nil {
		return domain.UploadOrgMediaResponse{}, err
	}
	isParokiAdm, err := s.isParokiAdmin(p, p.ParokiID)
	if err != nil {
		return domain.UploadOrgMediaResponse{}, err
	}
	if !isOrgAdm && !isParokiAdm {
		return domain.UploadOrgMediaResponse{}, domain.ErrForbidden
	}

	normKind := strings.ToLower(strings.TrimSpace(kind))
	if normKind != "logo" && normKind != "cover" {
		return domain.UploadOrgMediaResponse{}, domain.ValidationError("kind", "INVALID_KIND", "Kind must be logo or cover.")
	}

	client := s.getS3Client()
	if client == nil {
		return domain.UploadOrgMediaResponse{}, domain.ErrStorageUnconfigured
	}
	if len(data) == 0 {
		return domain.UploadOrgMediaResponse{}, domain.ValidationError("file", "REQUIRED", "File is required.")
	}
	if len(data) > domain.MaxOrgMediaBytes {
		return domain.UploadOrgMediaResponse{}, domain.ValidationError("file", "FILE_TOO_LARGE", "File exceeds 10 MiB maximum size.")
	}

	mimeType, ext, ok := s3x.DetectImageMIME(data)
	if !ok {
		return domain.UploadOrgMediaResponse{}, domain.ValidationError("file", "INVALID_MIME", "Only JPEG, PNG, or WebP images are supported.")
	}

	key := fmt.Sprintf("orgs/%s/static/%s%s", orgID.String(), normKind, ext)
	if err := client.PutObject(ctx, key, data, mimeType); err != nil {
		return domain.UploadOrgMediaResponse{}, err
	}
	viewURL, downloadURL, err := client.ResolveURLs(key, time.Hour)
	if err != nil {
		return domain.UploadOrgMediaResponse{}, err
	}

	return domain.UploadOrgMediaResponse{
		Kind:        normKind,
		S3Key:       key,
		ViewURL:     viewURL,
		DownloadURL: downloadURL,
		MimeType:    mimeType,
		SizeBytes:   int64(len(data)),
	}, nil
}

func validateOrgS3Key(field string, orgID uuid.UUID, raw *string) (*string, error) {
	trimmed := trimOptString(raw)
	if trimmed == nil || *trimmed == "" {
		return trimmed, nil
	}
	expectedPrefix := fmt.Sprintf("orgs/%s/static/", orgID.String())
	if !strings.HasPrefix(*trimmed, expectedPrefix) {
		return nil, domain.ValidationError(field, "INVALID_S3_KEY", "S3 key must belong to this organization.")
	}
	return trimmed, nil
}
