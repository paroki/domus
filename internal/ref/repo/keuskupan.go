package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/keuskupan"
	"github.com/paroki/domus/ent/paroki"
	"github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/ent/umatsakramen"
)

// KeuskupanInput holds mutable fields for creating or reactivating a Keuskupan.
type KeuskupanInput struct {
	Kode        int
	Slug        string
	Nama        string
	Uskup       *string
	Alamat      *string
	KotaID      *uuid.UUID
	KecamatanID *uuid.UUID
	KelurahanID *uuid.UUID
	Telepon     *string
	Fax         *string
	Email       *string
	Website     *string
	Latitude    *float64
	Longitude   *float64
	Active      bool
}

// KeuskupanUpdate holds optional fields for updating a Keuskupan.
type KeuskupanUpdate struct {
	Kode             *int
	Slug             *string
	Nama             *string
	Uskup            *string
	Alamat           *string
	KotaID           *uuid.UUID
	KecamatanID      *uuid.UUID
	KelurahanID      *uuid.UUID
	Telepon          *string
	Fax              *string
	Email            *string
	Website          *string
	Latitude         *float64
	Longitude        *float64
	ClearCoordinates bool
	Active           *bool
}

// SearchKeuskupan returns non-deleted keuskupan matching optional filters and cursor.
func (r *Repository) SearchKeuskupan(
	ctx context.Context,
	q string,
	kode *int,
	slug string,
	active *bool,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.Keuskupan, error) {
	query := r.client.Keuskupan.Query().Where(keuskupan.DeletedAtIsNil())
	if q != "" {
		query = query.Where(keuskupan.Or(
			keuskupan.SlugContainsFold(q),
			keuskupan.NamaContainsFold(q),
		))
	}
	if kode != nil {
		query = query.Where(keuskupan.KodeEQ(*kode))
	}
	if slug != "" {
		query = query.Where(keuskupan.SlugEqualFold(slug))
	}
	if active != nil {
		query = query.Where(keuskupan.ActiveEQ(*active))
	}
	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(keuskupan.Or(
			keuskupan.CreatedAtLT(*cursorCreatedAt),
			keuskupan.And(
				keuskupan.CreatedAtEQ(*cursorCreatedAt),
				keuskupan.IDLT(*cursorID),
			),
		))
	}
	return query.
		Order(ent.Desc(keuskupan.FieldCreatedAt), ent.Desc(keuskupan.FieldID)).
		Limit(limit).
		All(ctx)
}

// FindKeuskupanByID returns a non-deleted Keuskupan by ID.
func (r *Repository) FindKeuskupanByID(ctx context.Context, id uuid.UUID) (*ent.Keuskupan, error) {
	return r.client.Keuskupan.Query().
		Where(keuskupan.IDEQ(id), keuskupan.DeletedAtIsNil()).
		Only(ctx)
}

// FindKeuskupanByKodeIncludeDeleted returns a Keuskupan by kode, including soft-deleted rows.
func (r *Repository) FindKeuskupanByKodeIncludeDeleted(ctx context.Context, kode int) (*ent.Keuskupan, error) {
	return r.client.Keuskupan.Query().
		Where(keuskupan.KodeEQ(kode)).
		Order(ent.Desc(keuskupan.FieldCreatedAt), ent.Desc(keuskupan.FieldID)).
		First(ctx)
}

// FindKeuskupanBySlugIncludeDeleted returns a Keuskupan by slug, including soft-deleted rows.
func (r *Repository) FindKeuskupanBySlugIncludeDeleted(ctx context.Context, slug string) (*ent.Keuskupan, error) {
	return r.client.Keuskupan.Query().
		Where(keuskupan.SlugEQ(slug)).
		Order(ent.Desc(keuskupan.FieldCreatedAt), ent.Desc(keuskupan.FieldID)).
		First(ctx)
}

// CreateKeuskupan inserts a new Keuskupan.
func (r *Repository) CreateKeuskupan(ctx context.Context, in KeuskupanInput) (*ent.Keuskupan, error) {
	return r.client.Keuskupan.Create().
		SetKode(in.Kode).
		SetSlug(in.Slug).
		SetNama(in.Nama).
		SetNillableUskup(in.Uskup).
		SetNillableAlamat(in.Alamat).
		SetNillableKotaID(in.KotaID).
		SetNillableKecamatanID(in.KecamatanID).
		SetNillableKelurahanID(in.KelurahanID).
		SetNillableTelepon(in.Telepon).
		SetNillableFax(in.Fax).
		SetNillableEmail(in.Email).
		SetNillableWebsite(in.Website).
		SetNillableLatitude(in.Latitude).
		SetNillableLongitude(in.Longitude).
		SetActive(in.Active).
		Save(ctx)
}

// ReactivateKeuskupan restores a soft-deleted Keuskupan with new field values.
func (r *Repository) ReactivateKeuskupan(ctx context.Context, id uuid.UUID, in KeuskupanInput) (*ent.Keuskupan, error) {
	upd := r.client.Keuskupan.UpdateOneID(id).
		ClearDeletedAt().
		SetKode(in.Kode).
		SetSlug(in.Slug).
		SetNama(in.Nama).
		SetActive(in.Active)
	setOrClearString(in.Uskup, upd.SetUskup, upd.ClearUskup)
	setOrClearString(in.Alamat, upd.SetAlamat, upd.ClearAlamat)
	setOrClearKeuskupanUUID(in.KotaID, upd.SetKotaID, upd.ClearKotaID)
	setOrClearKeuskupanUUID(in.KecamatanID, upd.SetKecamatanID, upd.ClearKecamatanID)
	setOrClearKeuskupanUUID(in.KelurahanID, upd.SetKelurahanID, upd.ClearKelurahanID)
	setOrClearString(in.Telepon, upd.SetTelepon, upd.ClearTelepon)
	setOrClearString(in.Fax, upd.SetFax, upd.ClearFax)
	setOrClearString(in.Email, upd.SetEmail, upd.ClearEmail)
	setOrClearString(in.Website, upd.SetWebsite, upd.ClearWebsite)
	if in.Latitude != nil && in.Longitude != nil {
		upd.SetLatitude(*in.Latitude).SetLongitude(*in.Longitude)
	} else {
		upd.ClearLatitude().ClearLongitude()
	}
	return upd.Save(ctx)
}

// UpdateKeuskupan updates mutable fields of a Keuskupan.
func (r *Repository) UpdateKeuskupan(ctx context.Context, id uuid.UUID, in KeuskupanUpdate) (*ent.Keuskupan, error) {
	upd := r.client.Keuskupan.UpdateOneID(id)
	if in.Kode != nil {
		upd.SetKode(*in.Kode)
	}
	if in.Slug != nil {
		upd.SetSlug(*in.Slug)
	}
	if in.Nama != nil {
		upd.SetNama(*in.Nama)
	}
	if in.Uskup != nil {
		setOrClearString(in.Uskup, upd.SetUskup, upd.ClearUskup)
	}
	if in.Alamat != nil {
		setOrClearString(in.Alamat, upd.SetAlamat, upd.ClearAlamat)
	}
	if in.KotaID != nil {
		setOrClearKeuskupanUUID(in.KotaID, upd.SetKotaID, upd.ClearKotaID)
	}
	if in.KecamatanID != nil {
		setOrClearKeuskupanUUID(in.KecamatanID, upd.SetKecamatanID, upd.ClearKecamatanID)
	}
	if in.KelurahanID != nil {
		setOrClearKeuskupanUUID(in.KelurahanID, upd.SetKelurahanID, upd.ClearKelurahanID)
	}
	if in.Telepon != nil {
		setOrClearString(in.Telepon, upd.SetTelepon, upd.ClearTelepon)
	}
	if in.Fax != nil {
		setOrClearString(in.Fax, upd.SetFax, upd.ClearFax)
	}
	if in.Email != nil {
		setOrClearString(in.Email, upd.SetEmail, upd.ClearEmail)
	}
	if in.Website != nil {
		setOrClearString(in.Website, upd.SetWebsite, upd.ClearWebsite)
	}
	if in.ClearCoordinates {
		upd.ClearLatitude().ClearLongitude()
	} else {
		if in.Latitude != nil {
			upd.SetLatitude(*in.Latitude)
		}
		if in.Longitude != nil {
			upd.SetLongitude(*in.Longitude)
		}
	}
	if in.Active != nil {
		upd.SetActive(*in.Active)
	}
	return upd.Save(ctx)
}

// SoftDeleteKeuskupan sets deleted_at and marks the Keuskupan inactive.
func (r *Repository) SoftDeleteKeuskupan(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.client.Keuskupan.UpdateOneID(id).
		SetDeletedAt(at).
		SetActive(false).
		Exec(ctx)
}

// HasActiveParokiByKeuskupan reports whether any non-deleted active Paroki references keuskupanID.
func (r *Repository) HasActiveParokiByKeuskupan(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return r.client.Paroki.Query().
		Where(paroki.KeuskupanIDEQ(keuskupanID), paroki.ActiveEQ(true), paroki.DeletedAtIsNil()).
		Exist(ctx)
}

// HasParokiByKeuskupan reports whether any non-deleted Paroki references keuskupanID.
func (r *Repository) HasParokiByKeuskupan(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return r.client.Paroki.Query().
		Where(paroki.KeuskupanIDEQ(keuskupanID), paroki.DeletedAtIsNil()).
		Exist(ctx)
}

// SyncKeuskupanUskup updates the denormalized uskup display name on a non-deleted Keuskupan.
func (r *Repository) SyncKeuskupanUskup(ctx context.Context, id uuid.UUID, uskup *string) error {
	upd := r.client.Keuskupan.Update().
		Where(keuskupan.IDEQ(id), keuskupan.DeletedAtIsNil())
	if uskup == nil || *uskup == "" {
		upd.ClearUskup()
	} else {
		upd.SetUskup(*uskup)
	}
	_, err := upd.Save(ctx)
	return err
}

// HasUmatSakramenByKeuskupan reports whether any UmatSakramen references keuskupanID.
func (r *Repository) HasUmatSakramenByKeuskupan(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return r.client.UmatSakramen.Query().
		Where(umatsakramen.KeuskupanIDEQ(keuskupanID)).
		Exist(ctx)
}

// HasTenantByKeuskupan reports whether any non-deleted Tenant references keuskupanID.
func (r *Repository) HasTenantByKeuskupan(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return r.client.Tenant.Query().
		Where(tenant.KeuskupanIDEQ(keuskupanID), tenant.DeletedAtIsNil()).
		Exist(ctx)
}

func setOrClearKeuskupanUUID(val *uuid.UUID, setFn func(uuid.UUID) *ent.KeuskupanUpdateOne, clearFn func() *ent.KeuskupanUpdateOne) {
	if val == nil || *val == uuid.Nil {
		clearFn()
		return
	}
	setFn(*val)
}

func setOrClearString(val *string, setFn func(string) *ent.KeuskupanUpdateOne, clearFn func() *ent.KeuskupanUpdateOne) {
	if val == nil || *val == "" {
		clearFn()
		return
	}
	setFn(*val)
}
