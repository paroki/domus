package repo

import (
	"context"
	"encoding/json"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/agentmemory"
	"github.com/paroki/domus/ent/agentsession"
	"github.com/paroki/domus/ent/cantussetlist"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/ent/keluarga"
	"github.com/paroki/domus/ent/keuskupan"
	"github.com/paroki/domus/ent/kleruspenugasan"
	"github.com/paroki/domus/ent/lingkungan"
	"github.com/paroki/domus/ent/liturgibidang"
	"github.com/paroki/domus/ent/liturgipetugas"
	"github.com/paroki/domus/ent/lookup"
	"github.com/paroki/domus/ent/organization"
	"github.com/paroki/domus/ent/paroki"
	"github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/ent/tenantmember"
	"github.com/paroki/domus/ent/umat"
	"github.com/paroki/domus/ent/umatsakramen"
	"github.com/paroki/domus/ent/user"
	"github.com/paroki/domus/ent/wilayah"
)

// TenantInput holds fields for creating or reactivating a Tenant.
type TenantInput struct {
	ScopeType   tenant.ScopeType
	KeuskupanID uuid.UUID
	ParokiID    *uuid.UUID
	Status      tenant.Status
	Timezone    string
	LogoURL     *string
	KopSurat    *string
	Settings    map[string]any
}

// SearchTenants returns paginated non-deleted tenants matching filters.
func (r *Repository) SearchTenants(
	ctx context.Context,
	q, scopeType string,
	keuskupanID, parokiID *uuid.UUID,
	status string,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.Tenant, error) {
	query := r.client.Tenant.Query().Where(tenant.DeletedAtIsNil())
	if q != "" {
		kIDs, err := r.client.Keuskupan.Query().
			Where(keuskupan.DeletedAtIsNil(), keuskupan.Or(
				keuskupan.SlugContainsFold(q),
				keuskupan.NamaContainsFold(q),
			)).
			IDs(ctx)
		if err != nil {
			return nil, err
		}
		pIDs, err := r.client.Paroki.Query().
			Where(paroki.DeletedAtIsNil(), paroki.Or(
				paroki.SlugContainsFold(q),
				paroki.NamaContainsFold(q),
			)).
			IDs(ctx)
		if err != nil {
			return nil, err
		}
		if len(kIDs) == 0 && len(pIDs) == 0 {
			return []*ent.Tenant{}, nil
		}
		switch {
		case len(kIDs) > 0 && len(pIDs) > 0:
			query = query.Where(tenant.Or(
				tenant.And(tenant.ScopeTypeEQ(tenant.ScopeTypeKeuskupan), tenant.KeuskupanIDIn(kIDs...)),
				tenant.And(tenant.ScopeTypeEQ(tenant.ScopeTypeParoki), tenant.ParokiIDIn(pIDs...)),
			))
		case len(kIDs) > 0:
			query = query.Where(tenant.ScopeTypeEQ(tenant.ScopeTypeKeuskupan), tenant.KeuskupanIDIn(kIDs...))
		default:
			query = query.Where(tenant.ScopeTypeEQ(tenant.ScopeTypeParoki), tenant.ParokiIDIn(pIDs...))
		}
	}
	if scopeType != "" {
		query = query.Where(tenant.ScopeTypeEQ(tenant.ScopeType(scopeType)))
	}
	if keuskupanID != nil && *keuskupanID != uuid.Nil {
		query = query.Where(tenant.KeuskupanIDEQ(*keuskupanID))
	}
	if parokiID != nil && *parokiID != uuid.Nil {
		query = query.Where(tenant.ParokiIDEQ(*parokiID))
	}
	if status != "" {
		query = query.Where(tenant.StatusEQ(tenant.Status(status)))
	}
	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(tenant.Or(
			tenant.CreatedAtLT(*cursorCreatedAt),
			tenant.And(
				tenant.CreatedAtEQ(*cursorCreatedAt),
				tenant.IDLT(*cursorID),
			),
		))
	}
	return query.
		Order(ent.Desc(tenant.FieldCreatedAt), ent.Desc(tenant.FieldID)).
		Limit(limit).
		All(ctx)
}

// FindTenantByID returns a non-deleted Tenant by ID.
func (r *Repository) FindTenantByID(ctx context.Context, id uuid.UUID) (*ent.Tenant, error) {
	return r.client.Tenant.Query().
		Where(tenant.IDEQ(id), tenant.DeletedAtIsNil()).
		Only(ctx)
}

// FindTenantByKeuskupanID returns a non-deleted keuskupan-scoped Tenant for keuskupanID.
func (r *Repository) FindTenantByKeuskupanID(ctx context.Context, keuskupanID uuid.UUID) (*ent.Tenant, error) {
	return r.client.Tenant.Query().
		Where(
			tenant.ScopeTypeEQ(tenant.ScopeTypeKeuskupan),
			tenant.KeuskupanIDEQ(keuskupanID),
			tenant.DeletedAtIsNil(),
		).
		Only(ctx)
}

// FindTenantByKeuskupanIDIncludeDeleted returns the most recent keuskupan-scoped Tenant for keuskupanID, including soft-deleted rows.
func (r *Repository) FindTenantByKeuskupanIDIncludeDeleted(ctx context.Context, keuskupanID uuid.UUID) (*ent.Tenant, error) {
	return r.client.Tenant.Query().
		Where(
			tenant.ScopeTypeEQ(tenant.ScopeTypeKeuskupan),
			tenant.KeuskupanIDEQ(keuskupanID),
		).
		Order(ent.Desc(tenant.FieldCreatedAt)).
		First(ctx)
}

// FindTenantByParokiID returns a non-deleted paroki-scoped Tenant for parokiID.
func (r *Repository) FindTenantByParokiID(ctx context.Context, parokiID uuid.UUID) (*ent.Tenant, error) {
	return r.client.Tenant.Query().
		Where(
			tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
			tenant.ParokiIDEQ(parokiID),
			tenant.DeletedAtIsNil(),
		).
		Only(ctx)
}

// FindTenantByParokiIDIncludeDeleted returns the most recent paroki-scoped Tenant for parokiID, including soft-deleted rows.
func (r *Repository) FindTenantByParokiIDIncludeDeleted(ctx context.Context, parokiID uuid.UUID) (*ent.Tenant, error) {
	return r.client.Tenant.Query().
		Where(
			tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
			tenant.ParokiIDEQ(parokiID),
		).
		Order(ent.Desc(tenant.FieldCreatedAt)).
		First(ctx)
}

// CreateTenant inserts a new Tenant.
func (r *Repository) CreateTenant(ctx context.Context, in TenantInput) (*ent.Tenant, error) {
	cre := r.client.Tenant.Create().
		SetScopeType(in.ScopeType).
		SetKeuskupanID(in.KeuskupanID).
		SetNillableParokiID(in.ParokiID).
		SetStatus(in.Status).
		SetTimezone(in.Timezone).
		SetNillableLogoURL(in.LogoURL).
		SetNillableKopSurat(in.KopSurat)
	if in.Settings != nil {
		cre.SetSettings(in.Settings)
	}
	return cre.Save(ctx)
}

// ReactivateTenant restores a soft-deleted Tenant with fresh fields.
func (r *Repository) ReactivateTenant(ctx context.Context, id uuid.UUID, in TenantInput) (*ent.Tenant, error) {
	upd := r.client.Tenant.UpdateOneID(id).
		ClearDeletedAt().
		SetScopeType(in.ScopeType).
		SetKeuskupanID(in.KeuskupanID).
		SetStatus(in.Status).
		SetTimezone(in.Timezone)
	if in.ParokiID != nil && *in.ParokiID != uuid.Nil {
		upd.SetParokiID(*in.ParokiID)
	} else {
		upd.ClearParokiID()
	}
	setOrClearTenantString(in.LogoURL, upd.SetLogoURL, upd.ClearLogoURL)
	setOrClearTenantString(in.KopSurat, upd.SetKopSurat, upd.ClearKopSurat)
	if in.Settings != nil {
		upd.SetSettings(in.Settings)
	} else {
		upd.ClearSettings()
	}
	return upd.Save(ctx)
}

// UpdateTenant updates mutable fields of a Tenant.
func (r *Repository) UpdateTenant(
	ctx context.Context,
	id uuid.UUID,
	status *tenant.Status,
	timezone, logoURL, kopSurat *string,
	settings map[string]any,
) (*ent.Tenant, error) {
	upd := r.client.Tenant.UpdateOneID(id)
	if status != nil {
		upd.SetStatus(*status)
	}
	if timezone != nil {
		upd.SetTimezone(*timezone)
	}
	if logoURL != nil {
		setOrClearTenantString(logoURL, upd.SetLogoURL, upd.ClearLogoURL)
	}
	if kopSurat != nil {
		setOrClearTenantString(kopSurat, upd.SetKopSurat, upd.ClearKopSurat)
	}
	if settings != nil {
		upd.SetSettings(settings)
	}
	return upd.Save(ctx)
}

// SoftDeleteTenant sets deleted_at and marks the Tenant suspended.
func (r *Repository) SoftDeleteTenant(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.client.Tenant.UpdateOneID(id).
		SetDeletedAt(at).
		SetStatus(tenant.StatusSuspended).
		Exec(ctx)
}

// HasParokiTenantsByKeuskupan reports whether any non-deleted paroki-scoped Tenant exists under keuskupanID.
func (r *Repository) HasParokiTenantsByKeuskupan(ctx context.Context, keuskupanID uuid.UUID) (bool, error) {
	return r.client.Tenant.Query().
		Where(
			tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
			tenant.KeuskupanIDEQ(keuskupanID),
			tenant.DeletedAtIsNil(),
		).
		Exist(ctx)
}

// HasParokiDependencies reports whether any non-deleted domain record references parokiID.
func (r *Repository) HasParokiDependencies(ctx context.Context, parokiID uuid.UUID) (bool, error) {
	if has, err := r.client.Wilayah.Query().Where(wilayah.ParokiIDEQ(parokiID), wilayah.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Lingkungan.Query().Where(lingkungan.ParokiIDEQ(parokiID), lingkungan.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Lookup.Query().Where(lookup.ParokiIDEQ(parokiID), lookup.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Organization.Query().Where(organization.ParokiIDEQ(parokiID), organization.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Event.Query().Where(event.ParokiIDEQ(parokiID), event.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.AgentSession.Query().Where(agentsession.ParokiIDEQ(parokiID), agentsession.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.AgentMemory.Query().Where(agentmemory.ParokiIDEQ(parokiID)).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Keluarga.Query().Where(keluarga.ParokiIDEQ(parokiID), keluarga.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.Umat.Query().Where(umat.ParokiIDEQ(parokiID), umat.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.LiturgiBidang.Query().Where(liturgibidang.ParokiIDEQ(parokiID)).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.LiturgiPetugas.Query().Where(liturgipetugas.ParokiIDEQ(parokiID)).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.CantusSetlist.Query().Where(cantussetlist.ParokiIDEQ(parokiID), cantussetlist.DeletedAtIsNil()).Exist(ctx); err != nil || has {
		return has, err
	}
	if has, err := r.client.KlerusPenugasan.Query().Where(kleruspenugasan.ParokiIDEQ(parokiID)).Exist(ctx); err != nil || has {
		return has, err
	}
	return r.client.UmatSakramen.Query().Where(umatsakramen.Or(
		umatsakramen.ParokiIDEQ(parokiID),
		umatsakramen.ParokiSakramenIDEQ(parokiID),
	)).Exist(ctx)
}

// SearchTenantMembers returns paginated TenantMember rows along with a User lookup map.
func (r *Repository) SearchTenantMembers(
	ctx context.Context,
	tenantID uuid.UUID,
	q, role, specialistRole string,
	cursorCreatedAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]*ent.TenantMember, map[uuid.UUID]*ent.User, error) {
	query := r.client.TenantMember.Query().Where(tenantmember.TenantIDEQ(tenantID))
	if q != "" {
		userIDs, err := r.client.User.Query().
			Where(user.DeletedAtIsNil(), user.Or(
				user.NameContainsFold(q),
				user.EmailContainsFold(q),
			)).
			IDs(ctx)
		if err != nil {
			return nil, nil, err
		}
		if len(userIDs) == 0 {
			return []*ent.TenantMember{}, map[uuid.UUID]*ent.User{}, nil
		}
		query = query.Where(tenantmember.UserIDIn(userIDs...))
	}
	if role != "" {
		query = query.Where(tenantmember.RoleEQ(tenantmember.Role(role)))
	}
	if specialistRole != "" {
		if raw, err := json.Marshal([]string{specialistRole}); err == nil {
			query = query.Where(func(s *sql.Selector) {
				s.Where(sql.P(func(b *sql.Builder) {
					b.Ident(s.C(tenantmember.FieldRoles)).WriteString(" @> ").Arg(string(raw)).WriteString("::jsonb")
				}))
			})
		}
	}
	if cursorCreatedAt != nil && cursorID != nil {
		query = query.Where(tenantmember.Or(
			tenantmember.CreatedAtLT(*cursorCreatedAt),
			tenantmember.And(
				tenantmember.CreatedAtEQ(*cursorCreatedAt),
				tenantmember.IDLT(*cursorID),
			),
		))
	}
	rows, err := query.
		Order(ent.Desc(tenantmember.FieldCreatedAt), ent.Desc(tenantmember.FieldID)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, nil, err
	}

	usersMap := make(map[uuid.UUID]*ent.User, len(rows))
	if len(rows) > 0 {
		ids := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.UserID)
		}
		users, err := r.client.User.Query().Where(user.IDIn(ids...)).All(ctx)
		if err != nil {
			return nil, nil, err
		}
		for _, u := range users {
			usersMap[u.ID] = u
		}
	}
	return rows, usersMap, nil
}

// FindTenantMember returns the TenantMember record for (tenantID, userID).
func (r *Repository) FindTenantMember(ctx context.Context, tenantID, userID uuid.UUID) (*ent.TenantMember, error) {
	return r.client.TenantMember.Query().
		Where(tenantmember.TenantIDEQ(tenantID), tenantmember.UserIDEQ(userID)).
		Only(ctx)
}

// CreateTenantMember inserts a new TenantMember record.
func (r *Repository) CreateTenantMember(
	ctx context.Context,
	tenantID, userID uuid.UUID,
	role tenantmember.Role,
	roles []string,
) (*ent.TenantMember, error) {
	if roles == nil {
		roles = []string{}
	}
	return r.client.TenantMember.Create().
		SetTenantID(tenantID).
		SetUserID(userID).
		SetRole(role).
		SetRoles(roles).
		Save(ctx)
}

// UpdateTenantMember updates a TenantMember's workspace role and/or specialist roles.
func (r *Repository) UpdateTenantMember(
	ctx context.Context,
	id uuid.UUID,
	role *tenantmember.Role,
	roles *[]string,
) (*ent.TenantMember, error) {
	upd := r.client.TenantMember.UpdateOneID(id)
	if role != nil {
		upd.SetRole(*role)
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

// DeleteTenantMember hard-deletes a TenantMember record.
func (r *Repository) DeleteTenantMember(ctx context.Context, id uuid.UUID) error {
	return r.client.TenantMember.DeleteOneID(id).Exec(ctx)
}

// ListAllTenantMembers returns all TenantMember rows for tenantID.
func (r *Repository) ListAllTenantMembers(ctx context.Context, tenantID uuid.UUID) ([]*ent.TenantMember, error) {
	return r.client.TenantMember.Query().
		Where(tenantmember.TenantIDEQ(tenantID)).
		All(ctx)
}

// DeleteTenantMembersByTenant hard-deletes all TenantMember rows for tenantID.
func (r *Repository) DeleteTenantMembersByTenant(ctx context.Context, tenantID uuid.UUID) error {
	_, err := r.client.TenantMember.Delete().
		Where(tenantmember.TenantIDEQ(tenantID)).
		Exec(ctx)
	return err
}

// CountTenantAdmins returns the number of admins in tenantID.
func (r *Repository) CountTenantAdmins(ctx context.Context, tenantID uuid.UUID) (int, error) {
	return r.client.TenantMember.Query().
		Where(tenantmember.TenantIDEQ(tenantID), tenantmember.RoleEQ(tenantmember.RoleAdmin)).
		Count(ctx)
}

func setOrClearTenantString(val *string, setFn func(string) *ent.TenantUpdateOne, clearFn func() *ent.TenantUpdateOne) {
	if val == nil || *val == "" {
		clearFn()
		return
	}
	setFn(*val)
}
