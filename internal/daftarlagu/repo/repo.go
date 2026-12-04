package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/daftarlagu"
	"github.com/paroki/domus/ent/daftarlaguitem"
	"github.com/paroki/domus/internal/daftarlagu/domain"
)

// Repository provides Ent persistence for Daftar Lagu and their song items.
type Repository struct {
	client *ent.Client
}

// New constructs a daftarlagu Repository.
func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// CreateDaftarLaguInput holds fields to create a DaftarLagu row.
type CreateDaftarLaguInput struct {
	ParokiID    uuid.UUID
	OrgID       *uuid.UUID
	Title       string
	Description *string
}

// UpdateDaftarLaguInput holds fields to update a DaftarLagu row.
type UpdateDaftarLaguInput struct {
	Title            *string
	Description      *string
	ClearDescription bool
}

// CreateItemInput holds fields to create a DaftarLaguItem row.
type CreateItemInput struct {
	ParokiID     uuid.UUID
	DaftarLaguID uuid.UUID
	Urutan       int
	Bagian       string
	CantusID     *uuid.UUID
	Sumber       *string
	Nomor        *string
	Judul        string
	NadaDasar    *string
	Note         *string
}

// UpdateItemInput holds fields to update a DaftarLaguItem row.
type UpdateItemInput struct {
	Urutan        *int
	Bagian        *string
	CantusID      *uuid.UUID
	ClearCantusID bool
	Sumber        *string
	ClearSumber   bool
	Nomor         *string
	ClearNomor    bool
	Judul         *string
	NadaDasar     *string
	ClearNada     bool
	Note          *string
	ClearNote     bool
}

// Search returns non-deleted DaftarLagu rows within parokiID ordered by (created_at DESC, id DESC).
func (r *Repository) Search(
	ctx context.Context,
	parokiID uuid.UUID,
	q string,
	filter domain.DaftarLaguSearchFilter,
	myOrgIDs []uuid.UUID,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.DaftarLagu, error) {
	query := r.client.DaftarLagu.Query().Where(
		daftarlagu.ParokiIDEQ(parokiID),
		daftarlagu.DeletedAtIsNil(),
	)

	if q != "" {
		query = query.Where(daftarlagu.Or(
			daftarlagu.TitleContainsFold(q),
			daftarlagu.DescriptionContainsFold(q),
		))
	}
	if filter.OrgID != nil && *filter.OrgID != uuid.Nil {
		query = query.Where(daftarlagu.OrgIDEQ(*filter.OrgID))
	}
	if filter.ParokiWideOnly != nil && *filter.ParokiWideOnly {
		query = query.Where(daftarlagu.OrgIDIsNil())
	}
	if filter.MyOrgsOnly != nil && *filter.MyOrgsOnly {
		if len(myOrgIDs) == 0 {
			return []*ent.DaftarLagu{}, nil
		}
		query = query.Where(daftarlagu.OrgIDIn(myOrgIDs...))
	}
	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(daftarlagu.Or(
			daftarlagu.CreatedAtLT(*cursorCreatedAt),
			daftarlagu.And(daftarlagu.CreatedAtEQ(*cursorCreatedAt), daftarlagu.IDLT(*cursorID)),
		))
	}

	return query.Order(ent.Desc(daftarlagu.FieldCreatedAt), ent.Desc(daftarlagu.FieldID)).
		Limit(limit).
		All(ctx)
}

// CountItemsByDaftarLaguIDs returns item counts keyed by daftar_lagu_id for the given IDs.
func (r *Repository) CountItemsByDaftarLaguIDs(ctx context.Context, parokiID uuid.UUID, daftarLaguIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	counts := make(map[uuid.UUID]int, len(daftarLaguIDs))
	if len(daftarLaguIDs) == 0 {
		return counts, nil
	}
	rows, err := r.client.DaftarLaguItem.Query().
		Where(
			daftarlaguitem.ParokiIDEQ(parokiID),
			daftarlaguitem.DaftarLaguIDIn(daftarLaguIDs...),
		).
		Select(daftarlaguitem.FieldDaftarLaguID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.DaftarLaguID]++
	}
	return counts, nil
}

// FindByID returns a non-deleted DaftarLagu by parokiID and daftarLaguID.
func (r *Repository) FindByID(ctx context.Context, parokiID, daftarLaguID uuid.UUID) (*ent.DaftarLagu, error) {
	return r.client.DaftarLagu.Query().
		Where(
			daftarlagu.IDEQ(daftarLaguID),
			daftarlagu.ParokiIDEQ(parokiID),
			daftarlagu.DeletedAtIsNil(),
		).
		Only(ctx)
}

// ListItems returns all DaftarLaguItem rows for daftarLaguID ordered by urutan ASC, created_at ASC.
func (r *Repository) ListItems(ctx context.Context, parokiID, daftarLaguID uuid.UUID) ([]*ent.DaftarLaguItem, error) {
	return r.client.DaftarLaguItem.Query().
		Where(
			daftarlaguitem.ParokiIDEQ(parokiID),
			daftarlaguitem.DaftarLaguIDEQ(daftarLaguID),
		).
		Order(ent.Asc(daftarlaguitem.FieldUrutan), ent.Asc(daftarlaguitem.FieldCreatedAt)).
		All(ctx)
}

// Create inserts a new DaftarLagu row.
func (r *Repository) Create(ctx context.Context, input CreateDaftarLaguInput) (*ent.DaftarLagu, error) {
	q := r.client.DaftarLagu.Create().
		SetParokiID(input.ParokiID).
		SetTitle(input.Title)
	if input.OrgID != nil && *input.OrgID != uuid.Nil {
		q.SetOrgID(*input.OrgID)
	}
	if input.Description != nil {
		q.SetDescription(*input.Description)
	}
	return q.Save(ctx)
}

// Update modifies an existing DaftarLagu row.
func (r *Repository) Update(ctx context.Context, daftarLaguID uuid.UUID, input UpdateDaftarLaguInput) (*ent.DaftarLagu, error) {
	q := r.client.DaftarLagu.UpdateOneID(daftarLaguID)
	if input.Title != nil {
		q.SetTitle(*input.Title)
	}
	if input.ClearDescription {
		q.ClearDescription()
	} else if input.Description != nil {
		q.SetDescription(*input.Description)
	}
	return q.Save(ctx)
}

// SoftDelete marks a non-deleted DaftarLagu as deleted.
func (r *Repository) SoftDelete(ctx context.Context, parokiID, daftarLaguID uuid.UUID) (int, error) {
	return r.client.DaftarLagu.Update().
		Where(
			daftarlagu.IDEQ(daftarLaguID),
			daftarlagu.ParokiIDEQ(parokiID),
			daftarlagu.DeletedAtIsNil(),
		).
		SetDeletedAt(time.Now().UTC()).
		Save(ctx)
}

// FindItemByID returns a DaftarLaguItem belonging to parokiID and daftarLaguID.
func (r *Repository) FindItemByID(ctx context.Context, parokiID, daftarLaguID, itemID uuid.UUID) (*ent.DaftarLaguItem, error) {
	return r.client.DaftarLaguItem.Query().
		Where(
			daftarlaguitem.IDEQ(itemID),
			daftarlaguitem.ParokiIDEQ(parokiID),
			daftarlaguitem.DaftarLaguIDEQ(daftarLaguID),
		).
		Only(ctx)
}

// CreateItem inserts a new DaftarLaguItem row.
func (r *Repository) CreateItem(ctx context.Context, input CreateItemInput) (*ent.DaftarLaguItem, error) {
	q := r.client.DaftarLaguItem.Create().
		SetParokiID(input.ParokiID).
		SetDaftarLaguID(input.DaftarLaguID).
		SetUrutan(input.Urutan).
		SetBagian(input.Bagian).
		SetJudul(input.Judul)
	if input.CantusID != nil && *input.CantusID != uuid.Nil {
		q.SetCantusID(*input.CantusID)
	}
	if input.Sumber != nil {
		q.SetSumber(*input.Sumber)
	}
	if input.Nomor != nil {
		q.SetNomor(*input.Nomor)
	}
	if input.NadaDasar != nil {
		q.SetNadaDasar(*input.NadaDasar)
	}
	if input.Note != nil {
		q.SetNote(*input.Note)
	}
	return q.Save(ctx)
}

// UpdateItem modifies an existing DaftarLaguItem row.
func (r *Repository) UpdateItem(ctx context.Context, itemID uuid.UUID, input UpdateItemInput) (*ent.DaftarLaguItem, error) {
	q := r.client.DaftarLaguItem.UpdateOneID(itemID)
	if input.Urutan != nil {
		q.SetUrutan(*input.Urutan)
	}
	if input.Bagian != nil {
		q.SetBagian(*input.Bagian)
	}
	if input.ClearCantusID {
		q.ClearCantusID()
	} else if input.CantusID != nil {
		q.SetCantusID(*input.CantusID)
	}
	if input.ClearSumber {
		q.ClearSumber()
	} else if input.Sumber != nil {
		q.SetSumber(*input.Sumber)
	}
	if input.ClearNomor {
		q.ClearNomor()
	} else if input.Nomor != nil {
		q.SetNomor(*input.Nomor)
	}
	if input.Judul != nil {
		q.SetJudul(*input.Judul)
	}
	if input.ClearNada {
		q.ClearNadaDasar()
	} else if input.NadaDasar != nil {
		q.SetNadaDasar(*input.NadaDasar)
	}
	if input.ClearNote {
		q.ClearNote()
	} else if input.Note != nil {
		q.SetNote(*input.Note)
	}
	return q.Save(ctx)
}

// DeleteItem hard-deletes a DaftarLaguItem row by ID.
func (r *Repository) DeleteItem(ctx context.Context, itemID uuid.UUID) error {
	return r.client.DaftarLaguItem.DeleteOneID(itemID).Exec(ctx)
}

// IsCantusInUse reports whether cantusID is referenced by any item of a non-deleted DaftarLagu.
func (r *Repository) IsCantusInUse(ctx context.Context, cantusID uuid.UUID) (bool, error) {
	return r.client.DaftarLaguItem.Query().
		Where(
			daftarlaguitem.CantusIDEQ(cantusID),
			daftarlaguitem.HasDaftarLaguWith(daftarlagu.DeletedAtIsNil()),
		).
		Exist(ctx)
}

// IsOrgInUse reports whether orgID owns any non-deleted DaftarLagu.
func (r *Repository) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return r.client.DaftarLagu.Query().
		Where(
			daftarlagu.OrgIDEQ(orgID),
			daftarlagu.DeletedAtIsNil(),
		).
		Exist(ctx)
}
