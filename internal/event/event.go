package event

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/event/handler"
	"github.com/paroki/domus/internal/event/repo"
	"github.com/paroki/domus/internal/event/service"
	"github.com/paroki/domus/internal/org"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/user"
)

// MaxRecurrenceOccurrences caps the maximum number of occurrences in a recurring event series.
const MaxRecurrenceOccurrences = domain.MaxRecurrenceOccurrences

// MaxEventAttachments caps the maximum number of attachments on an event.
const MaxEventAttachments = domain.MaxEventAttachments

// MaxEventMediaBytes caps uploaded event media/attachment size (20 MiB).
const MaxEventMediaBytes = domain.MaxEventMediaBytes

// Setting keys for event S3 object storage configuration.
const (
	SettingS3Endpoint        = "storage.s3.endpoint"
	SettingS3Region          = "storage.s3.region"
	SettingS3Bucket          = "storage.s3.bucket"
	SettingS3AccessKeyID     = "storage.s3.access_key_id"
	SettingS3SecretAccessKey = "storage.s3.secret_access_key"
	SettingS3PublicBaseURL   = "storage.s3.public_base_url"
)

// Re-export read-only DTO types and errors for downstream features.
type (
	PlaceInfo   = service.PlaceInfo
	PlaceReader = service.PlaceReader
)
type (
	Event                    = domain.EventResponse
	EventAttachment          = domain.EventAttachment
	UploadEventMediaResponse = domain.UploadEventMediaResponse
	RSVP                     = domain.EventRSVPResponse
	RSVPSummary              = domain.EventRSVPSummaryResponse
	SearchEventsRequest      = domain.SearchEventsRequest
	EventSearchFilter        = domain.EventSearchFilter
	EventRecurrenceInput     = domain.EventRecurrenceInput
	CreateEventRequest       = domain.CreateEventRequest
	UpdateEventRequest       = domain.UpdateEventRequest
)

var (
	ErrEventNotFound    = domain.ErrEventNotFound
	ErrForbidden        = domain.ErrForbidden
	ErrInvalidTimeRange = domain.ErrInvalidTimeRange
)

// Feature-owned Casbin resource permissions.
var (
	PermEvents = authz.Permission("event", "events")
	PermRSVPs  = authz.Permission("event", "rsvps")
)

type orgReaderAdapter struct {
	orgs *org.Feature
}

func (a orgReaderAdapter) GetOrganization(ctx context.Context, parokiID, orgID uuid.UUID) (*service.OrgInfo, error) {
	o, err := a.orgs.GetOrganization(ctx, parokiID, orgID)
	if err != nil {
		return nil, err
	}
	return &service.OrgInfo{
		ID:    o.ID,
		Code:  o.Slug,
		Name:  o.Name,
		Jenis: o.Jenis,
	}, nil
}

func (a orgReaderAdapter) IsMember(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	return a.orgs.IsMember(ctx, orgID, userID)
}

func (a orgReaderAdapter) IsAdmin(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	return a.orgs.IsAdmin(ctx, orgID, userID)
}

func (a orgReaderAdapter) ListUserOrgs(ctx context.Context, parokiID, userID uuid.UUID) ([]service.OrgInfo, error) {
	rows, err := a.orgs.ListUserOrgs(ctx, parokiID, userID)
	if err != nil {
		return nil, err
	}
	out := make([]service.OrgInfo, 0, len(rows))
	for _, o := range rows {
		out = append(out, service.OrgInfo{
			ID:    o.ID,
			Code:  o.Slug,
			Name:  o.Name,
			Jenis: o.Jenis,
		})
	}
	return out, nil
}

func (a orgReaderAdapter) NotifyWhatsAppGroup(ctx context.Context, orgID uuid.UUID, kind string, refID uuid.UUID, eventStartAt time.Time, window, message string) (bool, error) {
	return a.orgs.NotifyWhatsAppGroup(ctx, orgID, kind, refID, eventStartAt, window, message)
}

func (a orgReaderAdapter) CleanupExpiredOrgNotificationLogs(ctx context.Context, before time.Time) (int, error) {
	return a.orgs.CleanupExpiredOrgNotificationLogs(ctx, before)
}

type parokiReaderAdapter struct {
	refs    *ref.Feature
	tenants *tenant.Feature
}

func (a parokiReaderAdapter) GetParoki(ctx context.Context, parokiID uuid.UUID) (*service.ParokiInfo, error) {
	info := &service.ParokiInfo{
		ID:       parokiID,
		Timezone: service.DefaultParokiTimezone,
	}
	if a.refs != nil {
		p, err := a.refs.GetParoki(ctx, parokiID)
		if err != nil {
			return nil, err
		}
		info.ID = p.ID
		info.Kode = p.Slug
		info.Nama = p.Nama
	}
	if a.tenants != nil {
		if tz, err := a.tenants.GetParokiTimezone(ctx, parokiID); err == nil && tz != "" {
			info.Timezone = tz
		}
	}
	return info, nil
}

func (a parokiReaderAdapter) HasActiveLookup(ctx context.Context, parokiID uuid.UUID, category, code string) (bool, error) {
	if a.refs == nil {
		return false, nil
	}
	return a.refs.HasActiveLookup(ctx, parokiID, category, code)
}

type userNotifierAdapter struct {
	users *user.Feature
}

func (a userNotifierAdapter) NotifyUser(ctx context.Context, userID uuid.UUID, parokiID *uuid.UUID, kind string, refID uuid.UUID, window string, payload service.NotificationPayload) (bool, error) {
	return a.users.NotifyUser(ctx, userID, parokiID, kind, refID, window, user.NotificationPayload{
		Title: payload.Title,
		Body:  payload.Body,
		Icon:  payload.Icon,
		Badge: payload.Badge,
		Tag:   payload.Tag,
		URL:   payload.URL,
	})
}

func (a userNotifierAdapter) NotifyUsers(ctx context.Context, userIDs []uuid.UUID, parokiID *uuid.UUID, kind string, refID uuid.UUID, window string, payload service.NotificationPayload) (int, error) {
	return a.users.NotifyUsers(ctx, userIDs, parokiID, kind, refID, window, user.NotificationPayload{
		Title: payload.Title,
		Body:  payload.Body,
		Icon:  payload.Icon,
		Badge: payload.Badge,
		Tag:   payload.Tag,
		URL:   payload.URL,
	})
}

func (a userNotifierAdapter) ResolveUserTimezones(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	return a.users.ResolveUserTimezones(ctx, userIDs)
}

func (a userNotifierAdapter) CleanupExpiredNotificationLogs(ctx context.Context, before time.Time) (int, error) {
	return a.users.CleanupExpiredNotificationLogs(ctx, before)
}

// Option configures optional dependencies on the event Feature.
type Option func(*options)

type options struct {
	refs      *ref.Feature
	tenants   *tenant.Feature
	publicURL string
}

// WithRef wires the ref.Feature for reading parish metadata and lookups.
func WithRef(refs *ref.Feature) Option {
	return func(o *options) {
		o.refs = refs
	}
}

// WithTenant wires the tenant.Feature for reading parish timezone.
func WithTenant(tenants *tenant.Feature) Option {
	return func(o *options) {
		o.tenants = tenants
	}
}

// WithPublicURL configures the public base URL used for event RSVP links in reminders.
func WithPublicURL(url string) Option {
	return func(o *options) {
		o.publicURL = strings.TrimRight(strings.TrimSpace(url), "/")
	}
}

// Feature wires event management and visibility/RBAC enforcement.
type Feature struct {
	service *service.Service
	handler *handler.Handler
	users   *user.Feature
	cfg     Config
}

// New constructs the event Feature.
func New(db *ent.Client, enforcer *authz.Enforcer, users *user.Feature, orgs *org.Feature, cfg Config, opts ...Option) *Feature {
	var o options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	r := repo.New(db)
	var orgReader service.OrgReader
	if orgs != nil {
		orgReader = orgReaderAdapter{orgs: orgs}
	}
	var parokiReader service.ParokiReader
	if o.refs != nil || o.tenants != nil {
		parokiReader = parokiReaderAdapter{refs: o.refs, tenants: o.tenants}
	}
	svc := service.New(r, enforcer, orgReader, parokiReader, service.Config{
		DefaultVisibility: cfg.DefaultVisibility,
		RSVPGracePeriod:   cfg.RSVPGracePeriod,
	})
	if o.publicURL != "" {
		svc.SetPublicURL(o.publicURL)
	}
	if users != nil {
		svc.SetNotifier(userNotifierAdapter{users: users})
	}
	h := handler.New(svc)
	return &Feature{
		service: svc,
		handler: h,
		users:   users,
		cfg:     cfg,
	}
}

// SetOrgSendDelay overrides the spacing delay between outbound org WhatsApp group sends.
func (f *Feature) SetOrgSendDelay(d time.Duration) {
	f.service.SetOrgSendDelay(d)
}

// RunReminderTick dispatches due event reminders for the given reference time.
func (f *Feature) RunReminderTick(ctx context.Context, now time.Time) error {
	return f.service.RunReminderTick(ctx, now)
}

// StartReminderScheduler starts the background event reminder scheduler until ctx is cancelled.
func (f *Feature) StartReminderScheduler(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	f.service.StartReminderScheduler(ctx, interval, logger)
}

// SearchEvents returns paginated visible events in the caller's active paroki.
func (f *Feature) SearchEvents(
	ctx context.Context,
	p authx.Principal,
	req SearchEventsRequest,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]Event, bool, error) {
	return f.service.SearchEvents(ctx, p, req, cursorAt, cursorID, limit)
}

// GetEvent returns a single non-deleted Event in the caller's active paroki.
func (f *Feature) GetEvent(ctx context.Context, p authx.Principal, eventID uuid.UUID) (Event, error) {
	return f.service.GetEvent(ctx, p, eventID)
}

// CreateEvent creates a new Event owned by an organization or the active paroki.
func (f *Feature) CreateEvent(ctx context.Context, p authx.Principal, req CreateEventRequest) (Event, error) {
	return f.service.CreateEvent(ctx, p, req)
}

// UpdateEvent updates an existing Event in the active paroki.
func (f *Feature) UpdateEvent(ctx context.Context, p authx.Principal, eventID uuid.UUID, req UpdateEventRequest) (Event, error) {
	return f.service.UpdateEvent(ctx, p, eventID, req)
}

// DeleteEvent soft-deletes an Event (or future series occurrences when scope == "future") in the active paroki.
func (f *Feature) DeleteEvent(ctx context.Context, p authx.Principal, eventID uuid.UUID, scope ...string) error {
	sc := ""
	if len(scope) > 0 {
		sc = scope[0]
	}
	return f.service.DeleteEvent(ctx, p, eventID, sc)
}

// Register mounts /events routes under /api.
func (f *Feature) Register(api fiber.Router) {
	f.handler.Register(
		api,
		f.users.AuthenticateMiddleware(),
		f.users.RequireAuth(),
		requireTenantMiddleware(),
		f.users.Require(PermEvents, authz.ActionRead),
	)
}

// RegisterPermissions registers event feature policies with the Casbin enforcer.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	policies := []struct {
		role string
		perm string
		act  authz.Action
	}{
		{user.RoleUser, PermEvents, authz.ActionRead},
		{user.RoleUser, PermRSVPs, authz.ActionRead},
		{user.RoleUser, PermRSVPs, authz.ActionWrite},
		{tenant.RoleParokiAdmin, PermEvents, authz.ActionRead},
		{tenant.RoleParokiAdmin, PermEvents, authz.ActionWrite},
		{tenant.RoleParokiAdmin, PermRSVPs, authz.ActionRead},
		{tenant.RoleParokiAdmin, PermRSVPs, authz.ActionWrite},
		{org.RoleAdmin, PermEvents, authz.ActionRead},
		{org.RoleAdmin, PermEvents, authz.ActionWrite},
		{org.RoleAdmin, PermRSVPs, authz.ActionRead},
		{org.RoleAdmin, PermRSVPs, authz.ActionWrite},
		{org.RoleMember, PermEvents, authz.ActionRead},
		{org.RoleMember, PermRSVPs, authz.ActionRead},
		{org.RoleMember, PermRSVPs, authz.ActionWrite},
	}
	for _, p := range policies {
		if err := e.AddPermissionForRole(ctx, p.role, authz.DomainGlobal, p.perm, p.act); err != nil {
			return err
		}
	}
	return nil
}

// SetS3Client injects an S3 client into the event feature (used in tests or custom wiring).
func (f *Feature) SetS3Client(client *s3x.Client) {
	f.service.SetS3Client(client)
}

// SetLiturgiRecipientReader wires a callback returning liturgi_petugas recipient user IDs for Mass events.
func (f *Feature) SetLiturgiRecipientReader(fn func(ctx context.Context, eventID uuid.UUID) ([]uuid.UUID, error)) {
	f.service.SetLiturgiRecipientReader(fn)
}

// SetSetlistReader wires a callback validating a setlistId in parokiID and returning its title.
func (f *Feature) SetSetlistReader(fn func(ctx context.Context, parokiID, setlistID uuid.UUID) (string, error)) {
	f.service.SetSetlistReader(fn)
}

// SetMusicLeaderChecker wires a callback reporting whether a user can manage music/setlists for parish Masses.
func (f *Feature) SetMusicLeaderChecker(fn func(ctx context.Context, p authx.Principal) (bool, error)) {
	f.service.SetMusicLeaderChecker(fn)
}

// IsSetlistInUse reports whether setlistID is referenced by any non-deleted upcoming/ongoing scheduled Event.
func (f *Feature) IsSetlistInUse(ctx context.Context, parokiID, setlistID uuid.UUID) (bool, error) {
	return f.service.IsSetlistInUse(ctx, parokiID, setlistID)
}

// SetPlaceReader wires the PlaceReader used to validate and resolve linked places.
func (f *Feature) SetPlaceReader(r PlaceReader) {
	f.service.SetPlaceReader(r)
}

// HasPublicEventUsingPlace reports whether any non-deleted public Event in parokiID references placeID.
func (f *Feature) HasPublicEventUsingPlace(ctx context.Context, parokiID, placeID uuid.UUID) (bool, error) {
	return f.service.HasPublicEventUsingPlace(ctx, parokiID, placeID)
}

// IsOrgInUse reports whether any non-deleted Event references orgID.
func (f *Feature) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return f.service.IsOrgInUse(ctx, orgID)
}

// RegisterSettings registers S3 Storage descriptors and a hot-reload listener on s.
func (f *Feature) RegisterSettings(s *setting.Store) {
	s.Register(setting.Descriptor{
		Key:         SettingS3Endpoint,
		Group:       "S3 Storage",
		Label:       "Endpoint URL",
		Description: "URL dasar endpoint S3 (MinIO, Cloudflare R2, AWS S3, Garage, atau SeaweedFS).",
		Secret:      false,
		Placeholder: "https://s3.example.com",
	})
	s.Register(setting.Descriptor{
		Key:          SettingS3Region,
		Group:        "S3 Storage",
		Label:        "Region",
		Description:  "Region S3 untuk penandatanganan SigV4.",
		Secret:       false,
		DefaultValue: "us-east-1",
		Placeholder:  "us-east-1",
	})
	s.Register(setting.Descriptor{
		Key:         SettingS3Bucket,
		Group:       "S3 Storage",
		Label:       "Bucket Name",
		Description: "Nama bucket S3 tempat berkas media disimpan.",
		Secret:      false,
		Placeholder: "domus-media",
	})
	s.Register(setting.Descriptor{
		Key:         SettingS3AccessKeyID,
		Group:       "S3 Storage",
		Label:       "Access Key ID",
		Description: "Access Key ID untuk autentikasi S3.",
		Secret:      false,
		Placeholder: "AKIA...",
	})
	s.Register(setting.Descriptor{
		Key:         SettingS3SecretAccessKey,
		Group:       "S3 Storage",
		Label:       "Secret Access Key",
		Description: "Secret Access Key untuk autentikasi S3 (disimpan terenkripsi).",
		Secret:      true,
		Placeholder: "••••••••",
	})
	s.Register(setting.Descriptor{
		Key:         SettingS3PublicBaseURL,
		Group:       "S3 Storage",
		Label:       "Public Base URL (Opsional)",
		Description: "URL publik CDN atau bucket jika media dapat diakses langsung tanpa presigned URL.",
		Secret:      false,
		Placeholder: "https://cdn.example.com",
	})

	s.OnChange(func(_ context.Context, values map[string]string) error {
		endpoint := strings.TrimSpace(values[SettingS3Endpoint])
		region := strings.TrimSpace(values[SettingS3Region])
		bucket := strings.TrimSpace(values[SettingS3Bucket])
		accessKeyID := strings.TrimSpace(values[SettingS3AccessKeyID])
		secretAccessKey := strings.TrimSpace(values[SettingS3SecretAccessKey])
		publicBaseURL := strings.TrimSpace(values[SettingS3PublicBaseURL])

		if endpoint == "" && bucket == "" && accessKeyID == "" && secretAccessKey == "" && publicBaseURL == "" {
			f.service.SetS3Client(nil)
			return nil
		}

		client, err := s3x.New(s3x.Config{
			Endpoint:        endpoint,
			Region:          region,
			Bucket:          bucket,
			AccessKeyID:     accessKeyID,
			SecretAccessKey: secretAccessKey,
			PublicBaseURL:   publicBaseURL,
			ForcePathStyle:  true,
		})
		if err != nil {
			return err
		}
		f.service.SetS3Client(client)
		return nil
	})
}

func requireTenantMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if _, err := user.RequireTenant(c.Context()); err != nil {
			return err
		}
		return c.Next()
	}
}
