package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	// MaxOrgMediaBytes caps uploaded organization logo/cover images at 10 MiB.
	MaxOrgMediaBytes = 10 << 20
)

// OrganizationResponse is the public API representation of an Organization.
type OrganizationResponse struct {
	ID                  uuid.UUID  `json:"id"`
	ParokiID            uuid.UUID  `json:"parokiId"`
	ParentID            *uuid.UUID `json:"parentId,omitempty"`
	WilayahID           *uuid.UUID `json:"wilayahId,omitempty"`
	LingkunganID        *uuid.UUID `json:"lingkunganId,omitempty"`
	Jenis               string     `json:"jenis"`
	Code                int        `json:"code"`
	Slug                string     `json:"slug"`
	Name                string     `json:"name"`
	Description         *string    `json:"description,omitempty"`
	LogoS3Key           *string    `json:"logoS3Key,omitempty"`
	LogoURL             *string    `json:"logoUrl,omitempty"`
	CoverS3Key          *string    `json:"coverS3Key,omitempty"`
	CoverURL            *string    `json:"coverUrl,omitempty"`
	Active              bool       `json:"active"`
	WhatsAppGroupJID    *string    `json:"whatsappGroupJid,omitempty"`
	WhatsAppLinkedAt    *time.Time `json:"whatsappLinkedAt,omitempty"`
	WhatsAppAgentPrompt *string    `json:"whatsappAgentPrompt,omitempty"`
	MyRole              *string    `json:"myRole,omitempty"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
}

// UploadOrgMediaResponse returns the S3 key and resolved URLs for an uploaded org logo or cover.
type UploadOrgMediaResponse struct {
	Kind        string `json:"kind"`
	S3Key       string `json:"s3Key"`
	ViewURL     string `json:"viewUrl"`
	DownloadURL string `json:"downloadUrl"`
	MimeType    string `json:"mimeType"`
	SizeBytes   int64  `json:"sizeBytes"`
}

// OrganizationSearchFilter filters organization search results.
type OrganizationSearchFilter struct {
	Jenis      string     `json:"jenis,omitempty" validate:"omitempty,oneof=struktural kategorial komunitas panitia"`
	Code       *int       `json:"code,omitempty"`
	Slug       string     `json:"slug,omitempty"`
	Active     *bool      `json:"active,omitempty"`
	ParentID   *uuid.UUID `json:"parentId,omitempty"`
	MyOrgsOnly *bool      `json:"myOrgsOnly,omitempty"`
}

// SearchOrganizationsRequest searches organizations within the active paroki.
type SearchOrganizationsRequest struct {
	Q      string                    `json:"q,omitempty"`
	Filter *OrganizationSearchFilter `json:"filter,omitempty"`
	Cursor string                    `json:"cursor,omitempty"`
	Limit  int                       `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateOrganizationRequest creates a new Organization in the active paroki.
type CreateOrganizationRequest struct {
	ParentID           *uuid.UUID `json:"parentId,omitempty"`
	WilayahID          *uuid.UUID `json:"wilayahId,omitempty"`
	LingkunganID       *uuid.UUID `json:"lingkunganId,omitempty"`
	Jenis              string     `json:"jenis,omitempty" validate:"omitempty,oneof=struktural kategorial komunitas panitia"`
	Code               int        `json:"code" validate:"required,gt=0"`
	Slug               string     `json:"slug" validate:"required"`
	Name               string     `json:"name" validate:"required,min=1"`
	Description        *string    `json:"description,omitempty"`
	Active             *bool      `json:"active,omitempty"`
	InitialAdminUserID *uuid.UUID `json:"initialAdminUserId,omitempty"`
	InitialAdminEmail  string     `json:"initialAdminEmail,omitempty" validate:"omitempty,email"`
	InitialAdminName   string     `json:"initialAdminName,omitempty"`
}

// UpdateOrganizationRequest updates an existing Organization.
type UpdateOrganizationRequest struct {
	ParentID            *uuid.UUID `json:"parentId,omitempty"`
	WilayahID           *uuid.UUID `json:"wilayahId,omitempty"`
	LingkunganID        *uuid.UUID `json:"lingkunganId,omitempty"`
	Jenis               *string    `json:"jenis,omitempty" validate:"omitempty,oneof=struktural kategorial komunitas panitia"`
	Code                *int       `json:"code,omitempty" validate:"omitempty,gt=0"`
	Slug                *string    `json:"slug,omitempty"`
	Name                *string    `json:"name,omitempty" validate:"omitempty,min=1"`
	Description         *string    `json:"description,omitempty"`
	LogoS3Key           *string    `json:"logoS3Key,omitempty"`
	CoverS3Key          *string    `json:"coverS3Key,omitempty"`
	Active              *bool      `json:"active,omitempty"`
	WhatsAppAgentPrompt *string    `json:"whatsappAgentPrompt,omitempty"`
}

// WhatsAppBindCodeResponse represents a generated one-time WhatsApp group bind code.
type WhatsAppBindCodeResponse struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
	Command   string    `json:"command"`
}

// OrgMemberResponse is the public API representation of an OrgMember joined with user info.
type OrgMemberResponse struct {
	ID        uuid.UUID `json:"id"`
	ParokiID  uuid.UUID `json:"parokiId"`
	OrgID     uuid.UUID `json:"orgId"`
	UserID    uuid.UUID `json:"userId"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Phone     *string   `json:"phone,omitempty"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// OrgMemberSearchFilter filters organization member search results.
type OrgMemberSearchFilter struct {
	Role   string `json:"role,omitempty" validate:"omitempty,oneof=admin member"`
	Status string `json:"status,omitempty" validate:"omitempty,oneof=active inactive"`
}

// SearchOrgMembersRequest searches members of an Organization.
type SearchOrgMembersRequest struct {
	Q      string                 `json:"q,omitempty"`
	Filter *OrgMemberSearchFilter `json:"filter,omitempty"`
	Cursor string                 `json:"cursor,omitempty"`
	Limit  int                    `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// AddOrgMemberRequest adds an existing or onboarded user as a member of an Organization.
type AddOrgMemberRequest struct {
	UserID *uuid.UUID `json:"userId,omitempty"`
	Email  string     `json:"email,omitempty" validate:"omitempty,email"`
	Name   string     `json:"name,omitempty"`
	Phone  *string    `json:"phone,omitempty"`
	Role   string     `json:"role,omitempty" validate:"omitempty,oneof=admin member"`
	Status string     `json:"status,omitempty" validate:"omitempty,oneof=active inactive"`
}

// UpdateOrgMemberRequest updates an organization member's role or status.
type UpdateOrgMemberRequest struct {
	Role   *string `json:"role,omitempty" validate:"omitempty,oneof=admin member"`
	Status *string `json:"status,omitempty" validate:"omitempty,oneof=active inactive"`
}

// OrgInviteResponse is the public API representation of an OrgInvite.
type OrgInviteResponse struct {
	ID        uuid.UUID  `json:"id"`
	ParokiID  uuid.UUID  `json:"parokiId"`
	OrgID     uuid.UUID  `json:"orgId"`
	Code      string     `json:"code"`
	Role      string     `json:"role"`
	MaxUses   *int       `json:"maxUses,omitempty"`
	UsedCount int        `json:"usedCount"`
	ExpiresAt time.Time  `json:"expiresAt"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
	CreatedBy uuid.UUID  `json:"createdBy"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// OrgInvitePreviewResponse is the public preview representation of an OrgInvite.
type OrgInvitePreviewResponse struct {
	Code       string    `json:"code"`
	OrgID      uuid.UUID `json:"orgId"`
	OrgCode    string    `json:"orgCode"`
	OrgName    string    `json:"orgName"`
	OrgJenis   string    `json:"orgJenis"`
	ParokiID   uuid.UUID `json:"parokiId"`
	ParokiCode string    `json:"parokiCode"`
	ParokiName string    `json:"parokiName"`
	Role       string    `json:"role"`
	ExpiresAt  time.Time `json:"expiresAt"`
	Status     string    `json:"status"`
	Valid      bool      `json:"valid"`
}

// CreateOrgInviteRequest creates a new time-limited multi-use invite code for an Organization.
type CreateOrgInviteRequest struct {
	Code       string `json:"code,omitempty"`
	Role       string `json:"role,omitempty" validate:"omitempty,oneof=admin member"`
	MaxUses    *int   `json:"maxUses,omitempty" validate:"omitempty,min=1"`
	TTLSeconds *int   `json:"ttlSeconds,omitempty"`
}

// OrgPeriodeResponse is the public API representation of an OrgPeriode.
type OrgPeriodeResponse struct {
	ID             uuid.UUID `json:"id"`
	ParokiID       uuid.UUID `json:"parokiId"`
	OrgID          uuid.UUID `json:"orgId"`
	Kode           string    `json:"kode"`
	Nama           string    `json:"nama"`
	TanggalMulai   string    `json:"tanggalMulai"`
	TanggalSelesai string    `json:"tanggalSelesai"`
	Status         string    `json:"status"`
	IsCurrent      bool      `json:"isCurrent"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// OrgPeriodeSearchFilter filters organization period search results.
type OrgPeriodeSearchFilter struct {
	Status    string `json:"status,omitempty" validate:"omitempty,oneof=open closed"`
	IsCurrent *bool  `json:"isCurrent,omitempty"`
}

// SearchOrgPeriodeRequest searches periods of an Organization.
type SearchOrgPeriodeRequest struct {
	Q      string                  `json:"q,omitempty"`
	Filter *OrgPeriodeSearchFilter `json:"filter,omitempty"`
	Cursor string                  `json:"cursor,omitempty"`
	Limit  int                     `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateOrgPeriodeRequest creates a new OrgPeriode for an Organization.
type CreateOrgPeriodeRequest struct {
	Kode           string `json:"kode" validate:"required"`
	Nama           string `json:"nama" validate:"required,min=1"`
	TanggalMulai   string `json:"tanggalMulai" validate:"required"`
	TanggalSelesai string `json:"tanggalSelesai" validate:"required"`
	Status         string `json:"status,omitempty" validate:"omitempty,oneof=open closed"`
	IsCurrent      bool   `json:"isCurrent,omitempty"`
}

// UpdateOrgPeriodeRequest updates mutable fields of an OrgPeriode.
type UpdateOrgPeriodeRequest struct {
	Kode           *string `json:"kode,omitempty"`
	Nama           *string `json:"nama,omitempty" validate:"omitempty,min=1"`
	TanggalMulai   *string `json:"tanggalMulai,omitempty"`
	TanggalSelesai *string `json:"tanggalSelesai,omitempty"`
	Status         *string `json:"status,omitempty" validate:"omitempty,oneof=open closed"`
	IsCurrent      *bool   `json:"isCurrent,omitempty"`
}

// OrgJabatanResponse is the public API representation of an OrgJabatan.
type OrgJabatanResponse struct {
	ID        uuid.UUID  `json:"id"`
	ParokiID  uuid.UUID  `json:"parokiId"`
	OrgID     uuid.UUID  `json:"orgId"`
	PeriodeID uuid.UUID  `json:"periodeId"`
	ParentID  *uuid.UUID `json:"parentId,omitempty"`
	Jabatan   string     `json:"jabatan"`
	UserID    *uuid.UUID `json:"userId,omitempty"`
	UmatID    *uuid.UUID `json:"umatId,omitempty"`
	Nama      *string    `json:"nama,omitempty"`
	StartDate *string    `json:"startDate,omitempty"`
	EndDate   *string    `json:"endDate,omitempty"`
	Urutan    int        `json:"urutan"`
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// OrgJabatanSearchFilter filters organization position search results.
type OrgJabatanSearchFilter struct {
	PeriodeID *uuid.UUID `json:"periodeId,omitempty"`
	ParentID  *uuid.UUID `json:"parentId,omitempty"`
	UserID    *uuid.UUID `json:"userId,omitempty"`
	UmatID    *uuid.UUID `json:"umatId,omitempty"`
	Jabatan   string     `json:"jabatan,omitempty"`
	Active    *bool      `json:"active,omitempty"`
}

// SearchOrgJabatanRequest searches positions of an Organization.
type SearchOrgJabatanRequest struct {
	Q      string                  `json:"q,omitempty"`
	Filter *OrgJabatanSearchFilter `json:"filter,omitempty"`
	Cursor string                  `json:"cursor,omitempty"`
	Limit  int                     `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateOrgJabatanRequest creates a position node in an Organization period.
type CreateOrgJabatanRequest struct {
	PeriodeID uuid.UUID  `json:"periodeId" validate:"required"`
	ParentID  *uuid.UUID `json:"parentId,omitempty"`
	Jabatan   string     `json:"jabatan" validate:"required,min=1"`
	UserID    *uuid.UUID `json:"userId,omitempty"`
	UmatID    *uuid.UUID `json:"umatId,omitempty"`
	Nama      *string    `json:"nama,omitempty"`
	StartDate *string    `json:"startDate,omitempty"`
	EndDate   *string    `json:"endDate,omitempty"`
	Urutan    *int       `json:"urutan,omitempty"`
	Active    *bool      `json:"active,omitempty"`
}

// UpdateOrgJabatanRequest updates mutable fields of an OrgJabatan.
type UpdateOrgJabatanRequest struct {
	ParentID       *uuid.UUID `json:"parentId,omitempty"`
	ClearParentID  bool       `json:"clearParentId,omitempty"`
	Jabatan        *string    `json:"jabatan,omitempty" validate:"omitempty,min=1"`
	UserID         *uuid.UUID `json:"userId,omitempty"`
	ClearUserID    bool       `json:"clearUserId,omitempty"`
	UmatID         *uuid.UUID `json:"umatId,omitempty"`
	ClearUmatID    bool       `json:"clearUmatId,omitempty"`
	Nama           *string    `json:"nama,omitempty"`
	ClearNama      bool       `json:"clearNama,omitempty"`
	StartDate      *string    `json:"startDate,omitempty"`
	ClearStartDate bool       `json:"clearStartDate,omitempty"`
	EndDate        *string    `json:"endDate,omitempty"`
	ClearEndDate   bool       `json:"clearEndDate,omitempty"`
	Urutan         *int       `json:"urutan,omitempty"`
	Active         *bool      `json:"active,omitempty"`
}

// OrgInviteSearchFilter filters organization invite search results.
type OrgInviteSearchFilter struct {
	Status string `json:"status,omitempty" validate:"omitempty,oneof=active expired revoked exhausted"`
}

// SearchOrgInvitesRequest searches invite links for an Organization.
type SearchOrgInvitesRequest struct {
	Filter *OrgInviteSearchFilter `json:"filter,omitempty"`
	Cursor string                 `json:"cursor,omitempty"`
	Limit  int                    `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// RedeemOrgInviteResponse is returned upon successful invite redemption.
type RedeemOrgInviteResponse struct {
	Organization OrganizationResponse `json:"organization"`
	Membership   OrgMemberResponse    `json:"membership"`
	ParokiID     uuid.UUID            `json:"parokiId"`
}
