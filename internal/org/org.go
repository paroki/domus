package org

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/org/handler"
	"github.com/paroki/domus/internal/org/repo"
	"github.com/paroki/domus/internal/org/service"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/umat"
	"github.com/paroki/domus/internal/user"
)

// Re-export read-only DTO types for downstream features.
type (
	Organization  = domain.OrganizationResponse
	Member        = domain.OrgMemberResponse
	Invite        = domain.OrgInviteResponse
	InvitePreview = domain.OrgInvitePreviewResponse
	OrgPeriode    = domain.OrgPeriodeResponse
	OrgJabatan    = domain.OrgJabatanResponse
)

// Feature-owned Casbin roles and resource permissions.
var (
	RoleAdmin   = authz.Role("org", "admin")
	RoleMember  = authz.Role("org", "member")
	PermOrgs    = authz.Permission("org", "orgs")
	PermMembers = authz.Permission("org", "members")
	PermInvites = authz.Permission("org", "invites")
)

type userEnsurerAdapter struct {
	users *user.Feature
}

func (a userEnsurerAdapter) EnsureUser(ctx context.Context, email, name, phone, provider, subject string) (uuid.UUID, error) {
	u, err := a.users.EnsureUser(ctx, email, name, phone, provider, subject)
	if err != nil {
		return uuid.Nil, err
	}
	return u.ID, nil
}

func (a userEnsurerAdapter) GetUserName(ctx context.Context, userID uuid.UUID) (string, error) {
	u, err := a.users.GetUser(ctx, userID)
	if err != nil {
		return "", err
	}
	return u.Name, nil
}

type sessionSwitcherAdapter struct {
	users *user.Feature
}

func (a sessionSwitcherAdapter) SwitchSessionParoki(ctx context.Context, userID, sessionID, parokiID uuid.UUID) error {
	return a.users.SwitchSessionParoki(ctx, userID, sessionID, parokiID)
}

type tenantValidatorAdapter struct {
	tenants *tenant.Feature
}

func (a tenantValidatorAdapter) ValidateWilayahInParoki(ctx context.Context, parokiID, wilayahID uuid.UUID) error {
	_, err := a.tenants.ValidateWilayahInParoki(ctx, parokiID, wilayahID)
	return err
}

func (a tenantValidatorAdapter) ValidateLingkunganInParoki(ctx context.Context, parokiID, lingkunganID uuid.UUID) error {
	_, err := a.tenants.ValidateLingkunganInParoki(ctx, parokiID, lingkunganID)
	return err
}

func (a tenantValidatorAdapter) EnsureParokiTenantMember(ctx context.Context, parokiID, userID uuid.UUID) error {
	_, err := a.tenants.EnsureParokiTenantMember(ctx, parokiID, userID)
	return err
}

// Feature wires organization management and cross-feature helpers.
type Feature struct {
	service *service.Service
	handler *handler.Handler
	users   *user.Feature
	cfg     Config
}

// Option configures optional dependencies on the org Feature.
type Option func(*Feature)

// WithUmat attaches the umat Feature for user_id <-> umat_id <-> nama resolution.
func WithUmat(u *umat.Feature) Option {
	return func(f *Feature) {
		if u != nil {
			f.service.SetUmatReader(u)
		}
	}
}

// WithTenant wires the tenant Feature for territory validation and member sync.
func WithTenant(t *tenant.Feature) Option {
	return func(f *Feature) {
		if t != nil {
			f.service.SetRefValidator(tenantValidatorAdapter{tenants: t})
		}
	}
}

// WithGowaClient attaches the GOWA WhatsApp client for outbound group notifications.
func WithGowaClient(client *gowa.Client) Option {
	return func(f *Feature) {
		if client != nil {
			f.service.SetWhatsAppSender(client)
		}
	}
}

// New constructs the org Feature.
func New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature, _ any, cfg Config, opts ...Option) *Feature {
	r := repo.New(db)
	var ensurer service.UserEnsurer
	var sessions service.SessionSwitcher
	if users != nil {
		ensurer = userEnsurerAdapter{users: users}
		sessions = sessionSwitcherAdapter{users: users}
	}
	svc := service.New(r, enforcer, ensurer, nil, sessions, service.InviteConfig{
		DefaultTTL: cfg.InviteDefaultTTL,
		MaxTTL:     cfg.InviteMaxTTL,
	})
	h := handler.New(svc)
	f := &Feature{
		service: svc,
		handler: h,
		users:   users,
		cfg:     cfg,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(f)
		}
	}
	return f
}

// RegisterInUseChecker registers a cross-feature callback checked before soft-deleting an organization.
func (f *Feature) RegisterInUseChecker(fn func(ctx context.Context, orgID uuid.UUID) (bool, error)) {
	f.service.RegisterInUseChecker(fn)
}

// SetS3Client wires or hot-reloads the S3 client used for organization logo/cover uploads and URL resolution.
func (f *Feature) SetS3Client(c *s3x.Client) {
	f.service.SetS3Client(c)
}

// Register mounts /orgs routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.users.AuthenticateMiddleware(),
		f.users.RequireAuth(),
		requireTenantMiddleware(),
		f.users.Require(PermOrgs, authz.ActionRead),
	)
}

// RegisterPermissions registers org feature policies with the Casbin enforcer.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	e.RegisterRole(authz.RoleDescriptor{
		Code:        RoleAdmin,
		Name:        "Admin Organisasi",
		Scope:       authz.RoleScopeOrg,
		Description: "Mengelola profil organisasi, pengurus & anggota, tautan undangan, dan kegiatan organisasi.",
	})
	e.RegisterRole(authz.RoleDescriptor{
		Code:        RoleMember,
		Name:        "Anggota Organisasi",
		Scope:       authz.RoleScopeOrg,
		Description: "Melihat direktori internal organisasi, kegiatan internal, dan konfirmasi kehadiran (RSVP).",
	})
	policies := []struct {
		role string
		perm string
		act  authz.Action
	}{
		{user.RoleUser, PermOrgs, authz.ActionRead},
		{tenant.RoleParokiAdmin, PermOrgs, authz.ActionRead},
		{tenant.RoleParokiAdmin, PermOrgs, authz.ActionWrite},
		{RoleAdmin, PermOrgs, authz.ActionRead},
		{RoleAdmin, PermOrgs, authz.ActionWrite},
		{RoleAdmin, PermMembers, authz.ActionRead},
		{RoleAdmin, PermMembers, authz.ActionWrite},
		{RoleAdmin, PermInvites, authz.ActionRead},
		{RoleAdmin, PermInvites, authz.ActionWrite},
		{RoleMember, PermOrgs, authz.ActionRead},
		{RoleMember, PermMembers, authz.ActionRead},
	}
	for _, p := range policies {
		if err := e.AddPermissionForRole(ctx, p.role, authz.DomainGlobal, p.perm, p.act); err != nil {
			return err
		}
	}
	return nil
}

// GetOrganization returns a non-deleted Organization in parokiID.
func (f *Feature) GetOrganization(ctx context.Context, parokiID, orgID uuid.UUID) (*Organization, error) {
	return f.service.GetOrganization(ctx, parokiID, orgID)
}

// IsMember reports whether userID is an active member of orgID.
func (f *Feature) IsMember(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	return f.service.IsMember(ctx, orgID, userID)
}

// IsAdmin reports whether userID is an active admin of orgID.
func (f *Feature) IsAdmin(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	return f.service.IsAdmin(ctx, orgID, userID)
}

// ListUserOrgs returns active, non-deleted Organizations in parokiID where userID is an active member.
func (f *Feature) ListUserOrgs(ctx context.Context, parokiID, userID uuid.UUID) ([]Organization, error) {
	return f.service.ListUserOrgs(ctx, parokiID, userID)
}

// ValidateInviteCode verifies that code refers to an active, usable organization invite.
func (f *Feature) ValidateInviteCode(ctx context.Context, code string) error {
	return f.service.ValidateInviteCode(ctx, code)
}

// RedeemInviteForUser redeems an organization invite code for userID and updates sessionID's active paroki.
func (f *Feature) RedeemInviteForUser(ctx context.Context, code string, userID, sessionID uuid.UUID) (uuid.UUID, error) {
	return f.service.RedeemInviteForUser(ctx, code, userID, sessionID)
}

// HasActiveJabatanByUmat reports whether any non-deleted OrgJabatan in parokiID references umatID.
func (f *Feature) HasActiveJabatanByUmat(ctx context.Context, parokiID, umatID uuid.UUID) (bool, error) {
	return f.service.HasActiveJabatanByUmat(ctx, parokiID, umatID)
}

// SetWhatsAppUnlinkHook registers a callback invoked when an org unlinks WhatsApp or is soft-deleted.
func (f *Feature) SetWhatsAppUnlinkHook(fn func(ctx context.Context, parokiID, orgID uuid.UUID) error) {
	f.service.SetWhatsAppUnlinkHook(fn)
}

// LookupActiveBindCode resolves an active, unlinked WhatsApp bind code to (orgID, parokiID).
func (f *Feature) LookupActiveBindCode(ctx context.Context, code string) (uuid.UUID, uuid.UUID, error) {
	return f.service.LookupActiveBindCode(ctx, code)
}

// RedeemWhatsAppBindCode validates actor admin status and atomically links groupJID to the organization.
func (f *Feature) RedeemWhatsAppBindCode(ctx context.Context, code, groupJID string, actorUserID uuid.UUID) (uuid.UUID, uuid.UUID, string, error) {
	return f.service.RedeemWhatsAppBindCode(ctx, code, groupJID, actorUserID)
}

// GetByWhatsAppGroupJID returns the non-deleted Organization linked to groupJID.
func (f *Feature) GetByWhatsAppGroupJID(ctx context.Context, groupJID string) (*Organization, error) {
	return f.service.GetByWhatsAppGroupJID(ctx, groupJID)
}

// NotifyWhatsAppGroup sends a deduplicated reminder message to an organization's linked WhatsApp group.
func (f *Feature) NotifyWhatsAppGroup(ctx context.Context, orgID uuid.UUID, kind string, refID uuid.UUID, eventStartAt time.Time, window, message string) (bool, error) {
	return f.service.NotifyWhatsAppGroup(ctx, orgID, kind, refID, eventStartAt, window, message)
}

// CleanupExpiredOrgNotificationLogs deletes org_notification_logs rows older than before.
func (f *Feature) CleanupExpiredOrgNotificationLogs(ctx context.Context, before time.Time) (int, error) {
	return f.service.CleanupExpiredOrgNotificationLogs(ctx, before)
}

// EvalWhatsAppReminderWindows returns the eligible reminder windows (subset of ["advance", "h-1h"])
// for an event starting at startAt evaluated at now in loc.
func EvalWhatsAppReminderWindows(startAt, now time.Time, loc *time.Location) []string {
	return service.EvalWhatsAppReminderWindows(startAt, now, loc)
}

func requireTenantMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if _, err := user.RequireTenant(c.Context()); err != nil {
			return err
		}
		return c.Next()
	}
}
