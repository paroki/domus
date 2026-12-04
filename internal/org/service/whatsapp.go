package service

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/gowa"
)

const (
	whatsAppBindCodePrefix = "DOMUS-"
	whatsAppBindCodeTTL    = 10 * time.Minute
)

var bindCodeEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateWhatsAppBindCode generates and persists a 10-minute single-use WhatsApp group bind code.
func (s *Service) GenerateWhatsAppBindCode(ctx context.Context, p authx.Principal, orgID uuid.UUID) (domain.WhatsAppBindCodeResponse, error) {
	orgRow, err := s.repo.FindOrgInParoki(ctx, p.ParokiID, orgID)
	if ent.IsNotFound(err) {
		return domain.WhatsAppBindCodeResponse{}, domain.ErrOrgNotFound
	}
	if err != nil {
		return domain.WhatsAppBindCodeResponse{}, err
	}

	isOrgAdm, err := s.isOrgAdmin(p, orgID)
	if err != nil {
		return domain.WhatsAppBindCodeResponse{}, err
	}
	isParokiAdm, err := s.isParokiAdmin(p, p.ParokiID)
	if err != nil {
		return domain.WhatsAppBindCodeResponse{}, err
	}
	if !isOrgAdm && !isParokiAdm {
		return domain.WhatsAppBindCodeResponse{}, domain.ErrForbidden
	}

	if orgRow.WhatsappGroupJid != nil && strings.TrimSpace(*orgRow.WhatsappGroupJid) != "" {
		return domain.WhatsAppBindCodeResponse{}, domain.ErrWhatsAppGroupAlreadyLinked
	}

	code, err := generateBindCode()
	if err != nil {
		return domain.WhatsAppBindCodeResponse{}, err
	}
	expiresAt := time.Now().UTC().Add(whatsAppBindCodeTTL)
	affected, err := s.repo.SetBindCode(ctx, orgID, code, expiresAt)
	if err != nil {
		return domain.WhatsAppBindCodeResponse{}, err
	}
	if affected == 0 {
		return domain.WhatsAppBindCodeResponse{}, domain.ErrWhatsAppGroupAlreadyLinked
	}

	return domain.WhatsAppBindCodeResponse{
		Code:      code,
		ExpiresAt: expiresAt,
		Command:   "@Gabriel /link " + code,
	}, nil
}

// LookupActiveBindCode resolves an active, unlinked bind code to (orgID, parokiID).
func (s *Service) LookupActiveBindCode(ctx context.Context, code string) (uuid.UUID, uuid.UUID, error) {
	norm := strings.ToUpper(strings.TrimSpace(code))
	if norm == "" {
		return uuid.Nil, uuid.Nil, domain.ErrWhatsAppBindCodeInvalid
	}
	orgRow, err := s.repo.LookupActiveBindCode(ctx, norm, time.Now().UTC())
	if ent.IsNotFound(err) {
		return uuid.Nil, uuid.Nil, domain.ErrWhatsAppBindCodeInvalid
	}
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return orgRow.ID, orgRow.ParokiID, nil
}

// RedeemWhatsAppBindCode validates actor admin status and atomically links groupJID to the organization.
func (s *Service) RedeemWhatsAppBindCode(ctx context.Context, code, groupJID string, actorUserID uuid.UUID) (uuid.UUID, uuid.UUID, string, error) {
	normCode := strings.ToUpper(strings.TrimSpace(code))
	normJID := strings.TrimSpace(groupJID)
	if normCode == "" || normJID == "" {
		return uuid.Nil, uuid.Nil, "", domain.ErrWhatsAppBindCodeInvalid
	}

	now := time.Now().UTC()
	orgRow, err := s.repo.LookupActiveBindCode(ctx, normCode, now)
	if ent.IsNotFound(err) {
		return uuid.Nil, uuid.Nil, "", domain.ErrWhatsAppBindCodeInvalid
	}
	if err != nil {
		return uuid.Nil, uuid.Nil, "", err
	}

	isAdm, err := s.IsAdmin(ctx, orgRow.ID, actorUserID)
	if err != nil {
		return uuid.Nil, uuid.Nil, "", err
	}
	if !isAdm {
		return uuid.Nil, uuid.Nil, "", domain.ErrForbidden
	}

	affected, err := s.repo.RedeemBindCodeAtomic(ctx, orgRow.ID, normCode, normJID, now)
	if err != nil {
		if ent.IsConstraintError(err) {
			return uuid.Nil, uuid.Nil, "", domain.ErrWhatsAppGroupAlreadyLinked
		}
		return uuid.Nil, uuid.Nil, "", err
	}
	if affected == 0 {
		latest, findErr := s.repo.FindOrgByID(ctx, orgRow.ID)
		if findErr == nil && latest.WhatsappGroupJid != nil && *latest.WhatsappGroupJid != "" {
			return uuid.Nil, uuid.Nil, "", domain.ErrWhatsAppGroupAlreadyLinked
		}
		return uuid.Nil, uuid.Nil, "", domain.ErrWhatsAppBindCodeInvalid
	}

	return orgRow.ID, orgRow.ParokiID, orgRow.Name, nil
}

// UnlinkWhatsAppGroup clears WhatsApp binding/code fields on orgID and invokes the unlink hook.
func (s *Service) UnlinkWhatsAppGroup(ctx context.Context, p authx.Principal, orgID uuid.UUID) error {
	if _, err := s.repo.FindOrgInParoki(ctx, p.ParokiID, orgID); ent.IsNotFound(err) {
		return domain.ErrOrgNotFound
	} else if err != nil {
		return err
	}

	isOrgAdm, err := s.isOrgAdmin(p, orgID)
	if err != nil {
		return err
	}
	isParokiAdm, err := s.isParokiAdmin(p, p.ParokiID)
	if err != nil {
		return err
	}
	if !isOrgAdm && !isParokiAdm {
		return domain.ErrForbidden
	}

	if _, err := s.repo.ClearWhatsAppBinding(ctx, p.ParokiID, orgID); err != nil {
		return err
	}
	return s.invokeWhatsAppUnlink(ctx, p.ParokiID, orgID)
}

// GetByWhatsAppGroupJID returns the non-deleted Organization linked to groupJID.
func (s *Service) GetByWhatsAppGroupJID(ctx context.Context, groupJID string) (*domain.OrganizationResponse, error) {
	norm := strings.TrimSpace(groupJID)
	if norm == "" {
		return nil, domain.ErrOrgNotFound
	}
	row, err := s.repo.GetByWhatsAppGroupJID(ctx, norm)
	if ent.IsNotFound(err) {
		return nil, domain.ErrOrgNotFound
	}
	if err != nil {
		return nil, err
	}
	res := s.toOrgResponse(row, nil)
	return &res, nil
}

// EvalWhatsAppReminderWindows returns the eligible reminder windows (subset of ["advance", "h-1h"])
// for an event starting at startAt evaluated at now in loc.
func EvalWhatsAppReminderWindows(startAt, now time.Time, loc *time.Location) []string {
	if loc == nil {
		loc = time.UTC
	}
	if !now.Before(startAt) {
		return nil
	}

	startLocal := startAt.In(loc)
	nowLocal := now.In(loc)
	h1hStart := startAt.Add(-time.Hour)

	var advanceTarget time.Time
	if startLocal.Hour() < 10 {
		prevDay := startLocal.AddDate(0, 0, -1)
		advanceTarget = time.Date(prevDay.Year(), prevDay.Month(), prevDay.Day(), 20, 0, 0, 0, loc)
	} else {
		advanceTarget = time.Date(startLocal.Year(), startLocal.Month(), startLocal.Day(), 10, 0, 0, 0, loc)
	}

	var windows []string
	inQuietHours := nowLocal.Hour() >= 22 || nowLocal.Hour() < 6
	if !inQuietHours && !now.Before(advanceTarget) && now.Before(h1hStart) {
		windows = append(windows, "advance")
	}
	if !now.Before(h1hStart) && now.Before(startAt) {
		windows = append(windows, "h-1h")
	}
	return windows
}

// NotifyWhatsAppGroup sends a deduplicated reminder message to an organization's linked WhatsApp group.
// Uses at-most-once semantics: the dedup row in org_notification_logs is never deleted on send failure.
func (s *Service) NotifyWhatsAppGroup(
	ctx context.Context,
	orgID uuid.UUID,
	kind string,
	refID uuid.UUID,
	eventStartAt time.Time,
	window, message string,
) (bool, error) {
	if s.gowa == nil || strings.TrimSpace(message) == "" {
		return false, nil
	}

	orgRow, err := s.repo.FindOrgByID(ctx, orgID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if orgRow.WhatsappGroupJid == nil || strings.TrimSpace(*orgRow.WhatsappGroupJid) == "" {
		return false, nil
	}
	groupJID := strings.TrimSpace(*orgRow.WhatsappGroupJid)

	inserted, err := s.repo.TryRecordNotificationLog(
		ctx,
		orgRow.ID,
		orgRow.ParokiID,
		kind,
		refID,
		eventStartAt.UTC(),
		window,
		time.Now().UTC(),
	)
	if err != nil {
		return false, err
	}
	if !inserted {
		return false, nil
	}

	err = s.gowa.SendMessage(ctx, groupJID, message)
	if err != nil && isTransientGowaError(ctx, err) {
		delay := s.retryDelay
		if delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				slog.Warn("whatsapp group notification retry canceled", "org_id", orgID, "kind", kind, "ref_id", refID, "window", window, "error", ctx.Err())
				return false, ctx.Err()
			case <-timer.C:
			}
		}
		err = s.gowa.SendMessage(ctx, groupJID, message)
	}
	if err != nil {
		slog.Warn("whatsapp group notification send failed", "org_id", orgID, "kind", kind, "ref_id", refID, "window", window, "error", err)
		return false, err
	}
	return true, nil
}

// CleanupExpiredOrgNotificationLogs deletes org_notification_logs rows older than before.
func (s *Service) CleanupExpiredOrgNotificationLogs(ctx context.Context, before time.Time) (int, error) {
	return s.repo.CleanupExpiredNotificationLogs(ctx, before)
}

func generateBindCode() (string, error) {
	var buf [4]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return whatsAppBindCodePrefix + bindCodeEncoding.EncodeToString(buf[:])[:6], nil
}

func isTransientGowaError(ctx context.Context, err error) bool {
	if err == nil || ctx.Err() != nil {
		return false
	}
	if errors.Is(err, gowa.ErrInvalidJID) {
		return false
	}
	// Permanent 4xx HTTP errors from GOWA should not be retried.
	if strings.Contains(err.Error(), "returned HTTP 4") {
		return false
	}
	return true
}
