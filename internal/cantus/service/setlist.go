package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/cantus"
	"github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/cantus/repo"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
)

const (
	roleParokiAdmin  = "tenant:paroki-admin"
	roleLiturgiAdmin = "liturgi:admin"
	roleOrgAdmin     = "org:admin"
)

// OrgInfo carries minimal organization metadata needed by setlist responses.
type OrgInfo struct {
	ID   uuid.UUID
	Name string
}

// OrgReader reads organization membership and metadata.
type OrgReader interface {
	GetOrganization(ctx context.Context, parokiID, orgID uuid.UUID) (*OrgInfo, error)
	IsAdmin(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
	ListUserOrgs(ctx context.Context, parokiID, userID uuid.UUID) ([]OrgInfo, error)
}

// MusicLeaderChecker reports whether p leads kor or organis in the active parish.
type MusicLeaderChecker func(ctx context.Context, p authx.Principal) (bool, error)

// SetlistInUseChecker reports whether a setlist is referenced by an active scheduled event.
type SetlistInUseChecker func(ctx context.Context, parokiID, setlistID uuid.UUID) (bool, error)

// SetlistSummary holds minimal setlist info for cross-feature validation and display.
type SetlistSummary struct {
	ID       uuid.UUID
	ParokiID uuid.UUID
	OrgID    *uuid.UUID
	Title    string
}

// SetMusicLeaderChecker registers a callback checked when authorizing parish-wide setlist management.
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

// SetSetlistInUseChecker registers a callback checked before soft-deleting a setlist.
func (s *Service) SetSetlistInUseChecker(fn SetlistInUseChecker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setlistInUse = fn
}

func (s *Service) checkSetlistInUse(ctx context.Context, parokiID, setlistID uuid.UUID) (bool, error) {
	s.mu.RLock()
	fn := s.setlistInUse
	s.mu.RUnlock()
	if fn == nil {
		return false, nil
	}
	return fn(ctx, parokiID, setlistID)
}

func (s *Service) canManageParishSetlist(ctx context.Context, p authx.Principal) (bool, error) {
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

func (s *Service) canManageOrgSetlist(ctx context.Context, p authx.Principal, orgID uuid.UUID) (bool, error) {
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

func (s *Service) canManageSetlist(ctx context.Context, p authx.Principal, orgID *uuid.UUID) (bool, error) {
	if orgID != nil && *orgID != uuid.Nil {
		return s.canManageOrgSetlist(ctx, p, *orgID)
	}
	return s.canManageParishSetlist(ctx, p)
}

func (s *Service) validateOrgOwnership(ctx context.Context, parokiID, orgID uuid.UUID) (*OrgInfo, error) {
	if s.orgs == nil {
		return nil, domain.ValidationError("orgId", "NOT_FOUND", "Organization not found in active parish.")
	}
	info, err := s.orgs.GetOrganization(ctx, parokiID, orgID)
	if err != nil || info == nil {
		return nil, domain.ValidationError("orgId", "NOT_FOUND", "Organization not found in active parish.")
	}
	return info, nil
}

// SearchSetlists searches non-deleted setlists in the active parish with cursor pagination.
func (s *Service) SearchSetlists(
	ctx context.Context,
	p authx.Principal,
	req domain.SearchCantusSetlistRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.CantusSetlistResponse, bool, error) {
	var filter domain.CantusSetlistSearchFilter
	if req.Filter != nil {
		filter = *req.Filter
	}
	if filter.ParokiWideOnly != nil && *filter.ParokiWideOnly && filter.OrgID != nil && *filter.OrgID != uuid.Nil {
		return nil, false, domain.ValidationError("filter", "CONFLICTING_FILTER", "parokiWideOnly and orgId cannot both be set.")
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

	rows, err := s.repo.SearchSetlists(ctx, p.ParokiID, strings.TrimSpace(req.Q), filter, myOrgIDs, cursorCreatedAt, cursorID, limit+1)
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
	counts, err := s.repo.CountSetlistItemsBySetlistIDs(ctx, p.ParokiID, ids)
	if err != nil {
		return nil, false, err
	}

	canManageParish, err := s.canManageParishSetlist(ctx, p)
	if err != nil {
		return nil, false, err
	}
	orgAdminCache := make(map[uuid.UUID]bool)
	orgNameCache := make(map[uuid.UUID]*string)

	out := make([]domain.CantusSetlistResponse, 0, len(rows))
	for _, row := range rows {
		canManage := canManageParish
		var orgName *string
		if row.OrgID != nil && *row.OrgID != uuid.Nil {
			oid := *row.OrgID
			if cached, ok := orgAdminCache[oid]; ok {
				canManage = cached
			} else {
				adm, aErr := s.canManageOrgSetlist(ctx, p, oid)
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

		out = append(out, domain.CantusSetlistResponse{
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

// GetSetlist returns a setlist with ordered items and batch-hydrated catalog lirik/media/meta.
func (s *Service) GetSetlist(ctx context.Context, p authx.Principal, setlistID uuid.UUID) (domain.CantusSetlistDetailResponse, error) {
	row, err := s.repo.FindSetlistByID(ctx, p.ParokiID, setlistID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.CantusSetlistDetailResponse{}, domain.ErrSetlistNotFound
		}
		return domain.CantusSetlistDetailResponse{}, err
	}
	items, err := s.repo.ListSetlistItems(ctx, p.ParokiID, row.ID)
	if err != nil {
		return domain.CantusSetlistDetailResponse{}, err
	}
	canManage, err := s.canManageSetlist(ctx, p, row.OrgID)
	if err != nil {
		return domain.CantusSetlistDetailResponse{}, err
	}
	orgName := s.lookupOrgName(ctx, p.ParokiID, row.OrgID)

	cantusIDSet := make(map[uuid.UUID]struct{})
	cantusIDs := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		if it.CantusID != nil && *it.CantusID != uuid.Nil {
			if _, seen := cantusIDSet[*it.CantusID]; !seen {
				cantusIDSet[*it.CantusID] = struct{}{}
				cantusIDs = append(cantusIDs, *it.CantusID)
			}
		}
	}

	cantusMap := make(map[uuid.UUID]*ent.Cantus, len(cantusIDs))
	if len(cantusIDs) > 0 {
		songs, cErr := s.repo.FindCantusByIDs(ctx, cantusIDs)
		if cErr != nil {
			return domain.CantusSetlistDetailResponse{}, cErr
		}
		for _, song := range songs {
			cantusMap[song.ID] = song
		}
	}

	isCantusAdmin := s.CanManage(ctx, p.UserID)
	s3Client := s.getS3Client()

	itemDTOs := make([]domain.CantusSetlistItemResponse, 0, len(items))
	for _, it := range items {
		dto := toSetlistItemResponse(it)
		if it.CantusID != nil {
			if song, ok := cantusMap[*it.CantusID]; ok && (song.Status == cantus.StatusPublished || isCantusAdmin) {
				dto.Lirik = song.Lirik
				dto.Media = resolveMediaURLs(song.Media, s3Client)
				dto.Meta = song.Meta
			}
		}
		itemDTOs = append(itemDTOs, dto)
	}

	return domain.CantusSetlistDetailResponse{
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

// CreateSetlist creates a parish-wide or organization-owned setlist.
func (s *Service) CreateSetlist(ctx context.Context, p authx.Principal, req domain.CreateCantusSetlistRequest) (domain.CantusSetlistResponse, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return domain.CantusSetlistResponse{}, domain.ValidationError("title", "REQUIRED", "Title is required.")
	}

	var orgID *uuid.UUID
	var orgName *string
	if req.OrgID != nil && *req.OrgID != uuid.Nil {
		info, err := s.validateOrgOwnership(ctx, p.ParokiID, *req.OrgID)
		if err != nil {
			return domain.CantusSetlistResponse{}, err
		}
		id := info.ID
		orgID = &id
		name := info.Name
		orgName = &name
	}

	allowed, err := s.canManageSetlist(ctx, p, orgID)
	if err != nil {
		return domain.CantusSetlistResponse{}, err
	}
	if !allowed {
		return domain.CantusSetlistResponse{}, domain.ErrSetlistForbidden
	}

	created, err := s.repo.CreateSetlist(ctx, repo.CreateSetlistInput{
		ParokiID:    p.ParokiID,
		OrgID:       orgID,
		Title:       title,
		Description: trimOptionalPtr(req.Description),
	})
	if err != nil {
		return domain.CantusSetlistResponse{}, err
	}

	return domain.CantusSetlistResponse{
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

// UpdateSetlist updates a setlist's title or description.
func (s *Service) UpdateSetlist(ctx context.Context, p authx.Principal, setlistID uuid.UUID, req domain.UpdateCantusSetlistRequest) (domain.CantusSetlistResponse, error) {
	existing, err := s.repo.FindSetlistByID(ctx, p.ParokiID, setlistID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.CantusSetlistResponse{}, domain.ErrSetlistNotFound
		}
		return domain.CantusSetlistResponse{}, err
	}
	allowed, err := s.canManageSetlist(ctx, p, existing.OrgID)
	if err != nil {
		return domain.CantusSetlistResponse{}, err
	}
	if !allowed {
		return domain.CantusSetlistResponse{}, domain.ErrSetlistForbidden
	}

	var upd repo.UpdateSetlistInput
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			return domain.CantusSetlistResponse{}, domain.ValidationError("title", "REQUIRED", "Title cannot be empty.")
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

	updated, err := s.repo.UpdateSetlist(ctx, existing.ID, upd)
	if err != nil {
		return domain.CantusSetlistResponse{}, err
	}
	counts, err := s.repo.CountSetlistItemsBySetlistIDs(ctx, p.ParokiID, []uuid.UUID{updated.ID})
	if err != nil {
		return domain.CantusSetlistResponse{}, err
	}

	return domain.CantusSetlistResponse{
		ID:          updated.ID,
		ParokiID:    updated.ParokiID,
		OrgID:       updated.OrgID,
		OrgName:     s.lookupOrgName(ctx, p.ParokiID, updated.OrgID),
		Title:       updated.Title,
		Description: updated.Description,
		ItemCount:   counts[updated.ID],
		CanManage:   true,
		CreatedAt:   updated.CreatedAt,
		UpdatedAt:   updated.UpdatedAt,
	}, nil
}

// DeleteSetlist soft-deletes a setlist if not referenced by an active scheduled event.
func (s *Service) DeleteSetlist(ctx context.Context, p authx.Principal, setlistID uuid.UUID) error {
	existing, err := s.repo.FindSetlistByID(ctx, p.ParokiID, setlistID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrSetlistNotFound
		}
		return err
	}
	allowed, err := s.canManageSetlist(ctx, p, existing.OrgID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrSetlistForbidden
	}
	inUse, err := s.checkSetlistInUse(ctx, p.ParokiID, existing.ID)
	if err != nil {
		return err
	}
	if inUse {
		return domain.ErrSetlistInUse
	}
	affected, err := s.repo.SoftDeleteSetlist(ctx, p.ParokiID, existing.ID)
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrSetlistNotFound
	}
	return nil
}

// CloneSetlist clones a source setlist and its items into a destination parish or org scope.
func (s *Service) CloneSetlist(ctx context.Context, p authx.Principal, sourceID uuid.UUID, req domain.CloneCantusSetlistRequest) (domain.CantusSetlistDetailResponse, error) {
	source, err := s.repo.FindSetlistByID(ctx, p.ParokiID, sourceID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.CantusSetlistDetailResponse{}, domain.ErrSetlistNotFound
		}
		return domain.CantusSetlistDetailResponse{}, err
	}

	var destOrgID *uuid.UUID
	var orgName *string
	switch {
	case req.ClearOrgID != nil && *req.ClearOrgID:
		destOrgID = nil
	case req.OrgID != nil && *req.OrgID != uuid.Nil:
		info, oErr := s.validateOrgOwnership(ctx, p.ParokiID, *req.OrgID)
		if oErr != nil {
			return domain.CantusSetlistDetailResponse{}, oErr
		}
		id := info.ID
		destOrgID = &id
		name := info.Name
		orgName = &name
	default:
		destOrgID = source.OrgID
		orgName = s.lookupOrgName(ctx, p.ParokiID, destOrgID)
	}

	allowed, err := s.canManageSetlist(ctx, p, destOrgID)
	if err != nil {
		return domain.CantusSetlistDetailResponse{}, err
	}
	if !allowed {
		return domain.CantusSetlistDetailResponse{}, domain.ErrSetlistForbidden
	}

	title := source.Title + " (Salinan)"
	if req.Title != nil && strings.TrimSpace(*req.Title) != "" {
		title = strings.TrimSpace(*req.Title)
	}

	description := source.Description
	if req.Description != nil {
		description = trimOptionalPtr(req.Description)
	}

	sourceItems, err := s.repo.ListSetlistItems(ctx, p.ParokiID, source.ID)
	if err != nil {
		return domain.CantusSetlistDetailResponse{}, err
	}

	var createdSetlist *ent.CantusSetlist
	var createdItems []*ent.CantusSetlistItem
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		cs, txErr := txRepo.CreateSetlist(ctx, repo.CreateSetlistInput{
			ParokiID:    p.ParokiID,
			OrgID:       destOrgID,
			Title:       title,
			Description: description,
		})
		if txErr != nil {
			return txErr
		}
		createdSetlist = cs
		createdItems = make([]*ent.CantusSetlistItem, 0, len(sourceItems))
		for _, it := range sourceItems {
			ci, iErr := txRepo.CreateSetlistItem(ctx, repo.CreateSetlistItemInput{
				ParokiID:  p.ParokiID,
				SetlistID: cs.ID,
				Urutan:    it.Urutan,
				Bagian:    it.Bagian,
				CantusID:  it.CantusID,
				Sumber:    it.Sumber,
				Nomor:     it.Nomor,
				Judul:     it.Judul,
				NadaDasar: it.NadaDasar,
				Note:      it.Note,
			})
			if iErr != nil {
				return iErr
			}
			createdItems = append(createdItems, ci)
		}
		return nil
	})
	if err != nil {
		return domain.CantusSetlistDetailResponse{}, err
	}

	itemDTOs := make([]domain.CantusSetlistItemResponse, 0, len(createdItems))
	for _, it := range createdItems {
		itemDTOs = append(itemDTOs, toSetlistItemResponse(it))
	}

	return domain.CantusSetlistDetailResponse{
		ID:          createdSetlist.ID,
		ParokiID:    createdSetlist.ParokiID,
		OrgID:       createdSetlist.OrgID,
		OrgName:     orgName,
		Title:       createdSetlist.Title,
		Description: createdSetlist.Description,
		ItemCount:   len(itemDTOs),
		CanManage:   true,
		Items:       itemDTOs,
		CreatedAt:   createdSetlist.CreatedAt,
		UpdatedAt:   createdSetlist.UpdatedAt,
	}, nil
}

// CreateSetlistItem adds a song entry to a setlist, auto-filling metadata from cantusId when provided.
func (s *Service) CreateSetlistItem(ctx context.Context, p authx.Principal, setlistID uuid.UUID, req domain.CreateCantusSetlistItemRequest) (domain.CantusSetlistItemResponse, error) {
	existing, err := s.repo.FindSetlistByID(ctx, p.ParokiID, setlistID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.CantusSetlistItemResponse{}, domain.ErrSetlistNotFound
		}
		return domain.CantusSetlistItemResponse{}, err
	}
	allowed, err := s.canManageSetlist(ctx, p, existing.OrgID)
	if err != nil {
		return domain.CantusSetlistItemResponse{}, err
	}
	if !allowed {
		return domain.CantusSetlistItemResponse{}, domain.ErrSetlistForbidden
	}

	existingItems, err := s.repo.ListSetlistItems(ctx, p.ParokiID, existing.ID)
	if err != nil {
		return domain.CantusSetlistItemResponse{}, err
	}
	if len(existingItems) >= domain.MaxSetlistItems {
		return domain.CantusSetlistItemResponse{}, domain.ValidationError("items", "MAX_ITEMS_EXCEEDED", "Setlist cannot have more than 100 items.")
	}

	bagian, err := validateSongPart(req.Bagian)
	if err != nil {
		return domain.CantusSetlistItemResponse{}, err
	}
	c, err := s.resolveCatalogCantus(ctx, req.CantusID)
	if err != nil {
		return domain.CantusSetlistItemResponse{}, err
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
		return domain.CantusSetlistItemResponse{}, domain.ValidationError("judul", "REQUIRED", "Song title is required when cantusId is not provided.")
	}

	urutan := domain.DefaultSongPartUrutan(bagian)
	if req.Urutan != nil {
		urutan = *req.Urutan
	} else if urutan == 0 {
		maxUrutan := 0
		for _, it := range existingItems {
			if it.Urutan > maxUrutan {
				maxUrutan = it.Urutan
			}
		}
		urutan = maxUrutan + 1
	}

	created, err := s.repo.CreateSetlistItem(ctx, repo.CreateSetlistItemInput{
		ParokiID:  p.ParokiID,
		SetlistID: existing.ID,
		Urutan:    urutan,
		Bagian:    bagian,
		CantusID:  cantusID,
		Sumber:    sumber,
		Nomor:     nomor,
		Judul:     judul,
		NadaDasar: nadaDasar,
		Note:      trimOptionalPtr(req.Note),
	})
	if err != nil {
		return domain.CantusSetlistItemResponse{}, err
	}
	return toSetlistItemResponse(created), nil
}

// UpdateSetlistItem updates an existing song entry in a setlist.
func (s *Service) UpdateSetlistItem(ctx context.Context, p authx.Principal, setlistID, itemID uuid.UUID, req domain.UpdateCantusSetlistItemRequest) (domain.CantusSetlistItemResponse, error) {
	existing, err := s.repo.FindSetlistByID(ctx, p.ParokiID, setlistID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.CantusSetlistItemResponse{}, domain.ErrSetlistNotFound
		}
		return domain.CantusSetlistItemResponse{}, err
	}
	allowed, err := s.canManageSetlist(ctx, p, existing.OrgID)
	if err != nil {
		return domain.CantusSetlistItemResponse{}, err
	}
	if !allowed {
		return domain.CantusSetlistItemResponse{}, domain.ErrSetlistForbidden
	}

	item, err := s.repo.FindSetlistItemByID(ctx, p.ParokiID, existing.ID, itemID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.CantusSetlistItemResponse{}, domain.ErrSetlistItemNotFound
		}
		return domain.CantusSetlistItemResponse{}, err
	}

	var upd repo.UpdateSetlistItemInput
	if req.Urutan != nil {
		upd.Urutan = req.Urutan
	}
	if req.Bagian != nil {
		bagian, bErr := validateSongPart(*req.Bagian)
		if bErr != nil {
			return domain.CantusSetlistItemResponse{}, bErr
		}
		upd.Bagian = &bagian
	}

	if req.ClearCantusID != nil && *req.ClearCantusID {
		upd.ClearCantusID = true
	} else if req.CantusID != nil && *req.CantusID != uuid.Nil {
		c, cErr := s.resolveCatalogCantus(ctx, req.CantusID)
		if cErr != nil {
			return domain.CantusSetlistItemResponse{}, cErr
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
		return domain.CantusSetlistItemResponse{}, domain.ValidationError("judul", "REQUIRED", "Song title cannot be empty.")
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

	updated, err := s.repo.UpdateSetlistItem(ctx, item.ID, upd)
	if err != nil {
		return domain.CantusSetlistItemResponse{}, err
	}
	return toSetlistItemResponse(updated), nil
}

// DeleteSetlistItem removes a song entry from a setlist.
func (s *Service) DeleteSetlistItem(ctx context.Context, p authx.Principal, setlistID, itemID uuid.UUID) error {
	existing, err := s.repo.FindSetlistByID(ctx, p.ParokiID, setlistID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrSetlistNotFound
		}
		return err
	}
	allowed, err := s.canManageSetlist(ctx, p, existing.OrgID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrSetlistForbidden
	}

	item, err := s.repo.FindSetlistItemByID(ctx, p.ParokiID, existing.ID, itemID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrSetlistItemNotFound
		}
		return err
	}
	return s.repo.DeleteSetlistItem(ctx, item.ID)
}

// ReorderSetlistItems atomically reorders all items in a setlist to urutan 1..N.
func (s *Service) ReorderSetlistItems(ctx context.Context, p authx.Principal, setlistID uuid.UUID, req domain.ReorderCantusSetlistItemsRequest) ([]domain.CantusSetlistItemResponse, error) {
	if len(req.ItemIDs) > domain.MaxSetlistItems {
		return nil, domain.ValidationError("itemIds", "MAX_ITEMS_EXCEEDED", "Setlist cannot have more than 100 items.")
	}

	var reordered []*ent.CantusSetlistItem
	err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		locked, txErr := txRepo.LockSetlistByID(ctx, p.ParokiID, setlistID)
		if txErr != nil {
			if ent.IsNotFound(txErr) {
				return domain.ErrSetlistNotFound
			}
			return txErr
		}
		allowed, authErr := s.canManageSetlist(ctx, p, locked.OrgID)
		if authErr != nil {
			return authErr
		}
		if !allowed {
			return domain.ErrSetlistForbidden
		}

		items, listErr := txRepo.ListSetlistItems(ctx, p.ParokiID, locked.ID)
		if listErr != nil {
			return listErr
		}
		if len(items) != len(req.ItemIDs) {
			return domain.ValidationError("itemIds", "INVALID_PERMUTATION", "itemIds must be a complete permutation of all setlist items.")
		}
		if len(items) == 0 {
			reordered = items
			return nil
		}

		existingSet := make(map[uuid.UUID]struct{}, len(items))
		for _, it := range items {
			existingSet[it.ID] = struct{}{}
		}
		seen := make(map[uuid.UUID]struct{}, len(req.ItemIDs))
		for _, id := range req.ItemIDs {
			if _, ok := existingSet[id]; !ok {
				return domain.ValidationError("itemIds", "INVALID_PERMUTATION", "itemIds contains an unknown setlist item.")
			}
			if _, dup := seen[id]; dup {
				return domain.ValidationError("itemIds", "INVALID_PERMUTATION", "itemIds must not contain duplicates.")
			}
			seen[id] = struct{}{}
		}

		for idx, id := range req.ItemIDs {
			if uErr := txRepo.UpdateSetlistItemUrutan(ctx, p.ParokiID, locked.ID, id, idx+1); uErr != nil {
				return uErr
			}
		}

		reordered, listErr = txRepo.ListSetlistItems(ctx, p.ParokiID, locked.ID)
		return listErr
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.CantusSetlistItemResponse, 0, len(reordered))
	for _, it := range reordered {
		out = append(out, toSetlistItemResponse(it))
	}
	return out, nil
}

// IsOrgInUse reports whether orgID owns any non-deleted CantusSetlist.
func (s *Service) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return s.repo.IsOrgInUse(ctx, orgID)
}

// GetSetlistSummary returns minimal metadata for a non-deleted setlist in parokiID.
func (s *Service) GetSetlistSummary(ctx context.Context, parokiID, setlistID uuid.UUID) (*SetlistSummary, error) {
	row, err := s.repo.FindSetlistByID(ctx, parokiID, setlistID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, domain.ErrSetlistNotFound
		}
		return nil, err
	}
	return &SetlistSummary{
		ID:       row.ID,
		ParokiID: row.ParokiID,
		OrgID:    row.OrgID,
		Title:    row.Title,
	}, nil
}

func (s *Service) lookupOrgName(ctx context.Context, parokiID uuid.UUID, orgID *uuid.UUID) *string {
	if orgID == nil || *orgID == uuid.Nil || s.orgs == nil {
		return nil
	}
	if info, err := s.orgs.GetOrganization(ctx, parokiID, *orgID); err == nil && info != nil {
		name := info.Name
		return &name
	}
	return nil
}

func (s *Service) resolveCatalogCantus(ctx context.Context, cantusID *uuid.UUID) (*ent.Cantus, error) {
	if cantusID == nil || *cantusID == uuid.Nil {
		return nil, nil
	}
	c, err := s.repo.FindByID(ctx, *cantusID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, domain.ErrCantusNotFound
		}
		return nil, err
	}
	return c, nil
}

func validateSongPart(bagian string) (string, error) {
	b := strings.TrimSpace(bagian)
	n := len([]rune(b))
	if n == 0 || n > 64 {
		return "", domain.ValidationError("bagian", "INVALID_SONG_PART", "Song part must be between 1 and 64 characters.")
	}
	return b, nil
}

func toSetlistItemResponse(row *ent.CantusSetlistItem) domain.CantusSetlistItemResponse {
	return domain.CantusSetlistItemResponse{
		ID:        row.ID,
		ParokiID:  row.ParokiID,
		SetlistID: row.SetlistID,
		Urutan:    row.Urutan,
		Bagian:    row.Bagian,
		CantusID:  row.CantusID,
		Sumber:    row.Sumber,
		Nomor:     row.Nomor,
		Judul:     row.Judul,
		NadaDasar: row.NadaDasar,
		Note:      row.Note,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
