package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/liturgi/domain"
	"github.com/paroki/domus/internal/liturgi/repo"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
)

const roleParokiAdmin = "tenant:paroki-admin"

// OrgInfo holds minimal organization metadata needed by the liturgi service.
type OrgInfo struct {
	ID   uuid.UUID
	Name string
}

// OrgReader reads organization metadata and membership roles from the org feature.
type OrgReader interface {
	GetOrganization(ctx context.Context, parokiID, orgID uuid.UUID) (*OrgInfo, error)
	IsAdmin(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
	ListUserOrgs(ctx context.Context, parokiID, userID uuid.UUID) ([]OrgInfo, error)
	NotifyWhatsAppGroup(ctx context.Context, orgID uuid.UUID, kind string, refID uuid.UUID, eventStartAt time.Time, window, message string) (bool, error)
}

// CantusInfo holds minimal song catalog metadata needed by the liturgi service.
type CantusInfo struct {
	ID        uuid.UUID
	Sumber    *string
	Nomor     *string
	Judul     string
	NadaDasar *string
}

// CantusReader reads global cantus entries.
type CantusReader interface {
	GetCantus(ctx context.Context, id uuid.UUID) (*CantusInfo, error)
}

// RefReader reads parish metadata and lookups from the ref feature.
type RefReader interface {
	GetParokiTimezone(ctx context.Context, parokiID uuid.UUID) (string, error)
	HasActiveLookup(ctx context.Context, parokiID uuid.UUID, category, code string) (bool, error)
}

// NotificationPayload describes a multi-channel notification message.
type NotificationPayload struct {
	Title string
	Body  string
	Icon  string
	Badge string
	Tag   string
	URL   string
}

// UserNotifier dispatches multi-channel notifications and resolves user timezones.
type UserNotifier interface {
	NotifyUser(ctx context.Context, userID uuid.UUID, parokiID *uuid.UUID, kind string, refID uuid.UUID, window string, payload NotificationPayload) (bool, error)
	NotifyUsers(ctx context.Context, userIDs []uuid.UUID, parokiID *uuid.UUID, kind string, refID uuid.UUID, window string, payload NotificationPayload) (int, error)
	ResolveUserTimezones(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error)
	CleanupExpiredNotificationLogs(ctx context.Context, before time.Time) (int, error)
}

// Service implements business logic for liturgical ministries and parish Mass schedule management.
type Service struct {
	repo         *repo.Repository
	enforcer     *authz.Enforcer
	orgs         OrgReader
	events       *event.Feature
	cantus       CantusReader
	refs         RefReader
	notifier     UserNotifier
	publicURL    string
	orgSendDelay time.Duration
}

// New constructs a liturgi Service.
func New(r *repo.Repository, enforcer *authz.Enforcer, orgs OrgReader, events *event.Feature) *Service {
	return &Service{
		repo:         r,
		enforcer:     enforcer,
		orgs:         orgs,
		events:       events,
		orgSendDelay: 1500 * time.Millisecond,
	}
}

// SetPublicURL sets the public base URL used in liturgy reminder confirmation links.
func (s *Service) SetPublicURL(url string) {
	s.publicURL = url
}

// SetOrgSendDelay overrides the spacing delay between outbound org WhatsApp group sends.
func (s *Service) SetOrgSendDelay(d time.Duration) {
	s.orgSendDelay = d
}

// SetCantus wires the CantusReader dependency.
func (s *Service) SetCantus(c CantusReader) {
	s.cantus = c
}

// SetRef wires the RefReader dependency.
func (s *Service) SetRef(r RefReader) {
	s.refs = r
}

// SetNotifier wires the UserNotifier dependency.
func (s *Service) SetNotifier(n UserNotifier) {
	s.notifier = n
}

func (s *Service) isLiturgiOrParokiAdmin(p authx.Principal) (bool, error) {
	if s.enforcer == nil {
		return false, nil
	}
	sub := authz.UserSubject(p.UserID)
	dom := authz.ParokiDomain(p.ParokiID)
	ok, err := s.enforcer.HasRoleInDomain(sub, domain.RoleAdmin, dom)
	if err != nil || ok {
		return ok, err
	}
	return s.enforcer.HasRoleInDomain(sub, roleParokiAdmin, dom)
}

func (s *Service) isOrgAdminCached(ctx context.Context, userID, orgID uuid.UUID, cache map[uuid.UUID]bool) (bool, error) {
	if s.orgs == nil {
		return false, nil
	}
	if v, ok := cache[orgID]; ok {
		return v, nil
	}
	v, err := s.orgs.IsAdmin(ctx, orgID, userID)
	if err != nil {
		return false, err
	}
	cache[orgID] = v
	return v, nil
}

// ListBidang returns all 6 liturgical bidang in canonical order for the active paroki.
func (s *Service) ListBidang(ctx context.Context, p authx.Principal) ([]domain.LiturgiBidangResponse, error) {
	rows, err := s.repo.ListBidang(ctx, p.ParokiID)
	if err != nil {
		return nil, err
	}

	bySlug := make(map[string]*ent.LiturgiBidang, len(rows))
	orgIDs := make([]uuid.UUID, 0, len(rows))
	userIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		bySlug[row.Role] = row
		if row.OrgID != nil {
			orgIDs = append(orgIDs, *row.OrgID)
		}
		if row.LeaderUserID != nil {
			userIDs = append(userIDs, *row.LeaderUserID)
		}
	}

	orgsMap, err := s.repo.LoadOrgs(ctx, orgIDs)
	if err != nil {
		return nil, err
	}
	usersMap, err := s.repo.LoadUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	isAdmin, err := s.isLiturgiOrParokiAdmin(p)
	if err != nil {
		return nil, err
	}

	orgAdminCache := make(map[uuid.UUID]bool)
	out := make([]domain.LiturgiBidangResponse, 0, len(domain.BidangRoles))
	for _, slug := range domain.BidangRoles {
		row := bySlug[slug]
		res := domain.LiturgiBidangResponse{
			ParokiID:  p.ParokiID,
			RoleSlug:  slug,
			CanManage: isAdmin,
		}
		if row != nil {
			id := row.ID
			createdAt := row.CreatedAt
			updatedAt := row.UpdatedAt
			res.ID = &id
			res.OrgID = row.OrgID
			res.LeaderUserID = row.LeaderUserID
			res.CreatedAt = &createdAt
			res.UpdatedAt = &updatedAt
			if row.OrgID != nil {
				if o, ok := orgsMap[*row.OrgID]; ok {
					name := o.Name
					res.OrgName = &name
				}
				if !res.CanManage {
					adm, err := s.isOrgAdminCached(ctx, p.UserID, *row.OrgID, orgAdminCache)
					if err != nil {
						return nil, err
					}
					res.CanManage = adm
				}
			}
			if row.LeaderUserID != nil {
				if u, ok := usersMap[*row.LeaderUserID]; ok {
					name := u.Name
					email := u.Email
					res.LeaderName = &name
					res.LeaderEmail = &email
				}
				if !res.CanManage && *row.LeaderUserID == p.UserID {
					res.CanManage = true
				}
			}
		}
		out = append(out, res)
	}
	return out, nil
}

// UpdateBidang configures the organization and/or leader user for one of the 6 liturgical bidang roles.
func (s *Service) UpdateBidang(
	ctx context.Context,
	p authx.Principal,
	roleSlug string,
	req domain.UpdateLiturgiBidangRequest,
) (domain.LiturgiBidangResponse, error) {
	isAdmin, err := s.isLiturgiOrParokiAdmin(p)
	if err != nil {
		return domain.LiturgiBidangResponse{}, err
	}
	if !isAdmin {
		return domain.LiturgiBidangResponse{}, domain.ErrForbidden
	}
	if !domain.IsValidBidangRole(roleSlug) {
		return domain.LiturgiBidangResponse{}, domain.ValidationError("roleSlug", "INVALID_ROLE_SLUG", "Invalid bidang role slug.")
	}

	clearOrg := req.ClearOrgID != nil && *req.ClearOrgID
	clearLeader := req.ClearLeaderUserID != nil && *req.ClearLeaderUserID

	var orgID *uuid.UUID
	if !clearOrg && req.OrgID != nil && *req.OrgID != uuid.Nil {
		if s.orgs == nil {
			return domain.LiturgiBidangResponse{}, domain.ValidationError("orgId", "NOT_FOUND", "Organization not found in active parish.")
		}
		if _, err := s.orgs.GetOrganization(ctx, p.ParokiID, *req.OrgID); err != nil {
			return domain.LiturgiBidangResponse{}, domain.ValidationError("orgId", "NOT_FOUND", "Organization not found in active parish.")
		}
		id := *req.OrgID
		orgID = &id
	}

	var leaderUserID *uuid.UUID
	if !clearLeader && req.LeaderUserID != nil && *req.LeaderUserID != uuid.Nil {
		ok, err := s.repo.IsActiveUserInParoki(ctx, p.ParokiID, *req.LeaderUserID)
		if err != nil {
			return domain.LiturgiBidangResponse{}, err
		}
		if !ok {
			return domain.LiturgiBidangResponse{}, domain.ValidationError("leaderUserId", "NOT_FOUND", "Leader user must be an active member of the active parish.")
		}
		id := *req.LeaderUserID
		leaderUserID = &id
	}

	if _, err := s.repo.UpsertBidang(
		ctx,
		p.ParokiID,
		roleSlug,
		orgID,
		clearOrg,
		leaderUserID,
		clearLeader,
	); err != nil {
		return domain.LiturgiBidangResponse{}, err
	}

	all, err := s.ListBidang(ctx, p)
	if err != nil {
		return domain.LiturgiBidangResponse{}, err
	}
	for _, item := range all {
		if item.RoleSlug == roleSlug {
			return item, nil
		}
	}
	return domain.LiturgiBidangResponse{}, nil
}

// SearchJadwal returns paginated parish-level Mass schedules enriched with bidang permissions, petugas, and lagu.
func (s *Service) SearchJadwal(
	ctx context.Context,
	p authx.Principal,
	req domain.SearchLiturgiJadwalRequest,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.LiturgiJadwalResponse, bool, error) {
	parokiWide := true
	evFilter := &event.EventSearchFilter{
		ParokiWideOnly: &parokiWide,
		Jenis:          "misa",
	}

	if req.Filter != nil {
		evFilter.From = req.Filter.From
		evFilter.To = req.Filter.To
		evFilter.EndFrom = req.Filter.EndFrom
		evFilter.Status = req.Filter.Status

		hasPetugasFilter := req.Filter.Role != "" ||
			(req.Filter.AssignedToMe != nil && *req.Filter.AssignedToMe) ||
			req.Filter.AssignedOrgID != nil ||
			(req.Filter.HasDeclined != nil && *req.Filter.HasDeclined)

		if hasPetugasFilter {
			var memberOrgIDs []uuid.UUID
			if req.Filter.AssignedToMe != nil && *req.Filter.AssignedToMe && s.orgs != nil {
				myOrgs, err := s.orgs.ListUserOrgs(ctx, p.ParokiID, p.UserID)
				if err != nil {
					return nil, false, err
				}
				for _, o := range myOrgs {
					memberOrgIDs = append(memberOrgIDs, o.ID)
				}
			}
			ids, err := s.repo.ListMatchingEventIDsForPetugas(ctx, repo.PetugasEventFilter{
				ParokiID:       p.ParokiID,
				Role:           req.Filter.Role,
				AssignedToMe:   req.Filter.AssignedToMe != nil && *req.Filter.AssignedToMe,
				AssignedUserID: p.UserID,
				MemberOrgIDs:   memberOrgIDs,
				AssignedOrgID:  req.Filter.AssignedOrgID,
				HasDeclined:    req.Filter.HasDeclined,
			})
			if err != nil {
				return nil, false, err
			}
			if len(ids) == 0 {
				return []domain.LiturgiJadwalResponse{}, false, nil
			}
			evFilter.EventIDs = ids
		}
	}

	events, hasMore, err := s.events.SearchEvents(ctx, p, event.SearchEventsRequest{
		Q:      req.Q,
		Filter: evFilter,
	}, cursorAt, cursorID, limit)
	if err != nil {
		return nil, false, mapEventError(err)
	}

	out, err := s.enrichJadwal(ctx, p, events)
	if err != nil {
		return nil, false, err
	}
	return out, hasMore, nil
}

// ListMyTugas returns a flattened, chronologically sorted list of personal liturgical duties for the caller.
func (s *Service) ListMyTugas(
	ctx context.Context,
	p authx.Principal,
	req domain.ListLiturgiTugasRequest,
) ([]domain.LiturgiTugasResponse, error) {
	if req.Role != "" && !domain.IsValidBidangRole(req.Role) {
		return nil, domain.ValidationError("role", "INVALID_ROLE", "Role must be one of the 6 canonical liturgical bidang roles.")
	}
	if req.Status != "" && req.Status != "assigned" && req.Status != "confirmed" && req.Status != "declined" {
		return nil, domain.ValidationError("status", "INVALID_STATUS", "Status must be assigned, confirmed, or declined.")
	}
	eventStatus := req.EventStatus
	if eventStatus == "" {
		eventStatus = "scheduled"
	}
	if eventStatus != "scheduled" && eventStatus != "cancelled" {
		return nil, domain.ValidationError("eventStatus", "INVALID_EVENT_STATUS", "Event status must be scheduled or cancelled.")
	}

	from := time.Now().UTC()
	if req.From != nil {
		from = *req.From
	}
	if req.To != nil && from.After(*req.To) {
		return nil, domain.ErrInvalidTimeRange
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 50 {
		limit = 50
	}

	var memberOrgIDs []uuid.UUID
	memberOrgSet := make(map[uuid.UUID]bool)
	if s.orgs != nil {
		myOrgs, err := s.orgs.ListUserOrgs(ctx, p.ParokiID, p.UserID)
		if err != nil {
			return nil, err
		}
		for _, o := range myOrgs {
			memberOrgIDs = append(memberOrgIDs, o.ID)
			memberOrgSet[o.ID] = true
		}
	}

	matchingIDs, err := s.repo.ListMatchingEventIDsForPetugas(ctx, repo.PetugasEventFilter{
		ParokiID:       p.ParokiID,
		Role:           req.Role,
		Status:         req.Status,
		AssignedToMe:   true,
		AssignedUserID: p.UserID,
		MemberOrgIDs:   memberOrgIDs,
	})
	if err != nil {
		return nil, err
	}
	if len(matchingIDs) == 0 {
		return []domain.LiturgiTugasResponse{}, nil
	}

	parokiWide := true
	events, _, err := s.events.SearchEvents(ctx, p, event.SearchEventsRequest{
		Filter: &event.EventSearchFilter{
			ParokiWideOnly: &parokiWide,
			Jenis:          "misa",
			From:           &from,
			To:             req.To,
			Status:         eventStatus,
			EventIDs:       matchingIDs,
		},
	}, nil, nil, limit)
	if err != nil {
		return nil, mapEventError(err)
	}
	if len(events) == 0 {
		return []domain.LiturgiTugasResponse{}, nil
	}

	eventByID := make(map[uuid.UUID]event.Event, len(events))
	eventIDs := make([]uuid.UUID, 0, len(events))
	for _, ev := range events {
		eventByID[ev.ID] = ev
		eventIDs = append(eventIDs, ev.ID)
	}

	petugasRows, err := s.repo.ListPetugasForEvents(ctx, eventIDs)
	if err != nil {
		return nil, err
	}
	memberConfsByPetugas, myMemberConfByPetugas, err := s.loadMemberConfirmationsForPetugas(ctx, p.ParokiID, p.UserID, petugasRows)
	if err != nil {
		return nil, err
	}
	bidangRows, err := s.repo.ListBidang(ctx, p.ParokiID)
	if err != nil {
		return nil, err
	}
	bidangOrgByRole := make(map[string]*uuid.UUID, len(bidangRows))
	for _, m := range bidangRows {
		bidangOrgByRole[m.Role] = m.OrgID
	}
	canManageRole := make(map[string]bool, len(domain.BidangRoles))
	for _, roleSlug := range domain.BidangRoles {
		can, mErr := s.canManageRole(ctx, p, roleSlug)
		if mErr != nil {
			return nil, mErr
		}
		canManageRole[roleSlug] = can
	}

	type tugasItem struct {
		resp      domain.LiturgiTugasResponse
		createdAt time.Time
	}

	orgAdminCache := make(map[uuid.UUID]bool)
	items := make([]tugasItem, 0, len(petugasRows))
	for _, row := range petugasRows {
		if req.Role != "" && string(row.Role) != req.Role {
			continue
		}
		if req.Status != "" && string(row.Status) != req.Status {
			continue
		}
		ev, ok := eventByID[row.EventID]
		if !ok {
			continue
		}

		isDirect := row.UserID != nil && *row.UserID == p.UserID
		isOrg := row.OrgID != nil && memberOrgSet[*row.OrgID]
		isSub := (row.SubstituteUserID != nil && *row.SubstituteUserID == p.UserID) ||
			(row.SubstituteOrgID != nil && memberOrgSet[*row.SubstituteOrgID])

		var scope string
		switch {
		case isDirect:
			scope = "direct"
		case isOrg:
			scope = "org"
		case isSub:
			scope = "substitute"
		default:
			continue
		}

		assignedName := row.Name
		if scope == "substitute" && row.SubstituteName != nil && strings.TrimSpace(*row.SubstituteName) != "" {
			assignedName = strings.TrimSpace(*row.SubstituteName)
		}

		canRespond := canManageRole[string(row.Role)] || isDirect || (row.SubstituteUserID != nil && *row.SubstituteUserID == p.UserID)
		if !canRespond && row.OrgID != nil {
			adm, err := s.isOrgAdminCached(ctx, p.UserID, *row.OrgID, orgAdminCache)
			if err != nil {
				return nil, err
			}
			canRespond = adm
		}
		if !canRespond && row.SubstituteOrgID != nil {
			adm, err := s.isOrgAdminCached(ctx, p.UserID, *row.SubstituteOrgID, orgAdminCache)
			if err != nil {
				return nil, err
			}
			canRespond = adm
		}

		canConfirmMember := ev.Status != "cancelled" && row.OrgID != nil && string(row.Status) != "declined" && memberOrgSet[*row.OrgID]
		items = append(items, tugasItem{
			resp: domain.LiturgiTugasResponse{
				PetugasID:            row.ID,
				EventID:              ev.ID,
				EventTitle:           ev.Title,
				StartAt:              ev.StartAt,
				EndAt:                ev.EndAt,
				Location:             ev.Location,
				Role:                 string(row.Role),
				SlotLabel:            row.SlotLabel,
				Status:               string(row.Status),
				AssignmentScope:      scope,
				AssignedName:         assignedName,
				BidangOrgID:          bidangOrgByRole[string(row.Role)],
				SubstituteName:       row.SubstituteName,
				CanRespond:           canRespond,
				CanConfirmMember:     canConfirmMember,
				MyMemberConfirmation: myMemberConfByPetugas[row.ID],
				MemberConfirmations:  memberConfsByPetugas[row.ID],
				Note:                 row.Note,
			},
			createdAt: row.CreatedAt,
		})
	}

	slices.SortFunc(items, func(a, b tugasItem) int {
		if c := a.resp.StartAt.Compare(b.resp.StartAt); c != 0 {
			return c
		}
		if c := strings.Compare(a.resp.Role, b.resp.Role); c != 0 {
			return c
		}
		return a.createdAt.Compare(b.createdAt)
	})

	if len(items) > limit {
		items = items[:limit]
	}
	out := make([]domain.LiturgiTugasResponse, len(items))
	for i, it := range items {
		out[i] = it.resp
	}
	return out, nil
}

// GetJadwal returns a single parish-level Mass schedule by eventId.
func (s *Service) GetJadwal(ctx context.Context, p authx.Principal, eventID uuid.UUID) (domain.LiturgiJadwalResponse, error) {
	ev, err := s.events.GetEvent(ctx, p, eventID)
	if err != nil {
		return domain.LiturgiJadwalResponse{}, mapEventError(err)
	}
	if !isParishMassEvent(ev) {
		return domain.LiturgiJadwalResponse{}, domain.ErrJadwalNotFound
	}
	items, err := s.enrichJadwal(ctx, p, []event.Event{ev})
	if err != nil {
		return domain.LiturgiJadwalResponse{}, err
	}
	return items[0], nil
}

// CreateJadwal creates a new parish-level Mass schedule in events (org_id = NULL, jenis = "misa", visibility = "public").
func (s *Service) CreateJadwal(ctx context.Context, p authx.Principal, req domain.CreateLiturgiJadwalRequest) (domain.LiturgiJadwalResponse, error) {
	isAdmin, err := s.isLiturgiOrParokiAdmin(p)
	if err != nil {
		return domain.LiturgiJadwalResponse{}, err
	}
	if !isAdmin {
		return domain.LiturgiJadwalResponse{}, domain.ErrForbidden
	}

	misa := "misa"
	ev, err := s.events.CreateEvent(ctx, p, event.CreateEventRequest{
		Title:        req.Title,
		Jenis:        &misa,
		Description:  req.Description,
		Location:     req.Location,
		StartAt:      req.StartAt,
		EndAt:        req.EndAt,
		Visibility:   "public",
		RsvpEnabled:  req.RsvpEnabled,
		RsvpDeadline: req.RsvpDeadline,
	})
	if err != nil {
		return domain.LiturgiJadwalResponse{}, mapEventError(err)
	}
	items, err := s.enrichJadwal(ctx, p, []event.Event{ev})
	if err != nil {
		return domain.LiturgiJadwalResponse{}, err
	}
	return items[0], nil
}

// UpdateJadwal updates an existing parish-level Mass schedule.
func (s *Service) UpdateJadwal(ctx context.Context, p authx.Principal, eventID uuid.UUID, req domain.UpdateLiturgiJadwalRequest) (domain.LiturgiJadwalResponse, error) {
	isAdmin, err := s.isLiturgiOrParokiAdmin(p)
	if err != nil {
		return domain.LiturgiJadwalResponse{}, err
	}
	if !isAdmin {
		return domain.LiturgiJadwalResponse{}, domain.ErrForbidden
	}

	existing, err := s.events.GetEvent(ctx, p, eventID)
	if err != nil {
		return domain.LiturgiJadwalResponse{}, mapEventError(err)
	}
	if !isParishMassEvent(existing) {
		return domain.LiturgiJadwalResponse{}, domain.ErrJadwalNotFound
	}

	ev, err := s.events.UpdateEvent(ctx, p, eventID, event.UpdateEventRequest{
		Title:             req.Title,
		Description:       req.Description,
		Location:          req.Location,
		StartAt:           req.StartAt,
		EndAt:             req.EndAt,
		RsvpEnabled:       req.RsvpEnabled,
		RsvpDeadline:      req.RsvpDeadline,
		ClearRsvpDeadline: req.ClearRsvpDeadline,
		Status:            req.Status,
	})
	if err != nil {
		return domain.LiturgiJadwalResponse{}, mapEventError(err)
	}
	items, err := s.enrichJadwal(ctx, p, []event.Event{ev})
	if err != nil {
		return domain.LiturgiJadwalResponse{}, err
	}
	return items[0], nil
}

// DeleteJadwal soft-deletes a parish-level Mass schedule.
func (s *Service) DeleteJadwal(ctx context.Context, p authx.Principal, eventID uuid.UUID) error {
	isAdmin, err := s.isLiturgiOrParokiAdmin(p)
	if err != nil {
		return err
	}
	if !isAdmin {
		return domain.ErrForbidden
	}

	existing, err := s.events.GetEvent(ctx, p, eventID)
	if err != nil {
		return mapEventError(err)
	}
	if !isParishMassEvent(existing) {
		return domain.ErrJadwalNotFound
	}
	return mapEventError(s.events.DeleteEvent(ctx, p, eventID))
}

func (s *Service) enrichJadwal(ctx context.Context, p authx.Principal, events []event.Event) ([]domain.LiturgiJadwalResponse, error) {
	if len(events) == 0 {
		return []domain.LiturgiJadwalResponse{}, nil
	}

	ministries, err := s.ListBidang(ctx, p)
	if err != nil {
		return nil, err
	}
	isAdmin, err := s.isLiturgiOrParokiAdmin(p)
	if err != nil {
		return nil, err
	}

	canManageRole := make(map[string]bool, len(ministries))
	manageableRoles := make([]string, 0, len(ministries))
	for _, m := range ministries {
		canManageRole[m.RoleSlug] = m.CanManage
		if m.CanManage {
			manageableRoles = append(manageableRoles, m.RoleSlug)
		}
	}
	canManageLagu := isAdmin || canManageRole["organis"] || canManageRole["kor"]

	eventIDs := make([]uuid.UUID, 0, len(events))
	for _, ev := range events {
		eventIDs = append(eventIDs, ev.ID)
	}

	petugasRows, err := s.repo.ListPetugasForEvents(ctx, eventIDs)
	if err != nil {
		return nil, err
	}
	laguRows, err := s.repo.ListLaguForEvents(ctx, eventIDs)
	if err != nil {
		return nil, err
	}

	memberConfsByPetugas, myMemberConfByPetugas, err := s.loadMemberConfirmationsForPetugas(ctx, p.ParokiID, p.UserID, petugasRows)
	if err != nil {
		return nil, err
	}
	memberOrgSet := make(map[uuid.UUID]bool)
	if s.orgs != nil {
		hasOrgPetugas := false
		for _, row := range petugasRows {
			if row.OrgID != nil {
				hasOrgPetugas = true
				break
			}
		}
		if hasOrgPetugas {
			myOrgs, err := s.orgs.ListUserOrgs(ctx, p.ParokiID, p.UserID)
			if err != nil {
				return nil, err
			}
			for _, o := range myOrgs {
				memberOrgSet[o.ID] = true
			}
		}
	}
	eventStatusByID := make(map[uuid.UUID]string, len(events))
	for _, ev := range events {
		eventStatusByID[ev.ID] = ev.Status
	}

	orgAdminCache := make(map[uuid.UUID]bool)
	canManageLaguByEvent := make(map[uuid.UUID]bool, len(eventIDs))
	petugasByEvent := make(map[uuid.UUID][]domain.LiturgiPetugasResponse, len(eventIDs))
	for _, row := range petugasRows {
		canEdit := canManageRole[string(row.Role)]
		canRespond := canEdit
		if !canRespond && row.UserID != nil && *row.UserID == p.UserID {
			canRespond = true
		}
		if !canRespond && row.SubstituteUserID != nil && *row.SubstituteUserID == p.UserID {
			canRespond = true
		}
		isRowOrgAdmin := false
		if row.OrgID != nil {
			adm, err := s.isOrgAdminCached(ctx, p.UserID, *row.OrgID, orgAdminCache)
			if err != nil {
				return nil, err
			}
			isRowOrgAdmin = adm
			if !canRespond {
				canRespond = adm
			}
		}
		if !canRespond && row.SubstituteOrgID != nil {
			adm, err := s.isOrgAdminCached(ctx, p.UserID, *row.SubstituteOrgID, orgAdminCache)
			if err != nil {
				return nil, err
			}
			canRespond = adm
		}
		if !canManageLagu && string(row.Status) != "declined" && (row.Role == "organis" || row.Role == "kor") {
			if (row.UserID != nil && *row.UserID == p.UserID) || isRowOrgAdmin {
				canManageLaguByEvent[row.EventID] = true
			}
		}
		canApprove := canEdit && hasProposedSubstitute(row)
		canConfirmMember := eventStatusByID[row.EventID] != "cancelled" &&
			row.OrgID != nil &&
			string(row.Status) != "declined" &&
			memberOrgSet[*row.OrgID]
		resp := toPetugasResponse(row, canRespond, canEdit, canRespond, canApprove)
		resp.CanConfirmMember = canConfirmMember
		resp.MyMemberConfirmation = myMemberConfByPetugas[row.ID]
		resp.MemberConfirmations = memberConfsByPetugas[row.ID]
		petugasByEvent[row.EventID] = append(petugasByEvent[row.EventID], resp)
	}

	laguByEvent := make(map[uuid.UUID][]domain.LiturgiLaguResponse, len(eventIDs))
	for _, row := range laguRows {
		laguByEvent[row.EventID] = append(laguByEvent[row.EventID], toLaguResponse(row))
	}

	out := make([]domain.LiturgiJadwalResponse, 0, len(events))
	for _, ev := range events {
		pList := petugasByEvent[ev.ID]
		if pList == nil {
			pList = []domain.LiturgiPetugasResponse{}
		}
		lList := laguByEvent[ev.ID]
		if lList == nil {
			lList = []domain.LiturgiLaguResponse{}
		}
		var myRsvp *domain.LiturgiRSVPResponse
		if ev.MyRsvp != nil {
			r := domain.LiturgiRSVPResponse{
				ID:        ev.MyRsvp.ID,
				ParokiID:  ev.MyRsvp.ParokiID,
				EventID:   ev.MyRsvp.EventID,
				UserID:    ev.MyRsvp.UserID,
				Name:      ev.MyRsvp.Name,
				Email:     ev.MyRsvp.Email,
				Phone:     ev.MyRsvp.Phone,
				OrgRole:   ev.MyRsvp.OrgRole,
				Status:    ev.MyRsvp.Status,
				Note:      ev.MyRsvp.Note,
				CreatedAt: ev.MyRsvp.CreatedAt,
				UpdatedAt: ev.MyRsvp.UpdatedAt,
			}
			myRsvp = &r
		}
		var rsvpSummary *domain.LiturgiRSVPSummaryResponse
		if ev.RsvpSummary != nil {
			sum := domain.LiturgiRSVPSummaryResponse{
				EventID:            ev.RsvpSummary.EventID,
				Going:              ev.RsvpSummary.Going,
				Maybe:              ev.RsvpSummary.Maybe,
				NotGoing:           ev.RsvpSummary.NotGoing,
				TotalResponded:     ev.RsvpSummary.TotalResponded,
				TotalActiveMembers: ev.RsvpSummary.TotalActiveMembers,
				Unresponded:        ev.RsvpSummary.Unresponded,
			}
			rsvpSummary = &sum
		}
		out = append(out, domain.LiturgiJadwalResponse{
			ID:                ev.ID,
			ParokiID:          ev.ParokiID,
			CreatedBy:         ev.CreatedBy,
			Title:             ev.Title,
			Description:       ev.Description,
			Location:          ev.Location,
			StartAt:           ev.StartAt,
			EndAt:             ev.EndAt,
			Visibility:        ev.Visibility,
			RsvpEnabled:       ev.RsvpEnabled,
			RsvpDeadline:      ev.RsvpDeadline,
			Status:            ev.Status,
			RsvpOpen:          ev.RsvpOpen,
			CanRsvp:           ev.CanRsvp,
			MyRsvp:            myRsvp,
			RsvpSummary:       rsvpSummary,
			CanManageSchedule: isAdmin,
			ManageableRoles:   manageableRoles,
			CanManageLagu:     canManageLagu || canManageLaguByEvent[ev.ID],
			Petugas:           pList,
			Lagu:              lList,
			CreatedAt:         ev.CreatedAt,
			UpdatedAt:         ev.UpdatedAt,
		})
	}
	return out, nil
}

func isParishMassEvent(ev event.Event) bool {
	return ev.OrgID == nil && ev.Jenis != nil && *ev.Jenis == "misa"
}

func mapEventError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, event.ErrEventNotFound):
		return domain.ErrJadwalNotFound
	case errors.Is(err, event.ErrInvalidTimeRange):
		return domain.ErrInvalidTimeRange
	case errors.Is(err, event.ErrForbidden):
		return domain.ErrForbidden
	default:
		return err
	}
}

func (s *Service) loadMemberConfirmationsForPetugas(
	ctx context.Context,
	parokiID, callerUserID uuid.UUID,
	rows []*ent.LiturgiPetugas,
) (map[uuid.UUID][]domain.LiturgiPetugasMemberConfirmationResponse, map[uuid.UUID]*domain.LiturgiPetugasMemberConfirmationResponse, error) {
	byPetugas := make(map[uuid.UUID][]domain.LiturgiPetugasMemberConfirmationResponse)
	myByPetugas := make(map[uuid.UUID]*domain.LiturgiPetugasMemberConfirmationResponse)
	petugasIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		if row.OrgID != nil {
			petugasIDs = append(petugasIDs, row.ID)
		}
	}
	if len(petugasIDs) == 0 {
		return byPetugas, myByPetugas, nil
	}

	confs, err := s.repo.ListPetugasMemberConfirmations(ctx, parokiID, petugasIDs)
	if err != nil {
		return nil, nil, err
	}
	if len(confs) == 0 {
		return byPetugas, myByPetugas, nil
	}

	userIDSet := make(map[uuid.UUID]struct{}, len(confs))
	userIDs := make([]uuid.UUID, 0, len(confs))
	for _, c := range confs {
		if _, ok := userIDSet[c.UserID]; !ok {
			userIDSet[c.UserID] = struct{}{}
			userIDs = append(userIDs, c.UserID)
		}
	}
	usersByID, err := s.repo.LoadUsers(ctx, userIDs)
	if err != nil {
		return nil, nil, err
	}

	for _, c := range confs {
		userName := ""
		if u, ok := usersByID[c.UserID]; ok {
			userName = u.Name
		}
		dto := domain.LiturgiPetugasMemberConfirmationResponse{
			ID:          c.ID,
			PetugasID:   c.PetugasID,
			UserID:      c.UserID,
			UserName:    userName,
			Status:      string(c.Status),
			Note:        c.Note,
			RespondedAt: c.RespondedAt,
		}
		byPetugas[c.PetugasID] = append(byPetugas[c.PetugasID], dto)
		if c.UserID == callerUserID {
			copyDTO := dto
			myByPetugas[c.PetugasID] = &copyDTO
		}
	}
	return byPetugas, myByPetugas, nil
}

func toPetugasResponse(row *ent.LiturgiPetugas, canConfirm, canEdit, canRespond, canApproveSubstitute bool) domain.LiturgiPetugasResponse {
	return domain.LiturgiPetugasResponse{
		ID:                   row.ID,
		ParokiID:             row.ParokiID,
		EventID:              row.EventID,
		Role:                 string(row.Role),
		SlotLabel:            row.SlotLabel,
		UserID:               row.UserID,
		OrgID:                row.OrgID,
		Name:                 row.Name,
		Status:               string(row.Status),
		Note:                 row.Note,
		RespondedAt:          row.RespondedAt,
		RespondedBy:          row.RespondedBy,
		SubstituteUserID:     row.SubstituteUserID,
		SubstituteOrgID:      row.SubstituteOrgID,
		SubstituteName:       row.SubstituteName,
		CanConfirm:           canConfirm,
		CanEdit:              canEdit,
		CanRespond:           canRespond,
		CanApproveSubstitute: canApproveSubstitute,
		CreatedAt:            row.CreatedAt,
		UpdatedAt:            row.UpdatedAt,
	}
}

func toLaguResponse(row *ent.LiturgiLagu) domain.LiturgiLaguResponse {
	return domain.LiturgiLaguResponse{
		ID:        row.ID,
		ParokiID:  row.ParokiID,
		EventID:   row.EventID,
		Urutan:    row.Urutan,
		Bagian:    row.Bagian,
		CantusID:  row.CantusID,
		Sumber:    row.Sumber,
		Nomor:     row.Nomor,
		Judul:     row.Judul,
		NadaDasar: row.NadaDasar,
		Note:      row.Note,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

// IsOrgInUse reports whether orgID is referenced by any liturgi_bidang or active-event liturgi_petugas row.
func (s *Service) IsOrgInUse(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return s.repo.IsOrgInUse(ctx, orgID)
}
