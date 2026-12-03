package repo

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/keluarga"
	"github.com/paroki/domus/ent/orgmember"
	"github.com/paroki/domus/ent/umat"
	"github.com/paroki/domus/ent/umatsakramen"
)

// Repository provides Ent data access for the umat feature.
type Repository struct {
	client *ent.Client
}

// New constructs a Repository backed by client.
func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// WithTx executes fn inside a database transaction.
func (r *Repository) WithTx(ctx context.Context, fn func(txRepo *Repository) error) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	txRepo := &Repository{client: tx.Client()}
	if err := fn(txRepo); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			return fmt.Errorf("%w (rollback failed: %v)", err, rerr)
		}
		return err
	}
	return tx.Commit()
}

// KeluargaFilter holds query filters for SearchKeluarga.
type KeluargaFilter struct {
	Q            string
	WilayahID    *uuid.UUID
	LingkunganID *uuid.UUID
	Active       *bool
	NomorKKHash  string
	NamaKeluarga string
	Sort         string
	CursorTime   *time.Time
	CursorName   *string
	CursorID     *uuid.UUID
	Limit        int
}

// UmatFilter holds query filters for SearchUmat.
type UmatFilter struct {
	Q                string
	KeluargaID       *uuid.UUID
	WilayahID        *uuid.UUID
	LingkunganID     *uuid.UUID
	JenisKelamin     string
	Agama            string
	StatusPernikahan string
	Almarhum         *bool
	TanggalLahir     string
	NIKHash          string
	Nama             string
	Sort             string
	CursorTime       *time.Time
	CursorName       *string
	CursorID         *uuid.UUID
	Limit            int
}

// SearchKeluarga returns keyset-paginated non-deleted Keluarga rows in parokiID.
func (r *Repository) SearchKeluarga(ctx context.Context, parokiID uuid.UUID, f KeluargaFilter) ([]*ent.Keluarga, error) {
	q := r.client.Keluarga.Query().Where(keluarga.ParokiIDEQ(parokiID), keluarga.DeletedAtIsNil())
	if f.Q != "" {
		q = q.Where(keluarga.Or(
			keluarga.NamaKeluargaContainsFold(f.Q),
			keluarga.AlamatContainsFold(f.Q),
			keluarga.NomorRegistrasiContainsFold(f.Q),
		))
	}
	if f.WilayahID != nil && *f.WilayahID != uuid.Nil {
		q = q.Where(keluarga.WilayahIDEQ(*f.WilayahID))
	}
	if f.LingkunganID != nil && *f.LingkunganID != uuid.Nil {
		q = q.Where(keluarga.LingkunganIDEQ(*f.LingkunganID))
	}
	if f.Active != nil {
		q = q.Where(keluarga.ActiveEQ(*f.Active))
	}
	if f.NomorKKHash != "" {
		q = q.Where(keluarga.NomorKkHashEQ(f.NomorKKHash))
	}
	if f.NamaKeluarga != "" {
		q = q.Where(keluarga.NamaKeluargaEqualFold(f.NamaKeluarga))
	}

	switch f.Sort {
	case "namaKeluarga":
		if f.CursorName != nil && f.CursorID != nil {
			q = q.Where(keluarga.Or(
				keluarga.NamaKeluargaGT(*f.CursorName),
				keluarga.And(keluarga.NamaKeluargaEQ(*f.CursorName), keluarga.IDGT(*f.CursorID)),
			))
		}
		q = q.Order(ent.Asc(keluarga.FieldNamaKeluarga), ent.Asc(keluarga.FieldID))
	case "-namaKeluarga":
		if f.CursorName != nil && f.CursorID != nil {
			q = q.Where(keluarga.Or(
				keluarga.NamaKeluargaLT(*f.CursorName),
				keluarga.And(keluarga.NamaKeluargaEQ(*f.CursorName), keluarga.IDLT(*f.CursorID)),
			))
		}
		q = q.Order(ent.Desc(keluarga.FieldNamaKeluarga), ent.Desc(keluarga.FieldID))
	default:
		if f.CursorTime != nil && f.CursorID != nil {
			q = q.Where(keluarga.Or(
				keluarga.CreatedAtLT(*f.CursorTime),
				keluarga.And(keluarga.CreatedAtEQ(*f.CursorTime), keluarga.IDLT(*f.CursorID)),
			))
		}
		q = q.Order(ent.Desc(keluarga.FieldCreatedAt), ent.Desc(keluarga.FieldID))
	}
	return q.Limit(f.Limit).All(ctx)
}

// FindKeluargaByID returns a non-deleted Keluarga by ID within parokiID, with active anggota ordered by nama.
func (r *Repository) FindKeluargaByID(ctx context.Context, parokiID, id uuid.UUID) (*ent.Keluarga, error) {
	return r.client.Keluarga.Query().
		Where(keluarga.IDEQ(id), keluarga.ParokiIDEQ(parokiID), keluarga.DeletedAtIsNil()).
		WithAnggota(func(uq *ent.UmatQuery) {
			uq.Where(umat.DeletedAtIsNil()).Order(ent.Asc(umat.FieldNama), ent.Asc(umat.FieldID))
		}).
		Only(ctx)
}

// CreateKeluarga inserts a new Keluarga row.
func (r *Repository) CreateKeluarga(ctx context.Context, build func(*ent.KeluargaCreate) *ent.KeluargaCreate) (*ent.Keluarga, error) {
	return build(r.client.Keluarga.Create()).Save(ctx)
}

// UpdateKeluarga updates a Keluarga row by ID.
func (r *Repository) UpdateKeluarga(ctx context.Context, id uuid.UUID, build func(*ent.KeluargaUpdateOne) *ent.KeluargaUpdateOne) (*ent.Keluarga, error) {
	return build(r.client.Keluarga.UpdateOneID(id)).Save(ctx)
}

// SoftDeleteKeluarga sets deleted_at and active=false on a Keluarga.
func (r *Repository) SoftDeleteKeluarga(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.client.Keluarga.UpdateOneID(id).SetDeletedAt(at).SetActive(false).Exec(ctx)
}

// IsLookupInUse reports whether any non-deleted Keluarga or Umat row references code for category.
// If parokiID is non-nil, only rows belonging to that parish are checked.
func (r *Repository) IsLookupInUse(ctx context.Context, parokiID *uuid.UUID, category, code string) (bool, error) {
	switch category {
	case "status_rumah", "status_ekonomi":
		q := r.client.Keluarga.Query().Where(keluarga.DeletedAtIsNil())
		if parokiID != nil && *parokiID != uuid.Nil {
			q = q.Where(keluarga.ParokiIDEQ(*parokiID))
		}
		if category == "status_rumah" {
			q = q.Where(keluarga.StatusRumahEQ(code))
		} else {
			q = q.Where(keluarga.StatusEkonomiEQ(code))
		}
		return q.Exist(ctx)
	default:
		q := r.client.Umat.Query().Where(umat.DeletedAtIsNil())
		if parokiID != nil && *parokiID != uuid.Nil {
			q = q.Where(umat.ParokiIDEQ(*parokiID))
		}
		switch category {
		case "agama":
			q = q.Where(umat.AgamaEQ(code))
		case "golongan_darah":
			q = q.Where(umat.GolonganDarahEQ(code))
		case "suku":
			q = q.Where(umat.SukuEQ(code))
		case "hubungan_keluarga":
			q = q.Where(umat.HubunganKeluargaEQ(code))
		case "status_pernikahan":
			q = q.Where(umat.StatusPernikahanEQ(code))
		case "pendidikan":
			q = q.Where(umat.PendidikanEQ(code))
		case "pekerjaan":
			q = q.Where(umat.PekerjaanEQ(code))
		case "profesi":
			q = q.Where(umat.ProfesiEQ(code))
		case "disabilitas":
			q = q.Where(umat.DisabilitasEQ(code))
		case "aktivitas_sosial":
			q = q.Where(umat.AktivitasSosialEQ(code))
		default:
			return false, nil
		}
		return q.Exist(ctx)
	}
}

// HasActiveUmatByKeluarga reports whether any non-deleted Umat references keluargaID in parokiID.
func (r *Repository) HasActiveUmatByKeluarga(ctx context.Context, parokiID, keluargaID uuid.UUID) (bool, error) {
	return r.client.Umat.Query().
		Where(umat.ParokiIDEQ(parokiID), umat.KeluargaIDEQ(keluargaID), umat.DeletedAtIsNil()).
		Exist(ctx)
}

// SearchUmat returns keyset-paginated non-deleted Umat rows in parokiID.
func (r *Repository) SearchUmat(ctx context.Context, parokiID uuid.UUID, f UmatFilter) ([]*ent.Umat, error) {
	q := r.client.Umat.Query().Where(umat.ParokiIDEQ(parokiID), umat.DeletedAtIsNil())
	if f.Q != "" {
		q = q.Where(umat.Or(
			umat.NamaContainsFold(f.Q),
			umat.NamaBaptisContainsFold(f.Q),
			umat.NomorIndukContainsFold(f.Q),
		))
	}
	if f.KeluargaID != nil && *f.KeluargaID != uuid.Nil {
		q = q.Where(umat.KeluargaIDEQ(*f.KeluargaID))
	}
	if f.WilayahID != nil && *f.WilayahID != uuid.Nil {
		q = q.Where(umat.WilayahIDEQ(*f.WilayahID))
	}
	if f.LingkunganID != nil && *f.LingkunganID != uuid.Nil {
		q = q.Where(umat.LingkunganIDEQ(*f.LingkunganID))
	}
	if f.JenisKelamin != "" {
		q = q.Where(umat.JenisKelaminEQ(umat.JenisKelamin(f.JenisKelamin)))
	}
	if f.Agama != "" {
		q = q.Where(umat.AgamaEQ(f.Agama))
	}
	if f.StatusPernikahan != "" {
		q = q.Where(umat.StatusPernikahanEQ(f.StatusPernikahan))
	}
	if f.Almarhum != nil {
		q = q.Where(umat.AlmarhumEQ(*f.Almarhum))
	}
	if f.TanggalLahir != "" {
		q = q.Where(umat.TanggalLahirEQ(f.TanggalLahir))
	}
	if f.NIKHash != "" {
		q = q.Where(umat.NikHashEQ(f.NIKHash))
	}
	if f.Nama != "" {
		q = q.Where(umat.NamaEqualFold(f.Nama))
	}

	switch f.Sort {
	case "nama":
		if f.CursorName != nil && f.CursorID != nil {
			q = q.Where(umat.Or(
				umat.NamaGT(*f.CursorName),
				umat.And(umat.NamaEQ(*f.CursorName), umat.IDGT(*f.CursorID)),
			))
		}
		q = q.Order(ent.Asc(umat.FieldNama), ent.Asc(umat.FieldID))
	case "-nama":
		if f.CursorName != nil && f.CursorID != nil {
			q = q.Where(umat.Or(
				umat.NamaLT(*f.CursorName),
				umat.And(umat.NamaEQ(*f.CursorName), umat.IDLT(*f.CursorID)),
			))
		}
		q = q.Order(ent.Desc(umat.FieldNama), ent.Desc(umat.FieldID))
	default:
		if f.CursorTime != nil && f.CursorID != nil {
			q = q.Where(umat.Or(
				umat.CreatedAtLT(*f.CursorTime),
				umat.And(umat.CreatedAtEQ(*f.CursorTime), umat.IDLT(*f.CursorID)),
			))
		}
		q = q.Order(ent.Desc(umat.FieldCreatedAt), ent.Desc(umat.FieldID))
	}
	return q.Limit(f.Limit).All(ctx)
}

// FindUmatByID returns a non-deleted Umat by ID within parokiID, with active Keluarga and Sakramen edges.
func (r *Repository) FindUmatByID(ctx context.Context, parokiID, id uuid.UUID) (*ent.Umat, error) {
	return r.client.Umat.Query().
		Where(umat.IDEQ(id), umat.ParokiIDEQ(parokiID), umat.DeletedAtIsNil()).
		WithKeluarga(func(kq *ent.KeluargaQuery) {
			kq.Where(keluarga.DeletedAtIsNil())
		}).
		WithSakramen(func(sq *ent.UmatSakramenQuery) {
			sq.Order(ent.Asc(umatsakramen.FieldTanggal), ent.Asc(umatsakramen.FieldID))
		}).
		Only(ctx)
}

// CreateUmat inserts a new Umat row.
func (r *Repository) CreateUmat(ctx context.Context, build func(*ent.UmatCreate) *ent.UmatCreate) (*ent.Umat, error) {
	return build(r.client.Umat.Create()).Save(ctx)
}

// UpdateUmat updates an Umat row by ID.
func (r *Repository) UpdateUmat(ctx context.Context, id uuid.UUID, build func(*ent.UmatUpdateOne) *ent.UmatUpdateOne) (*ent.Umat, error) {
	return build(r.client.Umat.UpdateOneID(id)).Save(ctx)
}

// SoftDeleteUmat sets deleted_at on an Umat.
func (r *Repository) SoftDeleteUmat(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.client.Umat.UpdateOneID(id).SetDeletedAt(at).Exec(ctx)
}

// LookupUmat returns non-deleted, non-deceased Umat rows in parokiID ordered by nama ASC, id ASC.
func (r *Repository) LookupUmat(
	ctx context.Context,
	parokiID uuid.UUID,
	q string,
	wilayahID, lingkunganID *uuid.UUID,
	limit int,
) ([]*ent.Umat, error) {
	query := r.client.Umat.Query().
		Where(
			umat.ParokiIDEQ(parokiID),
			umat.DeletedAtIsNil(),
			umat.AlmarhumEQ(false),
		)
	if q != "" {
		query = query.Where(umat.Or(
			umat.NamaContainsFold(q),
			umat.NamaBaptisContainsFold(q),
		))
	}
	if wilayahID != nil && *wilayahID != uuid.Nil {
		query = query.Where(umat.WilayahIDEQ(*wilayahID))
	}
	if lingkunganID != nil && *lingkunganID != uuid.Nil {
		query = query.Where(umat.LingkunganIDEQ(*lingkunganID))
	}
	return query.
		Order(ent.Asc(umat.FieldNama), ent.Asc(umat.FieldID)).
		Limit(limit).
		All(ctx)
}

// FindUmatBasicByID returns a non-deleted Umat by ID within parokiID.
func (r *Repository) FindUmatBasicByID(ctx context.Context, parokiID, umatID uuid.UUID) (*ent.Umat, error) {
	return r.client.Umat.Query().
		Where(umat.IDEQ(umatID), umat.ParokiIDEQ(parokiID), umat.DeletedAtIsNil()).
		Only(ctx)
}

// FindUmatByUserID returns a non-deleted Umat linked to userID within parokiID.
func (r *Repository) FindUmatByUserID(ctx context.Context, parokiID, userID uuid.UUID) (*ent.Umat, error) {
	return r.client.Umat.Query().
		Where(umat.ParokiIDEQ(parokiID), umat.UserIDEQ(userID), umat.DeletedAtIsNil()).
		Only(ctx)
}

// HasActiveOrgAdminInParoki reports whether userID holds an active org:admin membership in parokiID.
func (r *Repository) HasActiveOrgAdminInParoki(ctx context.Context, parokiID, userID uuid.UUID) (bool, error) {
	return r.client.OrgMember.Query().
		Where(
			orgmember.ParokiIDEQ(parokiID),
			orgmember.UserIDEQ(userID),
			orgmember.RoleEQ(orgmember.RoleAdmin),
			orgmember.StatusEQ(orgmember.StatusActive),
		).
		Exist(ctx)
}

// HasActiveNomorKKHash reports whether an active Keluarga in parokiID already uses hash (excluding excludeID if non-nil).
func (r *Repository) HasActiveNomorKKHash(ctx context.Context, parokiID uuid.UUID, hash string, excludeID *uuid.UUID) (bool, error) {
	q := r.client.Keluarga.Query().
		Where(keluarga.ParokiIDEQ(parokiID), keluarga.NomorKkHashEQ(hash), keluarga.DeletedAtIsNil())
	if excludeID != nil {
		q = q.Where(keluarga.IDNEQ(*excludeID))
	}
	return q.Exist(ctx)
}

// HasActiveNIKHash reports whether an active Umat in parokiID already uses hash (excluding excludeID if non-nil).
func (r *Repository) HasActiveNIKHash(ctx context.Context, parokiID uuid.UUID, hash string, excludeID *uuid.UUID) (bool, error) {
	q := r.client.Umat.Query().
		Where(umat.ParokiIDEQ(parokiID), umat.NikHashEQ(hash), umat.DeletedAtIsNil())
	if excludeID != nil {
		q = q.Where(umat.IDNEQ(*excludeID))
	}
	return q.Exist(ctx)
}

// HasActiveUserLink reports whether an active Umat in parokiID already links userID (excluding excludeID if non-nil).
func (r *Repository) HasActiveUserLink(ctx context.Context, parokiID, userID uuid.UUID, excludeID *uuid.UUID) (bool, error) {
	q := r.client.Umat.Query().
		Where(umat.ParokiIDEQ(parokiID), umat.UserIDEQ(userID), umat.DeletedAtIsNil())
	if excludeID != nil {
		q = q.Where(umat.IDNEQ(*excludeID))
	}
	return q.Exist(ctx)
}

// HasActiveNomorRegistrasi reports whether an active Keluarga in parokiID already uses nomorRegistrasi.
func (r *Repository) HasActiveNomorRegistrasi(ctx context.Context, parokiID uuid.UUID, nomor string, excludeID *uuid.UUID) (bool, error) {
	q := r.client.Keluarga.Query().
		Where(keluarga.ParokiIDEQ(parokiID), keluarga.NomorRegistrasiEQ(nomor), keluarga.DeletedAtIsNil())
	if excludeID != nil {
		q = q.Where(keluarga.IDNEQ(*excludeID))
	}
	return q.Exist(ctx)
}

// HasActiveNomorInduk reports whether an active Umat in parokiID already uses nomorInduk.
func (r *Repository) HasActiveNomorInduk(ctx context.Context, parokiID uuid.UUID, nomor string, excludeID *uuid.UUID) (bool, error) {
	q := r.client.Umat.Query().
		Where(umat.ParokiIDEQ(parokiID), umat.NomorIndukEQ(nomor), umat.DeletedAtIsNil())
	if excludeID != nil {
		q = q.Where(umat.IDNEQ(*excludeID))
	}
	return q.Exist(ctx)
}

// NextNomorRegistrasi computes the next KK-<YYYY>-<6-digit> value for parokiID and year.
func (r *Repository) NextNomorRegistrasi(ctx context.Context, parokiID uuid.UUID, year int) (string, error) {
	prefix := fmt.Sprintf("KK-%04d-", year)
	existing, err := r.client.Keluarga.Query().
		Where(
			keluarga.ParokiIDEQ(parokiID),
			keluarga.NomorRegistrasiHasPrefix(prefix),
			keluarga.DeletedAtIsNil(),
		).
		Order(ent.Desc(keluarga.FieldNomorRegistrasi)).
		Limit(1).
		Select(keluarga.FieldNomorRegistrasi).
		Strings(ctx)
	if err != nil {
		return "", err
	}
	return formatNextSequence(prefix, existing), nil
}

// NextNomorInduk computes the next NIU-<YYYY>-<6-digit> value for parokiID and year.
func (r *Repository) NextNomorInduk(ctx context.Context, parokiID uuid.UUID, year int) (string, error) {
	prefix := fmt.Sprintf("NIU-%04d-", year)
	existing, err := r.client.Umat.Query().
		Where(
			umat.ParokiIDEQ(parokiID),
			umat.NomorIndukHasPrefix(prefix),
			umat.DeletedAtIsNil(),
		).
		Order(ent.Desc(umat.FieldNomorInduk)).
		Limit(1).
		Select(umat.FieldNomorInduk).
		Strings(ctx)
	if err != nil {
		return "", err
	}
	return formatNextSequence(prefix, existing), nil
}

func formatNextSequence(prefix string, existing []string) string {
	maxSeq := 0
	for _, s := range existing {
		if !strings.HasPrefix(s, prefix) {
			continue
		}
		n, err := strconv.Atoi(s[len(prefix):])
		if err == nil && n > maxSeq {
			maxSeq = n
		}
	}
	return fmt.Sprintf("%s%06d", prefix, maxSeq+1)
}
