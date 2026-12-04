package repo

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/place"
	"github.com/paroki/domus/ent/predicate"
)

// Repository provides Ent persistence operations for Places.
type Repository struct {
	client *ent.Client
}

// New constructs a Place Repository backed by client.
func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// CreatePlaceInput holds validated persistence fields for creating a Place.
type CreatePlaceInput struct {
	ParokiID     uuid.UUID
	OrgID        *uuid.UUID
	CreatedBy    uuid.UUID
	Visibility   place.Visibility
	Name         string
	Address      *string
	Latitude     *float64
	Longitude    *float64
	RadiusMeters int
	MapURL       *string
	Notes        *string
}

// UpdatePlaceInput holds validated persistence fields for updating a Place.
type UpdatePlaceInput struct {
	UpdatedBy        uuid.UUID
	Visibility       *place.Visibility
	Name             *string
	Address          *string
	ClearAddress     bool
	Latitude         *float64
	Longitude        *float64
	ClearCoordinates bool
	RadiusMeters     *int
	MapURL           *string
	ClearMapURL      bool
	Notes            *string
	ClearNotes       bool
}

// SearchPlacesInput holds query parameters for searching visible Places.
type SearchPlacesInput struct {
	ParokiID       uuid.UUID
	MemberOrgIDs   []uuid.UUID
	OrgID          *uuid.UUID
	ParokiWideOnly bool
	Visibility     string
	MyOrgsOnly     bool
	UserScope      bool
	Q              string
	CursorAt       *time.Time
	CursorID       *uuid.UUID
	Limit          int
}

// Create inserts a new Place record.
func (r *Repository) Create(ctx context.Context, in CreatePlaceInput) (*ent.Place, error) {
	q := r.client.Place.Create().
		SetParokiID(in.ParokiID).
		SetCreatedBy(in.CreatedBy).
		SetUpdatedBy(in.CreatedBy).
		SetVisibility(in.Visibility).
		SetName(in.Name).
		SetRadiusMeters(in.RadiusMeters)

	if in.OrgID != nil {
		q.SetOrgID(*in.OrgID)
	}
	if in.Address != nil {
		q.SetAddress(*in.Address)
	}
	if in.Latitude != nil && in.Longitude != nil {
		q.SetLatitude(*in.Latitude)
		q.SetLongitude(*in.Longitude)
	}
	if in.MapURL != nil {
		q.SetMapURL(*in.MapURL)
	}
	if in.Notes != nil {
		q.SetNotes(*in.Notes)
	}
	return q.Save(ctx)
}

// Update modifies a non-deleted Place in parokiID.
func (r *Repository) Update(ctx context.Context, parokiID, placeID uuid.UUID, in UpdatePlaceInput) (*ent.Place, error) {
	q := r.client.Place.UpdateOneID(placeID).
		Where(place.ParokiIDEQ(parokiID), place.DeletedAtIsNil()).
		SetUpdatedBy(in.UpdatedBy)

	if in.Visibility != nil {
		q.SetVisibility(*in.Visibility)
	}
	if in.Name != nil {
		q.SetName(*in.Name)
	}
	if in.ClearAddress {
		q.ClearAddress()
	} else if in.Address != nil {
		q.SetAddress(*in.Address)
	}
	if in.ClearCoordinates {
		q.ClearLatitude()
		q.ClearLongitude()
	} else if in.Latitude != nil && in.Longitude != nil {
		q.SetLatitude(*in.Latitude)
		q.SetLongitude(*in.Longitude)
	}
	if in.RadiusMeters != nil {
		q.SetRadiusMeters(*in.RadiusMeters)
	}
	if in.ClearMapURL {
		q.ClearMapURL()
	} else if in.MapURL != nil {
		q.SetMapURL(*in.MapURL)
	}
	if in.ClearNotes {
		q.ClearNotes()
	} else if in.Notes != nil {
		q.SetNotes(*in.Notes)
	}

	return q.Save(ctx)
}

// SoftDelete marks a non-deleted Place in parokiID as deleted.
func (r *Repository) SoftDelete(ctx context.Context, parokiID, placeID, deletedBy uuid.UUID) error {
	return r.client.Place.UpdateOneID(placeID).
		Where(place.ParokiIDEQ(parokiID), place.DeletedAtIsNil()).
		SetDeletedAt(time.Now().UTC()).
		SetUpdatedBy(deletedBy).
		Exec(ctx)
}

// GetByID returns a Place in parokiID, optionally including soft-deleted rows.
func (r *Repository) GetByID(ctx context.Context, parokiID, placeID uuid.UUID, includeDeleted bool) (*ent.Place, error) {
	q := r.client.Place.Query().
		Where(place.IDEQ(placeID), place.ParokiIDEQ(parokiID))
	if !includeDeleted {
		q = q.Where(place.DeletedAtIsNil())
	}
	return q.Only(ctx)
}

// Search returns paginated non-deleted Places visible to the caller in parokiID ordered by -createdAt, -id.
func (r *Repository) Search(ctx context.Context, in SearchPlacesInput) ([]*ent.Place, error) {
	query := r.client.Place.Query().
		Where(place.ParokiIDEQ(in.ParokiID), place.DeletedAtIsNil())

	if in.MyOrgsOnly {
		if len(in.MemberOrgIDs) == 0 {
			return []*ent.Place{}, nil
		}
		query = query.Where(place.OrgIDIn(in.MemberOrgIDs...))
	} else if in.UserScope {
		visPreds := []predicate.Place{
			place.And(place.OrgIDIsNil(), place.VisibilityEQ(place.VisibilityPublic)),
		}
		if len(in.MemberOrgIDs) > 0 {
			visPreds = append(visPreds, place.OrgIDIn(in.MemberOrgIDs...))
		}
		query = query.Where(place.Or(visPreds...))
	} else {
		visPreds := []predicate.Place{
			place.VisibilityEQ(place.VisibilityPublic),
		}
		if len(in.MemberOrgIDs) > 0 {
			visPreds = append(visPreds, place.OrgIDIn(in.MemberOrgIDs...))
		}
		query = query.Where(place.Or(visPreds...))
	}

	if in.OrgID != nil {
		query = query.Where(place.OrgIDEQ(*in.OrgID))
	}
	if in.ParokiWideOnly {
		query = query.Where(place.OrgIDIsNil())
	}
	if in.Visibility != "" {
		query = query.Where(place.VisibilityEQ(place.Visibility(in.Visibility)))
	}
	if in.Q != "" {
		query = query.Where(place.Or(
			place.NameContainsFold(in.Q),
			place.AddressContainsFold(in.Q),
			place.NotesContainsFold(in.Q),
		))
	}
	if in.CursorAt != nil && in.CursorID != nil {
		cursorAt := in.CursorAt.UTC()
		query = query.Where(place.Or(
			place.CreatedAtLT(cursorAt),
			place.And(place.CreatedAtEQ(cursorAt), place.IDLT(*in.CursorID)),
		))
	}

	return query.
		Order(place.ByCreatedAt(sql.OrderDesc()), place.ByID(sql.OrderDesc())).
		Limit(in.Limit).
		All(ctx)
}

// ExistsActiveByOrgID reports whether any non-deleted Place references orgID.
func (r *Repository) ExistsActiveByOrgID(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return r.client.Place.Query().
		Where(place.OrgIDEQ(orgID), place.DeletedAtIsNil()).
		Exist(ctx)
}
