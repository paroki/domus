package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/user"
	"github.com/paroki/domus/ent/userdevicetoken"
	"github.com/paroki/domus/ent/usernotificationlog"
)

// UpsertDeviceToken creates or updates a native push device token keyed by token.
func (r *Repository) UpsertDeviceToken(
	ctx context.Context,
	userID uuid.UUID,
	sessionID *uuid.UUID,
	platform userdevicetoken.Platform,
	token, deviceName string,
) (*ent.UserDeviceToken, error) {
	existing, err := r.client.UserDeviceToken.Query().
		Where(userdevicetoken.TokenEQ(token)).
		Only(ctx)
	if err == nil {
		upd := r.client.UserDeviceToken.UpdateOneID(existing.ID).
			SetUserID(userID).
			SetPlatform(platform).
			SetDeviceName(deviceName)
		if sessionID != nil && *sessionID != uuid.Nil {
			upd.SetSessionID(*sessionID)
		} else {
			upd.ClearSessionID()
		}
		return upd.Save(ctx)
	}
	if !ent.IsNotFound(err) {
		return nil, err
	}

	cre := r.client.UserDeviceToken.Create().
		SetUserID(userID).
		SetPlatform(platform).
		SetToken(token).
		SetDeviceName(deviceName)
	if sessionID != nil && *sessionID != uuid.Nil {
		cre.SetSessionID(*sessionID)
	}
	return cre.Save(ctx)
}

// DeleteDeviceTokenByUserAndID removes a device token owned by userID matching id.
func (r *Repository) DeleteDeviceTokenByUserAndID(ctx context.Context, userID, id uuid.UUID) (int, error) {
	return r.client.UserDeviceToken.Delete().
		Where(
			userdevicetoken.UserIDEQ(userID),
			userdevicetoken.IDEQ(id),
		).
		Exec(ctx)
}

// DeleteDeviceTokenByID hard-deletes a device token by primary key.
func (r *Repository) DeleteDeviceTokenByID(ctx context.Context, id uuid.UUID) error {
	return r.client.UserDeviceToken.DeleteOneID(id).Exec(ctx)
}

// DeleteDeviceTokensBySessionID hard-deletes device tokens bound to sessionID.
func (r *Repository) DeleteDeviceTokensBySessionID(ctx context.Context, sessionID uuid.UUID) error {
	_, err := r.client.UserDeviceToken.Delete().
		Where(userdevicetoken.SessionIDEQ(sessionID)).
		Exec(ctx)
	return err
}

// DeleteDeviceTokensByUserID hard-deletes all device tokens owned by userID.
func (r *Repository) DeleteDeviceTokensByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.client.UserDeviceToken.Delete().
		Where(userdevicetoken.UserIDEQ(userID)).
		Exec(ctx)
	return err
}

// ListDeviceTokensByUserID returns all native push device tokens for userID.
func (r *Repository) ListDeviceTokensByUserID(ctx context.Context, userID uuid.UUID) ([]*ent.UserDeviceToken, error) {
	return r.client.UserDeviceToken.Query().
		Where(userdevicetoken.UserIDEQ(userID)).
		Order(ent.Desc(userdevicetoken.FieldCreatedAt)).
		All(ctx)
}

// CountDeviceTokensByUserID counts active native push device tokens for userID.
func (r *Repository) CountDeviceTokensByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	return r.client.UserDeviceToken.Query().
		Where(userdevicetoken.UserIDEQ(userID)).
		Count(ctx)
}

// TouchDeviceTokenLastUsed records the latest successful delivery timestamp.
func (r *Repository) TouchDeviceTokenLastUsed(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.client.UserDeviceToken.UpdateOneID(id).
		SetLastUsedAt(at).
		Exec(ctx)
}

// TryRecordNotificationLog inserts a deduplication log row; returns (false, nil) if already recorded.
func (r *Repository) TryRecordNotificationLog(
	ctx context.Context,
	userID uuid.UUID,
	parokiID *uuid.UUID,
	kind string,
	refID uuid.UUID,
	window string,
	sentAt time.Time,
) (bool, error) {
	cre := r.client.UserNotificationLog.Create().
		SetUserID(userID).
		SetKind(kind).
		SetRefID(refID).
		SetWindow(window).
		SetSentAt(sentAt)
	if parokiID != nil && *parokiID != uuid.Nil {
		cre.SetParokiID(*parokiID)
	}
	if _, err := cre.Save(ctx); err != nil {
		if ent.IsConstraintError(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// DeleteNotificationLogsBefore prunes ephemeral notification logs older than before.
func (r *Repository) DeleteNotificationLogsBefore(ctx context.Context, before time.Time) (int, error) {
	return r.client.UserNotificationLog.Delete().
		Where(usernotificationlog.SentAtLT(before)).
		Exec(ctx)
}

// ListUserTimezonesByIDs returns a map of userID -> timezone for non-deleted users.
func (r *Repository) ListUserTimezonesByIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.client.User.Query().
		Where(user.IDIn(userIDs...), user.DeletedAtIsNil()).
		Select(user.FieldID, user.FieldTimezone).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, u := range rows {
		out[u.ID] = u.Timezone
	}
	return out, nil
}
