package setlist

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/setlist/domain"
	"github.com/paroki/domus/internal/user"
)

// MCPSetlistItem is the MCP-safe representation of a setlist song item.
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

// MCPSetlist is the MCP-safe summary representation of a Master Setlist.
type MCPSetlist struct {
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

// MCPSetlistDetail is the MCP-safe detail representation of a Master Setlist with ordered items.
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

// SetlistListInput is the input schema for setlist_list.
type SetlistListInput struct {
	Query          string `json:"query,omitempty" jsonschema:"Optional text search query matching title or description"`
	OrgID          string `json:"orgId,omitempty" jsonschema:"Optional organization UUID filter"`
	ParokiWideOnly *bool  `json:"parokiWideOnly,omitempty" jsonschema:"When true, return only parish-wide setlists"`
	MyOrgsOnly     *bool  `json:"myOrgsOnly,omitempty" jsonschema:"When true, return only setlists owned by caller's organizations"`
	Limit          int    `json:"limit,omitempty" jsonschema:"Maximum number of setlists to return (default 20, max 100)"`
}

// SetlistListOutput is the output schema for setlist_list.
type SetlistListOutput struct {
	Setlists []MCPSetlist `json:"setlists"`
}

// SetlistGetInput is the input schema for setlist_get.
type SetlistGetInput struct {
	SetlistID string `json:"setlistId" jsonschema:"Setlist UUID"`
}

// SetlistCreateInput is the input schema for setlist_create.
type SetlistCreateInput struct {
	OrgID       *string `json:"orgId,omitempty" jsonschema:"Optional organization UUID; omit for a parish-wide setlist"`
	Title       string  `json:"title" jsonschema:"Setlist title"`
	Description *string `json:"description,omitempty" jsonschema:"Optional description"`
}

// SetlistAddItemInput is the input schema for setlist_add_item.
type SetlistAddItemInput struct {
	SetlistID string  `json:"setlistId" jsonschema:"Setlist UUID"`
	Urutan    *int    `json:"urutan,omitempty" jsonschema:"Optional sort order (defaults to canonical bagian order)"`
	Bagian    string  `json:"bagian" jsonschema:"Song part slug or label (e.g. pembuka, kyrie, gloria, mazmur, persembahan, komuni, penutup)"`
	CantusID  *string `json:"cantusId,omitempty" jsonschema:"Optional Cantus song UUID; auto-fills judul, sumber, nomor, and nadaDasar"`
	Sumber    *string `json:"sumber,omitempty" jsonschema:"Optional songbook source (e.g. PS, MB)"`
	Nomor     *string `json:"nomor,omitempty" jsonschema:"Optional song number"`
	Judul     string  `json:"judul,omitempty" jsonschema:"Song title (required when cantusId is omitted)"`
	NadaDasar *string `json:"nadaDasar,omitempty" jsonschema:"Optional base key (e.g. C, G, Dm)"`
	Note      *string `json:"note,omitempty" jsonschema:"Optional performance note"`
}

// SetlistRemoveItemInput is the input schema for setlist_remove_item.
type SetlistRemoveItemInput struct {
	SetlistID string `json:"setlistId" jsonschema:"Setlist UUID"`
	ItemID    string `json:"itemId" jsonschema:"Setlist item UUID"`
}

// SetlistRemoveItemOutput is the output schema for setlist_remove_item.
type SetlistRemoveItemOutput struct {
	Deleted bool `json:"deleted"`
}

// RegisterMCP registers Master Setlist tools on the MCP server.
func (f *Feature) RegisterMCP(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "setlist_list",
		Description: "List reusable parish-wide or organization-owned Master Setlists in the caller's active parish.",
	}, f.mcpList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "setlist_get",
		Description: "Get a Master Setlist with its ordered song items.",
	}, f.mcpGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "setlist_create",
		Description: "Create a reusable Master Setlist (parish-wide or organization-owned).",
	}, f.mcpCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "setlist_add_item",
		Description: "Add a song entry to a Master Setlist (supports cantusId auto-fill).",
	}, f.mcpAddItem)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "setlist_remove_item",
		Description: "Remove a song entry from a Master Setlist.",
	}, f.mcpRemoveItem)
}

func (f *Feature) mcpList(ctx context.Context, _ *mcp.CallToolRequest, in SetlistListInput) (*mcp.CallToolResult, SetlistListOutput, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, SetlistListOutput{}, err
	}
	var orgID *uuid.UUID
	if strings.TrimSpace(in.OrgID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(in.OrgID))
		if err != nil || id == uuid.Nil {
			return nil, SetlistListOutput{}, httpx.BadRequest("Invalid orgId.")
		}
		orgID = &id
	}
	limit := in.Limit
	if limit <= 0 {
		limit = httpx.DefaultLimit
	}
	if limit > httpx.MaxLimit {
		limit = httpx.MaxLimit
	}
	items, _, err := f.service.Search(ctx, p, domain.SearchSetlistsRequest{
		Q: in.Query,
		Filter: &domain.SetlistSearchFilter{
			OrgID:          orgID,
			ParokiWideOnly: in.ParokiWideOnly,
			MyOrgsOnly:     in.MyOrgsOnly,
		},
		Limit: limit,
	}, nil, nil, limit)
	if err != nil {
		return nil, SetlistListOutput{}, err
	}
	out := make([]MCPSetlist, 0, len(items))
	for _, it := range items {
		out = append(out, toMCPSetlist(it))
	}
	return nil, SetlistListOutput{Setlists: out}, nil
}

func (f *Feature) mcpGet(ctx context.Context, _ *mcp.CallToolRequest, in SetlistGetInput) (*mcp.CallToolResult, MCPSetlistDetail, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPSetlistDetail{}, err
	}
	id, err := uuid.Parse(strings.TrimSpace(in.SetlistID))
	if err != nil || id == uuid.Nil {
		return nil, MCPSetlistDetail{}, httpx.BadRequest("Invalid setlistId.")
	}
	res, err := f.service.Get(ctx, p, id)
	if err != nil {
		return nil, MCPSetlistDetail{}, err
	}
	items := make([]MCPSetlistItem, 0, len(res.Items))
	for _, it := range res.Items {
		items = append(items, toMCPSetlistItem(it))
	}
	return nil, MCPSetlistDetail{
		ID:          res.ID.String(),
		ParokiID:    res.ParokiID.String(),
		OrgID:       uuidPtrToString(res.OrgID),
		OrgName:     res.OrgName,
		Title:       res.Title,
		Description: res.Description,
		ItemCount:   res.ItemCount,
		CanManage:   res.CanManage,
		Items:       items,
		CreatedAt:   res.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   res.UpdatedAt.UTC().Format(time.RFC3339),
	}, nil
}

func (f *Feature) mcpCreate(ctx context.Context, _ *mcp.CallToolRequest, in SetlistCreateInput) (*mcp.CallToolResult, MCPSetlist, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPSetlist{}, err
	}
	var orgID *uuid.UUID
	if in.OrgID != nil && strings.TrimSpace(*in.OrgID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*in.OrgID))
		if err != nil || id == uuid.Nil {
			return nil, MCPSetlist{}, httpx.BadRequest("Invalid orgId.")
		}
		orgID = &id
	}
	res, err := f.service.Create(ctx, p, domain.CreateSetlistRequest{
		OrgID:       orgID,
		Title:       in.Title,
		Description: in.Description,
	})
	if err != nil {
		return nil, MCPSetlist{}, err
	}
	return nil, toMCPSetlist(res), nil
}

func (f *Feature) mcpAddItem(ctx context.Context, _ *mcp.CallToolRequest, in SetlistAddItemInput) (*mcp.CallToolResult, MCPSetlistItem, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPSetlistItem{}, err
	}
	setlistID, err := uuid.Parse(strings.TrimSpace(in.SetlistID))
	if err != nil || setlistID == uuid.Nil {
		return nil, MCPSetlistItem{}, httpx.BadRequest("Invalid setlistId.")
	}
	var cantusID *uuid.UUID
	if in.CantusID != nil && strings.TrimSpace(*in.CantusID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*in.CantusID))
		if err != nil || id == uuid.Nil {
			return nil, MCPSetlistItem{}, httpx.BadRequest("Invalid cantusId.")
		}
		cantusID = &id
	}
	res, err := f.service.CreateItem(ctx, p, setlistID, domain.CreateSetlistItemRequest{
		Urutan:    in.Urutan,
		Bagian:    in.Bagian,
		CantusID:  cantusID,
		Sumber:    in.Sumber,
		Nomor:     in.Nomor,
		Judul:     in.Judul,
		NadaDasar: in.NadaDasar,
		Note:      in.Note,
	})
	if err != nil {
		return nil, MCPSetlistItem{}, err
	}
	return nil, toMCPSetlistItem(res), nil
}

func (f *Feature) mcpRemoveItem(ctx context.Context, _ *mcp.CallToolRequest, in SetlistRemoveItemInput) (*mcp.CallToolResult, SetlistRemoveItemOutput, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, SetlistRemoveItemOutput{}, err
	}
	setlistID, err := uuid.Parse(strings.TrimSpace(in.SetlistID))
	if err != nil || setlistID == uuid.Nil {
		return nil, SetlistRemoveItemOutput{}, httpx.BadRequest("Invalid setlistId.")
	}
	itemID, err := uuid.Parse(strings.TrimSpace(in.ItemID))
	if err != nil || itemID == uuid.Nil {
		return nil, SetlistRemoveItemOutput{}, httpx.BadRequest("Invalid itemId.")
	}
	if err := f.service.DeleteItem(ctx, p, setlistID, itemID); err != nil {
		return nil, SetlistRemoveItemOutput{}, err
	}
	return nil, SetlistRemoveItemOutput{Deleted: true}, nil
}

func toMCPSetlist(s domain.SetlistResponse) MCPSetlist {
	return MCPSetlist{
		ID:          s.ID.String(),
		ParokiID:    s.ParokiID.String(),
		OrgID:       uuidPtrToString(s.OrgID),
		OrgName:     s.OrgName,
		Title:       s.Title,
		Description: s.Description,
		ItemCount:   s.ItemCount,
		CanManage:   s.CanManage,
		CreatedAt:   s.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   s.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toMCPSetlistItem(it domain.SetlistItemResponse) MCPSetlistItem {
	return MCPSetlistItem{
		ID:        it.ID.String(),
		ParokiID:  it.ParokiID.String(),
		SetlistID: it.SetlistID.String(),
		Urutan:    it.Urutan,
		Bagian:    it.Bagian,
		CantusID:  uuidPtrToString(it.CantusID),
		Sumber:    it.Sumber,
		Nomor:     it.Nomor,
		Judul:     it.Judul,
		NadaDasar: it.NadaDasar,
		Note:      it.Note,
		CreatedAt: it.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: it.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func uuidPtrToString(id *uuid.UUID) *string {
	if id == nil || *id == uuid.Nil {
		return nil
	}
	s := id.String()
	return &s
}
