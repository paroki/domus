package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/ent/eventcheckin"
	"github.com/paroki/domus/ent/eventguest"
	"github.com/paroki/domus/ent/eventrsvp"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/event/repo"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/mailx"
)

const (
	signDomainStatus = "event:status:v1"
	signDomainQR     = "event:qr:v1"
	signDomainVenue  = "event:venue:v1"

	ticketCodeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	ticketCodeLength   = 6
	ticketCodeRetries  = 5
)

var errCipherNotConfigured = errors.New("event: crypt cipher is not configured")

func (s *Service) signStatusToken(eventID, guestID uuid.UUID) (string, error) {
	if s.cipher == nil {
		return "", errCipherNotConfigured
	}
	msg := fmt.Sprintf("%s:%s", eventID.String(), guestID.String())
	sig := s.cipher.Sign(signDomainStatus, msg)
	return fmt.Sprintf("%s.%s", guestID.String(), sig), nil
}

func (s *Service) verifyStatusToken(eventID uuid.UUID, token string) (uuid.UUID, error) {
	if s.cipher == nil {
		return uuid.Nil, errCipherNotConfigured
	}
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return uuid.Nil, domain.ErrInvalidTicket
	}
	guestID, err := uuid.Parse(parts[0])
	if err != nil {
		return uuid.Nil, domain.ErrInvalidTicket
	}
	msg := fmt.Sprintf("%s:%s", eventID.String(), guestID.String())
	if !s.cipher.Verify(signDomainStatus, msg, parts[1]) {
		return uuid.Nil, domain.ErrInvalidTicket
	}
	return guestID, nil
}

func (s *Service) signUserQR(eventID, userID uuid.UUID) (string, error) {
	if s.cipher == nil {
		return "", errCipherNotConfigured
	}
	payload := fmt.Sprintf("u:%s:%s", eventID.String(), userID.String())
	sig := s.cipher.Sign(signDomainQR, payload)
	return fmt.Sprintf("%s:%s", payload, sig), nil
}

func (s *Service) signGuestQR(eventID, guestID uuid.UUID) (string, error) {
	if s.cipher == nil {
		return "", errCipherNotConfigured
	}
	payload := fmt.Sprintf("g:%s:%s", eventID.String(), guestID.String())
	sig := s.cipher.Sign(signDomainQR, payload)
	return fmt.Sprintf("%s:%s", payload, sig), nil
}

func (s *Service) verifyQRPayload(expectedEventID uuid.UUID, raw string) (kind string, subjectID uuid.UUID, err error) {
	if s.cipher == nil {
		return "", uuid.Nil, errCipherNotConfigured
	}
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 4 {
		return "", uuid.Nil, domain.ErrInvalidTicket
	}
	kind = parts[0]
	if kind != "u" && kind != "g" {
		return "", uuid.Nil, domain.ErrInvalidTicket
	}
	evID, err := uuid.Parse(parts[1])
	if err != nil || evID != expectedEventID {
		return "", uuid.Nil, domain.ErrInvalidTicket
	}
	subjectID, err = uuid.Parse(parts[2])
	if err != nil {
		return "", uuid.Nil, domain.ErrInvalidTicket
	}
	msg := fmt.Sprintf("%s:%s:%s", kind, evID.String(), subjectID.String())
	if !s.cipher.Verify(signDomainQR, msg, parts[3]) {
		return "", uuid.Nil, domain.ErrInvalidTicket
	}
	return kind, subjectID, nil
}

func (s *Service) buildVenueCheckinURL(ev *ent.Event) (string, error) {
	if s.cipher == nil {
		return "", errCipherNotConfigured
	}
	if ev.ShareToken == nil || *ev.ShareToken == "" {
		return "", domain.ErrCheckinClosed
	}
	msg := fmt.Sprintf("%s:%d", ev.ID.String(), ev.VenueSecretVersion)
	sig := s.cipher.Sign(signDomainVenue, msg)
	rel := fmt.Sprintf("/e/%s/checkin?v=%s", *ev.ShareToken, sig)
	if s.publicURL == "" {
		return rel, nil
	}
	return s.publicURL + rel, nil
}

func (s *Service) verifyVenueSecret(ev *ent.Event, v string) error {
	if s.cipher == nil {
		return errCipherNotConfigured
	}
	msg := fmt.Sprintf("%s:%d", ev.ID.String(), ev.VenueSecretVersion)
	if !s.cipher.Verify(signDomainVenue, msg, strings.TrimSpace(v)) {
		return domain.ErrInvalidTicket
	}
	return nil
}

func normalizeGuestPhone(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, "@:") {
		return "", domain.ValidationError("phone", "INVALID_PHONE", "Invalid phone number.")
	}
	normalized, err := gowa.NormalizeJID(trimmed)
	if err != nil {
		return "", domain.ValidationError("phone", "INVALID_PHONE", "Invalid phone number.")
	}
	return normalized, nil
}

func normalizeOptionalGuestPhone(raw *string) (*string, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	normalized, err := normalizeGuestPhone(*raw)
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}

func normalizeOptionalGuestEmail(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.ToLower(strings.TrimSpace(*raw))
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeTicketCode(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

func generateTicketCode() (string, error) {
	buf := make([]byte, ticketCodeLength)
	maxIdx := big.NewInt(int64(len(ticketCodeAlphabet)))
	for i := range buf {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		buf[i] = ticketCodeAlphabet[n.Int64()]
	}
	return string(buf), nil
}

func (s *Service) resolveCheckinAccess(ctx context.Context, p authx.Principal, ev *ent.Event) (canManage, canScanCheckin bool, err error) {
	if ev.OrgID != nil {
		myRole, err := s.resolveMemberRole(ctx, p.UserID, *ev.OrgID)
		if err != nil {
			return false, false, err
		}
		return myRole != nil && *myRole == "admin", myRole != nil, nil
	}
	isParokiAdm, err := s.isParokiAdmin(ctx, p)
	if err != nil {
		return false, false, err
	}
	isLiturgiAdm := false
	if !isParokiAdm && isMisaJenis(ev.Jenis) {
		isLiturgiAdm, err = s.isLiturgiAdmin(ctx, p)
		if err != nil {
			return false, false, err
		}
	}
	canManage = isParokiAdm || isLiturgiAdm
	return canManage, canManage, nil
}

func isCheckinWindowOpen(ev *ent.Event, now time.Time) bool {
	if !ev.CheckinEnabled || ev.Status != event.StatusScheduled {
		return false
	}
	openAt := ev.StartAt.UTC().Add(-CheckinOpenBefore)
	return !now.Before(openAt) && !now.After(ev.EndAt.UTC())
}

func isRegistrationOpen(ev *ent.Event, now time.Time) bool {
	return ev.Status == event.StatusScheduled && !now.After(ev.EndAt.UTC())
}

func createGuestWithRetry(ctx context.Context, txRepo *repo.Repository, in repo.CreateEventGuestInput) (*ent.EventGuest, error) {
	for range ticketCodeRetries {
		code, err := generateTicketCode()
		if err != nil {
			return nil, err
		}
		in.TicketCode = code
		g, err := txRepo.CreateGuest(ctx, in)
		if err == nil {
			return g, nil
		}
		if !ent.IsConstraintError(err) {
			return nil, err
		}
	}
	return nil, errors.New("event: failed to allocate unique ticket code after retries")
}

// GetMyTicket returns the caller's signed check-in QR payload and attendance status.
func (s *Service) GetMyTicket(ctx context.Context, p authx.Principal, eventID uuid.UUID) (domain.EventTicketResponse, error) {
	if s.cipher == nil {
		return domain.EventTicketResponse{}, errCipherNotConfigured
	}
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.EventTicketResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.EventTicketResponse{}, err
	}

	canRSVP, err := s.canCallerRSVP(ctx, p, ev)
	if err != nil {
		return domain.EventTicketResponse{}, err
	}
	if !canRSVP {
		return domain.EventTicketResponse{}, domain.ErrForbidden
	}

	if !ev.CheckinEnabled || ev.Status == event.StatusCancelled {
		return domain.EventTicketResponse{}, domain.ErrCheckinClosed
	}

	rsvp, err := s.repo.FindUserRSVP(ctx, eventID, p.UserID)
	if ent.IsNotFound(err) || (err == nil && rsvp.Status != eventrsvp.StatusGoing) {
		return domain.EventTicketResponse{}, domain.ErrRSVPNotGoing
	}
	if err != nil {
		return domain.EventTicketResponse{}, err
	}

	qrPayload, err := s.signUserQR(eventID, p.UserID)
	if err != nil {
		return domain.EventTicketResponse{}, err
	}

	checkin, err := s.repo.GetUserCheckin(ctx, eventID, p.UserID)
	if err != nil && !ent.IsNotFound(err) {
		return domain.EventTicketResponse{}, err
	}
	if checkin != nil {
		return domain.EventTicketResponse{
			QRPayload:   qrPayload,
			Status:      "checked_in",
			CheckedInAt: &checkin.CheckedInAt,
		}, nil
	}
	return domain.EventTicketResponse{
		QRPayload: qrPayload,
		Status:    "not_checked_in",
	}, nil
}

// SearchGuests searches event guests with cursor pagination and PII redaction for non-managers.
func (s *Service) SearchGuests(
	ctx context.Context,
	p authx.Principal,
	eventID uuid.UUID,
	req domain.GuestSearchRequest,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.EventGuestResponse, bool, error) {
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return nil, false, domain.ErrEventNotFound
	}
	if err != nil {
		return nil, false, err
	}

	canManage, canScanCheckin, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return nil, false, err
	}
	if !canManage && !canScanCheckin {
		return nil, false, domain.ErrForbidden
	}

	var status string
	if req.Filter != nil {
		status = req.Filter.Status
	}

	rows, checkinsMap, err := s.repo.SearchGuests(
		ctx,
		eventID,
		strings.TrimSpace(req.Q),
		status,
		canManage,
		cursorAt,
		cursorID,
		limit+1,
	)
	if err != nil {
		return nil, false, err
	}

	hasMore := false
	if len(rows) > limit {
		hasMore = true
		rows = rows[:limit]
	}

	out := make([]domain.EventGuestResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toGuestResponse(row, checkinsMap[row.ID], canManage))
	}
	return out, hasMore, nil
}

// ApproveGuest approves a guest registration under capacity lock and dispatches async ticket notification.
func (s *Service) ApproveGuest(ctx context.Context, p authx.Principal, eventID, guestID uuid.UUID) (domain.EventGuestResponse, error) {
	if s.cipher == nil {
		return domain.EventGuestResponse{}, errCipherNotConfigured
	}
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.EventGuestResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.EventGuestResponse{}, err
	}

	canManage, _, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return domain.EventGuestResponse{}, err
	}
	if !canManage {
		return domain.EventGuestResponse{}, domain.ErrForbidden
	}

	now := time.Now().UTC()
	if !isRegistrationOpen(ev, now) {
		return domain.EventGuestResponse{}, domain.ErrRegistrationClosed
	}

	var result *ent.EventGuest
	var checkin *ent.EventCheckin
	newlyApproved := false

	if err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if err := txRepo.AcquireCapacityLock(ctx, eventID); err != nil {
			return err
		}
		g, err := txRepo.GetGuestInEvent(ctx, p.ParokiID, eventID, guestID)
		if ent.IsNotFound(err) {
			return domain.ErrGuestNotFound
		}
		if err != nil {
			return err
		}
		if g.Status == eventguest.StatusApproved {
			result = g
			c, cErr := txRepo.GetGuestCheckin(ctx, eventID, g.ID)
			if cErr != nil && !ent.IsNotFound(cErr) {
				return cErr
			}
			checkin = c
			return nil
		}
		if ev.MaxCapacity != nil {
			committed, err := txRepo.CountCommitted(ctx, eventID)
			if err != nil {
				return err
			}
			if committed >= *ev.MaxCapacity {
				return domain.ErrCapacityFull
			}
		}
		result, err = txRepo.ApproveGuest(ctx, guestID, p.UserID, now)
		if err != nil {
			return err
		}
		newlyApproved = true
		return nil
	}); err != nil {
		return domain.EventGuestResponse{}, err
	}

	if newlyApproved {
		s.dispatchGuestNotification(ctx, ev, result)
	}
	return toGuestResponse(result, checkin, true), nil
}

// RejectGuest rejects a guest registration if not yet checked in.
func (s *Service) RejectGuest(
	ctx context.Context,
	p authx.Principal,
	eventID, guestID uuid.UUID,
	req domain.RejectGuestRequest,
) (domain.EventGuestResponse, error) {
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.EventGuestResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.EventGuestResponse{}, err
	}

	canManage, _, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return domain.EventGuestResponse{}, err
	}
	if !canManage {
		return domain.EventGuestResponse{}, domain.ErrForbidden
	}

	var result *ent.EventGuest
	if err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if err := txRepo.AcquireCapacityLock(ctx, eventID); err != nil {
			return err
		}
		if _, err := txRepo.GetGuestInEvent(ctx, p.ParokiID, eventID, guestID); ent.IsNotFound(err) {
			return domain.ErrGuestNotFound
		} else if err != nil {
			return err
		}
		checkedIn, err := txRepo.HasGuestCheckin(ctx, eventID, guestID)
		if err != nil {
			return err
		}
		if checkedIn {
			return domain.ErrAlreadyCheckedIn
		}
		result, err = txRepo.RejectGuest(ctx, guestID, req.Reason)
		return err
	}); err != nil {
		return domain.EventGuestResponse{}, err
	}

	return toGuestResponse(result, nil, true), nil
}

// WalkInCheckin registers (or matches) and checks in a walk-in guest at the desk.
func (s *Service) WalkInCheckin(
	ctx context.Context,
	p authx.Principal,
	eventID uuid.UUID,
	req domain.WalkInCheckinRequest,
) (domain.WalkInCheckinResponse, bool, error) {
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.WalkInCheckinResponse{}, false, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.WalkInCheckinResponse{}, false, err
	}

	canManage, _, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return domain.WalkInCheckinResponse{}, false, err
	}
	if !canManage {
		return domain.WalkInCheckinResponse{}, false, domain.ErrForbidden
	}

	if ev.Scope == event.ScopeOrganisasi {
		return domain.WalkInCheckinResponse{}, false, domain.ErrPublicGuestDisabled
	}

	now := time.Now().UTC()
	if !isCheckinWindowOpen(ev, now) {
		return domain.WalkInCheckinResponse{}, false, domain.ErrCheckinClosed
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return domain.WalkInCheckinResponse{}, false, domain.ValidationError("name", "REQUIRED", "Name is required.")
	}
	phone, err := normalizeOptionalGuestPhone(req.Phone)
	if err != nil {
		return domain.WalkInCheckinResponse{}, false, err
	}
	email := normalizeOptionalGuestEmail(req.Email)

	var guest *ent.EventGuest
	var checkin *ent.EventCheckin
	var alreadyCheckedIn bool

	if err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if err := txRepo.AcquireCapacityLock(ctx, eventID); err != nil {
			return err
		}

		if phone != nil || email != nil {
			byPhone, byEmail, err := txRepo.FindGuestByPhoneOrEmail(ctx, eventID, phone, email)
			if err != nil {
				return err
			}
			if byPhone != nil && byEmail != nil && byPhone.ID != byEmail.ID {
				return domain.ErrGuestConflict
			}
			if byPhone != nil {
				guest = byPhone
			} else {
				guest = byEmail
			}
		}

		if guest != nil {
			if guest.Status == eventguest.StatusRejected {
				return domain.ErrGuestRejected
			}
			if guest.Status == eventguest.StatusPending {
				if ev.MaxCapacity != nil {
					committed, err := txRepo.CountCommitted(ctx, eventID)
					if err != nil {
						return err
					}
					if committed >= *ev.MaxCapacity {
						return domain.ErrCapacityFull
					}
				}
				guest, err = txRepo.ApproveGuest(ctx, guest.ID, p.UserID, now)
				if err != nil {
					return err
				}
			}
		} else {
			if ev.MaxCapacity != nil {
				committed, err := txRepo.CountCommitted(ctx, eventID)
				if err != nil {
					return err
				}
				if committed >= *ev.MaxCapacity {
					return domain.ErrCapacityFull
				}
			}
			guest, err = createGuestWithRetry(ctx, txRepo, repo.CreateEventGuestInput{
				ParokiID:   p.ParokiID,
				EventID:    eventID,
				Name:       name,
				Phone:      phone,
				Email:      email,
				Status:     eventguest.StatusApproved,
				Source:     eventguest.SourceWalkIn,
				ApprovedBy: &p.UserID,
				ApprovedAt: &now,
			})
			if err != nil {
				return err
			}
		}

		checkin, alreadyCheckedIn, err = txRepo.CheckinGuest(
			ctx,
			p.ParokiID,
			eventID,
			guest.ID,
			eventcheckin.MethodDeskWalkIn,
			&p.UserID,
			now,
		)
		return err
	}); err != nil {
		return domain.WalkInCheckinResponse{}, false, err
	}

	guestResp := toGuestResponse(guest, checkin, true)
	checkinResp := toGuestCheckinResponse(checkin, guest, true)
	return domain.WalkInCheckinResponse{
		Guest:            guestResp,
		Checkin:          checkinResp,
		AlreadyCheckedIn: alreadyCheckedIn,
	}, !alreadyCheckedIn, nil
}

// ScanCheckin checks in an attendee via signed QR payload or 6-character ticket code.
func (s *Service) ScanCheckin(
	ctx context.Context,
	p authx.Principal,
	eventID uuid.UUID,
	req domain.ScanCheckinRequest,
) (domain.ScanCheckinResponse, error) {
	if s.cipher == nil {
		return domain.ScanCheckinResponse{}, errCipherNotConfigured
	}
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.ScanCheckinResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.ScanCheckinResponse{}, err
	}

	canManage, canScanCheckin, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return domain.ScanCheckinResponse{}, err
	}
	if !canManage && !canScanCheckin {
		return domain.ScanCheckinResponse{}, domain.ErrForbidden
	}

	now := time.Now().UTC()
	if !isCheckinWindowOpen(ev, now) {
		return domain.ScanCheckinResponse{}, domain.ErrCheckinClosed
	}

	hasQR := req.QRPayload != nil && strings.TrimSpace(*req.QRPayload) != ""
	hasCode := req.TicketCode != nil && strings.TrimSpace(*req.TicketCode) != ""
	if !hasQR && !hasCode {
		return domain.ScanCheckinResponse{}, domain.ValidationError("qrPayload", "REQUIRED", "Specify qrPayload or ticketCode.")
	}

	var checkinResp domain.EventCheckinResponse
	var alreadyCheckedIn bool

	if hasQR {
		kind, subjectID, err := s.verifyQRPayload(eventID, *req.QRPayload)
		if err != nil {
			return domain.ScanCheckinResponse{}, err
		}
		if kind == "u" {
			var checkin *ent.EventCheckin
			if err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
				if err := txRepo.AcquireCapacityLock(ctx, eventID); err != nil {
					return err
				}
				rsvp, err := txRepo.FindUserRSVP(ctx, eventID, subjectID)
				if ent.IsNotFound(err) || (err == nil && rsvp.Status != eventrsvp.StatusGoing) {
					return domain.ErrRSVPNotGoing
				}
				if err != nil {
					return err
				}
				checkin, alreadyCheckedIn, err = txRepo.CheckinUser(
					ctx,
					p.ParokiID,
					eventID,
					subjectID,
					eventcheckin.MethodPanitiaScan,
					&p.UserID,
					now,
				)
				return err
			}); err != nil {
				return domain.ScanCheckinResponse{}, err
			}
			usersMap, err := s.repo.LoadUsers(ctx, []uuid.UUID{subjectID})
			if err != nil {
				return domain.ScanCheckinResponse{}, err
			}
			checkinResp = toUserCheckinResponse(checkin, usersMap[subjectID], canManage)
			return domain.ScanCheckinResponse{Checkin: checkinResp, AlreadyCheckedIn: alreadyCheckedIn}, nil
		}

		// kind == "g"
		var guest *ent.EventGuest
		var checkin *ent.EventCheckin
		if err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
			if err := txRepo.AcquireCapacityLock(ctx, eventID); err != nil {
				return err
			}
			g, err := txRepo.GetGuestInEvent(ctx, p.ParokiID, eventID, subjectID)
			if ent.IsNotFound(err) {
				return domain.ErrGuestNotFound
			}
			if err != nil {
				return err
			}
			switch g.Status {
			case eventguest.StatusRejected:
				return domain.ErrGuestRejected
			case eventguest.StatusPending:
				return domain.ErrGuestNotApproved
			}
			guest = g
			checkin, alreadyCheckedIn, err = txRepo.CheckinGuest(
				ctx,
				p.ParokiID,
				eventID,
				g.ID,
				eventcheckin.MethodPanitiaScan,
				&p.UserID,
				now,
			)
			return err
		}); err != nil {
			return domain.ScanCheckinResponse{}, err
		}
		checkinResp = toGuestCheckinResponse(checkin, guest, canManage)
		return domain.ScanCheckinResponse{Checkin: checkinResp, AlreadyCheckedIn: alreadyCheckedIn}, nil
	}

	// Ticket code path.
	code := normalizeTicketCode(*req.TicketCode)
	var guest *ent.EventGuest
	var checkin *ent.EventCheckin
	if err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if err := txRepo.AcquireCapacityLock(ctx, eventID); err != nil {
			return err
		}
		g, err := txRepo.FindGuestByTicketCode(ctx, eventID, code)
		if ent.IsNotFound(err) {
			return domain.ErrGuestNotFound
		}
		if err != nil {
			return err
		}
		switch g.Status {
		case eventguest.StatusRejected:
			return domain.ErrGuestRejected
		case eventguest.StatusPending:
			return domain.ErrGuestNotApproved
		}
		guest = g
		checkin, alreadyCheckedIn, err = txRepo.CheckinGuest(
			ctx,
			p.ParokiID,
			eventID,
			g.ID,
			eventcheckin.MethodPanitiaScan,
			&p.UserID,
			now,
		)
		return err
	}); err != nil {
		return domain.ScanCheckinResponse{}, err
	}
	checkinResp = toGuestCheckinResponse(checkin, guest, canManage)
	return domain.ScanCheckinResponse{Checkin: checkinResp, AlreadyCheckedIn: alreadyCheckedIn}, nil
}

// GetCheckinSummary returns live capacity and attendance counts for eventID.
func (s *Service) GetCheckinSummary(ctx context.Context, p authx.Principal, eventID uuid.UUID) (domain.CheckinSummaryResponse, error) {
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.CheckinSummaryResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.CheckinSummaryResponse{}, err
	}

	canManage, canScanCheckin, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return domain.CheckinSummaryResponse{}, err
	}
	if !canManage && !canScanCheckin {
		return domain.CheckinSummaryResponse{}, domain.ErrForbidden
	}

	committed, checkedIn, pendingGuests, err := s.repo.GetCheckinSummary(ctx, eventID)
	if err != nil {
		return domain.CheckinSummaryResponse{}, err
	}
	var remainingSlots *int
	if ev.MaxCapacity != nil {
		rem := max(*ev.MaxCapacity-committed, 0)
		remainingSlots = &rem
	}
	return domain.CheckinSummaryResponse{
		TotalCommitted: committed,
		TotalCheckedIn: checkedIn,
		MaxCapacity:    ev.MaxCapacity,
		RemainingSlots: remainingSlots,
		PendingGuests:  pendingGuests,
	}, nil
}

// SearchCheckins searches check-in attendance records with cursor pagination and PII redaction for non-managers.
func (s *Service) SearchCheckins(
	ctx context.Context,
	p authx.Principal,
	eventID uuid.UUID,
	req domain.CheckinSearchRequest,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.EventCheckinResponse, bool, error) {
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return nil, false, domain.ErrEventNotFound
	}
	if err != nil {
		return nil, false, err
	}

	canManage, canScanCheckin, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return nil, false, err
	}
	if !canManage && !canScanCheckin {
		return nil, false, domain.ErrForbidden
	}

	rows, err := s.repo.SearchCheckins(
		ctx,
		eventID,
		strings.TrimSpace(req.Q),
		canManage,
		cursorAt,
		cursorID,
		limit+1,
	)
	if err != nil {
		return nil, false, err
	}

	hasMore := false
	if len(rows) > limit {
		hasMore = true
		rows = rows[:limit]
	}

	out := make([]domain.EventCheckinResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, checkinRowToResponse(row, canManage))
	}
	return out, hasMore, nil
}

// PrepareCheckinExport validates manager access, event existence, and resolves parish timezone before CSV streaming.
func (s *Service) PrepareCheckinExport(ctx context.Context, p authx.Principal, eventID uuid.UUID) (*time.Location, error) {
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return nil, domain.ErrEventNotFound
	}
	if err != nil {
		return nil, err
	}

	canManage, _, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return nil, err
	}
	if !canManage {
		return nil, domain.ErrForbidden
	}

	return s.ResolveParokiLocation(ctx, p.ParokiID), nil
}

// ListCheckinsBatch returns a keyset-paginated batch of check-in rows for CSV export.
func (s *Service) ListCheckinsBatch(
	ctx context.Context,
	eventID uuid.UUID,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]repo.CheckinRow, error) {
	return s.repo.ListCheckinsBatch(ctx, eventID, cursorAt, cursorID, limit)
}

// GetVenueQR returns the signed venue self-check-in URL for an event.
func (s *Service) GetVenueQR(ctx context.Context, p authx.Principal, eventID uuid.UUID) (domain.VenueQRResponse, error) {
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.VenueQRResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.VenueQRResponse{}, err
	}

	canManage, canScanCheckin, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return domain.VenueQRResponse{}, err
	}
	if !canManage && !canScanCheckin {
		return domain.VenueQRResponse{}, domain.ErrForbidden
	}

	if !ev.CheckinEnabled || ev.Status == event.StatusCancelled {
		return domain.VenueQRResponse{}, domain.ErrCheckinClosed
	}
	if ev.Scope == event.ScopeOrganisasi {
		return domain.VenueQRResponse{}, domain.ErrVenueQRPrivate
	}

	url, err := s.buildVenueCheckinURL(ev)
	if err != nil {
		return domain.VenueQRResponse{}, err
	}
	return domain.VenueQRResponse{
		CheckinURL:         url,
		VenueSecretVersion: ev.VenueSecretVersion,
	}, nil
}

// RotateVenueQR increments venue_secret_version and returns the new signed venue self-check-in URL.
func (s *Service) RotateVenueQR(ctx context.Context, p authx.Principal, eventID uuid.UUID) (domain.VenueQRResponse, error) {
	if s.cipher == nil {
		return domain.VenueQRResponse{}, errCipherNotConfigured
	}
	ev, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.VenueQRResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.VenueQRResponse{}, err
	}

	canManage, _, err := s.resolveCheckinAccess(ctx, p, ev)
	if err != nil {
		return domain.VenueQRResponse{}, err
	}
	if !canManage {
		return domain.VenueQRResponse{}, domain.ErrForbidden
	}

	if !ev.CheckinEnabled || ev.Status == event.StatusCancelled {
		return domain.VenueQRResponse{}, domain.ErrCheckinClosed
	}
	if ev.Scope == event.ScopeOrganisasi {
		return domain.VenueQRResponse{}, domain.ErrVenueQRPrivate
	}

	updated, err := s.repo.RotateVenueSecretVersion(ctx, p.ParokiID, eventID)
	if err != nil {
		return domain.VenueQRResponse{}, err
	}
	url, err := s.buildVenueCheckinURL(updated)
	if err != nil {
		return domain.VenueQRResponse{}, err
	}
	return domain.VenueQRResponse{
		CheckinURL:         url,
		VenueSecretVersion: updated.VenueSecretVersion,
	}, nil
}

func (s *Service) loadPublicEvent(ctx context.Context, shareToken string) (*ent.Event, error) {
	ev, err := s.repo.GetEventByShareToken(ctx, strings.TrimSpace(shareToken))
	if ent.IsNotFound(err) {
		return nil, domain.ErrEventNotFound
	}
	if err != nil {
		return nil, err
	}
	if ev.Scope == event.ScopeOrganisasi || (ev.Scope == event.ScopeParoki && !ev.CheckinEnabled) {
		return nil, domain.ErrEventNotFound
	}
	return ev, nil
}

// GetPublicEvent returns public-safe event details (redacting sensitive fields for unauthenticated paroki callers).
func (s *Service) GetPublicEvent(
	ctx context.Context,
	shareToken string,
	principal *authx.Principal,
) (domain.PublicEventResponse, error) {
	ev, err := s.loadPublicEvent(ctx, shareToken)
	if err != nil {
		return domain.PublicEventResponse{}, err
	}

	loc := s.ResolveParokiLocation(ctx, ev.ParokiID)
	now := time.Now().UTC()
	res := domain.PublicEventResponse{
		ID:              ev.ID,
		Title:           ev.Title,
		Location:        ev.Location,
		StartAt:         ev.StartAt,
		EndAt:           ev.EndAt,
		Timezone:        loc.String(),
		Scope:           string(ev.Scope),
		Status:          string(ev.Status),
		RequireApproval: ev.RequireApproval,
		CheckinEnabled:  ev.CheckinEnabled,
		CheckinOpen:     isCheckinWindowOpen(ev, now),
		IsAuthenticated: principal != nil,
	}

	isMember := false
	if principal != nil {
		mem, err := s.repo.IsParokiTenantMember(ctx, ev.ParokiID, principal.UserID)
		if err != nil {
			return domain.PublicEventResponse{}, err
		}
		isMember = mem
		res.IsParokiMember = &mem
		if mem {
			rsvp, err := s.repo.FindUserRSVP(ctx, ev.ID, principal.UserID)
			if err != nil && !ent.IsNotFound(err) {
				return domain.PublicEventResponse{}, err
			}
			if rsvp != nil {
				st := string(rsvp.Status)
				res.MyRsvpStatus = &st
			}
			checkin, err := s.repo.GetUserCheckin(ctx, ev.ID, principal.UserID)
			if err != nil && !ent.IsNotFound(err) {
				return domain.PublicEventResponse{}, err
			}
			if checkin != nil {
				res.MyCheckedInAt = &checkin.CheckedInAt
			}
		}
	}

	if ev.Scope == event.ScopeTerbuka || isMember {
		res.Description = ev.Description
		res.LocationURL = ev.LocationURL
		res.CoverURL = ev.CoverURL
		res.MaxCapacity = ev.MaxCapacity
		if ev.MaxCapacity != nil {
			committed, err := s.repo.CountCommitted(ctx, ev.ID)
			if err != nil {
				return domain.PublicEventResponse{}, err
			}
			rem := max(*ev.MaxCapacity-committed, 0)
			res.RemainingSlots = &rem
		}
	}

	return res, nil
}

// RegisterPublicGuest registers a public guest for a terbuka event or returns a duplicate-safe response.
func (s *Service) RegisterPublicGuest(
	ctx context.Context,
	shareToken string,
	req domain.PublicRegisterRequest,
) (domain.PublicRegisterResponse, bool, error) {
	if s.cipher == nil {
		return domain.PublicRegisterResponse{}, false, errCipherNotConfigured
	}
	ev, err := s.loadPublicEvent(ctx, shareToken)
	if err != nil {
		return domain.PublicRegisterResponse{}, false, err
	}
	if ev.Scope != event.ScopeTerbuka {
		return domain.PublicRegisterResponse{}, false, domain.ErrPublicGuestDisabled
	}

	now := time.Now().UTC()
	if !isRegistrationOpen(ev, now) {
		return domain.PublicRegisterResponse{}, false, domain.ErrRegistrationClosed
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return domain.PublicRegisterResponse{}, false, domain.ValidationError("name", "REQUIRED", "Name is required.")
	}
	phone, err := normalizeGuestPhone(req.Phone)
	if err != nil {
		return domain.PublicRegisterResponse{}, false, err
	}
	email := normalizeOptionalGuestEmail(req.Email)

	var existing *ent.EventGuest
	var created *ent.EventGuest
	var isDuplicate bool

	if err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if err := txRepo.AcquireCapacityLock(ctx, ev.ID); err != nil {
			return err
		}

		byPhone, byEmail, err := txRepo.FindGuestByPhoneOrEmail(ctx, ev.ID, &phone, email)
		if err != nil {
			return err
		}
		if byPhone != nil && byEmail != nil && byPhone.ID != byEmail.ID {
			return domain.ErrGuestConflict
		}
		if byPhone != nil {
			existing = byPhone
		} else if byEmail != nil {
			existing = byEmail
		}

		if existing != nil {
			isDuplicate = true
			return nil
		}

		status := eventguest.StatusPending
		var approvedAt *time.Time
		if !ev.RequireApproval {
			status = eventguest.StatusApproved
			approvedAt = &now
			if ev.MaxCapacity != nil {
				committed, err := txRepo.CountCommitted(ctx, ev.ID)
				if err != nil {
					return err
				}
				if committed >= *ev.MaxCapacity {
					return domain.ErrCapacityFull
				}
			}
		}

		created, err = createGuestWithRetry(ctx, txRepo, repo.CreateEventGuestInput{
			ParokiID:   ev.ParokiID,
			EventID:    ev.ID,
			Name:       name,
			Phone:      &phone,
			Email:      email,
			Status:     status,
			Source:     eventguest.SourcePublic,
			ApprovedAt: approvedAt,
		})
		return err
	}); err != nil {
		return domain.PublicRegisterResponse{}, false, err
	}

	if isDuplicate {
		if (existing.Status == eventguest.StatusPending || existing.Status == eventguest.StatusApproved) &&
			(existing.LastNotifiedAt == nil || now.Sub(*existing.LastNotifiedAt) >= 5*time.Minute) {
			s.dispatchGuestNotification(ctx, ev, existing)
		}
		return domain.PublicRegisterResponse{
			AlreadyRegistered: true,
			Status:            string(existing.Status),
		}, false, nil
	}

	statusToken, err := s.signStatusToken(ev.ID, created.ID)
	if err != nil {
		return domain.PublicRegisterResponse{}, false, err
	}
	res := domain.PublicRegisterResponse{
		AlreadyRegistered: false,
		Status:            string(created.Status),
		StatusToken:       &statusToken,
		TicketCode:        &created.TicketCode,
	}
	if created.Status == eventguest.StatusApproved {
		if ev.CheckinEnabled {
			qrPayload, err := s.signGuestQR(ev.ID, created.ID)
			if err != nil {
				return domain.PublicRegisterResponse{}, false, err
			}
			res.QRPayload = &qrPayload
		}
		s.dispatchGuestNotification(ctx, ev, created)
	}
	return res, true, nil
}

// GetPublicGuestStatus verifies statusToken and returns the guest's registration status and QR payload.
func (s *Service) GetPublicGuestStatus(
	ctx context.Context,
	shareToken, statusToken string,
) (domain.PublicGuestStatusResponse, error) {
	if s.cipher == nil {
		return domain.PublicGuestStatusResponse{}, errCipherNotConfigured
	}
	ev, err := s.loadPublicEvent(ctx, shareToken)
	if err != nil {
		return domain.PublicGuestStatusResponse{}, err
	}
	guestID, err := s.verifyStatusToken(ev.ID, statusToken)
	if err != nil {
		return domain.PublicGuestStatusResponse{}, err
	}
	g, err := s.repo.GetGuestByIDInEvent(ctx, ev.ID, guestID)
	if ent.IsNotFound(err) {
		return domain.PublicGuestStatusResponse{}, domain.ErrGuestNotFound
	}
	if err != nil {
		return domain.PublicGuestStatusResponse{}, err
	}

	res := domain.PublicGuestStatusResponse{
		Name:       g.Name,
		Status:     string(g.Status),
		TicketCode: g.TicketCode,
	}
	if g.Status == eventguest.StatusApproved && ev.CheckinEnabled {
		qrPayload, err := s.signGuestQR(ev.ID, g.ID)
		if err != nil {
			return domain.PublicGuestStatusResponse{}, err
		}
		res.QRPayload = &qrPayload
	}
	checkin, err := s.repo.GetGuestCheckin(ctx, ev.ID, g.ID)
	if err != nil && !ent.IsNotFound(err) {
		return domain.PublicGuestStatusResponse{}, err
	}
	if checkin != nil {
		res.CheckedInAt = &checkin.CheckedInAt
	}
	return res, nil
}

// SelfCheckin performs venue QR self-check-in for an authenticated parishioner or ticket-code guest.
func (s *Service) SelfCheckin(
	ctx context.Context,
	shareToken string,
	principal *authx.Principal,
	req domain.PublicSelfCheckinRequest,
) (domain.PublicSelfCheckinResponse, error) {
	if s.cipher == nil {
		return domain.PublicSelfCheckinResponse{}, errCipherNotConfigured
	}
	ev, err := s.loadPublicEvent(ctx, shareToken)
	if err != nil {
		return domain.PublicSelfCheckinResponse{}, err
	}
	if err := s.verifyVenueSecret(ev, req.V); err != nil {
		return domain.PublicSelfCheckinResponse{}, err
	}
	now := time.Now().UTC()
	if !isCheckinWindowOpen(ev, now) {
		return domain.PublicSelfCheckinResponse{}, domain.ErrCheckinClosed
	}

	if req.TicketCode != nil && strings.TrimSpace(*req.TicketCode) != "" {
		code := normalizeTicketCode(*req.TicketCode)
		var guest *ent.EventGuest
		var checkin *ent.EventCheckin
		var already bool
		if err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
			if err := txRepo.AcquireCapacityLock(ctx, ev.ID); err != nil {
				return err
			}
			g, err := txRepo.FindGuestByTicketCode(ctx, ev.ID, code)
			if ent.IsNotFound(err) {
				return domain.ErrGuestNotFound
			}
			if err != nil {
				return err
			}
			switch g.Status {
			case eventguest.StatusRejected:
				return domain.ErrGuestRejected
			case eventguest.StatusPending:
				return domain.ErrGuestNotApproved
			}
			guest = g
			checkin, already, err = txRepo.CheckinGuest(
				ctx,
				ev.ParokiID,
				ev.ID,
				g.ID,
				eventcheckin.MethodSelfVenueQr,
				nil,
				now,
			)
			return err
		}); err != nil {
			return domain.PublicSelfCheckinResponse{}, err
		}
		return domain.PublicSelfCheckinResponse{
			AttendeeName:     guest.Name,
			CheckedInAt:      checkin.CheckedInAt,
			AlreadyCheckedIn: already,
		}, nil
	}

	if principal == nil {
		return domain.PublicSelfCheckinResponse{}, domain.ValidationError("ticketCode", "REQUIRED", "Ticket code is required.")
	}

	isMember, err := s.repo.IsParokiTenantMember(ctx, ev.ParokiID, principal.UserID)
	if err != nil {
		return domain.PublicSelfCheckinResponse{}, err
	}
	if !isMember {
		return domain.PublicSelfCheckinResponse{}, domain.ErrForbidden
	}

	var checkin *ent.EventCheckin
	var already bool
	if err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if err := txRepo.AcquireCapacityLock(ctx, ev.ID); err != nil {
			return err
		}
		rsvp, err := txRepo.FindUserRSVP(ctx, ev.ID, principal.UserID)
		if ent.IsNotFound(err) || (err == nil && rsvp.Status != eventrsvp.StatusGoing) {
			return domain.ErrRSVPNotGoing
		}
		if err != nil {
			return err
		}
		checkin, already, err = txRepo.CheckinUser(
			ctx,
			ev.ParokiID,
			ev.ID,
			principal.UserID,
			eventcheckin.MethodSelfVenueQr,
			nil,
			now,
		)
		return err
	}); err != nil {
		return domain.PublicSelfCheckinResponse{}, err
	}

	usersMap, err := s.repo.LoadUsers(ctx, []uuid.UUID{principal.UserID})
	if err != nil {
		return domain.PublicSelfCheckinResponse{}, err
	}
	attendeeName := ""
	if u := usersMap[principal.UserID]; u != nil {
		attendeeName = u.Name
	}
	return domain.PublicSelfCheckinResponse{
		AttendeeName:     attendeeName,
		CheckedInAt:      checkin.CheckedInAt,
		AlreadyCheckedIn: already,
	}, nil
}

func (s *Service) dispatchGuestNotification(ctx context.Context, ev *ent.Event, g *ent.EventGuest) {
	if s.publicURL == "" {
		slog.WarnContext(ctx, "event guest notification skipped: publicURL is empty", "event_id", ev.ID, "guest_id", g.ID)
		return
	}
	if s.gowa == nil && s.mailer == nil {
		slog.WarnContext(ctx, "event guest notification skipped: no notification channel configured", "event_id", ev.ID, "guest_id", g.ID)
		return
	}
	if ev.ShareToken == nil || *ev.ShareToken == "" {
		return
	}
	statusToken, err := s.signStatusToken(ev.ID, g.ID)
	if err != nil {
		slog.WarnContext(ctx, "event guest notification skipped: failed to sign status token", "event_id", ev.ID, "guest_id", g.ID, "error", err)
		return
	}

	loc := s.ResolveParokiLocation(ctx, ev.ParokiID)
	whenStr := ev.StartAt.In(loc).Format("02 Jan 2006 15:04 MST")
	statusURL := fmt.Sprintf("%s/e/%s/status/%s", s.publicURL, *ev.ShareToken, statusToken)
	subject := fmt.Sprintf("Tiket Acara: %s", ev.Title)
	body := fmt.Sprintf(
		"Halo %s, pendaftaran Anda untuk %s (%s) telah dikonfirmasi. Lihat status dan QR tiket Anda di: %s",
		g.Name,
		ev.Title,
		whenStr,
		statusURL,
	)

	s.bgWG.Add(1)
	bgCtx := context.WithoutCancel(ctx)
	go func() {
		defer s.bgWG.Done()
		runCtx, cancel := context.WithTimeout(bgCtx, 10*time.Second)
		defer cancel()

		select {
		case s.notifySem <- struct{}{}:
			defer func() { <-s.notifySem }()
		case <-runCtx.Done():
			slog.WarnContext(runCtx, "event guest notification timed out waiting for worker slot", "event_id", ev.ID, "guest_id", g.ID)
			return
		}

		sent := false
		if s.gowa != nil && g.Phone != nil && *g.Phone != "" {
			if err := s.gowa.SendMessage(runCtx, *g.Phone, body); err != nil {
				slog.WarnContext(runCtx, "event guest whatsapp notification failed", "event_id", ev.ID, "guest_id", g.ID, "error", err)
			} else {
				sent = true
			}
		}
		if s.mailer != nil && g.Email != nil && *g.Email != "" {
			if err := s.mailer.Send(runCtx, mailx.Message{
				To:       *g.Email,
				Subject:  subject,
				TextBody: body,
			}); err != nil {
				slog.WarnContext(runCtx, "event guest email notification failed", "event_id", ev.ID, "guest_id", g.ID, "error", err)
			} else {
				sent = true
			}
		}

		if sent {
			if err := s.repo.UpdateGuestLastNotifiedAt(runCtx, g.ID, time.Now().UTC()); err != nil {
				slog.WarnContext(runCtx, "failed to update guest last_notified_at", "event_id", ev.ID, "guest_id", g.ID, "error", err)
			}
		}
	}()
}

func toGuestResponse(g *ent.EventGuest, c *ent.EventCheckin, includePII bool) domain.EventGuestResponse {
	res := domain.EventGuestResponse{
		ID:              g.ID,
		EventID:         g.EventID,
		Name:            g.Name,
		Status:          string(g.Status),
		Source:          string(g.Source),
		TicketCode:      g.TicketCode,
		ApprovedAt:      g.ApprovedAt,
		RejectionReason: g.RejectionReason,
		CreatedAt:       g.CreatedAt,
	}
	if includePII {
		res.Phone = g.Phone
		res.Email = g.Email
	}
	if c != nil {
		res.CheckedInAt = &c.CheckedInAt
	}
	return res
}

func toUserCheckinResponse(c *ent.EventCheckin, u *ent.User, includePII bool) domain.EventCheckinResponse {
	res := domain.EventCheckinResponse{
		ID:           c.ID,
		EventID:      c.EventID,
		AttendeeType: "user",
		UserID:       c.UserID,
		Method:       string(c.Method),
		CheckedInBy:  c.CheckedInBy,
		CheckedInAt:  c.CheckedInAt,
	}
	if u != nil {
		res.Name = u.Name
		if includePII {
			res.Phone = u.Phone
			if u.Email != "" {
				em := u.Email
				res.Email = &em
			}
		}
	}
	return res
}

func toGuestCheckinResponse(c *ent.EventCheckin, g *ent.EventGuest, includePII bool) domain.EventCheckinResponse {
	res := domain.EventCheckinResponse{
		ID:           c.ID,
		EventID:      c.EventID,
		AttendeeType: "guest",
		GuestID:      c.GuestID,
		Method:       string(c.Method),
		CheckedInBy:  c.CheckedInBy,
		CheckedInAt:  c.CheckedInAt,
	}
	if g != nil {
		res.Name = g.Name
		src := string(g.Source)
		res.Source = &src
		code := g.TicketCode
		res.TicketCode = &code
		if includePII {
			res.Phone = g.Phone
			res.Email = g.Email
		}
	}
	return res
}

func checkinRowToResponse(row repo.CheckinRow, includePII bool) domain.EventCheckinResponse {
	res := domain.EventCheckinResponse{
		ID:          row.ID,
		EventID:     row.EventID,
		UserID:      row.UserID,
		GuestID:     row.GuestID,
		Method:      row.Method,
		CheckedInBy: row.CheckedInBy,
		CheckedInAt: row.CheckedInAt,
	}
	if row.UserID != nil {
		res.AttendeeType = "user"
		if row.UserName != nil {
			res.Name = *row.UserName
		}
		if includePII {
			res.Phone = row.UserPhone
			res.Email = row.UserEmail
		}
	} else {
		res.AttendeeType = "guest"
		if row.GuestName != nil {
			res.Name = *row.GuestName
		}
		res.Source = row.GuestSource
		res.TicketCode = row.GuestTicketCode
		if includePII {
			res.Phone = row.GuestPhone
			res.Email = row.GuestEmail
		}
	}
	return res
}
