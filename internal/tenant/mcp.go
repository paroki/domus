package tenant

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/tenant/domain"
	"github.com/paroki/domus/internal/user"
)

// TenantGetCurrentInput is the input schema for tenant_get_current.
type TenantGetCurrentInput struct{}

// MCPTenant is the MCP-safe representation of a Tenant workspace.
type MCPTenant struct {
	ID            string         `json:"id"`
	ScopeType     string         `json:"scopeType"`
	KeuskupanID   string         `json:"keuskupanId"`
	ParokiID      *string        `json:"parokiId,omitempty"`
	Status        string         `json:"status"`
	Timezone      string         `json:"timezone"`
	LogoURL       *string        `json:"logoUrl,omitempty"`
	KopSurat      *string        `json:"kopSurat,omitempty"`
	Settings      map[string]any `json:"settings,omitempty"`
	Kode          string         `json:"kode"`
	Nama          string         `json:"nama"`
	KeuskupanNama *string        `json:"keuskupanNama,omitempty"`
	Alamat        *string        `json:"alamat,omitempty"`
	Telepon       *string        `json:"telepon,omitempty"`
	Email         *string        `json:"email,omitempty"`
	Website       *string        `json:"website,omitempty"`
	CanManage     bool           `json:"canManage"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
}

// TenantListWilayahInput is the input schema for tenant_list_wilayah.
type TenantListWilayahInput struct {
	Query  string `json:"query,omitempty"`
	Active *bool  `json:"active,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

// MCPTenantWilayah is the MCP-safe representation of a Wilayah.
type MCPTenantWilayah struct {
	ID                 string    `json:"id"`
	ParokiID           string    `json:"parokiId"`
	Jenis              string    `json:"jenis"`
	Kode               int       `json:"kode"`
	Slug               string    `json:"slug"`
	Nama               string    `json:"nama"`
	Koordinator        *string   `json:"koordinator,omitempty"`
	TeleponKoordinator *string   `json:"teleponKoordinator,omitempty"`
	Active             bool      `json:"active"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

// TenantListWilayahOutput is the output schema for tenant_list_wilayah.
type TenantListWilayahOutput struct {
	Wilayah []MCPTenantWilayah `json:"wilayah"`
}

// TenantListLingkunganInput is the input schema for tenant_list_lingkungan.
type TenantListLingkunganInput struct {
	WilayahID string `json:"wilayahId,omitempty"`
	Query     string `json:"query,omitempty"`
	Active    *bool  `json:"active,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}

// MCPTenantLingkungan is the MCP-safe representation of a Lingkungan.
type MCPTenantLingkungan struct {
	ID           string    `json:"id"`
	ParokiID     string    `json:"parokiId"`
	WilayahID    string    `json:"wilayahId"`
	Kode         int       `json:"kode"`
	Slug         string    `json:"slug"`
	Nama         string    `json:"nama"`
	Pelindung    *string   `json:"pelindung,omitempty"`
	Ketua        *string   `json:"ketua,omitempty"`
	TeleponKetua *string   `json:"teleponKetua,omitempty"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// TenantListLingkunganOutput is the output schema for tenant_list_lingkungan.
type TenantListLingkunganOutput struct {
	Lingkungan []MCPTenantLingkungan `json:"lingkungan"`
}

// RegisterMCP registers read-only tenant_* tools on the MCP server.
func (f *Feature) RegisterMCP(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "tenant_get_current",
		Description: "Get the caller's active paroki or keuskupan tenant workspace.",
	}, f.mcpTenantGetCurrent)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "tenant_list_wilayah",
		Description: "List territorial wilayah/stasi in the caller's active paroki.",
	}, f.mcpTenantListWilayah)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "tenant_list_lingkungan",
		Description: "List lingkungan in the caller's active paroki.",
	}, f.mcpTenantListLingkungan)
}

func (f *Feature) mcpTenantGetCurrent(ctx context.Context, _ *mcp.CallToolRequest, _ TenantGetCurrentInput) (*mcp.CallToolResult, MCPTenant, error) {
	p, ok := authx.FromContext(ctx)
	if !ok || p.UserID == uuid.Nil {
		return nil, MCPTenant{}, httpx.Unauthorized("Authentication is required.")
	}
	if f.enforcer != nil {
		allowed, err := f.enforcer.Enforce(p.Subject(), authz.DomainGlobal, PermManage, authz.ActionRead)
		if err != nil {
			return nil, MCPTenant{}, httpx.InternalError(err)
		}
		if !allowed {
			return nil, MCPTenant{}, httpx.Forbidden("insufficient permissions")
		}
	}
	res, err := f.service.GetCurrentTenant(ctx, p)
	if err != nil {
		return nil, MCPTenant{}, err
	}
	return nil, MCPTenant{
		ID:            res.ID.String(),
		ScopeType:     res.ScopeType,
		KeuskupanID:   res.KeuskupanID.String(),
		ParokiID:      optUUIDString(res.ParokiID),
		Status:        res.Status,
		Timezone:      res.Timezone,
		LogoURL:       res.LogoURL,
		KopSurat:      res.KopSurat,
		Settings:      res.Settings,
		Kode:          res.Kode,
		Nama:          res.Nama,
		KeuskupanNama: res.KeuskupanNama,
		Alamat:        res.Alamat,
		Telepon:       res.Telepon,
		Email:         res.Email,
		Website:       res.Website,
		CanManage:     res.CanManage,
		CreatedAt:     res.CreatedAt,
		UpdatedAt:     res.UpdatedAt,
	}, nil
}

func (f *Feature) mcpTenantListWilayah(ctx context.Context, _ *mcp.CallToolRequest, in TenantListWilayahInput) (*mcp.CallToolResult, TenantListWilayahOutput, error) {
	p, err := f.requireMCPTenantAccess(ctx, PermTeritorial, authz.ActionRead)
	if err != nil {
		return nil, TenantListWilayahOutput{}, err
	}
	limit := normalizeMCPLimit(in.Limit)
	var filter *domain.TenantWilayahSearchFilter
	if in.Active != nil {
		filter = &domain.TenantWilayahSearchFilter{Active: in.Active}
	}
	rows, _, err := f.service.SearchWilayah(ctx, p.ParokiID, domain.TenantSearchWilayahRequest{
		Q:      in.Query,
		Filter: filter,
	}, nil, nil, limit)
	if err != nil {
		return nil, TenantListWilayahOutput{}, err
	}
	out := make([]MCPTenantWilayah, 0, len(rows))
	for _, r := range rows {
		out = append(out, MCPTenantWilayah{
			ID:                 r.ID.String(),
			ParokiID:           r.ParokiID.String(),
			Jenis:              r.Jenis,
			Kode:               r.Kode,
			Slug:               r.Slug,
			Nama:               r.Nama,
			Koordinator:        r.Koordinator,
			TeleponKoordinator: r.TeleponKoordinator,
			Active:             r.Active,
			CreatedAt:          r.CreatedAt,
			UpdatedAt:          r.UpdatedAt,
		})
	}
	return nil, TenantListWilayahOutput{Wilayah: out}, nil
}

func (f *Feature) mcpTenantListLingkungan(ctx context.Context, _ *mcp.CallToolRequest, in TenantListLingkunganInput) (*mcp.CallToolResult, TenantListLingkunganOutput, error) {
	p, err := f.requireMCPTenantAccess(ctx, PermTeritorial, authz.ActionRead)
	if err != nil {
		return nil, TenantListLingkunganOutput{}, err
	}
	limit := normalizeMCPLimit(in.Limit)
	var filter *domain.TenantLingkunganSearchFilter
	if in.WilayahID != "" || in.Active != nil {
		filter = &domain.TenantLingkunganSearchFilter{Active: in.Active}
		if in.WilayahID != "" {
			wid, parseErr := uuid.Parse(in.WilayahID)
			if parseErr != nil {
				return nil, TenantListLingkunganOutput{}, httpx.BadRequest("Invalid wilayahId.")
			}
			filter.WilayahID = &wid
		}
	}
	rows, _, err := f.service.SearchLingkungan(ctx, p.ParokiID, domain.TenantSearchLingkunganRequest{
		Q:      in.Query,
		Filter: filter,
	}, nil, nil, limit)
	if err != nil {
		return nil, TenantListLingkunganOutput{}, err
	}
	out := make([]MCPTenantLingkungan, 0, len(rows))
	for _, r := range rows {
		out = append(out, MCPTenantLingkungan{
			ID:           r.ID.String(),
			ParokiID:     r.ParokiID.String(),
			WilayahID:    r.WilayahID.String(),
			Kode:         r.Kode,
			Slug:         r.Slug,
			Nama:         r.Nama,
			Pelindung:    r.Pelindung,
			Ketua:        r.Ketua,
			TeleponKetua: r.TeleponKetua,
			Active:       r.Active,
			CreatedAt:    r.CreatedAt,
			UpdatedAt:    r.UpdatedAt,
		})
	}
	return nil, TenantListLingkunganOutput{Lingkungan: out}, nil
}

func (f *Feature) requireMCPTenantAccess(ctx context.Context, perm string, act authz.Action) (user.Principal, error) {
	p, err := user.RequireTenant(ctx)
	if err != nil {
		return user.Principal{}, err
	}
	if f.enforcer == nil {
		return p, nil
	}
	allowed, err := f.enforcer.Enforce(p.Subject(), authz.DomainGlobal, perm, act)
	if err != nil {
		return user.Principal{}, httpx.InternalError(err)
	}
	if !allowed {
		return user.Principal{}, httpx.Forbidden("insufficient permissions")
	}
	return p, nil
}

func optUUIDString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func normalizeMCPLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}
