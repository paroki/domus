package repo

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/cantussetlist"
	"github.com/paroki/domus/ent/cantussetlistitem"
	"github.com/paroki/domus/ent/predicate"
	"github.com/paroki/domus/internal/cantus/domain"
)

// CreateSetlistInput holds fields to create a CantusSetlist row.
type CreateSetlistInput struct {
	ParokiID    uuid.UUID
	OrgID       *uuid.UUID
	Title       string
	Description *string
}

// UpdateSetlistInput holds fields to update a CantusSetlist row.
type UpdateSetlistInput struct {
	Title            *string
	Description      *string
	ClearDescription bool
}

// CreateSetlistItemInput holds fields to create a CantusSetlistItem row.
type CreateSetlistItemInput struct {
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

// UpdateSetlistItemInput holds fields to update a CantusSetlistItem row.
type UpdateSetlistItemInput struct {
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

// SearchSetlists returns non-deleted CantusSetlist rows within parokiID ordered by (created_at DESC, id DESC).
func (r *Repository) SearchSetlists(
	ctx context.Context,
	parokiID uuid.UUID,
	q string,
	filter domain.CantusSetlistSearchFilter,
	myOrgIDs []uuid.UUID,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.CantusSetlist, error) {
	query := r.client.CantusSetlist.Query().Where(
		cantussetlist.ParokiIDEQ(parokiID),
		cantussetlist.DeletedAtIsNil(),
	)

	if q != "" {
		query = query.Where(cantussetlist.Or(
			cantussetlist.TitleContainsFold(q),
			cantussetlist.DescriptionContainsFold(q),
		))
	}
	if filter.OrgID != nil && *filter.OrgID != uuid.Nil {
		query = query.Where(cantussetlist.OrgIDEQ(*filter.OrgID))
	}
	if filter.ParokiWideOnly != nil && *filter.ParokiWideOnly {
		query = query.Where(cantussetlist.OrgIDIsNil())
	}
	if filter.MyOrgsOnly != nil && *filter.MyOrgsOnly {
		if len(myOrgIDs) == 0 {
			return []*ent.CantusSetlist{}, nil
		}
		query = query.Where(cantussetlist.OrgIDIn(myOrgIDs...))
	}
	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(cantussetlist.Or(
			cantussetlist.CreatedAtLT(*cursorCreatedAt),
			cantussetlist.And(cantussetlist.CreatedAtEQ(*cursorCreatedAt), cantussetlist.IDLT(*cursorID)),
		))
	}

	return query.Order(ent.Desc(cantussetlist.FieldCreatedAt), ent.Desc(cantussetlist.FieldID)).
		Limit(limit).
		All(ctx)
}

// CountSetlistItemsBySetlistIDs returns item counts keyed by setlist_id for the given IDs.
func (r *Repository) CountSetlistItemsBySetlistIDs(ctx context.Context, parokiID uuid.UUID, setlistIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	counts := make(map[uuid.UUID]int, len(setlistIDs))
	if len(setlistIDs) == 0 {
		return counts, nil
	}
	var rows []struct {
		SetlistID uuid.UUID `json:"setlist_id"`
		Count     int       `json:"count"`
	}
	err := r.client.CantusSetlistItem.Query().
		Where(
			cantussetlistitem.ParokiIDEQ(parokiID),
			cantussetlistitem.SetlistIDIn(setlistIDs...),
		).
		GroupBy(cantussetlistitem.FieldSetlistID).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.SetlistID] = row.Count
	}
	return counts, nil
}

// FindSetlistByID returns a non-deleted CantusSetlist by parokiID and setlistID.
func (r *Repository) FindSetlistByID(ctx context.Context, parokiID, setlistID uuid.UUID) (*ent.CantusSetlist, error) {
	return r.client.CantusSetlist.Query().
		Where(
			cantussetlist.IDEQ(setlistID),
			cantussetlist.ParokiIDEQ(parokiID),
			cantussetlist.DeletedAtIsNil(),
		).
		Only(ctx)
}

// LockSetlistByID returns a non-deleted CantusSetlist locked FOR UPDATE inside a transaction.
func (r *Repository) LockSetlistByID(ctx context.Context, parokiID, setlistID uuid.UUID) (*ent.CantusSetlist, error) {
	return r.client.CantusSetlist.Query().
		Where(
			cantussetlist.IDEQ(setlistID),
			cantussetlist.ParokiIDEQ(parokiID),
			cantussetlist.DeletedAtIsNil(),
			predicate.CantusSetlist(func(s *sql.Selector) {
				s.ForUpdate()
			}),
		).
		Only(ctx)
}

// ListSetlistItems returns all CantusSetlistItem rows for setlistID ordered by urutan ASC, created_at ASC.
func (r *Repository) ListSetlistItems(ctx context.Context, parokiID, setlistID uuid.UUID) ([]*ent.CantusSetlistItem, error) {
	return r.client.CantusSetlistItem.Query().
		Where(
			cantussetlistitem.ParokiIDEQ(parokiID),
			cantussetlistitem.SetlistIDEQ(setlistID),
		).
		Order(ent.Asc(cantussetlistitem.FieldUrutan), ent.Asc(cantussetlistitem.FieldCreatedAt)).
		All(ctx)
}

// CreateSetlist inserts a new CantusSetlist row.
func (r *Repository) CreateSetlist(ctx context.Context, input CreateSetlistInput) (*ent.CantusSetlist, error) {
	q := r.client.CantusSetlist.Create().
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

// UpdateSetlist modifies an existing CantusSetlist row.
func (r *Repository) UpdateSetlist(ctx context.Context, setlistID uuid.UUID, input UpdateSetlistInput) (*ent.CantusSetlist, error) {
	q := r.client.CantusSetlist.UpdateOneID(setlistID)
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

// SoftDeleteSetlist marks a non-deleted CantusSetlist as deleted.
func (r *Repository) SoftDeleteSetlist(ctx context.Context, parokiID, setlistID uuid.UUID) (int, error) {
	return r.client.CantusSetlist.Update().
		Where(
			cantussetlist.IDEQ(setlistID),
			cantussetlist.ParokiIDEQ(parokiID),
			cantussetlist.DeletedAtIsNil(),
		).
		SetDeletedAt(time.Now().UTC()).
		Save(ctx)
}

// FindSetlistItemByID returns a CantusSetlistItem belonging to parokiID and setlistID.
func (r *Repository) FindSetlistItemByID(ctx context.Context, parokiID, setlistID, itemID uuid.UUID) (*ent.CantusSetlistItem, error) {
	return r.client.CantusSetlistItem.Query().
		Where(
			cantussetlistitem.IDEQ(itemID),
			cantussetlistitem.ParokiIDEQ(parokiID),
			cantussetlistitem.SetlistIDEQ(setlistID),
		).
		Only(ctx)
}

// CreateSetlistItem inserts a new CantusSetlistItem row.
func (r *Repository) CreateSetlistItem(ctx context.Context, input CreateSetlistItemInput) (*ent.CantusSetlistItem, error) {
	q := r.client.CantusSetlistItem.Create().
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

// UpdateSetlistItem modifies an existing CantusSetlistItem row.
func (r *Repository) UpdateSetlistItem(ctx context.Context, itemID uuid.UUID, input UpdateSetlistItemInput) (*ent.CantusSetlistItem, error) {
	q := r.client.CantusSetlistItem.UpdateOneID(itemID)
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

// DeleteSetlistItem hard-deletes a CantusSetlistItem row by ID.
func (r *Repository) DeleteSetlistItem(ctx context.Context, itemID uuid.UUID) error {
	return r.client.CantusSetlistItem.DeleteOneID(itemID).Exec(ctx)
}

// UpdateSetlistItemUrutan updates the urutan of a single CantusSetlistItem.
func (r *Repository) UpdateSetlistItemUrutan(ctx context.Context, parokiID, setlistID, itemID uuid.UUID, urutan int) error {
	_, err := r.client.CantusSetlistItem.Update().
		Where(
			cantussetlistitem.IDEQ(itemID),
			cantussetlistitem.ParokiIDEQ(parokiID),
			cantussetlistitem.SetlistIDEQ(setlistID),
		).
		SetUrutan(urutan).
		Save(ctx)
	return err
}

// IsCantusInUse reports whether cantusID is referenced by any item of a non-deleted CantusSetlist.
func (r *Repository) IsCantusInUse(ctx context.Context, cantusID uuid.UUID) (bool, error) {
	return r.client.CantusSetlistItem.Query().
		Where(
			cantussetlistitem.CantusIDEQ(cantusID),
			cantussetlistitem.HasSetlistWith(cantussetlist.DeletedAtIsNil()),
		).
		Exist(ctx)
}

// IsOrgInUse reports whether orgID owns any non-deleted CantusSetlist.
func (r *Repository) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return r.client.CantusSetlist.Query().
		Where(
			cantussetlist.OrgIDEQ(orgID),
			cantussetlist.DeletedAtIsNil(),
		).
		Exist(ctx)
}
