package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// DefaultSongParts is the canonical list of default liturgical song part slugs.
var DefaultSongParts = []string{
	"pembuka",
	"kyrie",
	"gloria",
	"mazmur",
	"bpi",
	"persembahan",
	"sanctus",
	"pater-noster",
	"agnus-dei",
	"komuni",
	"madah-syukur",
	"penutup",
	"lainnya",
}

// DefaultSongPartUrutan returns the 1-based canonical order for a default song part, or 0 for custom parts.
func DefaultSongPartUrutan(bagian string) int {
	if idx := slices.Index(DefaultSongParts, strings.ToLower(strings.TrimSpace(bagian))); idx >= 0 {
		return idx + 1
	}
	return 0
}

// DaftarLaguItemResponse is the public API representation of a song entry in a Daftar Lagu.
type DaftarLaguItemResponse struct {
	ID           uuid.UUID  `json:"id"`
	ParokiID     uuid.UUID  `json:"parokiId"`
	DaftarLaguID uuid.UUID  `json:"daftarLaguId"`
	Urutan       int        `json:"urutan"`
	Bagian       string     `json:"bagian"`
	CantusID     *uuid.UUID `json:"cantusId,omitempty"`
	Sumber       *string    `json:"sumber,omitempty"`
	Nomor        *string    `json:"nomor,omitempty"`
	Judul        string     `json:"judul"`
	NadaDasar    *string    `json:"nadaDasar,omitempty"`
	Note         *string    `json:"note,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

// DaftarLaguResponse is the summary API representation of a Daftar Lagu.
type DaftarLaguResponse struct {
	ID          uuid.UUID  `json:"id"`
	ParokiID    uuid.UUID  `json:"parokiId"`
	OrgID       *uuid.UUID `json:"orgId,omitempty"`
	OrgName     *string    `json:"orgName,omitempty"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	ItemCount   int        `json:"itemCount"`
	CanManage   bool       `json:"canManage"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// DaftarLaguDetailResponse is the full API representation of a Daftar Lagu with ordered items.
type DaftarLaguDetailResponse struct {
	ID          uuid.UUID                `json:"id"`
	ParokiID    uuid.UUID                `json:"parokiId"`
	OrgID       *uuid.UUID               `json:"orgId,omitempty"`
	OrgName     *string                  `json:"orgName,omitempty"`
	Title       string                   `json:"title"`
	Description *string                  `json:"description,omitempty"`
	ItemCount   int                      `json:"itemCount"`
	CanManage   bool                     `json:"canManage"`
	Items       []DaftarLaguItemResponse `json:"items"`
	CreatedAt   time.Time                `json:"createdAt"`
	UpdatedAt   time.Time                `json:"updatedAt"`
}

// DaftarLaguSearchFilter filters daftar lagu search results.
type DaftarLaguSearchFilter struct {
	OrgID          *uuid.UUID `json:"orgId,omitempty"`
	ParokiWideOnly *bool      `json:"parokiWideOnly,omitempty"`
	MyOrgsOnly     *bool      `json:"myOrgsOnly,omitempty"`
}

// SearchDaftarLaguRequest searches non-deleted daftar lagu within the active paroki.
type SearchDaftarLaguRequest struct {
	Q      string                  `json:"q,omitempty"`
	Filter *DaftarLaguSearchFilter `json:"filter,omitempty"`
	Cursor string                  `json:"cursor,omitempty"`
	Limit  int                     `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateDaftarLaguRequest creates a parish-wide or organization-owned Daftar Lagu.
type CreateDaftarLaguRequest struct {
	OrgID       *uuid.UUID `json:"orgId,omitempty"`
	Title       string     `json:"title" validate:"required,min=1"`
	Description *string    `json:"description,omitempty"`
}

// UpdateDaftarLaguRequest updates a Daftar Lagu's metadata.
type UpdateDaftarLaguRequest struct {
	Title            *string `json:"title,omitempty" validate:"omitempty,min=1"`
	Description      *string `json:"description,omitempty"`
	ClearDescription *bool   `json:"clearDescription,omitempty"`
}

// CreateDaftarLaguItemRequest adds a song entry to a Daftar Lagu.
type CreateDaftarLaguItemRequest struct {
	Urutan    *int       `json:"urutan,omitempty"`
	Bagian    string     `json:"bagian" validate:"required"`
	CantusID  *uuid.UUID `json:"cantusId,omitempty"`
	Sumber    *string    `json:"sumber,omitempty"`
	Nomor     *string    `json:"nomor,omitempty"`
	Judul     string     `json:"judul,omitempty"`
	NadaDasar *string    `json:"nadaDasar,omitempty"`
	Note      *string    `json:"note,omitempty"`
}

// UpdateDaftarLaguItemRequest updates an existing song entry in a Daftar Lagu.
type UpdateDaftarLaguItemRequest struct {
	Urutan        *int       `json:"urutan,omitempty"`
	Bagian        *string    `json:"bagian,omitempty"`
	CantusID      *uuid.UUID `json:"cantusId,omitempty"`
	ClearCantusID *bool      `json:"clearCantusId,omitempty"`
	Sumber        *string    `json:"sumber,omitempty"`
	Nomor         *string    `json:"nomor,omitempty"`
	Judul         *string    `json:"judul,omitempty"`
	NadaDasar     *string    `json:"nadaDasar,omitempty"`
	Note          *string    `json:"note,omitempty"`
}
