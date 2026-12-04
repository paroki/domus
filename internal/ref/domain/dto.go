package domain

import (
	"time"

	"github.com/google/uuid"
)

// KeuskupanResponse is the public API representation of a Keuskupan.
type KeuskupanResponse struct {
	ID          uuid.UUID  `json:"id"`
	Kode        int        `json:"kode"`
	Slug        string     `json:"slug"`
	Nama        string     `json:"nama"`
	Uskup       *string    `json:"uskup,omitempty"`
	Alamat      *string    `json:"alamat,omitempty"`
	KotaID      *uuid.UUID `json:"kotaId,omitempty"`
	KecamatanID *uuid.UUID `json:"kecamatanId,omitempty"`
	KelurahanID *uuid.UUID `json:"kelurahanId,omitempty"`
	Telepon     *string    `json:"telepon,omitempty"`
	Fax         *string    `json:"fax,omitempty"`
	Email       *string    `json:"email,omitempty"`
	Website     *string    `json:"website,omitempty"`
	Latitude    *float64   `json:"latitude,omitempty"`
	Longitude   *float64   `json:"longitude,omitempty"`
	Active      bool       `json:"active"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// KeuskupanSearchFilter filters keuskupan search results.
type KeuskupanSearchFilter struct {
	Kode   *int   `json:"kode,omitempty"`
	Slug   string `json:"slug,omitempty"`
	Active *bool  `json:"active,omitempty"`
}

// SearchKeuskupanRequest searches keuskupan with optional query, filter, and cursor pagination.
type SearchKeuskupanRequest struct {
	Q      string                 `json:"q,omitempty"`
	Filter *KeuskupanSearchFilter `json:"filter,omitempty"`
	Cursor string                 `json:"cursor,omitempty"`
	Limit  int                    `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateKeuskupanRequest creates a new Keuskupan.
type CreateKeuskupanRequest struct {
	Kode        int        `json:"kode" validate:"required,gt=0"`
	Slug        string     `json:"slug" validate:"required"`
	Nama        string     `json:"nama" validate:"required,min=1"`
	Uskup       *string    `json:"uskup,omitempty"`
	Alamat      *string    `json:"alamat,omitempty"`
	KotaID      *uuid.UUID `json:"kotaId,omitempty"`
	KecamatanID *uuid.UUID `json:"kecamatanId,omitempty"`
	KelurahanID *uuid.UUID `json:"kelurahanId,omitempty"`
	Telepon     *string    `json:"telepon,omitempty"`
	Fax         *string    `json:"fax,omitempty"`
	Email       *string    `json:"email,omitempty" validate:"omitempty,email"`
	Website     *string    `json:"website,omitempty"`
	Latitude    *float64   `json:"latitude,omitempty"`
	Longitude   *float64   `json:"longitude,omitempty"`
	Active      *bool      `json:"active,omitempty"`
}

// UpdateKeuskupanRequest updates an existing Keuskupan.
type UpdateKeuskupanRequest struct {
	Kode             *int       `json:"kode,omitempty" validate:"omitempty,gt=0"`
	Slug             *string    `json:"slug,omitempty"`
	Nama             *string    `json:"nama,omitempty" validate:"omitempty,min=1"`
	Uskup            *string    `json:"uskup,omitempty"`
	Alamat           *string    `json:"alamat,omitempty"`
	KotaID           *uuid.UUID `json:"kotaId,omitempty"`
	KecamatanID      *uuid.UUID `json:"kecamatanId,omitempty"`
	KelurahanID      *uuid.UUID `json:"kelurahanId,omitempty"`
	Telepon          *string    `json:"telepon,omitempty"`
	Fax              *string    `json:"fax,omitempty"`
	Email            *string    `json:"email,omitempty" validate:"omitempty,email"`
	Website          *string    `json:"website,omitempty"`
	Latitude         *float64   `json:"latitude,omitempty"`
	Longitude        *float64   `json:"longitude,omitempty"`
	ClearCoordinates *bool      `json:"clearCoordinates,omitempty"`
	Active           *bool      `json:"active,omitempty"`
}

const (
	// MaxParokiMediaBytes caps uploaded parish logo/cover images at 10 MiB.
	MaxParokiMediaBytes = 10 << 20
)

// ParokiResponse is the public API representation of a Paroki.
type ParokiResponse struct {
	ID           uuid.UUID  `json:"id"`
	KeuskupanID  uuid.UUID  `json:"keuskupanId"`
	KevikepanID  *uuid.UUID `json:"kevikepanId,omitempty"`
	IndukID      *uuid.UUID `json:"indukId,omitempty"`
	Kode         int        `json:"kode"`
	Slug         string     `json:"slug"`
	KodeResmi    *string    `json:"kodeResmi,omitempty"`
	Nama         string     `json:"nama"`
	Pelindung    *string    `json:"pelindung,omitempty"`
	Pastor       *string    `json:"pastor,omitempty"`
	Alamat       *string    `json:"alamat,omitempty"`
	KotaID       *uuid.UUID `json:"kotaId,omitempty"`
	KecamatanID  *uuid.UUID `json:"kecamatanId,omitempty"`
	KelurahanID  *uuid.UUID `json:"kelurahanId,omitempty"`
	Telepon      *string    `json:"telepon,omitempty"`
	Fax          *string    `json:"fax,omitempty"`
	Email        *string    `json:"email,omitempty"`
	Website      *string    `json:"website,omitempty"`
	Latitude     *float64   `json:"latitude,omitempty"`
	Longitude    *float64   `json:"longitude,omitempty"`
	StatusParoki *string    `json:"statusParoki,omitempty"`
	LogoS3Key    *string    `json:"logoS3Key,omitempty"`
	LogoURL      *string    `json:"logoUrl,omitempty"`
	CoverS3Key   *string    `json:"coverS3Key,omitempty"`
	CoverURL     *string    `json:"coverUrl,omitempty"`
	Active       bool       `json:"active"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

// UploadParokiMediaResponse returns the S3 key and resolved URLs for an uploaded parish logo or cover.
type UploadParokiMediaResponse struct {
	Kind        string `json:"kind"`
	S3Key       string `json:"s3Key"`
	ViewURL     string `json:"viewUrl"`
	DownloadURL string `json:"downloadUrl"`
	MimeType    string `json:"mimeType"`
	SizeBytes   int64  `json:"sizeBytes"`
}

// ParokiSearchFilter filters paroki search results.
type ParokiSearchFilter struct {
	KeuskupanID *uuid.UUID `json:"keuskupanId,omitempty"`
	KevikepanID *uuid.UUID `json:"kevikepanId,omitempty"`
	Kode        *int       `json:"kode,omitempty"`
	Slug        string     `json:"slug,omitempty"`
	Active      *bool      `json:"active,omitempty"`
	MemberOnly  *bool      `json:"memberOnly,omitempty"`
}

// SearchParokiRequest searches paroki with optional query, filter, and cursor pagination.
type SearchParokiRequest struct {
	Q      string              `json:"q,omitempty"`
	Filter *ParokiSearchFilter `json:"filter,omitempty"`
	Cursor string              `json:"cursor,omitempty"`
	Limit  int                 `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateParokiRequest creates a new Paroki.
type CreateParokiRequest struct {
	KeuskupanID  uuid.UUID  `json:"keuskupanId" validate:"required"`
	KevikepanID  *uuid.UUID `json:"kevikepanId,omitempty"`
	IndukID      *uuid.UUID `json:"indukId,omitempty"`
	Kode         int        `json:"kode" validate:"required,gt=0"`
	Slug         string     `json:"slug" validate:"required"`
	KodeResmi    *string    `json:"kodeResmi,omitempty"`
	Nama         string     `json:"nama" validate:"required,min=1"`
	Pelindung    *string    `json:"pelindung,omitempty"`
	Pastor       *string    `json:"pastor,omitempty"`
	Alamat       *string    `json:"alamat,omitempty"`
	KotaID       *uuid.UUID `json:"kotaId,omitempty"`
	KecamatanID  *uuid.UUID `json:"kecamatanId,omitempty"`
	KelurahanID  *uuid.UUID `json:"kelurahanId,omitempty"`
	Telepon      *string    `json:"telepon,omitempty"`
	Fax          *string    `json:"fax,omitempty"`
	Email        *string    `json:"email,omitempty" validate:"omitempty,email"`
	Website      *string    `json:"website,omitempty"`
	Latitude     *float64   `json:"latitude,omitempty"`
	Longitude    *float64   `json:"longitude,omitempty"`
	StatusParoki *string    `json:"statusParoki,omitempty"`
	Active       *bool      `json:"active,omitempty"`
}

// UpdateParokiRequest updates a Paroki (super-admin fields or paroki profile).
type UpdateParokiRequest struct {
	KeuskupanID      *uuid.UUID `json:"keuskupanId,omitempty"`
	KevikepanID      *uuid.UUID `json:"kevikepanId,omitempty"`
	IndukID          *uuid.UUID `json:"indukId,omitempty"`
	Kode             *int       `json:"kode,omitempty" validate:"omitempty,gt=0"`
	Slug             *string    `json:"slug,omitempty"`
	KodeResmi        *string    `json:"kodeResmi,omitempty"`
	Nama             *string    `json:"nama,omitempty" validate:"omitempty,min=1"`
	Pelindung        *string    `json:"pelindung,omitempty"`
	Pastor           *string    `json:"pastor,omitempty"`
	Alamat           *string    `json:"alamat,omitempty"`
	KotaID           *uuid.UUID `json:"kotaId,omitempty"`
	KecamatanID      *uuid.UUID `json:"kecamatanId,omitempty"`
	KelurahanID      *uuid.UUID `json:"kelurahanId,omitempty"`
	Telepon          *string    `json:"telepon,omitempty"`
	Fax              *string    `json:"fax,omitempty"`
	Email            *string    `json:"email,omitempty" validate:"omitempty,email"`
	Website          *string    `json:"website,omitempty"`
	Latitude         *float64   `json:"latitude,omitempty"`
	Longitude        *float64   `json:"longitude,omitempty"`
	ClearCoordinates *bool      `json:"clearCoordinates,omitempty"`
	StatusParoki     *string    `json:"statusParoki,omitempty"`
	LogoS3Key        *string    `json:"logoS3Key,omitempty"`
	CoverS3Key       *string    `json:"coverS3Key,omitempty"`
	Active           *bool      `json:"active,omitempty"`
}

// LookupResponse is the public API representation of a Lookup.
type LookupResponse struct {
	ID        uuid.UUID  `json:"id"`
	ParokiID  *uuid.UUID `json:"parokiId,omitempty"`
	Category  string     `json:"category"`
	Code      string     `json:"code"`
	Label     string     `json:"label"`
	SortOrder int        `json:"sortOrder"`
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// LookupSearchFilter filters lookup search results.
type LookupSearchFilter struct {
	Category string `json:"category,omitempty"`
	Code     string `json:"code,omitempty"`
	Active   *bool  `json:"active,omitempty"`
	Scope    string `json:"scope,omitempty" validate:"omitempty,oneof=all global paroki"`
}

// SearchLookupsRequest searches global and/or paroki lookups.
type SearchLookupsRequest struct {
	Q      string              `json:"q,omitempty"`
	Filter *LookupSearchFilter `json:"filter,omitempty"`
	Cursor string              `json:"cursor,omitempty"`
	Limit  int                 `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateLookupRequest creates a global or paroki-scoped Lookup.
type CreateLookupRequest struct {
	Category  string `json:"category" validate:"required"`
	Code      string `json:"code" validate:"required"`
	Label     string `json:"label" validate:"required,min=1"`
	SortOrder int    `json:"sortOrder,omitempty"`
	Global    bool   `json:"global,omitempty"`
}

// UpdateLookupRequest updates an existing Lookup.
type UpdateLookupRequest struct {
	Category  *string `json:"category,omitempty"`
	Code      *string `json:"code,omitempty"`
	Label     *string `json:"label,omitempty" validate:"omitempty,min=1"`
	SortOrder *int    `json:"sortOrder,omitempty"`
	Active    *bool   `json:"active,omitempty"`
}

// KevikepanResponse is the public API representation of a Kevikepan.
type KevikepanResponse struct {
	ID          uuid.UUID `json:"id"`
	KeuskupanID uuid.UUID `json:"keuskupanId"`
	Kode        int       `json:"kode"`
	Slug        string    `json:"slug"`
	Nama        string    `json:"nama"`
	Vikep       *string   `json:"vikep,omitempty"`
	Alamat      *string   `json:"alamat,omitempty"`
	Telepon     *string   `json:"telepon,omitempty"`
	Email       *string   `json:"email,omitempty"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// KevikepanSearchFilter filters kevikepan search results.
type KevikepanSearchFilter struct {
	KeuskupanID *uuid.UUID `json:"keuskupanId,omitempty"`
	Kode        *int       `json:"kode,omitempty"`
	Slug        string     `json:"slug,omitempty"`
	Active      *bool      `json:"active,omitempty"`
}

// SearchKevikepanRequest searches kevikepan with optional query, filter, and cursor pagination.
type SearchKevikepanRequest struct {
	Q      string                 `json:"q,omitempty"`
	Filter *KevikepanSearchFilter `json:"filter,omitempty"`
	Cursor string                 `json:"cursor,omitempty"`
	Limit  int                    `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateKevikepanRequest creates a new Kevikepan.
type CreateKevikepanRequest struct {
	KeuskupanID uuid.UUID `json:"keuskupanId" validate:"required"`
	Kode        int       `json:"kode" validate:"required,gt=0"`
	Slug        string    `json:"slug" validate:"required"`
	Nama        string    `json:"nama" validate:"required,min=1"`
	Vikep       *string   `json:"vikep,omitempty"`
	Alamat      *string   `json:"alamat,omitempty"`
	Telepon     *string   `json:"telepon,omitempty"`
	Email       *string   `json:"email,omitempty" validate:"omitempty,email"`
	Active      *bool     `json:"active,omitempty"`
}

// UpdateKevikepanRequest updates an existing Kevikepan.
type UpdateKevikepanRequest struct {
	KeuskupanID *uuid.UUID `json:"keuskupanId,omitempty"`
	Kode        *int       `json:"kode,omitempty" validate:"omitempty,gt=0"`
	Slug        *string    `json:"slug,omitempty"`
	Nama        *string    `json:"nama,omitempty" validate:"omitempty,min=1"`
	Vikep       *string    `json:"vikep,omitempty"`
	Alamat      *string    `json:"alamat,omitempty"`
	Telepon     *string    `json:"telepon,omitempty"`
	Email       *string    `json:"email,omitempty" validate:"omitempty,email"`
	Active      *bool      `json:"active,omitempty"`
}

// KotaResponse is the public API representation of a Kota.
type KotaResponse struct {
	ID        uuid.UUID `json:"id"`
	Kode      int       `json:"kode"`
	Slug      string    `json:"slug"`
	Nama      string    `json:"nama"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// KotaSearchFilter filters kota search results.
type KotaSearchFilter struct {
	Kode   *int   `json:"kode,omitempty"`
	Slug   string `json:"slug,omitempty"`
	Active *bool  `json:"active,omitempty"`
}

// SearchKotaRequest searches kota with optional query, filter, and cursor pagination.
type SearchKotaRequest struct {
	Q      string            `json:"q,omitempty"`
	Filter *KotaSearchFilter `json:"filter,omitempty"`
	Cursor string            `json:"cursor,omitempty"`
	Limit  int               `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateKotaRequest creates a new Kota.
type CreateKotaRequest struct {
	Kode   int    `json:"kode" validate:"required,gt=0"`
	Slug   string `json:"slug" validate:"required"`
	Nama   string `json:"nama" validate:"required,min=1"`
	Active *bool  `json:"active,omitempty"`
}

// UpdateKotaRequest updates an existing Kota.
type UpdateKotaRequest struct {
	Kode   *int    `json:"kode,omitempty" validate:"omitempty,gt=0"`
	Slug   *string `json:"slug,omitempty"`
	Nama   *string `json:"nama,omitempty" validate:"omitempty,min=1"`
	Active *bool   `json:"active,omitempty"`
}

// KecamatanResponse is the public API representation of a Kecamatan.
type KecamatanResponse struct {
	ID        uuid.UUID `json:"id"`
	KotaID    uuid.UUID `json:"kotaId"`
	Kode      int       `json:"kode"`
	Slug      string    `json:"slug"`
	Nama      string    `json:"nama"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// KecamatanSearchFilter filters kecamatan search results.
type KecamatanSearchFilter struct {
	KotaID *uuid.UUID `json:"kotaId,omitempty"`
	Kode   *int       `json:"kode,omitempty"`
	Slug   string     `json:"slug,omitempty"`
	Active *bool      `json:"active,omitempty"`
}

// SearchKecamatanRequest searches kecamatan with optional query, filter, and cursor pagination.
type SearchKecamatanRequest struct {
	Q      string                 `json:"q,omitempty"`
	Filter *KecamatanSearchFilter `json:"filter,omitempty"`
	Cursor string                 `json:"cursor,omitempty"`
	Limit  int                    `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateKecamatanRequest creates a new Kecamatan.
type CreateKecamatanRequest struct {
	KotaID uuid.UUID `json:"kotaId" validate:"required"`
	Kode   int       `json:"kode" validate:"required,gt=0"`
	Slug   string    `json:"slug" validate:"required"`
	Nama   string    `json:"nama" validate:"required,min=1"`
	Active *bool     `json:"active,omitempty"`
}

// UpdateKecamatanRequest updates an existing Kecamatan.
type UpdateKecamatanRequest struct {
	KotaID *uuid.UUID `json:"kotaId,omitempty"`
	Kode   *int       `json:"kode,omitempty" validate:"omitempty,gt=0"`
	Slug   *string    `json:"slug,omitempty"`
	Nama   *string    `json:"nama,omitempty" validate:"omitempty,min=1"`
	Active *bool      `json:"active,omitempty"`
}

// KelurahanResponse is the public API representation of a Kelurahan.
type KelurahanResponse struct {
	ID          uuid.UUID `json:"id"`
	KecamatanID uuid.UUID `json:"kecamatanId"`
	Kode        int       `json:"kode"`
	Slug        string    `json:"slug"`
	Nama        string    `json:"nama"`
	KodePos     *string   `json:"kodePos,omitempty"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// KelurahanSearchFilter filters kelurahan search results.
type KelurahanSearchFilter struct {
	KecamatanID *uuid.UUID `json:"kecamatanId,omitempty"`
	Kode        *int       `json:"kode,omitempty"`
	Slug        string     `json:"slug,omitempty"`
	Active      *bool      `json:"active,omitempty"`
}

// SearchKelurahanRequest searches kelurahan with optional query, filter, and cursor pagination.
type SearchKelurahanRequest struct {
	Q      string                 `json:"q,omitempty"`
	Filter *KelurahanSearchFilter `json:"filter,omitempty"`
	Cursor string                 `json:"cursor,omitempty"`
	Limit  int                    `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateKelurahanRequest creates a new Kelurahan.
type CreateKelurahanRequest struct {
	KecamatanID uuid.UUID `json:"kecamatanId" validate:"required"`
	Kode        int       `json:"kode" validate:"required,gt=0"`
	Slug        string    `json:"slug" validate:"required"`
	Nama        string    `json:"nama" validate:"required,min=1"`
	KodePos     *string   `json:"kodePos,omitempty"`
	Active      *bool     `json:"active,omitempty"`
}

// UpdateKelurahanRequest updates an existing Kelurahan.
type UpdateKelurahanRequest struct {
	KecamatanID *uuid.UUID `json:"kecamatanId,omitempty"`
	Kode        *int       `json:"kode,omitempty" validate:"omitempty,gt=0"`
	Slug        *string    `json:"slug,omitempty"`
	Nama        *string    `json:"nama,omitempty" validate:"omitempty,min=1"`
	KodePos     *string    `json:"kodePos,omitempty"`
	Active      *bool      `json:"active,omitempty"`
}
