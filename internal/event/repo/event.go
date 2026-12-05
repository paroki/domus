package repo

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/ent/eventcheckin"
	"github.com/paroki/domus/ent/eventguest"
	"github.com/paroki/domus/ent/eventrsvp"
	"github.com/paroki/domus/ent/orgmember"
	"github.com/paroki/domus/ent/predicate"
	"github.com/paroki/domus/ent/schema"
	"github.com/paroki/domus/ent/tenant"
)

// advisoryLockNamespaceEvent namespaces pg_advisory_xact_lock keys for the event feature.
const advisoryLockNamespaceEvent = int32(1)

// CreateEventInput holds fields for creating an Event.
type CreateEventInput struct {
	ParokiID              uuid.UUID
	OrgID                 *uuid.UUID
	CreatedBy             uuid.UUID
	Title                 string
	Jenis                 *string
	Description           *string
	Note                  *string
	Location              *string
	LocationURL           *string
	PlaceID               *uuid.UUID
	CoverURL              *string
	CoverS3Key            *string
	Attachments           []schema.EventAttachmentItem
	StartAt               time.Time
	EndAt                 time.Time
	Scope                 event.Scope
	CheckinEnabled        bool
	RequireApproval       bool
	MaxCapacity           *int
	ShareToken            *string
	VenueSecretVersion    int
	RsvpEnabled           bool
	RsvpDeadline          *time.Time
	SeriesID              *uuid.UUID
	RecurrenceFreq        *event.RecurrenceFreq
	RecurrenceInterval    *int
	RecurrenceByWeekday   []string
	RecurrenceWeekOfMonth *int
	RecurrenceUntil       *time.Time
	SeriesIndex           *int
	SeriesCount           *int
	SetlistID             *uuid.UUID
}

// SearchEventsInput holds query filters and pagination for SearchEvents.
type SearchEventsInput struct {
	ParokiID       uuid.UUID
	MemberOrgIDs   []uuid.UUID
	OrgID          *uuid.UUID
	ParokiWideOnly bool
	Jenis          string
	Scope          string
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
			event.And(event.OrgIDIsNil(), event.ScopeIn(event.ScopeParoki, event.ScopeTerbuka)),
		}
		if len(in.MemberOrgIDs) > 0 {
			visPreds = append(visPreds, event.OrgIDIn(in.MemberOrgIDs...))
		}
		query = query.Where(event.Or(visPreds...))
	} else {
		var visPreds []predicate.Event
		visPreds = append(visPreds, event.ScopeIn(event.ScopeParoki, event.ScopeTerbuka))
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
	if in.Scope != "" {
		query = query.Where(event.ScopeEQ(event.Scope(in.Scope)))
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
		SetScope(in.Scope).
		SetCheckinEnabled(in.CheckinEnabled).
		SetRequireApproval(in.RequireApproval).
		SetRsvpEnabled(in.RsvpEnabled).
		SetStatus(event.StatusScheduled)

	if in.MaxCapacity != nil {
		q.SetMaxCapacity(*in.MaxCapacity)
	}
	if in.ShareToken != nil && *in.ShareToken != "" {
		q.SetShareToken(*in.ShareToken)
	}
	if in.VenueSecretVersion > 0 {
		q.SetVenueSecretVersion(in.VenueSecretVersion)
	}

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
	if len(in.RecurrenceByWeekday) > 0 {
		q.SetRecurrenceByWeekday(in.RecurrenceByWeekday)
	}
	if in.RecurrenceWeekOfMonth != nil {
		q.SetRecurrenceWeekOfMonth(*in.RecurrenceWeekOfMonth)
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

// SeriesAnchorAndWatermark holds the earliest row and watermark across all rows (including soft-deleted) of a series.
type SeriesAnchorAndWatermark struct {
	Anchor         *ent.Event
	MaxStartAt     time.Time
	MaxSeriesIndex int
}

// AcquireSeriesLock acquires a transaction-scoped PostgreSQL advisory lock for seriesID.
func (r *Repository) AcquireSeriesLock(ctx context.Context, seriesID uuid.UUID) error {
	_, err := r.client.ExecContext(
		ctx,
		"SELECT pg_advisory_xact_lock($1, hashtext($2::text))",
		advisoryLockNamespaceEvent,
		seriesID.String(),
	)
	return err
}

// GetSeriesAnchorAndWatermark returns the earliest row (by series_index) and max start_at/series_index across all rows in seriesID (including soft-deleted).
func (r *Repository) GetSeriesAnchorAndWatermark(ctx context.Context, parokiID, seriesID uuid.UUID) (*SeriesAnchorAndWatermark, error) {
	base := r.client.Event.Query().
		Where(event.ParokiIDEQ(parokiID), event.SeriesIDEQ(seriesID))

	anchor, err := base.Clone().
		Order(event.BySeriesIndex(sql.OrderAsc()), event.ByStartAt(sql.OrderAsc()), event.ByID(sql.OrderAsc())).
		First(ctx)
	if err != nil {
		return nil, err
	}

	latestStart, err := base.Clone().
		Order(event.ByStartAt(sql.OrderDesc())).
		First(ctx)
	if err != nil {
		return nil, err
	}

	latestIdx, err := base.Clone().
		Order(event.BySeriesIndex(sql.OrderDesc())).
		First(ctx)
	if err != nil {
		return nil, err
	}

	maxIdx := 0
	if latestIdx.SeriesIndex != nil {
		maxIdx = *latestIdx.SeriesIndex
	}
	return &SeriesAnchorAndWatermark{
		Anchor:         anchor,
		MaxStartAt:     latestStart.StartAt,
		MaxSeriesIndex: maxIdx,
	}, nil
}

// GetLatestActiveInSeries returns the latest non-deleted Event in seriesID ordered by start_at DESC, series_index DESC.
func (r *Repository) GetLatestActiveInSeries(ctx context.Context, parokiID, seriesID uuid.UUID) (*ent.Event, error) {
	return r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.DeletedAtIsNil(),
		).
		Order(event.ByStartAt(sql.OrderDesc()), event.BySeriesIndex(sql.OrderDesc()), event.ByID(sql.OrderDesc())).
		First(ctx)
}

// CountSeriesRows returns the number of active rows, future active rows (start_at >= now), and total rows (including past and soft-deleted) in seriesID.
func (r *Repository) CountSeriesRows(ctx context.Context, parokiID, seriesID uuid.UUID, now time.Time) (active, futureActive, total int, err error) {
	active, err = r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.DeletedAtIsNil(),
		).
		Count(ctx)
	if err != nil {
		return 0, 0, 0, err
	}
	futureActive, err = r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.DeletedAtIsNil(),
			event.StartAtGTE(now.UTC()),
		).
		Count(ctx)
	if err != nil {
		return 0, 0, 0, err
	}
	total, err = r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
		).
		Count(ctx)
	if err != nil {
		return 0, 0, 0, err
	}
	return active, futureActive, total, nil
}

// ExtendSeriesTx inserts new occurrences inside the caller's active transaction, recounts active rows, and updates series_count across active rows (without rewriting recurrence_until on historical rows).
func (r *Repository) ExtendSeriesTx(
	ctx context.Context,
	parokiID, seriesID uuid.UUID,
	inputs []CreateEventInput,
) ([]*ent.Event, int, error) {
	if err := r.AcquireSeriesLock(ctx, seriesID); err != nil {
		return nil, 0, err
	}
	if len(inputs) == 0 {
		return []*ent.Event{}, 0, nil
	}

	builders := make([]*ent.EventCreate, 0, len(inputs))
	for _, in := range inputs {
		builders = append(builders, r.buildEventCreate(in))
	}
	rows, err := r.client.Event.CreateBulk(builders...).Save(ctx)
	if err != nil {
		return nil, 0, err
	}

	activeCount, err := r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.DeletedAtIsNil(),
		).
		Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if _, err := r.client.Event.Update().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.DeletedAtIsNil(),
		).
		SetSeriesCount(activeCount).
		Save(ctx); err != nil {
		return nil, 0, err
	}

	for _, row := range rows {
		c := activeCount
		row.SeriesCount = &c
	}
	return rows, activeCount, nil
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
	Scope             *event.Scope
	CheckinEnabled    *bool
	RequireApproval   *bool
	MaxCapacity       *int
	ClearMaxCapacity  bool
	ShareToken        *string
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
	if in.Scope != nil {
		q.SetScope(*in.Scope)
	}
	if in.CheckinEnabled != nil {
		q.SetCheckinEnabled(*in.CheckinEnabled)
	}
	if in.RequireApproval != nil {
		q.SetRequireApproval(*in.RequireApproval)
	}
	if in.ClearMaxCapacity {
		q.ClearMaxCapacity()
	} else if in.MaxCapacity != nil {
		q.SetMaxCapacity(*in.MaxCapacity)
	}
	if in.ShareToken != nil && *in.ShareToken != "" {
		q.SetShareToken(*in.ShareToken)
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

func (r *Repository) recomputeSeriesCount(ctx context.Context, parokiID, seriesID uuid.UUID) error {
	activeCount, err := r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.DeletedAtIsNil(),
		).
		Count(ctx)
	if err != nil {
		return err
	}
	if activeCount == 0 {
		return nil
	}
	_, err = r.client.Event.Update().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.DeletedAtIsNil(),
		).
		SetSeriesCount(activeCount).
		Save(ctx)
	return err
}

// SoftDeleteEvent sets deleted_at on an Event row and recomputes series_count when part of a series.
func (r *Repository) SoftDeleteEvent(ctx context.Context, parokiID, eventID uuid.UUID, seriesID *uuid.UUID, at time.Time) error {
	if seriesID != nil {
		if err := r.AcquireSeriesLock(ctx, *seriesID); err != nil {
			return err
		}
	}
	if err := r.client.Event.UpdateOneID(eventID).
		SetDeletedAt(at.UTC()).
		Exec(ctx); err != nil {
		return err
	}
	if seriesID != nil {
		return r.recomputeSeriesCount(ctx, parokiID, *seriesID)
	}
	return nil
}

// SoftDeleteFutureSeriesEvents soft-deletes all non-deleted events in a series at or after fromStartAt and recomputes series_count.
func (r *Repository) SoftDeleteFutureSeriesEvents(ctx context.Context, parokiID, seriesID uuid.UUID, fromStartAt, at time.Time) error {
	if err := r.AcquireSeriesLock(ctx, seriesID); err != nil {
		return err
	}
	_, err := r.client.Event.Update().
		Where(
			event.ParokiIDEQ(parokiID),
			event.SeriesIDEQ(seriesID),
			event.StartAtGTE(fromStartAt.UTC()),
			event.DeletedAtIsNil(),
		).
		SetDeletedAt(at.UTC()).
		Save(ctx)
	if err != nil {
		return err
	}
	return r.recomputeSeriesCount(ctx, parokiID, seriesID)
}

// HasPublicEventUsingPlace reports whether any non-deleted non-organisasi Event in parokiID references placeID.
func (r *Repository) HasPublicEventUsingPlace(ctx context.Context, parokiID, placeID uuid.UUID) (bool, error) {
	return r.client.Event.Query().
		Where(
			event.ParokiIDEQ(parokiID),
			event.PlaceIDEQ(placeID),
			event.ScopeIn(event.ScopeParoki, event.ScopeTerbuka),
			event.DeletedAtIsNil(),
		).
		Exist(ctx)
}

// GetEventByShareToken returns a non-deleted Event matching shareToken whose owning paroki tenant is active and non-deleted.
func (r *Repository) GetEventByShareToken(ctx context.Context, shareToken string) (*ent.Event, error) {
	return r.client.Event.Query().
		Where(
			event.ShareTokenEQ(shareToken),
			event.DeletedAtIsNil(),
			func(s *sql.Selector) {
				t := sql.Table(tenant.Table)
				s.Where(sql.Exists(
					sql.Select(t.C(tenant.FieldID)).
						From(t).
						Where(sql.And(
							sql.ColumnsEQ(t.C(tenant.FieldParokiID), s.C(event.FieldParokiID)),
							sql.EQ(t.C(tenant.FieldScopeType), tenant.ScopeTypeParoki.String()),
							sql.EQ(t.C(tenant.FieldStatus), tenant.StatusActive.String()),
							sql.IsNull(t.C(tenant.FieldDeletedAt)),
						)),
				))
			},
		).
		Only(ctx)
}

// CountCommitted returns the total committed attendees (going RSVPs + approved guests) for eventID.
func (r *Repository) CountCommitted(ctx context.Context, eventID uuid.UUID) (int, error) {
	goingCount, err := r.client.EventRSVP.Query().
		Where(eventrsvp.EventIDEQ(eventID), eventrsvp.StatusEQ(eventrsvp.StatusGoing)).
		Count(ctx)
	if err != nil {
		return 0, err
	}
	approvedGuests, err := r.client.EventGuest.Query().
		Where(eventguest.EventIDEQ(eventID), eventguest.StatusEQ(eventguest.StatusApproved)).
		Count(ctx)
	if err != nil {
		return 0, err
	}
	return goingCount + approvedGuests, nil
}

// CountCheckins returns the total number of check-in records for eventID.
func (r *Repository) CountCheckins(ctx context.Context, eventID uuid.UUID) (int, error) {
	return r.client.EventCheckin.Query().
		Where(eventcheckin.EventIDEQ(eventID)).
		Count(ctx)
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
