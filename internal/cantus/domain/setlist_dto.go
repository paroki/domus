package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authz"
)

// PermSetlist is the Casbin resource permission for tenant-scoped cantus setlists.
var PermSetlist = authz.Permission("cantus", "setlists")

// MaxSetlistItems is the maximum number of items allowed in a single setlist.
const MaxSetlistItems = 100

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

// CantusSetlistItemResponse is the public API representation of a song entry in a Cantus setlist.
type CantusSetlistItemResponse struct {
	ID        uuid.UUID      `json:"id"`
	ParokiID  uuid.UUID      `json:"parokiId"`
	SetlistID uuid.UUID      `json:"setlistId"`
	Urutan    int            `json:"urutan"`
	Bagian    string         `json:"bagian"`
	CantusID  *uuid.UUID     `json:"cantusId,omitempty"`
	Sumber    *string        `json:"sumber,omitempty"`
	Nomor     *string        `json:"nomor,omitempty"`
	Judul     string         `json:"judul"`
	NadaDasar *string        `json:"nadaDasar,omitempty"`
	Note      *string        `json:"note,omitempty"`
	Lirik     *string        `json:"lirik,omitempty"`
	Media     []CantusMedia  `json:"media,omitempty"`
	Meta      map[string]any `json:"meta,omitempty"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

// CantusSetlistResponse is the summary API representation of a Cantus setlist.
type CantusSetlistResponse struct {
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

// CantusSetlistDetailResponse is the full API representation of a Cantus setlist with ordered items.
type CantusSetlistDetailResponse struct {
	ID          uuid.UUID                   `json:"id"`
	ParokiID    uuid.UUID                   `json:"parokiId"`
	OrgID       *uuid.UUID                  `json:"orgId,omitempty"`
	OrgName     *string                     `json:"orgName,omitempty"`
	Title       string                      `json:"title"`
	Description *string                     `json:"description,omitempty"`
	ItemCount   int                         `json:"itemCount"`
	CanManage   bool                        `json:"canManage"`
	Items       []CantusSetlistItemResponse `json:"items"`
	CreatedAt   time.Time                   `json:"createdAt"`
	UpdatedAt   time.Time                   `json:"updatedAt"`
}

// CantusSetlistSearchFilter filters setlist search results.
type CantusSetlistSearchFilter struct {
	OrgID          *uuid.UUID `json:"orgId,omitempty"`
	ParokiWideOnly *bool      `json:"parokiWideOnly,omitempty"`
	MyOrgsOnly     *bool      `json:"myOrgsOnly,omitempty"`
}

// SearchCantusSetlistRequest searches non-deleted setlists within the active paroki.
type SearchCantusSetlistRequest struct {
	Q      string                     `json:"q,omitempty"`
	Filter *CantusSetlistSearchFilter `json:"filter,omitempty"`
	Cursor string                     `json:"cursor,omitempty"`
	Limit  int                        `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// CreateCantusSetlistRequest creates a parish-wide or organization-owned setlist.
type CreateCantusSetlistRequest struct {
	OrgID       *uuid.UUID `json:"orgId,omitempty"`
	Title       string     `json:"title" validate:"required,min=1"`
	Description *string    `json:"description,omitempty"`
}

// UpdateCantusSetlistRequest updates a setlist's metadata.
type UpdateCantusSetlistRequest struct {
	Title            *string `json:"title,omitempty" validate:"omitempty,min=1"`
	Description      *string `json:"description,omitempty"`
	ClearDescription *bool   `json:"clearDescription,omitempty"`
}

// CloneCantusSetlistRequest clones an existing setlist into a parish-wide or org-owned destination.
type CloneCantusSetlistRequest struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	OrgID       *uuid.UUID `json:"orgId,omitempty"`
	ClearOrgID  *bool      `json:"clearOrgId,omitempty"`
}

// CreateCantusSetlistItemRequest adds a song entry to a setlist.
type CreateCantusSetlistItemRequest struct {
	Urutan    *int       `json:"urutan,omitempty"`
	Bagian    string     `json:"bagian" validate:"required"`
	CantusID  *uuid.UUID `json:"cantusId,omitempty"`
	Sumber    *string    `json:"sumber,omitempty"`
	Nomor     *string    `json:"nomor,omitempty"`
	Judul     string     `json:"judul,omitempty"`
	NadaDasar *string    `json:"nadaDasar,omitempty"`
	Note      *string    `json:"note,omitempty"`
}

// UpdateCantusSetlistItemRequest updates an existing song entry in a setlist.
type UpdateCantusSetlistItemRequest struct {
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

// ReorderCantusSetlistItemsRequest atomically sets item urutan 1..N.
type ReorderCantusSetlistItemsRequest struct {
	ItemIDs []uuid.UUID `json:"itemIds"`
}
