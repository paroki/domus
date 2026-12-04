package service

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/daftarlagu/domain"
	"github.com/paroki/domus/internal/daftarlagu/repo"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
)

const (
	roleParokiAdmin  = "tenant:paroki-admin"
	roleLiturgiAdmin = "liturgi:admin"
	roleOrgAdmin     = "org:admin"
)

// OrgInfo carries minimal organization metadata needed by daftar lagu responses.
type OrgInfo struct {
	ID   uuid.UUID
	Name string
}

// CantusInfo carries song metadata resolved from cantus_id.
type CantusInfo struct {
	ID        uuid.UUID
	Sumber    *string
	Nomor     *string
	Judul     string
	NadaDasar *string
}

// OrgReader reads organization membership and metadata.
type OrgReader interface {
	GetOrganization(ctx context.Context, parokiID, orgID uuid.UUID) (*OrgInfo, error)
	IsAdmin(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
	ListUserOrgs(ctx context.Context, parokiID, userID uuid.UUID) ([]OrgInfo, error)
}

// CantusReader resolves cantus_id references to song metadata.
type CantusReader interface {
	GetCantus(ctx context.Context, id uuid.UUID) (*CantusInfo, error)
}

// MusicLeaderChecker reports whether p leads kor or organis in the active parish.
type MusicLeaderChecker func(ctx context.Context, p authx.Principal) (bool, error)

// Summary holds minimal daftar lagu info for cross-feature validation and display.
type Summary struct {
	ID       uuid.UUID
	ParokiID uuid.UUID
	OrgID    *uuid.UUID
	Title    string
}

// Service implements Daftar Lagu business logic and authorization.
type Service struct {
	repo     *repo.Repository
	enforcer *authz.Enforcer
	orgs     OrgReader
	cantus   CantusReader

	mu          sync.RWMutex
	musicLeader MusicLeaderChecker
}

// New constructs a daftarlagu Service.
func New(r *repo.Repository, enforcer *authz.Enforcer, orgs OrgReader, cantus CantusReader) *Service {
	return &Service{
		repo:     r,
		enforcer: enforcer,
		orgs:     orgs,
		cantus:   cantus,
	}
}

// SetMusicLeaderChecker registers a callback checked when authorizing parish-wide daftar lagu management.
func (s *Service) SetMusicLeaderChecker(fn MusicLeaderChecker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.musicLeader = fn
}

func (s *Service) checkMusicLeader(ctx context.Context, p authx.Principal) (bool, error) {
	s.mu.RLock()
	fn := s.musicLeader
	s.mu.RUnlock()
	if fn == nil {
		return false, nil
	}
	return fn(ctx, p)
}

func (s *Service) canManageParishDaftarLagu(ctx context.Context, p authx.Principal) (bool, error) {
	if s.enforcer != nil {
		sub := authz.UserSubject(p.UserID)
		dom := authz.ParokiDomain(p.ParokiID)
		if ok, err := s.enforcer.HasRoleInDomain(sub, roleParokiAdmin, dom); err != nil || ok {
			return ok, err
		}
		if ok, err := s.enforcer.HasRoleInDomain(sub, roleLiturgiAdmin, dom); err != nil || ok {
			return ok, err
		}
	}
	return s.checkMusicLeader(ctx, p)
}

func (s *Service) canManageOrgDaftarLagu(ctx context.Context, p authx.Principal, orgID uuid.UUID) (bool, error) {
	if s.enforcer != nil {
		hasRole, err := s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleOrgAdmin, authz.OrgDomain(orgID))
		if err != nil || !hasRole {
			return false, err
		}
	}
	if s.orgs == nil {
		return false, nil
	}
	return s.orgs.IsAdmin(ctx, orgID, p.UserID)
}

func (s *Service) canManageDaftarLagu(ctx context.Context, p authx.Principal, orgID *uuid.UUID) (bool, error) {
	if orgID != nil && *orgID != uuid.Nil {
		return s.canManageOrgDaftarLagu(ctx, p, *orgID)
	}
	return s.canManageParishDaftarLagu(ctx, p)
}

// Search searches non-deleted Daftar Lagu in the active parish with cursor pagination.
func (s *Service) Search(
	ctx context.Context,
	p authx.Principal,
	req domain.SearchDaftarLaguRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.DaftarLaguResponse, bool, error) {
	var filter domain.DaftarLaguSearchFilter
	if req.Filter != nil {
		filter = *req.Filter
	}

	var myOrgIDs []uuid.UUID
	if filter.MyOrgsOnly != nil && *filter.MyOrgsOnly && s.orgs != nil {
		orgs, err := s.orgs.ListUserOrgs(ctx, p.ParokiID, p.UserID)
		if err != nil {
			return nil, false, err
		}
		myOrgIDs = make([]uuid.UUID, 0, len(orgs))
		for _, o := range orgs {
			myOrgIDs = append(myOrgIDs, o.ID)
		}
	}

	rows, err := s.repo.Search(ctx, p.ParokiID, strings.TrimSpace(req.Q), filter, myOrgIDs, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return nil, false, err
	}

	hasMore := false
	if len(rows) > limit {
		hasMore = true
		rows = rows[:limit]
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	counts, err := s.repo.CountItemsByDaftarLaguIDs(ctx, p.ParokiID, ids)
	if err != nil {
		return nil, false, err
	}

	canManageParish, err := s.canManageParishDaftarLagu(ctx, p)
	if err != nil {
		return nil, false, err
	}
	orgAdminCache := make(map[uuid.UUID]bool)
	orgNameCache := make(map[uuid.UUID]*string)

	out := make([]domain.DaftarLaguResponse, 0, len(rows))
	for _, row := range rows {
		canManage := canManageParish
		var orgName *string
		if row.OrgID != nil && *row.OrgID != uuid.Nil {
			oid := *row.OrgID
			if cached, ok := orgAdminCache[oid]; ok {
				canManage = cached
			} else {
				adm, aErr := s.canManageOrgDaftarLagu(ctx, p, oid)
				if aErr != nil {
					return nil, false, aErr
				}
				orgAdminCache[oid] = adm
				canManage = adm
			}
			if cachedName, ok := orgNameCache[oid]; ok {
				orgName = cachedName
			} else if s.orgs != nil {
				if info, oErr := s.orgs.GetOrganization(ctx, p.ParokiID, oid); oErr == nil && info != nil {
					name := info.Name
					orgName = &name
				}
				orgNameCache[oid] = orgName
			}
		}

		out = append(out, domain.DaftarLaguResponse{
			ID:          row.ID,
			ParokiID:    row.ParokiID,
			OrgID:       row.OrgID,
			OrgName:     orgName,
			Title:       row.Title,
			Description: row.Description,
			ItemCount:   counts[row.ID],
			CanManage:   canManage,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}
	return out, hasMore, nil
}

// Get returns a Daftar Lagu with its ordered song items.
func (s *Service) Get(ctx context.Context, p authx.Principal, daftarLaguID uuid.UUID) (domain.DaftarLaguDetailResponse, error) {
	row, err := s.repo.FindByID(ctx, p.ParokiID, daftarLaguID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.DaftarLaguDetailResponse{}, domain.ErrDaftarLaguNotFound
		}
		return domain.DaftarLaguDetailResponse{}, err
	}
	items, err := s.repo.ListItems(ctx, p.ParokiID, row.ID)
	if err != nil {
		return domain.DaftarLaguDetailResponse{}, err
	}
	canManage, err := s.canManageDaftarLagu(ctx, p, row.OrgID)
	if err != nil {
		return domain.DaftarLaguDetailResponse{}, err
	}
	var orgName *string
	if row.OrgID != nil && *row.OrgID != uuid.Nil && s.orgs != nil {
		if info, oErr := s.orgs.GetOrganization(ctx, p.ParokiID, *row.OrgID); oErr == nil && info != nil {
			name := info.Name
			orgName = &name
		}
	}

	itemDTOs := make([]domain.DaftarLaguItemResponse, 0, len(items))
	for _, it := range items {
		itemDTOs = append(itemDTOs, toItemResponse(it))
	}

	return domain.DaftarLaguDetailResponse{
		ID:          row.ID,
		ParokiID:    row.ParokiID,
		OrgID:       row.OrgID,
		OrgName:     orgName,
		Title:       row.Title,
		Description: row.Description,
		ItemCount:   len(itemDTOs),
		CanManage:   canManage,
		Items:       itemDTOs,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

// Create creates a parish-wide or organization-owned Daftar Lagu.
func (s *Service) Create(ctx context.Context, p authx.Principal, req domain.CreateDaftarLaguRequest) (domain.DaftarLaguResponse, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return domain.DaftarLaguResponse{}, domain.ValidationError("title", "REQUIRED", "Title is required.")
	}

	var orgID *uuid.UUID
	var orgName *string
	if req.OrgID != nil && *req.OrgID != uuid.Nil {
		if s.orgs == nil {
			return domain.DaftarLaguResponse{}, domain.ValidationError("orgId", "NOT_FOUND", "Organization not found in active parish.")
		}
		info, err := s.orgs.GetOrganization(ctx, p.ParokiID, *req.OrgID)
		if err != nil || info == nil {
			return domain.DaftarLaguResponse{}, domain.ValidationError("orgId", "NOT_FOUND", "Organization not found in active parish.")
		}
		id := info.ID
		orgID = &id
		name := info.Name
		orgName = &name
	}

	allowed, err := s.canManageDaftarLagu(ctx, p, orgID)
	if err != nil {
		return domain.DaftarLaguResponse{}, err
	}
	if !allowed {
		return domain.DaftarLaguResponse{}, domain.ErrForbidden
	}

	created, err := s.repo.Create(ctx, repo.CreateDaftarLaguInput{
		ParokiID:    p.ParokiID,
		OrgID:       orgID,
		Title:       title,
		Description: trimOptionalPtr(req.Description),
	})
	if err != nil {
		return domain.DaftarLaguResponse{}, err
	}

	return domain.DaftarLaguResponse{
		ID:          created.ID,
		ParokiID:    created.ParokiID,
		OrgID:       created.OrgID,
		OrgName:     orgName,
		Title:       created.Title,
		Description: created.Description,
		ItemCount:   0,
		CanManage:   true,
		CreatedAt:   created.CreatedAt,
		UpdatedAt:   created.UpdatedAt,
	}, nil
}

// Update updates a Daftar Lagu's title or description.
func (s *Service) Update(ctx context.Context, p authx.Principal, daftarLaguID uuid.UUID, req domain.UpdateDaftarLaguRequest) (domain.DaftarLaguResponse, error) {
	existing, err := s.repo.FindByID(ctx, p.ParokiID, daftarLaguID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.DaftarLaguResponse{}, domain.ErrDaftarLaguNotFound
		}
		return domain.DaftarLaguResponse{}, err
	}
	allowed, err := s.canManageDaftarLagu(ctx, p, existing.OrgID)
	if err != nil {
		return domain.DaftarLaguResponse{}, err
	}
	if !allowed {
		return domain.DaftarLaguResponse{}, domain.ErrForbidden
	}

	var upd repo.UpdateDaftarLaguInput
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			return domain.DaftarLaguResponse{}, domain.ValidationError("title", "REQUIRED", "Title cannot be empty.")
		}
		upd.Title = &t
	}
	if req.ClearDescription != nil && *req.ClearDescription {
		upd.ClearDescription = true
	} else if req.Description != nil {
		if strings.TrimSpace(*req.Description) == "" {
			upd.ClearDescription = true
		} else {
			d := strings.TrimSpace(*req.Description)
			upd.Description = &d
		}
	}

	updated, err := s.repo.Update(ctx, existing.ID, upd)
	if err != nil {
		return domain.DaftarLaguResponse{}, err
	}
	counts, err := s.repo.CountItemsByDaftarLaguIDs(ctx, p.ParokiID, []uuid.UUID{updated.ID})
	if err != nil {
		return domain.DaftarLaguResponse{}, err
	}
	var orgName *string
	if updated.OrgID != nil && *updated.OrgID != uuid.Nil && s.orgs != nil {
		if info, oErr := s.orgs.GetOrganization(ctx, p.ParokiID, *updated.OrgID); oErr == nil && info != nil {
			name := info.Name
			orgName = &name
		}
	}

	return domain.DaftarLaguResponse{
		ID:          updated.ID,
		ParokiID:    updated.ParokiID,
		OrgID:       updated.OrgID,
		OrgName:     orgName,
		Title:       updated.Title,
		Description: updated.Description,
		ItemCount:   counts[updated.ID],
		CanManage:   true,
		CreatedAt:   updated.CreatedAt,
		UpdatedAt:   updated.UpdatedAt,
	}, nil
}

// Delete soft-deletes a Daftar Lagu.
func (s *Service) Delete(ctx context.Context, p authx.Principal, daftarLaguID uuid.UUID) error {
	existing, err := s.repo.FindByID(ctx, p.ParokiID, daftarLaguID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrDaftarLaguNotFound
		}
		return err
	}
	allowed, err := s.canManageDaftarLagu(ctx, p, existing.OrgID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrForbidden
	}
	affected, err := s.repo.SoftDelete(ctx, p.ParokiID, existing.ID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrDaftarLaguNotFound
	}
	return nil
}

func validateSongPart(bagian string) (string, error) {
	b := strings.TrimSpace(bagian)
	n := len([]rune(b))
	if n == 0 || n > 64 {
		return "", domain.ValidationError("bagian", "INVALID_SONG_PART", "Song part must be between 1 and 64 characters.")
	}
	return b, nil
}

func (s *Service) resolveCantus(ctx context.Context, cantusID *uuid.UUID) (*CantusInfo, error) {
	if cantusID == nil || *cantusID == uuid.Nil {
		return nil, nil
	}
	if s.cantus == nil {
		return nil, domain.ValidationError("cantusId", "NOT_FOUND", "Cantus song not found.")
	}
	c, err := s.cantus.GetCantus(ctx, *cantusID)
	if err != nil || c == nil {
		return nil, domain.ValidationError("cantusId", "NOT_FOUND", "Cantus song not found.")
	}
	return c, nil
}

// CreateItem adds a song entry to a Daftar Lagu, auto-filling metadata from cantusId when provided.
func (s *Service) CreateItem(ctx context.Context, p authx.Principal, daftarLaguID uuid.UUID, req domain.CreateDaftarLaguItemRequest) (domain.DaftarLaguItemResponse, error) {
	existing, err := s.repo.FindByID(ctx, p.ParokiID, daftarLaguID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.DaftarLaguItemResponse{}, domain.ErrDaftarLaguNotFound
		}
		return domain.DaftarLaguItemResponse{}, err
	}
	allowed, err := s.canManageDaftarLagu(ctx, p, existing.OrgID)
	if err != nil {
		return domain.DaftarLaguItemResponse{}, err
	}
	if !allowed {
		return domain.DaftarLaguItemResponse{}, domain.ErrForbidden
	}

	bagian, err := validateSongPart(req.Bagian)
	if err != nil {
		return domain.DaftarLaguItemResponse{}, err
	}
	c, err := s.resolveCantus(ctx, req.CantusID)
	if err != nil {
		return domain.DaftarLaguItemResponse{}, err
	}

	judul := strings.TrimSpace(req.Judul)
	sumber := trimOptionalPtr(req.Sumber)
	nomor := trimOptionalPtr(req.Nomor)
	nadaDasar := trimOptionalPtr(req.NadaDasar)
	var cantusID *uuid.UUID
	if c != nil {
		id := c.ID
		cantusID = &id
		if judul == "" {
			judul = strings.TrimSpace(c.Judul)
		}
		if sumber == nil {
			sumber = trimOptionalPtr(c.Sumber)
		}
		if nomor == nil {
			nomor = trimOptionalPtr(c.Nomor)
		}
		if nadaDasar == nil {
			nadaDasar = trimOptionalPtr(c.NadaDasar)
		}
	}
	if judul == "" {
		return domain.DaftarLaguItemResponse{}, domain.ValidationError("judul", "REQUIRED", "Song title is required when cantusId is not provided.")
	}

	urutan := domain.DefaultSongPartUrutan(bagian)
	if req.Urutan != nil {
		urutan = *req.Urutan
	}

	created, err := s.repo.CreateItem(ctx, repo.CreateItemInput{
		ParokiID:     p.ParokiID,
		DaftarLaguID: existing.ID,
		Urutan:       urutan,
		Bagian:       bagian,
		CantusID:     cantusID,
		Sumber:       sumber,
		Nomor:        nomor,
		Judul:        judul,
		NadaDasar:    nadaDasar,
		Note:         trimOptionalPtr(req.Note),
	})
	if err != nil {
		return domain.DaftarLaguItemResponse{}, err
	}
	return toItemResponse(created), nil
}

// UpdateItem updates an existing song entry in a Daftar Lagu.
func (s *Service) UpdateItem(ctx context.Context, p authx.Principal, daftarLaguID, itemID uuid.UUID, req domain.UpdateDaftarLaguItemRequest) (domain.DaftarLaguItemResponse, error) {
	existing, err := s.repo.FindByID(ctx, p.ParokiID, daftarLaguID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.DaftarLaguItemResponse{}, domain.ErrDaftarLaguNotFound
		}
		return domain.DaftarLaguItemResponse{}, err
	}
	allowed, err := s.canManageDaftarLagu(ctx, p, existing.OrgID)
	if err != nil {
		return domain.DaftarLaguItemResponse{}, err
	}
	if !allowed {
		return domain.DaftarLaguItemResponse{}, domain.ErrForbidden
	}

	item, err := s.repo.FindItemByID(ctx, p.ParokiID, existing.ID, itemID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.DaftarLaguItemResponse{}, domain.ErrDaftarLaguItemNotFound
		}
		return domain.DaftarLaguItemResponse{}, err
	}

	var upd repo.UpdateItemInput
	if req.Urutan != nil {
		upd.Urutan = req.Urutan
	}
	if req.Bagian != nil {
		bagian, bErr := validateSongPart(*req.Bagian)
		if bErr != nil {
			return domain.DaftarLaguItemResponse{}, bErr
		}
		upd.Bagian = &bagian
	}

	if req.ClearCantusID != nil && *req.ClearCantusID {
		upd.ClearCantusID = true
	} else if req.CantusID != nil && *req.CantusID != uuid.Nil {
		c, cErr := s.resolveCantus(ctx, req.CantusID)
		if cErr != nil {
			return domain.DaftarLaguItemResponse{}, cErr
		}
		id := c.ID
		upd.CantusID = &id
		if req.Judul == nil || strings.TrimSpace(*req.Judul) == "" {
			j := strings.TrimSpace(c.Judul)
			upd.Judul = &j
		}
		if req.Sumber == nil && c.Sumber != nil {
			upd.Sumber = trimOptionalPtr(c.Sumber)
		}
		if req.Nomor == nil && c.Nomor != nil {
			upd.Nomor = trimOptionalPtr(c.Nomor)
		}
		if req.NadaDasar == nil && c.NadaDasar != nil {
			upd.NadaDasar = trimOptionalPtr(c.NadaDasar)
		}
	}

	if req.Judul != nil && strings.TrimSpace(*req.Judul) != "" {
		j := strings.TrimSpace(*req.Judul)
		upd.Judul = &j
	} else if req.Judul != nil && upd.Judul == nil {
		return domain.DaftarLaguItemResponse{}, domain.ValidationError("judul", "REQUIRED", "Song title cannot be empty.")
	}

	if req.Sumber != nil {
		if strings.TrimSpace(*req.Sumber) == "" {
			upd.ClearSumber = true
		} else {
			v := strings.TrimSpace(*req.Sumber)
			upd.Sumber = &v
		}
	}
	if req.Nomor != nil {
		if strings.TrimSpace(*req.Nomor) == "" {
			upd.ClearNomor = true
		} else {
			v := strings.TrimSpace(*req.Nomor)
			upd.Nomor = &v
		}
	}
	if req.NadaDasar != nil {
		if strings.TrimSpace(*req.NadaDasar) == "" {
			upd.ClearNada = true
		} else {
			v := strings.TrimSpace(*req.NadaDasar)
			upd.NadaDasar = &v
		}
	}
	if req.Note != nil {
		if strings.TrimSpace(*req.Note) == "" {
			upd.ClearNote = true
		} else {
			v := strings.TrimSpace(*req.Note)
			upd.Note = &v
		}
	}

	updated, err := s.repo.UpdateItem(ctx, item.ID, upd)
	if err != nil {
		return domain.DaftarLaguItemResponse{}, err
	}
	return toItemResponse(updated), nil
}

// DeleteItem removes a song entry from a Daftar Lagu.
func (s *Service) DeleteItem(ctx context.Context, p authx.Principal, daftarLaguID, itemID uuid.UUID) error {
	existing, err := s.repo.FindByID(ctx, p.ParokiID, daftarLaguID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrDaftarLaguNotFound
		}
		return err
	}
	allowed, err := s.canManageDaftarLagu(ctx, p, existing.OrgID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrForbidden
	}

	item, err := s.repo.FindItemByID(ctx, p.ParokiID, existing.ID, itemID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrDaftarLaguItemNotFound
		}
		return err
	}
	return s.repo.DeleteItem(ctx, item.ID)
}

// IsCantusInUse reports whether cantusID is referenced by any item of a non-deleted DaftarLagu.
func (s *Service) IsCantusInUse(ctx context.Context, cantusID uuid.UUID) (bool, error) {
	return s.repo.IsCantusInUse(ctx, cantusID)
}

// IsOrgInUse reports whether orgID owns any non-deleted DaftarLagu.
func (s *Service) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return s.repo.IsOrgInUse(ctx, orgID)
}

// GetSummary returns minimal metadata for a non-deleted DaftarLagu in parokiID.
func (s *Service) GetSummary(ctx context.Context, parokiID, daftarLaguID uuid.UUID) (*Summary, error) {
	row, err := s.repo.FindByID(ctx, parokiID, daftarLaguID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, domain.ErrDaftarLaguNotFound
		}
		return nil, err
	}
	return &Summary{
		ID:       row.ID,
		ParokiID: row.ParokiID,
		OrgID:    row.OrgID,
		Title:    row.Title,
	}, nil
}

func toItemResponse(row *ent.DaftarLaguItem) domain.DaftarLaguItemResponse {
	return domain.DaftarLaguItemResponse{
		ID:           row.ID,
		ParokiID:     row.ParokiID,
		DaftarLaguID: row.DaftarLaguID,
		Urutan:       row.Urutan,
		Bagian:       row.Bagian,
		CantusID:     row.CantusID,
		Sumber:       row.Sumber,
		Nomor:        row.Nomor,
		Judul:        row.Judul,
		NadaDasar:    row.NadaDasar,
		Note:         row.Note,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func trimOptionalPtr(v *string) *string {
	if v == nil {
		return nil
	}
	s := strings.TrimSpace(*v)
	if s == "" {
		return nil
	}
	return &s
}
