package repo

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/keuskupan"
	"github.com/paroki/domus/ent/organization"
	"github.com/paroki/domus/ent/orgmember"
	"github.com/paroki/domus/ent/paroki"
	"github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/ent/tenantmember"
	"github.com/paroki/domus/ent/user"
	"github.com/paroki/domus/ent/useraccount"
	"github.com/paroki/domus/ent/userdevicetoken"
	"github.com/paroki/domus/ent/userotp"
	"github.com/paroki/domus/ent/usersession"
	"github.com/paroki/domus/ent/usertoken"
)

// Repository provides Ent-backed persistence for User, UserAccount, UserOTP, and UserSession.
type Repository struct {
	client *ent.Client
}

// New creates a Repository backed by the given Ent client.
func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// WithTx executes fn inside a database transaction.
func (r *Repository) WithTx(ctx context.Context, fn func(txRepo *Repository) error) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	txRepo := &Repository{client: tx.Client()}
	if err := fn(txRepo); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			return fmt.Errorf("%w (rollback failed: %v)", err, rerr)
		}
		return err
	}
	return tx.Commit()
}

// FindUserByEmail returns the active (non-soft-deleted) user matching email.
func (r *Repository) FindUserByEmail(ctx context.Context, email string) (*ent.User, error) {
	return r.client.User.Query().
		Where(user.EmailEQ(email), user.DeletedAtIsNil()).
		Only(ctx)
}

// FindUserByEmailIncludeDeleted returns the most recent user matching email, including soft-deleted records.
func (r *Repository) FindUserByEmailIncludeDeleted(ctx context.Context, email string) (*ent.User, error) {
	return r.client.User.Query().
		Where(user.EmailEQ(email)).
		Order(ent.Desc(user.FieldCreatedAt), ent.Desc(user.FieldID)).
		First(ctx)
}

// ReactivateUser restores a soft-deleted user to active status with fresh profile fields.
func (r *Repository) ReactivateUser(ctx context.Context, id uuid.UUID, name string, phone *string) (*ent.User, error) {
	upd := r.client.User.UpdateOneID(id).
		ClearDeletedAt().
		SetStatus(user.StatusActive).
		SetOnboarded(false).
		SetRoles([]string{}).
		SetName(name).
		ClearGender().
		ClearBirthDate().
		ClearAvatarURL().
		SetTimezone("Asia/Makassar").
		SetNotifyPush(true).
		SetNotifyWhatsapp(true).
		SetNotifyTelegram(true).
		ClearDefaultParokiID().
		ClearLastLoginAt()
	if phone != nil && *phone != "" {
		upd.SetPhone(*phone)
	} else {
		upd.ClearPhone()
	}
	return upd.Save(ctx)
}

// FindUserByID returns the non-soft-deleted user matching id.
func (r *Repository) FindUserByID(ctx context.Context, id uuid.UUID) (*ent.User, error) {
	return r.client.User.Query().
		Where(user.IDEQ(id), user.DeletedAtIsNil()).
		Only(ctx)
}

// CreateUser inserts a new User record.
func (r *Repository) CreateUser(ctx context.Context, email, name string, phone *string, roles []string) (*ent.User, error) {
	if roles == nil {
		roles = []string{}
	}
	q := r.client.User.Create().
		SetEmail(email).
		SetName(name).
		SetRoles(roles)
	if phone != nil && *phone != "" {
		q.SetPhone(*phone)
	}
	return q.Save(ctx)
}

// MarkUserVerified syncs verified identity fields and sets verified=true on a User.
func (r *Repository) MarkUserVerified(
	ctx context.Context,
	userID uuid.UUID,
	name string,
	gender *user.Gender,
	birthDate *string,
	verifiedAt time.Time,
) (*ent.User, error) {
	q := r.client.User.UpdateOneID(userID).
		SetVerified(true).
		SetVerifiedAt(verifiedAt)
	if name != "" {
		q.SetName(name)
	}
	if gender != nil {
		q.SetGender(*gender)
	}
	if birthDate != nil && *birthDate != "" {
		q.SetBirthDate(*birthDate)
	}
	return q.Save(ctx)
}

// UpdateUserLastLogin updates last_login_at for the given user ID.
func (r *Repository) UpdateUserLastLogin(ctx context.Context, id uuid.UUID, at time.Time) (*ent.User, error) {
	return r.client.User.UpdateOneID(id).
		SetLastLoginAt(at).
		Save(ctx)
}

// FindAccountByProviderSubject returns the UserAccount matching (provider, subject) if present.
func (r *Repository) FindAccountByProviderSubject(ctx context.Context, provider, subject string) (*ent.UserAccount, error) {
	return r.client.UserAccount.Query().
		Where(useraccount.ProviderEQ(provider), useraccount.SubjectEQ(subject)).
		Only(ctx)
}

// FindUserAccountByUserAndProvider returns the UserAccount matching (userID, provider) if present.
func (r *Repository) FindUserAccountByUserAndProvider(ctx context.Context, userID uuid.UUID, provider string) (*ent.UserAccount, error) {
	return r.client.UserAccount.Query().
		Where(useraccount.UserIDEQ(userID), useraccount.ProviderEQ(provider)).
		Order(ent.Desc(useraccount.FieldCreatedAt)).
		First(ctx)
}

// UpsertAccount creates or updates a UserAccount keyed by (provider, subject).
func (r *Repository) UpsertAccount(
	ctx context.Context,
	userID uuid.UUID,
	provider, subject string,
	email, displayName, avatarURL *string,
	lastUsedAt time.Time,
) (*ent.UserAccount, error) {
	existing, err := r.FindAccountByProviderSubject(ctx, provider, subject)
	if err == nil {
		upd := existing.Update().
			SetUserID(userID).
			SetLastUsedAt(lastUsedAt)
		if email != nil {
			upd.SetEmail(*email)
		}
		if displayName != nil {
			upd.SetDisplayName(*displayName)
		}
		if avatarURL != nil {
			upd.SetAvatarURL(*avatarURL)
		}
		return upd.Save(ctx)
	}
	if !ent.IsNotFound(err) {
		return nil, err
	}

	cre := r.client.UserAccount.Create().
		SetUserID(userID).
		SetProvider(provider).
		SetSubject(subject).
		SetLastUsedAt(lastUsedAt)
	if email != nil {
		cre.SetEmail(*email)
	}
	if displayName != nil {
		cre.SetDisplayName(*displayName)
	}
	if avatarURL != nil {
		cre.SetAvatarURL(*avatarURL)
	}
	return cre.Save(ctx)
}

// CreateOTP inserts a new UserOTP row.
func (r *Repository) CreateOTP(ctx context.Context, channel, target, codeHash string, expiresAt time.Time) (*ent.UserOTP, error) {
	return r.client.UserOTP.Create().
		SetChannel(channel).
		SetTarget(target).
		SetCodeHash(codeHash).
		SetExpiresAt(expiresAt).
		Save(ctx)
}

// FindLatestOTP returns the most recently created UserOTP for (channel, target).
func (r *Repository) FindLatestOTP(ctx context.Context, channel, target string) (*ent.UserOTP, error) {
	return r.client.UserOTP.Query().
		Where(userotp.ChannelEQ(channel), userotp.TargetEQ(target)).
		Order(ent.Desc(userotp.FieldCreatedAt)).
		First(ctx)
}

// FindOTPByChannelAndHash returns the UserOTP matching (channel, codeHash).
func (r *Repository) FindOTPByChannelAndHash(ctx context.Context, channel, codeHash string) (*ent.UserOTP, error) {
	return r.client.UserOTP.Query().
		Where(userotp.ChannelEQ(channel), userotp.CodeHashEQ(codeHash)).
		Order(ent.Desc(userotp.FieldCreatedAt)).
		First(ctx)
}

// IncrementOTPAttempts increments the attempts counter on a UserOTP row.
func (r *Repository) IncrementOTPAttempts(ctx context.Context, id uuid.UUID) (*ent.UserOTP, error) {
	return r.client.UserOTP.UpdateOneID(id).
		AddAttempts(1).
		Save(ctx)
}

// DeleteOTP hard-deletes a UserOTP row by ID.
func (r *Repository) DeleteOTP(ctx context.Context, id uuid.UUID) error {
	return r.client.UserOTP.DeleteOneID(id).Exec(ctx)
}

// DeleteOTPsByTarget hard-deletes all UserOTP rows for (channel, target).
func (r *Repository) DeleteOTPsByTarget(ctx context.Context, channel, target string) error {
	_, err := r.client.UserOTP.Delete().
		Where(userotp.ChannelEQ(channel), userotp.TargetEQ(target)).
		Exec(ctx)
	return err
}

// CreateSession inserts a new UserSession row.
func (r *Repository) CreateSession(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash, userAgent, ipAddress string,
	activeKeuskupanID, activeParokiID *uuid.UUID,
	expiresAt time.Time,
) (*ent.UserSession, error) {
	cre := r.client.UserSession.Create().
		SetUserID(userID).
		SetTokenHash(tokenHash).
		SetUserAgent(userAgent).
		SetIPAddress(ipAddress).
		SetExpiresAt(expiresAt)
	if activeKeuskupanID != nil && *activeKeuskupanID != uuid.Nil {
		cre.SetActiveKeuskupanID(*activeKeuskupanID)
	}
	if activeParokiID != nil && *activeParokiID != uuid.Nil {
		cre.SetActiveParokiID(*activeParokiID)
	}
	return cre.Save(ctx)
}

// FindSessionByTokenHash returns the UserSession matching tokenHash.
func (r *Repository) FindSessionByTokenHash(ctx context.Context, tokenHash string) (*ent.UserSession, error) {
	return r.client.UserSession.Query().
		Where(usersession.TokenHashEQ(tokenHash)).
		Only(ctx)
}

// DeleteSessionByTokenHash hard-deletes any UserSession matching tokenHash and its push subscriptions.
func (r *Repository) DeleteSessionByTokenHash(ctx context.Context, tokenHash string) error {
	sessions, err := r.client.UserSession.Query().
		Where(usersession.TokenHashEQ(tokenHash)).
		All(ctx)
	if err != nil {
		return err
	}
	if len(sessions) > 0 {
		ids := make([]uuid.UUID, len(sessions))
		for i, s := range sessions {
			ids[i] = s.ID
		}
		if _, err := r.client.UserDeviceToken.Delete().
			Where(userdevicetoken.SessionIDIn(ids...)).
			Exec(ctx); err != nil {
			return err
		}
	}
	_, err = r.client.UserSession.Delete().
		Where(usersession.TokenHashEQ(tokenHash)).
		Exec(ctx)
	return err
}

// FindSessionWithUserByTokenHash returns the UserSession and its non-deleted User.
func (r *Repository) FindSessionWithUserByTokenHash(ctx context.Context, tokenHash string) (*ent.UserSession, *ent.User, error) {
	sess, err := r.client.UserSession.Query().
		Where(usersession.TokenHashEQ(tokenHash)).
		WithUser(func(q *ent.UserQuery) {
			q.Where(user.DeletedAtIsNil())
		}).
		Only(ctx)
	if err != nil {
		return nil, nil, err
	}
	if sess.Edges.User == nil {
		return nil, nil, &ent.NotFoundError{}
	}
	return sess, sess.Edges.User, nil
}

// RefreshSession updates last_active_at and sliding expires_at on a UserSession.
func (r *Repository) RefreshSession(ctx context.Context, id uuid.UUID, lastActiveAt, expiresAt time.Time) error {
	return r.client.UserSession.UpdateOneID(id).
		SetLastActiveAt(lastActiveAt).
		SetExpiresAt(expiresAt).
		Exec(ctx)
}

// DeleteSessionByID hard-deletes a UserSession by ID and its bound device tokens.
func (r *Repository) DeleteSessionByID(ctx context.Context, id uuid.UUID) error {
	if err := r.DeleteDeviceTokensBySessionID(ctx, id); err != nil {
		return err
	}
	return r.client.UserSession.DeleteOneID(id).Exec(ctx)
}

// DeleteSessionsByUserID hard-deletes all UserSession rows and device tokens for userID.
func (r *Repository) DeleteSessionsByUserID(ctx context.Context, userID uuid.UUID) error {
	if err := r.DeleteDeviceTokensByUserID(ctx, userID); err != nil {
		return err
	}
	_, err := r.client.UserSession.Delete().
		Where(usersession.UserIDEQ(userID)).
		Exec(ctx)
	return err
}

// UpdateAccountLastUsed updates last_used_at on a UserAccount.
func (r *Repository) UpdateAccountLastUsed(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.client.UserAccount.UpdateOneID(id).
		SetLastUsedAt(at).
		Exec(ctx)
}

// UpdateAccountActiveTenant sets active_keuskupan_id and active_paroki_id on a UserAccount.
func (r *Repository) UpdateAccountActiveTenant(ctx context.Context, id uuid.UUID, keuskupanID, parokiID *uuid.UUID) error {
	upd := r.client.UserAccount.UpdateOneID(id)
	if keuskupanID != nil && *keuskupanID != uuid.Nil {
		upd.SetActiveKeuskupanID(*keuskupanID)
	} else {
		upd.ClearActiveKeuskupanID()
	}
	if parokiID != nil && *parokiID != uuid.Nil {
		upd.SetActiveParokiID(*parokiID)
	} else {
		upd.ClearActiveParokiID()
	}
	return upd.Exec(ctx)
}

// SetUserDefaultTenantIfNil sets default_keuskupan_id and default_paroki_id on User only if both are currently nil.
func (r *Repository) SetUserDefaultTenantIfNil(ctx context.Context, userID uuid.UUID, keuskupanID, parokiID *uuid.UUID) error {
	upd := r.client.User.Update().
		Where(user.IDEQ(userID), user.DefaultKeuskupanIDIsNil(), user.DefaultParokiIDIsNil())
	if keuskupanID != nil && *keuskupanID != uuid.Nil {
		upd.SetDefaultKeuskupanID(*keuskupanID)
	}
	if parokiID != nil && *parokiID != uuid.Nil {
		upd.SetDefaultParokiID(*parokiID)
	}
	_, err := upd.Save(ctx)
	return err
}

// GetActiveParokiKeuskupanID returns the keuskupan_id and true if parokiID has an active non-deleted paroki Tenant
// linked to an active non-deleted Paroki row.
func (r *Repository) GetActiveParokiKeuskupanID(ctx context.Context, parokiID uuid.UUID) (uuid.UUID, bool, error) {
	t, err := r.client.Tenant.Query().
		Where(
			tenant.DeletedAtIsNil(),
			tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
			tenant.ParokiIDEQ(parokiID),
			tenant.StatusEQ(tenant.StatusActive),
		).
		First(ctx)
	if ent.IsNotFound(err) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	activeParoki, err := r.client.Paroki.Query().
		Where(paroki.IDEQ(parokiID), paroki.DeletedAtIsNil(), paroki.ActiveEQ(true)).
		Exist(ctx)
	if err != nil || !activeParoki {
		return uuid.Nil, false, err
	}
	return t.KeuskupanID, true, nil
}

// IsActiveParoki reports whether parokiID refers to an active, non-deleted paroki Tenant and Paroki.
func (r *Repository) IsActiveParoki(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	_, ok, err := r.GetActiveParokiKeuskupanID(ctx, parokiID)
	return ok, err
}

// IsParokiTenantSuspended reports whether parokiID has a non-deleted suspended paroki Tenant.
func (r *Repository) IsParokiTenantSuspended(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	return r.client.Tenant.Query().
		Where(
			tenant.DeletedAtIsNil(),
			tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
			tenant.ParokiIDEQ(parokiID),
			tenant.StatusEQ(tenant.StatusSuspended),
		).
		Exist(ctx)
}

// IsKeuskupanTenantSuspended reports whether keuskupanID has a non-deleted suspended keuskupan Tenant.
func (r *Repository) IsKeuskupanTenantSuspended(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return r.client.Tenant.Query().
		Where(
			tenant.DeletedAtIsNil(),
			tenant.ScopeTypeEQ(tenant.ScopeTypeKeuskupan),
			tenant.KeuskupanIDEQ(keuskupanID),
			tenant.StatusEQ(tenant.StatusSuspended),
		).
		Exist(ctx)
}

// IsActiveKeuskupan reports whether keuskupanID refers to an active, non-deleted keuskupan Tenant and Keuskupan.
func (r *Repository) IsActiveKeuskupan(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	ok, err := r.client.Tenant.Query().
		Where(
			tenant.DeletedAtIsNil(),
			tenant.ScopeTypeEQ(tenant.ScopeTypeKeuskupan),
			tenant.KeuskupanIDEQ(keuskupanID),
			tenant.StatusEQ(tenant.StatusActive),
		).
		Exist(ctx)
	if err != nil || !ok {
		return false, err
	}
	return r.client.Keuskupan.Query().
		Where(keuskupan.IDEQ(keuskupanID), keuskupan.DeletedAtIsNil(), keuskupan.ActiveEQ(true)).
		Exist(ctx)
}

// IsActiveParokiTenantMember reports whether userID is a TenantMember of an active, non-deleted paroki Tenant.
func (r *Repository) IsActiveParokiTenantMember(ctx context.Context, userID, parokiID uuid.UUID) (bool, error) {
	active, err := r.IsActiveParoki(ctx, parokiID)
	if err != nil || !active {
		return false, err
	}
	return r.client.TenantMember.Query().
		Where(
			tenantmember.UserIDEQ(userID),
			tenantmember.HasTenantWith(
				tenant.DeletedAtIsNil(),
				tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
				tenant.ParokiIDEQ(parokiID),
				tenant.StatusEQ(tenant.StatusActive),
			),
		).
		Exist(ctx)
}

// EnsureParokiTenantMember ensures userID is a member (role=member) of the active paroki Tenant
// for parokiID and returns the tenant's keuskupan_id. Returns *ent.NotFoundError if parokiID is not active.
func (r *Repository) EnsureParokiTenantMember(ctx context.Context, userID, parokiID uuid.UUID) (uuid.UUID, error) {
	t, err := r.client.Tenant.Query().
		Where(
			tenant.DeletedAtIsNil(),
			tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
			tenant.ParokiIDEQ(parokiID),
			tenant.StatusEQ(tenant.StatusActive),
		).
		First(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	activeParoki, err := r.client.Paroki.Query().
		Where(paroki.IDEQ(parokiID), paroki.DeletedAtIsNil(), paroki.ActiveEQ(true)).
		Exist(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	if !activeParoki {
		return uuid.Nil, &ent.NotFoundError{}
	}
	exists, err := r.client.TenantMember.Query().
		Where(tenantmember.TenantIDEQ(t.ID), tenantmember.UserIDEQ(userID)).
		Exist(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	if !exists {
		if _, err := r.client.TenantMember.Create().
			SetTenantID(t.ID).
			SetUserID(userID).
			SetRole(tenantmember.RoleMember).
			Save(ctx); err != nil {
			return uuid.Nil, err
		}
	}
	return t.KeuskupanID, nil
}

// IsActiveKeuskupanMember reports whether userID is a TenantMember of an active, non-deleted keuskupan Tenant.
func (r *Repository) IsActiveKeuskupanMember(ctx context.Context, userID, keuskupanID uuid.UUID) (bool, error) {
	active, err := r.IsActiveKeuskupan(ctx, keuskupanID)
	if err != nil || !active {
		return false, err
	}
	return r.client.TenantMember.Query().
		Where(
			tenantmember.UserIDEQ(userID),
			tenantmember.HasTenantWith(
				tenant.DeletedAtIsNil(),
				tenant.ScopeTypeEQ(tenant.ScopeTypeKeuskupan),
				tenant.KeuskupanIDEQ(keuskupanID),
				tenant.StatusEQ(tenant.StatusActive),
			),
		).
		Exist(ctx)
}

// ParokiExists reports whether a Paroki row with parokiID exists in the database.
func (r *Repository) ParokiExists(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	return r.client.Paroki.Query().
		Where(paroki.IDEQ(parokiID)).
		Exist(ctx)
}

// KeuskupanExists reports whether a Keuskupan row with keuskupanID exists in the database.
func (r *Repository) KeuskupanExists(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return r.client.Keuskupan.Query().
		Where(keuskupan.IDEQ(keuskupanID)).
		Exist(ctx)
}

// FindFirstActiveMemberParoki returns the first active, non-deleted paroki Tenant (keuskupanID, parokiID) where userID is a member.
func (r *Repository) FindFirstActiveMemberParoki(ctx context.Context, userID uuid.UUID) (*uuid.UUID, *uuid.UUID, error) {
	activeParokiIDs, err := r.client.Paroki.Query().
		Where(paroki.DeletedAtIsNil(), paroki.ActiveEQ(true)).
		IDs(ctx)
	if err != nil || len(activeParokiIDs) == 0 {
		return nil, nil, err
	}
	m, err := r.client.TenantMember.Query().
		Where(
			tenantmember.UserIDEQ(userID),
			tenantmember.HasTenantWith(
				tenant.DeletedAtIsNil(),
				tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
				tenant.StatusEQ(tenant.StatusActive),
				tenant.ParokiIDIn(activeParokiIDs...),
			),
		).
		WithTenant().
		Order(tenantmember.ByCreatedAt(sql.OrderAsc()), tenantmember.ByID(sql.OrderAsc())).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if m.Edges.Tenant == nil || m.Edges.Tenant.ParokiID == nil {
		return nil, nil, nil
	}
	kID := m.Edges.Tenant.KeuskupanID
	pID := *m.Edges.Tenant.ParokiID
	return &kID, &pID, nil
}

// FindFirstActiveMemberKeuskupanID returns the first active, non-deleted keuskupan Tenant keuskupan_id where userID is a member.
func (r *Repository) FindFirstActiveMemberKeuskupanID(ctx context.Context, userID uuid.UUID) (*uuid.UUID, error) {
	activeKeuskupanIDs, err := r.client.Keuskupan.Query().
		Where(keuskupan.DeletedAtIsNil(), keuskupan.ActiveEQ(true)).
		IDs(ctx)
	if err != nil || len(activeKeuskupanIDs) == 0 {
		return nil, err
	}
	m, err := r.client.TenantMember.Query().
		Where(
			tenantmember.UserIDEQ(userID),
			tenantmember.HasTenantWith(
				tenant.DeletedAtIsNil(),
				tenant.ScopeTypeEQ(tenant.ScopeTypeKeuskupan),
				tenant.StatusEQ(tenant.StatusActive),
				tenant.KeuskupanIDIn(activeKeuskupanIDs...),
			),
		).
		WithTenant().
		Order(tenantmember.ByCreatedAt(sql.OrderAsc()), tenantmember.ByID(sql.OrderAsc())).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if m.Edges.Tenant == nil {
		return nil, nil
	}
	kID := m.Edges.Tenant.KeuskupanID
	return &kID, nil
}

// FindFirstActiveParoki returns the first active, non-deleted paroki Tenant (keuskupanID, parokiID) in the system.
func (r *Repository) FindFirstActiveParoki(ctx context.Context) (*uuid.UUID, *uuid.UUID, error) {
	activeParokiIDs, err := r.client.Paroki.Query().
		Where(paroki.DeletedAtIsNil(), paroki.ActiveEQ(true)).
		IDs(ctx)
	if err != nil || len(activeParokiIDs) == 0 {
		return nil, nil, err
	}
	t, err := r.client.Tenant.Query().
		Where(
			tenant.DeletedAtIsNil(),
			tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
			tenant.StatusEQ(tenant.StatusActive),
			tenant.ParokiIDIn(activeParokiIDs...),
		).
		Order(tenant.ByCreatedAt(sql.OrderAsc()), tenant.ByID(sql.OrderAsc())).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if t.ParokiID == nil {
		return nil, nil, nil
	}
	kID := t.KeuskupanID
	pID := *t.ParokiID
	return &kID, &pID, nil
}

// FindFirstActiveKeuskupanID returns the first active, non-deleted keuskupan Tenant keuskupan_id in the system.
func (r *Repository) FindFirstActiveKeuskupanID(ctx context.Context) (*uuid.UUID, error) {
	activeKeuskupanIDs, err := r.client.Keuskupan.Query().
		Where(keuskupan.DeletedAtIsNil(), keuskupan.ActiveEQ(true)).
		IDs(ctx)
	if err != nil || len(activeKeuskupanIDs) == 0 {
		return nil, err
	}
	t, err := r.client.Tenant.Query().
		Where(
			tenant.DeletedAtIsNil(),
			tenant.ScopeTypeEQ(tenant.ScopeTypeKeuskupan),
			tenant.StatusEQ(tenant.StatusActive),
			tenant.KeuskupanIDIn(activeKeuskupanIDs...),
		).
		Order(tenant.ByCreatedAt(sql.OrderAsc()), tenant.ByID(sql.OrderAsc())).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	kID := t.KeuskupanID
	return &kID, nil
}

// SetUserDefaultTenant sets default_keuskupan_id and default_paroki_id on User unconditionally.
func (r *Repository) SetUserDefaultTenant(ctx context.Context, userID uuid.UUID, keuskupanID, parokiID *uuid.UUID) error {
	upd := r.client.User.UpdateOneID(userID)
	if keuskupanID != nil && *keuskupanID != uuid.Nil {
		upd.SetDefaultKeuskupanID(*keuskupanID)
	} else {
		upd.ClearDefaultKeuskupanID()
	}
	if parokiID != nil && *parokiID != uuid.Nil {
		upd.SetDefaultParokiID(*parokiID)
	} else {
		upd.ClearDefaultParokiID()
	}
	return upd.Exec(ctx)
}

// SetUserPhone updates phone on a User.
func (r *Repository) SetUserPhone(ctx context.Context, userID uuid.UUID, phone string) error {
	return r.client.User.UpdateOneID(userID).
		SetPhone(phone).
		Exec(ctx)
}

// ListAccountProvidersByUserID returns distinct sorted provider names linked to userID.
func (r *Repository) ListAccountProvidersByUserID(ctx context.Context, userID uuid.UUID) ([]string, error) {
	raw, err := r.client.UserAccount.Query().
		Where(useraccount.UserIDEQ(userID)).
		Select(useraccount.FieldProvider).
		Strings(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(raw))
	providers := make([]string, 0, len(raw))
	for _, p := range raw {
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			providers = append(providers, p)
		}
	}
	slices.Sort(providers)
	return providers, nil
}

// ReplaceChannelAccount deletes any existing accounts for (userID, provider) and creates a new UserAccount.
func (r *Repository) ReplaceChannelAccount(
	ctx context.Context,
	userID uuid.UUID,
	provider, subject string,
	displayName *string,
	lastUsedAt time.Time,
) (*ent.UserAccount, error) {
	if _, err := r.client.UserAccount.Delete().
		Where(useraccount.UserIDEQ(userID), useraccount.ProviderEQ(provider)).
		Exec(ctx); err != nil {
		return nil, err
	}
	cre := r.client.UserAccount.Create().
		SetUserID(userID).
		SetProvider(provider).
		SetSubject(subject).
		SetLastUsedAt(lastUsedAt)
	if displayName != nil && *displayName != "" {
		cre.SetDisplayName(*displayName)
	}
	return cre.Save(ctx)
}

// UpdateUser updates mutable fields on a non-deleted User.
func (r *Repository) UpdateUser(
	ctx context.Context,
	id uuid.UUID,
	email *string,
	name *string,
	phone *string,
	gender *user.Gender,
	birthDate *string,
	avatarURL *string,
	timezone *string,
	defaultKeuskupanID *uuid.UUID,
	defaultParokiID *uuid.UUID,
	status *user.Status,
	onboarded *bool,
	notifyPush *bool,
	notifyWhatsapp *bool,
	notifyTelegram *bool,
	roles *[]string,
) (*ent.User, error) {
	upd := r.client.User.UpdateOneID(id)
	if email != nil {
		upd.SetEmail(*email)
	}
	if name != nil {
		upd.SetName(*name)
	}
	if phone != nil {
		if *phone == "" {
			upd.ClearPhone()
		} else {
			upd.SetPhone(*phone)
		}
	}
	if gender != nil {
		if *gender == "" {
			upd.ClearGender()
		} else {
			upd.SetGender(*gender)
		}
	}
	if birthDate != nil {
		if *birthDate == "" {
			upd.ClearBirthDate()
		} else {
			upd.SetBirthDate(*birthDate)
		}
	}
	if avatarURL != nil {
		if *avatarURL == "" {
			upd.ClearAvatarURL()
		} else {
			upd.SetAvatarURL(*avatarURL)
		}
	}
	if timezone != nil {
		upd.SetTimezone(*timezone)
	}
	if defaultKeuskupanID != nil {
		if *defaultKeuskupanID == uuid.Nil {
			upd.ClearDefaultKeuskupanID()
		} else {
			upd.SetDefaultKeuskupanID(*defaultKeuskupanID)
		}
	}
	if defaultParokiID != nil {
		if *defaultParokiID == uuid.Nil {
			upd.ClearDefaultParokiID()
		} else {
			upd.SetDefaultParokiID(*defaultParokiID)
		}
	}
	if status != nil {
		upd.SetStatus(*status)
	}
	if onboarded != nil {
		upd.SetOnboarded(*onboarded)
	}
	if notifyPush != nil {
		upd.SetNotifyPush(*notifyPush)
	}
	if notifyWhatsapp != nil {
		upd.SetNotifyWhatsapp(*notifyWhatsapp)
	}
	if notifyTelegram != nil {
		upd.SetNotifyTelegram(*notifyTelegram)
	}
	if roles != nil {
		r := *roles
		if r == nil {
			r = []string{}
		}
		upd.SetRoles(r)
	}
	return upd.Save(ctx)
}

// SoftDeleteUser sets deleted_at on a User and removes its device tokens.
func (r *Repository) SoftDeleteUser(ctx context.Context, id uuid.UUID, deletedAt time.Time) error {
	if err := r.DeleteDeviceTokensByUserID(ctx, id); err != nil {
		return err
	}
	return r.client.User.UpdateOneID(id).
		SetDeletedAt(deletedAt).
		Exec(ctx)
}

// UpdateSessionActiveTenant updates active_keuskupan_id and active_paroki_id on a UserSession owned by userID.
func (r *Repository) UpdateSessionActiveTenant(ctx context.Context, sessionID, userID uuid.UUID, keuskupanID, parokiID *uuid.UUID) error {
	upd := r.client.UserSession.Update().
		Where(usersession.IDEQ(sessionID), usersession.UserIDEQ(userID))
	if keuskupanID != nil && *keuskupanID != uuid.Nil {
		upd.SetActiveKeuskupanID(*keuskupanID)
	} else {
		upd.ClearActiveKeuskupanID()
	}
	if parokiID != nil && *parokiID != uuid.Nil {
		upd.SetActiveParokiID(*parokiID)
	} else {
		upd.ClearActiveParokiID()
	}
	n, err := upd.Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return &ent.NotFoundError{}
	}
	return nil
}

// SearchUserSessions returns active non-expired sessions for userID ordered by (created_at DESC, id DESC).
func (r *Repository) SearchUserSessions(
	ctx context.Context,
	userID uuid.UUID,
	now time.Time,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.UserSession, error) {
	q := r.client.UserSession.Query().
		Where(usersession.UserIDEQ(userID), usersession.ExpiresAtGT(now))
	if cursorCreatedAt != nil && cursorID != nil {
		q = q.Where(usersession.Or(
			usersession.CreatedAtLT(*cursorCreatedAt),
			usersession.And(usersession.CreatedAtEQ(*cursorCreatedAt), usersession.IDLT(*cursorID)),
		))
	}
	return q.Order(ent.Desc(usersession.FieldCreatedAt), ent.Desc(usersession.FieldID)).
		Limit(limit).
		All(ctx)
}

// DeleteUserSessionByID deletes a UserSession scoped to userID, cleans up its device tokens, and returns the affected row count.
func (r *Repository) DeleteUserSessionByID(ctx context.Context, sessionID, userID uuid.UUID) (int, error) {
	if _, err := r.client.UserDeviceToken.Delete().
		Where(userdevicetoken.SessionIDEQ(sessionID), userdevicetoken.UserIDEQ(userID)).
		Exec(ctx); err != nil {
		return 0, err
	}
	return r.client.UserSession.Delete().
		Where(usersession.IDEQ(sessionID), usersession.UserIDEQ(userID)).
		Exec(ctx)
}

// CreateUserToken inserts a new UserToken row.
func (r *Repository) CreateUserToken(
	ctx context.Context,
	userID uuid.UUID,
	name, tokenPrefix, tokenHash string,
	expiresAt *time.Time,
) (*ent.UserToken, error) {
	cre := r.client.UserToken.Create().
		SetUserID(userID).
		SetName(name).
		SetTokenPrefix(tokenPrefix).
		SetTokenHash(tokenHash)
	if expiresAt != nil {
		cre.SetExpiresAt(*expiresAt)
	}
	return cre.Save(ctx)
}

// FindTokenWithUserByTokenHash returns the UserToken and its non-deleted User.
func (r *Repository) FindTokenWithUserByTokenHash(ctx context.Context, tokenHash string) (*ent.UserToken, *ent.User, error) {
	tok, err := r.client.UserToken.Query().
		Where(usertoken.TokenHashEQ(tokenHash)).
		WithUser(func(q *ent.UserQuery) {
			q.Where(user.DeletedAtIsNil())
		}).
		Only(ctx)
	if err != nil {
		return nil, nil, err
	}
	if tok.Edges.User == nil {
		return nil, nil, &ent.NotFoundError{}
	}
	return tok, tok.Edges.User, nil
}

// UpdateTokenLastUsed updates last_used_at on a UserToken.
func (r *Repository) UpdateTokenLastUsed(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.client.UserToken.UpdateOneID(id).
		SetLastUsedAt(at).
		Exec(ctx)
}

// SearchUserTokens returns active non-expired tokens for userID ordered by (created_at DESC, id DESC).
func (r *Repository) SearchUserTokens(
	ctx context.Context,
	userID uuid.UUID,
	now time.Time,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.UserToken, error) {
	q := r.client.UserToken.Query().
		Where(
			usertoken.UserIDEQ(userID),
			usertoken.Or(usertoken.ExpiresAtIsNil(), usertoken.ExpiresAtGT(now)),
		)
	if cursorCreatedAt != nil && cursorID != nil {
		q = q.Where(usertoken.Or(
			usertoken.CreatedAtLT(*cursorCreatedAt),
			usertoken.And(usertoken.CreatedAtEQ(*cursorCreatedAt), usertoken.IDLT(*cursorID)),
		))
	}
	return q.Order(ent.Desc(usertoken.FieldCreatedAt), ent.Desc(usertoken.FieldID)).
		Limit(limit).
		All(ctx)
}

// DeleteUserTokenByID deletes a UserToken scoped to userID and returns the affected row count.
func (r *Repository) DeleteUserTokenByID(ctx context.Context, tokenID, userID uuid.UUID) (int, error) {
	return r.client.UserToken.Delete().
		Where(usertoken.IDEQ(tokenID), usertoken.UserIDEQ(userID)).
		Exec(ctx)
}

// DeleteTokenByID hard-deletes a UserToken by ID.
func (r *Repository) DeleteTokenByID(ctx context.Context, id uuid.UUID) error {
	return r.client.UserToken.DeleteOneID(id).Exec(ctx)
}

// DeleteTokensByUserID hard-deletes all UserToken rows for userID.
func (r *Repository) DeleteTokensByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.client.UserToken.Delete().
		Where(usertoken.UserIDEQ(userID)).
		Exec(ctx)
	return err
}

// SearchUserAccounts returns linked accounts for userID ordered by (created_at DESC, id DESC).
func (r *Repository) SearchUserAccounts(
	ctx context.Context,
	userID uuid.UUID,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.UserAccount, error) {
	q := r.client.UserAccount.Query().
		Where(useraccount.UserIDEQ(userID))
	if cursorCreatedAt != nil && cursorID != nil {
		q = q.Where(useraccount.Or(
			useraccount.CreatedAtLT(*cursorCreatedAt),
			useraccount.And(useraccount.CreatedAtEQ(*cursorCreatedAt), useraccount.IDLT(*cursorID)),
		))
	}
	return q.Order(ent.Desc(useraccount.FieldCreatedAt), ent.Desc(useraccount.FieldID)).
		Limit(limit).
		All(ctx)
}

// CountUserAccounts returns the number of linked accounts for userID.
func (r *Repository) CountUserAccounts(ctx context.Context, userID uuid.UUID) (int, error) {
	return r.client.UserAccount.Query().
		Where(useraccount.UserIDEQ(userID)).
		Count(ctx)
}

// DeleteUserAccountByID deletes a UserAccount scoped to userID and returns the affected row count.
func (r *Repository) DeleteUserAccountByID(ctx context.Context, accountID, userID uuid.UUID) (int, error) {
	return r.client.UserAccount.Delete().
		Where(useraccount.IDEQ(accountID), useraccount.UserIDEQ(userID)).
		Exec(ctx)
}

// DeleteAccountsByUserID hard-deletes all UserAccount rows owned by userID.
func (r *Repository) DeleteAccountsByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.client.UserAccount.Delete().
		Where(useraccount.UserIDEQ(userID)).
		Exec(ctx)
	return err
}

// FindUserAccountByID returns the UserAccount matching accountID and userID.
func (r *Repository) FindUserAccountByID(ctx context.Context, accountID, userID uuid.UUID) (*ent.UserAccount, error) {
	return r.client.UserAccount.Query().
		Where(useraccount.IDEQ(accountID), useraccount.UserIDEQ(userID)).
		Only(ctx)
}

// SearchUsers returns non-deleted users matching optional search query, status, and cantusAdmin filters.
func (r *Repository) SearchUsers(
	ctx context.Context,
	q string,
	status string,
	role string,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.User, error) {
	query := r.client.User.Query().Where(user.DeletedAtIsNil())
	if q != "" {
		query = query.Where(user.Or(
			user.NameContainsFold(q),
			user.EmailContainsFold(q),
		))
	}
	if status != "" {
		query = query.Where(user.StatusEQ(user.Status(status)))
	}
	if role != "" {
		if raw, err := json.Marshal([]string{role}); err == nil {
			query = query.Where(func(s *sql.Selector) {
				s.Where(sql.P(func(b *sql.Builder) {
					b.Ident(s.C(user.FieldRoles)).WriteString(" @> ").Arg(string(raw)).WriteString("::jsonb")
				}))
			})
		}
	}
	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(user.Or(
			user.CreatedAtLT(*cursorCreatedAt),
			user.And(user.CreatedAtEQ(*cursorCreatedAt), user.IDLT(*cursorID)),
		))
	}
	return query.Order(ent.Desc(user.FieldCreatedAt), ent.Desc(user.FieldID)).
		Limit(limit).
		All(ctx)
}

// CountActiveUsersByIDs returns the count of non-deleted active users among ids.
func (r *Repository) CountActiveUsersByIDs(ctx context.Context, ids []uuid.UUID) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return r.client.User.Query().
		Where(user.IDIn(ids...), user.DeletedAtIsNil(), user.StatusEQ(user.StatusActive)).
		Count(ctx)
}

// IsActiveOrgAdminInParoki reports whether userID is an active org:admin in any active organization of parokiID.
func (r *Repository) IsActiveOrgAdminInParoki(ctx context.Context, userID, parokiID uuid.UUID) (bool, error) {
	if userID == uuid.Nil || parokiID == uuid.Nil {
		return false, nil
	}
	return r.client.OrgMember.Query().
		Where(
			orgmember.UserIDEQ(userID),
			orgmember.ParokiIDEQ(parokiID),
			orgmember.RoleEQ(orgmember.RoleAdmin),
			orgmember.StatusEQ(orgmember.StatusActive),
			orgmember.HasOrganizationWith(
				organization.ParokiIDEQ(parokiID),
				organization.ActiveEQ(true),
				organization.DeletedAtIsNil(),
			),
		).
		Exist(ctx)
}
