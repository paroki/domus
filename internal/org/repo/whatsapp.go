package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/organization"
	"github.com/paroki/domus/ent/orgnotificationlog"
)

// FindOrgByID returns a non-deleted Organization by ID.
func (r *Repository) FindOrgByID(ctx context.Context, orgID uuid.UUID) (*ent.Organization, error) {
	return r.client.Organization.Query().
		Where(organization.IDEQ(orgID), organization.DeletedAtIsNil()).
		Only(ctx)
}

// SetBindCode stores an active WhatsApp bind code and expiration on an unlinked Organization.
func (r *Repository) SetBindCode(ctx context.Context, orgID uuid.UUID, code string, expiresAt time.Time) (int, error) {
	return r.client.Organization.Update().
		Where(
			organization.IDEQ(orgID),
			organization.WhatsappGroupJidIsNil(),
			organization.DeletedAtIsNil(),
		).
		SetWhatsappBindCode(code).
		SetWhatsappBindCodeExpiresAt(expiresAt).
		Save(ctx)
}

// LookupActiveBindCode returns the unlinked, non-deleted Organization matching an active bind code.
func (r *Repository) LookupActiveBindCode(ctx context.Context, code string, now time.Time) (*ent.Organization, error) {
	return r.client.Organization.Query().
		Where(
			organization.WhatsappBindCodeEQ(code),
			organization.WhatsappBindCodeExpiresAtGT(now),
			organization.WhatsappGroupJidIsNil(),
			organization.DeletedAtIsNil(),
		).
		Only(ctx)
}

// RedeemBindCodeAtomic atomically binds groupJID to orgID if the bind code is active and the org is unlinked.
func (r *Repository) RedeemBindCodeAtomic(ctx context.Context, orgID uuid.UUID, code, groupJID string, now time.Time) (int, error) {
	return r.client.Organization.Update().
		Where(
			organization.IDEQ(orgID),
			organization.WhatsappGroupJidIsNil(),
			organization.WhatsappBindCodeEQ(code),
			organization.WhatsappBindCodeExpiresAtGT(now),
			organization.DeletedAtIsNil(),
		).
		SetWhatsappGroupJid(groupJID).
		SetWhatsappLinkedAt(now).
		ClearWhatsappBindCode().
		ClearWhatsappBindCodeExpiresAt().
		Save(ctx)
}

// ClearWhatsAppBinding clears WhatsApp group binding and bind-code fields on an Organization.
func (r *Repository) ClearWhatsAppBinding(ctx context.Context, parokiID, orgID uuid.UUID) (int, error) {
	return r.client.Organization.Update().
		Where(
			organization.IDEQ(orgID),
			organization.ParokiIDEQ(parokiID),
			organization.DeletedAtIsNil(),
		).
		ClearWhatsappGroupJid().
		ClearWhatsappLinkedAt().
		ClearWhatsappBindCode().
		ClearWhatsappBindCodeExpiresAt().
		Save(ctx)
}

// GetByWhatsAppGroupJID returns the non-deleted Organization linked to groupJID.
func (r *Repository) GetByWhatsAppGroupJID(ctx context.Context, groupJID string) (*ent.Organization, error) {
	return r.client.Organization.Query().
		Where(
			organization.WhatsappGroupJidEQ(groupJID),
			organization.DeletedAtIsNil(),
		).
		Only(ctx)
}

// TryRecordNotificationLog inserts a deduplication row into org_notification_logs.
// Returns (false, nil) when a unique constraint conflict occurs (already recorded).
func (r *Repository) TryRecordNotificationLog(
	ctx context.Context,
	orgID, parokiID uuid.UUID,
	kind string,
	refID uuid.UUID,
	eventStartAt time.Time,
	window string,
	sentAt time.Time,
) (bool, error) {
	_, err := r.client.OrgNotificationLog.Create().
		SetOrgID(orgID).
		SetParokiID(parokiID).
		SetKind(kind).
		SetRefID(refID).
		SetEventStartAt(eventStartAt).
		SetWindow(window).
		SetSentAt(sentAt).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// CleanupExpiredNotificationLogs deletes org_notification_logs rows with sent_at older than before.
func (r *Repository) CleanupExpiredNotificationLogs(ctx context.Context, before time.Time) (int, error) {
	return r.client.OrgNotificationLog.Delete().
		Where(orgnotificationlog.SentAtLT(before)).
		Exec(ctx)
}
