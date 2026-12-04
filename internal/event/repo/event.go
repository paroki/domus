package repo

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/ent/orgmember"
	"github.com/paroki/domus/ent/predicate"
	"github.com/paroki/domus/ent/schema"
)

// CreateEventInput holds fields for creating an Event.
type CreateEventInput struct {
	ParokiID           uuid.UUID
	OrgID              *uuid.UUID
	CreatedBy          uuid.UUID
	Title              string
	Jenis              *string
	Description        *string
	Note               *string
	Location           *string
	LocationURL        *string
	PlaceID            *uuid.UUID
	CoverURL           *string
	CoverS3Key         *string
	Attachments        []schema.EventAttachmentItem
	StartAt            time.Time
	EndAt              time.Time
	Visibility         event.Visibility
	RsvpEnabled        bool
	RsvpDeadline       *time.Time
	SeriesID           *uuid.UUID
	RecurrenceFreq     *event.RecurrenceFreq
	RecurrenceInterval *int
	RecurrenceUntil    *time.Time
	SeriesIndex        *int
	SeriesCount        *int
	SetlistID          *uuid.UUID
}

// SearchEventsInput holds query filters and pagination for SearchEvents.
type SearchEventsInput struct {
	ParokiID       uuid.UUID
	MemberOrgIDs   []uuid.UUID
	OrgID          *uuid.UUID
	ParokiWideOnly bool
	Jenis          string
	Visibility     string
	Status         string
	MyOrgsOnly     bool
	UserScope      bool
	From           *time.Time
	To             *time.Time
	EndFrom        *time.Time
	SeriesID       *uuid.UUID
	EventIDs       []uuid.UUID
	Q              string
	CursorAt       *time.Time
	CursorID       *uuid.UUID
	Limit          int
}

// ListScheduledEventsBetween returns non-deleted scheduled events with start_at in [from, to].
func (r *Repository) ListScheduledEventsBetween(ctx context.Context, from, to time.Time) ([]*ent.Event, error) {
	return r.client.Event.Query().
		Where(
			event.DeletedAtIsNil(),
			event.StatusEQ(event.StatusScheduled),
			event.StartAtGTE(from),
			event.StartAtLTE(to),
		).
		Order(event.ByStartAt(sql.OrderAsc())).
		All(ctx)
}

// SearchEvents returns paginated non-deleted events visible to the caller in parokiID.

// ListActiveOrgMemberUserIDs returns active member user IDs for orgID.
func (r *Repository) ListActiveOrgMemberUserIDs(ctx context.Context, orgID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.client.OrgMember.Query().
		Where(orgmember.OrgIDEQ(orgID), orgmember.StatusEQ(orgmember.StatusActive)).
		Select(orgmember.FieldUserID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.UserID)
	}
	return ids, nil
}
func (r *Repository) SearchEvents(ctx context.Context, in SearchEventsInput) ([]*ent.Event, error) {
	query := r.client.Event.Query().
		Where(event.ParokiIDEQ(in.ParokiID), event.DeletedAtIsNil())

	if in.MyOrgsOnly {
		if len(in.MemberOrgIDs) == 0 {
			return []*ent.Event{}, nil
		}
		query = query.Where(event.OrgIDIn(in.MemberOrgIDs...))
	} else if in.UserScope {
		visPreds := []predicate.Event{
			event.And(event.OrgIDIsNil(), event.VisibilityEQ(event.VisibilityPublic)),
		}
		if len(in.MemberOrgIDs) > 0 {
			visPreds = append(visPreds, event.OrgIDIn(in.MemberOrgIDs...))
		}
		query = query.Where(event.Or(visPreds...))
	} else {
		var visPreds []predicate.Event
		visPreds = append(visPreds, event.VisibilityEQ(event.VisibilityPublic))
		if len(in.MemberOrgIDs) > 0 {
			visPreds = append(visPreds, event.OrgIDIn(in.MemberOrgIDs...))
		}
		query = query.Where(event.Or(visPreds...))
	}

	if in.OrgID != nil {
		query = query.Where(event.OrgIDEQ(*in.OrgID))
	}
	if in.ParokiWideOnly {
		query = query.Where(event.OrgIDIsNil())
	}
	if in.Jenis != "" {
		query = query.Where(event.JenisEQ(in.Jenis))
	}
	if in.EventIDs != nil {
		if len(in.EventIDs) == 0 {
			return []*ent.Event{}, nil
		}
		query = query.Where(event.IDIn(in.EventIDs...))
	}
	if in.Visibility != "" {
		query = query.Where(event.VisibilityEQ(event.Visibility(in.Visibility)))
	}
	if in.Status != "" {
		query = query.Where(event.StatusEQ(event.Status(in.Status)))
	}
	if in.From != nil {
		query = query.Where(event.StartAtGTE(in.From.UTC()))
	}
	if in.To != nil {
		query = query.Where(event.StartAtLTE(in.To.UTC()))
	}
	if in.EndFrom != nil {
		query = query.Where(event.EndAtGTE(in.EndFrom.UTC()))
	}
	if in.SeriesID != nil {
		query = query.Where(event.SeriesIDEQ(*in.SeriesID))
	}
	if in.Q != "" {
		query = query.Where(event.Or(
			event.TitleContainsFold(in.Q),
			event.DescriptionContainsFold(in.Q),
			event.NoteContainsFold(in.Q),
			event.LocationContainsFold(in.Q),
		))
	}
	if in.CursorAt != nil && in.CursorID != nil {
		cursorAt := in.CursorAt.UTC()
		query = query.Where(event.Or(
			event.StartAtGT(cursorAt),
			event.And(event.StartAtEQ(cursorAt), event.IDGT(*in.CursorID)),
		))
	}

	return query.
		Order(event.ByStartAt(sql.OrderAsc()), event.ByID(sql.OrderAsc())).
		Limit(in.Limit).
		All(ctx)
}

// SearchEvents returns paginated non-deleted events visible to the caller in parokiID.

// FindEventInParoki returns a non-deleted Event belonging to parokiID.
func (r *Repository) FindEventInParoki(ctx context.Context, parokiID, eventID uuid.UUID) (*ent.Event, error) {
	return r.client.Event.Query().
		Where(event.IDEQ(eventID), event.ParokiIDEQ(parokiID), event.DeletedAtIsNil()).
		Only(ctx)
}

func (r *Repository) buildEventCreate(in CreateEventInput) *ent.EventCreate {
	q := r.client.Event.Create().
		SetParokiID(in.ParokiID).
		SetCreatedBy(in.CreatedBy).
		SetTitle(in.Title).
		SetStartAt(in.StartAt.UTC()).
		SetEndAt(in.EndAt.UTC()).
		SetVisibility(in.Visibility).
		SetRsvpEnabled(in.RsvpEnabled).
		SetStatus(event.StatusScheduled)

	if in.OrgID != nil {
		q.SetOrgID(*in.OrgID)
	}
	if in.Jenis != nil && *in.Jenis != "" {
		q.SetJenis(*in.Jenis)
	}
	if in.Description != nil && *in.Description != "" {
		q.SetDescription(*in.Description)
	}
	if in.Note != nil && *in.Note != "" {
		q.SetNote(*in.Note)
	}
	if in.Location != nil && *in.Location != "" {
		q.SetLocation(*in.Location)
	}
	if in.LocationURL != nil && *in.LocationURL != "" {
		q.SetLocationURL(*in.LocationURL)
	}
	if in.CoverURL != nil && *in.CoverURL != "" {
		q.SetCoverURL(*in.CoverURL)
	}
	if in.CoverS3Key != nil && *in.CoverS3Key != "" {
		q.SetCoverS3Key(*in.CoverS3Key)
	}
	if len(in.Attachments) > 0 {
		q.SetAttachments(in.Attachments)
	}
	if in.RsvpDeadline != nil {
		q.SetRsvpDeadline(in.RsvpDeadline.UTC())
	}
	if in.SeriesID != nil {
		q.SetSeriesID(*in.SeriesID)
	}
	if in.RecurrenceFreq != nil {
		q.SetRecurrenceFreq(*in.RecurrenceFreq)
	}
	if in.RecurrenceInterval != nil {
		q.SetRecurrenceInterval(*in.RecurrenceInterval)
	}
	if in.RecurrenceUntil != nil {
		q.SetRecurrenceUntil(in.RecurrenceUntil.UTC())
	}
	if in.SeriesIndex != nil {
		q.SetSeriesIndex(*in.SeriesIndex)
	}
	if in.SeriesCount != nil {
		q.SetSeriesCount(*in.SeriesCount)
	}
	if in.SetlistID != nil && *in.SetlistID != uuid.Nil {
		q.SetSetlistID(*in.SetlistID)
	}
	if in.PlaceID != nil && *in.PlaceID != uuid.Nil {
		q.SetPlaceID(*in.PlaceID)
	}
	return q
}

// CreateEvent inserts a new Event row.
func (r *Repository) CreateEvent(ctx context.Context, in CreateEventInput) (*ent.Event, error) {
	return r.buildEventCreate(in).Save(ctx)
}

// CreateEventsBulk inserts multiple Event rows atomically inside a transaction.
func (r *Repository) CreateEventsBulk(ctx context.Context, inputs []CreateEventInput) ([]*ent.Event, error) {
	if len(inputs) == 0 {
		return []*ent.Event{}, nil
	}
	var created []*ent.Event
	err := r.WithTx(ctx, func(txRepo *Repository) error {
		builders := make([]*ent.EventCreate, 0, len(inputs))
		for _, in := range inputs {
			builders = append(builders, txRepo.buildEventCreate(in))
		}
		rows, err := txRepo.client.Event.CreateBulk(builders...).Save(ctx)
		if err != nil {
			return err
		}
		created = rows
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// ListFutureSeriesEvents returns non-deleted events in a series at or after fromStartAt, ordered chronologically.
func (r *Repository) ListFutureSeriesEvents(ctx context.Context, parokiID, seriesID uuid.UUID, fromStartAt time.Time) ([]*ent.Event, error) {
	return r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.StartAtGTE(fromStartAt.UTC()),
			event.DeletedAtIsNil(),
		).
		Order(event.ByStartAt(sql.OrderAsc()), event.ByID(sql.OrderAsc())).
		All(ctx)
}

// UpdateEventInput holds optional fields for updating an Event.
type UpdateEventInput struct {
	Title             *string
	Jenis             *string
	ClearJenis        bool
	Description       *string
	Note              *string
	ClearNote         bool
	Location          *string
	LocationURL       *string
	ClearLocationURL  bool
	CoverURL          *string
	CoverS3Key        *string
	ClearCover        bool
	Attachments       []schema.EventAttachmentItem
	SetAttachments    bool
	StartAt           *time.Time
	EndAt             *time.Time
	Visibility        *event.Visibility
	RsvpEnabled       *bool
	RsvpDeadline      *time.Time
	ClearRsvpDeadline bool
	Status            *event.Status
	SetlistID         *uuid.UUID
	ClearSetlistID    bool
	PlaceID           *uuid.UUID
	ClearPlaceID      bool
}

// UpdateEvent updates an existing Event row.
func (r *Repository) UpdateEvent(ctx context.Context, eventID uuid.UUID, in UpdateEventInput) (*ent.Event, error) {
	q := r.client.Event.UpdateOneID(eventID)
	if in.Title != nil {
		q.SetTitle(*in.Title)
	}
	if in.ClearJenis {
		q.ClearJenis()
	} else if in.Jenis != nil {
		q.SetJenis(*in.Jenis)
	}
	if in.Description != nil {
		if *in.Description == "" {
			q.ClearDescription()
		} else {
			q.SetDescription(*in.Description)
		}
	}
	if in.ClearNote {
		q.ClearNote()
	} else if in.Note != nil {
		if *in.Note == "" {
			q.ClearNote()
		} else {
			q.SetNote(*in.Note)
		}
	}
	if in.Location != nil {
		if *in.Location == "" {
			q.ClearLocation()
		} else {
			q.SetLocation(*in.Location)
		}
	}
	if in.ClearLocationURL {
		q.ClearLocationURL()
	} else if in.LocationURL != nil {
		if *in.LocationURL == "" {
			q.ClearLocationURL()
		} else {
			q.SetLocationURL(*in.LocationURL)
		}
	}
	if in.ClearCover {
		q.ClearCoverURL()
		q.ClearCoverS3Key()
	} else {
		if in.CoverURL != nil {
			if *in.CoverURL == "" {
				q.ClearCoverURL()
				q.ClearCoverS3Key()
			} else {
				q.SetCoverURL(*in.CoverURL)
			}
		}
		if in.CoverS3Key != nil {
			if *in.CoverS3Key == "" {
				q.ClearCoverS3Key()
			} else {
				q.SetCoverS3Key(*in.CoverS3Key)
			}
		}
	}
	if in.SetAttachments {
		if len(in.Attachments) == 0 {
			q.ClearAttachments()
		} else {
			q.SetAttachments(in.Attachments)
		}
	}
	if in.StartAt != nil {
		q.SetStartAt(in.StartAt.UTC())
	}
	if in.EndAt != nil {
		q.SetEndAt(in.EndAt.UTC())
	}
	if in.Visibility != nil {
		q.SetVisibility(*in.Visibility)
	}
	if in.RsvpEnabled != nil {
		q.SetRsvpEnabled(*in.RsvpEnabled)
	}
	if in.ClearRsvpDeadline {
		q.ClearRsvpDeadline()
	} else if in.RsvpDeadline != nil {
		q.SetRsvpDeadline(in.RsvpDeadline.UTC())
	}
	if in.Status != nil {
		q.SetStatus(*in.Status)
	}
	if in.ClearSetlistID {
		q.ClearSetlistID()
	} else if in.SetlistID != nil && *in.SetlistID != uuid.Nil {
		q.SetSetlistID(*in.SetlistID)
	}
	if in.ClearPlaceID {
		q.ClearPlaceID()
	} else if in.PlaceID != nil && *in.PlaceID != uuid.Nil {
		q.SetPlaceID(*in.PlaceID)
	}
	return q.Save(ctx)
}

// SoftDeleteEvent sets deleted_at on an Event row.
func (r *Repository) SoftDeleteEvent(ctx context.Context, eventID uuid.UUID, at time.Time) error {
	return r.client.Event.UpdateOneID(eventID).
		SetDeletedAt(at.UTC()).
		Exec(ctx)
}

// SoftDeleteFutureSeriesEvents soft-deletes all non-deleted events in a series at or after fromStartAt.
func (r *Repository) SoftDeleteFutureSeriesEvents(ctx context.Context, parokiID, seriesID uuid.UUID, fromStartAt, at time.Time) error {
	_, err := r.client.Event.Update().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.StartAtGTE(fromStartAt.UTC()),
			event.DeletedAtIsNil(),
		).
		SetDeletedAt(at.UTC()).
		Save(ctx)
	return err
}

// HasPublicEventUsingPlace reports whether any non-deleted public Event in parokiID references placeID.
func (r *Repository) HasPublicEventUsingPlace(ctx context.Context, parokiID, placeID uuid.UUID) (bool, error) {
	return r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.PlaceIDEQ(placeID),
			event.VisibilityEQ(event.VisibilityPublic),
			event.DeletedAtIsNil(),
		).
		Exist(ctx)
}

// IsSetlistInUse reports whether any non-deleted upcoming or ongoing scheduled Event in parokiID references setlistID.
func (r *Repository) IsSetlistInUse(ctx context.Context, parokiID, setlistID uuid.UUID, now time.Time) (bool, error) {
	return r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SetlistIDEQ(setlistID),
			event.DeletedAtIsNil(),
			event.StatusEQ(event.StatusScheduled),
			event.EndAtGTE(now.UTC()),
		).
		Exist(ctx)
}
