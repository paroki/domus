package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/place"
	"github.com/paroki/domus/internal/place/domain"
	"github.com/paroki/domus/internal/place/repo"
	"github.com/paroki/domus/internal/platform/authx"
)

// SearchPlaces returns paginated visible places in the caller's active paroki.
func (s *Service) SearchPlaces(
	ctx context.Context,
	p authx.Principal,
	req domain.SearchPlacesRequest,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.PlaceResponse, bool, error) {
	orgMap := make(map[uuid.UUID]OrgInfo)
	var memberOrgIDs []uuid.UUID
	if s.orgs != nil {
		myOrgs, err := s.orgs.ListUserOrgs(ctx, p.ParokiID, p.UserID)
		if err != nil {
			return nil, false, err
		}
		memberOrgIDs = make([]uuid.UUID, 0, len(myOrgs))
		for _, o := range myOrgs {
			orgMap[o.ID] = o
			memberOrgIDs = append(memberOrgIDs, o.ID)
		}
	}

	in := repo.SearchPlacesInput{
		ParokiID:     p.ParokiID,
		MemberOrgIDs: memberOrgIDs,
		Q:            strings.TrimSpace(req.Q),
		CursorAt:     cursorAt,
		CursorID:     cursorID,
		Limit:        limit + 1,
	}
	if req.Filter != nil {
		in.OrgID = req.Filter.OrgID
		in.Visibility = req.Filter.Visibility
		in.UserScope = req.Filter.UserScope
		if req.Filter.ParokiWideOnly != nil {
			in.ParokiWideOnly = *req.Filter.ParokiWideOnly
		}
		if req.Filter.MyOrgsOnly != nil {
			in.MyOrgsOnly = *req.Filter.MyOrgsOnly
		}
	}

	rows, err := s.repo.Search(ctx, in)
	if err != nil {
		return nil, false, err
	}

	hasMore := false
	if len(rows) > limit {
		hasMore = true
		rows = rows[:limit]
	}

	isParokiAdm, err := s.isParokiAdmin(ctx, p)
	if err != nil {
		return nil, false, err
	}

	orgAdminCache := make(map[uuid.UUID]bool)
	out := make([]domain.PlaceResponse, 0, len(rows))
	for _, row := range rows {
		var orgInfo *OrgInfo
		canManage := isParokiAdm
		if row.OrgID != nil {
			if info, ok := orgMap[*row.OrgID]; ok {
				orgInfo = &info
			} else if s.orgs != nil {
				if fetched, err := s.orgs.GetOrganization(ctx, p.ParokiID, *row.OrgID); err == nil && fetched != nil {
					orgMap[*row.OrgID] = *fetched
					orgInfo = fetched
				}
			}
			cachedAdmin, seen := orgAdminCache[*row.OrgID]
			if !seen {
				cachedAdmin, err = s.isOrgAdmin(ctx, *row.OrgID, p.UserID)
				if err != nil {
					return nil, false, err
				}
				orgAdminCache[*row.OrgID] = cachedAdmin
			}
			canManage = cachedAdmin
		}
		out = append(out, toPlaceResponse(row, orgInfo, canManage))
	}

	return out, hasMore, nil
}

// GetPlace returns a single non-deleted Place in the caller's active paroki.
func (s *Service) GetPlace(ctx context.Context, p authx.Principal, placeID uuid.UUID) (domain.PlaceResponse, error) {
	return s.GetPlaceForEvent(ctx, p, placeID, false)
}

// GetPlaceForEvent returns a Place in the caller's active paroki, optionally including soft-deleted places.
func (s *Service) GetPlaceForEvent(ctx context.Context, p authx.Principal, placeID uuid.UUID, includeDeleted bool) (domain.PlaceResponse, error) {
	row, err := s.repo.GetByID(ctx, p.ParokiID, placeID, includeDeleted)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.PlaceResponse{}, domain.ErrPlaceNotFound
		}
		return domain.PlaceResponse{}, err
	}

	if row.Visibility == place.VisibilityPrivate {
		if row.OrgID == nil {
			return domain.PlaceResponse{}, domain.ErrForbidden
		}
		isMember, err := s.isOrgMember(ctx, *row.OrgID, p.UserID)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		if !isMember {
			return domain.PlaceResponse{}, domain.ErrForbidden
		}
	}

	var orgInfo *OrgInfo
	var canManage bool
	if row.OrgID == nil {
		canManage, err = s.isParokiAdmin(ctx, p)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
	} else {
		canManage, err = s.isOrgAdmin(ctx, *row.OrgID, p.UserID)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		if s.orgs != nil {
			if fetched, err := s.orgs.GetOrganization(ctx, p.ParokiID, *row.OrgID); err == nil && fetched != nil {
				orgInfo = fetched
			}
		}
	}

	return toPlaceResponse(row, orgInfo, canManage), nil
}

// CreatePlace creates a new Place owned by an organization or the active paroki.
func (s *Service) CreatePlace(ctx context.Context, p authx.Principal, req domain.CreatePlaceRequest) (domain.PlaceResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 160 {
		return domain.PlaceResponse{}, domain.ValidationError("name", "INVALID_NAME", "Name must be between 1 and 160 characters.")
	}

	if err := validateCoordsPair(req.Latitude, req.Longitude); err != nil {
		return domain.PlaceResponse{}, err
	}

	radius := domain.DefaultRadiusMeters
	if req.RadiusMeters != nil {
		if *req.RadiusMeters < domain.MinRadiusMeters || *req.RadiusMeters > domain.MaxRadiusMeters {
			return domain.PlaceResponse{}, domain.ValidationError("radiusMeters", "RANGE", "Radius must be between 10 and 5000 meters.")
		}
		radius = *req.RadiusMeters
	}

	address, err := normalizeOptionalString(req.Address, "address", 500)
	if err != nil {
		return domain.PlaceResponse{}, err
	}
	mapURL, err := normalizeOptionalString(req.MapURL, "mapUrl", 2048)
	if err != nil {
		return domain.PlaceResponse{}, err
	}
	notes, err := normalizeOptionalString(req.Notes, "notes", 5000)
	if err != nil {
		return domain.PlaceResponse{}, err
	}

	vis := place.VisibilityPublic
	if req.Visibility != "" {
		vis = place.Visibility(req.Visibility)
		if err := place.VisibilityValidator(vis); err != nil {
			return domain.PlaceResponse{}, domain.ValidationError("visibility", "INVALID_VISIBILITY", "Visibility must be public or private.")
		}
	}

	var orgInfo *OrgInfo
	if req.OrgID == nil {
		isAdmin, err := s.isParokiAdmin(ctx, p)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		if !isAdmin {
			return domain.PlaceResponse{}, domain.ErrForbidden
		}
		if vis == place.VisibilityPrivate {
			return domain.PlaceResponse{}, domain.ValidationError("visibility", "INVALID_VISIBILITY", "Parish-wide places must be public.")
		}
	} else {
		if s.orgs == nil {
			return domain.PlaceResponse{}, domain.ErrForbidden
		}
		fetched, err := s.orgs.GetOrganization(ctx, p.ParokiID, *req.OrgID)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		orgInfo = fetched
		isAdmin, err := s.isOrgAdmin(ctx, *req.OrgID, p.UserID)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		if !isAdmin {
			return domain.PlaceResponse{}, domain.ErrForbidden
		}
	}

	row, err := s.repo.Create(ctx, repo.CreatePlaceInput{
		ParokiID:     p.ParokiID,
		OrgID:        req.OrgID,
		CreatedBy:    p.UserID,
		Visibility:   vis,
		Name:         name,
		Address:      address,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		RadiusMeters: radius,
		MapURL:       mapURL,
		Notes:        notes,
	})
	if err != nil {
		return domain.PlaceResponse{}, err
	}

	return toPlaceResponse(row, orgInfo, true), nil
}

// UpdatePlace updates an existing Place in the active paroki.
func (s *Service) UpdatePlace(ctx context.Context, p authx.Principal, placeID uuid.UUID, req domain.UpdatePlaceRequest) (domain.PlaceResponse, error) {
	existing, err := s.repo.GetByID(ctx, p.ParokiID, placeID, false)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.PlaceResponse{}, domain.ErrPlaceNotFound
		}
		return domain.PlaceResponse{}, err
	}

	var orgInfo *OrgInfo
	if existing.OrgID == nil {
		isAdmin, err := s.isParokiAdmin(ctx, p)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		if !isAdmin {
			return domain.PlaceResponse{}, domain.ErrForbidden
		}
	} else {
		isAdmin, err := s.isOrgAdmin(ctx, *existing.OrgID, p.UserID)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		if !isAdmin {
			return domain.PlaceResponse{}, domain.ErrForbidden
		}
		if s.orgs != nil {
			if fetched, err := s.orgs.GetOrganization(ctx, p.ParokiID, *existing.OrgID); err == nil && fetched != nil {
				orgInfo = fetched
			}
		}
	}

	in := repo.UpdatePlaceInput{
		UpdatedBy:        p.UserID,
		ClearAddress:     req.ClearAddress,
		ClearCoordinates: req.ClearCoordinates,
		ClearMapURL:      req.ClearMapURL,
		ClearNotes:       req.ClearNotes,
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || utf8.RuneCountInString(name) > 160 {
			return domain.PlaceResponse{}, domain.ValidationError("name", "INVALID_NAME", "Name must be between 1 and 160 characters.")
		}
		in.Name = &name
	}

	if req.Visibility != nil {
		vis := place.Visibility(*req.Visibility)
		if err := place.VisibilityValidator(vis); err != nil {
			return domain.PlaceResponse{}, domain.ValidationError("visibility", "INVALID_VISIBILITY", "Visibility must be public or private.")
		}
		if existing.OrgID == nil && vis == place.VisibilityPrivate {
			return domain.PlaceResponse{}, domain.ValidationError("visibility", "INVALID_VISIBILITY", "Parish-wide places must be public.")
		}
		if existing.Visibility == place.VisibilityPublic && vis == place.VisibilityPrivate && s.eventInUseChecker != nil {
			inUse, err := s.eventInUseChecker(ctx, p.ParokiID, placeID)
			if err != nil {
				return domain.PlaceResponse{}, err
			}
			if inUse {
				return domain.PlaceResponse{}, domain.ErrPlaceInUse
			}
		}
		in.Visibility = &vis
	}

	if !req.ClearCoordinates {
		if err := validateCoordsPair(req.Latitude, req.Longitude); err != nil {
			return domain.PlaceResponse{}, err
		}
		in.Latitude = req.Latitude
		in.Longitude = req.Longitude
	}

	if req.RadiusMeters != nil {
		if *req.RadiusMeters < domain.MinRadiusMeters || *req.RadiusMeters > domain.MaxRadiusMeters {
			return domain.PlaceResponse{}, domain.ValidationError("radiusMeters", "RANGE", "Radius must be between 10 and 5000 meters.")
		}
		in.RadiusMeters = req.RadiusMeters
	}

	if !req.ClearAddress && req.Address != nil {
		addr, err := normalizeOptionalString(req.Address, "address", 500)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		if addr == nil {
			in.ClearAddress = true
		} else {
			in.Address = addr
		}
	}
	if !req.ClearMapURL && req.MapURL != nil {
		mu, err := normalizeOptionalString(req.MapURL, "mapUrl", 2048)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		if mu == nil {
			in.ClearMapURL = true
		} else {
			in.MapURL = mu
		}
	}
	if !req.ClearNotes && req.Notes != nil {
		nt, err := normalizeOptionalString(req.Notes, "notes", 5000)
		if err != nil {
			return domain.PlaceResponse{}, err
		}
		if nt == nil {
			in.ClearNotes = true
		} else {
			in.Notes = nt
		}
	}

	updated, err := s.repo.Update(ctx, p.ParokiID, placeID, in)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.PlaceResponse{}, domain.ErrPlaceNotFound
		}
		return domain.PlaceResponse{}, err
	}

	return toPlaceResponse(updated, orgInfo, true), nil
}

// DeletePlace unconditionally soft-deletes a Place in the active paroki.
func (s *Service) DeletePlace(ctx context.Context, p authx.Principal, placeID uuid.UUID) error {
	existing, err := s.repo.GetByID(ctx, p.ParokiID, placeID, false)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrPlaceNotFound
		}
		return err
	}

	if existing.OrgID == nil {
		isAdmin, err := s.isParokiAdmin(ctx, p)
		if err != nil {
			return err
		}
		if !isAdmin {
			return domain.ErrForbidden
		}
	} else {
		isAdmin, err := s.isOrgAdmin(ctx, *existing.OrgID, p.UserID)
		if err != nil {
			return err
		}
		if !isAdmin {
			return domain.ErrForbidden
		}
	}

	if err := s.repo.SoftDelete(ctx, p.ParokiID, placeID, p.UserID); err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrPlaceNotFound
		}
		return err
	}
	return nil
}

// IsOrgInUse reports whether any non-deleted Place references orgID.
func (s *Service) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return s.repo.ExistsActiveByOrgID(ctx, orgID)
}

func validateCoordsPair(lat, lng *float64) error {
	if (lat == nil) != (lng == nil) {
		return domain.ValidationError("latitude", "COORDS_PAIR_REQUIRED", "Latitude and longitude must both be provided or both omitted.")
	}
	if lat != nil && (*lat < -90 || *lat > 90) {
		return domain.ValidationError("latitude", "RANGE", "Latitude must be between -90 and 90.")
	}
	if lng != nil && (*lng < -180 || *lng > 180) {
		return domain.ValidationError("longitude", "RANGE", "Longitude must be between -180 and 180.")
	}
	return nil
}

func normalizeOptionalString(raw *string, field string, maxLen int) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > maxLen {
		return nil, domain.ValidationError(field, "MAX_LENGTH", "Field exceeds maximum length.")
	}
	return &trimmed, nil
}

func toPlaceResponse(row *ent.Place, orgInfo *OrgInfo, canManage bool) domain.PlaceResponse {
	res := domain.PlaceResponse{
		ID:           row.ID,
		ParokiID:     row.ParokiID,
		OrgID:        row.OrgID,
		Visibility:   string(row.Visibility),
		Name:         row.Name,
		Address:      row.Address,
		Latitude:     row.Latitude,
		Longitude:    row.Longitude,
		RadiusMeters: row.RadiusMeters,
		MapURL:       row.MapURL,
		Notes:        row.Notes,
		CanManage:    canManage,
		CreatedBy:    row.CreatedBy,
		UpdatedBy:    row.UpdatedBy,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
		DeletedAt:    row.DeletedAt,
	}
	if orgInfo != nil {
		res.OrgCode = orgInfo.Code
		res.OrgName = orgInfo.Name
		res.OrgJenis = orgInfo.Jenis
	}
	return res
}
