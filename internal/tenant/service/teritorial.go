package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/wilayah"
	"github.com/paroki/domus/internal/tenant/domain"
	"github.com/paroki/domus/internal/tenant/repo"
)

// SearchWilayah returns paginated non-deleted wilayah for parokiID.
func (s *Service) SearchWilayah(
	ctx context.Context,
	parokiID uuid.UUID,
	req domain.TenantSearchWilayahRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.TenantWilayahResponse, bool, error) {
	var jenis, slug string
	var kode *int
	var active *bool
	if req.Filter != nil {
		jenis = req.Filter.Jenis
		kode = req.Filter.Kode
		slug = strings.TrimSpace(req.Filter.Slug)
		active = req.Filter.Active
	}
	rows, err := s.repo.SearchWilayah(ctx, parokiID, strings.TrimSpace(req.Q), jenis, kode, slug, active, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]domain.TenantWilayahResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toWilayahResponse(row))
	}
	return items, hasMore, nil
}

// GetWilayah returns a single non-deleted Wilayah in parokiID.
func (s *Service) GetWilayah(ctx context.Context, parokiID, wilayahID uuid.UUID) (domain.TenantWilayahResponse, error) {
	w, err := s.repo.FindWilayahInParoki(ctx, parokiID, wilayahID)
	if ent.IsNotFound(err) {
		return domain.TenantWilayahResponse{}, domain.ErrWilayahNotFound
	}
	if err != nil {
		return domain.TenantWilayahResponse{}, err
	}
	return toWilayahResponse(w), nil
}

// CreateWilayah creates a Wilayah or reactivates a soft-deleted one with the same (paroki_id, kode).
func (s *Service) CreateWilayah(ctx context.Context, parokiID uuid.UUID, req domain.TenantCreateWilayahRequest) (domain.TenantWilayahResponse, error) {
	if req.Kode <= 0 {
		return domain.TenantWilayahResponse{}, domain.ValidationError("kode", "INVALID_FORMAT", "Kode must be a positive integer.")
	}
	slug, err := normalizeSlug(req.Slug)
	if err != nil {
		return domain.TenantWilayahResponse{}, err
	}
	nama := strings.TrimSpace(req.Nama)
	if nama == "" {
		return domain.TenantWilayahResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama cannot be empty.")
	}
	phone, err := normalizeOptPhone(req.TeleponKoordinator)
	if err != nil {
		return domain.TenantWilayahResponse{}, err
	}
	wJenis := wilayah.JenisWilayah
	if req.Jenis != "" {
		wJenis = wilayah.Jenis(req.Jenis)
	}
	in := repo.WilayahInput{
		ParokiID:           parokiID,
		Jenis:              wJenis,
		Kode:               req.Kode,
		Slug:               slug,
		Nama:               nama,
		Koordinator:        trimOptString(req.Koordinator),
		TeleponKoordinator: phone,
	}

	var out *ent.Wilayah
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		existing, findErr := txRepo.FindWilayahByKodeIncludeDeleted(ctx, parokiID, req.Kode)
		switch {
		case findErr == nil && existing.DeletedAt == nil:
			return domain.ErrCodeConflict
		case findErr == nil && existing.DeletedAt != nil:
			if slugExisting, slugErr := txRepo.FindWilayahBySlugIncludeDeleted(ctx, parokiID, slug); slugErr == nil && slugExisting.ID != existing.ID {
				return domain.ErrCodeConflict
			} else if slugErr != nil && !ent.IsNotFound(slugErr) {
				return slugErr
			}
			out, findErr = txRepo.ReactivateWilayah(ctx, existing.ID, in)
			return findErr
		case ent.IsNotFound(findErr):
			if _, slugErr := txRepo.FindWilayahBySlugIncludeDeleted(ctx, parokiID, slug); slugErr == nil {
				return domain.ErrCodeConflict
			} else if !ent.IsNotFound(slugErr) {
				return slugErr
			}
			out, findErr = txRepo.CreateWilayah(ctx, in)
			if findErr != nil && ent.IsConstraintError(findErr) {
				return domain.ErrCodeConflict
			}
			return findErr
		default:
			return findErr
		}
	})
	if err != nil {
		return domain.TenantWilayahResponse{}, err
	}
	return toWilayahResponse(out), nil
}

// UpdateWilayah updates mutable fields of a Wilayah in parokiID.
func (s *Service) UpdateWilayah(ctx context.Context, parokiID, wilayahID uuid.UUID, req domain.TenantUpdateWilayahRequest) (domain.TenantWilayahResponse, error) {
	existing, err := s.repo.FindWilayahInParoki(ctx, parokiID, wilayahID)
	if ent.IsNotFound(err) {
		return domain.TenantWilayahResponse{}, domain.ErrWilayahNotFound
	}
	if err != nil {
		return domain.TenantWilayahResponse{}, err
	}

	var jenisPtr *wilayah.Jenis
	if req.Jenis != nil {
		j := wilayah.Jenis(*req.Jenis)
		jenisPtr = &j
	}
	var kodePtr *int
	if req.Kode != nil {
		if *req.Kode <= 0 {
			return domain.TenantWilayahResponse{}, domain.ValidationError("kode", "INVALID_FORMAT", "Kode must be a positive integer.")
		}
		if *req.Kode != existing.Kode {
			if _, findErr := s.repo.FindWilayahByKodeIncludeDeleted(ctx, parokiID, *req.Kode); findErr == nil {
				return domain.TenantWilayahResponse{}, domain.ErrCodeConflict
			} else if !ent.IsNotFound(findErr) {
				return domain.TenantWilayahResponse{}, findErr
			}
		}
		kodePtr = req.Kode
	}
	var slugPtr *string
	if req.Slug != nil {
		normSlug, err := normalizeSlug(*req.Slug)
		if err != nil {
			return domain.TenantWilayahResponse{}, err
		}
		if normSlug != existing.Slug {
			if _, findErr := s.repo.FindWilayahBySlugIncludeDeleted(ctx, parokiID, normSlug); findErr == nil {
				return domain.TenantWilayahResponse{}, domain.ErrCodeConflict
			} else if !ent.IsNotFound(findErr) {
				return domain.TenantWilayahResponse{}, findErr
			}
		}
		slugPtr = &normSlug
	}
	var namaPtr *string
	if req.Nama != nil {
		trimmed := strings.TrimSpace(*req.Nama)
		if trimmed == "" {
			return domain.TenantWilayahResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama cannot be empty.")
		}
		namaPtr = &trimmed
	}
	phonePtr, err := normalizeOptPhone(req.TeleponKoordinator)
	if err != nil {
		return domain.TenantWilayahResponse{}, err
	}

	updated, err := s.repo.UpdateWilayah(
		ctx,
		wilayahID,
		jenisPtr,
		kodePtr,
		slugPtr,
		namaPtr,
		trimOptString(req.Koordinator),
		phonePtr,
		req.Active,
	)
	if err != nil {
		if ent.IsConstraintError(err) {
			return domain.TenantWilayahResponse{}, domain.ErrCodeConflict
		}
		return domain.TenantWilayahResponse{}, err
	}
	return toWilayahResponse(updated), nil
}

// DeleteWilayah soft-deletes a Wilayah if no non-deleted Lingkungan, Organizations, Keluarga, or Umat reference it.
func (s *Service) DeleteWilayah(ctx context.Context, parokiID, wilayahID uuid.UUID) error {
	if _, err := s.repo.FindWilayahInParoki(ctx, parokiID, wilayahID); ent.IsNotFound(err) {
		return domain.ErrWilayahNotFound
	} else if err != nil {
		return err
	}
	inUse, err := s.repo.HasLingkunganByWilayah(ctx, parokiID, wilayahID)
	if err != nil {
		return err
	}
	if !inUse {
		inUse, err = s.repo.HasOrganizationsByWilayah(ctx, parokiID, wilayahID)
		if err != nil {
			return err
		}
	}
	if !inUse {
		inUse, err = s.repo.HasKeluargaByWilayah(ctx, parokiID, wilayahID)
		if err != nil {
			return err
		}
	}
	if !inUse {
		inUse, err = s.repo.HasUmatByWilayah(ctx, parokiID, wilayahID)
		if err != nil {
			return err
		}
	}
	if inUse {
		return domain.ErrInUse
	}
	return s.repo.SoftDeleteWilayah(ctx, wilayahID, time.Now().UTC())
}

// SearchLingkungan returns paginated non-deleted lingkungan for parokiID.
func (s *Service) SearchLingkungan(
	ctx context.Context,
	parokiID uuid.UUID,
	req domain.TenantSearchLingkunganRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.TenantLingkunganResponse, bool, error) {
	var wilayahID *uuid.UUID
	var kode *int
	var slug string
	var active *bool
	if req.Filter != nil {
		wilayahID = req.Filter.WilayahID
		kode = req.Filter.Kode
		slug = strings.TrimSpace(req.Filter.Slug)
		active = req.Filter.Active
	}
	rows, err := s.repo.SearchLingkungan(ctx, parokiID, strings.TrimSpace(req.Q), kode, slug, wilayahID, active, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]domain.TenantLingkunganResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toLingkunganResponse(row))
	}
	return items, hasMore, nil
}

// GetLingkungan returns a single non-deleted Lingkungan in parokiID.
func (s *Service) GetLingkungan(ctx context.Context, parokiID, lingkunganID uuid.UUID) (domain.TenantLingkunganResponse, error) {
	l, err := s.repo.FindLingkunganInParoki(ctx, parokiID, lingkunganID)
	if ent.IsNotFound(err) {
		return domain.TenantLingkunganResponse{}, domain.ErrLingkunganNotFound
	}
	if err != nil {
		return domain.TenantLingkunganResponse{}, err
	}
	return toLingkunganResponse(l), nil
}

// CreateLingkungan creates a Lingkungan or reactivates a soft-deleted one with the same (paroki_id, kode).
func (s *Service) CreateLingkungan(ctx context.Context, parokiID uuid.UUID, req domain.TenantCreateLingkunganRequest) (domain.TenantLingkunganResponse, error) {
	if _, err := s.repo.FindWilayahInParoki(ctx, parokiID, req.WilayahID); ent.IsNotFound(err) {
		return domain.TenantLingkunganResponse{}, domain.ValidationError("wilayahId", "NOT_FOUND", "Wilayah not found in active paroki.")
	} else if err != nil {
		return domain.TenantLingkunganResponse{}, err
	}
	if req.Kode <= 0 {
		return domain.TenantLingkunganResponse{}, domain.ValidationError("kode", "INVALID_FORMAT", "Kode must be a positive integer.")
	}
	slug, err := normalizeSlug(req.Slug)
	if err != nil {
		return domain.TenantLingkunganResponse{}, err
	}
	nama := strings.TrimSpace(req.Nama)
	if nama == "" {
		return domain.TenantLingkunganResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama cannot be empty.")
	}
	phone, err := normalizeOptPhone(req.TeleponKetua)
	if err != nil {
		return domain.TenantLingkunganResponse{}, err
	}
	in := repo.LingkunganInput{
		ParokiID:     parokiID,
		WilayahID:    req.WilayahID,
		Kode:         req.Kode,
		Slug:         slug,
		Nama:         nama,
		Pelindung:    trimOptString(req.Pelindung),
		Ketua:        trimOptString(req.Ketua),
		TeleponKetua: phone,
	}

	var out *ent.Lingkungan
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		existing, findErr := txRepo.FindLingkunganByKodeIncludeDeleted(ctx, parokiID, req.Kode)
		switch {
		case findErr == nil && existing.DeletedAt == nil:
			return domain.ErrCodeConflict
		case findErr == nil && existing.DeletedAt != nil:
			if slugExisting, slugErr := txRepo.FindLingkunganBySlugIncludeDeleted(ctx, parokiID, slug); slugErr == nil && slugExisting.ID != existing.ID {
				return domain.ErrCodeConflict
			} else if slugErr != nil && !ent.IsNotFound(slugErr) {
				return slugErr
			}
			out, findErr = txRepo.ReactivateLingkungan(ctx, existing.ID, in)
			return findErr
		case ent.IsNotFound(findErr):
			if _, slugErr := txRepo.FindLingkunganBySlugIncludeDeleted(ctx, parokiID, slug); slugErr == nil {
				return domain.ErrCodeConflict
			} else if !ent.IsNotFound(slugErr) {
				return slugErr
			}
			out, findErr = txRepo.CreateLingkungan(ctx, in)
			if findErr != nil && ent.IsConstraintError(findErr) {
				return domain.ErrCodeConflict
			}
			return findErr
		default:
			return findErr
		}
	})
	if err != nil {
		return domain.TenantLingkunganResponse{}, err
	}
	return toLingkunganResponse(out), nil
}

// UpdateLingkungan updates mutable fields of a Lingkungan in parokiID.
func (s *Service) UpdateLingkungan(ctx context.Context, parokiID, lingkunganID uuid.UUID, req domain.TenantUpdateLingkunganRequest) (domain.TenantLingkunganResponse, error) {
	existing, err := s.repo.FindLingkunganInParoki(ctx, parokiID, lingkunganID)
	if ent.IsNotFound(err) {
		return domain.TenantLingkunganResponse{}, domain.ErrLingkunganNotFound
	}
	if err != nil {
		return domain.TenantLingkunganResponse{}, err
	}

	if req.WilayahID != nil {
		if _, err := s.repo.FindWilayahInParoki(ctx, parokiID, *req.WilayahID); ent.IsNotFound(err) {
			return domain.TenantLingkunganResponse{}, domain.ValidationError("wilayahId", "NOT_FOUND", "Wilayah not found in active paroki.")
		} else if err != nil {
			return domain.TenantLingkunganResponse{}, err
		}
	}

	var kodePtr *int
	if req.Kode != nil {
		if *req.Kode <= 0 {
			return domain.TenantLingkunganResponse{}, domain.ValidationError("kode", "INVALID_FORMAT", "Kode must be a positive integer.")
		}
		if *req.Kode != existing.Kode {
			if _, findErr := s.repo.FindLingkunganByKodeIncludeDeleted(ctx, parokiID, *req.Kode); findErr == nil {
				return domain.TenantLingkunganResponse{}, domain.ErrCodeConflict
			} else if !ent.IsNotFound(findErr) {
				return domain.TenantLingkunganResponse{}, findErr
			}
		}
		kodePtr = req.Kode
	}
	var slugPtr *string
	if req.Slug != nil {
		normSlug, err := normalizeSlug(*req.Slug)
		if err != nil {
			return domain.TenantLingkunganResponse{}, err
		}
		if normSlug != existing.Slug {
			if _, findErr := s.repo.FindLingkunganBySlugIncludeDeleted(ctx, parokiID, normSlug); findErr == nil {
				return domain.TenantLingkunganResponse{}, domain.ErrCodeConflict
			} else if !ent.IsNotFound(findErr) {
				return domain.TenantLingkunganResponse{}, findErr
			}
		}
		slugPtr = &normSlug
	}
	var namaPtr *string
	if req.Nama != nil {
		trimmed := strings.TrimSpace(*req.Nama)
		if trimmed == "" {
			return domain.TenantLingkunganResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama cannot be empty.")
		}
		namaPtr = &trimmed
	}
	phonePtr, err := normalizeOptPhone(req.TeleponKetua)
	if err != nil {
		return domain.TenantLingkunganResponse{}, err
	}

	updated, err := s.repo.UpdateLingkungan(
		ctx,
		lingkunganID,
		req.WilayahID,
		kodePtr,
		slugPtr,
		namaPtr,
		trimOptString(req.Pelindung),
		trimOptString(req.Ketua),
		phonePtr,
		req.Active,
	)
	if err != nil {
		if ent.IsConstraintError(err) {
			return domain.TenantLingkunganResponse{}, domain.ErrCodeConflict
		}
		return domain.TenantLingkunganResponse{}, err
	}
	return toLingkunganResponse(updated), nil
}

// DeleteLingkungan soft-deletes a Lingkungan if no non-deleted Organizations, Keluarga, or Umat reference it.
func (s *Service) DeleteLingkungan(ctx context.Context, parokiID, lingkunganID uuid.UUID) error {
	if _, err := s.repo.FindLingkunganInParoki(ctx, parokiID, lingkunganID); ent.IsNotFound(err) {
		return domain.ErrLingkunganNotFound
	} else if err != nil {
		return err
	}
	inUse, err := s.repo.HasOrganizationsByLingkungan(ctx, parokiID, lingkunganID)
	if err != nil {
		return err
	}
	if !inUse {
		inUse, err = s.repo.HasKeluargaByLingkungan(ctx, parokiID, lingkunganID)
		if err != nil {
			return err
		}
	}
	if !inUse {
		inUse, err = s.repo.HasUmatByLingkungan(ctx, parokiID, lingkunganID)
		if err != nil {
			return err
		}
	}
	if inUse {
		return domain.ErrInUse
	}
	return s.repo.SoftDeleteLingkungan(ctx, lingkunganID, time.Now().UTC())
}

func toWilayahResponse(w *ent.Wilayah) domain.TenantWilayahResponse {
	return domain.TenantWilayahResponse{
		ID:                 w.ID,
		ParokiID:           w.ParokiID,
		Jenis:              string(w.Jenis),
		Kode:               w.Kode,
		Slug:               w.Slug,
		Nama:               w.Nama,
		Koordinator:        w.Koordinator,
		TeleponKoordinator: w.TeleponKoordinator,
		Active:             w.Active,
		CreatedAt:          w.CreatedAt,
		UpdatedAt:          w.UpdatedAt,
	}
}

func toLingkunganResponse(l *ent.Lingkungan) domain.TenantLingkunganResponse {
	return domain.TenantLingkunganResponse{
		ID:           l.ID,
		ParokiID:     l.ParokiID,
		WilayahID:    l.WilayahID,
		Kode:         l.Kode,
		Slug:         l.Slug,
		Nama:         l.Nama,
		Pelindung:    l.Pelindung,
		Ketua:        l.Ketua,
		TeleponKetua: l.TeleponKetua,
		Active:       l.Active,
		CreatedAt:    l.CreatedAt,
		UpdatedAt:    l.UpdatedAt,
	}
}
