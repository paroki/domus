package ref

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/ref/domain"
	"github.com/paroki/domus/internal/user"
)

// RefGetParokiInput is the input schema for ref_get_paroki.
type RefGetParokiInput struct{}

// RefListParokiInput is the input schema for ref_list_paroki.
type RefListParokiInput struct {
	KeuskupanID string `json:"keuskupanId,omitempty"`
	KevikepanID string `json:"kevikepanId,omitempty"`
	Query       string `json:"query,omitempty"`
	Active      *bool  `json:"active,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

// RefListParokiOutput is the output schema for ref_list_paroki.
type RefListParokiOutput struct {
	Paroki []MCPRefParoki `json:"paroki"`
}

// MCPRefParoki is the MCP-safe representation of a Paroki.
type MCPRefParoki struct {
	ID           string    `json:"id"`
	KeuskupanID  string    `json:"keuskupanId"`
	KevikepanID  *string   `json:"kevikepanId,omitempty"`
	IndukID      *string   `json:"indukId,omitempty"`
	Kode         int       `json:"kode"`
	Slug         string    `json:"slug"`
	KodeResmi    *string   `json:"kodeResmi,omitempty"`
	Nama         string    `json:"nama"`
	Pelindung    *string   `json:"pelindung,omitempty"`
	Pastor       *string   `json:"pastor,omitempty"`
	Alamat       *string   `json:"alamat,omitempty"`
	KotaID       *string   `json:"kotaId,omitempty"`
	KecamatanID  *string   `json:"kecamatanId,omitempty"`
	KelurahanID  *string   `json:"kelurahanId,omitempty"`
	Telepon      *string   `json:"telepon,omitempty"`
	Fax          *string   `json:"fax,omitempty"`
	Email        *string   `json:"email,omitempty"`
	Website      *string   `json:"website,omitempty"`
	Latitude     *float64  `json:"latitude,omitempty"`
	Longitude    *float64  `json:"longitude,omitempty"`
	StatusParoki *string   `json:"statusParoki,omitempty"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// RefListLookupsInput is the input schema for ref_list_lookups.
type RefListLookupsInput struct {
	Category string `json:"category,omitempty"`
	Query    string `json:"query,omitempty"`
	Active   *bool  `json:"active,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

// MCPRefLookup is the MCP-safe representation of a Lookup.
type MCPRefLookup struct {
	ID        string    `json:"id"`
	ParokiID  *string   `json:"parokiId,omitempty"`
	Category  string    `json:"category"`
	Code      string    `json:"code"`
	Label     string    `json:"label"`
	SortOrder int       `json:"sortOrder"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// RefListLookupsOutput is the output schema for ref_list_lookups.
type RefListLookupsOutput struct {
	Lookups []MCPRefLookup `json:"lookups"`
}

// RefListKevikepanInput is the input schema for ref_list_kevikepan.
type RefListKevikepanInput struct {
	KeuskupanID string `json:"keuskupanId,omitempty"`
	Query       string `json:"query,omitempty"`
	Active      *bool  `json:"active,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

// MCPRefKevikepan is the MCP-safe representation of a Kevikepan.
type MCPRefKevikepan struct {
	ID          string    `json:"id"`
	KeuskupanID string    `json:"keuskupanId"`
	Kode        int       `json:"kode"`
	Slug        string    `json:"slug"`
	Nama        string    `json:"nama"`
	Vikep       *string   `json:"vikep,omitempty"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// RefListKevikepanOutput is the output schema for ref_list_kevikepan.
type RefListKevikepanOutput struct {
	Kevikepan []MCPRefKevikepan `json:"kevikepan"`
}

// RegisterMCP registers read-only ref_* tools on the MCP server.
func (f *Feature) RegisterMCP(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "ref_get_paroki",
		Description: "Get the caller's active paroki profile.",
	}, f.mcpRefGetParoki)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "ref_list_paroki",
		Description: "List paroki directory entries with optional keuskupanId/kevikepanId/query/active filters.",
	}, f.mcpRefListParoki)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "ref_list_kevikepan",
		Description: "List kevikepan for a keuskupan or the caller's active paroki's keuskupan.",
	}, f.mcpRefListKevikepan)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "ref_list_lookups",
		Description: "List merged global and active-paroki reference lookups.",
	}, f.mcpRefListLookups)
}

func (f *Feature) mcpRefGetParoki(ctx context.Context, _ *mcp.CallToolRequest, _ RefGetParokiInput) (*mcp.CallToolResult, MCPRefParoki, error) {
	p, err := f.requireMCPAccess(ctx, PermParoki, authz.ActionRead)
	if err != nil {
		return nil, MCPRefParoki{}, err
	}
	res, err := f.service.GetParoki(ctx, p.ParokiID)
	if err != nil {
		return nil, MCPRefParoki{}, err
	}
	return nil, toMCPRefParoki(*res), nil
}

func toMCPRefParoki(res domain.ParokiResponse) MCPRefParoki {
	return MCPRefParoki{
		ID:           res.ID.String(),
		KeuskupanID:  res.KeuskupanID.String(),
		KevikepanID:  optUUIDString(res.KevikepanID),
		IndukID:      optUUIDString(res.IndukID),
		Kode:         res.Kode,
		Slug:         res.Slug,
		KodeResmi:    res.KodeResmi,
		Nama:         res.Nama,
		Pelindung:    res.Pelindung,
		Pastor:       res.Pastor,
		Alamat:       res.Alamat,
		KotaID:       optUUIDString(res.KotaID),
		KecamatanID:  optUUIDString(res.KecamatanID),
		KelurahanID:  optUUIDString(res.KelurahanID),
		Telepon:      res.Telepon,
		Fax:          res.Fax,
		Email:        res.Email,
		Website:      res.Website,
		Latitude:     res.Latitude,
		Longitude:    res.Longitude,
		StatusParoki: res.StatusParoki,
		Active:       res.Active,
		CreatedAt:    res.CreatedAt,
		UpdatedAt:    res.UpdatedAt,
	}
}

func (f *Feature) mcpRefListParoki(ctx context.Context, _ *mcp.CallToolRequest, in RefListParokiInput) (*mcp.CallToolResult, RefListParokiOutput, error) {
	p, err := f.requireMCPGlobalAccess(ctx, PermParoki, authz.ActionRead)
	if err != nil {
		return nil, RefListParokiOutput{}, err
	}
	var filter domain.ParokiSearchFilter
	hasFilter := false
	if in.KeuskupanID != "" {
		kid, err := uuid.Parse(in.KeuskupanID)
		if err != nil {
			return nil, RefListParokiOutput{}, httpx.BadRequest("Invalid keuskupanId.")
		}
		filter.KeuskupanID = &kid
		hasFilter = true
	}
	if in.KevikepanID != "" {
		kvid, err := uuid.Parse(in.KevikepanID)
		if err != nil {
			return nil, RefListParokiOutput{}, httpx.BadRequest("Invalid kevikepanId.")
		}
		filter.KevikepanID = &kvid
		hasFilter = true
	}
	if in.Active != nil {
		filter.Active = in.Active
		hasFilter = true
	}
	var filterPtr *domain.ParokiSearchFilter
	if hasFilter {
		filterPtr = &filter
	}
	items, _, err := f.service.SearchParoki(
		ctx,
		p,
		domain.SearchParokiRequest{
			Q:      in.Query,
			Filter: filterPtr,
		},
		nil,
		nil,
		clampMCPLimit(in.Limit, 50, 100),
	)
	if err != nil {
		return nil, RefListParokiOutput{}, err
	}
	out := make([]MCPRefParoki, 0, len(items))
	for _, p := range items {
		out = append(out, toMCPRefParoki(p))
	}
	return nil, RefListParokiOutput{Paroki: out}, nil
}

func optUUIDString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func (f *Feature) mcpRefListLookups(ctx context.Context, _ *mcp.CallToolRequest, in RefListLookupsInput) (*mcp.CallToolResult, RefListLookupsOutput, error) {
	p, err := f.requireMCPAccess(ctx, PermMasterData, authz.ActionRead)
	if err != nil {
		return nil, RefListLookupsOutput{}, err
	}
	var filter *domain.LookupSearchFilter
	if in.Category != "" || in.Active != nil {
		filter = &domain.LookupSearchFilter{Category: in.Category, Active: in.Active}
	}
	items, _, err := f.service.SearchLookups(
		ctx,
		p,
		domain.SearchLookupsRequest{Q: in.Query, Filter: filter},
		nil,
		nil,
		clampMCPLimit(in.Limit, 50, 100),
	)
	if err != nil {
		return nil, RefListLookupsOutput{}, err
	}
	out := make([]MCPRefLookup, 0, len(items))
	for _, l := range items {
		var parokiID *string
		if l.ParokiID != nil {
			s := l.ParokiID.String()
			parokiID = &s
		}
		out = append(out, MCPRefLookup{
			ID:        l.ID.String(),
			ParokiID:  parokiID,
			Category:  l.Category,
			Code:      l.Code,
			Label:     l.Label,
			SortOrder: l.SortOrder,
			Active:    l.Active,
			CreatedAt: l.CreatedAt,
			UpdatedAt: l.UpdatedAt,
		})
	}
	return nil, RefListLookupsOutput{Lookups: out}, nil
}

func (f *Feature) mcpRefListKevikepan(ctx context.Context, _ *mcp.CallToolRequest, in RefListKevikepanInput) (*mcp.CallToolResult, RefListKevikepanOutput, error) {
	if _, err := f.requireMCPGlobalAccess(ctx, PermKevikepan, authz.ActionRead); err != nil {
		return nil, RefListKevikepanOutput{}, err
	}
	var keuskupanID uuid.UUID
	if in.KeuskupanID != "" {
		parsed, err := uuid.Parse(in.KeuskupanID)
		if err != nil {
			return nil, RefListKevikepanOutput{}, httpx.BadRequest("Invalid keuskupanId.")
		}
		keuskupanID = parsed
	} else {
		tp, err := user.RequireTenant(ctx)
		if err != nil {
			return nil, RefListKevikepanOutput{}, err
		}
		paroki, err := f.service.GetParoki(ctx, tp.ParokiID)
		if err != nil {
			return nil, RefListKevikepanOutput{}, err
		}
		keuskupanID = paroki.KeuskupanID
	}

	items, _, err := f.service.SearchKevikepan(
		ctx,
		domain.SearchKevikepanRequest{
			Q: in.Query,
			Filter: &domain.KevikepanSearchFilter{
				KeuskupanID: &keuskupanID,
				Active:      in.Active,
			},
		},
		nil,
		nil,
		clampMCPLimit(in.Limit, 50, 100),
	)
	if err != nil {
		return nil, RefListKevikepanOutput{}, err
	}
	out := make([]MCPRefKevikepan, 0, len(items))
	for _, k := range items {
		out = append(out, MCPRefKevikepan{
			ID:          k.ID.String(),
			KeuskupanID: k.KeuskupanID.String(),
			Kode:        k.Kode,
			Slug:        k.Slug,
			Nama:        k.Nama,
			Vikep:       k.Vikep,
			Active:      k.Active,
			CreatedAt:   k.CreatedAt,
			UpdatedAt:   k.UpdatedAt,
		})
	}
	return nil, RefListKevikepanOutput{Kevikepan: out}, nil
}

func (f *Feature) requireMCPGlobalAccess(ctx context.Context, resource string, action authz.Action) (user.Principal, error) {
	p, ok := user.UserContext(ctx)
	if !ok || p.UserID == uuid.Nil {
		return user.Principal{}, httpx.Unauthorized("Authentication is required.")
	}
	if f.enforcer != nil {
		allowed, err := f.enforcer.Enforce(authz.UserSubject(p.UserID), authz.DomainGlobal, resource, action)
		if err != nil {
			return user.Principal{}, err
		}
		if !allowed {
			return user.Principal{}, httpx.Forbidden("Forbidden.")
		}
	}
	return p, nil
}

func (f *Feature) requireMCPAccess(ctx context.Context, resource string, action authz.Action) (user.Principal, error) {
	if _, err := f.requireMCPGlobalAccess(ctx, resource, action); err != nil {
		return user.Principal{}, err
	}
	tp, err := user.RequireTenant(ctx)
	if err != nil {
		return user.Principal{}, err
	}
	return tp, nil
}

func clampMCPLimit(limit, def, max int) int {
	if limit <= 0 {
		return def
	}
	if limit > max {
		return max
	}
	return limit
}
