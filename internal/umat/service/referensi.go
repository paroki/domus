package service

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/umat/domain"
	"github.com/paroki/domus/internal/umat/repo"
)

const (
	roleSuperAdmin     = "user:super-admin"
	roleKeuskupanAdmin = "tenant:keuskupan-admin"
)

var referensiCodeRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// SearchReferensi searches global umat referensi entries.
func (s *Service) SearchReferensi(
	ctx context.Context,
	_ authx.Principal,
	req domain.SearchUmatReferensiRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.UmatReferensiResponse, bool, error) {
	var category, code string
	var active *bool
	if req.Filter != nil {
		category = strings.ToLower(strings.TrimSpace(req.Filter.Category))
		if category != "" && !domain.IsAllowedReferensiCategory(category) {
			return nil, false, domain.ValidationError("category", "INVALID_CATEGORY", "Category must be one of the 12 allowed umat referensi categories.")
		}
		code = strings.ToLower(strings.TrimSpace(req.Filter.Code))
		active = req.Filter.Active
	}
	q := strings.TrimSpace(req.Q)

	rows, err := s.repo.ListReferensi(ctx, q, category, code, active)
	if err != nil {
		return nil, false, err
	}

	filtered := rows
	if cursorCreatedAt != nil && cursorID != nil {
		filtered = make([]*ent.UmatReferensi, 0, len(rows))
		for _, row := range rows {
			if row.CreatedAt.Before(*cursorCreatedAt) ||
				(row.CreatedAt.Equal(*cursorCreatedAt) && row.ID.String() < cursorID.String()) {
				filtered = append(filtered, row)
			}
		}
	}

	hasMore := len(filtered) > limit
	if hasMore {
		filtered = filtered[:limit]
	}
	items := make([]domain.UmatReferensiResponse, 0, len(filtered))
	for _, row := range filtered {
		items = append(items, toReferensiResponse(row))
	}
	return items, hasMore, nil
}

// HasActiveReferensi reports whether code exists and is active in category.
func (s *Service) HasActiveReferensi(ctx context.Context, category, code string) (bool, error) {
	cat := strings.ToLower(strings.TrimSpace(category))
	c := strings.ToLower(strings.TrimSpace(code))
	if cat == "" || c == "" {
		return false, nil
	}
	return s.repo.HasActiveReferensi(ctx, cat, c)
}

// GetReferensi returns a non-deleted global UmatReferensi.
func (s *Service) GetReferensi(ctx context.Context, _ authx.Principal, id uuid.UUID) (domain.UmatReferensiResponse, error) {
	row, err := s.repo.FindReferensiByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.UmatReferensiResponse{}, domain.ErrReferensiNotFound
	}
	if err != nil {
		return domain.UmatReferensiResponse{}, err
	}
	return toReferensiResponse(row), nil
}

// CreateReferensi creates a global UmatReferensi, reactivating soft-deleted matches.
func (s *Service) CreateReferensi(ctx context.Context, p authx.Principal, req domain.CreateUmatReferensiRequest) (domain.UmatReferensiResponse, error) {
	if err := s.authorizeReferensiWrite(ctx, p); err != nil {
		return domain.UmatReferensiResponse{}, err
	}

	category, err := normalizeReferensiCategory(req.Category)
	if err != nil {
		return domain.UmatReferensiResponse{}, err
	}
	code, err := normalizeReferensiCode(req.Code)
	if err != nil {
		return domain.UmatReferensiResponse{}, err
	}
	label := strings.TrimSpace(req.Label)
	if label == "" {
		return domain.UmatReferensiResponse{}, domain.ValidationError("label", "REQUIRED", "Label cannot be empty.")
	}

	in := repo.UmatReferensiInput{
		Category:  category,
		Code:      code,
		Label:     label,
		SortOrder: req.SortOrder,
	}

	var out *ent.UmatReferensi
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		existing, findErr := txRepo.FindReferensiByKeyIncludeDeleted(ctx, category, code)
		switch {
		case findErr == nil && existing.DeletedAt == nil:
			return domain.ErrReferensiConflict
		case findErr == nil && existing.DeletedAt != nil:
			out, findErr = txRepo.ReactivateReferensi(ctx, existing.ID, in)
			return findErr
		case ent.IsNotFound(findErr):
			out, findErr = txRepo.CreateReferensi(ctx, in)
			if findErr != nil && ent.IsConstraintError(findErr) {
				return domain.ErrReferensiConflict
			}
			return findErr
		default:
			return findErr
		}
	})
	if err != nil {
		return domain.UmatReferensiResponse{}, err
	}
	return toReferensiResponse(out), nil
}

// UpdateReferensi updates a global UmatReferensi.
func (s *Service) UpdateReferensi(ctx context.Context, p authx.Principal, id uuid.UUID, req domain.UpdateUmatReferensiRequest) (domain.UmatReferensiResponse, error) {
	if err := s.authorizeReferensiWrite(ctx, p); err != nil {
		return domain.UmatReferensiResponse{}, err
	}
	existing, err := s.repo.FindReferensiByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.UmatReferensiResponse{}, domain.ErrReferensiNotFound
	}
	if err != nil {
		return domain.UmatReferensiResponse{}, err
	}

	targetCat := existing.Category
	var catPtr *string
	if req.Category != nil {
		normCat, err := normalizeReferensiCategory(*req.Category)
		if err != nil {
			return domain.UmatReferensiResponse{}, err
		}
		targetCat = normCat
		catPtr = &normCat
	}
	targetCode := existing.Code
	var codePtr *string
	if req.Code != nil {
		normCode, err := normalizeReferensiCode(*req.Code)
		if err != nil {
			return domain.UmatReferensiResponse{}, err
		}
		targetCode = normCode
		codePtr = &normCode
	}
	if targetCat != existing.Category || targetCode != existing.Code {
		if _, findErr := s.repo.FindReferensiByKeyIncludeDeleted(ctx, targetCat, targetCode); findErr == nil {
			return domain.UmatReferensiResponse{}, domain.ErrReferensiConflict
		} else if !ent.IsNotFound(findErr) {
			return domain.UmatReferensiResponse{}, findErr
		}
	}

	var labelPtr *string
	if req.Label != nil {
		trimmed := strings.TrimSpace(*req.Label)
		if trimmed == "" {
			return domain.UmatReferensiResponse{}, domain.ValidationError("label", "REQUIRED", "Label cannot be empty.")
		}
		labelPtr = &trimmed
	}

	updated, err := s.repo.UpdateReferensi(ctx, id, catPtr, codePtr, labelPtr, req.SortOrder, req.Active)
	if err != nil {
		if ent.IsConstraintError(err) {
			return domain.UmatReferensiResponse{}, domain.ErrReferensiConflict
		}
		return domain.UmatReferensiResponse{}, err
	}
	return toReferensiResponse(updated), nil
}

// DeleteReferensi soft-deletes a global UmatReferensi if not in use.
func (s *Service) DeleteReferensi(ctx context.Context, p authx.Principal, id uuid.UUID) error {
	if err := s.authorizeReferensiWrite(ctx, p); err != nil {
		return err
	}
	existing, err := s.repo.FindReferensiByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.ErrReferensiNotFound
	}
	if err != nil {
		return err
	}
	inUse, err := s.repo.IsReferensiCodeInUse(ctx, existing.Category, existing.Code)
	if err != nil {
		return err
	}
	if inUse {
		return domain.ErrInUse
	}
	return s.repo.SoftDeleteReferensi(ctx, id, time.Now().UTC())
}

func (s *Service) authorizeReferensiWrite(ctx context.Context, p authx.Principal) error {
	if s.isSuperAdmin(p) {
		return nil
	}
	ok, err := s.isAnyKeuskupanAdmin(ctx, p)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrForbidden
	}
	return nil
}

func (s *Service) isSuperAdmin(p authx.Principal) bool {
	if s.enforcer == nil || p.UserID == uuid.Nil {
		return false
	}
	ok, err := s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleSuperAdmin, authz.DomainGlobal)
	return err == nil && ok
}

func (s *Service) isAnyKeuskupanAdmin(_ context.Context, p authx.Principal) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInAnyDomain(authz.UserSubject(p.UserID), roleKeuskupanAdmin)
}

func normalizeReferensiCategory(raw string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if !domain.IsAllowedReferensiCategory(norm) {
		return "", domain.ValidationError("category", "INVALID_CATEGORY", "Category must be one of the 12 allowed umat referensi categories.")
	}
	return norm, nil
}

func normalizeReferensiCode(raw string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if !referensiCodeRe.MatchString(norm) {
		return "", domain.ValidationError("code", "INVALID_CODE", "Code must be 1-64 lowercase alphanumeric characters, hyphens, or underscores.")
	}
	return norm, nil
}

func toReferensiResponse(r *ent.UmatReferensi) domain.UmatReferensiResponse {
	return domain.UmatReferensiResponse{
		ID:        r.ID,
		Category:  r.Category,
		Code:      r.Code,
		Label:     r.Label,
		SortOrder: r.SortOrder,
		Active:    r.Active,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}
