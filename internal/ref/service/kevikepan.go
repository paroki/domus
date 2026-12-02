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

// SearchKevikepan returns paginated non-deleted kevikepan.
func (s *Service) SearchKevikepan(
	ctx context.Context,
	req domain.SearchKevikepanRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.KevikepanResponse, bool, error) {
	var keuskupanID *uuid.UUID
	var kode *int
	var slug string
	var active *bool
	if req.Filter != nil {
		keuskupanID = req.Filter.KeuskupanID
		kode = req.Filter.Kode
		slug = strings.TrimSpace(req.Filter.Slug)
		active = req.Filter.Active
	}
	rows, err := s.repo.SearchKevikepan(ctx, strings.TrimSpace(req.Q), kode, slug, keuskupanID, active, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]domain.KevikepanResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toKevikepanResponse(row))
	}
	return items, hasMore, nil
}

// GetKevikepan returns a single non-deleted Kevikepan by ID.
func (s *Service) GetKevikepan(ctx context.Context, id uuid.UUID) (domain.KevikepanResponse, error) {
	k, err := s.repo.FindKevikepanByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.KevikepanResponse{}, domain.ErrKevikepanNotFound
	}
	if err != nil {
		return domain.KevikepanResponse{}, err
	}
	return toKevikepanResponse(k), nil
}

// CreateKevikepan creates a Kevikepan or reactivates a soft-deleted one with the same (keuskupan_id, kode).
func (s *Service) CreateKevikepan(ctx context.Context, p authx.Principal, req domain.CreateKevikepanRequest) (domain.KevikepanResponse, error) {
	if err := s.requireKeuskupanDirectoryWrite(p, req.KeuskupanID); err != nil {
		return domain.KevikepanResponse{}, err
	}
	if _, err := s.repo.FindKeuskupanByID(ctx, req.KeuskupanID); ent.IsNotFound(err) {
		return domain.KevikepanResponse{}, domain.ErrKeuskupanNotFound
	} else if err != nil {
		return domain.KevikepanResponse{}, err
	}

	if req.Kode <= 0 {
		return domain.KevikepanResponse{}, domain.ValidationError("kode", "INVALID_CODE", "Kode must be a positive integer.")
	}
	slug, err := normalizeSlug(req.Slug)
	if err != nil {
		return domain.KevikepanResponse{}, err
	}
	nama := strings.TrimSpace(req.Nama)
	if nama == "" {
		return domain.KevikepanResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama cannot be empty.")
	}
	telepon, err := normalizeOptPhone(req.Telepon)
	if err != nil {
		return domain.KevikepanResponse{}, err
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	vikep := trimOptNonEmpty(req.Vikep)
	in := repo.KevikepanInput{
		KeuskupanID: req.KeuskupanID,
		Kode:        req.Kode,
		Slug:        slug,
		Nama:        nama,
		Vikep:       vikep,
		Alamat:      trimOptNonEmpty(req.Alamat),
		Telepon:     telepon,
		Email:       normalizeOptEmail(req.Email),
		Active:      active,
	}

	var out *ent.Kevikepan
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		existing, findErr := txRepo.FindKevikepanByKeuskupanAndKodeIncludeDeleted(ctx, req.KeuskupanID, req.Kode)
		switch {
		case findErr == nil && existing.DeletedAt == nil:
			return domain.ErrCodeConflict
		case findErr == nil && existing.DeletedAt != nil:
			if slugExisting, slugErr := txRepo.FindKevikepanByKeuskupanAndSlugIncludeDeleted(ctx, req.KeuskupanID, slug); slugErr == nil && slugExisting.ID != existing.ID {
				return domain.ErrCodeConflict
			} else if slugErr != nil && !ent.IsNotFound(slugErr) {
				return slugErr
			}
			out, findErr = txRepo.ReactivateKevikepan(ctx, existing.ID, in)
			return findErr
		case ent.IsNotFound(findErr):
			if _, slugErr := txRepo.FindKevikepanByKeuskupanAndSlugIncludeDeleted(ctx, req.KeuskupanID, slug); slugErr == nil {
				return domain.ErrCodeConflict
			} else if !ent.IsNotFound(slugErr) {
				return slugErr
			}
			out, findErr = txRepo.CreateKevikepan(ctx, in)
			if findErr != nil && ent.IsConstraintError(findErr) {
				return domain.ErrCodeConflict
			}
			return findErr
		default:
			return findErr
		}
	})
	if err != nil {
		return domain.KevikepanResponse{}, err
	}
	return toKevikepanResponse(out), nil
}

// UpdateKevikepan updates mutable fields of a non-deleted Kevikepan.
func (s *Service) UpdateKevikepan(ctx context.Context, p authx.Principal, id uuid.UUID, req domain.UpdateKevikepanRequest) (domain.KevikepanResponse, error) {
	existing, err := s.repo.FindKevikepanByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.KevikepanResponse{}, domain.ErrKevikepanNotFound
	}
	if err != nil {
		return domain.KevikepanResponse{}, err
	}
	if err := s.requireKeuskupanDirectoryWrite(p, existing.KeuskupanID); err != nil {
		return domain.KevikepanResponse{}, err
	}

	targetKeuskupanID := existing.KeuskupanID
	if req.KeuskupanID != nil && *req.KeuskupanID != existing.KeuskupanID {
		if err := s.requireKeuskupanDirectoryWrite(p, *req.KeuskupanID); err != nil {
			return domain.KevikepanResponse{}, err
		}
		if _, err := s.repo.FindKeuskupanByID(ctx, *req.KeuskupanID); ent.IsNotFound(err) {
			return domain.KevikepanResponse{}, domain.ErrKeuskupanNotFound
		} else if err != nil {
			return domain.KevikepanResponse{}, err
		}
		targetKeuskupanID = *req.KeuskupanID
	}

	targetKode := existing.Kode
	var kodePtr *int
	if req.Kode != nil {
		if *req.Kode <= 0 {
			return domain.KevikepanResponse{}, domain.ValidationError("kode", "INVALID_CODE", "Kode must be a positive integer.")
		}
		targetKode = *req.Kode
		kodePtr = req.Kode
	}

	targetSlug := existing.Slug
	var slugPtr *string
	if req.Slug != nil {
		normSlug, err := normalizeSlug(*req.Slug)
		if err != nil {
			return domain.KevikepanResponse{}, err
		}
		targetSlug = normSlug
		slugPtr = &normSlug
	}

	if targetKeuskupanID != existing.KeuskupanID || targetKode != existing.Kode {
		if conflict, findErr := s.repo.FindKevikepanByKeuskupanAndKodeIncludeDeleted(ctx, targetKeuskupanID, targetKode); findErr == nil && conflict.ID != existing.ID {
			return domain.KevikepanResponse{}, domain.ErrCodeConflict
		} else if findErr != nil && !ent.IsNotFound(findErr) {
			return domain.KevikepanResponse{}, findErr
		}
	}
	if targetKeuskupanID != existing.KeuskupanID || targetSlug != existing.Slug {
		if conflict, findErr := s.repo.FindKevikepanByKeuskupanAndSlugIncludeDeleted(ctx, targetKeuskupanID, targetSlug); findErr == nil && conflict.ID != existing.ID {
			return domain.KevikepanResponse{}, domain.ErrCodeConflict
		} else if findErr != nil && !ent.IsNotFound(findErr) {
			return domain.KevikepanResponse{}, findErr
		}
	}

	var namaPtr *string
	if req.Nama != nil {
		trimmed := strings.TrimSpace(*req.Nama)
		if trimmed == "" {
			return domain.KevikepanResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama cannot be empty.")
		}
		namaPtr = &trimmed
	}

	teleponPtr, err := normalizeOptPhone(req.Telepon)
	if err != nil {
		return domain.KevikepanResponse{}, err
	}

	updated, err := s.repo.UpdateKevikepan(
		ctx,
		id,
		req.KeuskupanID,
		kodePtr,
		slugPtr,
		namaPtr,
		trimOptString(req.Vikep),
		trimOptString(req.Alamat),
		teleponPtr,
		normalizeOptEmail(req.Email),
		req.Active,
	)
	if err != nil {
		if ent.IsConstraintError(err) {
			return domain.KevikepanResponse{}, domain.ErrCodeConflict
		}
		return domain.KevikepanResponse{}, err
	}
	return toKevikepanResponse(updated), nil
}

// DeleteKevikepan soft-deletes a non-deleted Kevikepan if no non-deleted paroki references it.
func (s *Service) DeleteKevikepan(ctx context.Context, p authx.Principal, id uuid.UUID) error {
	existing, err := s.repo.FindKevikepanByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.ErrKevikepanNotFound
	} else if err != nil {
		return err
	}
	if err := s.requireKeuskupanDirectoryWrite(p, existing.KeuskupanID); err != nil {
		return err
	}
	inUse, err := s.repo.HasParokiByKevikepan(ctx, id)
	if err != nil {
		return err
	}
	if inUse {
		return domain.ErrInUse
	}
	if s.klerusInUse != nil {
		inUse, err = s.klerusInUse.IsKevikepanInUseByKlerus(ctx, id)
		if err != nil {
			return err
		}
		if inUse {
			return domain.ErrInUse
		}
	}
	return s.repo.SoftDeleteKevikepan(ctx, id, time.Now().UTC())
}

// SyncKevikepanVikep updates the denormalized vikep display name on Kevikepan.
func (s *Service) SyncKevikepanVikep(ctx context.Context, id uuid.UUID, vikep *string) error {
	return s.repo.SyncKevikepanVikep(ctx, id, trimOptNonEmpty(vikep))
}

func trimOptNonEmpty(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func toKevikepanResponse(k *ent.Kevikepan) domain.KevikepanResponse {
	return domain.KevikepanResponse{
		ID:          k.ID,
		KeuskupanID: k.KeuskupanID,
		Kode:        k.Kode,
		Slug:        k.Slug,
		Nama:        k.Nama,
		Vikep:       k.Vikep,
		Alamat:      k.Alamat,
		Telepon:     k.Telepon,
		Email:       k.Email,
		Active:      k.Active,
		CreatedAt:   k.CreatedAt,
		UpdatedAt:   k.UpdatedAt,
	}
}
