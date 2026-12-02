package domain

import (
	"time"

	"github.com/google/uuid"
)

// TenantResponse is the public API representation of a Tenant workspace hydrated with directory metadata.
type TenantResponse struct {
	ID            uuid.UUID      `json:"id"`
	ScopeType     string         `json:"scopeType"`
	KeuskupanID   uuid.UUID      `json:"keuskupanId"`
	ParokiID      *uuid.UUID     `json:"parokiId,omitempty"`
	Status        string         `json:"status"`
	Timezone      string         `json:"timezone"`
	LogoURL       *string        `json:"logoUrl,omitempty"`
	KopSurat      *string        `json:"kopSurat,omitempty"`
	Settings      map[string]any `json:"settings,omitempty"`
	Kode          string         `json:"kode"`
	Nama          string         `json:"nama"`
	KeuskupanNama *string        `json:"keuskupanNama,omitempty"`
	Alamat        *string        `json:"alamat,omitempty"`
	Telepon       *string        `json:"telepon,omitempty"`
	Email         *string        `json:"email,omitempty"`
	Website       *string        `json:"website,omitempty"`
	CanManage     bool           `json:"canManage"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
}

// TenantSearchFilter filters tenant search results.
type TenantSearchFilter struct {
	ScopeType   string     `json:"scopeType,omitempty" validate:"omitempty,oneof=keuskupan paroki"`
	KeuskupanID *uuid.UUID `json:"keuskupanId,omitempty"`
	ParokiID    *uuid.UUID `json:"parokiId,omitempty"`
	Status      string     `json:"status,omitempty" validate:"omitempty,oneof=active suspended"`
}

// SearchTenantsRequest searches tenants with optional query, filter, and cursor pagination.
type SearchTenantsRequest struct {
	Q      string              `json:"q,omitempty"`
	Filter *TenantSearchFilter `json:"filter,omitempty"`
	Cursor string              `json:"cursor,omitempty"`
	Limit  int                 `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateTenantRequest creates or reactivates a Tenant workspace.
type CreateTenantRequest struct {
	ScopeType   string         `json:"scopeType" validate:"required,oneof=keuskupan paroki"`
	KeuskupanID uuid.UUID      `json:"keuskupanId" validate:"required"`
	ParokiID    *uuid.UUID     `json:"parokiId,omitempty"`
	Status      string         `json:"status,omitempty" validate:"omitempty,oneof=active suspended"`
	Timezone    *string        `json:"timezone,omitempty"`
	LogoURL     *string        `json:"logoUrl,omitempty"`
	KopSurat    *string        `json:"kopSurat,omitempty"`
	Settings    map[string]any `json:"settings,omitempty"`
}

// UpdateTenantRequest updates a Tenant workspace's operational profile or status.
type UpdateTenantRequest struct {
	Status   *string        `json:"status,omitempty" validate:"omitempty,oneof=active suspended"`
	Timezone *string        `json:"timezone,omitempty"`
	LogoURL  *string        `json:"logoUrl,omitempty"`
	KopSurat *string        `json:"kopSurat,omitempty"`
	Settings map[string]any `json:"settings,omitempty"`
}

// TenantMemberResponse is the public API representation of a TenantMember joined with user info.
type TenantMemberResponse struct {
	ID           uuid.UUID `json:"id"`
	TenantID     uuid.UUID `json:"tenantId"`
	UserID       uuid.UUID `json:"userId"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	Phone        *string   `json:"phone,omitempty"`
	Role         string    `json:"role"`
	UmatAdmin    bool      `json:"umatAdmin"`
	LiturgiAdmin bool      `json:"liturgiAdmin"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// TenantMemberSearchFilter filters tenant member search results.
type TenantMemberSearchFilter struct {
	Role         string `json:"role,omitempty" validate:"omitempty,oneof=admin member"`
	UmatAdmin    *bool  `json:"umatAdmin,omitempty"`
	LiturgiAdmin *bool  `json:"liturgiAdmin,omitempty"`
}

// SearchTenantMembersRequest searches members of a Tenant.
type SearchTenantMembersRequest struct {
	Q      string                    `json:"q,omitempty"`
	Filter *TenantMemberSearchFilter `json:"filter,omitempty"`
	Cursor string                    `json:"cursor,omitempty"`
	Limit  int                       `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// AddTenantMemberRequest adds an existing or invited user as a member of a Tenant.
type AddTenantMemberRequest struct {
	UserID       *uuid.UUID `json:"userId,omitempty"`
	Email        string     `json:"email,omitempty" validate:"omitempty,email"`
	Name         string     `json:"name,omitempty"`
	Phone        *string    `json:"phone,omitempty"`
	Role         string     `json:"role,omitempty" validate:"omitempty,oneof=admin member"`
	UmatAdmin    *bool      `json:"umatAdmin,omitempty"`
	LiturgiAdmin *bool      `json:"liturgiAdmin,omitempty"`
}

// UpdateTenantMemberRequest updates a tenant member's role or specialist admin flags.
type UpdateTenantMemberRequest struct {
	Role         *string `json:"role,omitempty" validate:"omitempty,oneof=admin member"`
	UmatAdmin    *bool   `json:"umatAdmin,omitempty"`
	LiturgiAdmin *bool   `json:"liturgiAdmin,omitempty"`
}

// TenantWilayahResponse is the public API representation of a Wilayah.
type TenantWilayahResponse struct {
	ID                 uuid.UUID `json:"id"`
	ParokiID           uuid.UUID `json:"parokiId"`
	Jenis              string    `json:"jenis"`
	Kode               int       `json:"kode"`
	Slug               string    `json:"slug"`
	Nama               string    `json:"nama"`
	Koordinator        *string   `json:"koordinator,omitempty"`
	TeleponKoordinator *string   `json:"teleponKoordinator,omitempty"`
	Active             bool      `json:"active"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

// TenantWilayahSearchFilter filters wilayah search results.
type TenantWilayahSearchFilter struct {
	Jenis  string `json:"jenis,omitempty" validate:"omitempty,oneof=wilayah stasi"`
	Kode   *int   `json:"kode,omitempty"`
	Slug   string `json:"slug,omitempty"`
	Active *bool  `json:"active,omitempty"`
}

// TenantSearchWilayahRequest searches wilayah within the active paroki.
type TenantSearchWilayahRequest struct {
	Q      string                     `json:"q,omitempty"`
	Filter *TenantWilayahSearchFilter `json:"filter,omitempty"`
	Cursor string                     `json:"cursor,omitempty"`
	Limit  int                        `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// TenantCreateWilayahRequest creates a new Wilayah or Stasi in the active paroki.
type TenantCreateWilayahRequest struct {
	Jenis              string  `json:"jenis,omitempty" validate:"omitempty,oneof=wilayah stasi"`
	Kode               int     `json:"kode" validate:"required,gt=0"`
	Slug               string  `json:"slug" validate:"required"`
	Nama               string  `json:"nama" validate:"required,min=1"`
	Koordinator        *string `json:"koordinator,omitempty"`
	TeleponKoordinator *string `json:"teleponKoordinator,omitempty"`
}

// TenantUpdateWilayahRequest updates an existing Wilayah or Stasi.
type TenantUpdateWilayahRequest struct {
	Jenis              *string `json:"jenis,omitempty" validate:"omitempty,oneof=wilayah stasi"`
	Kode               *int    `json:"kode,omitempty" validate:"omitempty,gt=0"`
	Slug               *string `json:"slug,omitempty"`
	Nama               *string `json:"nama,omitempty" validate:"omitempty,min=1"`
	Koordinator        *string `json:"koordinator,omitempty"`
	TeleponKoordinator *string `json:"teleponKoordinator,omitempty"`
	Active             *bool   `json:"active,omitempty"`
}

// TenantLingkunganResponse is the public API representation of a Lingkungan.
type TenantLingkunganResponse struct {
	ID           uuid.UUID `json:"id"`
	ParokiID     uuid.UUID `json:"parokiId"`
	WilayahID    uuid.UUID `json:"wilayahId"`
	Kode         int       `json:"kode"`
	Slug         string    `json:"slug"`
	Nama         string    `json:"nama"`
	Pelindung    *string   `json:"pelindung,omitempty"`
	Ketua        *string   `json:"ketua,omitempty"`
	TeleponKetua *string   `json:"teleponKetua,omitempty"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// TenantLingkunganSearchFilter filters lingkungan search results.
type TenantLingkunganSearchFilter struct {
	WilayahID *uuid.UUID `json:"wilayahId,omitempty"`
	Kode      *int       `json:"kode,omitempty"`
	Slug      string     `json:"slug,omitempty"`
	Active    *bool      `json:"active,omitempty"`
}

// TenantSearchLingkunganRequest searches lingkungan within the active paroki.
type TenantSearchLingkunganRequest struct {
	Q      string                        `json:"q,omitempty"`
	Filter *TenantLingkunganSearchFilter `json:"filter,omitempty"`
	Cursor string                        `json:"cursor,omitempty"`
	Limit  int                           `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// TenantCreateLingkunganRequest creates a new Lingkungan in the active paroki.
type TenantCreateLingkunganRequest struct {
	WilayahID    uuid.UUID `json:"wilayahId" validate:"required"`
	Kode         int       `json:"kode" validate:"required,gt=0"`
	Slug         string    `json:"slug" validate:"required"`
	Nama         string    `json:"nama" validate:"required,min=1"`
	Pelindung    *string   `json:"pelindung,omitempty"`
	Ketua        *string   `json:"ketua,omitempty"`
	TeleponKetua *string   `json:"teleponKetua,omitempty"`
}

// TenantUpdateLingkunganRequest updates an existing Lingkungan.
type TenantUpdateLingkunganRequest struct {
	WilayahID    *uuid.UUID `json:"wilayahId,omitempty"`
	Kode         *int       `json:"kode,omitempty" validate:"omitempty,gt=0"`
	Slug         *string    `json:"slug,omitempty"`
	Nama         *string    `json:"nama,omitempty" validate:"omitempty,min=1"`
	Pelindung    *string    `json:"pelindung,omitempty"`
	Ketua        *string    `json:"ketua,omitempty"`
	TeleponKetua *string    `json:"teleponKetua,omitempty"`
	Active       *bool      `json:"active,omitempty"`
}
