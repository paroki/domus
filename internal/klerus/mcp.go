package klerus

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/klerus/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user"
)

// MCPKlerusPenugasanItem is the MCP-safe representation of a KlerusPenugasan row.
type MCPKlerusPenugasanItem struct {
	ID                string    `json:"id"`
	KlerusID          string    `json:"klerusId"`
	ScopeType         string    `json:"scopeType"`
	KeuskupanID       *string   `json:"keuskupanId,omitempty"`
	KevikepanID       *string   `json:"kevikepanId,omitempty"`
	ParokiID          *string   `json:"parokiId,omitempty"`
	Jabatan           string    `json:"jabatan"`
	KeteranganJabatan *string   `json:"keteranganJabatan,omitempty"`
	NomorSK           *string   `json:"nomorSk,omitempty"`
	TanggalMulai      string    `json:"tanggalMulai"`
	TanggalSelesai    *string   `json:"tanggalSelesai,omitempty"`
	Active            bool      `json:"active"`
	Catatan           *string   `json:"catatan,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// MCPKlerusItem is the MCP-safe representation of a Klerus profile.
type MCPKlerusItem struct {
	ID              string                   `json:"id"`
	Kode            string                   `json:"kode"`
	Nama            string                   `json:"nama"`
	NamaTampilan    string                   `json:"namaTampilan"`
	Tahbisan        string                   `json:"tahbisan"`
	Jenis           string                   `json:"jenis"`
	Kongregasi      *string                  `json:"kongregasi,omitempty"`
	KeuskupanID     *string                  `json:"keuskupanId,omitempty"`
	UserID          *string                  `json:"userId,omitempty"`
	TempatLahir     *string                  `json:"tempatLahir,omitempty"`
	TanggalLahir    *string                  `json:"tanggalLahir,omitempty"`
	TanggalTahbisan *string                  `json:"tanggalTahbisan,omitempty"`
	Telepon         *string                  `json:"telepon,omitempty"`
	Email           *string                  `json:"email,omitempty"`
	FotoURL         *string                  `json:"fotoUrl,omitempty"`
	Status          string                   `json:"status"`
	Catatan         *string                  `json:"catatan,omitempty"`
	Penugasan       []MCPKlerusPenugasanItem `json:"penugasan,omitempty"`
	CreatedAt       time.Time                `json:"createdAt"`
	UpdatedAt       time.Time                `json:"updatedAt"`
}

// MCPKlerusSearchInput holds parameters for klerus_search.
type MCPKlerusSearchInput struct {
	Query          string `json:"query,omitempty" jsonschema:"Search text across nama, kode, or email"`
	Kode           string `json:"kode,omitempty" jsonschema:"Exact klerus slug code"`
	KeuskupanID    string `json:"keuskupanId,omitempty" jsonschema:"Filter by keuskupan UUID"`
	KevikepanID    string `json:"kevikepanId,omitempty" jsonschema:"Filter by kevikepan UUID"`
	ParokiID       string `json:"parokiId,omitempty" jsonschema:"Filter by paroki UUID"`
	Jabatan        string `json:"jabatan,omitempty" jsonschema:"Filter by assignment jabatan"`
	Tahbisan       string `json:"tahbisan,omitempty" jsonschema:"Filter by tahbisan: diakon, imam, or uskup"`
	Jenis          string `json:"jenis,omitempty" jsonschema:"Filter by jenis: diosesan or religius"`
	Kongregasi     string `json:"kongregasi,omitempty" jsonschema:"Filter by kongregasi lookup code (e.g. svd, sj, msf)"`
	Status         string `json:"status,omitempty" jsonschema:"Filter by status: aktif, cuti_studi, emeritus, wafat, nonaktif"`
	PenugasanAktif *bool  `json:"penugasanAktif,omitempty" jsonschema:"Filter by active assignment status"`
	Limit          int    `json:"limit,omitempty" jsonschema:"Maximum results (1-100, default 20)"`
}

// MCPKlerusSearchOutput holds the result list for klerus_search.
type MCPKlerusSearchOutput struct {
	Klerus []MCPKlerusItem `json:"klerus"`
}

// MCPKlerusGetInput holds parameters for klerus_get.
type MCPKlerusGetInput struct {
	KlerusID string `json:"klerusId" jsonschema:"Klerus UUID"`
}

// MCPKlerusCreateInput holds parameters for klerus_create.
type MCPKlerusCreateInput struct {
	Kode            *string `json:"kode,omitempty" jsonschema:"Optional unique lowercase slug; auto-generated from nama if omitted"`
	Nama            string  `json:"nama" jsonschema:"Pure clergy full name without honorifics or titles"`
	Tahbisan        string  `json:"tahbisan" jsonschema:"Ordination level: diakon, imam, or uskup"`
	Jenis           string  `json:"jenis" jsonschema:"Clergy type: diosesan or religius"`
	Kongregasi      *string `json:"kongregasi,omitempty" jsonschema:"Global kongregasi lookup code (required when jenis is religius)"`
	KeuskupanID     *string `json:"keuskupanId,omitempty" jsonschema:"Home keuskupan UUID"`
	UserID          *string `json:"userId,omitempty" jsonschema:"Optional linked Domus user UUID"`
	TempatLahir     *string `json:"tempatLahir,omitempty" jsonschema:"Birthplace"`
	TanggalLahir    *string `json:"tanggalLahir,omitempty" jsonschema:"Birth date in RFC3339 or YYYY-MM-DD format"`
	TanggalTahbisan *string `json:"tanggalTahbisan,omitempty" jsonschema:"Ordination date in RFC3339 or YYYY-MM-DD format"`
	Telepon         *string `json:"telepon,omitempty" jsonschema:"Phone number"`
	Email           *string `json:"email,omitempty" jsonschema:"Email address"`
	FotoURL         *string `json:"fotoUrl,omitempty" jsonschema:"Photo URL"`
	Status          *string `json:"status,omitempty" jsonschema:"Status: aktif, cuti_studi, emeritus, wafat, or nonaktif"`
	Catatan         *string `json:"catatan,omitempty" jsonschema:"Notes"`
}

// MCPKlerusUpdateInput holds parameters for klerus_update.
type MCPKlerusUpdateInput struct {
	KlerusID        string  `json:"klerusId" jsonschema:"Klerus UUID"`
	Kode            *string `json:"kode,omitempty" jsonschema:"Unique lowercase slug"`
	Nama            *string `json:"nama,omitempty" jsonschema:"Pure clergy full name without honorifics or titles"`
	Tahbisan        *string `json:"tahbisan,omitempty" jsonschema:"Ordination level: diakon, imam, or uskup"`
	Jenis           *string `json:"jenis,omitempty" jsonschema:"Clergy type: diosesan or religius"`
	Kongregasi      *string `json:"kongregasi,omitempty" jsonschema:"Global kongregasi lookup code"`
	KeuskupanID     *string `json:"keuskupanId,omitempty" jsonschema:"Home keuskupan UUID"`
	UserID          *string `json:"userId,omitempty" jsonschema:"Linked Domus user UUID"`
	TempatLahir     *string `json:"tempatLahir,omitempty" jsonschema:"Birthplace"`
	TanggalLahir    *string `json:"tanggalLahir,omitempty" jsonschema:"Birth date in RFC3339 or YYYY-MM-DD format"`
	TanggalTahbisan *string `json:"tanggalTahbisan,omitempty" jsonschema:"Ordination date in RFC3339 or YYYY-MM-DD format"`
	Telepon         *string `json:"telepon,omitempty" jsonschema:"Phone number"`
	Email           *string `json:"email,omitempty" jsonschema:"Email address"`
	FotoURL         *string `json:"fotoUrl,omitempty" jsonschema:"Photo URL"`
	Status          *string `json:"status,omitempty" jsonschema:"Status: aktif, cuti_studi, emeritus, wafat, or nonaktif"`
	Catatan         *string `json:"catatan,omitempty" jsonschema:"Notes"`
}

// MCPKlerusSetPenugasanInput holds parameters for klerus_set_penugasan (create or update).
type MCPKlerusSetPenugasanInput struct {
	KlerusID          string  `json:"klerusId" jsonschema:"Klerus UUID"`
	PenugasanID       *string `json:"penugasanId,omitempty" jsonschema:"Existing assignment UUID to update; omit to create a new assignment"`
	ScopeType         string  `json:"scopeType,omitempty" jsonschema:"Unit scope: keuskupan, kevikepan, or paroki (required when creating)"`
	KeuskupanID       *string `json:"keuskupanId,omitempty" jsonschema:"Keuskupan UUID (required for keuskupan scope)"`
	KevikepanID       *string `json:"kevikepanId,omitempty" jsonschema:"Kevikepan UUID (required for kevikepan scope)"`
	ParokiID          *string `json:"parokiId,omitempty" jsonschema:"Paroki UUID (required for paroki scope)"`
	Jabatan           string  `json:"jabatan,omitempty" jsonschema:"Position: uskup, vikjen, sekjen, ekonom, vikep, pastor_kepala, pastor_rekan, administrator_paroki, diakon, or lainnya (required when creating)"`
	KeteranganJabatan *string `json:"keteranganJabatan,omitempty" jsonschema:"Custom role description"`
	NomorSK           *string `json:"nomorSk,omitempty" jsonschema:"Decree/SK number"`
	TanggalMulai      string  `json:"tanggalMulai,omitempty" jsonschema:"Start date in YYYY-MM-DD format (required when creating)"`
	TanggalSelesai    *string `json:"tanggalSelesai,omitempty" jsonschema:"End date in YYYY-MM-DD format"`
	Active            *bool   `json:"active,omitempty" jsonschema:"Whether assignment is active (defaults to true on create)"`
	Catatan           *string `json:"catatan,omitempty" jsonschema:"Notes"`
}

// RegisterMCP registers klerus MCP tools for Rafael.
func (f *Feature) RegisterMCP(s *mcp.Server) {
	if s == nil {
		return
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "klerus_search",
		Description: "Search clergy (klerus) profiles by name, code, ordination, type, order, status, or assignment unit.",
	}, f.mcpKlerusSearch)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "klerus_get",
		Description: "Get a single clergy (klerus) profile and its assignment history by ID.",
	}, f.mcpKlerusGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "klerus_create",
		Description: "Create a new clergy (klerus) profile.",
	}, f.mcpKlerusCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "klerus_update",
		Description: "Update a clergy (klerus) profile and sync active leader display names.",
	}, f.mcpKlerusUpdate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "klerus_set_penugasan",
		Description: "Create or update a clergy assignment to a keuskupan, kevikepan, or paroki (auto-rotates single-leader positions).",
	}, f.mcpKlerusSetPenugasan)
}

func requireMCPActor(ctx context.Context) (authx.Principal, error) {
	p, ok := user.UserContext(ctx)
	if !ok || p.UserID == uuid.Nil {
		return authx.Principal{}, httpx.Unauthorized("Authentication is required.")
	}
	return p, nil
}

func (f *Feature) authorizeMCPRead(ctx context.Context) (authx.Principal, error) {
	p, err := requireMCPActor(ctx)
	if err != nil {
		return authx.Principal{}, err
	}
	if f.enforcer == nil {
		return p, nil
	}
	allowed, err := f.enforcer.Enforce(authz.UserSubject(p.UserID), authz.DomainGlobal, PermKlerus, authz.ActionRead)
	if err != nil {
		return authx.Principal{}, err
	}
	if !allowed {
		return authx.Principal{}, domain.ErrKlerusForbidden
	}
	return p, nil
}

func (f *Feature) mcpKlerusSearch(ctx context.Context, _ *mcp.CallToolRequest, in MCPKlerusSearchInput) (*mcp.CallToolResult, MCPKlerusSearchOutput, error) {
	if _, err := f.authorizeMCPRead(ctx); err != nil {
		return nil, MCPKlerusSearchOutput{}, err
	}
	limit := in.Limit
	if limit <= 0 {
		limit = httpx.DefaultLimit
	}
	if limit > httpx.MaxLimit {
		limit = httpx.MaxLimit
	}
	keuskupanID, err := parseOptUUID(in.KeuskupanID, "keuskupanId")
	if err != nil {
		return nil, MCPKlerusSearchOutput{}, err
	}
	kevikepanID, err := parseOptUUID(in.KevikepanID, "kevikepanId")
	if err != nil {
		return nil, MCPKlerusSearchOutput{}, err
	}
	parokiID, err := parseOptUUID(in.ParokiID, "parokiId")
	if err != nil {
		return nil, MCPKlerusSearchOutput{}, err
	}

	items, _, err := f.service.SearchKlerus(ctx, domain.SearchKlerusRequest{
		Q: in.Query,
		Filter: &domain.KlerusSearchFilter{
			Kode:           in.Kode,
			KeuskupanID:    keuskupanID,
			KevikepanID:    kevikepanID,
			ParokiID:       parokiID,
			Jabatan:        in.Jabatan,
			Tahbisan:       in.Tahbisan,
			Jenis:          in.Jenis,
			Kongregasi:     in.Kongregasi,
			Status:         in.Status,
			PenugasanAktif: in.PenugasanAktif,
		},
		Limit: limit,
	}, nil, nil, limit)
	if err != nil {
		return nil, MCPKlerusSearchOutput{}, err
	}
	out := make([]MCPKlerusItem, 0, len(items))
	for _, item := range items {
		out = append(out, toMCPKlerusItem(item))
	}
	return nil, MCPKlerusSearchOutput{Klerus: out}, nil
}

func (f *Feature) mcpKlerusGet(ctx context.Context, _ *mcp.CallToolRequest, in MCPKlerusGetInput) (*mcp.CallToolResult, MCPKlerusItem, error) {
	if _, err := f.authorizeMCPRead(ctx); err != nil {
		return nil, MCPKlerusItem{}, err
	}
	id, err := uuid.Parse(strings.TrimSpace(in.KlerusID))
	if err != nil {
		return nil, MCPKlerusItem{}, httpx.BadRequest("Invalid klerusId.")
	}
	res, err := f.service.GetKlerus(ctx, id)
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	return nil, toMCPKlerusItem(res), nil
}

func (f *Feature) mcpKlerusCreate(ctx context.Context, _ *mcp.CallToolRequest, in MCPKlerusCreateInput) (*mcp.CallToolResult, MCPKlerusItem, error) {
	p, err := requireMCPActor(ctx)
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	keuskupanID, err := parseOptUUIDPtr(in.KeuskupanID, "keuskupanId")
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	userID, err := parseOptUUIDPtr(in.UserID, "userId")
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	tglLahir, err := parseOptDatePtr(in.TanggalLahir, "tanggalLahir")
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	tglTahbisan, err := parseOptDatePtr(in.TanggalTahbisan, "tanggalTahbisan")
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	res, err := f.service.CreateKlerus(ctx, p, domain.CreateKlerusRequest{
		Kode:            in.Kode,
		Nama:            in.Nama,
		Tahbisan:        in.Tahbisan,
		Jenis:           in.Jenis,
		Kongregasi:      in.Kongregasi,
		KeuskupanID:     keuskupanID,
		UserID:          userID,
		TempatLahir:     in.TempatLahir,
		TanggalLahir:    tglLahir,
		TanggalTahbisan: tglTahbisan,
		Telepon:         in.Telepon,
		Email:           in.Email,
		FotoURL:         in.FotoURL,
		Status:          in.Status,
		Catatan:         in.Catatan,
	})
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	return nil, toMCPKlerusItem(res), nil
}

func (f *Feature) mcpKlerusUpdate(ctx context.Context, _ *mcp.CallToolRequest, in MCPKlerusUpdateInput) (*mcp.CallToolResult, MCPKlerusItem, error) {
	p, err := requireMCPActor(ctx)
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	id, err := uuid.Parse(strings.TrimSpace(in.KlerusID))
	if err != nil {
		return nil, MCPKlerusItem{}, httpx.BadRequest("Invalid klerusId.")
	}
	keuskupanID, err := parseOptUUIDPtr(in.KeuskupanID, "keuskupanId")
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	userID, err := parseOptUUIDPtr(in.UserID, "userId")
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	tglLahir, err := parseOptDatePtr(in.TanggalLahir, "tanggalLahir")
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	tglTahbisan, err := parseOptDatePtr(in.TanggalTahbisan, "tanggalTahbisan")
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	res, err := f.service.UpdateKlerus(ctx, p, id, domain.UpdateKlerusRequest{
		Kode:            in.Kode,
		Nama:            in.Nama,
		Tahbisan:        in.Tahbisan,
		Jenis:           in.Jenis,
		Kongregasi:      in.Kongregasi,
		KeuskupanID:     keuskupanID,
		UserID:          userID,
		TempatLahir:     in.TempatLahir,
		TanggalLahir:    tglLahir,
		TanggalTahbisan: tglTahbisan,
		Telepon:         in.Telepon,
		Email:           in.Email,
		FotoURL:         in.FotoURL,
		Status:          in.Status,
		Catatan:         in.Catatan,
	})
	if err != nil {
		return nil, MCPKlerusItem{}, err
	}
	return nil, toMCPKlerusItem(res), nil
}

func (f *Feature) mcpKlerusSetPenugasan(ctx context.Context, _ *mcp.CallToolRequest, in MCPKlerusSetPenugasanInput) (*mcp.CallToolResult, MCPKlerusPenugasanItem, error) {
	p, err := requireMCPActor(ctx)
	if err != nil {
		return nil, MCPKlerusPenugasanItem{}, err
	}
	klerusID, err := uuid.Parse(strings.TrimSpace(in.KlerusID))
	if err != nil {
		return nil, MCPKlerusPenugasanItem{}, httpx.BadRequest("Invalid klerusId.")
	}
	keuskupanID, err := parseOptUUIDPtr(in.KeuskupanID, "keuskupanId")
	if err != nil {
		return nil, MCPKlerusPenugasanItem{}, err
	}
	kevikepanID, err := parseOptUUIDPtr(in.KevikepanID, "kevikepanId")
	if err != nil {
		return nil, MCPKlerusPenugasanItem{}, err
	}
	parokiID, err := parseOptUUIDPtr(in.ParokiID, "parokiId")
	if err != nil {
		return nil, MCPKlerusPenugasanItem{}, err
	}
	tglSelesai, err := parseOptDatePtr(in.TanggalSelesai, "tanggalSelesai")
	if err != nil {
		return nil, MCPKlerusPenugasanItem{}, err
	}

	if in.PenugasanID != nil && strings.TrimSpace(*in.PenugasanID) != "" {
		penugasanID, err := uuid.Parse(strings.TrimSpace(*in.PenugasanID))
		if err != nil {
			return nil, MCPKlerusPenugasanItem{}, httpx.BadRequest("Invalid penugasanId.")
		}
		var scopePtr, jabPtr *string
		if strings.TrimSpace(in.ScopeType) != "" {
			s := strings.TrimSpace(in.ScopeType)
			scopePtr = &s
		}
		if strings.TrimSpace(in.Jabatan) != "" {
			j := strings.TrimSpace(in.Jabatan)
			jabPtr = &j
		}
		var tglMulai *string
		if strings.TrimSpace(in.TanggalMulai) != "" {
			d, err := parseMCPDate(in.TanggalMulai)
			if err != nil {
				return nil, MCPKlerusPenugasanItem{}, domain.ValidationError("tanggalMulai", "INVALID_DATE", "Invalid tanggalMulai.")
			}
			tglMulai = &d
		}
		res, err := f.service.UpdatePenugasan(ctx, p, klerusID, penugasanID, domain.UpdateKlerusPenugasanRequest{
			ScopeType:         scopePtr,
			KeuskupanID:       keuskupanID,
			KevikepanID:       kevikepanID,
			ParokiID:          parokiID,
			Jabatan:           jabPtr,
			KeteranganJabatan: in.KeteranganJabatan,
			NomorSK:           in.NomorSK,
			TanggalMulai:      tglMulai,
			TanggalSelesai:    tglSelesai,
			Active:            in.Active,
			Catatan:           in.Catatan,
		})
		if err != nil {
			return nil, MCPKlerusPenugasanItem{}, err
		}
		return nil, toMCPKlerusPenugasanItem(res), nil
	}

	if strings.TrimSpace(in.TanggalMulai) == "" {
		return nil, MCPKlerusPenugasanItem{}, domain.ValidationError("tanggalMulai", "REQUIRED", "tanggalMulai is required when creating an assignment.")
	}
	tglMulai, err := parseMCPDate(in.TanggalMulai)
	if err != nil {
		return nil, MCPKlerusPenugasanItem{}, domain.ValidationError("tanggalMulai", "INVALID_DATE", "Invalid tanggalMulai.")
	}
	res, err := f.service.CreatePenugasan(ctx, p, klerusID, domain.CreateKlerusPenugasanRequest{
		ScopeType:         in.ScopeType,
		KeuskupanID:       keuskupanID,
		KevikepanID:       kevikepanID,
		ParokiID:          parokiID,
		Jabatan:           in.Jabatan,
		KeteranganJabatan: in.KeteranganJabatan,
		NomorSK:           in.NomorSK,
		TanggalMulai:      tglMulai,
		TanggalSelesai:    tglSelesai,
		Active:            in.Active,
		Catatan:           in.Catatan,
	})
	if err != nil {
		return nil, MCPKlerusPenugasanItem{}, err
	}
	return nil, toMCPKlerusPenugasanItem(res), nil
}

func toMCPKlerusItem(k domain.KlerusResponse) MCPKlerusItem {
	item := MCPKlerusItem{
		ID:              k.ID.String(),
		Kode:            k.Kode,
		Nama:            k.Nama,
		NamaTampilan:    k.NamaTampilan,
		Tahbisan:        k.Tahbisan,
		Jenis:           k.Jenis,
		Kongregasi:      k.Kongregasi,
		KeuskupanID:     uuidPtrStr(k.KeuskupanID),
		UserID:          uuidPtrStr(k.UserID),
		TempatLahir:     k.TempatLahir,
		TanggalLahir:    k.TanggalLahir,
		TanggalTahbisan: k.TanggalTahbisan,
		Telepon:         k.Telepon,
		Email:           k.Email,
		FotoURL:         k.FotoURL,
		Status:          k.Status,
		Catatan:         k.Catatan,
		CreatedAt:       k.CreatedAt,
		UpdatedAt:       k.UpdatedAt,
	}
	if len(k.Penugasan) > 0 {
		item.Penugasan = make([]MCPKlerusPenugasanItem, 0, len(k.Penugasan))
		for _, p := range k.Penugasan {
			item.Penugasan = append(item.Penugasan, toMCPKlerusPenugasanItem(p))
		}
	}
	return item
}

func toMCPKlerusPenugasanItem(p domain.KlerusPenugasanResponse) MCPKlerusPenugasanItem {
	return MCPKlerusPenugasanItem{
		ID:                p.ID.String(),
		KlerusID:          p.KlerusID.String(),
		ScopeType:         p.ScopeType,
		KeuskupanID:       uuidPtrStr(p.KeuskupanID),
		KevikepanID:       uuidPtrStr(p.KevikepanID),
		ParokiID:          uuidPtrStr(p.ParokiID),
		Jabatan:           p.Jabatan,
		KeteranganJabatan: p.KeteranganJabatan,
		NomorSK:           p.NomorSK,
		TanggalMulai:      p.TanggalMulai,
		TanggalSelesai:    p.TanggalSelesai,
		Active:            p.Active,
		Catatan:           p.Catatan,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
}

func uuidPtrStr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func parseOptUUID(raw, field string) (*uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	id, err := uuid.Parse(trimmed)
	if err != nil {
		return nil, domain.ValidationError(field, "INVALID_UUID", "Invalid UUID.")
	}
	return &id, nil
}

func parseOptUUIDPtr(raw *string, field string) (*uuid.UUID, error) {
	if raw == nil {
		return nil, nil
	}
	return parseOptUUID(*raw, field)
}

func parseOptDatePtr(raw *string, field string) (*string, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	d, err := parseMCPDate(*raw)
	if err != nil {
		return nil, domain.ValidationError(field, "INVALID_DATE", "Invalid date format; expected YYYY-MM-DD.")
	}
	return &d, nil
}

func parseMCPDate(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if t, err := time.Parse("2006-01-02", trimmed); err == nil {
		return t.Format("2006-01-02"), nil
	}
	t, err := time.Parse(time.RFC3339, trimmed)
	if err != nil {
		return "", err
	}
	return t.UTC().Format("2006-01-02"), nil
}
