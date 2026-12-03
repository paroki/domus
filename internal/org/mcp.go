package org

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user"
)

// OrgListInput is the input schema for org_list.
type OrgListInput struct {
	Query      string `json:"query,omitempty"`
	Jenis      string `json:"jenis,omitempty" jsonschema:"Filter jenis organisasi: struktural, kategorial, komunitas, atau panitia"`
	MyOrgsOnly bool   `json:"myOrgsOnly,omitempty"`
	Limit      int    `json:"limit,omitempty"`
}

// MCPOrganization is the MCP-safe representation of an Organization (UUIDs as strings).
type MCPOrganization struct {
	ID           string    `json:"id"`
	ParokiID     string    `json:"parokiId"`
	ParentID     *string   `json:"parentId,omitempty"`
	WilayahID    *string   `json:"wilayahId,omitempty"`
	LingkunganID *string   `json:"lingkunganId,omitempty"`
	Jenis        string    `json:"jenis"`
	Code         int       `json:"code"`
	Slug         string    `json:"slug"`
	Name         string    `json:"name"`
	Description  *string   `json:"description,omitempty"`
	Active       bool      `json:"active"`
	MyRole       *string   `json:"myRole,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// OrgListOutput is the output schema for org_list.
type OrgListOutput struct {
	Organizations []MCPOrganization `json:"organizations"`
}

// OrgCreateInput is the input schema for org_create.
type OrgCreateInput struct {
	ParentID           *string `json:"parentId,omitempty"`
	WilayahID          *string `json:"wilayahId,omitempty"`
	LingkunganID       *string `json:"lingkunganId,omitempty"`
	Jenis              string  `json:"jenis,omitempty" jsonschema:"Jenis organisasi (default: komunitas): struktural, kategorial, komunitas, atau panitia"`
	Code               int     `json:"code"`
	Slug               string  `json:"slug"`
	Name               string  `json:"name"`
	Description        *string `json:"description,omitempty"`
	Active             *bool   `json:"active,omitempty"`
	InitialAdminUserID *string `json:"initialAdminUserId,omitempty"`
	InitialAdminEmail  string  `json:"initialAdminEmail,omitempty"`
	InitialAdminName   string  `json:"initialAdminName,omitempty"`
}

// OrgListMembersInput is the input schema for org_list_members.
type OrgListMembersInput struct {
	OrgID  string `json:"orgId"`
	Query  string `json:"query,omitempty"`
	Role   string `json:"role,omitempty"`
	Status string `json:"status,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

// MCPOrgMember is the MCP-safe representation of an OrgMember (UUIDs as strings).
type MCPOrgMember struct {
	ID        string    `json:"id"`
	ParokiID  string    `json:"parokiId"`
	OrgID     string    `json:"orgId"`
	UserID    string    `json:"userId"`
	Email     string    `json:"email,omitempty"`
	Name      string    `json:"name"`
	Phone     *string   `json:"phone,omitempty"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// OrgListMembersOutput is the output schema for org_list_members.
type OrgListMembersOutput struct {
	Members []MCPOrgMember `json:"members"`
}

// OrgCreateInviteInput is the input schema for org_create_invite.
type OrgCreateInviteInput struct {
	OrgID      string `json:"orgId"`
	Code       string `json:"code,omitempty"`
	Role       string `json:"role,omitempty"`
	MaxUses    *int   `json:"maxUses,omitempty"`
	TTLSeconds *int   `json:"ttlSeconds,omitempty"`
}

// MCPOrgInvite is the MCP-safe representation of an OrgInvite (UUIDs as strings).
type MCPOrgInvite struct {
	ID        string     `json:"id"`
	ParokiID  string     `json:"parokiId"`
	OrgID     string     `json:"orgId"`
	Code      string     `json:"code"`
	Role      string     `json:"role"`
	MaxUses   *int       `json:"maxUses,omitempty"`
	UsedCount int        `json:"usedCount"`
	ExpiresAt time.Time  `json:"expiresAt"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
	CreatedBy string     `json:"createdBy"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// OrgListJabatanInput is the input schema for org_list_jabatan.
type OrgListJabatanInput struct {
	OrgID     string  `json:"orgId"`
	PeriodeID *string `json:"periodeId,omitempty"`
	ParentID  *string `json:"parentId,omitempty"`
	UserID    *string `json:"userId,omitempty"`
	UmatID    *string `json:"umatId,omitempty"`
	Active    *bool   `json:"active,omitempty"`
	Query     string  `json:"query,omitempty"`
	Limit     int     `json:"limit,omitempty"`
}

// MCPOrgJabatan is the MCP-safe representation of an OrgJabatan (UUIDs as strings).
type MCPOrgJabatan struct {
	ID        string    `json:"id"`
	ParokiID  string    `json:"parokiId"`
	OrgID     string    `json:"orgId"`
	PeriodeID string    `json:"periodeId"`
	ParentID  *string   `json:"parentId,omitempty"`
	Jabatan   string    `json:"jabatan"`
	UserID    *string   `json:"userId,omitempty"`
	UmatID    *string   `json:"umatId,omitempty"`
	Nama      *string   `json:"nama,omitempty"`
	StartDate *string   `json:"startDate,omitempty"`
	EndDate   *string   `json:"endDate,omitempty"`
	Urutan    int       `json:"urutan"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// OrgListJabatanOutput is the output schema for org_list_jabatan.
type OrgListJabatanOutput struct {
	Jabatan []MCPOrgJabatan `json:"jabatan"`
}

// OrgRedeemInviteInput is the input schema for org_redeem_invite.
type OrgRedeemInviteInput struct {
	Code string `json:"code"`
}

// MCPRedeemOrgInviteOutput is the MCP-safe representation of RedeemOrgInviteResponse.
type MCPRedeemOrgInviteOutput struct {
	Organization MCPOrganization `json:"organization"`
	Membership   MCPOrgMember    `json:"membership"`
	ParokiID     string          `json:"parokiId"`
}

// RegisterMCP registers all org_* tools on the MCP server.
func (f *Feature) RegisterMCP(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "org_list",
		Description: "List organizations in the caller's active paroki.",
	}, f.mcpOrgList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "org_create",
		Description: "Create an organization (or reactivate a soft-deleted one) in the caller's active paroki (requires tenant:paroki-admin).",
	}, f.mcpOrgCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "org_list_members",
		Description: "List members of an organization (requires org:admin or org:member).",
	}, f.mcpOrgListMembers)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "org_create_invite",
		Description: "Create a time-limited multi-use invite link for an organization (requires org:admin).",
	}, f.mcpOrgCreateInvite)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "org_redeem_invite",
		Description: "Redeem an organization invite code to join the organization and its paroki.",
	}, f.mcpOrgRedeemInvite)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "org_list_jabatan",
		Description: "List position nodes (org_jabatan) of an organization, defaulting to the current active period when periodeId is omitted.",
	}, f.mcpOrgListJabatan)
}

func (f *Feature) mcpOrgList(ctx context.Context, _ *mcp.CallToolRequest, in OrgListInput) (*mcp.CallToolResult, OrgListOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, OrgListOutput{}, err
	}
	var filter *domain.OrganizationSearchFilter
	if in.Jenis != "" || in.MyOrgsOnly {
		filter = &domain.OrganizationSearchFilter{Jenis: in.Jenis}
		if in.MyOrgsOnly {
			t := true
			filter.MyOrgsOnly = &t
		}
	}
	items, _, err := f.service.SearchOrganizations(
		ctx,
		p,
		domain.SearchOrganizationsRequest{Q: in.Query, Filter: filter},
		nil,
		nil,
		clampMCPLimit(in.Limit),
	)
	if err != nil {
		return nil, OrgListOutput{}, err
	}
	out := make([]MCPOrganization, 0, len(items))
	for _, item := range items {
		out = append(out, toMCPOrganization(item))
	}
	return nil, OrgListOutput{Organizations: out}, nil
}

func parseOptionalUUID(raw *string, field string) (*uuid.UUID, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(*raw)
	if err != nil {
		return nil, httpx.BadRequest("Invalid " + field + ".")
	}
	return &parsed, nil
}

func (f *Feature) mcpOrgCreate(ctx context.Context, _ *mcp.CallToolRequest, in OrgCreateInput) (*mcp.CallToolResult, MCPOrganization, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, MCPOrganization{}, err
	}
	parentID, err := parseOptionalUUID(in.ParentID, "parentId")
	if err != nil {
		return nil, MCPOrganization{}, err
	}
	wilayahID, err := parseOptionalUUID(in.WilayahID, "wilayahId")
	if err != nil {
		return nil, MCPOrganization{}, err
	}
	lingkunganID, err := parseOptionalUUID(in.LingkunganID, "lingkunganId")
	if err != nil {
		return nil, MCPOrganization{}, err
	}
	initialAdminUserID, err := parseOptionalUUID(in.InitialAdminUserID, "initialAdminUserId")
	if err != nil {
		return nil, MCPOrganization{}, err
	}
	res, err := f.service.CreateOrganization(ctx, p, domain.CreateOrganizationRequest{
		ParentID:           parentID,
		WilayahID:          wilayahID,
		LingkunganID:       lingkunganID,
		Jenis:              in.Jenis,
		Code:               in.Code,
		Slug:               in.Slug,
		Name:               in.Name,
		Description:        in.Description,
		Active:             in.Active,
		InitialAdminUserID: initialAdminUserID,
		InitialAdminEmail:  in.InitialAdminEmail,
		InitialAdminName:   in.InitialAdminName,
	})
	if err != nil {
		return nil, MCPOrganization{}, err
	}
	return nil, toMCPOrganization(res), nil
}

func (f *Feature) mcpOrgListMembers(ctx context.Context, _ *mcp.CallToolRequest, in OrgListMembersInput) (*mcp.CallToolResult, OrgListMembersOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, OrgListMembersOutput{}, err
	}
	orgID, err := uuid.Parse(in.OrgID)
	if err != nil {
		return nil, OrgListMembersOutput{}, httpx.BadRequest("Invalid organization ID.")
	}
	var filter *domain.OrgMemberSearchFilter
	if in.Role != "" || in.Status != "" {
		filter = &domain.OrgMemberSearchFilter{Role: in.Role, Status: in.Status}
	}
	items, _, err := f.service.SearchOrgMembers(
		ctx,
		p,
		orgID,
		domain.SearchOrgMembersRequest{Q: in.Query, Filter: filter},
		nil,
		nil,
		clampMCPLimit(in.Limit),
	)
	if err != nil {
		return nil, OrgListMembersOutput{}, err
	}
	out := make([]MCPOrgMember, 0, len(items))
	for _, item := range items {
		out = append(out, toMCPOrgMember(item))
	}
	return nil, OrgListMembersOutput{Members: out}, nil
}

func (f *Feature) mcpOrgCreateInvite(ctx context.Context, _ *mcp.CallToolRequest, in OrgCreateInviteInput) (*mcp.CallToolResult, MCPOrgInvite, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, MCPOrgInvite{}, err
	}
	orgID, err := uuid.Parse(in.OrgID)
	if err != nil {
		return nil, MCPOrgInvite{}, httpx.BadRequest("Invalid organization ID.")
	}
	res, err := f.service.CreateOrgInvite(ctx, p, orgID, domain.CreateOrgInviteRequest{
		Code:       in.Code,
		Role:       in.Role,
		MaxUses:    in.MaxUses,
		TTLSeconds: in.TTLSeconds,
	})
	if err != nil {
		return nil, MCPOrgInvite{}, err
	}
	return nil, toMCPOrgInvite(res), nil
}

func (f *Feature) mcpOrgRedeemInvite(ctx context.Context, _ *mcp.CallToolRequest, in OrgRedeemInviteInput) (*mcp.CallToolResult, MCPRedeemOrgInviteOutput, error) {
	p, ok := user.UserContext(ctx)
	if !ok || p.UserID == uuid.Nil {
		return nil, MCPRedeemOrgInviteOutput{}, httpx.Unauthorized("Authentication is required.")
	}
	res, err := f.service.RedeemInvite(ctx, p, in.Code)
	if err != nil {
		return nil, MCPRedeemOrgInviteOutput{}, err
	}
	return nil, MCPRedeemOrgInviteOutput{
		Organization: toMCPOrganization(res.Organization),
		Membership:   toMCPOrgMember(res.Membership),
		ParokiID:     res.ParokiID.String(),
	}, nil
}

func requireMCPTenant(ctx context.Context) (user.Principal, error) {
	p, ok := user.UserContext(ctx)
	if !ok || p.UserID == uuid.Nil {
		return user.Principal{}, httpx.Unauthorized("Authentication is required.")
	}
	return user.RequireTenant(ctx)
}

func clampMCPLimit(limit int) int {
	if limit <= 0 {
		return httpx.DefaultLimit
	}
	if limit > httpx.MaxLimit {
		return httpx.MaxLimit
	}
	return limit
}

func uuidPtrStr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func toMCPOrganization(o domain.OrganizationResponse) MCPOrganization {
	return MCPOrganization{
		ID:           o.ID.String(),
		ParokiID:     o.ParokiID.String(),
		ParentID:     uuidPtrStr(o.ParentID),
		WilayahID:    uuidPtrStr(o.WilayahID),
		LingkunganID: uuidPtrStr(o.LingkunganID),
		Jenis:        o.Jenis,
		Code:         o.Code,
		Slug:         o.Slug,
		Name:         o.Name,
		Description:  o.Description,
		Active:       o.Active,
		MyRole:       o.MyRole,
		CreatedAt:    o.CreatedAt,
		UpdatedAt:    o.UpdatedAt,
	}
}

func toMCPOrgMember(m domain.OrgMemberResponse) MCPOrgMember {
	return MCPOrgMember{
		ID:        m.ID.String(),
		ParokiID:  m.ParokiID.String(),
		OrgID:     m.OrgID.String(),
		UserID:    m.UserID.String(),
		Email:     m.Email,
		Name:      m.Name,
		Phone:     m.Phone,
		Role:      m.Role,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func toMCPOrgInvite(inv domain.OrgInviteResponse) MCPOrgInvite {
	return MCPOrgInvite{
		ID:        inv.ID.String(),
		ParokiID:  inv.ParokiID.String(),
		OrgID:     inv.OrgID.String(),
		Code:      inv.Code,
		Role:      inv.Role,
		MaxUses:   inv.MaxUses,
		UsedCount: inv.UsedCount,
		ExpiresAt: inv.ExpiresAt,
		RevokedAt: inv.RevokedAt,
		CreatedBy: inv.CreatedBy.String(),
		CreatedAt: inv.CreatedAt,
		UpdatedAt: inv.UpdatedAt,
	}
}

func (f *Feature) mcpOrgListJabatan(ctx context.Context, _ *mcp.CallToolRequest, in OrgListJabatanInput) (*mcp.CallToolResult, OrgListJabatanOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, OrgListJabatanOutput{}, err
	}
	orgID, err := uuid.Parse(in.OrgID)
	if err != nil {
		return nil, OrgListJabatanOutput{}, httpx.BadRequest("Invalid organization ID.")
	}
	periodeID, err := parseOptionalUUID(in.PeriodeID, "periodeId")
	if err != nil {
		return nil, OrgListJabatanOutput{}, err
	}
	if periodeID == nil {
		curID, curErr := f.service.CurrentOrgPeriodeID(ctx, p, orgID)
		if curErr != nil {
			return nil, OrgListJabatanOutput{}, curErr
		}
		periodeID = &curID
	}
	parentID, err := parseOptionalUUID(in.ParentID, "parentId")
	if err != nil {
		return nil, OrgListJabatanOutput{}, err
	}
	userID, err := parseOptionalUUID(in.UserID, "userId")
	if err != nil {
		return nil, OrgListJabatanOutput{}, err
	}
	umatID, err := parseOptionalUUID(in.UmatID, "umatId")
	if err != nil {
		return nil, OrgListJabatanOutput{}, err
	}
	items, _, err := f.service.SearchOrgJabatan(
		ctx,
		p,
		orgID,
		domain.SearchOrgJabatanRequest{
			Q: in.Query,
			Filter: &domain.OrgJabatanSearchFilter{
				PeriodeID: periodeID,
				ParentID:  parentID,
				UserID:    userID,
				UmatID:    umatID,
				Active:    in.Active,
			},
		},
		nil,
		nil,
		nil,
		clampMCPLimit(in.Limit),
	)
	if err != nil {
		return nil, OrgListJabatanOutput{}, err
	}
	out := make([]MCPOrgJabatan, 0, len(items))
	for _, item := range items {
		out = append(out, toMCPOrgJabatan(item))
	}
	return nil, OrgListJabatanOutput{Jabatan: out}, nil
}

func toMCPOrgJabatan(j domain.OrgJabatanResponse) MCPOrgJabatan {
	return MCPOrgJabatan{
		ID:        j.ID.String(),
		ParokiID:  j.ParokiID.String(),
		OrgID:     j.OrgID.String(),
		PeriodeID: j.PeriodeID.String(),
		ParentID:  uuidPtrStr(j.ParentID),
		Jabatan:   j.Jabatan,
		UserID:    uuidPtrStr(j.UserID),
		UmatID:    uuidPtrStr(j.UmatID),
		Nama:      j.Nama,
		StartDate: j.StartDate,
		EndDate:   j.EndDate,
		Urutan:    j.Urutan,
		Active:    j.Active,
		CreatedAt: j.CreatedAt,
		UpdatedAt: j.UpdatedAt,
	}
}
