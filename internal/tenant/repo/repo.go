package repo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/lingkungan"
	"github.com/paroki/domus/ent/paroki"
	"github.com/paroki/domus/ent/parokimember"
	"github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/ent/user"
	"github.com/paroki/domus/ent/wilayah"
)

// Repository provides Ent-backed persistence for tenant and territory entities.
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

// FindUserByID returns a non-deleted user by ID.
func (r *Repository) FindUserByID(ctx context.Context, id uuid.UUID) (*ent.User, error) {
	return r.client.User.Query().
		Where(user.IDEQ(id), user.DeletedAtIsNil()).
		Only(ctx)
}

// FindUserByEmail returns a non-deleted user by email.
func (r *Repository) FindUserByEmail(ctx context.Context, email string) (*ent.User, error) {
	return r.client.User.Query().
		Where(user.EmailEQ(email), user.DeletedAtIsNil()).
		Only(ctx)
}

// SetUserDefaultParokiIfNil sets User.default_paroki_id only when currently unset.
func (r *Repository) SetUserDefaultParokiIfNil(ctx context.Context, userID, parokiID uuid.UUID) error {
	_, err := r.client.User.Update().
		Where(user.IDEQ(userID), user.DefaultParokiIDIsNil()).
		SetDefaultParokiID(parokiID).
		Save(ctx)
	return err
}

// SetUserDefaultKeuskupanIfNil sets User.default_keuskupan_id only when currently unset.
func (r *Repository) SetUserDefaultKeuskupanIfNil(ctx context.Context, userID, keuskupanID uuid.UUID) error {
	_, err := r.client.User.Update().
		Where(user.IDEQ(userID), user.DefaultKeuskupanIDIsNil()).
		SetDefaultKeuskupanID(keuskupanID).
		Save(ctx)
	return err
}

// FindWilayahInParoki returns a non-deleted Wilayah belonging to parokiID.
func (r *Repository) FindWilayahInParoki(ctx context.Context, parokiID, wilayahID uuid.UUID) (*ent.Wilayah, error) {
	return r.client.Wilayah.Query().
		Where(wilayah.IDEQ(wilayahID), wilayah.ParokiIDEQ(parokiID), wilayah.DeletedAtIsNil()).
		Only(ctx)
}

// FindLingkunganInParoki returns a non-deleted Lingkungan belonging to parokiID.
func (r *Repository) FindLingkunganInParoki(ctx context.Context, parokiID, lingkunganID uuid.UUID) (*ent.Lingkungan, error) {
	return r.client.Lingkungan.Query().
		Where(lingkungan.IDEQ(lingkunganID), lingkungan.ParokiIDEQ(parokiID), lingkungan.DeletedAtIsNil()).
		Only(ctx)
}

// FindParokiByID returns a non-deleted Paroki by ID.
func (r *Repository) FindParokiByID(ctx context.Context, parokiID uuid.UUID) (*ent.Paroki, error) {
	return r.client.Paroki.Query().
		Where(paroki.IDEQ(parokiID), paroki.DeletedAtIsNil()).
		Only(ctx)
}

// EnsureActiveParokiTenant finds or creates an active paroki-scoped Tenant for parokiID.
func (r *Repository) EnsureActiveParokiTenant(ctx context.Context, parokiID uuid.UUID) (*ent.Tenant, error) {
	t, err := r.client.Tenant.Query().
		Where(
			tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
			tenant.ParokiIDEQ(parokiID),
			tenant.DeletedAtIsNil(),
		).
		First(ctx)
	if err == nil {
		return t, nil
	}
	if !ent.IsNotFound(err) {
		return nil, err
	}
	p, err := r.FindParokiByID(ctx, parokiID)
	if err != nil {
		return nil, err
	}
	tz := p.Timezone
	if tz == "" {
		tz = "Asia/Makassar"
	}
	cre := r.client.Tenant.Create().
		SetScopeType(tenant.ScopeTypeParoki).
		SetKeuskupanID(p.KeuskupanID).
		SetParokiID(p.ID).
		SetStatus(tenant.StatusActive).
		SetTimezone(tz)
	if p.LogoURL != nil && *p.LogoURL != "" {
		cre.SetLogoURL(*p.LogoURL)
	}
	if p.KopSurat != nil && *p.KopSurat != "" {
		cre.SetKopSurat(*p.KopSurat)
	}
	return cre.Save(ctx)
}

// EnsureLegacyParokiMember idempotently creates a ParokiMember row for compatibility with legacy queries.
func (r *Repository) EnsureLegacyParokiMember(ctx context.Context, parokiID, userID uuid.UUID, role string, umatAdmin, liturgiAdmin bool) error {
	exists, err := r.client.ParokiMember.Query().
		Where(parokimember.ParokiIDEQ(parokiID), parokimember.UserIDEQ(userID)).
		Exist(ctx)
	if err != nil || exists {
		return err
	}
	return r.client.ParokiMember.Create().
		SetParokiID(parokiID).
		SetUserID(userID).
		SetRole(parokimember.Role(role)).
		SetUmatAdmin(umatAdmin).
		SetLiturgiAdmin(liturgiAdmin).
		Exec(ctx)
}
