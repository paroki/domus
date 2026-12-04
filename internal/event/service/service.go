package service

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/event/repo"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/s3x"
)

const (
	roleOrgAdmin     = "org:admin"
	roleParokiAdmin  = "tenant:paroki-admin"
	roleLiturgiAdmin = "liturgi:admin"
)

// DefaultParokiTimezone is the fallback IANA timezone when a paroki has none configured.
const DefaultParokiTimezone = "Asia/Makassar"

// OrgInfo holds read-only organization metadata needed by the event service.
type OrgInfo struct {
	ID    uuid.UUID
	Code  string
	Name  string
	Jenis string
}

// ParokiInfo holds read-only parish metadata needed by the event service.
type ParokiInfo struct {
	ID       uuid.UUID
	Kode     string
	Nama     string
	Timezone string
}

// OrgReader reads organization metadata and membership roles from the org feature.
type OrgReader interface {
	GetOrganization(ctx context.Context, parokiID, orgID uuid.UUID) (*OrgInfo, error)
	IsMember(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
	IsAdmin(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
	ListUserOrgs(ctx context.Context, parokiID, userID uuid.UUID) ([]OrgInfo, error)
	NotifyWhatsAppGroup(ctx context.Context, orgID uuid.UUID, kind string, refID uuid.UUID, eventStartAt time.Time, window, message string) (bool, error)
	CleanupExpiredOrgNotificationLogs(ctx context.Context, before time.Time) (int, error)
}

// ParokiReader reads active parish metadata (including timezone) and lookups from the ref feature.
type ParokiReader interface {
	GetParoki(ctx context.Context, parokiID uuid.UUID) (*ParokiInfo, error)
	HasActiveLookup(ctx context.Context, parokiID uuid.UUID, category, code string) (bool, error)
}

// PlaceInfo holds read-only place metadata needed by the event service.
type PlaceInfo struct {
	ID           uuid.UUID
	OrgID        *uuid.UUID
	Visibility   string
	Name         string
	Address      *string
	Latitude     *float64
	Longitude    *float64
	RadiusMeters int
	MapURL       *string
	Deleted      bool
}

// PlaceReader reads place metadata for event attachment, snapshot, and display.
type PlaceReader interface {
	GetPlaceForEvent(ctx context.Context, p authx.Principal, placeID uuid.UUID, includeDeleted bool) (*PlaceInfo, error)
}

// NotificationPayload describes a notification dispatched by event triggers and reminders.
type NotificationPayload struct {
	Title string
	Body  string
	Icon  string
	Badge string
	Tag   string
	URL   string
}

// Notifier dispatches deduplicated user notifications and resolves user timezones.
type Notifier interface {
	NotifyUser(ctx context.Context, userID uuid.UUID, parokiID *uuid.UUID, kind string, refID uuid.UUID, window string, payload NotificationPayload) (bool, error)
	NotifyUsers(ctx context.Context, userIDs []uuid.UUID, parokiID *uuid.UUID, kind string, refID uuid.UUID, window string, payload NotificationPayload) (int, error)
	ResolveUserTimezones(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error)
	CleanupExpiredNotificationLogs(ctx context.Context, before time.Time) (int, error)
}

// Config holds runtime configuration for the event service.
type Config struct {
	DefaultVisibility string
	RSVPGracePeriod   time.Duration
}

// Service implements business logic for parish and organizational events.
type Service struct {
	repo               *repo.Repository
	enforcer           *authz.Enforcer
	orgs               OrgReader
	parokis            ParokiReader
	places             PlaceReader
	notifier           Notifier
	liturgiRecipients  func(ctx context.Context, eventID uuid.UUID) ([]uuid.UUID, error)
	setlistReader      func(ctx context.Context, parokiID, setlistID uuid.UUID) (string, error)
	musicLeaderChecker func(ctx context.Context, p authx.Principal) (bool, error)
	s3Mu               sync.RWMutex
	s3Client           *s3x.Client
	cfg                Config
	publicURL          string
	orgSendDelay       time.Duration
	lastOrgCleanupMu   sync.Mutex
	lastOrgCleanup     time.Time
}

// SetPublicURL sets the public base URL used in event reminder RSVP links.
func (s *Service) SetPublicURL(url string) {
	s.publicURL = url
}

// SetOrgSendDelay overrides the spacing delay between outbound org WhatsApp group sends.
func (s *Service) SetOrgSendDelay(d time.Duration) {
	s.orgSendDelay = d
}

// SetNotifier wires the multi-channel Notifier into the event Service.
func (s *Service) SetNotifier(n Notifier) {
	s.notifier = n
}

// SetLiturgiRecipientReader wires a callback returning liturgi_petugas recipient user IDs for Mass events.
func (s *Service) SetLiturgiRecipientReader(fn func(ctx context.Context, eventID uuid.UUID) ([]uuid.UUID, error)) {
	s.liturgiRecipients = fn
}

// SetSetlistReader wires a callback validating a setlistId in parokiID and returning its title.
func (s *Service) SetSetlistReader(fn func(ctx context.Context, parokiID, setlistID uuid.UUID) (string, error)) {
	s.setlistReader = fn
}

// SetMusicLeaderChecker wires a callback reporting whether a user can manage music/setlists for parish Masses.
func (s *Service) SetMusicLeaderChecker(fn func(ctx context.Context, p authx.Principal) (bool, error)) {
	s.musicLeaderChecker = fn
}

// SetPlaceReader wires the PlaceReader used to validate and resolve linked places.
func (s *Service) SetPlaceReader(r PlaceReader) {
	s.places = r
}

// SetS3Client wires or hot-reloads the S3 object storage client.
func (s *Service) SetS3Client(c *s3x.Client) {
	s.s3Mu.Lock()
	defer s.s3Mu.Unlock()
	s.s3Client = c
}

func (s *Service) getS3Client() *s3x.Client {
	s.s3Mu.RLock()
	defer s.s3Mu.RUnlock()
	return s.s3Client
}

// New constructs an event Service.
func New(r *repo.Repository, enforcer *authz.Enforcer, orgs OrgReader, parokis ParokiReader, cfg Config) *Service {
	if cfg.DefaultVisibility == "" {
		cfg.DefaultVisibility = "public"
	}
	if cfg.RSVPGracePeriod <= 0 {
		cfg.RSVPGracePeriod = 30 * time.Minute
	}
	return &Service{
		repo:         r,
		enforcer:     enforcer,
		orgs:         orgs,
		parokis:      parokis,
		cfg:          cfg,
		orgSendDelay: 1500 * time.Millisecond,
	}
}

// ResolveParokiLocation resolves the IANA time.Location for parokiID, falling back to Asia/Makassar.
func (s *Service) ResolveParokiLocation(ctx context.Context, parokiID uuid.UUID) *time.Location {
	tz := DefaultParokiTimezone
	if s.parokis != nil {
		if info, err := s.parokis.GetParoki(ctx, parokiID); err == nil && info != nil && info.Timezone != "" {
			tz = info.Timezone
		}
	}
	if loc, err := time.LoadLocation(tz); err == nil {
		return loc
	}
	loc, _ := time.LoadLocation(DefaultParokiTimezone)
	if loc != nil {
		return loc
	}
	return time.UTC
}

func (s *Service) isOrgAdmin(ctx context.Context, p authx.Principal, orgID uuid.UUID) (bool, error) {
	if s.enforcer != nil {
		hasRole, err := s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleOrgAdmin, authz.OrgDomain(orgID))
		if err != nil {
			return false, err
		}
		if !hasRole {
			return false, nil
		}
	}
	return s.orgs.IsAdmin(ctx, orgID, p.UserID)
}

func (s *Service) isParokiAdmin(ctx context.Context, p authx.Principal) (bool, error) {
	if s.enforcer != nil {
		hasRole, err := s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleParokiAdmin, authz.ParokiDomain(p.ParokiID))
		if err != nil {
			return false, err
		}
		if hasRole {
			return true, nil
		}
	}
	return s.repo.IsParokiAdmin(ctx, p.ParokiID, p.UserID)
}

func (s *Service) isLiturgiAdmin(ctx context.Context, p authx.Principal) (bool, error) {
	if s.enforcer == nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(authz.UserSubject(p.UserID), roleLiturgiAdmin, authz.ParokiDomain(p.ParokiID))
}

// IsOrgInUse reports whether any non-deleted Event references orgID.
func (s *Service) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return s.repo.IsOrgInUse(ctx, orgID)
}

// HasPublicEventUsingPlace reports whether any non-deleted public Event in parokiID references placeID.
func (s *Service) HasPublicEventUsingPlace(ctx context.Context, parokiID, placeID uuid.UUID) (bool, error) {
	return s.repo.HasPublicEventUsingPlace(ctx, parokiID, placeID)
}
