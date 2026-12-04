package cantus

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user"
)

// MCPSetlistItem is the MCP-safe representation of a setlist song item (omits lirik/media/meta).
type MCPSetlistItem struct {
	ID        string  `json:"id"`
	ParokiID  string  `json:"parokiId"`
	SetlistID string  `json:"setlistId"`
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

// MCPSetlistSummary is the MCP-safe summary representation of a Cantus setlist.
type MCPSetlistSummary struct {
	ID          string  `json:"id"`
	ParokiID    string  `json:"parokiId"`
	OrgID       *string `json:"orgId,omitempty"`
	OrgName     *string `json:"orgName,omitempty"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	ItemCount   int     `json:"itemCount"`
	CanManage   bool    `json:"canManage"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// MCPSetlistDetail is the MCP-safe detail representation of a Cantus setlist with ordered items.
type MCPSetlistDetail struct {
	ID          string           `json:"id"`
	ParokiID    string           `json:"parokiId"`
	OrgID       *string          `json:"orgId,omitempty"`
	OrgName     *string          `json:"orgName,omitempty"`
	Title       string           `json:"title"`
	Description *string          `json:"description,omitempty"`
	ItemCount   int              `json:"itemCount"`
	CanManage   bool             `json:"canManage"`
	Items       []MCPSetlistItem `json:"items"`
	CreatedAt   string           `json:"createdAt"`
	UpdatedAt   string           `json:"updatedAt"`
}

// MCPSetlistSearchInput is the input schema for cantus_setlist_search.
type MCPSetlistSearchInput struct {
	Q              string `json:"q,omitempty" jsonschema:"Optional text search query matching title or description"`
	OrgID          string `json:"orgId,omitempty" jsonschema:"Optional organization UUID filter"`
	ParokiWideOnly *bool  `json:"parokiWideOnly,omitempty" jsonschema:"When true, return only parish-wide setlists"`
	MyOrgsOnly     *bool  `json:"myOrgsOnly,omitempty" jsonschema:"When true, return only setlists owned by caller organizations"`
	Limit          int    `json:"limit,omitempty" jsonschema:"Maximum number of setlists to return (default 20, max 50)"`
}

// MCPSetlistSearchOutput is the output schema for cantus_setlist_search.
type MCPSetlistSearchOutput struct {
	Setlists []MCPSetlistSummary `json:"setlists"`
}

// MCPSetlistGetInput is the input schema for cantus_setlist_get.
type MCPSetlistGetInput struct {
	SetlistID string `json:"setlistId" jsonschema:"Setlist UUID"`
}

// MCPSetlistCreateInput is the input schema for cantus_setlist_create.
type MCPSetlistCreateInput struct {
	Title       string  `json:"title" jsonschema:"Setlist title"`
	Description *string `json:"description,omitempty" jsonschema:"Optional description"`
	OrgID       *string `json:"orgId,omitempty" jsonschema:"Optional organization UUID; omit for a parish-wide setlist"`
}

// MCPSetlistCloneInput is the input schema for cantus_setlist_clone.
type MCPSetlistCloneInput struct {
	SetlistID   string  `json:"setlistId" jsonschema:"Source setlist UUID"`
	Title       *string `json:"title,omitempty" jsonschema:"Optional title (defaults to source title + ' (Salinan)')"`
	Description *string `json:"description,omitempty" jsonschema:"Optional description (empty string clears; omit to copy source)"`
	OrgID       *string `json:"orgId,omitempty" jsonschema:"Optional destination organization UUID"`
	ClearOrgID  *bool   `json:"clearOrgId,omitempty" jsonschema:"When true, clone into parish-wide scope (orgId = NULL)"`
}

// MCPSetlistSetItemInput is the input schema for cantus_setlist_set_item.
type MCPSetlistSetItemInput struct {
	SetlistID     string  `json:"setlistId" jsonschema:"Setlist UUID"`
	Action        string  `json:"action" jsonschema:"Action: 'set' (create or update) or 'remove'"`
	ItemID        *string `json:"itemId,omitempty" jsonschema:"Item UUID (required for 'remove'; present for 'set' update, omitted for 'set' create)"`
	Bagian        *string `json:"bagian,omitempty" jsonschema:"Song part slug or label (e.g. pembuka, kyrie, gloria, mazmur, persembahan, komuni, penutup)"`
	CantusID      *string `json:"cantusId,omitempty" jsonschema:"Optional Cantus song UUID; auto-fills judul, sumber, nomor, and nadaDasar"`
	ClearCantusID *bool   `json:"clearCantusId,omitempty" jsonschema:"When true, unlink cantusId on update"`
	Judul         *string `json:"judul,omitempty" jsonschema:"Song title (required on create when cantusId is omitted)"`
	Sumber        *string `json:"sumber,omitempty" jsonschema:"Optional songbook source (e.g. PS, MB)"`
	Nomor         *string `json:"nomor,omitempty" jsonschema:"Optional song number"`
	NadaDasar     *string `json:"nadaDasar,omitempty" jsonschema:"Optional base key (e.g. 1=D, C, G)"`
	Note          *string `json:"note,omitempty" jsonschema:"Optional performance note"`
	Urutan        *int    `json:"urutan,omitempty" jsonschema:"Optional sort order"`
}

// MCPSetlistSetItemOutput is the output schema for cantus_setlist_set_item.
type MCPSetlistSetItemOutput struct {
	Item    *MCPSetlistItem `json:"item,omitempty"`
	Removed *bool           `json:"removed,omitempty"`
}

// MCPSetlistReorderInput is the input schema for cantus_setlist_reorder.
type MCPSetlistReorderInput struct {
	SetlistID string   `json:"setlistId" jsonschema:"Setlist UUID"`
	ItemIDs   []string `json:"itemIds" jsonschema:"Complete ordered list of all item UUIDs in the setlist"`
}

// MCPSetlistReorderOutput is the output schema for cantus_setlist_reorder.
type MCPSetlistReorderOutput struct {
	Items []MCPSetlistItem `json:"items"`
}

func (f *Feature) registerSetlistMCP(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "cantus_setlist_search",
		Description: "Search parish-wide and organization-owned song setlists in the caller's active parish.",
	}, f.mcpSetlistSearch)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "cantus_setlist_get",
		Description: "Get a song setlist with its ordered snapshot items in the caller's active parish.",
	}, f.mcpSetlistGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "cantus_setlist_create",
		Description: "Create a new parish-wide or organization-owned song setlist in the caller's active parish.",
	}, f.mcpSetlistCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "cantus_setlist_clone",
		Description: "Clone an existing song setlist and its items into parish-wide or organization-owned scope.",
	}, f.mcpSetlistClone)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "cantus_setlist_set_item",
		Description: "Add, update, or remove a song item in a setlist (supports cantusId auto-fill).",
	}, f.mcpSetlistSetItem)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "cantus_setlist_reorder",
		Description: "Atomically reorder all items in a setlist using a complete list of item UUIDs.",
	}, f.mcpSetlistReorder)
}

func (f *Feature) authorizeSetlistMCP(ctx context.Context, act authz.Action) (user.Principal, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return user.Principal{}, err
	}
	if f.enforcer == nil {
		if act == authz.ActionWrite {
			return user.Principal{}, domain.ErrSetlistForbidden
		}
		return user.Principal{}, httpx.Forbidden("Forbidden.")
	}
	allowed, err := f.enforcer.Enforce(authz.UserSubject(p.UserID), authz.DomainGlobal, PermSetlist, act)
	if err != nil {
		return user.Principal{}, err
	}
	if !allowed {
		if act == authz.ActionWrite {
			return user.Principal{}, domain.ErrSetlistForbidden
		}
		return user.Principal{}, httpx.Forbidden("Forbidden.")
	}
	return p, nil
}

func (f *Feature) mcpSetlistSearch(ctx context.Context, _ *mcp.CallToolRequest, in MCPSetlistSearchInput) (*mcp.CallToolResult, MCPSetlistSearchOutput, error) {
	p, err := f.authorizeSetlistMCP(ctx, authz.ActionRead)
	if err != nil {
		return nil, MCPSetlistSearchOutput{}, err
	}
	orgID, err := parseOptionalMCPUUID(in.OrgID, "orgId")
	if err != nil {
		return nil, MCPSetlistSearchOutput{}, err
	}
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	rows, _, err := f.service.SearchSetlists(ctx, p, domain.SearchCantusSetlistRequest{
		Q: in.Q,
		Filter: &domain.CantusSetlistSearchFilter{
			OrgID:          orgID,
			ParokiWideOnly: in.ParokiWideOnly,
			MyOrgsOnly:     in.MyOrgsOnly,
		},
		Limit: limit,
	}, nil, nil, limit)
	if err != nil {
		return nil, MCPSetlistSearchOutput{}, err
	}
	out := make([]MCPSetlistSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, toMCPSetlistSummary(r))
	}
	return nil, MCPSetlistSearchOutput{Setlists: out}, nil
}

func (f *Feature) mcpSetlistGet(ctx context.Context, _ *mcp.CallToolRequest, in MCPSetlistGetInput) (*mcp.CallToolResult, MCPSetlistDetail, error) {
	p, err := f.authorizeSetlistMCP(ctx, authz.ActionRead)
	if err != nil {
		return nil, MCPSetlistDetail{}, err
	}
	setlistID, err := parseRequiredMCPUUID(in.SetlistID, "setlistId")
	if err != nil {
		return nil, MCPSetlistDetail{}, err
	}
	res, err := f.service.GetSetlist(ctx, p, setlistID)
	if err != nil {
		return nil, MCPSetlistDetail{}, err
	}
	return nil, toMCPSetlistDetail(res), nil
}

func (f *Feature) mcpSetlistCreate(ctx context.Context, _ *mcp.CallToolRequest, in MCPSetlistCreateInput) (*mcp.CallToolResult, MCPSetlistSummary, error) {
	p, err := f.authorizeSetlistMCP(ctx, authz.ActionWrite)
	if err != nil {
		return nil, MCPSetlistSummary{}, err
	}
	var orgID *uuid.UUID
	if in.OrgID != nil && strings.TrimSpace(*in.OrgID) != "" {
		parsed, uErr := parseRequiredMCPUUID(*in.OrgID, "orgId")
		if uErr != nil {
			return nil, MCPSetlistSummary{}, uErr
		}
		orgID = &parsed
	}
	res, err := f.service.CreateSetlist(ctx, p, domain.CreateCantusSetlistRequest{
		OrgID:       orgID,
		Title:       in.Title,
		Description: in.Description,
	})
	if err != nil {
		return nil, MCPSetlistSummary{}, err
	}
	return nil, toMCPSetlistSummary(res), nil
}

func (f *Feature) mcpSetlistClone(ctx context.Context, _ *mcp.CallToolRequest, in MCPSetlistCloneInput) (*mcp.CallToolResult, MCPSetlistDetail, error) {
	p, err := f.authorizeSetlistMCP(ctx, authz.ActionWrite)
	if err != nil {
		return nil, MCPSetlistDetail{}, err
	}
	setlistID, err := parseRequiredMCPUUID(in.SetlistID, "setlistId")
	if err != nil {
		return nil, MCPSetlistDetail{}, err
	}
	var orgID *uuid.UUID
	if in.OrgID != nil && strings.TrimSpace(*in.OrgID) != "" {
		parsed, uErr := parseRequiredMCPUUID(*in.OrgID, "orgId")
		if uErr != nil {
			return nil, MCPSetlistDetail{}, uErr
		}
		orgID = &parsed
	}
	res, err := f.service.CloneSetlist(ctx, p, setlistID, domain.CloneCantusSetlistRequest{
		Title:       in.Title,
		Description: in.Description,
		OrgID:       orgID,
		ClearOrgID:  in.ClearOrgID,
	})
	if err != nil {
		return nil, MCPSetlistDetail{}, err
	}
	return nil, toMCPSetlistDetail(res), nil
}

func (f *Feature) mcpSetlistSetItem(ctx context.Context, _ *mcp.CallToolRequest, in MCPSetlistSetItemInput) (*mcp.CallToolResult, MCPSetlistSetItemOutput, error) {
	p, err := f.authorizeSetlistMCP(ctx, authz.ActionWrite)
	if err != nil {
		return nil, MCPSetlistSetItemOutput{}, err
	}
	setlistID, err := parseRequiredMCPUUID(in.SetlistID, "setlistId")
	if err != nil {
		return nil, MCPSetlistSetItemOutput{}, err
	}

	action := strings.ToLower(strings.TrimSpace(in.Action))
	switch action {
	case "remove":
		if in.ItemID == nil || strings.TrimSpace(*in.ItemID) == "" {
			return nil, MCPSetlistSetItemOutput{}, domain.ValidationError("itemId", "REQUIRED", "itemId is required for remove action.")
		}
		itemID, uErr := parseRequiredMCPUUID(*in.ItemID, "itemId")
		if uErr != nil {
			return nil, MCPSetlistSetItemOutput{}, uErr
		}
		if dErr := f.service.DeleteSetlistItem(ctx, p, setlistID, itemID); dErr != nil {
			return nil, MCPSetlistSetItemOutput{}, dErr
		}
		removed := true
		return nil, MCPSetlistSetItemOutput{Removed: &removed}, nil

	case "set":
		var cantusID *uuid.UUID
		if in.CantusID != nil && strings.TrimSpace(*in.CantusID) != "" {
			parsed, uErr := parseRequiredMCPUUID(*in.CantusID, "cantusId")
			if uErr != nil {
				return nil, MCPSetlistSetItemOutput{}, uErr
			}
			cantusID = &parsed
		}

		if in.ItemID != nil && strings.TrimSpace(*in.ItemID) != "" {
			itemID, uErr := parseRequiredMCPUUID(*in.ItemID, "itemId")
			if uErr != nil {
				return nil, MCPSetlistSetItemOutput{}, uErr
			}
			res, uErr := f.service.UpdateSetlistItem(ctx, p, setlistID, itemID, domain.UpdateCantusSetlistItemRequest{
				Urutan:        in.Urutan,
				Bagian:        in.Bagian,
				CantusID:      cantusID,
				ClearCantusID: in.ClearCantusID,
				Sumber:        in.Sumber,
				Nomor:         in.Nomor,
				Judul:         in.Judul,
				NadaDasar:     in.NadaDasar,
				Note:          in.Note,
			})
			if uErr != nil {
				return nil, MCPSetlistSetItemOutput{}, uErr
			}
			item := toMCPSetlistItem(res)
			return nil, MCPSetlistSetItemOutput{Item: &item}, nil
		}

		bagian := ""
		if in.Bagian != nil {
			bagian = *in.Bagian
		}
		judul := ""
		if in.Judul != nil {
			judul = *in.Judul
		}
		res, cErr := f.service.CreateSetlistItem(ctx, p, setlistID, domain.CreateCantusSetlistItemRequest{
			Urutan:    in.Urutan,
			Bagian:    bagian,
			CantusID:  cantusID,
			Sumber:    in.Sumber,
			Nomor:     in.Nomor,
			Judul:     judul,
			NadaDasar: in.NadaDasar,
			Note:      in.Note,
		})
		if cErr != nil {
			return nil, MCPSetlistSetItemOutput{}, cErr
		}
		item := toMCPSetlistItem(res)
		return nil, MCPSetlistSetItemOutput{Item: &item}, nil

	default:
		return nil, MCPSetlistSetItemOutput{}, domain.ValidationError("action", "INVALID_ACTION", "action must be 'set' or 'remove'.")
	}
}

func (f *Feature) mcpSetlistReorder(ctx context.Context, _ *mcp.CallToolRequest, in MCPSetlistReorderInput) (*mcp.CallToolResult, MCPSetlistReorderOutput, error) {
	p, err := f.authorizeSetlistMCP(ctx, authz.ActionWrite)
	if err != nil {
		return nil, MCPSetlistReorderOutput{}, err
	}
	setlistID, err := parseRequiredMCPUUID(in.SetlistID, "setlistId")
	if err != nil {
		return nil, MCPSetlistReorderOutput{}, err
	}
	itemIDs := make([]uuid.UUID, 0, len(in.ItemIDs))
	for _, raw := range in.ItemIDs {
		id, uErr := parseRequiredMCPUUID(raw, "itemIds")
		if uErr != nil {
			return nil, MCPSetlistReorderOutput{}, uErr
		}
		itemIDs = append(itemIDs, id)
	}
	rows, err := f.service.ReorderSetlistItems(ctx, p, setlistID, domain.ReorderCantusSetlistItemsRequest{
		ItemIDs: itemIDs,
	})
	if err != nil {
		return nil, MCPSetlistReorderOutput{}, err
	}
	out := make([]MCPSetlistItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, toMCPSetlistItem(r))
	}
	return nil, MCPSetlistReorderOutput{Items: out}, nil
}

func parseRequiredMCPUUID(raw, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, domain.ValidationError(field, "INVALID_UUID", "Invalid UUID.")
	}
	return id, nil
}

func parseOptionalMCPUUID(raw, field string) (*uuid.UUID, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	id, err := parseRequiredMCPUUID(raw, field)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func toMCPSetlistSummary(r domain.CantusSetlistResponse) MCPSetlistSummary {
	var orgID *string
	if r.OrgID != nil {
		s := r.OrgID.String()
		orgID = &s
	}
	return MCPSetlistSummary{
		ID:          r.ID.String(),
		ParokiID:    r.ParokiID.String(),
		OrgID:       orgID,
		OrgName:     r.OrgName,
		Title:       r.Title,
		Description: r.Description,
		ItemCount:   r.ItemCount,
		CanManage:   r.CanManage,
		CreatedAt:   r.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toMCPSetlistItem(r domain.CantusSetlistItemResponse) MCPSetlistItem {
	var cantusID *string
	if r.CantusID != nil {
		s := r.CantusID.String()
		cantusID = &s
	}
	return MCPSetlistItem{
		ID:        r.ID.String(),
		ParokiID:  r.ParokiID.String(),
		SetlistID: r.SetlistID.String(),
		Urutan:    r.Urutan,
		Bagian:    r.Bagian,
		CantusID:  cantusID,
		Sumber:    r.Sumber,
		Nomor:     r.Nomor,
		Judul:     r.Judul,
		NadaDasar: r.NadaDasar,
		Note:      r.Note,
		CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toMCPSetlistDetail(r domain.CantusSetlistDetailResponse) MCPSetlistDetail {
	var orgID *string
	if r.OrgID != nil {
		s := r.OrgID.String()
		orgID = &s
	}
	items := make([]MCPSetlistItem, 0, len(r.Items))
	for _, it := range r.Items {
		items = append(items, toMCPSetlistItem(it))
	}
	return MCPSetlistDetail{
		ID:          r.ID.String(),
		ParokiID:    r.ParokiID.String(),
		OrgID:       orgID,
		OrgName:     r.OrgName,
		Title:       r.Title,
		Description: r.Description,
		ItemCount:   r.ItemCount,
		CanManage:   r.CanManage,
		Items:       items,
		CreatedAt:   r.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
