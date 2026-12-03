package liturgi

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/liturgi/domain"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user"
)

// MCPLiturgiPetugas is the MCP-safe representation of a liturgical officer assignment.
type MCPLiturgiPetugas struct {
	ID                   string  `json:"id"`
	ParokiID             string  `json:"parokiId"`
	EventID              string  `json:"eventId"`
	Role                 string  `json:"role"`
	SlotLabel            *string `json:"slotLabel,omitempty"`
	UserID               *string `json:"userId,omitempty"`
	OrgID                *string `json:"orgId,omitempty"`
	Name                 string  `json:"name"`
	Status               string  `json:"status"`
	Note                 *string `json:"note,omitempty"`
	RespondedAt          *string `json:"respondedAt,omitempty"`
	RespondedBy          *string `json:"respondedBy,omitempty"`
	SubstituteUserID     *string `json:"substituteUserId,omitempty"`
	SubstituteOrgID      *string `json:"substituteOrgId,omitempty"`
	SubstituteName       *string `json:"substituteName,omitempty"`
	CanConfirm           bool    `json:"canConfirm"`
	CanEdit              bool    `json:"canEdit"`
	CanRespond           bool    `json:"canRespond"`
	CanApproveSubstitute bool    `json:"canApproveSubstitute"`
	CreatedAt            string  `json:"createdAt"`
	UpdatedAt            string  `json:"updatedAt"`
}

// MCPLiturgiLagu is the MCP-safe representation of a liturgical song entry.
type MCPLiturgiLagu struct {
	ID        string  `json:"id"`
	ParokiID  string  `json:"parokiId"`
	EventID   string  `json:"eventId"`
	Urutan    int     `json:"urutan"`
	Bagian    string  `json:"bagian"`
	CantusID  *string `json:"cantusId,omitempty"`
	Sumber    *string `json:"sumber,omitempty"`
	Nomor     *string `json:"nomor,omitempty"`
	Judul     string  `json:"judul"`
	NadaDasar *string `json:"nadaDasar,omitempty"`
	Note      *string `json:"note,omitempty"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// MCPLiturgiJadwal is the MCP-safe representation of a parish Mass schedule.
type MCPLiturgiJadwal struct {
	ID                string              `json:"id"`
	ParokiID          string              `json:"parokiId"`
	CreatedBy         string              `json:"createdBy"`
	Title             string              `json:"title"`
	Description       *string             `json:"description,omitempty"`
	Location          *string             `json:"location,omitempty"`
	StartAt           string              `json:"startAt"`
	EndAt             string              `json:"endAt"`
	Timezone          string              `json:"timezone"`
	Visibility        string              `json:"visibility"`
	RsvpEnabled       bool                `json:"rsvpEnabled"`
	RsvpDeadline      *string             `json:"rsvpDeadline,omitempty"`
	Status            string              `json:"status"`
	RsvpOpen          bool                `json:"rsvpOpen"`
	CanRsvp           bool                `json:"canRsvp"`
	CanManageSchedule bool                `json:"canManageSchedule"`
	ManageableRoles   []string            `json:"manageableRoles"`
	CanManageLagu     bool                `json:"canManageLagu"`
	Petugas           []MCPLiturgiPetugas `json:"petugas"`
	Lagu              []MCPLiturgiLagu    `json:"lagu"`
	CreatedAt         string              `json:"createdAt"`
	UpdatedAt         string              `json:"updatedAt"`
}

// LiturgiListJadwalInput is the input schema for liturgi_list_misa.
type LiturgiListJadwalInput struct {
	Query         string `json:"query,omitempty" jsonschema:"Optional text search query matching title, description, or location"`
	From          string `json:"from,omitempty" jsonschema:"Optional inclusive start timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS, YYYY-MM-DD, or RFC3339"`
	To            string `json:"to,omitempty" jsonschema:"Optional inclusive end timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS, YYYY-MM-DD, or RFC3339"`
	Status        string `json:"status,omitempty" jsonschema:"Optional status filter: scheduled or cancelled"`
	Role          string `json:"role,omitempty" jsonschema:"Optional bidang role filter (lektor, mazmur, pembagi-komuni, misdinar, organis, kor)"`
	AssignedOrgID string `json:"assignedOrgId,omitempty"`
	HasDeclined   *bool  `json:"hasDeclined,omitempty"`
	Limit         int    `json:"limit,omitempty" jsonschema:"Maximum number of schedules to return (default 20, max 100)"`
}

// LiturgiListJadwalOutput is the output schema for liturgi_list_misa.
type LiturgiListJadwalOutput struct {
	Schedules []MCPLiturgiJadwal `json:"jadwal"`
}

// MCPLiturgiTugas is the MCP-safe representation of a caller's personal liturgical duty.
type MCPLiturgiTugas struct {
	PetugasID       string  `json:"petugasId"`
	EventID         string  `json:"eventId"`
	EventTitle      string  `json:"eventTitle"`
	StartAt         string  `json:"startAt"`
	EndAt           string  `json:"endAt"`
	Location        *string `json:"location,omitempty"`
	Role            string  `json:"role"`
	SlotLabel       *string `json:"slotLabel,omitempty"`
	Status          string  `json:"status"`
	AssignmentScope string  `json:"assignmentScope"`
	AssignedName    string  `json:"assignedName"`
	BidangOrgID     *string `json:"bidangOrgId,omitempty"`
	SubstituteName  *string `json:"substituteName,omitempty"`
	CanRespond      bool    `json:"canRespond"`
	Note            *string `json:"note,omitempty"`
}

// LiturgiListTugasInput is the input schema for liturgi_list_tugas.
type LiturgiListTugasInput struct {
	From        string `json:"from,omitempty" jsonschema:"Optional inclusive start timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS, YYYY-MM-DD, or RFC3339 (defaults to now)"`
	To          string `json:"to,omitempty" jsonschema:"Optional inclusive end timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS, YYYY-MM-DD, or RFC3339"`
	Role        string `json:"role,omitempty" jsonschema:"Optional bidang role filter (lektor, mazmur, pembagi-komuni, misdinar, organis, kor)"`
	Status      string `json:"status,omitempty" jsonschema:"Optional assignment status filter: assigned, confirmed, or declined"`
	EventStatus string `json:"eventStatus,omitempty" jsonschema:"Optional Mass schedule status filter: scheduled (default) or cancelled"`
	Limit       int    `json:"limit,omitempty" jsonschema:"Maximum number of duties to return (default 20, max 50)"`
}

// LiturgiListTugasOutput is the output schema for liturgi_list_tugas.
type LiturgiListTugasOutput struct {
	Tugas []MCPLiturgiTugas `json:"tugas"`
}

// LiturgiCreateJadwalInput is the input schema for liturgi_create_misa.
type LiturgiCreateJadwalInput struct {
	Title        string  `json:"title"`
	Description  *string `json:"description,omitempty"`
	Location     *string `json:"location,omitempty"`
	StartAt      string  `json:"startAt" jsonschema:"Start timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS or RFC3339"`
	EndAt        string  `json:"endAt" jsonschema:"End timestamp in parish local wall-clock YYYY-MM-DDTHH:MM:SS or RFC3339"`
	RsvpEnabled  *bool   `json:"rsvpEnabled,omitempty"`
	RsvpDeadline *string `json:"rsvpDeadline,omitempty" jsonschema:"Optional RSVP deadline in parish local wall-clock YYYY-MM-DDTHH:MM:SS or RFC3339"`
}

// LiturgiUpdateJadwalInput is the input schema for liturgi_update_misa.
type LiturgiUpdateJadwalInput struct {
	EventID           string  `json:"eventId"`
	Title             *string `json:"title,omitempty"`
	Description       *string `json:"description,omitempty"`
	Location          *string `json:"location,omitempty"`
	StartAt           *string `json:"startAt,omitempty"`
	EndAt             *string `json:"endAt,omitempty"`
	RsvpEnabled       *bool   `json:"rsvpEnabled,omitempty"`
	RsvpDeadline      *string `json:"rsvpDeadline,omitempty"`
	ClearRsvpDeadline *bool   `json:"clearRsvpDeadline,omitempty"`
	Status            *string `json:"status,omitempty"`
}

// LiturgiSetPetugasInput is the input schema for liturgi_set_petugas.
type LiturgiSetPetugasInput struct {
	Action    string  `json:"action" jsonschema:"Action to perform: set or remove"`
	EventID   string  `json:"eventId"`
	PetugasID string  `json:"petugasId,omitempty" jsonschema:"Required for remove, or to update an existing assignment on set"`
	Role      *string `json:"role,omitempty"`
	SlotLabel *string `json:"slotLabel,omitempty"`
	UserID    string  `json:"userId,omitempty"`
	ClearUser *bool   `json:"clearUser,omitempty"`
	OrgID     string  `json:"orgId,omitempty"`
	ClearOrg  *bool   `json:"clearOrg,omitempty"`
	Name      *string `json:"name,omitempty"`
	Status    *string `json:"status,omitempty"`
	Note      *string `json:"note,omitempty"`
}

// LiturgiDeleteOutput is a simple deletion confirmation output.
type LiturgiDeleteOutput struct {
	Deleted bool `json:"deleted"`
}

// LiturgiRespondTugasInput is the input schema for liturgi_respond_tugas.
type LiturgiRespondTugasInput struct {
	EventID          string  `json:"eventId"`
	PetugasID        string  `json:"petugasId"`
	Status           string  `json:"status" jsonschema:"Response status: confirmed or declined"`
	Note             *string `json:"note,omitempty"`
	SubstituteUserID string  `json:"substituteUserId,omitempty"`
	SubstituteOrgID  string  `json:"substituteOrgId,omitempty"`
	SubstituteName   *string `json:"substituteName,omitempty"`
}

// LiturgiApprovePenggantiInput is the input schema for liturgi_approve_pengganti.
type LiturgiApprovePenggantiInput struct {
	EventID       string `json:"eventId"`
	PetugasID     string `json:"petugasId"`
	MarkConfirmed bool   `json:"markConfirmed,omitempty"`
}

// LiturgiSetLaguItem represents a single song entry operation inside liturgi_set_lagu.
type LiturgiSetLaguItem struct {
	Action        string  `json:"action,omitempty" jsonschema:"Action for this item: set or remove (defaults to top-level action or set)"`
	LaguID        string  `json:"laguId,omitempty" jsonschema:"Required for remove, or to update an existing song entry on set"`
	Urutan        *int    `json:"urutan,omitempty"`
	Bagian        *string `json:"bagian,omitempty" jsonschema:"Song part/section: standard slug (pembuka, kyrie, gloria, mazmur, bpi, persembahan, sanctus, pater-noster, agnus-dei, komuni, madah-syukur, penutup, lainnya), parish liturgi_song_part lookup code, or any custom section name (e.g. Malam Kudus)"`
	CantusID      string  `json:"cantusId,omitempty"`
	ClearCantusID *bool   `json:"clearCantusId,omitempty"`
	Sumber        *string `json:"sumber,omitempty"`
	Nomor         *string `json:"nomor,omitempty"`
	Judul         *string `json:"judul,omitempty"`
	NadaDasar     *string `json:"nadaDasar,omitempty"`
	Note          *string `json:"note,omitempty"`
}

// LiturgiSetLaguInput is the input schema for liturgi_set_lagu.
type LiturgiSetLaguInput struct {
	Action        string               `json:"action,omitempty" jsonschema:"Action to perform: set or remove (defaults to set when items is provided)"`
	EventID       string               `json:"eventId"`
	LaguID        string               `json:"laguId,omitempty" jsonschema:"Required for remove, or to update an existing song entry on set"`
	Urutan        *int                 `json:"urutan,omitempty"`
	Bagian        *string              `json:"bagian,omitempty" jsonschema:"Song part/section: standard slug (pembuka, kyrie, gloria, mazmur, bpi, persembahan, sanctus, pater-noster, agnus-dei, komuni, madah-syukur, penutup, lainnya), parish liturgi_song_part lookup code, or any custom section name (e.g. Malam Kudus)"`
	CantusID      string               `json:"cantusId,omitempty"`
	ClearCantusID *bool                `json:"clearCantusId,omitempty"`
	Sumber        *string              `json:"sumber,omitempty"`
	Nomor         *string              `json:"nomor,omitempty"`
	Judul         *string              `json:"judul,omitempty"`
	NadaDasar     *string              `json:"nadaDasar,omitempty"`
	Note          *string              `json:"note,omitempty"`
	Items         []LiturgiSetLaguItem `json:"items,omitempty" jsonschema:"Optional batch list of song operations for this Mass schedule in one call"`
}

// LiturgiSetLaguBatchItemResult is the per-item outcome for batch liturgi_set_lagu calls.
type LiturgiSetLaguBatchItemResult struct {
	Index   int             `json:"index"`
	Lagu    *MCPLiturgiLagu `json:"lagu,omitempty"`
	Deleted *bool           `json:"deleted,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// LiturgiSetLaguBatchOutput is the response envelope for batch liturgi_set_lagu calls.
type LiturgiSetLaguBatchOutput struct {
	Succeeded int                             `json:"succeeded"`
	Failed    int                             `json:"failed"`
	Results   []LiturgiSetLaguBatchItemResult `json:"results"`
}

// RegisterMCP registers all 8 liturgi_* tools on the MCP server.
func (f *Feature) RegisterMCP(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "liturgi_list_misa",
		Description: "List parish Mass schedules in the caller's active parish with officer assignments and song lists.",
	}, f.mcpListJadwal)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "liturgi_list_tugas",
		Description: "List the caller's own upcoming liturgical duty assignments across parish Masses (flat list without song lists).",
	}, f.mcpListTugas)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "liturgi_create_misa",
		Description: "Create a new parish Mass schedule (requires liturgi:admin or tenant:paroki-admin).",
	}, f.mcpCreateJadwal)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "liturgi_update_misa",
		Description: "Update or cancel a parish Mass schedule (requires liturgi:admin or tenant:paroki-admin).",
	}, f.mcpUpdateJadwal)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "liturgi_set_petugas",
		Description: "Assign, update, or remove a liturgical officer on a parish Mass schedule.",
	}, f.mcpSetPetugas)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "liturgi_respond_tugas",
		Description: "Confirm or decline a liturgical duty assignment (also for a proposed substitute), optionally proposing a substitute.",
	}, f.mcpRespondTugas)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "liturgi_approve_pengganti",
		Description: "Approve and promote a proposed substitute onto an officer assignment.",
	}, f.mcpApprovePengganti)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "liturgi_set_lagu",
		Description: "Add, update, or remove liturgical song entries on a parish Mass schedule (supports single-item or batch via items[], standard/custom bagian, and cantusId auto-fill).",
	}, f.mcpSetLagu)
}

func (f *Feature) mcpListJadwal(ctx context.Context, _ *mcp.CallToolRequest, in LiturgiListJadwalInput) (*mcp.CallToolResult, LiturgiListJadwalOutput, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, LiturgiListJadwalOutput{}, err
	}
	loc := f.service.ResolveParokiLocation(ctx, p.ParokiID)

	var fromT, toT *time.Time
	if strings.TrimSpace(in.From) != "" {
		t, err := parseMCPTimestampInLocation(strings.TrimSpace(in.From), loc, false)
		if err != nil {
			return nil, LiturgiListJadwalOutput{}, httpx.BadRequest("Invalid from timestamp.")
		}
		fromT = &t
	}
	if strings.TrimSpace(in.To) != "" {
		t, err := parseMCPTimestampInLocation(strings.TrimSpace(in.To), loc, true)
		if err != nil {
			return nil, LiturgiListJadwalOutput{}, httpx.BadRequest("Invalid to timestamp.")
		}
		toT = &t
	}
	var assignedOrgID *uuid.UUID
	if strings.TrimSpace(in.AssignedOrgID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(in.AssignedOrgID))
		if err != nil {
			return nil, LiturgiListJadwalOutput{}, httpx.BadRequest("Invalid assignedOrgId.")
		}
		assignedOrgID = &id
	}

	limit := in.Limit
	if limit <= 0 {
		limit = httpx.DefaultLimit
	}
	if limit > httpx.MaxLimit {
		limit = httpx.MaxLimit
	}

	items, _, err := f.service.SearchJadwal(ctx, p, domain.SearchLiturgiJadwalRequest{
		Q: in.Query,
		Filter: &domain.LiturgiJadwalSearchFilter{
			From:          fromT,
			To:            toT,
			Status:        in.Status,
			Role:          in.Role,
			AssignedOrgID: assignedOrgID,
			HasDeclined:   in.HasDeclined,
		},
		Limit: limit,
	}, nil, nil, limit)
	if err != nil {
		return nil, LiturgiListJadwalOutput{}, err
	}

	out := make([]MCPLiturgiJadwal, 0, len(items))
	for _, item := range items {
		out = append(out, toMCPLiturgiJadwal(item, loc))
	}
	return nil, LiturgiListJadwalOutput{Schedules: out}, nil
}

func (f *Feature) mcpListTugas(ctx context.Context, _ *mcp.CallToolRequest, in LiturgiListTugasInput) (*mcp.CallToolResult, LiturgiListTugasOutput, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, LiturgiListTugasOutput{}, err
	}
	loc := f.service.ResolveParokiLocation(ctx, p.ParokiID)

	var fromT, toT *time.Time
	if strings.TrimSpace(in.From) != "" {
		t, err := parseMCPTimestampInLocation(strings.TrimSpace(in.From), loc, false)
		if err != nil {
			return nil, LiturgiListTugasOutput{}, httpx.BadRequest("Invalid from timestamp.")
		}
		fromT = &t
	}
	if strings.TrimSpace(in.To) != "" {
		t, err := parseMCPTimestampInLocation(strings.TrimSpace(in.To), loc, true)
		if err != nil {
			return nil, LiturgiListTugasOutput{}, httpx.BadRequest("Invalid to timestamp.")
		}
		toT = &t
	}

	items, err := f.service.ListMyTugas(ctx, p, domain.ListLiturgiTugasRequest{
		From:        fromT,
		To:          toT,
		Role:        strings.TrimSpace(in.Role),
		Status:      strings.TrimSpace(in.Status),
		EventStatus: strings.TrimSpace(in.EventStatus),
		Limit:       in.Limit,
	})
	if err != nil {
		return nil, LiturgiListTugasOutput{}, err
	}

	out := make([]MCPLiturgiTugas, 0, len(items))
	for _, item := range items {
		out = append(out, toMCPLiturgiTugas(item, loc))
	}
	return nil, LiturgiListTugasOutput{Tugas: out}, nil
}

func toMCPLiturgiTugas(in domain.LiturgiTugasResponse, loc *time.Location) MCPLiturgiTugas {
	var bidangOrgID *string
	if in.BidangOrgID != nil {
		s := in.BidangOrgID.String()
		bidangOrgID = &s
	}
	return MCPLiturgiTugas{
		PetugasID:       in.PetugasID.String(),
		EventID:         in.EventID.String(),
		EventTitle:      in.EventTitle,
		StartAt:         in.StartAt.In(loc).Format(time.RFC3339),
		EndAt:           in.EndAt.In(loc).Format(time.RFC3339),
		Location:        in.Location,
		Role:            in.Role,
		SlotLabel:       in.SlotLabel,
		Status:          in.Status,
		AssignmentScope: in.AssignmentScope,
		AssignedName:    in.AssignedName,
		BidangOrgID:     bidangOrgID,
		SubstituteName:  in.SubstituteName,
		CanRespond:      in.CanRespond,
		Note:            in.Note,
	}
}

func (f *Feature) mcpCreateJadwal(ctx context.Context, _ *mcp.CallToolRequest, in LiturgiCreateJadwalInput) (*mcp.CallToolResult, MCPLiturgiJadwal, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPLiturgiJadwal{}, err
	}
	loc := f.service.ResolveParokiLocation(ctx, p.ParokiID)
	startAt, err := parseMCPTimestampInLocation(strings.TrimSpace(in.StartAt), loc, false)
	if err != nil {
		return nil, MCPLiturgiJadwal{}, httpx.BadRequest("Invalid startAt timestamp.")
	}
	endAt, err := parseMCPTimestampInLocation(strings.TrimSpace(in.EndAt), loc, false)
	if err != nil {
		return nil, MCPLiturgiJadwal{}, httpx.BadRequest("Invalid endAt timestamp.")
	}
	var deadline *time.Time
	if in.RsvpDeadline != nil && strings.TrimSpace(*in.RsvpDeadline) != "" {
		t, err := parseMCPTimestampInLocation(strings.TrimSpace(*in.RsvpDeadline), loc, false)
		if err != nil {
			return nil, MCPLiturgiJadwal{}, httpx.BadRequest("Invalid rsvpDeadline timestamp.")
		}
		deadline = &t
	}
	created, err := f.service.CreateJadwal(ctx, p, domain.CreateLiturgiJadwalRequest{
		Title:        in.Title,
		Description:  in.Description,
		Location:     in.Location,
		StartAt:      startAt,
		EndAt:        endAt,
		RsvpEnabled:  in.RsvpEnabled,
		RsvpDeadline: deadline,
	})
	if err != nil {
		return nil, MCPLiturgiJadwal{}, err
	}
	return nil, toMCPLiturgiJadwal(created, loc), nil
}

func (f *Feature) mcpUpdateJadwal(ctx context.Context, _ *mcp.CallToolRequest, in LiturgiUpdateJadwalInput) (*mcp.CallToolResult, MCPLiturgiJadwal, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPLiturgiJadwal{}, err
	}
	eventID, err := uuid.Parse(strings.TrimSpace(in.EventID))
	if err != nil {
		return nil, MCPLiturgiJadwal{}, httpx.BadRequest("Invalid eventId.")
	}
	loc := f.service.ResolveParokiLocation(ctx, p.ParokiID)
	req := domain.UpdateLiturgiJadwalRequest{
		Title:             in.Title,
		Description:       in.Description,
		Location:          in.Location,
		RsvpEnabled:       in.RsvpEnabled,
		ClearRsvpDeadline: in.ClearRsvpDeadline,
		Status:            in.Status,
	}
	if in.StartAt != nil && strings.TrimSpace(*in.StartAt) != "" {
		t, err := parseMCPTimestampInLocation(strings.TrimSpace(*in.StartAt), loc, false)
		if err != nil {
			return nil, MCPLiturgiJadwal{}, httpx.BadRequest("Invalid startAt timestamp.")
		}
		req.StartAt = &t
	}
	if in.EndAt != nil && strings.TrimSpace(*in.EndAt) != "" {
		t, err := parseMCPTimestampInLocation(strings.TrimSpace(*in.EndAt), loc, false)
		if err != nil {
			return nil, MCPLiturgiJadwal{}, httpx.BadRequest("Invalid endAt timestamp.")
		}
		req.EndAt = &t
	}
	if in.RsvpDeadline != nil && strings.TrimSpace(*in.RsvpDeadline) != "" {
		t, err := parseMCPTimestampInLocation(strings.TrimSpace(*in.RsvpDeadline), loc, false)
		if err != nil {
			return nil, MCPLiturgiJadwal{}, httpx.BadRequest("Invalid rsvpDeadline timestamp.")
		}
		req.RsvpDeadline = &t
	}
	updated, err := f.service.UpdateJadwal(ctx, p, eventID, req)
	if err != nil {
		return nil, MCPLiturgiJadwal{}, err
	}
	return nil, toMCPLiturgiJadwal(updated, loc), nil
}

func (f *Feature) mcpSetPetugas(ctx context.Context, _ *mcp.CallToolRequest, in LiturgiSetPetugasInput) (*mcp.CallToolResult, any, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, nil, err
	}
	eventID, err := uuid.Parse(strings.TrimSpace(in.EventID))
	if err != nil {
		return nil, nil, httpx.BadRequest("Invalid eventId.")
	}
	action := strings.ToLower(strings.TrimSpace(in.Action))
	switch action {
	case "remove":
		petugasID, err := uuid.Parse(strings.TrimSpace(in.PetugasID))
		if err != nil {
			return nil, nil, httpx.BadRequest("Invalid petugasId.")
		}
		if err := f.service.DeletePetugas(ctx, p, eventID, petugasID); err != nil {
			return nil, nil, err
		}
		return nil, LiturgiDeleteOutput{Deleted: true}, nil
	case "set":
		var userID, orgID *uuid.UUID
		if strings.TrimSpace(in.UserID) != "" {
			id, err := uuid.Parse(strings.TrimSpace(in.UserID))
			if err != nil {
				return nil, nil, httpx.BadRequest("Invalid userId.")
			}
			userID = &id
		}
		if strings.TrimSpace(in.OrgID) != "" {
			id, err := uuid.Parse(strings.TrimSpace(in.OrgID))
			if err != nil {
				return nil, nil, httpx.BadRequest("Invalid orgId.")
			}
			orgID = &id
		}
		if strings.TrimSpace(in.PetugasID) != "" {
			petugasID, err := uuid.Parse(strings.TrimSpace(in.PetugasID))
			if err != nil {
				return nil, nil, httpx.BadRequest("Invalid petugasId.")
			}
			res, err := f.service.UpdatePetugas(ctx, p, eventID, petugasID, domain.UpdateLiturgiPetugasRequest{
				Role:      in.Role,
				SlotLabel: in.SlotLabel,
				UserID:    userID,
				ClearUser: in.ClearUser,
				OrgID:     orgID,
				ClearOrg:  in.ClearOrg,
				Name:      in.Name,
				Status:    in.Status,
				Note:      in.Note,
			})
			if err != nil {
				return nil, nil, err
			}
			return nil, toMCPLiturgiPetugas(res), nil
		}
		role := ""
		if in.Role != nil {
			role = *in.Role
		}
		name := ""
		if in.Name != nil {
			name = *in.Name
		}
		res, err := f.service.CreatePetugas(ctx, p, eventID, domain.CreateLiturgiPetugasRequest{
			Role:      role,
			SlotLabel: in.SlotLabel,
			UserID:    userID,
			OrgID:     orgID,
			Name:      name,
			Status:    in.Status,
			Note:      in.Note,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, toMCPLiturgiPetugas(res), nil
	default:
		return nil, nil, httpx.BadRequest("action must be 'set' or 'remove'.")
	}
}

func (f *Feature) mcpRespondTugas(ctx context.Context, _ *mcp.CallToolRequest, in LiturgiRespondTugasInput) (*mcp.CallToolResult, MCPLiturgiPetugas, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPLiturgiPetugas{}, err
	}
	eventID, err := uuid.Parse(strings.TrimSpace(in.EventID))
	if err != nil {
		return nil, MCPLiturgiPetugas{}, httpx.BadRequest("Invalid eventId.")
	}
	petugasID, err := uuid.Parse(strings.TrimSpace(in.PetugasID))
	if err != nil {
		return nil, MCPLiturgiPetugas{}, httpx.BadRequest("Invalid petugasId.")
	}
	req := domain.RespondLiturgiPetugasRequest{
		Status:         strings.TrimSpace(in.Status),
		Note:           in.Note,
		SubstituteName: in.SubstituteName,
	}
	if strings.TrimSpace(in.SubstituteUserID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(in.SubstituteUserID))
		if err != nil {
			return nil, MCPLiturgiPetugas{}, httpx.BadRequest("Invalid substituteUserId.")
		}
		req.SubstituteUserID = &id
	}
	if strings.TrimSpace(in.SubstituteOrgID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(in.SubstituteOrgID))
		if err != nil {
			return nil, MCPLiturgiPetugas{}, httpx.BadRequest("Invalid substituteOrgId.")
		}
		req.SubstituteOrgID = &id
	}
	res, err := f.service.RespondPetugas(ctx, p, eventID, petugasID, req)
	if err != nil {
		return nil, MCPLiturgiPetugas{}, err
	}
	return nil, toMCPLiturgiPetugas(res), nil
}

func (f *Feature) mcpApprovePengganti(ctx context.Context, _ *mcp.CallToolRequest, in LiturgiApprovePenggantiInput) (*mcp.CallToolResult, MCPLiturgiPetugas, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPLiturgiPetugas{}, err
	}
	eventID, err := uuid.Parse(strings.TrimSpace(in.EventID))
	if err != nil {
		return nil, MCPLiturgiPetugas{}, httpx.BadRequest("Invalid eventId.")
	}
	petugasID, err := uuid.Parse(strings.TrimSpace(in.PetugasID))
	if err != nil {
		return nil, MCPLiturgiPetugas{}, httpx.BadRequest("Invalid petugasId.")
	}
	res, err := f.service.ApprovePengganti(ctx, p, eventID, petugasID, domain.ApproveLiturgiPenggantiRequest{
		MarkConfirmed: in.MarkConfirmed,
	})
	if err != nil {
		return nil, MCPLiturgiPetugas{}, err
	}
	return nil, toMCPLiturgiPetugas(res), nil
}

func (f *Feature) mcpSetLagu(ctx context.Context, _ *mcp.CallToolRequest, in LiturgiSetLaguInput) (*mcp.CallToolResult, any, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, nil, err
	}
	eventID, err := uuid.Parse(strings.TrimSpace(in.EventID))
	if err != nil {
		return nil, nil, httpx.BadRequest("Invalid eventId.")
	}

	if len(in.Items) > 0 {
		defaultAction := strings.ToLower(strings.TrimSpace(in.Action))
		if defaultAction == "" {
			defaultAction = "set"
		}
		out := LiturgiSetLaguBatchOutput{
			Results: make([]LiturgiSetLaguBatchItemResult, 0, len(in.Items)),
		}
		for i, item := range in.Items {
			action := strings.ToLower(strings.TrimSpace(item.Action))
			if action == "" {
				action = defaultAction
			}
			res, deleted, itemErr := f.applySetLaguItem(ctx, p, eventID, action, item)
			entry := LiturgiSetLaguBatchItemResult{Index: i}
			if itemErr != nil {
				out.Failed++
				entry.Error = itemErr.Error()
			} else {
				out.Succeeded++
				if deleted {
					del := true
					entry.Deleted = &del
				} else {
					entry.Lagu = &res
				}
			}
			out.Results = append(out.Results, entry)
		}
		return nil, out, nil
	}

	action := strings.ToLower(strings.TrimSpace(in.Action))
	res, deleted, err := f.applySetLaguItem(ctx, p, eventID, action, LiturgiSetLaguItem{
		Action:        in.Action,
		LaguID:        in.LaguID,
		Urutan:        in.Urutan,
		Bagian:        in.Bagian,
		CantusID:      in.CantusID,
		ClearCantusID: in.ClearCantusID,
		Sumber:        in.Sumber,
		Nomor:         in.Nomor,
		Judul:         in.Judul,
		NadaDasar:     in.NadaDasar,
		Note:          in.Note,
	})
	if err != nil {
		return nil, nil, err
	}
	if deleted {
		return nil, LiturgiDeleteOutput{Deleted: true}, nil
	}
	return nil, res, nil
}

func (f *Feature) applySetLaguItem(ctx context.Context, p user.Principal, eventID uuid.UUID, action string, item LiturgiSetLaguItem) (MCPLiturgiLagu, bool, error) {
	switch action {
	case "remove":
		laguID, err := uuid.Parse(strings.TrimSpace(item.LaguID))
		if err != nil {
			return MCPLiturgiLagu{}, false, httpx.BadRequest("Invalid laguId.")
		}
		if err := f.service.DeleteLagu(ctx, p, eventID, laguID); err != nil {
			return MCPLiturgiLagu{}, false, err
		}
		return MCPLiturgiLagu{}, true, nil
	case "set":
		var cantusID *uuid.UUID
		if strings.TrimSpace(item.CantusID) != "" {
			id, err := uuid.Parse(strings.TrimSpace(item.CantusID))
			if err != nil {
				return MCPLiturgiLagu{}, false, httpx.BadRequest("Invalid cantusId.")
			}
			cantusID = &id
		}
		if strings.TrimSpace(item.LaguID) != "" {
			laguID, err := uuid.Parse(strings.TrimSpace(item.LaguID))
			if err != nil {
				return MCPLiturgiLagu{}, false, httpx.BadRequest("Invalid laguId.")
			}
			res, err := f.service.UpdateLagu(ctx, p, eventID, laguID, domain.UpdateLiturgiLaguRequest{
				Urutan:        item.Urutan,
				Bagian:        item.Bagian,
				CantusID:      cantusID,
				ClearCantusID: item.ClearCantusID,
				Sumber:        item.Sumber,
				Nomor:         item.Nomor,
				Judul:         item.Judul,
				NadaDasar:     item.NadaDasar,
				Note:          item.Note,
			})
			if err != nil {
				return MCPLiturgiLagu{}, false, err
			}
			return toMCPLiturgiLagu(res), false, nil
		}
		bagian := ""
		if item.Bagian != nil {
			bagian = *item.Bagian
		}
		judul := ""
		if item.Judul != nil {
			judul = *item.Judul
		}
		res, err := f.service.CreateLagu(ctx, p, eventID, domain.CreateLiturgiLaguRequest{
			Urutan:    item.Urutan,
			Bagian:    bagian,
			CantusID:  cantusID,
			Sumber:    item.Sumber,
			Nomor:     item.Nomor,
			Judul:     judul,
			NadaDasar: item.NadaDasar,
			Note:      item.Note,
		})
		if err != nil {
			return MCPLiturgiLagu{}, false, err
		}
		return toMCPLiturgiLagu(res), false, nil
	default:
		return MCPLiturgiLagu{}, false, httpx.BadRequest("action must be 'set' or 'remove'.")
	}
}

func toMCPLiturgiPetugas(p domain.LiturgiPetugasResponse) MCPLiturgiPetugas {
	var respondedAt *string
	if p.RespondedAt != nil {
		s := p.RespondedAt.UTC().Format(time.RFC3339)
		respondedAt = &s
	}
	return MCPLiturgiPetugas{
		ID:                   p.ID.String(),
		ParokiID:             p.ParokiID.String(),
		EventID:              p.EventID.String(),
		Role:                 p.Role,
		SlotLabel:            p.SlotLabel,
		UserID:               uuidPtrStr(p.UserID),
		OrgID:                uuidPtrStr(p.OrgID),
		Name:                 p.Name,
		Status:               p.Status,
		Note:                 p.Note,
		RespondedAt:          respondedAt,
		RespondedBy:          uuidPtrStr(p.RespondedBy),
		SubstituteUserID:     uuidPtrStr(p.SubstituteUserID),
		SubstituteOrgID:      uuidPtrStr(p.SubstituteOrgID),
		SubstituteName:       p.SubstituteName,
		CanConfirm:           p.CanConfirm,
		CanEdit:              p.CanEdit,
		CanRespond:           p.CanRespond,
		CanApproveSubstitute: p.CanApproveSubstitute,
		CreatedAt:            p.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:            p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toMCPLiturgiLagu(l domain.LiturgiLaguResponse) MCPLiturgiLagu {
	return MCPLiturgiLagu{
		ID:        l.ID.String(),
		ParokiID:  l.ParokiID.String(),
		EventID:   l.EventID.String(),
		Urutan:    l.Urutan,
		Bagian:    l.Bagian,
		CantusID:  uuidPtrStr(l.CantusID),
		Sumber:    l.Sumber,
		Nomor:     l.Nomor,
		Judul:     l.Judul,
		NadaDasar: l.NadaDasar,
		Note:      l.Note,
		CreatedAt: l.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: l.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toMCPLiturgiJadwal(s domain.LiturgiJadwalResponse, loc *time.Location) MCPLiturgiJadwal {
	if loc == nil {
		loc = time.UTC
	}
	var deadline *string
	if s.RsvpDeadline != nil {
		d := s.RsvpDeadline.In(loc).Format(time.RFC3339)
		deadline = &d
	}
	petugas := make([]MCPLiturgiPetugas, 0, len(s.Petugas))
	for _, p := range s.Petugas {
		petugas = append(petugas, toMCPLiturgiPetugas(p))
	}
	lagu := make([]MCPLiturgiLagu, 0, len(s.Lagu))
	for _, l := range s.Lagu {
		lagu = append(lagu, toMCPLiturgiLagu(l))
	}
	return MCPLiturgiJadwal{
		ID:                s.ID.String(),
		ParokiID:          s.ParokiID.String(),
		CreatedBy:         s.CreatedBy.String(),
		Title:             s.Title,
		Description:       s.Description,
		Location:          s.Location,
		StartAt:           s.StartAt.In(loc).Format(time.RFC3339),
		EndAt:             s.EndAt.In(loc).Format(time.RFC3339),
		Timezone:          loc.String(),
		Visibility:        s.Visibility,
		RsvpEnabled:       s.RsvpEnabled,
		RsvpDeadline:      deadline,
		Status:            s.Status,
		RsvpOpen:          s.RsvpOpen,
		CanRsvp:           s.CanRsvp,
		CanManageSchedule: s.CanManageSchedule,
		ManageableRoles:   s.ManageableRoles,
		CanManageLagu:     s.CanManageLagu,
		Petugas:           petugas,
		Lagu:              lagu,
		CreatedAt:         s.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:         s.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func uuidPtrStr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func parseMCPTimestampInLocation(raw string, loc *time.Location, endOfDay bool) (time.Time, error) {
	if loc == nil {
		loc = time.UTC
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
			return t.UTC(), nil
		}
	}
	d, err := time.ParseInLocation(time.DateOnly, raw, loc)
	if err != nil {
		return time.Time{}, err
	}
	if endOfDay {
		return d.Add(24*time.Hour - time.Nanosecond).UTC(), nil
	}
	return d.UTC(), nil
}
