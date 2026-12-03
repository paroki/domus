package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authz"
)

// Feature-owned Casbin role and resource permission constants.
var (
	RoleAdmin  = authz.Role("cantus", "admin")
	PermCantus = authz.Permission("cantus", "cantus")
)

// Cantus jenis and media type constants.
const (
	JenisLagu   = "lagu"
	JenisMazmur = "mazmur"
	JenisProfan = "profan"

	StatusDraft     = "draft"
	StatusPublished = "published"

	MediaTypeImage = "image"
	MediaTypePDF   = "pdf"
	MediaTypeAudio = "audio"
	MediaTypeVideo = "video"

	// MaxCantusMediaBytes is the maximum allowed size (20 MiB) for uploaded cantus media files.
	MaxCantusMediaBytes = 20 * 1024 * 1024
)

// UploadCantusMediaResponse represents the result of uploading a cantus media file to S3.
type UploadCantusMediaResponse struct {
	Type        string `json:"type"`
	Title       string `json:"title,omitempty"`
	S3Key       string `json:"s3Key"`
	ViewURL     string `json:"viewUrl"`
	DownloadURL string `json:"downloadUrl"`
	MimeType    string `json:"mimeType"`
	SizeBytes   int64  `json:"sizeBytes"`
}

// CantusMedia represents a single media attachment on a cantus entry.
type CantusMedia struct {
	Type        string `json:"type"`
	Title       string `json:"title,omitempty"`
	ViewURL     string `json:"viewUrl,omitempty"`
	DownloadURL string `json:"downloadUrl,omitempty"`
	S3Key       string `json:"s3Key,omitempty"`
}

// CantusResponse is the public API representation of a Cantus entry.
type CantusResponse struct {
	ID        uuid.UUID         `json:"id"`
	Slug      string            `json:"slug"`
	Jenis     string            `json:"jenis"`
	Sumber    *string           `json:"sumber,omitempty"`
	Nomor     *string           `json:"nomor,omitempty"`
	Judul     string            `json:"judul"`
	Kategori  *string           `json:"kategori,omitempty"`
	Tag       []string          `json:"tag"`
	NadaDasar *string           `json:"nadaDasar,omitempty"`
	Lirik     *string           `json:"lirik,omitempty"`
	Kredit    map[string]string `json:"kredit,omitempty"`
	Media     []CantusMedia     `json:"media,omitempty"`
	Meta      map[string]any    `json:"meta,omitempty"`
	Status    string            `json:"status"`
	CanManage bool              `json:"canManage"`
	CreatedBy *uuid.UUID        `json:"createdBy,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

// CantusSearchFilter filters cantus catalog searches.
type CantusSearchFilter struct {
	Slug      string `json:"slug,omitempty"`
	Jenis     string `json:"jenis,omitempty" validate:"omitempty,oneof=lagu mazmur profan"`
	Sumber    string `json:"sumber,omitempty"`
	Nomor     string `json:"nomor,omitempty"`
	Kategori  string `json:"kategori,omitempty"`
	Tag       string `json:"tag,omitempty"`
	NadaDasar string `json:"nadaDasar,omitempty"`
	Status    string `json:"status,omitempty" validate:"omitempty,oneof=draft published"`
}

// SearchCantusRequest searches the global cantus catalog with query, filters, and cursor pagination.
type SearchCantusRequest struct {
	Q      string              `json:"q,omitempty"`
	Filter *CantusSearchFilter `json:"filter,omitempty"`
	Cursor string              `json:"cursor,omitempty"`
	Limit  int                 `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateCantusRequest creates (or reactivates by slug) a global cantus entry.
type CreateCantusRequest struct {
	Slug        string            `json:"slug" validate:"required"`
	Jenis       string            `json:"jenis" validate:"required,oneof=lagu mazmur profan"`
	Sumber      *string           `json:"sumber,omitempty"`
	Nomor       *string           `json:"nomor,omitempty"`
	Judul       string            `json:"judul" validate:"required,min=1"`
	Kategori    *string           `json:"kategori,omitempty"`
	Tag         []string          `json:"tag,omitempty"`
	NadaDasar   *string           `json:"nadaDasar,omitempty"`
	Lirik       *string           `json:"lirik,omitempty"`
	Kredit      map[string]string `json:"kredit,omitempty"`
	Media       []CantusMedia     `json:"media,omitempty"`
	Meta        map[string]any    `json:"meta,omitempty"`
	Status      *string           `json:"status,omitempty" validate:"omitempty,oneof=draft published"`
	SourceS3Key *string           `json:"sourceS3Key,omitempty"`
	MediaTitle  *string           `json:"mediaTitle,omitempty"`
}

// UpdateCantusRequest partially updates a global cantus entry.
type UpdateCantusRequest struct {
	Slug        *string           `json:"slug,omitempty"`
	Jenis       *string           `json:"jenis,omitempty" validate:"omitempty,oneof=lagu mazmur profan"`
	Sumber      *string           `json:"sumber,omitempty"`
	Nomor       *string           `json:"nomor,omitempty"`
	Judul       *string           `json:"judul,omitempty"`
	Kategori    *string           `json:"kategori,omitempty"`
	Tag         []string          `json:"tag,omitempty"`
	NadaDasar   *string           `json:"nadaDasar,omitempty"`
	Lirik       *string           `json:"lirik,omitempty"`
	Kredit      map[string]string `json:"kredit,omitempty"`
	Media       []CantusMedia     `json:"media,omitempty"`
	Meta        map[string]any    `json:"meta,omitempty"`
	Status      *string           `json:"status,omitempty" validate:"omitempty,oneof=draft published"`
	SourceS3Key *string           `json:"sourceS3Key,omitempty"`
	MediaTitle  *string           `json:"mediaTitle,omitempty"`
}

// PartiturExtractInput carries raw PDF bytes and optional extraction hints for AI partitur parsing.
type PartiturExtractInput struct {
	Data     []byte `json:"-"`
	Filename string `json:"filename,omitempty"`
	Hints    string `json:"hints,omitempty"`
}

// ExtractedCantusDraft represents a single song, psalm, or BPI entry extracted from a partitur PDF.
type ExtractedCantusDraft struct {
	SuggestedSlug string            `json:"suggestedSlug"`
	Jenis         string            `json:"jenis"`
	Sumber        *string           `json:"sumber,omitempty"`
	Nomor         *string           `json:"nomor,omitempty"`
	Judul         string            `json:"judul"`
	Kategori      *string           `json:"kategori,omitempty"`
	Tag           []string          `json:"tag,omitempty"`
	NadaDasar     *string           `json:"nadaDasar,omitempty"`
	Lirik         *string           `json:"lirik,omitempty"`
	Kredit        map[string]string `json:"kredit,omitempty"`
	Meta          map[string]any    `json:"meta,omitempty"`
	Warnings      []string          `json:"warnings,omitempty"`
}

// PartiturExtractOutput holds one or more extracted cantus drafts from a partitur PDF.
type PartiturExtractOutput struct {
	Songs       []ExtractedCantusDraft `json:"songs"`
	PageCount   int                    `json:"pageCount,omitempty"`
	Warnings    []string               `json:"warnings,omitempty"`
	SourceS3Key string                 `json:"sourceS3Key,omitempty"`
}

// ExtractPartiturPDFRequest specifies exactly one PDF source to fetch, validate, and extract.
type ExtractPartiturPDFRequest struct {
	S3Key      string `json:"s3Key,omitempty"`
	PDFURL     string `json:"pdfUrl,omitempty"`
	Base64Data string `json:"base64Data,omitempty"`
	Filename   string `json:"filename,omitempty"`
	Hints      string `json:"hints,omitempty"`
}

// PartiturExtractor extracts structured cantus drafts from a partitur PDF via AI Vision.
type PartiturExtractor interface {
	ExtractCantusPartitur(ctx context.Context, in PartiturExtractInput) (PartiturExtractOutput, error)
}
