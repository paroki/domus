package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/setlist"
	"github.com/paroki/domus/ent/setlistitem"
	"github.com/paroki/domus/internal/setlist/domain"
)

// Repository provides Ent persistence for Master Setlists and their song items.
type Repository struct {
	client *ent.Client
}

// New constructs a setlist Repository.
func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// CreateSetlistInput holds fields to create a Setlist row.
type CreateSetlistInput struct {
	ParokiID    uuid.UUID
	OrgID       *uuid.UUID
	Title       string
	Description *string
}

// UpdateSetlistInput holds fields to update a Setlist row.
type UpdateSetlistInput struct {
	Title            *string
	Description      *string
	ClearDescription bool
}

// CreateItemInput holds fields to create a SetlistItem row.
type CreateItemInput struct {
	ParokiID  uuid.UUID
	SetlistID uuid.UUID
	Urutan    int
	Bagian    string
	CantusID  *uuid.UUID
	Sumber    *string
	Nomor     *string
	Judul     string
	NadaDasar *string
	Note      *string
}

// UpdateItemInput holds fields to update a SetlistItem row.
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

// Search returns non-deleted Setlist rows within parokiID ordered by (created_at DESC, id DESC).
func (r *Repository) Search(
	ctx context.Context,
	parokiID uuid.UUID,
	q string,
	filter domain.SetlistSearchFilter,
	myOrgIDs []uuid.UUID,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.Setlist, error) {
	query := r.client.Setlist.Query().Where(
		setlist.ParokiIDEQ(parokiID),
		setlist.DeletedAtIsNil(),
	)

	if q != "" {
		query = query.Where(setlist.Or(
			setlist.TitleContainsFold(q),
			setlist.DescriptionContainsFold(q),
		))
	}
	if filter.OrgID != nil && *filter.OrgID != uuid.Nil {
		query = query.Where(setlist.OrgIDEQ(*filter.OrgID))
	}
	if filter.ParokiWideOnly != nil && *filter.ParokiWideOnly {
		query = query.Where(setlist.OrgIDIsNil())
	}
	if filter.MyOrgsOnly != nil && *filter.MyOrgsOnly {
		if len(myOrgIDs) == 0 {
			return []*ent.Setlist{}, nil
		}
		query = query.Where(setlist.OrgIDIn(myOrgIDs...))
	}
	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(setlist.Or(
			setlist.CreatedAtLT(*cursorCreatedAt),
			setlist.And(setlist.CreatedAtEQ(*cursorCreatedAt), setlist.IDLT(*cursorID)),
		))
	}

	return query.Order(ent.Desc(setlist.FieldCreatedAt), ent.Desc(setlist.FieldID)).
		Limit(limit).
		All(ctx)
}

// CountItemsBySetlistIDs returns item counts keyed by setlist_id for the given setlist IDs.
func (r *Repository) CountItemsBySetlistIDs(ctx context.Context, parokiID uuid.UUID, setlistIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	counts := make(map[uuid.UUID]int, len(setlistIDs))
	if len(setlistIDs) == 0 {
		return counts, nil
	}
	rows, err := r.client.SetlistItem.Query().
		Where(
			setlistitem.ParokiIDEQ(parokiID),
			setlistitem.SetlistIDIn(setlistIDs...),
		).
		Select(setlistitem.FieldSetlistID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.SetlistID]++
	}
	return counts, nil
}

// FindByID returns a non-deleted Setlist by parokiID and setlistID.
func (r *Repository) FindByID(ctx context.Context, parokiID, setlistID uuid.UUID) (*ent.Setlist, error) {
	return r.client.Setlist.Query().
		Where(
			setlist.IDEQ(setlistID),
			setlist.ParokiIDEQ(parokiID),
			setlist.DeletedAtIsNil(),
		).
		Only(ctx)
}

// ListItems returns all SetlistItem rows for setlistID ordered by urutan ASC, created_at ASC.
func (r *Repository) ListItems(ctx context.Context, parokiID, setlistID uuid.UUID) ([]*ent.SetlistItem, error) {
	return r.client.SetlistItem.Query().
		Where(
			setlistitem.ParokiIDEQ(parokiID),
			setlistitem.SetlistIDEQ(setlistID),
		).
		Order(ent.Asc(setlistitem.FieldUrutan), ent.Asc(setlistitem.FieldCreatedAt)).
		All(ctx)
}

// Create inserts a new Setlist row.
func (r *Repository) Create(ctx context.Context, input CreateSetlistInput) (*ent.Setlist, error) {
	q := r.client.Setlist.Create().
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

// Update modifies an existing Setlist row.
func (r *Repository) Update(ctx context.Context, setlistID uuid.UUID, input UpdateSetlistInput) (*ent.Setlist, error) {
	q := r.client.Setlist.UpdateOneID(setlistID)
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

// SoftDelete marks a non-deleted Setlist as deleted.
func (r *Repository) SoftDelete(ctx context.Context, parokiID, setlistID uuid.UUID) (int, error) {
	return r.client.Setlist.Update().
		Where(
			setlist.IDEQ(setlistID),
			setlist.ParokiIDEQ(parokiID),
			setlist.DeletedAtIsNil(),
		).
		SetDeletedAt(time.Now().UTC()).
		Save(ctx)
}

// FindItemByID returns a SetlistItem belonging to parokiID and setlistID.
func (r *Repository) FindItemByID(ctx context.Context, parokiID, setlistID, itemID uuid.UUID) (*ent.SetlistItem, error) {
	return r.client.SetlistItem.Query().
		Where(
			setlistitem.IDEQ(itemID),
			setlistitem.ParokiIDEQ(parokiID),
			setlistitem.SetlistIDEQ(setlistID),
		).
		Only(ctx)
}

// CreateItem inserts a new SetlistItem row.
func (r *Repository) CreateItem(ctx context.Context, input CreateItemInput) (*ent.SetlistItem, error) {
	q := r.client.SetlistItem.Create().
		SetParokiID(input.ParokiID).
		SetSetlistID(input.SetlistID).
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

// UpdateItem modifies an existing SetlistItem row.
func (r *Repository) UpdateItem(ctx context.Context, itemID uuid.UUID, input UpdateItemInput) (*ent.SetlistItem, error) {
	q := r.client.SetlistItem.UpdateOneID(itemID)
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

// DeleteItem hard-deletes a SetlistItem row by ID.
func (r *Repository) DeleteItem(ctx context.Context, itemID uuid.UUID) error {
	return r.client.SetlistItem.DeleteOneID(itemID).Exec(ctx)
}

// IsCantusInUse reports whether cantusID is referenced by any item of a non-deleted Setlist.
func (r *Repository) IsCantusInUse(ctx context.Context, cantusID uuid.UUID) (bool, error) {
	return r.client.SetlistItem.Query().
		Where(
			setlistitem.CantusIDEQ(cantusID),
			setlistitem.HasSetlistWith(setlist.DeletedAtIsNil()),
		).
		Exist(ctx)
}

// IsOrgInUse reports whether orgID owns any non-deleted Setlist.
func (r *Repository) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return r.client.Setlist.Query().
		Where(
			setlist.OrgIDEQ(orgID),
			setlist.DeletedAtIsNil(),
		).
		Exist(ctx)
}
