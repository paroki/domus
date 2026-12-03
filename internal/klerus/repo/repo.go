package repo

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/klerus"
	"github.com/paroki/domus/ent/kleruspenugasan"
	"github.com/paroki/domus/ent/predicate"
	"github.com/paroki/domus/internal/klerus/domain"
)

// Repository encapsulates Ent persistence for klerus and klerus_penugasan.
type Repository struct {
	client *ent.Client
}

// New constructs a Repository backed by client.
func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// WithTx executes fn inside a database transaction.
func (r *Repository) WithTx(ctx context.Context, fn func(*Repository) error) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	txRepo := New(tx.Client())
	if err := fn(txRepo); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			return rerr
		}
		return err
	}
	return tx.Commit()
}

// KlerusInput holds fields for creating a Klerus row.
type KlerusInput struct {
	Kode            string
	Nama            string
	Tahbisan        string
	Jenis           string
	Kongregasi      *string
	KeuskupanID     *uuid.UUID
	UserID          *uuid.UUID
	TempatLahir     *string
	TanggalLahir    *string
	TanggalTahbisan *string
	Telepon         *string
	Email           *string
	FotoURL         *string
	Status          string
	Catatan         *string
}

// KlerusUpdateInput holds optional fields for updating a Klerus row.
type KlerusUpdateInput struct {
	Kode            *string
	Nama            *string
	Tahbisan        *string
	Jenis           *string
	Kongregasi      *string
	ClearKongregasi bool
	KeuskupanID     *uuid.UUID
	UserID          *uuid.UUID
	TempatLahir     *string
	TanggalLahir    *string
	TanggalTahbisan *string
	Telepon         *string
	Email           *string
	FotoURL         *string
	Status          *string
	Catatan         *string
}

// PenugasanInput holds fields for creating a KlerusPenugasan row.
type PenugasanInput struct {
	KlerusID          uuid.UUID
	ScopeType         string
	KeuskupanID       *uuid.UUID
	KevikepanID       *uuid.UUID
	ParokiID          *uuid.UUID
	Jabatan           string
	KeteranganJabatan *string
	NomorSK           *string
	TanggalMulai      string
	TanggalSelesai    *string
	Active            bool
	Catatan           *string
}

// PenugasanUpdateInput holds optional fields for updating a KlerusPenugasan row.
type PenugasanUpdateInput struct {
	ScopeType           *string
	KeuskupanID         *uuid.UUID
	ClearKeuskupanID    bool
	KevikepanID         *uuid.UUID
	ClearKevikepanID    bool
	ParokiID            *uuid.UUID
	ClearParokiID       bool
	Jabatan             *string
	KeteranganJabatan   *string
	NomorSK             *string
	TanggalMulai        *string
	TanggalSelesai      *string
	ClearTanggalSelesai bool
	Active              *bool
	Catatan             *string
}

// SearchKlerus queries non-deleted Klerus rows with filters and keyset cursor pagination.
func (r *Repository) SearchKlerus(
	ctx context.Context,
	req domain.SearchKlerusRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.Klerus, error) {
	query := r.client.Klerus.Query().Where(klerus.DeletedAtIsNil())

	if q := strings.TrimSpace(req.Q); q != "" {
		query = query.Where(klerus.Or(
			klerus.NamaContainsFold(q),
			klerus.KodeContainsFold(q),
			klerus.EmailContainsFold(q),
		))
	}

	if f := req.Filter; f != nil {
		if kode := strings.ToLower(strings.TrimSpace(f.Kode)); kode != "" {
			query = query.Where(klerus.KodeEQ(kode))
		}
		if f.Tahbisan != "" {
			query = query.Where(klerus.TahbisanEQ(klerus.Tahbisan(f.Tahbisan)))
		}
		if f.Jenis != "" {
			query = query.Where(klerus.JenisEQ(klerus.Jenis(f.Jenis)))
		}
		if kong := strings.ToLower(strings.TrimSpace(f.Kongregasi)); kong != "" {
			query = query.Where(klerus.KongregasiEQ(kong))
		}
		if f.Status != "" {
			query = query.Where(klerus.StatusEQ(klerus.Status(f.Status)))
		}

		var penugasanPreds []predicate.KlerusPenugasan
		if f.KevikepanID != nil && *f.KevikepanID != uuid.Nil {
			penugasanPreds = append(penugasanPreds, kleruspenugasan.KevikepanIDEQ(*f.KevikepanID))
		}
		if f.ParokiID != nil && *f.ParokiID != uuid.Nil {
			penugasanPreds = append(penugasanPreds, kleruspenugasan.ParokiIDEQ(*f.ParokiID))
		}
		if f.Jabatan != "" {
			penugasanPreds = append(penugasanPreds, kleruspenugasan.JabatanEQ(kleruspenugasan.Jabatan(f.Jabatan)))
		}
		if f.PenugasanAktif != nil {
			penugasanPreds = append(penugasanPreds, kleruspenugasan.ActiveEQ(*f.PenugasanAktif))
		}
		if f.KeuskupanID != nil && *f.KeuskupanID != uuid.Nil {
			if len(penugasanPreds) == 0 {
				query = query.Where(klerus.Or(
					klerus.KeuskupanIDEQ(*f.KeuskupanID),
					klerus.HasPenugasanWith(kleruspenugasan.KeuskupanIDEQ(*f.KeuskupanID)),
				))
			} else {
				penugasanPreds = append(penugasanPreds, kleruspenugasan.KeuskupanIDEQ(*f.KeuskupanID))
			}
		}
		if len(penugasanPreds) > 0 {
			query = query.Where(klerus.HasPenugasanWith(penugasanPreds...))
		}
	}

	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(klerus.Or(
			klerus.CreatedAtLT(*cursorCreatedAt),
			klerus.And(
				klerus.CreatedAtEQ(*cursorCreatedAt),
				klerus.IDLT(*cursorID),
			),
		))
	}

	return query.
		WithPenugasan(func(pq *ent.KlerusPenugasanQuery) {
			pq.Order(ent.Desc(kleruspenugasan.FieldActive), ent.Desc(kleruspenugasan.FieldTanggalMulai), ent.Desc(kleruspenugasan.FieldCreatedAt))
		}).
		Order(ent.Desc(klerus.FieldCreatedAt), ent.Desc(klerus.FieldID)).
		Limit(limit + 1).
		All(ctx)
}

// FindKlerusByID returns a non-deleted Klerus with its assignments by ID.
func (r *Repository) FindKlerusByID(ctx context.Context, id uuid.UUID) (*ent.Klerus, error) {
	return r.client.Klerus.Query().
		Where(klerus.IDEQ(id), klerus.DeletedAtIsNil()).
		WithPenugasan(func(pq *ent.KlerusPenugasanQuery) {
			pq.Order(ent.Desc(kleruspenugasan.FieldActive), ent.Desc(kleruspenugasan.FieldTanggalMulai), ent.Desc(kleruspenugasan.FieldCreatedAt))
		}).
		Only(ctx)
}

// KodeExistsActive reports whether an active (non-deleted) Klerus uses kode.
func (r *Repository) KodeExistsActive(ctx context.Context, kode string, excludeID *uuid.UUID) (bool, error) {
	q := r.client.Klerus.Query().
		Where(klerus.KodeEQ(kode), klerus.DeletedAtIsNil())
	if excludeID != nil && *excludeID != uuid.Nil {
		q = q.Where(klerus.IDNEQ(*excludeID))
	}
	return q.Exist(ctx)
}

// UserLinkedActive reports whether an active (non-deleted) Klerus is already linked to userID.
func (r *Repository) UserLinkedActive(ctx context.Context, userID uuid.UUID, excludeID *uuid.UUID) (bool, error) {
	q := r.client.Klerus.Query().
		Where(klerus.UserIDEQ(userID), klerus.DeletedAtIsNil())
	if excludeID != nil && *excludeID != uuid.Nil {
		q = q.Where(klerus.IDNEQ(*excludeID))
	}
	return q.Exist(ctx)
}

// CreateKlerus inserts a new Klerus row.
func (r *Repository) CreateKlerus(ctx context.Context, in KlerusInput) (*ent.Klerus, error) {
	c := r.client.Klerus.Create().
		SetKode(in.Kode).
		SetNama(in.Nama).
		SetTahbisan(klerus.Tahbisan(in.Tahbisan)).
		SetJenis(klerus.Jenis(in.Jenis)).
		SetStatus(klerus.Status(in.Status)).
		SetNillableKongregasi(in.Kongregasi).
		SetNillableKeuskupanID(in.KeuskupanID).
		SetNillableUserID(in.UserID).
		SetNillableTempatLahir(in.TempatLahir).
		SetNillableTanggalLahir(in.TanggalLahir).
		SetNillableTanggalTahbisan(in.TanggalTahbisan).
		SetNillableTelepon(in.Telepon).
		SetNillableEmail(in.Email).
		SetNillableFotoURL(in.FotoURL).
		SetNillableCatatan(in.Catatan)
	return c.Save(ctx)
}

// UpdateKlerus updates mutable fields of a Klerus row.
func (r *Repository) UpdateKlerus(ctx context.Context, id uuid.UUID, in KlerusUpdateInput) (*ent.Klerus, error) {
	upd := r.client.Klerus.UpdateOneID(id)
	if in.Kode != nil {
		upd.SetKode(*in.Kode)
	}
	if in.Nama != nil {
		upd.SetNama(*in.Nama)
	}
	if in.Tahbisan != nil {
		upd.SetTahbisan(klerus.Tahbisan(*in.Tahbisan))
	}
	if in.Jenis != nil {
		upd.SetJenis(klerus.Jenis(*in.Jenis))
	}
	if in.ClearKongregasi {
		upd.ClearKongregasi()
	} else if in.Kongregasi != nil {
		setOrClearString(in.Kongregasi, upd.SetKongregasi, upd.ClearKongregasi)
	}
	if in.KeuskupanID != nil {
		setOrClearUUID(in.KeuskupanID, upd.SetKeuskupanID, upd.ClearKeuskupanID)
	}
	if in.UserID != nil {
		setOrClearUUID(in.UserID, upd.SetUserID, upd.ClearUserID)
	}
	if in.TempatLahir != nil {
		setOrClearString(in.TempatLahir, upd.SetTempatLahir, upd.ClearTempatLahir)
	}
	if in.TanggalLahir != nil {
		setOrClearString(in.TanggalLahir, upd.SetTanggalLahir, upd.ClearTanggalLahir)
	}
	if in.TanggalTahbisan != nil {
		setOrClearString(in.TanggalTahbisan, upd.SetTanggalTahbisan, upd.ClearTanggalTahbisan)
	}
	if in.Telepon != nil {
		setOrClearString(in.Telepon, upd.SetTelepon, upd.ClearTelepon)
	}
	if in.Email != nil {
		setOrClearString(in.Email, upd.SetEmail, upd.ClearEmail)
	}
	if in.FotoURL != nil {
		setOrClearString(in.FotoURL, upd.SetFotoURL, upd.ClearFotoURL)
	}
	if in.Status != nil {
		upd.SetStatus(klerus.Status(*in.Status))
	}
	if in.Catatan != nil {
		setOrClearString(in.Catatan, upd.SetCatatan, upd.ClearCatatan)
	}
	return upd.Save(ctx)
}

// SoftDeleteKlerus sets deleted_at and marks the Klerus nonaktif.
func (r *Repository) SoftDeleteKlerus(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.client.Klerus.UpdateOneID(id).
		SetDeletedAt(at).
		SetStatus(klerus.StatusNonaktif).
		Exec(ctx)
}

// SearchPenugasan queries KlerusPenugasan rows with filters and keyset cursor pagination.
func (r *Repository) SearchPenugasan(
	ctx context.Context,
	req domain.SearchKlerusPenugasanRequest,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.KlerusPenugasan, error) {
	query := r.client.KlerusPenugasan.Query().
		Where(kleruspenugasan.HasKlerusWith(klerus.DeletedAtIsNil()))

	if q := strings.TrimSpace(req.Q); q != "" {
		query = query.Where(kleruspenugasan.Or(
			kleruspenugasan.HasKlerusWith(klerus.DeletedAtIsNil(), klerus.Or(
				klerus.NamaContainsFold(q),
				klerus.KodeContainsFold(q),
			)),
			kleruspenugasan.NomorSkContainsFold(q),
			kleruspenugasan.KeteranganJabatanContainsFold(q),
		))
	}

	if f := req.Filter; f != nil {
		if f.KlerusID != nil && *f.KlerusID != uuid.Nil {
			query = query.Where(kleruspenugasan.KlerusIDEQ(*f.KlerusID))
		}
		if f.ScopeType != "" {
			query = query.Where(kleruspenugasan.ScopeTypeEQ(kleruspenugasan.ScopeType(f.ScopeType)))
		}
		if f.KeuskupanID != nil && *f.KeuskupanID != uuid.Nil {
			query = query.Where(kleruspenugasan.KeuskupanIDEQ(*f.KeuskupanID))
		}
		if f.KevikepanID != nil && *f.KevikepanID != uuid.Nil {
			query = query.Where(kleruspenugasan.KevikepanIDEQ(*f.KevikepanID))
		}
		if f.ParokiID != nil && *f.ParokiID != uuid.Nil {
			query = query.Where(kleruspenugasan.ParokiIDEQ(*f.ParokiID))
		}
		if f.Jabatan != "" {
			query = query.Where(kleruspenugasan.JabatanEQ(kleruspenugasan.Jabatan(f.Jabatan)))
		}
		if f.Active != nil {
			query = query.Where(kleruspenugasan.ActiveEQ(*f.Active))
		}
	}

	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(kleruspenugasan.Or(
			kleruspenugasan.CreatedAtLT(*cursorCreatedAt),
			kleruspenugasan.And(
				kleruspenugasan.CreatedAtEQ(*cursorCreatedAt),
				kleruspenugasan.IDLT(*cursorID),
			),
		))
	}

	return query.
		WithKlerus().
		Order(ent.Desc(kleruspenugasan.FieldCreatedAt), ent.Desc(kleruspenugasan.FieldID)).
		Limit(limit + 1).
		All(ctx)
}

// FindPenugasanByID returns a KlerusPenugasan belonging to klerusID.
func (r *Repository) FindPenugasanByID(ctx context.Context, klerusID, penugasanID uuid.UUID) (*ent.KlerusPenugasan, error) {
	return r.client.KlerusPenugasan.Query().
		Where(
			kleruspenugasan.IDEQ(penugasanID),
			kleruspenugasan.KlerusIDEQ(klerusID),
			kleruspenugasan.HasKlerusWith(klerus.DeletedAtIsNil()),
		).
		Only(ctx)
}

// ListActivePenugasanByKlerus returns all active assignments for klerusID.
func (r *Repository) ListActivePenugasanByKlerus(ctx context.Context, klerusID uuid.UUID) ([]*ent.KlerusPenugasan, error) {
	return r.client.KlerusPenugasan.Query().
		Where(kleruspenugasan.KlerusIDEQ(klerusID), kleruspenugasan.ActiveEQ(true)).
		All(ctx)
}

// HasActivePenugasan reports whether klerusID has any active assignment.
func (r *Repository) HasActivePenugasan(ctx context.Context, klerusID uuid.UUID) (bool, error) {
	return r.client.KlerusPenugasan.Query().
		Where(kleruspenugasan.KlerusIDEQ(klerusID), kleruspenugasan.ActiveEQ(true)).
		Exist(ctx)
}

// CloseActiveAssignmentsByKlerus marks all active assignments for klerusID as inactive and returns the closed rows.
func (r *Repository) CloseActiveAssignmentsByKlerus(ctx context.Context, klerusID uuid.UUID, endDate string) ([]*ent.KlerusPenugasan, error) {
	rows, err := r.ListActivePenugasanByKlerus(ctx, klerusID)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		upd := r.client.KlerusPenugasan.UpdateOneID(row.ID).SetActive(false)
		if row.TanggalSelesai == nil && row.TanggalMulai <= endDate {
			upd.SetTanggalSelesai(endDate)
		}
		if err := upd.Exec(ctx); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

// ClosePreviousSingleLeader closes any active single-leader assignment for the given unit (excluding excludeID).
func (r *Repository) ClosePreviousSingleLeader(
	ctx context.Context,
	scopeType string,
	unitID uuid.UUID,
	excludeID *uuid.UUID,
	newStartDate string,
) error {
	preds := []predicate.KlerusPenugasan{
		kleruspenugasan.ActiveEQ(true),
		kleruspenugasan.ScopeTypeEQ(kleruspenugasan.ScopeType(scopeType)),
	}
	if excludeID != nil && *excludeID != uuid.Nil {
		preds = append(preds, kleruspenugasan.IDNEQ(*excludeID))
	}
	switch scopeType {
	case domain.ScopeKeuskupan:
		preds = append(preds,
			kleruspenugasan.KeuskupanIDEQ(unitID),
			kleruspenugasan.JabatanEQ(kleruspenugasan.JabatanUskup),
		)
	case domain.ScopeKevikepan:
		preds = append(preds,
			kleruspenugasan.KevikepanIDEQ(unitID),
			kleruspenugasan.JabatanEQ(kleruspenugasan.JabatanVikep),
		)
	case domain.ScopeParoki:
		preds = append(preds,
			kleruspenugasan.ParokiIDEQ(unitID),
			kleruspenugasan.JabatanIn(kleruspenugasan.JabatanPastorKepala, kleruspenugasan.JabatanAdministratorParoki),
		)
	default:
		return nil
	}

	if _, err := r.client.KlerusPenugasan.Update().
		Where(preds...).
		Where(kleruspenugasan.TanggalSelesaiIsNil(), kleruspenugasan.TanggalMulaiLTE(newStartDate)).
		SetActive(false).
		SetTanggalSelesai(newStartDate).
		Save(ctx); err != nil {
		return err
	}
	_, err := r.client.KlerusPenugasan.Update().
		Where(preds...).
		SetActive(false).
		Save(ctx)
	return err
}

// FindActiveSingleLeader returns the currently active single-leader assignment (with Klerus loaded) for a unit.
func (r *Repository) FindActiveSingleLeader(ctx context.Context, scopeType string, unitID uuid.UUID) (*ent.KlerusPenugasan, error) {
	q := r.client.KlerusPenugasan.Query().
		Where(
			kleruspenugasan.ActiveEQ(true),
			kleruspenugasan.ScopeTypeEQ(kleruspenugasan.ScopeType(scopeType)),
			kleruspenugasan.HasKlerusWith(klerus.DeletedAtIsNil()),
		).
		WithKlerus()
	switch scopeType {
	case domain.ScopeKeuskupan:
		q = q.Where(
			kleruspenugasan.KeuskupanIDEQ(unitID),
			kleruspenugasan.JabatanEQ(kleruspenugasan.JabatanUskup),
		)
	case domain.ScopeKevikepan:
		q = q.Where(
			kleruspenugasan.KevikepanIDEQ(unitID),
			kleruspenugasan.JabatanEQ(kleruspenugasan.JabatanVikep),
		)
	case domain.ScopeParoki:
		q = q.Where(
			kleruspenugasan.ParokiIDEQ(unitID),
			kleruspenugasan.JabatanIn(kleruspenugasan.JabatanPastorKepala, kleruspenugasan.JabatanAdministratorParoki),
		)
	}
	return q.Order(ent.Desc(kleruspenugasan.FieldTanggalMulai), ent.Desc(kleruspenugasan.FieldCreatedAt)).First(ctx)
}

// CreatePenugasan inserts a new KlerusPenugasan row.
func (r *Repository) CreatePenugasan(ctx context.Context, in PenugasanInput) (*ent.KlerusPenugasan, error) {
	return r.client.KlerusPenugasan.Create().
		SetKlerusID(in.KlerusID).
		SetScopeType(kleruspenugasan.ScopeType(in.ScopeType)).
		SetNillableKeuskupanID(in.KeuskupanID).
		SetNillableKevikepanID(in.KevikepanID).
		SetNillableParokiID(in.ParokiID).
		SetJabatan(kleruspenugasan.Jabatan(in.Jabatan)).
		SetNillableKeteranganJabatan(in.KeteranganJabatan).
		SetNillableNomorSk(in.NomorSK).
		SetTanggalMulai(in.TanggalMulai).
		SetNillableTanggalSelesai(in.TanggalSelesai).
		SetActive(in.Active).
		SetNillableCatatan(in.Catatan).
		Save(ctx)
}

// UpdatePenugasan updates mutable fields of a KlerusPenugasan row.
func (r *Repository) UpdatePenugasan(ctx context.Context, id uuid.UUID, in PenugasanUpdateInput) (*ent.KlerusPenugasan, error) {
	upd := r.client.KlerusPenugasan.UpdateOneID(id)
	if in.ScopeType != nil {
		upd.SetScopeType(kleruspenugasan.ScopeType(*in.ScopeType))
	}
	if in.ClearKeuskupanID {
		upd.ClearKeuskupanID()
	} else if in.KeuskupanID != nil {
		upd.SetKeuskupanID(*in.KeuskupanID)
	}
	if in.ClearKevikepanID {
		upd.ClearKevikepanID()
	} else if in.KevikepanID != nil {
		upd.SetKevikepanID(*in.KevikepanID)
	}
	if in.ClearParokiID {
		upd.ClearParokiID()
	} else if in.ParokiID != nil {
		upd.SetParokiID(*in.ParokiID)
	}
	if in.Jabatan != nil {
		upd.SetJabatan(kleruspenugasan.Jabatan(*in.Jabatan))
	}
	if in.KeteranganJabatan != nil {
		setOrClearPenugasanString(in.KeteranganJabatan, upd.SetKeteranganJabatan, upd.ClearKeteranganJabatan)
	}
	if in.NomorSK != nil {
		setOrClearPenugasanString(in.NomorSK, upd.SetNomorSk, upd.ClearNomorSk)
	}
	if in.TanggalMulai != nil {
		upd.SetTanggalMulai(*in.TanggalMulai)
	}
	if in.ClearTanggalSelesai {
		upd.ClearTanggalSelesai()
	} else if in.TanggalSelesai != nil {
		upd.SetTanggalSelesai(*in.TanggalSelesai)
	}
	if in.Active != nil {
		upd.SetActive(*in.Active)
	}
	if in.Catatan != nil {
		setOrClearPenugasanString(in.Catatan, upd.SetCatatan, upd.ClearCatatan)
	}
	return upd.Save(ctx)
}

// DeletePenugasan hard-deletes a KlerusPenugasan row.
func (r *Repository) DeletePenugasan(ctx context.Context, id uuid.UUID) error {
	return r.client.KlerusPenugasan.DeleteOneID(id).Exec(ctx)
}

// IsKeuskupanInUse reports whether any non-deleted klerus or assignment references keuskupanID.
func (r *Repository) IsKeuskupanInUse(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	if has, err := r.client.Klerus.Query().Where(klerus.KeuskupanIDEQ(keuskupanID), klerus.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	return r.client.KlerusPenugasan.Query().
		Where(kleruspenugasan.KeuskupanIDEQ(keuskupanID), kleruspenugasan.HasKlerusWith(klerus.DeletedAtIsNil())).
		Exist(ctx)
}

// IsKevikepanInUse reports whether any non-deleted klerus assignment references kevikepanID.
func (r *Repository) IsKevikepanInUse(ctx context.Context, kevikepanID uuid.UUID) (bool, error) {
	return r.client.KlerusPenugasan.Query().
		Where(kleruspenugasan.KevikepanIDEQ(kevikepanID), kleruspenugasan.HasKlerusWith(klerus.DeletedAtIsNil())).
		Exist(ctx)
}

// IsParokiInUse reports whether any non-deleted klerus assignment references parokiID.
func (r *Repository) IsParokiInUse(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	return r.client.KlerusPenugasan.Query().
		Where(kleruspenugasan.ParokiIDEQ(parokiID), kleruspenugasan.HasKlerusWith(klerus.DeletedAtIsNil())).
		Exist(ctx)
}

// IsKongregasiInUse reports whether any non-deleted klerus references the kongregasi code.
func (r *Repository) IsKongregasiInUse(ctx context.Context, code string) (bool, error) {
	return r.client.Klerus.Query().
		Where(klerus.KongregasiEQ(strings.ToLower(strings.TrimSpace(code))), klerus.DeletedAtIsNil()).
		Exist(ctx)
}

func setOrClearString(val *string, setFn func(string) *ent.KlerusUpdateOne, clearFn func() *ent.KlerusUpdateOne) {
	if val == nil || *val == "" {
		clearFn()
		return
	}
	setFn(*val)
}

func setOrClearUUID(val *uuid.UUID, setFn func(uuid.UUID) *ent.KlerusUpdateOne, clearFn func() *ent.KlerusUpdateOne) {
	if val == nil || *val == uuid.Nil {
		clearFn()
		return
	}
	setFn(*val)
}

func setOrClearPenugasanString(val *string, setFn func(string) *ent.KlerusPenugasanUpdateOne, clearFn func() *ent.KlerusPenugasanUpdateOne) {
	if val == nil || *val == "" {
		clearFn()
		return
	}
	setFn(*val)
}
