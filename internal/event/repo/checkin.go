package repo

import (
	"context"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/ent/eventcheckin"
	"github.com/paroki/domus/ent/eventguest"
	"github.com/paroki/domus/ent/predicate"
	"github.com/paroki/domus/ent/user"
)

// advisoryLockNamespaceCapacity namespaces pg_advisory_xact_lock keys for per-event capacity & check-in serialization.
const advisoryLockNamespaceCapacity = int32(2)

// AcquireCapacityLock acquires a transaction-scoped PostgreSQL advisory lock for eventID.
func (r *Repository) AcquireCapacityLock(ctx context.Context, eventID uuid.UUID) error {
	_, err := r.client.ExecContext(
		ctx,
		"SELECT pg_advisory_xact_lock($1, hashtext($2::text))",
		advisoryLockNamespaceCapacity,
		eventID.String(),
	)
	return err
}

// CreateEventGuestInput holds fields for creating an EventGuest row.
type CreateEventGuestInput struct {
	ParokiID   uuid.UUID
	EventID    uuid.UUID
	Name       string
	Phone      *string
	Email      *string
	Status     eventguest.Status
	Source     eventguest.Source
	TicketCode string
	ApprovedBy *uuid.UUID
	ApprovedAt *time.Time
}

// CreateGuest inserts a new EventGuest row.
func (r *Repository) CreateGuest(ctx context.Context, in CreateEventGuestInput) (*ent.EventGuest, error) {
	q := r.client.EventGuest.Create().
		SetParokiID(in.ParokiID).
		SetEventID(in.EventID).
		SetName(in.Name).
		SetStatus(in.Status).
		SetSource(in.Source).
		SetTicketCode(in.TicketCode)
	if in.Phone != nil && *in.Phone != "" {
		q.SetPhone(*in.Phone)
	}
	if in.Email != nil && *in.Email != "" {
		q.SetEmail(*in.Email)
	}
	if in.ApprovedBy != nil {
		q.SetApprovedBy(*in.ApprovedBy)
	}
	if in.ApprovedAt != nil {
		q.SetApprovedAt(*in.ApprovedAt)
	}
	return q.Save(ctx)
}

// GetGuestInEvent loads an EventGuest scoped by (id, event_id, paroki_id).
func (r *Repository) GetGuestInEvent(ctx context.Context, parokiID, eventID, guestID uuid.UUID) (*ent.EventGuest, error) {
	return r.client.EventGuest.Query().
		Where(
			eventguest.ID(guestID),
			eventguest.EventIDEQ(eventID),
			eventguest.ParokiIDEQ(parokiID),
		).
		Only(ctx)
}

// GetGuestByIDInEvent loads an EventGuest scoped by (id, event_id).
func (r *Repository) GetGuestByIDInEvent(ctx context.Context, eventID, guestID uuid.UUID) (*ent.EventGuest, error) {
	return r.client.EventGuest.Query().
		Where(
			eventguest.ID(guestID),
			eventguest.EventIDEQ(eventID),
		).
		Only(ctx)
}

// FindGuestByPhoneOrEmail looks up existing guests in eventID by normalized phone and/or email.
func (r *Repository) FindGuestByPhoneOrEmail(
	ctx context.Context,
	eventID uuid.UUID,
	phone, email *string,
) (byPhone *ent.EventGuest, byEmail *ent.EventGuest, err error) {
	if phone != nil && *phone != "" {
		g, gErr := r.client.EventGuest.Query().
			Where(eventguest.EventIDEQ(eventID), eventguest.PhoneEQ(*phone)).
			Only(ctx)
		if gErr != nil && !ent.IsNotFound(gErr) {
			return nil, nil, gErr
		}
		if gErr == nil {
			byPhone = g
		}
	}
	if email != nil && *email != "" {
		g, gErr := r.client.EventGuest.Query().
			Where(eventguest.EventIDEQ(eventID), eventguest.EmailEqualFold(*email)).
			Only(ctx)
		if gErr != nil && !ent.IsNotFound(gErr) {
			return nil, nil, gErr
		}
		if gErr == nil {
			byEmail = g
		}
	}
	return byPhone, byEmail, nil
}

// FindGuestByTicketCode loads an EventGuest in eventID matching normalized ticketCode.
func (r *Repository) FindGuestByTicketCode(ctx context.Context, eventID uuid.UUID, ticketCode string) (*ent.EventGuest, error) {
	return r.client.EventGuest.Query().
		Where(eventguest.EventIDEQ(eventID), eventguest.TicketCodeEQ(ticketCode)).
		Only(ctx)
}

// ApproveGuest transitions an EventGuest to approved and clears any prior rejection reason.
func (r *Repository) ApproveGuest(ctx context.Context, guestID, approvedBy uuid.UUID, approvedAt time.Time) (*ent.EventGuest, error) {
	return r.client.EventGuest.UpdateOneID(guestID).
		SetStatus(eventguest.StatusApproved).
		SetApprovedBy(approvedBy).
		SetApprovedAt(approvedAt).
		ClearRejectionReason().
		Save(ctx)
}

// RejectGuest transitions an EventGuest to rejected with an optional reason.
func (r *Repository) RejectGuest(ctx context.Context, guestID uuid.UUID, reason *string) (*ent.EventGuest, error) {
	q := r.client.EventGuest.UpdateOneID(guestID).
		SetStatus(eventguest.StatusRejected)
	if reason != nil && strings.TrimSpace(*reason) != "" {
		q.SetRejectionReason(strings.TrimSpace(*reason))
	} else {
		q.ClearRejectionReason()
	}
	return q.Save(ctx)
}

// UpdateGuestLastNotifiedAt updates last_notified_at on guestID.
func (r *Repository) UpdateGuestLastNotifiedAt(ctx context.Context, guestID uuid.UUID, t time.Time) error {
	return r.client.EventGuest.UpdateOneID(guestID).
		SetLastNotifiedAt(t).
		Exec(ctx)
}

// RotateVenueSecretVersion increments venue_secret_version for eventID in parokiID.
func (r *Repository) RotateVenueSecretVersion(ctx context.Context, parokiID, eventID uuid.UUID) (*ent.Event, error) {
	return r.client.Event.UpdateOneID(eventID).
		Where(event.ParokiIDEQ(parokiID), event.DeletedAtIsNil()).
		AddVenueSecretVersion(1).
		Save(ctx)
}

// HasUserCheckin reports whether userID already has an EventCheckin row for eventID.
func (r *Repository) HasUserCheckin(ctx context.Context, eventID, userID uuid.UUID) (bool, error) {
	return r.client.EventCheckin.Query().
		Where(eventcheckin.EventIDEQ(eventID), eventcheckin.UserIDEQ(userID)).
		Exist(ctx)
}

// GetUserCheckin returns the EventCheckin row for (eventID, userID), if any.
func (r *Repository) GetUserCheckin(ctx context.Context, eventID, userID uuid.UUID) (*ent.EventCheckin, error) {
	return r.client.EventCheckin.Query().
		Where(eventcheckin.EventIDEQ(eventID), eventcheckin.UserIDEQ(userID)).
		Only(ctx)
}

// HasGuestCheckin reports whether guestID already has an EventCheckin row for eventID.
func (r *Repository) HasGuestCheckin(ctx context.Context, eventID, guestID uuid.UUID) (bool, error) {
	return r.client.EventCheckin.Query().
		Where(eventcheckin.EventIDEQ(eventID), eventcheckin.GuestIDEQ(guestID)).
		Exist(ctx)
}

// GetGuestCheckin returns the EventCheckin row for (eventID, guestID), if any.
func (r *Repository) GetGuestCheckin(ctx context.Context, eventID, guestID uuid.UUID) (*ent.EventCheckin, error) {
	return r.client.EventCheckin.Query().
		Where(eventcheckin.EventIDEQ(eventID), eventcheckin.GuestIDEQ(guestID)).
		Only(ctx)
}

// GetGuestCheckinsMap returns EventCheckin rows keyed by guestID for the given guestIDs.
func (r *Repository) GetGuestCheckinsMap(ctx context.Context, eventID uuid.UUID, guestIDs []uuid.UUID) (map[uuid.UUID]*ent.EventCheckin, error) {
	out := make(map[uuid.UUID]*ent.EventCheckin, len(guestIDs))
	if len(guestIDs) == 0 {
		return out, nil
	}
	rows, err := r.client.EventCheckin.Query().
		Where(eventcheckin.EventIDEQ(eventID), eventcheckin.GuestIDIn(guestIDs...)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.GuestID != nil {
			out[*row.GuestID] = row
		}
	}
	return out, nil
}

// CheckinUser idempotently records a user check-in (user_id XOR guest_id).
func (r *Repository) CheckinUser(
	ctx context.Context,
	parokiID, eventID, userID uuid.UUID,
	method eventcheckin.Method,
	checkedInBy *uuid.UUID,
	checkedInAt time.Time,
) (*ent.EventCheckin, bool, error) {
	existing, err := r.GetUserCheckin(ctx, eventID, userID)
	if err == nil {
		return existing, true, nil
	}
	if !ent.IsNotFound(err) {
		return nil, false, err
	}

	q := r.client.EventCheckin.Create().
		SetParokiID(parokiID).
		SetEventID(eventID).
		SetUserID(userID).
		SetMethod(method).
		SetCheckedInAt(checkedInAt)
	if checkedInBy != nil {
		q.SetCheckedInBy(*checkedInBy)
	}
	created, cErr := q.Save(ctx)
	if cErr == nil {
		return created, false, nil
	}
	if !ent.IsConstraintError(cErr) {
		return nil, false, cErr
	}
	existing, err = r.GetUserCheckin(ctx, eventID, userID)
	if err != nil {
		return nil, false, err
	}
	return existing, true, nil
}

// CheckinGuest idempotently records a guest check-in (user_id XOR guest_id).
func (r *Repository) CheckinGuest(
	ctx context.Context,
	parokiID, eventID, guestID uuid.UUID,
	method eventcheckin.Method,
	checkedInBy *uuid.UUID,
	checkedInAt time.Time,
) (*ent.EventCheckin, bool, error) {
	existing, err := r.GetGuestCheckin(ctx, eventID, guestID)
	if err == nil {
		return existing, true, nil
	}
	if !ent.IsNotFound(err) {
		return nil, false, err
	}

	q := r.client.EventCheckin.Create().
		SetParokiID(parokiID).
		SetEventID(eventID).
		SetGuestID(guestID).
		SetMethod(method).
		SetCheckedInAt(checkedInAt)
	if checkedInBy != nil {
		q.SetCheckedInBy(*checkedInBy)
	}
	created, cErr := q.Save(ctx)
	if cErr == nil {
		return created, false, nil
	}
	if !ent.IsConstraintError(cErr) {
		return nil, false, cErr
	}
	existing, err = r.GetGuestCheckin(ctx, eventID, guestID)
	if err != nil {
		return nil, false, err
	}
	return existing, true, nil
}

// GetCheckinSummary returns committed count, checked-in count, and pending guest count for eventID.
func (r *Repository) GetCheckinSummary(ctx context.Context, eventID uuid.UUID) (committed, checkedIn, pendingGuests int, err error) {
	committed, err = r.CountCommitted(ctx, eventID)
	if err != nil {
		return 0, 0, 0, err
	}
	checkedIn, err = r.CountCheckins(ctx, eventID)
	if err != nil {
		return 0, 0, 0, err
	}
	pendingGuests, err = r.client.EventGuest.Query().
		Where(eventguest.EventIDEQ(eventID), eventguest.StatusEQ(eventguest.StatusPending)).
		Count(ctx)
	if err != nil {
		return 0, 0, 0, err
	}
	return committed, checkedIn, pendingGuests, nil
}

// SearchGuests returns paginated EventGuest rows for eventID sorted (created_at DESC, id DESC) plus check-ins map.
func (r *Repository) SearchGuests(
	ctx context.Context,
	eventID uuid.UUID,
	q, status string,
	includePII bool,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.EventGuest, map[uuid.UUID]*ent.EventCheckin, error) {
	query := r.client.EventGuest.Query().Where(eventguest.EventIDEQ(eventID))
	if q != "" {
		preds := []predicate.EventGuest{
			eventguest.NameContainsFold(q),
			eventguest.TicketCodeContainsFold(q),
		}
		if includePII {
			preds = append(preds, eventguest.PhoneContainsFold(q), eventguest.EmailContainsFold(q))
		}
		query = query.Where(eventguest.Or(preds...))
	}
	if status != "" {
		query = query.Where(eventguest.StatusEQ(eventguest.Status(status)))
	}
	if cursorAt != nil && cursorID != nil {
		query = query.Where(eventguest.Or(
			eventguest.CreatedAtLT(*cursorAt),
			eventguest.And(eventguest.CreatedAtEQ(*cursorAt), eventguest.IDLT(*cursorID)),
		))
	}

	rows, err := query.
		Order(eventguest.ByCreatedAt(sql.OrderDesc()), eventguest.ByID(sql.OrderDesc())).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, nil, err
	}

	guestIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		guestIDs = append(guestIDs, row.ID)
	}
	checkinsMap, err := r.GetGuestCheckinsMap(ctx, eventID, guestIDs)
	if err != nil {
		return nil, nil, err
	}
	return rows, checkinsMap, nil
}

// CheckinRow holds joined EventCheckin + User/EventGuest columns for search and CSV export.
type CheckinRow struct {
	ID              uuid.UUID  `sql:"id"`
	EventID         uuid.UUID  `sql:"event_id"`
	UserID          *uuid.UUID `sql:"user_id"`
	GuestID         *uuid.UUID `sql:"guest_id"`
	Method          string     `sql:"method"`
	CheckedInBy     *uuid.UUID `sql:"checked_in_by"`
	CheckedInAt     time.Time  `sql:"checked_in_at"`
	UserName        *string    `sql:"user_name"`
	UserEmail       *string    `sql:"user_email"`
	UserPhone       *string    `sql:"user_phone"`
	GuestName       *string    `sql:"guest_name"`
	GuestPhone      *string    `sql:"guest_phone"`
	GuestEmail      *string    `sql:"guest_email"`
	GuestSource     *string    `sql:"guest_source"`
	GuestTicketCode *string    `sql:"guest_ticket_code"`
}

func applyCheckinJoinSelect(s *sql.Selector) (*sql.SelectTable, *sql.SelectTable) {
	u := sql.Table(user.Table)
	g := sql.Table(eventguest.Table)
	s.LeftJoin(u).On(s.C(eventcheckin.FieldUserID), u.C(user.FieldID))
	s.LeftJoin(g).On(s.C(eventcheckin.FieldGuestID), g.C(eventguest.FieldID))
	s.Select(
		s.C(eventcheckin.FieldID),
		s.C(eventcheckin.FieldEventID),
		s.C(eventcheckin.FieldUserID),
		s.C(eventcheckin.FieldGuestID),
		s.C(eventcheckin.FieldMethod),
		s.C(eventcheckin.FieldCheckedInBy),
		s.C(eventcheckin.FieldCheckedInAt),
		sql.As(u.C(user.FieldName), "user_name"),
		sql.As(u.C(user.FieldEmail), "user_email"),
		sql.As(u.C(user.FieldPhone), "user_phone"),
		sql.As(g.C(eventguest.FieldName), "guest_name"),
		sql.As(g.C(eventguest.FieldPhone), "guest_phone"),
		sql.As(g.C(eventguest.FieldEmail), "guest_email"),
		sql.As(g.C(eventguest.FieldSource), "guest_source"),
		sql.As(g.C(eventguest.FieldTicketCode), "guest_ticket_code"),
	)
	return u, g
}

func ilikeCol(col, pattern string) *sql.Predicate {
	return sql.P(func(b *sql.Builder) {
		b.Ident(col).WriteString(" ILIKE ").Arg(pattern)
	})
}

// SearchCheckins returns paginated joined EventCheckin rows ordered (checked_in_at DESC, id DESC).
func (r *Repository) SearchCheckins(
	ctx context.Context,
	eventID uuid.UUID,
	q string,
	includePII bool,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]CheckinRow, error) {
	var rows []CheckinRow
	err := r.client.EventCheckin.Query().
		Where(func(s *sql.Selector) {
			u, g := applyCheckinJoinSelect(s)
			s.Where(sql.EQ(s.C(eventcheckin.FieldEventID), eventID))
			if cursorAt != nil && cursorID != nil {
				s.Where(sql.Or(
					sql.LT(s.C(eventcheckin.FieldCheckedInAt), *cursorAt),
					sql.And(
						sql.EQ(s.C(eventcheckin.FieldCheckedInAt), *cursorAt),
						sql.LT(s.C(eventcheckin.FieldID), *cursorID),
					),
				))
			}
			if q != "" {
				escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
				pattern := "%" + escaped + "%"
				preds := []*sql.Predicate{
					ilikeCol(u.C(user.FieldName), pattern),
					ilikeCol(g.C(eventguest.FieldName), pattern),
					ilikeCol(g.C(eventguest.FieldTicketCode), pattern),
				}
				if includePII {
					preds = append(preds,
						ilikeCol(u.C(user.FieldEmail), pattern),
						ilikeCol(u.C(user.FieldPhone), pattern),
						ilikeCol(g.C(eventguest.FieldPhone), pattern),
						ilikeCol(g.C(eventguest.FieldEmail), pattern),
					)
				}
				s.Where(sql.Or(preds...))
			}
			s.OrderBy(sql.Desc(s.C(eventcheckin.FieldCheckedInAt)), sql.Desc(s.C(eventcheckin.FieldID)))
		}).
		Limit(limit).
		Select().
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// ListCheckinsBatch returns a batch of joined EventCheckin rows ordered (checked_in_at ASC, id ASC) for CSV export.
func (r *Repository) ListCheckinsBatch(
	ctx context.Context,
	eventID uuid.UUID,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]CheckinRow, error) {
	var rows []CheckinRow
	err := r.client.EventCheckin.Query().
		Where(func(s *sql.Selector) {
			applyCheckinJoinSelect(s)
			s.Where(sql.EQ(s.C(eventcheckin.FieldEventID), eventID))
			if cursorAt != nil && cursorID != nil {
				s.Where(sql.Or(
					sql.GT(s.C(eventcheckin.FieldCheckedInAt), *cursorAt),
					sql.And(
						sql.EQ(s.C(eventcheckin.FieldCheckedInAt), *cursorAt),
						sql.GT(s.C(eventcheckin.FieldID), *cursorID),
					),
				))
			}
			s.OrderBy(sql.Asc(s.C(eventcheckin.FieldCheckedInAt)), sql.Asc(s.C(eventcheckin.FieldID)))
		}).
		Limit(limit).
		Select().
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}
