package repo

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/agentmemory"
	"github.com/paroki/domus/ent/agentsession"
	"github.com/paroki/domus/ent/cantussetlist"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/ent/keluarga"
	"github.com/paroki/domus/ent/lingkungan"
	"github.com/paroki/domus/ent/liturgibidang"
	"github.com/paroki/domus/ent/liturgipetugas"
	"github.com/paroki/domus/ent/lookup"
	"github.com/paroki/domus/ent/organization"
	"github.com/paroki/domus/ent/paroki"
	"github.com/paroki/domus/ent/place"
	"github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/ent/tenantmember"
	"github.com/paroki/domus/ent/umat"
	"github.com/paroki/domus/ent/umatsakramen"
	"github.com/paroki/domus/ent/wilayah"
)

// ParokiInput holds fields for creating or reactivating a Paroki.
type ParokiInput struct {
	KeuskupanID  uuid.UUID
	KevikepanID  *uuid.UUID
	IndukID      *uuid.UUID
	Kode         int
	Slug         string
	KodeResmi    *string
	Nama         string
	Pelindung    *string
	Pastor       *string
	Alamat       *string
	KotaID       *uuid.UUID
	KecamatanID  *uuid.UUID
	KelurahanID  *uuid.UUID
	Telepon      *string
	Fax          *string
	Email        *string
	Website      *string
	Latitude     *float64
	Longitude    *float64
	StatusParoki *string
	LogoS3Key    *string
	CoverS3Key   *string
	Active       bool
}

// ParokiUpdate holds optional mutable fields for updating a Paroki.
type ParokiUpdate struct {
	KeuskupanID      *uuid.UUID
	KevikepanID      *uuid.UUID
	IndukID          *uuid.UUID
	Kode             *int
	Slug             *string
	KodeResmi        *string
	Nama             *string
	Pelindung        *string
	Pastor           *string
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
	StatusParoki     *string
	LogoS3Key        *string
	CoverS3Key       *string
	Active           *bool
}

// SearchParoki returns non-deleted paroki matching optional filters and cursor.
func (r *Repository) SearchParoki(
	ctx context.Context,
	q string,
	kode *int,
	slug string,
	keuskupanID *uuid.UUID,
	kevikepanID *uuid.UUID,
	active *bool,
	memberUserID *uuid.UUID,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.Paroki, error) {
	query := r.client.Paroki.Query().Where(paroki.DeletedAtIsNil())
	if q != "" {
		query = query.Where(paroki.Or(
			paroki.SlugContainsFold(q),
			paroki.NamaContainsFold(q),
		))
	}
	if kode != nil {
		query = query.Where(paroki.KodeEQ(*kode))
	}
	if slug != "" {
		query = query.Where(paroki.SlugEqualFold(slug))
	}
	if keuskupanID != nil && *keuskupanID != uuid.Nil {
		query = query.Where(paroki.KeuskupanIDEQ(*keuskupanID))
	}
	if kevikepanID != nil && *kevikepanID != uuid.Nil {
		query = query.Where(paroki.KevikepanIDEQ(*kevikepanID))
	}
	if active != nil {
		query = query.Where(paroki.ActiveEQ(*active))
	}
	if memberUserID != nil && *memberUserID != uuid.Nil {
		tenants, err := r.client.Tenant.Query().
			Where(
				tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
				tenant.DeletedAtIsNil(),
				tenant.ParokiIDNotNil(),
				tenant.HasMembersWith(tenantmember.UserIDEQ(*memberUserID)),
			).
			All(ctx)
		if err != nil {
			return nil, err
		}
		if len(tenants) == 0 {
			return []*ent.Paroki{}, nil
		}
		parokiIDs := make([]uuid.UUID, 0, len(tenants))
		for _, t := range tenants {
			if t.ParokiID != nil {
				parokiIDs = append(parokiIDs, *t.ParokiID)
			}
		}
		query = query.Where(paroki.IDIn(parokiIDs...))
	}
	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(paroki.Or(
			paroki.CreatedAtLT(*cursorCreatedAt),
			paroki.And(
				paroki.CreatedAtEQ(*cursorCreatedAt),
				paroki.IDLT(*cursorID),
			),
		))
	}
	return query.
		Order(ent.Desc(paroki.FieldCreatedAt), ent.Desc(paroki.FieldID)).
		Limit(limit).
		All(ctx)
}

// FindParokiByID returns a non-deleted Paroki by ID.
func (r *Repository) FindParokiByID(ctx context.Context, id uuid.UUID) (*ent.Paroki, error) {
	return r.client.Paroki.Query().
		Where(paroki.IDEQ(id), paroki.DeletedAtIsNil()).
		Only(ctx)
}

// FindParokiByKode returns an active, non-deleted Paroki by kode.
func (r *Repository) FindParokiByKode(ctx context.Context, kode int) (*ent.Paroki, error) {
	return r.client.Paroki.Query().
		Where(
			paroki.KodeEQ(kode),
			paroki.DeletedAtIsNil(),
			paroki.ActiveEQ(true),
		).
		Only(ctx)
}

// FindParokiBySlug returns an active, non-deleted Paroki by normalized slug.
func (r *Repository) FindParokiBySlug(ctx context.Context, slug string) (*ent.Paroki, error) {
	return r.client.Paroki.Query().
		Where(
			paroki.SlugEQ(strings.ToLower(strings.TrimSpace(slug))),
			paroki.DeletedAtIsNil(),
			paroki.ActiveEQ(true),
		).
		Only(ctx)
}

// FindParokiByKodeIncludeDeleted returns a Paroki by kode, including soft-deleted rows.
func (r *Repository) FindParokiByKodeIncludeDeleted(ctx context.Context, kode int) (*ent.Paroki, error) {
	return r.client.Paroki.Query().
		Where(paroki.KodeEQ(kode)).
		Order(ent.Desc(paroki.FieldCreatedAt), ent.Desc(paroki.FieldID)).
		First(ctx)
}

// FindParokiBySlugIncludeDeleted returns a Paroki by slug, including soft-deleted rows.
func (r *Repository) FindParokiBySlugIncludeDeleted(ctx context.Context, slug string) (*ent.Paroki, error) {
	return r.client.Paroki.Query().
		Where(paroki.SlugEQ(slug)).
		Order(ent.Desc(paroki.FieldCreatedAt), ent.Desc(paroki.FieldID)).
		First(ctx)
}

// CreateParoki inserts a new Paroki.
func (r *Repository) CreateParoki(ctx context.Context, in ParokiInput) (*ent.Paroki, error) {
	return r.client.Paroki.Create().
		SetKeuskupanID(in.KeuskupanID).
		SetNillableKevikepanID(in.KevikepanID).
		SetNillableIndukID(in.IndukID).
		SetKode(in.Kode).
		SetSlug(in.Slug).
		SetNillableKodeResmi(in.KodeResmi).
		SetNama(in.Nama).
		SetNillablePelindung(in.Pelindung).
		SetNillablePastor(in.Pastor).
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
		SetNillableStatusParoki(in.StatusParoki).
		SetActive(in.Active).
		Save(ctx)
}

// ReactivateParoki restores a soft-deleted Paroki with new field values.
func (r *Repository) ReactivateParoki(ctx context.Context, id uuid.UUID, in ParokiInput) (*ent.Paroki, error) {
	upd := r.client.Paroki.UpdateOneID(id).
		ClearDeletedAt().
		SetKeuskupanID(in.KeuskupanID).
		SetKode(in.Kode).
		SetSlug(in.Slug).
		SetNama(in.Nama).
		SetActive(in.Active)
	setOrClearParokiUUID(in.KevikepanID, upd.SetKevikepanID, upd.ClearKevikepanID)
	setOrClearParokiUUID(in.IndukID, upd.SetIndukID, upd.ClearIndukID)
	setOrClearParokiString(in.KodeResmi, upd.SetKodeResmi, upd.ClearKodeResmi)
	setOrClearParokiString(in.Pelindung, upd.SetPelindung, upd.ClearPelindung)
	setOrClearParokiString(in.Pastor, upd.SetPastor, upd.ClearPastor)
	setOrClearParokiString(in.Alamat, upd.SetAlamat, upd.ClearAlamat)
	setOrClearParokiUUID(in.KotaID, upd.SetKotaID, upd.ClearKotaID)
	setOrClearParokiUUID(in.KecamatanID, upd.SetKecamatanID, upd.ClearKecamatanID)
	setOrClearParokiUUID(in.KelurahanID, upd.SetKelurahanID, upd.ClearKelurahanID)
	setOrClearParokiString(in.Telepon, upd.SetTelepon, upd.ClearTelepon)
	setOrClearParokiString(in.Fax, upd.SetFax, upd.ClearFax)
	setOrClearParokiString(in.Email, upd.SetEmail, upd.ClearEmail)
	setOrClearParokiString(in.Website, upd.SetWebsite, upd.ClearWebsite)
	if in.Latitude != nil && in.Longitude != nil {
		upd.SetLatitude(*in.Latitude).SetLongitude(*in.Longitude)
	} else {
		upd.ClearLatitude().ClearLongitude()
	}
	setOrClearParokiString(in.StatusParoki, upd.SetStatusParoki, upd.ClearStatusParoki)
	return upd.Save(ctx)
}

// UpdateParoki updates mutable fields of a Paroki.
func (r *Repository) UpdateParoki(ctx context.Context, id uuid.UUID, in ParokiUpdate) (*ent.Paroki, error) {
	upd := r.client.Paroki.UpdateOneID(id)
	if in.KeuskupanID != nil {
		upd.SetKeuskupanID(*in.KeuskupanID)
	}
	if in.KevikepanID != nil {
		setOrClearParokiUUID(in.KevikepanID, upd.SetKevikepanID, upd.ClearKevikepanID)
	}
	if in.IndukID != nil {
		setOrClearParokiUUID(in.IndukID, upd.SetIndukID, upd.ClearIndukID)
	}
	if in.Kode != nil {
		upd.SetKode(*in.Kode)
	}
	if in.Slug != nil {
		upd.SetSlug(*in.Slug)
	}
	if in.KodeResmi != nil {
		setOrClearParokiString(in.KodeResmi, upd.SetKodeResmi, upd.ClearKodeResmi)
	}
	if in.Nama != nil {
		upd.SetNama(*in.Nama)
	}
	if in.Pelindung != nil {
		setOrClearParokiString(in.Pelindung, upd.SetPelindung, upd.ClearPelindung)
	}
	if in.Pastor != nil {
		setOrClearParokiString(in.Pastor, upd.SetPastor, upd.ClearPastor)
	}
	if in.Alamat != nil {
		setOrClearParokiString(in.Alamat, upd.SetAlamat, upd.ClearAlamat)
	}
	if in.KotaID != nil {
		setOrClearParokiUUID(in.KotaID, upd.SetKotaID, upd.ClearKotaID)
	}
	if in.KecamatanID != nil {
		setOrClearParokiUUID(in.KecamatanID, upd.SetKecamatanID, upd.ClearKecamatanID)
	}
	if in.KelurahanID != nil {
		setOrClearParokiUUID(in.KelurahanID, upd.SetKelurahanID, upd.ClearKelurahanID)
	}
	if in.Telepon != nil {
		setOrClearParokiString(in.Telepon, upd.SetTelepon, upd.ClearTelepon)
	}
	if in.Fax != nil {
		setOrClearParokiString(in.Fax, upd.SetFax, upd.ClearFax)
	}
	if in.Email != nil {
		setOrClearParokiString(in.Email, upd.SetEmail, upd.ClearEmail)
	}
	if in.Website != nil {
		setOrClearParokiString(in.Website, upd.SetWebsite, upd.ClearWebsite)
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
	if in.StatusParoki != nil {
		setOrClearParokiString(in.StatusParoki, upd.SetStatusParoki, upd.ClearStatusParoki)
	}
	if in.LogoS3Key != nil {
		setOrClearParokiString(in.LogoS3Key, upd.SetLogoS3Key, upd.ClearLogoS3Key)
	}
	if in.CoverS3Key != nil {
		setOrClearParokiString(in.CoverS3Key, upd.SetCoverS3Key, upd.ClearCoverS3Key)
	}
	if in.Active != nil {
		upd.SetActive(*in.Active)
	}
	return upd.Save(ctx)
}

// SoftDeleteParoki sets deleted_at and marks the Paroki inactive.
func (r *Repository) SoftDeleteParoki(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.client.Paroki.UpdateOneID(id).
		SetDeletedAt(at).
		SetActive(false).
		Exec(ctx)
}

// SyncParokiPastor updates the denormalized pastor display name on a non-deleted Paroki.
func (r *Repository) SyncParokiPastor(ctx context.Context, id uuid.UUID, pastor *string) error {
	upd := r.client.Paroki.Update().
		Where(paroki.IDEQ(id), paroki.DeletedAtIsNil())
	if pastor == nil || *pastor == "" {
		upd.ClearPastor()
	} else {
		upd.SetPastor(*pastor)
	}
	_, err := upd.Save(ctx)
	return err
}

// HasChildParoki reports whether any non-deleted child Paroki references parokiID via induk_id.
func (r *Repository) HasChildParoki(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	return r.client.Paroki.Query().
		Where(paroki.IndukIDEQ(parokiID), paroki.DeletedAtIsNil()).
		Exist(ctx)
}

// HasParokiChildren reports whether any non-deleted child Paroki, Wilayah, Lingkungan, Lookup, Organization, Event, AgentSession, or AgentMemory belongs to parokiID.
func (r *Repository) HasParokiChildren(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	if has, err := r.HasChildParoki(ctx, parokiID); err != nil || has {
		return has, err
	}
	if has, err := r.client.Wilayah.Query().Where(wilayah.ParokiIDEQ(parokiID), wilayah.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Lingkungan.Query().Where(lingkungan.ParokiIDEQ(parokiID), lingkungan.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Lookup.Query().Where(lookup.ParokiIDEQ(parokiID), lookup.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Organization.Query().Where(organization.ParokiIDEQ(parokiID), organization.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Event.Query().Where(event.ParokiIDEQ(parokiID), event.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Place.Query().Where(place.ParokiIDEQ(parokiID), place.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.AgentSession.Query().Where(agentsession.ParokiIDEQ(parokiID), agentsession.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.AgentMemory.Query().Where(agentmemory.ParokiIDEQ(parokiID)).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Keluarga.Query().Where(keluarga.ParokiIDEQ(parokiID), keluarga.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Umat.Query().Where(umat.ParokiIDEQ(parokiID), umat.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.LiturgiBidang.Query().Where(liturgibidang.ParokiIDEQ(parokiID)).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.LiturgiPetugas.Query().Where(liturgipetugas.ParokiIDEQ(parokiID)).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.CantusSetlist.Query().Where(cantussetlist.ParokiIDEQ(parokiID), cantussetlist.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Tenant.Query().Where(tenant.ParokiIDEQ(parokiID), tenant.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	return r.client.UmatSakramen.Query().Where(umatsakramen.Or(
		umatsakramen.ParokiIDEQ(parokiID),
		umatsakramen.ParokiSakramenIDEQ(parokiID),
	)).Exist(ctx)
}

func setOrClearParokiUUID(val *uuid.UUID, setFn func(uuid.UUID) *ent.ParokiUpdateOne, clearFn func() *ent.ParokiUpdateOne) {
	if val == nil || *val == uuid.Nil {
		clearFn()
		return
	}
	setFn(*val)
}

func setOrClearParokiString(val *string, setFn func(string) *ent.ParokiUpdateOne, clearFn func() *ent.ParokiUpdateOne) {
	if val == nil || *val == "" {
		clearFn()
		return
	}
	setFn(*val)
}
