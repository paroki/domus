package place

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/place/domain"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user"
)

// PlaceListInput is the input schema for place_list.
type PlaceListInput struct {
	Query          string `json:"query,omitempty" jsonschema:"Optional search text matching name, address, or notes"`
	OrgID          string `json:"orgId,omitempty" jsonschema:"Optional organization UUID filter"`
	ParokiWideOnly bool   `json:"parokiWideOnly,omitempty" jsonschema:"If true, return only parish-wide places (orgId is null)"`
	Visibility     string `json:"visibility,omitempty" jsonschema:"Optional visibility filter: public or private"`
	Limit          int    `json:"limit,omitempty" jsonschema:"Maximum number of places to return (1-100, default 20)"`
}

// MCPPlace is the MCP representation of a Place.
type MCPPlace struct {
	ID           string   `json:"id"`
	ParokiID     string   `json:"parokiId"`
	OrgID        *string  `json:"orgId,omitempty"`
	OrgCode      string   `json:"orgCode,omitempty"`
	OrgName      string   `json:"orgName,omitempty"`
	OrgJenis     string   `json:"orgJenis,omitempty"`
	Visibility   string   `json:"visibility"`
	Name         string   `json:"name"`
	Address      *string  `json:"address,omitempty"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`
	RadiusMeters int      `json:"radiusMeters"`
	MapURL       *string  `json:"mapUrl,omitempty"`
	Notes        *string  `json:"notes,omitempty"`
	CanManage    bool     `json:"canManage"`
	CreatedAt    string   `json:"createdAt"`
	UpdatedAt    string   `json:"updatedAt"`
}

// PlaceListOutput is the output schema for place_list.
type PlaceListOutput struct {
	Places  []MCPPlace `json:"places"`
	HasMore bool       `json:"hasMore"`
}

// PlaceGetInput is the input schema for place_get.
type PlaceGetInput struct {
	ID string `json:"id" jsonschema:"Place UUID"`
}

// PlaceGetOutput is the output schema for place_get.
type PlaceGetOutput struct {
	Place MCPPlace `json:"place"`
}

// PlaceCreateInput is the input schema for place_create.
type PlaceCreateInput struct {
	OrgID        string   `json:"orgId,omitempty" jsonschema:"Optional owning organization UUID (omit for parish-wide place)"`
	Visibility   string   `json:"visibility,omitempty" jsonschema:"Visibility: public (default) or private (org-owned only)"`
	Name         string   `json:"name" jsonschema:"Place name (1-160 characters)"`
	Address      *string  `json:"address,omitempty" jsonschema:"Optional street address (max 500 characters)"`
	Latitude     *float64 `json:"latitude,omitempty" jsonschema:"Optional latitude (-90..90); must be paired with longitude"`
	Longitude    *float64 `json:"longitude,omitempty" jsonschema:"Optional longitude (-180..180); must be paired with latitude"`
	RadiusMeters *int     `json:"radiusMeters,omitempty" jsonschema:"Optional geofence radius in meters (10..5000, default 100)"`
	MapURL       *string  `json:"mapUrl,omitempty" jsonschema:"Optional Google Maps URL (max 2048 characters)"`
	Notes        *string  `json:"notes,omitempty" jsonschema:"Optional notes (max 5000 characters)"`
}

// PlaceCreateOutput is the output schema for place_create.
type PlaceCreateOutput struct {
	Place MCPPlace `json:"place"`
}

// PlaceUpdateInput is the input schema for place_update.
type PlaceUpdateInput struct {
	ID               string   `json:"id" jsonschema:"Place UUID"`
	Visibility       *string  `json:"visibility,omitempty" jsonschema:"Optional visibility: public or private"`
	Name             *string  `json:"name,omitempty" jsonschema:"Optional place name (1-160 characters)"`
	Address          *string  `json:"address,omitempty" jsonschema:"Optional street address (max 500 characters)"`
	ClearAddress     bool     `json:"clearAddress,omitempty" jsonschema:"If true, clears address"`
	Latitude         *float64 `json:"latitude,omitempty" jsonschema:"Optional latitude (-90..90); must be paired with longitude"`
	Longitude        *float64 `json:"longitude,omitempty" jsonschema:"Optional longitude (-180..180); must be paired with latitude"`
	ClearCoordinates bool     `json:"clearCoordinates,omitempty" jsonschema:"If true, clears latitude and longitude"`
	RadiusMeters     *int     `json:"radiusMeters,omitempty" jsonschema:"Optional geofence radius in meters (10..5000)"`
	MapURL           *string  `json:"mapUrl,omitempty" jsonschema:"Optional Google Maps URL (max 2048 characters)"`
	ClearMapURL      bool     `json:"clearMapUrl,omitempty" jsonschema:"If true, clears mapUrl"`
	Notes            *string  `json:"notes,omitempty" jsonschema:"Optional notes (max 5000 characters)"`
	ClearNotes       bool     `json:"clearNotes,omitempty" jsonschema:"If true, clears notes"`
}

// PlaceUpdateOutput is the output schema for place_update.
type PlaceUpdateOutput struct {
	Place MCPPlace `json:"place"`
}

// RegisterMCP registers all place_* tools on the MCP server.
func (f *Feature) RegisterMCP(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "place_list",
		Description: "List places for the caller in their active paroki (parish-wide public places and places of organizations the caller belongs to).",
	}, f.mcpPlaceList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "place_get",
		Description: "Get details of a single place in the caller's active paroki.",
	}, f.mcpPlaceGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "place_create",
		Description: "Create a new parish-wide place (omit orgId, requires tenant:paroki-admin) or organization-owned place (requires org:admin) in the caller's active paroki.",
	}, f.mcpPlaceCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "place_update",
		Description: "Update an existing place (requires tenant:paroki-admin for parish-wide places or org:admin for org-owned places).",
	}, f.mcpPlaceUpdate)
}

func (f *Feature) mcpPlaceList(ctx context.Context, _ *mcp.CallToolRequest, in PlaceListInput) (*mcp.CallToolResult, PlaceListOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, PlaceListOutput{}, err
	}
	filter := &domain.PlaceSearchFilter{
		UserScope:  true,
		Visibility: in.Visibility,
	}
	if in.OrgID != "" {
		parsed, err := uuid.Parse(in.OrgID)
		if err != nil {
			return nil, PlaceListOutput{}, httpx.BadRequest("Invalid organization ID.")
		}
		filter.OrgID = &parsed
	}
	if in.ParokiWideOnly {
		t := true
		filter.ParokiWideOnly = &t
	}
	items, hasMore, err := f.service.SearchPlaces(
		ctx,
		p,
		domain.SearchPlacesRequest{
			Q:      in.Query,
			Filter: filter,
		},
		nil,
		nil,
		clampMCPLimit(in.Limit),
	)
	if err != nil {
		return nil, PlaceListOutput{}, err
	}
	out := make([]MCPPlace, 0, len(items))
	for _, item := range items {
		out = append(out, toMCPPlace(item))
	}
	return nil, PlaceListOutput{
		Places:  out,
		HasMore: hasMore,
	}, nil
}

func (f *Feature) mcpPlaceGet(ctx context.Context, _ *mcp.CallToolRequest, in PlaceGetInput) (*mcp.CallToolResult, PlaceGetOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, PlaceGetOutput{}, err
	}
	placeID, err := uuid.Parse(in.ID)
	if err != nil {
		return nil, PlaceGetOutput{}, httpx.BadRequest("Invalid place ID.")
	}
	item, err := f.service.GetPlace(ctx, p, placeID)
	if err != nil {
		return nil, PlaceGetOutput{}, err
	}
	return nil, PlaceGetOutput{Place: toMCPPlace(item)}, nil
}

func (f *Feature) mcpPlaceCreate(ctx context.Context, _ *mcp.CallToolRequest, in PlaceCreateInput) (*mcp.CallToolResult, PlaceCreateOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, PlaceCreateOutput{}, err
	}
	req := domain.CreatePlaceRequest{
		Visibility:   in.Visibility,
		Name:         in.Name,
		Address:      in.Address,
		Latitude:     in.Latitude,
		Longitude:    in.Longitude,
		RadiusMeters: in.RadiusMeters,
		MapURL:       in.MapURL,
		Notes:        in.Notes,
	}
	if in.OrgID != "" {
		parsed, err := uuid.Parse(in.OrgID)
		if err != nil {
			return nil, PlaceCreateOutput{}, httpx.BadRequest("Invalid organization ID.")
		}
		req.OrgID = &parsed
	}
	item, err := f.service.CreatePlace(ctx, p, req)
	if err != nil {
		return nil, PlaceCreateOutput{}, err
	}
	return nil, PlaceCreateOutput{Place: toMCPPlace(item)}, nil
}

func (f *Feature) mcpPlaceUpdate(ctx context.Context, _ *mcp.CallToolRequest, in PlaceUpdateInput) (*mcp.CallToolResult, PlaceUpdateOutput, error) {
	p, err := requireMCPTenant(ctx)
	if err != nil {
		return nil, PlaceUpdateOutput{}, err
	}
	placeID, err := uuid.Parse(in.ID)
	if err != nil {
		return nil, PlaceUpdateOutput{}, httpx.BadRequest("Invalid place ID.")
	}
	item, err := f.service.UpdatePlace(ctx, p, placeID, domain.UpdatePlaceRequest{
		Visibility:       in.Visibility,
		Name:             in.Name,
		Address:          in.Address,
		ClearAddress:     in.ClearAddress,
		Latitude:         in.Latitude,
		Longitude:        in.Longitude,
		ClearCoordinates: in.ClearCoordinates,
		RadiusMeters:     in.RadiusMeters,
		MapURL:           in.MapURL,
		ClearMapURL:      in.ClearMapURL,
		Notes:            in.Notes,
		ClearNotes:       in.ClearNotes,
	})
	if err != nil {
		return nil, PlaceUpdateOutput{}, err
	}
	return nil, PlaceUpdateOutput{Place: toMCPPlace(item)}, nil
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

func toMCPPlace(p domain.PlaceResponse) MCPPlace {
	var orgID *string
	if p.OrgID != nil {
		s := p.OrgID.String()
		orgID = &s
	}
	return MCPPlace{
		ID:           p.ID.String(),
		ParokiID:     p.ParokiID.String(),
		OrgID:        orgID,
		OrgCode:      p.OrgCode,
		OrgName:      p.OrgName,
		OrgJenis:     p.OrgJenis,
		Visibility:   p.Visibility,
		Name:         p.Name,
		Address:      p.Address,
		Latitude:     p.Latitude,
		Longitude:    p.Longitude,
		RadiusMeters: p.RadiusMeters,
		MapURL:       p.MapURL,
		Notes:        p.Notes,
		CanManage:    p.CanManage,
		CreatedAt:    p.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
