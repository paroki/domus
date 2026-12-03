package domain

import (
	"regexp"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authz"
)

// Feature-owned Casbin role and resource permissions.
var (
	RoleAdmin   = authz.Role("liturgi", "admin")
	PermJadwal  = authz.Permission("liturgi", "jadwal")
	PermBidang  = authz.Permission("liturgi", "bidang")
	PermPetugas = authz.Permission("liturgi", "petugas")
	PermLagu    = authz.Permission("liturgi", "lagu")
)

// BidangRoles is the fixed canonical order of the 6 liturgical bidang roles.
var BidangRoles = []string{
	"lektor",
	"mazmur",
	"pembagi-komuni",
	"misdinar",
	"organis",
	"kor",
}

// IsValidBidangRole reports whether slug is one of the 6 canonical bidang roles.
func IsValidBidangRole(slug string) bool {
	return slices.Contains(BidangRoles, slug)
}

// LiturgiBidangResponse is the public API representation of a parish liturgical bidang configuration.
type LiturgiBidangResponse struct {
	ID           *uuid.UUID `json:"id,omitempty"`
	ParokiID     uuid.UUID  `json:"parokiId"`
	RoleSlug     string     `json:"roleSlug"`
	OrgID        *uuid.UUID `json:"orgId,omitempty"`
	OrgName      *string    `json:"orgName,omitempty"`
	LeaderUserID *uuid.UUID `json:"leaderUserId,omitempty"`
	LeaderName   *string    `json:"leaderName,omitempty"`
	LeaderEmail  *string    `json:"leaderEmail,omitempty"`
	CanManage    bool       `json:"canManage"`
	CreatedAt    *time.Time `json:"createdAt,omitempty"`
	UpdatedAt    *time.Time `json:"updatedAt,omitempty"`
}

// UpdateLiturgiBidangRequest updates the assigned organization and/or leader user for a bidang role.
type UpdateLiturgiBidangRequest struct {
	OrgID             *uuid.UUID `json:"orgId,omitempty"`
	ClearOrgID        *bool      `json:"clearOrgId,omitempty"`
	LeaderUserID      *uuid.UUID `json:"leaderUserId,omitempty"`
	ClearLeaderUserID *bool      `json:"clearLeaderUserId,omitempty"`
}

// LiturgiPetugasResponse is the public API representation of a liturgical officer assignment.
type LiturgiPetugasResponse struct {
	ID                   uuid.UUID                                  `json:"id"`
	ParokiID             uuid.UUID                                  `json:"parokiId"`
	EventID              uuid.UUID                                  `json:"eventId"`
	Role                 string                                     `json:"role"`
	SlotLabel            *string                                    `json:"slotLabel,omitempty"`
	UserID               *uuid.UUID                                 `json:"userId,omitempty"`
	OrgID                *uuid.UUID                                 `json:"orgId,omitempty"`
	Name                 string                                     `json:"name"`
	Status               string                                     `json:"status"`
	Note                 *string                                    `json:"note,omitempty"`
	RespondedAt          *time.Time                                 `json:"respondedAt,omitempty"`
	RespondedBy          *uuid.UUID                                 `json:"respondedBy,omitempty"`
	SubstituteUserID     *uuid.UUID                                 `json:"substituteUserId,omitempty"`
	SubstituteOrgID      *uuid.UUID                                 `json:"substituteOrgId,omitempty"`
	SubstituteName       *string                                    `json:"substituteName,omitempty"`
	CanConfirm           bool                                       `json:"canConfirm"`
	CanEdit              bool                                       `json:"canEdit"`
	CanRespond           bool                                       `json:"canRespond"`
	CanApproveSubstitute bool                                       `json:"canApproveSubstitute"`
	CanConfirmMember     bool                                       `json:"canConfirmMember"`
	MyMemberConfirmation *LiturgiPetugasMemberConfirmationResponse  `json:"myMemberConfirmation,omitempty"`
	MemberConfirmations  []LiturgiPetugasMemberConfirmationResponse `json:"memberConfirmations,omitempty"`
	CreatedAt            time.Time                                  `json:"createdAt"`
	UpdatedAt            time.Time                                  `json:"updatedAt"`
}

// LiturgiPetugasMemberConfirmationResponse represents an individual org member's personal attendance confirmation for an org liturgy assignment.
type LiturgiPetugasMemberConfirmationResponse struct {
	ID          uuid.UUID `json:"id"`
	PetugasID   uuid.UUID `json:"petugasId"`
	UserID      uuid.UUID `json:"userId"`
	UserName    string    `json:"userName"`
	Status      string    `json:"status"`
	Note        *string   `json:"note,omitempty"`
	RespondedAt time.Time `json:"respondedAt"`
}

// LiturgiLaguResponse is the public API representation of a liturgical song entry.
type LiturgiLaguResponse struct {
	ID        uuid.UUID  `json:"id"`
	ParokiID  uuid.UUID  `json:"parokiId"`
	EventID   uuid.UUID  `json:"eventId"`
	Urutan    int        `json:"urutan"`
	Bagian    string     `json:"bagian"`
	CantusID  *uuid.UUID `json:"cantusId,omitempty"`
	Sumber    *string    `json:"sumber,omitempty"`
	Nomor     *string    `json:"nomor,omitempty"`
	Judul     string     `json:"judul"`
	NadaDasar *string    `json:"nadaDasar,omitempty"`
	Note      *string    `json:"note,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// LiturgiRSVPResponse represents the caller's RSVP for a Mass schedule.
type LiturgiRSVPResponse struct {
	ID        uuid.UUID `json:"id"`
	ParokiID  uuid.UUID `json:"parokiId"`
	EventID   uuid.UUID `json:"eventId"`
	UserID    uuid.UUID `json:"userId"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     *string   `json:"phone,omitempty"`
	OrgRole   string    `json:"orgRole,omitempty"`
	Status    string    `json:"status"`
	Note      *string   `json:"note,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// LiturgiRSVPSummaryResponse summarizes RSVP counts for a Mass schedule.
type LiturgiRSVPSummaryResponse struct {
	EventID            uuid.UUID `json:"eventId"`
	Going              int       `json:"going"`
	Maybe              int       `json:"maybe"`
	NotGoing           int       `json:"notGoing"`
	TotalResponded     int       `json:"totalResponded"`
	TotalActiveMembers int       `json:"totalActiveMembers"`
	Unresponded        int       `json:"unresponded"`
}

// LiturgiJadwalResponse is the public API representation of a parish Mass schedule.
type LiturgiJadwalResponse struct {
	ID                uuid.UUID                   `json:"id"`
	ParokiID          uuid.UUID                   `json:"parokiId"`
	CreatedBy         uuid.UUID                   `json:"createdBy"`
	Title             string                      `json:"title"`
	Description       *string                     `json:"description,omitempty"`
	Location          *string                     `json:"location,omitempty"`
	StartAt           time.Time                   `json:"startAt"`
	EndAt             time.Time                   `json:"endAt"`
	Visibility        string                      `json:"visibility"`
	RsvpEnabled       bool                        `json:"rsvpEnabled"`
	RsvpDeadline      *time.Time                  `json:"rsvpDeadline,omitempty"`
	Status            string                      `json:"status"`
	RsvpOpen          bool                        `json:"rsvpOpen"`
	CanRsvp           bool                        `json:"canRsvp"`
	MyRsvp            *LiturgiRSVPResponse        `json:"myRsvp,omitempty"`
	RsvpSummary       *LiturgiRSVPSummaryResponse `json:"rsvpSummary,omitempty"`
	CanManageSchedule bool                        `json:"canManageSchedule"`
	ManageableRoles   []string                    `json:"manageableRoles"`
	CanManageLagu     bool                        `json:"canManageLagu"`
	Petugas           []LiturgiPetugasResponse    `json:"petugas"`
	Lagu              []LiturgiLaguResponse       `json:"lagu"`
	CreatedAt         time.Time                   `json:"createdAt"`
	UpdatedAt         time.Time                   `json:"updatedAt"`
}

// LiturgiJadwalSearchFilter filters parish Mass schedule search results.
type LiturgiJadwalSearchFilter struct {
	From          *time.Time `json:"from,omitempty"`
	To            *time.Time `json:"to,omitempty"`
	EndFrom       *time.Time `json:"endFrom,omitempty"`
	Status        string     `json:"status,omitempty" validate:"omitempty,oneof=scheduled cancelled"`
	Role          string     `json:"role,omitempty"`
	AssignedToMe  *bool      `json:"assignedToMe,omitempty"`
	AssignedOrgID *uuid.UUID `json:"assignedOrgId,omitempty"`
	HasDeclined   *bool      `json:"hasDeclined,omitempty"`
}

// SearchLiturgiJadwalRequest searches parish Mass schedules in the active paroki.
type SearchLiturgiJadwalRequest struct {
	Q      string                     `json:"q,omitempty"`
	Filter *LiturgiJadwalSearchFilter `json:"filter,omitempty"`
	Cursor string                     `json:"cursor,omitempty"`
	Limit  int                        `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
}

// ListLiturgiTugasRequest filters the caller's personal liturgical duties.
type ListLiturgiTugasRequest struct {
	From        *time.Time `json:"from,omitempty"`
	To          *time.Time `json:"to,omitempty"`
	Role        string     `json:"role,omitempty"`
	Status      string     `json:"status,omitempty"`
	EventStatus string     `json:"eventStatus,omitempty"`
	Limit       int        `json:"limit,omitempty"`
}

// LiturgiTugasResponse represents a single flattened liturgical duty assigned to the caller.
type LiturgiTugasResponse struct {
	PetugasID            uuid.UUID                                  `json:"petugasId"`
	EventID              uuid.UUID                                  `json:"eventId"`
	EventTitle           string                                     `json:"eventTitle"`
	StartAt              time.Time                                  `json:"startAt"`
	EndAt                time.Time                                  `json:"endAt"`
	Location             *string                                    `json:"location,omitempty"`
	Role                 string                                     `json:"role"`
	SlotLabel            *string                                    `json:"slotLabel,omitempty"`
	Status               string                                     `json:"status"`
	AssignmentScope      string                                     `json:"assignmentScope"`
	AssignedName         string                                     `json:"assignedName"`
	BidangOrgID          *uuid.UUID                                 `json:"bidangOrgId,omitempty"`
	SubstituteName       *string                                    `json:"substituteName,omitempty"`
	CanRespond           bool                                       `json:"canRespond"`
	CanConfirmMember     bool                                       `json:"canConfirmMember"`
	MyMemberConfirmation *LiturgiPetugasMemberConfirmationResponse  `json:"myMemberConfirmation,omitempty"`
	MemberConfirmations  []LiturgiPetugasMemberConfirmationResponse `json:"memberConfirmations,omitempty"`
	Note                 *string                                    `json:"note,omitempty"`
}

// CreateLiturgiJadwalRequest creates a new parish-level Mass schedule.
type CreateLiturgiJadwalRequest struct {
	Title        string     `json:"title" validate:"required,min=1"`
	Description  *string    `json:"description,omitempty"`
	Location     *string    `json:"location,omitempty"`
	StartAt      time.Time  `json:"startAt" validate:"required"`
	EndAt        time.Time  `json:"endAt" validate:"required"`
	RsvpEnabled  *bool      `json:"rsvpEnabled,omitempty"`
	RsvpDeadline *time.Time `json:"rsvpDeadline,omitempty"`
}

// UpdateLiturgiJadwalRequest updates an existing parish-level Mass schedule.
type UpdateLiturgiJadwalRequest struct {
	Title             *string    `json:"title,omitempty" validate:"omitempty,min=1"`
	Description       *string    `json:"description,omitempty"`
	Location          *string    `json:"location,omitempty"`
	StartAt           *time.Time `json:"startAt,omitempty"`
	EndAt             *time.Time `json:"endAt,omitempty"`
	RsvpEnabled       *bool      `json:"rsvpEnabled,omitempty"`
	RsvpDeadline      *time.Time `json:"rsvpDeadline,omitempty"`
	ClearRsvpDeadline *bool      `json:"clearRsvpDeadline,omitempty"`
	Status            *string    `json:"status,omitempty" validate:"omitempty,oneof=scheduled cancelled"`
}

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

var songPartSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)

// IsValidSongPartSlug reports whether slug matches the allowed song part format.
func IsValidSongPartSlug(slug string) bool {
	return songPartSlugRe.MatchString(slug)
}

// IsDefaultSongPart reports whether slug is one of DefaultSongParts.
func IsDefaultSongPart(slug string) bool {
	return slices.Contains(DefaultSongParts, slug)
}

// CreateLiturgiPetugasRequest creates a liturgical officer assignment for a Mass schedule.
type CreateLiturgiPetugasRequest struct {
	Role      string     `json:"role" validate:"required"`
	SlotLabel *string    `json:"slotLabel,omitempty"`
	UserID    *uuid.UUID `json:"userId,omitempty"`
	OrgID     *uuid.UUID `json:"orgId,omitempty"`
	Name      string     `json:"name,omitempty"`
	Status    *string    `json:"status,omitempty" validate:"omitempty,oneof=assigned confirmed declined"`
	Note      *string    `json:"note,omitempty"`
}

// UpdateLiturgiPetugasRequest updates an existing liturgical officer assignment.
type UpdateLiturgiPetugasRequest struct {
	Role      *string    `json:"role,omitempty"`
	SlotLabel *string    `json:"slotLabel,omitempty"`
	UserID    *uuid.UUID `json:"userId,omitempty"`
	ClearUser *bool      `json:"clearUser,omitempty"`
	OrgID     *uuid.UUID `json:"orgId,omitempty"`
	ClearOrg  *bool      `json:"clearOrg,omitempty"`
	Name      *string    `json:"name,omitempty"`
	Status    *string    `json:"status,omitempty" validate:"omitempty,oneof=assigned confirmed declined"`
	Note      *string    `json:"note,omitempty"`
}

// RespondLiturgiPetugasRequest records an officer confirmation or decline (optionally with a substitute proposal).
type RespondLiturgiPetugasRequest struct {
	Status           string     `json:"status" validate:"required"`
	Note             *string    `json:"note,omitempty"`
	SubstituteUserID *uuid.UUID `json:"substituteUserId,omitempty"`
	SubstituteOrgID  *uuid.UUID `json:"substituteOrgId,omitempty"`
	SubstituteName   *string    `json:"substituteName,omitempty"`
}

// RespondLiturgiPetugasMemberRequest records an org member's personal attendance confirmation or decline.
type RespondLiturgiPetugasMemberRequest struct {
	Status string  `json:"status" validate:"required,oneof=confirmed declined"`
	Note   *string `json:"note,omitempty"`
}

// ApproveLiturgiPenggantiRequest promotes a proposed substitute onto the active assignment.
type ApproveLiturgiPenggantiRequest struct {
	MarkConfirmed bool `json:"markConfirmed"`
}

// CreateLiturgiLaguRequest creates a liturgical song entry for a Mass schedule.
type CreateLiturgiLaguRequest struct {
	Urutan    *int       `json:"urutan,omitempty"`
	Bagian    string     `json:"bagian" validate:"required"`
	CantusID  *uuid.UUID `json:"cantusId,omitempty"`
	Sumber    *string    `json:"sumber,omitempty"`
	Nomor     *string    `json:"nomor,omitempty"`
	Judul     string     `json:"judul,omitempty"`
	NadaDasar *string    `json:"nadaDasar,omitempty"`
	Note      *string    `json:"note,omitempty"`
}

// UpdateLiturgiLaguRequest updates a liturgical song entry for a Mass schedule.
type UpdateLiturgiLaguRequest struct {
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
