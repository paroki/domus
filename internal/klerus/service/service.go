package service

import (
	"context"
	"log/slog"
	"net/mail"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/klerus/domain"
	"github.com/paroki/domus/internal/klerus/repo"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/ref"
)

const (
	roleSuperAdmin     = "user:super-admin"
	roleKeuskupanAdmin = "tenant:keuskupan-admin"
	roleParokiAdmin    = "tenant:paroki-admin"
)

var (
	codeRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)
	nonSlugRe = regexp.MustCompile(`[^a-z0-9_-]+`)
	e164Re    = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)
)

// RefPort defines cross-feature reference lookups and leader write-through sync operations.
type RefPort interface {
	GetKeuskupan(ctx context.Context, id uuid.UUID) (*ref.Keuskupan, error)
	GetKevikepan(ctx context.Context, id uuid.UUID) (*ref.Kevikepan, error)
	GetParoki(ctx context.Context, id uuid.UUID) (*ref.Paroki, error)
	HasActiveLookup(ctx context.Context, parokiID uuid.UUID, category, code string) (bool, error)
	SyncKeuskupanUskup(ctx context.Context, id uuid.UUID, uskup *string) error
	SyncKevikepanVikep(ctx context.Context, id uuid.UUID, vikep *string) error
	SyncParokiPastor(ctx context.Context, id uuid.UUID, pastor *string) error
}

// Service implements business logic for klerus profiles and assignments.
type Service struct {
	repo     *repo.Repository
	enforcer *authz.Enforcer
	ref      RefPort
}

// New constructs a klerus Service.
func New(r *repo.Repository, enforcer *authz.Enforcer, refPort RefPort) *Service {
	return &Service{
		repo:     r,
		enforcer: enforcer,
		ref:      refPort,
	}
}

// SearchKlerus searches klerus profiles with keyset cursor pagination.
func (s *Service) SearchKlerus(
	ctx context.Context,
	req domain.SearchKlerusRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.KlerusResponse, bool, error) {
	rows, err := s.repo.SearchKlerus(ctx, req, cursorCreatedAt, cursorID, limit)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]domain.KlerusResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toKlerusResponse(row))
	}
	return items, hasMore, nil
}

// GetKlerus returns a single non-deleted Klerus with its assignments.
func (s *Service) GetKlerus(ctx context.Context, id uuid.UUID) (domain.KlerusResponse, error) {
	row, err := s.repo.FindKlerusByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.KlerusResponse{}, domain.ErrKlerusNotFound
	}
	if err != nil {
		return domain.KlerusResponse{}, err
	}
	return toKlerusResponse(row), nil
}

// CreateKlerus creates a new Klerus profile.
func (s *Service) CreateKlerus(ctx context.Context, p authx.Principal, req domain.CreateKlerusRequest) (domain.KlerusResponse, error) {
	if err := s.requireKlerusProfileWrite(p, req.KeuskupanID); err != nil {
		return domain.KlerusResponse{}, err
	}

	nama := strings.TrimSpace(req.Nama)
	if nama == "" {
		return domain.KlerusResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama is required.")
	}
	if len([]rune(nama)) > 200 {
		return domain.KlerusResponse{}, domain.ValidationError("nama", "MAX_LENGTH", "Nama must be at most 200 characters.")
	}
	if err := validateEnum("tahbisan", req.Tahbisan, domain.TahbisanDiakon, domain.TahbisanImam, domain.TahbisanUskup); err != nil {
		return domain.KlerusResponse{}, err
	}
	if err := validateEnum("jenis", req.Jenis, domain.JenisDiosesan, domain.JenisReligius); err != nil {
		return domain.KlerusResponse{}, err
	}

	if req.KeuskupanID != nil && *req.KeuskupanID != uuid.Nil && s.ref != nil {
		if _, err := s.ref.GetKeuskupan(ctx, *req.KeuskupanID); err != nil {
			if ent.IsNotFound(err) {
				return domain.KlerusResponse{}, domain.ValidationError("keuskupanId", "INVALID_KEUSKUPAN", "Keuskupan not found.")
			}
			return domain.KlerusResponse{}, err
		}
	}

	kongregasi, err := s.normalizeAndValidateKongregasi(ctx, req.Jenis, req.Kongregasi)
	if err != nil {
		return domain.KlerusResponse{}, err
	}

	telepon, err := normalizePhonePtr(req.Telepon)
	if err != nil {
		return domain.KlerusResponse{}, err
	}
	email, err := normalizeEmailPtr(req.Email)
	if err != nil {
		return domain.KlerusResponse{}, err
	}

	status := domain.StatusAktif
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		status = strings.TrimSpace(*req.Status)
		if err := validateEnum("status", status, domain.StatusAktif, domain.StatusCutiStudi, domain.StatusEmeritus, domain.StatusWafat, domain.StatusNonaktif); err != nil {
			return domain.KlerusResponse{}, err
		}
	}

	var kode string
	if req.Kode != nil && strings.TrimSpace(*req.Kode) != "" {
		kode, err = normalizeKode(*req.Kode)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
		exists, err := s.repo.KodeExistsActive(ctx, kode, nil)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
		if exists {
			return domain.KlerusResponse{}, domain.ErrKlerusCodeConflict
		}
	} else {
		kode, err = s.generateUniqueKode(ctx, nama)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
	}

	if req.UserID != nil && *req.UserID != uuid.Nil {
		linked, err := s.repo.UserLinkedActive(ctx, *req.UserID, nil)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
		if linked {
			return domain.KlerusResponse{}, domain.ErrKlerusUserAlreadyLinked
		}
	}

	tglLahir, err := normalizeDatePtr(req.TanggalLahir, "tanggalLahir")
	if err != nil {
		return domain.KlerusResponse{}, err
	}
	tglTahbisan, err := normalizeDatePtr(req.TanggalTahbisan, "tanggalTahbisan")
	if err != nil {
		return domain.KlerusResponse{}, err
	}

	created, err := s.repo.CreateKlerus(ctx, repo.KlerusInput{
		Kode:            kode,
		Nama:            nama,
		Tahbisan:        req.Tahbisan,
		Jenis:           req.Jenis,
		Kongregasi:      kongregasi,
		KeuskupanID:     cleanUUIDPtr(req.KeuskupanID),
		UserID:          cleanUUIDPtr(req.UserID),
		TempatLahir:     trimOptNonEmpty(req.TempatLahir),
		TanggalLahir:    tglLahir,
		TanggalTahbisan: tglTahbisan,
		Telepon:         telepon,
		Email:           email,
		FotoURL:         trimOptNonEmpty(req.FotoURL),
		Status:          status,
		Catatan:         trimOptNonEmpty(req.Catatan),
	})
	if err != nil {
		if ent.IsConstraintError(err) {
			return domain.KlerusResponse{}, mapKlerusConstraintError(err)
		}
		return domain.KlerusResponse{}, err
	}
	return s.GetKlerus(ctx, created.ID)
}

// UpdateKlerus updates a Klerus profile and syncs downstream references.
func (s *Service) UpdateKlerus(ctx context.Context, p authx.Principal, id uuid.UUID, req domain.UpdateKlerusRequest) (domain.KlerusResponse, error) {
	existing, err := s.repo.FindKlerusByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.KlerusResponse{}, domain.ErrKlerusNotFound
	}
	if err != nil {
		return domain.KlerusResponse{}, err
	}

	if err := s.requireKlerusProfileWrite(p, existing.KeuskupanID); err != nil {
		return domain.KlerusResponse{}, err
	}
	if req.KeuskupanID != nil {
		if *req.KeuskupanID == uuid.Nil {
			if !s.isSuperAdmin(p) {
				return domain.KlerusResponse{}, domain.ErrKlerusForbidden
			}
		} else {
			if err := s.requireKlerusProfileWrite(p, req.KeuskupanID); err != nil {
				return domain.KlerusResponse{}, err
			}
			if s.ref != nil {
				if _, err := s.ref.GetKeuskupan(ctx, *req.KeuskupanID); err != nil {
					if ent.IsNotFound(err) {
						return domain.KlerusResponse{}, domain.ValidationError("keuskupanId", "INVALID_KEUSKUPAN", "Keuskupan not found.")
					}
					return domain.KlerusResponse{}, err
				}
			}
		}
	}

	tglLahir, err := normalizeDatePtrForUpdate(req.TanggalLahir, "tanggalLahir")
	if err != nil {
		return domain.KlerusResponse{}, err
	}
	tglTahbisan, err := normalizeDatePtrForUpdate(req.TanggalTahbisan, "tanggalTahbisan")
	if err != nil {
		return domain.KlerusResponse{}, err
	}

	upd := repo.KlerusUpdateInput{
		KeuskupanID:     req.KeuskupanID,
		UserID:          req.UserID,
		TempatLahir:     trimOpt(req.TempatLahir),
		TanggalLahir:    tglLahir,
		TanggalTahbisan: tglTahbisan,
		FotoURL:         trimOpt(req.FotoURL),
		Status:          req.Status,
		Catatan:         trimOpt(req.Catatan),
	}

	if req.Kode != nil {
		kode, err := normalizeKode(*req.Kode)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
		exists, err := s.repo.KodeExistsActive(ctx, kode, &id)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
		if exists {
			return domain.KlerusResponse{}, domain.ErrKlerusCodeConflict
		}
		upd.Kode = &kode
	}

	if req.Nama != nil {
		nama := strings.TrimSpace(*req.Nama)
		if nama == "" {
			return domain.KlerusResponse{}, domain.ValidationError("nama", "REQUIRED", "Nama cannot be empty.")
		}
		if len([]rune(nama)) > 200 {
			return domain.KlerusResponse{}, domain.ValidationError("nama", "MAX_LENGTH", "Nama must be at most 200 characters.")
		}
		upd.Nama = &nama
	}
	if req.Tahbisan != nil {
		if err := validateEnum("tahbisan", *req.Tahbisan, domain.TahbisanDiakon, domain.TahbisanImam, domain.TahbisanUskup); err != nil {
			return domain.KlerusResponse{}, err
		}
		upd.Tahbisan = req.Tahbisan
	}

	targetJenis := string(existing.Jenis)
	if req.Jenis != nil {
		if err := validateEnum("jenis", *req.Jenis, domain.JenisDiosesan, domain.JenisReligius); err != nil {
			return domain.KlerusResponse{}, err
		}
		targetJenis = *req.Jenis
		upd.Jenis = req.Jenis
	}
	if req.Status != nil {
		if err := validateEnum("status", *req.Status, domain.StatusAktif, domain.StatusCutiStudi, domain.StatusEmeritus, domain.StatusWafat, domain.StatusNonaktif); err != nil {
			return domain.KlerusResponse{}, err
		}
	}

	targetKongregasi := existing.Kongregasi
	if req.Kongregasi != nil {
		targetKongregasi = req.Kongregasi
	}
	if req.Jenis != nil || req.Kongregasi != nil {
		normKong, err := s.normalizeAndValidateKongregasi(ctx, targetJenis, targetKongregasi)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
		if normKong == nil {
			upd.ClearKongregasi = true
		} else {
			upd.Kongregasi = normKong
		}
	}

	if req.Telepon != nil {
		tel, err := normalizePhonePtr(req.Telepon)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
		if tel == nil {
			empty := ""
			upd.Telepon = &empty
		} else {
			upd.Telepon = tel
		}
	}
	if req.Email != nil {
		em, err := normalizeEmailPtr(req.Email)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
		if em == nil {
			empty := ""
			upd.Email = &empty
		} else {
			upd.Email = em
		}
	}

	if req.UserID != nil && *req.UserID != uuid.Nil {
		linked, err := s.repo.UserLinkedActive(ctx, *req.UserID, &id)
		if err != nil {
			return domain.KlerusResponse{}, err
		}
		if linked {
			return domain.KlerusResponse{}, domain.ErrKlerusUserAlreadyLinked
		}
	}

	var closedAssignments []*ent.KlerusPenugasan
	closeAssignments := req.Status != nil && (*req.Status == domain.StatusWafat || *req.Status == domain.StatusEmeritus)

	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if _, err := txRepo.UpdateKlerus(ctx, id, upd); err != nil {
			return err
		}
		if closeAssignments {
			closed, err := txRepo.CloseActiveAssignmentsByKlerus(ctx, id, time.Now().UTC().Format("2006-01-02"))
			if err != nil {
				return err
			}
			closedAssignments = closed
		}
		return nil
	})
	if err != nil {
		if ent.IsConstraintError(err) {
			return domain.KlerusResponse{}, mapKlerusConstraintError(err)
		}
		return domain.KlerusResponse{}, err
	}

	// Sync ref for any closed single-leader assignments, or active single-leader assignments if display name changed.
	for _, a := range closedAssignments {
		if unitID := unitIDFromPenugasan(a); unitID != uuid.Nil && domain.IsSingleLeaderJabatan(string(a.ScopeType), string(a.Jabatan)) {
			if err := s.syncUnitLeader(ctx, string(a.ScopeType), unitID); err != nil {
				slog.WarnContext(ctx, "klerus: ref leader sync failed after commit", "scopeType", a.ScopeType, "unitId", unitID, "err", err)
			}
		}
	}
	if req.Nama != nil || req.Tahbisan != nil || req.Jenis != nil || req.Kongregasi != nil {
		activeAssignments, err := s.repo.ListActivePenugasanByKlerus(ctx, id)
		if err != nil {
			slog.WarnContext(ctx, "klerus: list active assignments for ref sync failed", "klerusId", id, "err", err)
		} else {
			for _, a := range activeAssignments {
				if unitID := unitIDFromPenugasan(a); unitID != uuid.Nil && domain.IsSingleLeaderJabatan(string(a.ScopeType), string(a.Jabatan)) {
					if err := s.syncUnitLeader(ctx, string(a.ScopeType), unitID); err != nil {
						slog.WarnContext(ctx, "klerus: ref leader sync failed after commit", "scopeType", a.ScopeType, "unitId", unitID, "err", err)
					}
				}
			}
		}
	}

	return s.GetKlerus(ctx, id)
}

// DeleteKlerus soft-deletes a Klerus if it has no active assignments.
func (s *Service) DeleteKlerus(ctx context.Context, p authx.Principal, id uuid.UUID) error {
	existing, err := s.repo.FindKlerusByID(ctx, id)
	if ent.IsNotFound(err) {
		return domain.ErrKlerusNotFound
	}
	if err != nil {
		return err
	}
	if err := s.requireKlerusProfileWrite(p, existing.KeuskupanID); err != nil {
		return err
	}
	hasActive, err := s.repo.HasActivePenugasan(ctx, id)
	if err != nil {
		return err
	}
	if hasActive {
		return domain.ErrKlerusInUse
	}
	return s.repo.SoftDeleteKlerus(ctx, id, time.Now().UTC())
}

// SearchPenugasan searches klerus assignments with keyset cursor pagination.
func (s *Service) SearchPenugasan(
	ctx context.Context,
	req domain.SearchKlerusPenugasanRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.KlerusPenugasanResponse, bool, error) {
	rows, err := s.repo.SearchPenugasan(ctx, req, cursorCreatedAt, cursorID, limit)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]domain.KlerusPenugasanResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toPenugasanResponse(row))
	}
	return items, hasMore, nil
}

// CreatePenugasan creates a new assignment for a klerus, auto-rotating single-leader positions.
func (s *Service) CreatePenugasan(
	ctx context.Context,
	p authx.Principal,
	klerusID uuid.UUID,
	req domain.CreateKlerusPenugasanRequest,
) (domain.KlerusPenugasanResponse, error) {
	k, err := s.repo.FindKlerusByID(ctx, klerusID)
	if ent.IsNotFound(err) {
		return domain.KlerusPenugasanResponse{}, domain.ErrKlerusNotFound
	} else if err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}

	if !domain.IsValidScopeJabatan(req.ScopeType, req.Jabatan) {
		return domain.KlerusPenugasanResponse{}, domain.ValidationError("jabatan", "INVALID_SCOPE_JABATAN", "Jabatan is not valid for the selected scopeType.")
	}
	tglMulai, err := normalizeRequiredDate(req.TanggalMulai, "tanggalMulai")
	if err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}
	tglSelesai, err := normalizeDatePtr(req.TanggalSelesai, "tanggalSelesai")
	if err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}
	if tglSelesai != nil && *tglSelesai < tglMulai {
		return domain.KlerusPenugasanResponse{}, domain.ValidationError("tanggalSelesai", "INVALID_DATE_RANGE", "tanggalSelesai cannot be before tanggalMulai.")
	}

	keuskupanID, kevikepanID, parokiID, unitID, err := s.resolveAndValidateUnit(ctx, req.ScopeType, req.KeuskupanID, req.KevikepanID, req.ParokiID)
	if err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}

	if err := s.requirePenugasanWrite(p, req.ScopeType, keuskupanID, parokiID); err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}

	active := true
	if req.Active != nil {
		active = *req.Active
	}
	if active && isInactiveKlerusStatus(string(k.Status)) {
		return domain.KlerusPenugasanResponse{}, domain.ValidationError("active", "KLERUS_INACTIVE", "Cannot activate assignment for wafat, emeritus, or nonaktif klerus.")
	}

	var created *ent.KlerusPenugasan
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if active && domain.IsSingleLeaderJabatan(req.ScopeType, req.Jabatan) {
			if err := txRepo.ClosePreviousSingleLeader(ctx, req.ScopeType, unitID, nil, tglMulai); err != nil {
				return err
			}
		}
		var createErr error
		created, createErr = txRepo.CreatePenugasan(ctx, repo.PenugasanInput{
			KlerusID:          klerusID,
			ScopeType:         req.ScopeType,
			KeuskupanID:       keuskupanID,
			KevikepanID:       kevikepanID,
			ParokiID:          parokiID,
			Jabatan:           req.Jabatan,
			KeteranganJabatan: trimOptNonEmpty(req.KeteranganJabatan),
			NomorSK:           trimOptNonEmpty(req.NomorSK),
			TanggalMulai:      tglMulai,
			TanggalSelesai:    tglSelesai,
			Active:            active,
			Catatan:           trimOptNonEmpty(req.Catatan),
		})
		return createErr
	})
	if err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}

	if domain.IsSingleLeaderJabatan(req.ScopeType, req.Jabatan) {
		if err := s.syncUnitLeader(ctx, req.ScopeType, unitID); err != nil {
			slog.WarnContext(ctx, "klerus: ref leader sync failed after commit", "scopeType", req.ScopeType, "unitId", unitID, "err", err)
		}
	}

	return toPenugasanResponse(created), nil
}

// UpdatePenugasan updates an existing assignment and auto-rotates/syncs single-leader positions.
func (s *Service) UpdatePenugasan(
	ctx context.Context,
	p authx.Principal,
	klerusID, penugasanID uuid.UUID,
	req domain.UpdateKlerusPenugasanRequest,
) (domain.KlerusPenugasanResponse, error) {
	existing, err := s.repo.FindPenugasanByID(ctx, klerusID, penugasanID)
	if ent.IsNotFound(err) {
		return domain.KlerusPenugasanResponse{}, domain.ErrKlerusPenugasanNotFound
	}
	if err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}

	if err := s.requirePenugasanWrite(p, string(existing.ScopeType), existing.KeuskupanID, existing.ParokiID); err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}

	targetScope := string(existing.ScopeType)
	if req.ScopeType != nil {
		targetScope = *req.ScopeType
	}
	targetJabatan := string(existing.Jabatan)
	if req.Jabatan != nil {
		targetJabatan = *req.Jabatan
	}
	if !domain.IsValidScopeJabatan(targetScope, targetJabatan) {
		return domain.KlerusPenugasanResponse{}, domain.ValidationError("jabatan", "INVALID_SCOPE_JABATAN", "Jabatan is not valid for the selected scopeType.")
	}

	targetMulai := existing.TanggalMulai
	var updMulai *string
	if req.TanggalMulai != nil {
		norm, err := normalizeRequiredDate(*req.TanggalMulai, "tanggalMulai")
		if err != nil {
			return domain.KlerusPenugasanResponse{}, err
		}
		targetMulai = norm
		updMulai = &norm
	}
	targetSelesai := existing.TanggalSelesai
	var updSelesai *string
	clearSelesai := false
	if req.TanggalSelesai != nil {
		norm, err := normalizeDatePtr(req.TanggalSelesai, "tanggalSelesai")
		if err != nil {
			return domain.KlerusPenugasanResponse{}, err
		}
		targetSelesai = norm
		if norm == nil {
			clearSelesai = true
		} else {
			updSelesai = norm
		}
	}
	if targetSelesai != nil && *targetSelesai < targetMulai {
		return domain.KlerusPenugasanResponse{}, domain.ValidationError("tanggalSelesai", "INVALID_DATE_RANGE", "tanggalSelesai cannot be before tanggalMulai.")
	}

	inKeuskupanID := existing.KeuskupanID
	if req.KeuskupanID != nil {
		inKeuskupanID = req.KeuskupanID
	}
	inKevikepanID := existing.KevikepanID
	if req.KevikepanID != nil {
		inKevikepanID = req.KevikepanID
	}
	inParokiID := existing.ParokiID
	if req.ParokiID != nil {
		inParokiID = req.ParokiID
	}

	keuskupanID, kevikepanID, parokiID, unitID, err := s.resolveAndValidateUnit(ctx, targetScope, inKeuskupanID, inKevikepanID, inParokiID)
	if err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}
	if err := s.requirePenugasanWrite(p, targetScope, keuskupanID, parokiID); err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}

	targetActive := existing.Active
	if req.Active != nil {
		targetActive = *req.Active
	}
	if targetActive {
		k, err := s.repo.FindKlerusByID(ctx, klerusID)
		if ent.IsNotFound(err) {
			return domain.KlerusPenugasanResponse{}, domain.ErrKlerusNotFound
		}
		if err != nil {
			return domain.KlerusPenugasanResponse{}, err
		}
		if isInactiveKlerusStatus(string(k.Status)) {
			return domain.KlerusPenugasanResponse{}, domain.ValidationError("active", "KLERUS_INACTIVE", "Cannot activate assignment for wafat, emeritus, or nonaktif klerus.")
		}
	}

	upd := repo.PenugasanUpdateInput{
		ScopeType:           req.ScopeType,
		KeuskupanID:         keuskupanID,
		ClearKeuskupanID:    keuskupanID == nil,
		KevikepanID:         kevikepanID,
		ClearKevikepanID:    kevikepanID == nil,
		ParokiID:            parokiID,
		ClearParokiID:       parokiID == nil,
		Jabatan:             req.Jabatan,
		KeteranganJabatan:   trimOpt(req.KeteranganJabatan),
		NomorSK:             trimOpt(req.NomorSK),
		TanggalMulai:        updMulai,
		TanggalSelesai:      updSelesai,
		ClearTanggalSelesai: clearSelesai || (req.Active != nil && *req.Active && req.TanggalSelesai == nil),
		Active:              req.Active,
		Catatan:             trimOpt(req.Catatan),
	}

	var updated *ent.KlerusPenugasan
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if targetActive && domain.IsSingleLeaderJabatan(targetScope, targetJabatan) {
			if err := txRepo.ClosePreviousSingleLeader(ctx, targetScope, unitID, &penugasanID, targetMulai); err != nil {
				return err
			}
		}
		var updErr error
		updated, updErr = txRepo.UpdatePenugasan(ctx, penugasanID, upd)
		return updErr
	})
	if err != nil {
		return domain.KlerusPenugasanResponse{}, err
	}

	oldUnitID := unitIDFromPenugasan(existing)
	if domain.IsSingleLeaderJabatan(string(existing.ScopeType), string(existing.Jabatan)) && oldUnitID != uuid.Nil {
		if err := s.syncUnitLeader(ctx, string(existing.ScopeType), oldUnitID); err != nil {
			slog.WarnContext(ctx, "klerus: ref leader sync failed after commit", "scopeType", existing.ScopeType, "unitId", oldUnitID, "err", err)
		}
	}
	if domain.IsSingleLeaderJabatan(targetScope, targetJabatan) && (oldUnitID != unitID || string(existing.ScopeType) != targetScope || !domain.IsSingleLeaderJabatan(string(existing.ScopeType), string(existing.Jabatan))) {
		if err := s.syncUnitLeader(ctx, targetScope, unitID); err != nil {
			slog.WarnContext(ctx, "klerus: ref leader sync failed after commit", "scopeType", targetScope, "unitId", unitID, "err", err)
		}
	}

	return toPenugasanResponse(updated), nil
}

// DeletePenugasan hard-deletes an assignment and syncs ref if it was a single-leader position.
func (s *Service) DeletePenugasan(ctx context.Context, p authx.Principal, klerusID, penugasanID uuid.UUID) error {
	existing, err := s.repo.FindPenugasanByID(ctx, klerusID, penugasanID)
	if ent.IsNotFound(err) {
		return domain.ErrKlerusPenugasanNotFound
	}
	if err != nil {
		return err
	}
	if err := s.requirePenugasanWrite(p, string(existing.ScopeType), existing.KeuskupanID, existing.ParokiID); err != nil {
		return err
	}
	if err := s.repo.DeletePenugasan(ctx, penugasanID); err != nil {
		return err
	}
	if unitID := unitIDFromPenugasan(existing); unitID != uuid.Nil && domain.IsSingleLeaderJabatan(string(existing.ScopeType), string(existing.Jabatan)) {
		if err := s.syncUnitLeader(ctx, string(existing.ScopeType), unitID); err != nil {
			slog.WarnContext(ctx, "klerus: ref leader sync failed after commit", "scopeType", existing.ScopeType, "unitId", unitID, "err", err)
		}
	}
	return nil
}

// IsKeuskupanInUseByKlerus reports whether keuskupanID is referenced by any non-deleted klerus or assignment.
func (s *Service) IsKeuskupanInUseByKlerus(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return s.repo.IsKeuskupanInUse(ctx, keuskupanID)
}

// IsKevikepanInUseByKlerus reports whether kevikepanID is referenced by any non-deleted klerus assignment.
func (s *Service) IsKevikepanInUseByKlerus(ctx context.Context, kevikepanID uuid.UUID) (bool, error) {
	return s.repo.IsKevikepanInUse(ctx, kevikepanID)
}

// IsParokiInUseByKlerus reports whether parokiID is referenced by any non-deleted klerus assignment.
func (s *Service) IsParokiInUseByKlerus(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	return s.repo.IsParokiInUse(ctx, parokiID)
}

// IsKongregasiInUseByKlerus reports whether kongregasi code is referenced by any non-deleted klerus.
func (s *Service) IsKongregasiInUseByKlerus(ctx context.Context, code string) (bool, error) {
	return s.repo.IsKongregasiInUse(ctx, code)
}

func (s *Service) isSuperAdmin(p authx.Principal) bool {
	if slices.Contains(p.Roles, roleSuperAdmin) {
		return true
	}
	if s.enforcer == nil || p.UserID == uuid.Nil {
		return false
	}
	has, err := s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleSuperAdmin, authz.DomainGlobal)
	return err == nil && has
}

func (s *Service) isKeuskupanAdmin(p authx.Principal, keuskupanID uuid.UUID) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || keuskupanID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleKeuskupanAdmin, authz.KeuskupanDomain(keuskupanID))
}

func (s *Service) isParokiAdmin(p authx.Principal, parokiID uuid.UUID) (bool, error) {
	if s.enforcer == nil || p.UserID == uuid.Nil || parokiID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleParokiAdmin, authz.ParokiDomain(parokiID))
}

func (s *Service) requireKlerusProfileWrite(p authx.Principal, keuskupanID *uuid.UUID) error {
	if s.isSuperAdmin(p) {
		return nil
	}
	if keuskupanID != nil && *keuskupanID != uuid.Nil {
		ok, err := s.isKeuskupanAdmin(p, *keuskupanID)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	return domain.ErrKlerusForbidden
}

func (s *Service) requirePenugasanWrite(p authx.Principal, scopeType string, keuskupanID, parokiID *uuid.UUID) error {
	if s.isSuperAdmin(p) {
		return nil
	}
	if keuskupanID != nil && *keuskupanID != uuid.Nil {
		ok, err := s.isKeuskupanAdmin(p, *keuskupanID)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	if scopeType == domain.ScopeParoki && parokiID != nil && *parokiID != uuid.Nil {
		ok, err := s.isParokiAdmin(p, *parokiID)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	return domain.ErrKlerusForbidden
}

func (s *Service) resolveAndValidateUnit(
	ctx context.Context,
	scopeType string,
	inKeuskupanID, inKevikepanID, inParokiID *uuid.UUID,
) (keuskupanID, kevikepanID, parokiID *uuid.UUID, unitID uuid.UUID, err error) {
	switch scopeType {
	case domain.ScopeKeuskupan:
		if inKeuskupanID == nil || *inKeuskupanID == uuid.Nil {
			return nil, nil, nil, uuid.Nil, domain.ValidationError("keuskupanId", "REQUIRED", "keuskupanId is required for keuskupan scope.")
		}
		if s.ref != nil {
			if _, err := s.ref.GetKeuskupan(ctx, *inKeuskupanID); err != nil {
				if ent.IsNotFound(err) {
					return nil, nil, nil, uuid.Nil, domain.ValidationError("keuskupanId", "INVALID_KEUSKUPAN", "Keuskupan not found.")
				}
				return nil, nil, nil, uuid.Nil, err
			}
		}
		id := *inKeuskupanID
		return &id, nil, nil, id, nil

	case domain.ScopeKevikepan:
		if inKevikepanID == nil || *inKevikepanID == uuid.Nil {
			return nil, nil, nil, uuid.Nil, domain.ValidationError("kevikepanId", "REQUIRED", "kevikepanId is required for kevikepan scope.")
		}
		var resolvedKeuskupanID *uuid.UUID
		if s.ref != nil {
			kev, err := s.ref.GetKevikepan(ctx, *inKevikepanID)
			if err != nil {
				if ent.IsNotFound(err) {
					return nil, nil, nil, uuid.Nil, domain.ValidationError("kevikepanId", "INVALID_KEVIKEPAN", "Kevikepan not found.")
				}
				return nil, nil, nil, uuid.Nil, err
			}
			kID := kev.KeuskupanID
			resolvedKeuskupanID = &kID
		} else if inKeuskupanID != nil && *inKeuskupanID != uuid.Nil {
			kID := *inKeuskupanID
			resolvedKeuskupanID = &kID
		}
		id := *inKevikepanID
		return resolvedKeuskupanID, &id, nil, id, nil

	case domain.ScopeParoki:
		if inParokiID == nil || *inParokiID == uuid.Nil {
			return nil, nil, nil, uuid.Nil, domain.ValidationError("parokiId", "REQUIRED", "parokiId is required for paroki scope.")
		}
		var resolvedKeuskupanID, resolvedKevikepanID *uuid.UUID
		if s.ref != nil {
			par, err := s.ref.GetParoki(ctx, *inParokiID)
			if err != nil {
				if ent.IsNotFound(err) {
					return nil, nil, nil, uuid.Nil, domain.ValidationError("parokiId", "INVALID_PAROKI", "Paroki not found.")
				}
				return nil, nil, nil, uuid.Nil, err
			}
			kID := par.KeuskupanID
			resolvedKeuskupanID = &kID
			resolvedKevikepanID = par.KevikepanID
		} else {
			if inKeuskupanID != nil && *inKeuskupanID != uuid.Nil {
				kID := *inKeuskupanID
				resolvedKeuskupanID = &kID
			}
			if inKevikepanID != nil && *inKevikepanID != uuid.Nil {
				kevID := *inKevikepanID
				resolvedKevikepanID = &kevID
			}
		}
		id := *inParokiID
		return resolvedKeuskupanID, resolvedKevikepanID, &id, id, nil

	default:
		return nil, nil, nil, uuid.Nil, domain.ValidationError("scopeType", "INVALID_SCOPE", "Invalid scopeType.")
	}
}

func (s *Service) syncUnitLeader(ctx context.Context, scopeType string, unitID uuid.UUID) error {
	if s.ref == nil || unitID == uuid.Nil {
		return nil
	}
	var displayName *string
	active, err := s.repo.FindActiveSingleLeader(ctx, scopeType, unitID)
	if err != nil && !ent.IsNotFound(err) {
		return err
	}
	if err == nil && active.Edges.Klerus != nil {
		k := active.Edges.Klerus
		formatted := domain.FormatNamaTampilan(string(k.Tahbisan), string(k.Jenis), k.Nama, k.Kongregasi)
		displayName = &formatted
	}

	switch scopeType {
	case domain.ScopeKeuskupan:
		return s.ref.SyncKeuskupanUskup(ctx, unitID, displayName)
	case domain.ScopeKevikepan:
		return s.ref.SyncKevikepanVikep(ctx, unitID, displayName)
	case domain.ScopeParoki:
		return s.ref.SyncParokiPastor(ctx, unitID, displayName)
	default:
		return nil
	}
}

func (s *Service) normalizeAndValidateKongregasi(ctx context.Context, jenis string, raw *string) (*string, error) {
	if jenis == domain.JenisDiosesan {
		return nil, nil
	}
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, domain.ValidationError("kongregasi", "REQUIRED", "Kongregasi is required when jenis is religius.")
	}
	code := strings.ToLower(strings.TrimSpace(*raw))
	if s.ref != nil {
		ok, err := s.ref.HasActiveLookup(ctx, uuid.Nil, "kongregasi", code)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, domain.ValidationError("kongregasi", "INVALID_KONGREGASI", "Kongregasi code must be an active global kongregasi lookup.")
		}
	}
	return &code, nil
}

func (s *Service) generateUniqueKode(ctx context.Context, nama string) (string, error) {
	base := strings.ToLower(strings.TrimSpace(nama))
	base = nonSlugRe.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-_")
	if len(base) < 2 {
		base = "klerus"
	}
	if len(base) > 56 {
		base = strings.TrimRight(base[:56], "-_")
		if len(base) < 2 {
			base = "klerus"
		}
	}

	exists, err := s.repo.KodeExistsActive(ctx, base, nil)
	if err != nil {
		return "", err
	}
	if !exists {
		return base, nil
	}
	for i := 2; i <= 100; i++ {
		candidate := base + "-" + strconv.Itoa(i)
		exists, err := s.repo.KodeExistsActive(ctx, candidate, nil)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return base + "-" + uuid.NewString()[:8], nil
}

func normalizeKode(raw string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if !codeRe.MatchString(norm) {
		return "", domain.ValidationError("kode", "INVALID_CODE", "Kode must be 2-64 lowercase alphanumeric characters, hyphens, or underscores.")
	}
	return norm, nil
}

func normalizePhonePtr(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(*raw))
	if cleaned == "" {
		return nil, nil
	}
	if strings.HasPrefix(cleaned, "0") {
		cleaned = "+62" + cleaned[1:]
	} else if strings.HasPrefix(cleaned, "62") && !strings.HasPrefix(cleaned, "+") {
		cleaned = "+" + cleaned
	}
	if !e164Re.MatchString(cleaned) {
		return nil, domain.ValidationError("telepon", "INVALID_PHONE", "Phone number must be valid E.164 or Indonesian phone format.")
	}
	return &cleaned, nil
}

func normalizeEmailPtr(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.ToLower(strings.TrimSpace(*raw))
	if trimmed == "" {
		return nil, nil
	}
	if _, err := mail.ParseAddress(trimmed); err != nil {
		return nil, domain.ValidationError("email", "INVALID_EMAIL", "Email address is invalid.")
	}
	return &trimmed, nil
}

func trimOpt(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	return &trimmed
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

func cleanUUIDPtr(id *uuid.UUID) *uuid.UUID {
	if id == nil || *id == uuid.Nil {
		return nil
	}
	v := *id
	return &v
}

func unitIDFromPenugasan(p *ent.KlerusPenugasan) uuid.UUID {
	switch string(p.ScopeType) {
	case domain.ScopeKeuskupan:
		if p.KeuskupanID != nil {
			return *p.KeuskupanID
		}
	case domain.ScopeKevikepan:
		if p.KevikepanID != nil {
			return *p.KevikepanID
		}
	case domain.ScopeParoki:
		if p.ParokiID != nil {
			return *p.ParokiID
		}
	}
	return uuid.Nil
}

func toKlerusResponse(k *ent.Klerus) domain.KlerusResponse {
	res := domain.KlerusResponse{
		ID:              k.ID,
		Kode:            k.Kode,
		Nama:            k.Nama,
		NamaTampilan:    domain.FormatNamaTampilan(string(k.Tahbisan), string(k.Jenis), k.Nama, k.Kongregasi),
		Tahbisan:        string(k.Tahbisan),
		Jenis:           string(k.Jenis),
		Kongregasi:      k.Kongregasi,
		KeuskupanID:     k.KeuskupanID,
		UserID:          k.UserID,
		TempatLahir:     k.TempatLahir,
		TanggalLahir:    k.TanggalLahir,
		TanggalTahbisan: k.TanggalTahbisan,
		Telepon:         k.Telepon,
		Email:           k.Email,
		FotoURL:         k.FotoURL,
		Status:          string(k.Status),
		Catatan:         k.Catatan,
		CreatedAt:       k.CreatedAt,
		UpdatedAt:       k.UpdatedAt,
	}
	if len(k.Edges.Penugasan) > 0 {
		res.Penugasan = make([]domain.KlerusPenugasanResponse, 0, len(k.Edges.Penugasan))
		nama := k.Nama
		tampilan := res.NamaTampilan
		for _, p := range k.Edges.Penugasan {
			item := toPenugasanResponse(p)
			if item.KlerusNama == nil {
				item.KlerusNama = &nama
				item.KlerusNamaTampilan = &tampilan
			}
			res.Penugasan = append(res.Penugasan, item)
		}
	}
	return res
}

func validateEnum(field, val string, allowed ...string) error {
	if !slices.Contains(allowed, val) {
		return domain.ValidationError(field, "INVALID_ENUM", field+" has an invalid value.")
	}
	return nil
}

func isInactiveKlerusStatus(status string) bool {
	return status == domain.StatusWafat || status == domain.StatusEmeritus || status == domain.StatusNonaktif
}

func mapKlerusConstraintError(err error) error {
	if strings.Contains(err.Error(), "klerus_user_active_unique") {
		return domain.ErrKlerusUserAlreadyLinked
	}
	return domain.ErrKlerusCodeConflict
}

func normalizeRequiredDate(raw, field string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", domain.ValidationError(field, "REQUIRED", field+" is required.")
	}
	if _, err := time.Parse("2006-01-02", trimmed); err != nil {
		return "", domain.ValidationError(field, "INVALID_DATE", field+" must use YYYY-MM-DD format.")
	}
	return trimmed, nil
}

func normalizeDatePtr(raw *string, field string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if _, err := time.Parse("2006-01-02", trimmed); err != nil {
		return nil, domain.ValidationError(field, "INVALID_DATE", field+" must use YYYY-MM-DD format.")
	}
	return &trimmed, nil
}

func normalizeDatePtrForUpdate(raw *string, field string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return &trimmed, nil
	}
	if _, err := time.Parse("2006-01-02", trimmed); err != nil {
		return nil, domain.ValidationError(field, "INVALID_DATE", field+" must use YYYY-MM-DD format.")
	}
	return &trimmed, nil
}

func toPenugasanResponse(p *ent.KlerusPenugasan) domain.KlerusPenugasanResponse {
	res := domain.KlerusPenugasanResponse{
		ID:                p.ID,
		KlerusID:          p.KlerusID,
		ScopeType:         string(p.ScopeType),
		KeuskupanID:       p.KeuskupanID,
		KevikepanID:       p.KevikepanID,
		ParokiID:          p.ParokiID,
		Jabatan:           string(p.Jabatan),
		KeteranganJabatan: p.KeteranganJabatan,
		NomorSK:           p.NomorSk,
		TanggalMulai:      p.TanggalMulai,
		TanggalSelesai:    p.TanggalSelesai,
		Active:            p.Active,
		Catatan:           p.Catatan,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
	if p.Edges.Klerus != nil {
		k := p.Edges.Klerus
		nama := k.Nama
		tampilan := domain.FormatNamaTampilan(string(k.Tahbisan), string(k.Jenis), k.Nama, k.Kongregasi)
		res.KlerusNama = &nama
		res.KlerusNamaTampilan = &tampilan
	}
	return res
}
