package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/ref/domain"
	"github.com/paroki/domus/internal/ref/repo"
)

// SearchKeuskupan returns paginated non-deleted keuskupan.
func (s *Service) SearchKeuskupan(
	ctx context.Context,
	req domain.SearchKeuskupanRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.KeuskupanResponse, bool, error) {
	var kode *int
	var slug string
	var active *bool
	if req.Filter != nil {
		kode = req.Filter.Kode
		slug = strings.TrimSpace(req.Filter.Slug)
		active = req.Filter.Active
	}
	rows, err := s.repo.SearchKeuskupan(ctx, strings.TrimSpace(req.Q), kode, slug, active, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]domain.KeuskupanResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toKeuskupanResponse(row))
	}
	return items, hasMore, nil
}

// GetKeuskupan returns a single non-deleted Keuskupan by ID.
func (s *Service) GetKeuskupan(ctx context.Context, id uuid.UUID) (domain.KeuskupanResponse, error) {
	d, err := s.repo.FindKeuskupanByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.KeuskupanResponse{}, domain.ErrKeuskupanNotFound
	}
	if err != nil {
		return domain.KeuskupanResponse{}, err
	}
	return toKeuskupanResponse(d), nil
}

// CreateKeuskupan creates a Keuskupan or reactivates a soft-deleted one with the same kode.
func (s *Service) CreateKeuskupan(ctx context.Context, p authx.Principal, req domain.CreateKeuskupanRequest) (domain.KeuskupanResponse, error) {
	if !s.isSuperAdmin(p) {
		return domain.KeuskupanResponse{}, domain.ErrRefForbidden
	}
	if req.Kode <= 0 {
		return domain.KeuskupanResponse{}, domain.ValidationError("kode", "INVALID_CODE", "Kode must be a positive integer.")
	}
	slug, err := normalizeSlug(req.Slug)
	if err != nil {
		return domain.KeuskupanResponse{}, err
	}
	nama := strings.TrimSpace(req.Nama)
	if nama == "" {
		return domain.KeuskupanResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama cannot be empty.")
	}
	telepon, err := normalizeOptPhone(req.Telepon)
	if err != nil {
		return domain.KeuskupanResponse{}, err
	}
	fax, err := normalizeOptMaxString("fax", req.Fax, 32, false)
	if err != nil {
		return domain.KeuskupanResponse{}, err
	}
	kotaID := nonNilUUID(req.KotaID)
	kecamatanID := nonNilUUID(req.KecamatanID)
	kelurahanID := nonNilUUID(req.KelurahanID)
	if err := s.validateCivilHierarchy(ctx, kotaID, kecamatanID, kelurahanID); err != nil {
		return domain.KeuskupanResponse{}, err
	}
	if err := validateCoordinates(req.Latitude, req.Longitude); err != nil {
		return domain.KeuskupanResponse{}, err
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	in := repo.KeuskupanInput{
		Kode:        req.Kode,
		Slug:        slug,
		Nama:        nama,
		Uskup:       trimOptString(req.Uskup),
		Alamat:      trimOptString(req.Alamat),
		KotaID:      kotaID,
		KecamatanID: kecamatanID,
		KelurahanID: kelurahanID,
		Telepon:     telepon,
		Fax:         fax,
		Email:       normalizeOptEmail(req.Email),
		Website:     trimOptString(req.Website),
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		Active:      active,
	}

	var out *ent.Keuskupan
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		existing, findErr := txRepo.FindKeuskupanByKodeIncludeDeleted(ctx, req.Kode)
		switch {
		case findErr == nil && existing.DeletedAt == nil:
			return domain.ErrCodeConflict
		case findErr == nil && existing.DeletedAt != nil:
			if slugExisting, slugErr := txRepo.FindKeuskupanBySlugIncludeDeleted(ctx, slug); slugErr == nil && slugExisting.ID != existing.ID {
				return domain.ErrCodeConflict
			} else if slugErr != nil && !ent.IsNotFound(slugErr) {
				return slugErr
			}
			out, findErr = txRepo.ReactivateKeuskupan(ctx, existing.ID, in)
			return findErr
		case ent.IsNotFound(findErr):
			if _, slugErr := txRepo.FindKeuskupanBySlugIncludeDeleted(ctx, slug); slugErr == nil {
				return domain.ErrCodeConflict
			} else if !ent.IsNotFound(slugErr) {
				return slugErr
			}
			out, findErr = txRepo.CreateKeuskupan(ctx, in)
			if findErr != nil && ent.IsConstraintError(findErr) {
				return domain.ErrCodeConflict
			}
			return findErr
		default:
			return findErr
		}
	})
	if err != nil {
		return domain.KeuskupanResponse{}, err
	}
	return toKeuskupanResponse(out), nil
}

// UpdateKeuskupan updates mutable fields of a non-deleted Keuskupan.
func (s *Service) UpdateKeuskupan(ctx context.Context, p authx.Principal, id uuid.UUID, req domain.UpdateKeuskupanRequest) (domain.KeuskupanResponse, error) {
	existing, err := s.repo.FindKeuskupanByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.KeuskupanResponse{}, domain.ErrKeuskupanNotFound
	}
	if err != nil {
		return domain.KeuskupanResponse{}, err
	}
	if err := s.requireKeuskupanDirectoryWrite(p, id); err != nil {
		return domain.KeuskupanResponse{}, err
	}

	var kodePtr *int
	if req.Kode != nil {
		if *req.Kode <= 0 {
			return domain.KeuskupanResponse{}, domain.ValidationError("kode", "INVALID_CODE", "Kode must be a positive integer.")
		}
		if *req.Kode != existing.Kode {
			if _, findErr := s.repo.FindKeuskupanByKodeIncludeDeleted(ctx, *req.Kode); findErr == nil {
				return domain.KeuskupanResponse{}, domain.ErrCodeConflict
			} else if !ent.IsNotFound(findErr) {
				return domain.KeuskupanResponse{}, findErr
			}
		}
		kodePtr = req.Kode
	}

	var slugPtr *string
	if req.Slug != nil {
		normSlug, err := normalizeSlug(*req.Slug)
		if err != nil {
			return domain.KeuskupanResponse{}, err
		}
		if normSlug != existing.Slug {
			if _, findErr := s.repo.FindKeuskupanBySlugIncludeDeleted(ctx, normSlug); findErr == nil {
				return domain.KeuskupanResponse{}, domain.ErrCodeConflict
			} else if !ent.IsNotFound(findErr) {
				return domain.KeuskupanResponse{}, findErr
			}
		}
		slugPtr = &normSlug
	}

	var namaPtr *string
	if req.Nama != nil {
		trimmed := strings.TrimSpace(*req.Nama)
		if trimmed == "" {
			return domain.KeuskupanResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama cannot be empty.")
		}
		namaPtr = &trimmed
	}

	teleponPtr, err := normalizeOptPhone(req.Telepon)
	if err != nil {
		return domain.KeuskupanResponse{}, err
	}
	faxPtr, err := normalizeOptMaxString("fax", req.Fax, 32, true)
	if err != nil {
		return domain.KeuskupanResponse{}, err
	}
	clearCoords := req.ClearCoordinates != nil && *req.ClearCoordinates
	effLat, effLng, err := resolveUpdateCoordinates(existing.Latitude, existing.Longitude, req.Latitude, req.Longitude, clearCoords)
	if err != nil {
		return domain.KeuskupanResponse{}, err
	}
	kotaReq, kecReq, kelReq := cascadeCivilClear(req.KotaID, req.KecamatanID, req.KelurahanID)
	effKotaID := resolveOptUUID(existing.KotaID, kotaReq)
	effKecamatanID := resolveOptUUID(existing.KecamatanID, kecReq)
	effKelurahanID := resolveOptUUID(existing.KelurahanID, kelReq)
	if err := s.validateCivilHierarchy(ctx, effKotaID, effKecamatanID, effKelurahanID); err != nil {
		return domain.KeuskupanResponse{}, err
	}

	updated, err := s.repo.UpdateKeuskupan(ctx, id, repo.KeuskupanUpdate{
		Kode:             kodePtr,
		Slug:             slugPtr,
		Nama:             namaPtr,
		Uskup:            trimOptString(req.Uskup),
		Alamat:           trimOptString(req.Alamat),
		KotaID:           kotaReq,
		KecamatanID:      kecReq,
		KelurahanID:      kelReq,
		Telepon:          teleponPtr,
		Fax:              faxPtr,
		Email:            normalizeOptEmail(req.Email),
		Website:          trimOptString(req.Website),
		Latitude:         effLat,
		Longitude:        effLng,
		ClearCoordinates: clearCoords,
		Active:           req.Active,
	})
	if err != nil {
		if ent.IsConstraintError(err) {
			return domain.KeuskupanResponse{}, domain.ErrCodeConflict
		}
		return domain.KeuskupanResponse{}, err
	}
	return toKeuskupanResponse(updated), nil
}

// DeleteKeuskupan soft-deletes a Keuskupan if it has no non-deleted kevikepan or paroki.
func (s *Service) DeleteKeuskupan(ctx context.Context, p authx.Principal, id uuid.UUID) error {
	if !s.isSuperAdmin(p) {
		return domain.ErrRefForbidden
	}
	if _, err := s.repo.FindKeuskupanByID(ctx, id); ent.IsNotFound(err) {
		return domain.ErrKeuskupanNotFound
	} else if err != nil {
		return err
	}

	inUse, err := s.repo.HasKevikepanByKeuskupan(ctx, id)
	if err != nil {
		return err
	}
	if inUse {
		return domain.ErrInUse
	}
	inUse, err = s.repo.HasParokiByKeuskupan(ctx, id)
	if err != nil {
		return err
	}
	if inUse {
		return domain.ErrInUse
	}
	inUse, err = s.repo.HasUmatSakramenByKeuskupan(ctx, id)
	if err != nil {
		return err
	}
	if inUse {
		return domain.ErrInUse
	}
	inUse, err = s.repo.HasTenantByKeuskupan(ctx, id)
	if err != nil {
		return err
	}
	if inUse {
		return domain.ErrInUse
	}
	if s.klerusInUse != nil {
		inUse, err = s.klerusInUse.IsKeuskupanInUseByKlerus(ctx, id)
		if err != nil {
			return err
		}
		if inUse {
			return domain.ErrInUse
		}
	}
	return s.repo.SoftDeleteKeuskupan(ctx, id, time.Now().UTC())
}

// SyncKeuskupanUskup updates the denormalized uskup display name on Keuskupan.
func (s *Service) SyncKeuskupanUskup(ctx context.Context, id uuid.UUID, uskup *string) error {
	return s.repo.SyncKeuskupanUskup(ctx, id, trimOptNonEmpty(uskup))
}

func toKeuskupanResponse(d *ent.Keuskupan) domain.KeuskupanResponse {
	return domain.KeuskupanResponse{
		ID:          d.ID,
		Kode:        d.Kode,
		Slug:        d.Slug,
		Nama:        d.Nama,
		Uskup:       d.Uskup,
		Alamat:      d.Alamat,
		KotaID:      d.KotaID,
		KecamatanID: d.KecamatanID,
		KelurahanID: d.KelurahanID,
		Telepon:     d.Telepon,
		Fax:         d.Fax,
		Email:       d.Email,
		Website:     d.Website,
		Latitude:    d.Latitude,
		Longitude:   d.Longitude,
		Active:      d.Active,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}
