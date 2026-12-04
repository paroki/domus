package daftarlagu

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/daftarlagu/domain"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user"
)

// MCPDaftarLaguItem is the MCP-safe representation of a daftar lagu song item.
type MCPDaftarLaguItem struct {
	ID           string  `json:"id"`
	ParokiID     string  `json:"parokiId"`
	DaftarLaguID string  `json:"daftarLaguId"`
	Urutan       int     `json:"urutan"`
	Bagian       string  `json:"bagian"`
	CantusID     *string `json:"cantusId,omitempty"`
	Sumber       *string `json:"sumber,omitempty"`
	Nomor        *string `json:"nomor,omitempty"`
	Judul        string  `json:"judul"`
	NadaDasar    *string `json:"nadaDasar,omitempty"`
	Note         *string `json:"note,omitempty"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

// MCPDaftarLagu is the MCP-safe summary representation of a Daftar Lagu.
type MCPDaftarLagu struct {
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

// MCPDaftarLaguDetail is the MCP-safe detail representation of a Daftar Lagu with ordered items.
type MCPDaftarLaguDetail struct {
	ID          string              `json:"id"`
	ParokiID    string              `json:"parokiId"`
	OrgID       *string             `json:"orgId,omitempty"`
	OrgName     *string             `json:"orgName,omitempty"`
	Title       string              `json:"title"`
	Description *string             `json:"description,omitempty"`
	ItemCount   int                 `json:"itemCount"`
	CanManage   bool                `json:"canManage"`
	Items       []MCPDaftarLaguItem `json:"items"`
	CreatedAt   string              `json:"createdAt"`
	UpdatedAt   string              `json:"updatedAt"`
}

// DaftarLaguListInput is the input schema for daftar_lagu_list.
type DaftarLaguListInput struct {
	Query          string `json:"query,omitempty" jsonschema:"Optional text search query matching title or description"`
	OrgID          string `json:"orgId,omitempty" jsonschema:"Optional organization UUID filter"`
	ParokiWideOnly *bool  `json:"parokiWideOnly,omitempty" jsonschema:"When true, return only parish-wide daftar lagu"`
	MyOrgsOnly     *bool  `json:"myOrgsOnly,omitempty" jsonschema:"When true, return only daftar lagu owned by caller's organizations"`
	Limit          int    `json:"limit,omitempty" jsonschema:"Maximum number of daftar lagu to return (default 20, max 100)"`
}

// DaftarLaguListOutput is the output schema for daftar_lagu_list.
type DaftarLaguListOutput struct {
	DaftarLaguList []MCPDaftarLagu `json:"daftarLaguList"`
}

// DaftarLaguGetInput is the input schema for daftar_lagu_get.
type DaftarLaguGetInput struct {
	DaftarLaguID string `json:"daftarLaguId" jsonschema:"Daftar Lagu UUID"`
}

// DaftarLaguCreateInput is the input schema for daftar_lagu_create.
type DaftarLaguCreateInput struct {
	OrgID       *string `json:"orgId,omitempty" jsonschema:"Optional organization UUID; omit for a parish-wide daftar lagu"`
	Title       string  `json:"title" jsonschema:"Daftar Lagu title"`
	Description *string `json:"description,omitempty" jsonschema:"Optional description"`
}

// DaftarLaguAddItemInput is the input schema for daftar_lagu_add_item.
type DaftarLaguAddItemInput struct {
	DaftarLaguID string  `json:"daftarLaguId" jsonschema:"Daftar Lagu UUID"`
	Urutan       *int    `json:"urutan,omitempty" jsonschema:"Optional sort order (defaults to canonical bagian order)"`
	Bagian       string  `json:"bagian" jsonschema:"Song part slug or label (e.g. pembuka, kyrie, gloria, mazmur, persembahan, komuni, penutup)"`
	CantusID     *string `json:"cantusId,omitempty" jsonschema:"Optional Cantus song UUID; auto-fills judul, sumber, nomor, and nadaDasar"`
	Sumber       *string `json:"sumber,omitempty" jsonschema:"Optional songbook source (e.g. PS, MB)"`
	Nomor        *string `json:"nomor,omitempty" jsonschema:"Optional song number"`
	Judul        string  `json:"judul,omitempty" jsonschema:"Song title (required when cantusId is omitted)"`
	NadaDasar    *string `json:"nadaDasar,omitempty" jsonschema:"Optional base key (e.g. C, G, Dm)"`
	Note         *string `json:"note,omitempty" jsonschema:"Optional performance note"`
}

// DaftarLaguRemoveItemInput is the input schema for daftar_lagu_remove_item.
type DaftarLaguRemoveItemInput struct {
	DaftarLaguID string `json:"daftarLaguId" jsonschema:"Daftar Lagu UUID"`
	ItemID       string `json:"itemId" jsonschema:"Daftar Lagu item UUID"`
}

// DaftarLaguRemoveItemOutput is the output schema for daftar_lagu_remove_item.
type DaftarLaguRemoveItemOutput struct {
	Deleted bool `json:"deleted"`
}

// RegisterMCP registers Daftar Lagu tools on the MCP server.
func (f *Feature) RegisterMCP(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "daftar_lagu_list",
		Description: "List reusable parish-wide or organization-owned Daftar Lagu in the caller's active parish.",
	}, f.mcpList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "daftar_lagu_get",
		Description: "Get a Daftar Lagu with its ordered song items.",
	}, f.mcpGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "daftar_lagu_create",
		Description: "Create a reusable Daftar Lagu (parish-wide or organization-owned).",
	}, f.mcpCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "daftar_lagu_add_item",
		Description: "Add a song entry to a Daftar Lagu (supports cantusId auto-fill).",
	}, f.mcpAddItem)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "daftar_lagu_remove_item",
		Description: "Remove a song entry from a Daftar Lagu.",
	}, f.mcpRemoveItem)
}

func (f *Feature) mcpList(ctx context.Context, _ *mcp.CallToolRequest, in DaftarLaguListInput) (*mcp.CallToolResult, DaftarLaguListOutput, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, DaftarLaguListOutput{}, err
	}
	var orgID *uuid.UUID
	if strings.TrimSpace(in.OrgID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(in.OrgID))
		if err != nil || id == uuid.Nil {
			return nil, DaftarLaguListOutput{}, httpx.BadRequest("Invalid orgId.")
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
	items, _, err := f.service.Search(ctx, p, domain.SearchDaftarLaguRequest{
		Q: in.Query,
		Filter: &domain.DaftarLaguSearchFilter{
			OrgID:          orgID,
			ParokiWideOnly: in.ParokiWideOnly,
			MyOrgsOnly:     in.MyOrgsOnly,
		},
		Limit: limit,
	}, nil, nil, limit)
	if err != nil {
		return nil, DaftarLaguListOutput{}, err
	}
	out := make([]MCPDaftarLagu, 0, len(items))
	for _, it := range items {
		out = append(out, toMCPDaftarLagu(it))
	}
	return nil, DaftarLaguListOutput{DaftarLaguList: out}, nil
}

func (f *Feature) mcpGet(ctx context.Context, _ *mcp.CallToolRequest, in DaftarLaguGetInput) (*mcp.CallToolResult, MCPDaftarLaguDetail, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPDaftarLaguDetail{}, err
	}
	id, err := uuid.Parse(strings.TrimSpace(in.DaftarLaguID))
	if err != nil || id == uuid.Nil {
		return nil, MCPDaftarLaguDetail{}, httpx.BadRequest("Invalid daftarLaguId.")
	}
	res, err := f.service.Get(ctx, p, id)
	if err != nil {
		return nil, MCPDaftarLaguDetail{}, err
	}
	items := make([]MCPDaftarLaguItem, 0, len(res.Items))
	for _, it := range res.Items {
		items = append(items, toMCPDaftarLaguItem(it))
	}
	return nil, MCPDaftarLaguDetail{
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

func (f *Feature) mcpCreate(ctx context.Context, _ *mcp.CallToolRequest, in DaftarLaguCreateInput) (*mcp.CallToolResult, MCPDaftarLagu, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPDaftarLagu{}, err
	}
	var orgID *uuid.UUID
	if in.OrgID != nil && strings.TrimSpace(*in.OrgID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*in.OrgID))
		if err != nil || id == uuid.Nil {
			return nil, MCPDaftarLagu{}, httpx.BadRequest("Invalid orgId.")
		}
		orgID = &id
	}
	res, err := f.service.Create(ctx, p, domain.CreateDaftarLaguRequest{
		OrgID:       orgID,
		Title:       in.Title,
		Description: in.Description,
	})
	if err != nil {
		return nil, MCPDaftarLagu{}, err
	}
	return nil, toMCPDaftarLagu(res), nil
}

func (f *Feature) mcpAddItem(ctx context.Context, _ *mcp.CallToolRequest, in DaftarLaguAddItemInput) (*mcp.CallToolResult, MCPDaftarLaguItem, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, MCPDaftarLaguItem{}, err
	}
	daftarLaguID, err := uuid.Parse(strings.TrimSpace(in.DaftarLaguID))
	if err != nil || daftarLaguID == uuid.Nil {
		return nil, MCPDaftarLaguItem{}, httpx.BadRequest("Invalid daftarLaguId.")
	}
	var cantusID *uuid.UUID
	if in.CantusID != nil && strings.TrimSpace(*in.CantusID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*in.CantusID))
		if err != nil || id == uuid.Nil {
			return nil, MCPDaftarLaguItem{}, httpx.BadRequest("Invalid cantusId.")
		}
		cantusID = &id
	}
	res, err := f.service.CreateItem(ctx, p, daftarLaguID, domain.CreateDaftarLaguItemRequest{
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
		return nil, MCPDaftarLaguItem{}, err
	}
	return nil, toMCPDaftarLaguItem(res), nil
}

func (f *Feature) mcpRemoveItem(ctx context.Context, _ *mcp.CallToolRequest, in DaftarLaguRemoveItemInput) (*mcp.CallToolResult, DaftarLaguRemoveItemOutput, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return nil, DaftarLaguRemoveItemOutput{}, err
	}
	daftarLaguID, err := uuid.Parse(strings.TrimSpace(in.DaftarLaguID))
	if err != nil || daftarLaguID == uuid.Nil {
		return nil, DaftarLaguRemoveItemOutput{}, httpx.BadRequest("Invalid daftarLaguId.")
	}
	itemID, err := uuid.Parse(strings.TrimSpace(in.ItemID))
	if err != nil || itemID == uuid.Nil {
		return nil, DaftarLaguRemoveItemOutput{}, httpx.BadRequest("Invalid itemId.")
	}
	if err := f.service.DeleteItem(ctx, p, daftarLaguID, itemID); err != nil {
		return nil, DaftarLaguRemoveItemOutput{}, err
	}
	return nil, DaftarLaguRemoveItemOutput{Deleted: true}, nil
}

func toMCPDaftarLagu(s domain.DaftarLaguResponse) MCPDaftarLagu {
	return MCPDaftarLagu{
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

func toMCPDaftarLaguItem(it domain.DaftarLaguItemResponse) MCPDaftarLaguItem {
	return MCPDaftarLaguItem{
		ID:           it.ID.String(),
		ParokiID:     it.ParokiID.String(),
		DaftarLaguID: it.DaftarLaguID.String(),
		Urutan:       it.Urutan,
		Bagian:       it.Bagian,
		CantusID:     uuidPtrToString(it.CantusID),
		Sumber:       it.Sumber,
		Nomor:        it.Nomor,
		Judul:        it.Judul,
		NadaDasar:    it.NadaDasar,
		Note:         it.Note,
		CreatedAt:    it.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    it.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func uuidPtrToString(id *uuid.UUID) *string {
	if id == nil || *id == uuid.Nil {
		return nil
	}
	s := id.String()
	return &s
}
