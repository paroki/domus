package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/event/repo"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/errx"
)

var (
	eventTypeCodeRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)
	defaultEventTypes = map[string]struct{}{
		"misa":         {},
		"ibadat":       {},
		"rapat":        {},
		"latihan":      {},
		"rekoleksi":    {},
		"katekese":     {},
		"bakti-sosial": {},
		"lainnya":      {},
	}
)

// SearchEvents returns paginated visible events in the caller's active paroki.
func (s *Service) SearchEvents(
	ctx context.Context,
	p authx.Principal,
	req domain.SearchEventsRequest,
	cursorAt *time.Time,
	cursorID *uuid.UUID,
	limit int,
) ([]domain.EventResponse, bool, error) {
	myOrgs, err := s.orgs.ListUserOrgs(ctx, p.ParokiID, p.UserID)
	if err != nil {
		return nil, false, err
	}

	orgMap := make(map[uuid.UUID]OrgInfo, len(myOrgs))
	memberOrgIDs := make([]uuid.UUID, 0, len(myOrgs))
	for _, o := range myOrgs {
		orgMap[o.ID] = o
		memberOrgIDs = append(memberOrgIDs, o.ID)
	}

	in := repo.SearchEventsInput{
		ParokiID:     p.ParokiID,
		MemberOrgIDs: memberOrgIDs,
		Q:            strings.TrimSpace(req.Q),
		CursorAt:     cursorAt,
		CursorID:     cursorID,
		Limit:        limit + 1,
	}
	if req.Filter != nil {
		in.OrgID = req.Filter.OrgID
		in.Jenis = strings.ToLower(strings.TrimSpace(req.Filter.Jenis))
		in.Scope = req.Filter.Scope
		in.Status = req.Filter.Status
		in.From = req.Filter.From
		in.To = req.Filter.To
		in.EndFrom = req.Filter.EndFrom
		in.SeriesID = req.Filter.SeriesID
		in.EventIDs = req.Filter.EventIDs
		in.UserScope = req.Filter.UserScope
		if req.Filter.ParokiWideOnly != nil {
			in.ParokiWideOnly = *req.Filter.ParokiWideOnly
		}
		if req.Filter.MyOrgsOnly != nil {
			in.MyOrgsOnly = *req.Filter.MyOrgsOnly
		}
	}

	rows, err := s.repo.SearchEvents(ctx, in)
	if err != nil {
		return nil, false, err
	}

	hasMore := false
	if len(rows) > limit {
		hasMore = true
		rows = rows[:limit]
	}

	isParokiAdm, err := s.isParokiAdmin(ctx, p)
	if err != nil {
		return nil, false, err
	}
	isLiturgiAdm, err := s.isLiturgiAdmin(ctx, p)
	if err != nil {
		return nil, false, err
	}
	isParokiMem := isParokiAdm || isLiturgiAdm
	if !isParokiMem {
		isParokiMem, err = s.repo.IsParokiTenantMember(ctx, p.ParokiID, p.UserID)
		if err != nil {
			return nil, false, err
		}
	}

	now := time.Now().UTC()
	out := make([]domain.EventResponse, 0, len(rows))
	roleCache := make(map[uuid.UUID]*string)
	rsvpEventOrgMap := make(map[uuid.UUID]*uuid.UUID)
	rsvpEventIDs := make([]uuid.UUID, 0, len(rows))

	for _, row := range rows {
		var info OrgInfo
		var myRole *string
		var canManage, canScanCheckin, canRsvp bool

		if row.OrgID != nil {
			orgID := *row.OrgID
			cachedInfo, ok := orgMap[orgID]
			if !ok {
				fetched, err := s.orgs.GetOrganization(ctx, p.ParokiID, orgID)
				if err != nil {
					return nil, false, err
				}
				cachedInfo = *fetched
				orgMap[orgID] = cachedInfo
			}
			info = cachedInfo

			var cached bool
			myRole, cached = roleCache[orgID]
			if !cached {
				myRole, err = s.resolveMyOrgRole(ctx, p.UserID, orgID, memberOrgIDs)
				if err != nil {
					return nil, false, err
				}
				roleCache[orgID] = myRole
			}
			canManage = myRole != nil && *myRole == "admin"
			canScanCheckin = myRole != nil
			if row.Scope == event.ScopeOrganisasi {
				canRsvp = myRole != nil
			} else {
				canRsvp = isParokiMem || isParokiAdm
			}
		} else {
			canManage = isParokiAdm || (isLiturgiAdm && isMisaJenis(row.Jenis))
			canScanCheckin = canManage
			canRsvp = isParokiMem || isParokiAdm
		}

		if canRsvp {
			if row.Scope == event.ScopeOrganisasi {
				rsvpEventOrgMap[row.ID] = row.OrgID
			} else {
				rsvpEventOrgMap[row.ID] = nil
			}
			rsvpEventIDs = append(rsvpEventIDs, row.ID)
		}

		out = append(out, s.toEventResponse(row, info, myRole, canManage, canScanCheckin, canRsvp, now))
	}

	s.populateSetlistTitles(ctx, p.ParokiID, out)

	if len(rsvpEventIDs) > 0 {
		myRSVPs, err := s.repo.FindUserRSVPsForEvents(ctx, rsvpEventIDs, p.UserID)
		if err != nil {
			return nil, false, err
		}
		summaries, err := s.repo.GetRSVPSummariesForEvents(ctx, p.ParokiID, rsvpEventOrgMap)
		if err != nil {
			return nil, false, err
		}
		usersMap, err := s.repo.LoadUsers(ctx, []uuid.UUID{p.UserID})
		if err != nil {
			return nil, false, err
		}
		callerUser := usersMap[p.UserID]

		orgIDsForCaller := make([]uuid.UUID, 0, len(rsvpEventOrgMap))
		seenOrgs := make(map[uuid.UUID]struct{})
		for _, orgID := range rsvpEventOrgMap {
			if orgID != nil {
				if _, ok := seenOrgs[*orgID]; !ok {
					seenOrgs[*orgID] = struct{}{}
					orgIDsForCaller = append(orgIDsForCaller, *orgID)
				}
			}
		}
		callerMembers, err := s.repo.LoadCallerOrgMembers(ctx, orgIDsForCaller, p.UserID)
		if err != nil {
			return nil, false, err
		}

		for i := range out {
			if !out[i].CanRsvp {
				continue
			}
			if rsvpRow, ok := myRSVPs[out[i].ID]; ok {
				var member *ent.OrgMember
				if out[i].OrgID != nil {
					member = callerMembers[*out[i].OrgID]
				}
				r := toRSVPResponse(rsvpRow, callerUser, member)
				out[i].MyRsvp = &r
			}
			if counts, ok := summaries[out[i].ID]; ok {
				sum := toRSVPSummaryResponse(out[i].ID, counts)
				out[i].RsvpSummary = &sum
			}
		}
	}
	return out, hasMore, nil
}

// GetEvent returns a single non-deleted Event in the caller's active paroki, enforcing scope access.
func (s *Service) GetEvent(ctx context.Context, p authx.Principal, eventID uuid.UUID) (domain.EventResponse, error) {
	row, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.EventResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.EventResponse{}, err
	}

	var info OrgInfo
	var myRole *string
	var canManage, canScanCheckin, canRsvp bool

	if row.OrgID != nil {
		orgID := *row.OrgID
		myRole, err = s.resolveMemberRole(ctx, p.UserID, orgID)
		if err != nil {
			return domain.EventResponse{}, err
		}
		if row.Scope == event.ScopeOrganisasi && myRole == nil {
			return domain.EventResponse{}, domain.ErrForbidden
		}
		fetched, err := s.orgs.GetOrganization(ctx, p.ParokiID, orgID)
		if err != nil {
			return domain.EventResponse{}, err
		}
		info = *fetched
		canManage = myRole != nil && *myRole == "admin"
		canScanCheckin = myRole != nil
		if row.Scope == event.ScopeOrganisasi {
			canRsvp = myRole != nil
		} else {
			canRsvp, err = s.isParokiMemberOrAdmin(ctx, p)
			if err != nil {
				return domain.EventResponse{}, err
			}
		}
	} else {
		isParokiAdm, err := s.isParokiAdmin(ctx, p)
		if err != nil {
			return domain.EventResponse{}, err
		}
		isLiturgiAdm, err := s.isLiturgiAdmin(ctx, p)
		if err != nil {
			return domain.EventResponse{}, err
		}
		isParokiMem := isParokiAdm || isLiturgiAdm
		if !isParokiMem {
			isParokiMem, err = s.repo.IsParokiTenantMember(ctx, p.ParokiID, p.UserID)
			if err != nil {
				return domain.EventResponse{}, err
			}
		}
		canManage = isParokiAdm || (isLiturgiAdm && isMisaJenis(row.Jenis))
		canScanCheckin = canManage
		canRsvp = isParokiMem || isParokiAdm
	}

	res := s.toEventResponse(row, info, myRole, canManage, canScanCheckin, canRsvp, time.Now().UTC())
	committedCount, err := s.repo.CountCommitted(ctx, row.ID)
	if err != nil {
		return domain.EventResponse{}, err
	}
	checkedInCount, err := s.repo.CountCheckins(ctx, row.ID)
	if err != nil {
		return domain.EventResponse{}, err
	}
	res.CommittedCount = committedCount
	res.CheckedInCount = checkedInCount
	s.populateSetlistTitle(ctx, p.ParokiID, &res)
	if err := s.populateEventPlace(ctx, p, &res); err != nil {
		return domain.EventResponse{}, err
	}
	if canRsvp {
		var summaryOrgID *uuid.UUID
		if row.Scope == event.ScopeOrganisasi {
			summaryOrgID = row.OrgID
		}
		counts, err := s.repo.GetRSVPSummary(ctx, p.ParokiID, row.ID, summaryOrgID)
		if err != nil {
			return domain.EventResponse{}, err
		}
		sum := toRSVPSummaryResponse(row.ID, counts)
		res.RsvpSummary = &sum

		rsvpRow, err := s.repo.FindUserRSVP(ctx, row.ID, p.UserID)
		if err != nil && !ent.IsNotFound(err) {
			return domain.EventResponse{}, err
		}
		if rsvpRow != nil {
			var u *ent.User
			var m *ent.OrgMember
			if row.OrgID != nil {
				uMap, mMap, err := s.repo.LoadUsersAndOrgMembers(ctx, *row.OrgID, []uuid.UUID{p.UserID})
				if err != nil {
					return domain.EventResponse{}, err
				}
				u = uMap[p.UserID]
				m = mMap[p.UserID]
			} else {
				uMap, err := s.repo.LoadUsers(ctx, []uuid.UUID{p.UserID})
				if err != nil {
					return domain.EventResponse{}, err
				}
				u = uMap[p.UserID]
			}
			r := toRSVPResponse(rsvpRow, u, m)
			res.MyRsvp = &r
		}
	}

	return res, nil
}

// CreateEvent creates a new Event owned by req.OrgID (org:admin) or by the active paroki (tenant:paroki-admin).
func (s *Service) CreateEvent(ctx context.Context, p authx.Principal, req domain.CreateEventRequest) (domain.EventResponse, error) {
	orgID := req.OrgID
	if orgID != nil && *orgID == uuid.Nil {
		orgID = nil
	}

	var info OrgInfo
	var myRole *string
	var canRsvp bool

	if orgID != nil {
		fetched, err := s.orgs.GetOrganization(ctx, p.ParokiID, *orgID)
		if err != nil {
			return domain.EventResponse{}, err
		}
		info = *fetched

		isAdm, err := s.isOrgAdmin(ctx, p, *orgID)
		if err != nil {
			return domain.EventResponse{}, err
		}
		if !isAdm {
			return domain.EventResponse{}, domain.ErrForbidden
		}
		adminRole := "admin"
		myRole = &adminRole
		canRsvp = true
	} else {
		isAdm, err := s.isParokiAdmin(ctx, p)
		if err != nil {
			return domain.EventResponse{}, err
		}
		if !isAdm && isMisaJenis(req.Jenis) {
			isAdm, err = s.isLiturgiAdmin(ctx, p)
			if err != nil {
				return domain.EventResponse{}, err
			}
		}
		if !isAdm {
			return domain.EventResponse{}, domain.ErrForbidden
		}
		canRsvp = true
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return domain.EventResponse{}, domain.ValidationError("title", "REQUIRED", "Event title is required.")
	}

	startAt := req.StartAt.UTC()
	endAt := req.EndAt.UTC()
	var rsvpDeadline *time.Time
	if req.RsvpDeadline != nil {
		d := req.RsvpDeadline.UTC()
		rsvpDeadline = &d
	}
	if err := validateTimeRange(startAt, endAt, rsvpDeadline); err != nil {
		return domain.EventResponse{}, err
	}

	scope := event.Scope(s.cfg.DefaultScope)
	if req.Scope != "" {
		scope = event.Scope(req.Scope)
	}
	if orgID == nil && scope == event.ScopeOrganisasi {
		return domain.EventResponse{}, domain.ValidationError("scope", "ORG_REQUIRED_FOR_ORGANISASI_SCOPE", "Parish-level events cannot use organisasi scope.")
	}

	checkinEnabled := false
	if req.CheckinEnabled != nil {
		checkinEnabled = *req.CheckinEnabled
	}
	requireApproval := true
	if req.RequireApproval != nil {
		requireApproval = *req.RequireApproval
	}
	var maxCapacity *int
	if req.MaxCapacity != nil {
		if *req.MaxCapacity < 1 {
			return domain.EventResponse{}, domain.ValidationError("maxCapacity", "MIN", "Max capacity must be at least 1.")
		}
		maxCapacity = req.MaxCapacity
	}

	rsvpEnabled := true
	if req.RsvpEnabled != nil {
		rsvpEnabled = *req.RsvpEnabled
	}

	jenis, _, err := s.resolveEventJenis(ctx, p.ParokiID, req.Jenis)
	if err != nil {
		return domain.EventResponse{}, err
	}

	locationURL, err := validateHTTPURL("locationUrl", req.LocationURL)
	if err != nil {
		return domain.EventResponse{}, err
	}
	coverURL, err := validateHTTPURL("coverUrl", req.CoverURL)
	if err != nil {
		return domain.EventResponse{}, err
	}
	coverS3Key, err := validateEventS3Key("coverS3Key", p.ParokiID, req.CoverS3Key)
	if err != nil {
		return domain.EventResponse{}, err
	}
	attachments, err := validateAndConvertAttachments(p.ParokiID, req.Attachments)
	if err != nil {
		return domain.EventResponse{}, err
	}
	setlistTitle, err := s.validateSetlistID(ctx, p.ParokiID, req.SetlistID)
	if err != nil {
		return domain.EventResponse{}, err
	}

	location := trimOptString(req.Location)
	var placeID *uuid.UUID
	var attachedPlace *PlaceInfo
	if req.PlaceID != nil && *req.PlaceID != uuid.Nil {
		attachedPlace, err = s.validateEventPlace(ctx, p, *req.PlaceID, orgID, scope, false)
		if err != nil {
			return domain.EventResponse{}, err
		}
		pid := *req.PlaceID
		placeID = &pid
		if location == nil || *location == "" {
			if name := strings.TrimSpace(attachedPlace.Name); name != "" {
				location = &name
			}
		}
		if locationURL == nil || *locationURL == "" {
			if snapURL := placeSnapshotMapURL(attachedPlace); snapURL != nil {
				locationURL = snapURL
			}
		}
	}

	baseInput := repo.CreateEventInput{
		ParokiID:           p.ParokiID,
		OrgID:              orgID,
		CreatedBy:          p.UserID,
		Title:              title,
		Jenis:              jenis,
		Description:        trimOptString(req.Description),
		Note:               trimOptString(req.Note),
		Location:           location,
		LocationURL:        locationURL,
		PlaceID:            placeID,
		CoverURL:           coverURL,
		CoverS3Key:         coverS3Key,
		Attachments:        attachments,
		StartAt:            startAt,
		EndAt:              endAt,
		Scope:              scope,
		CheckinEnabled:     checkinEnabled,
		RequireApproval:    requireApproval,
		MaxCapacity:        maxCapacity,
		VenueSecretVersion: 1,
		RsvpEnabled:        rsvpEnabled,
		RsvpDeadline:       rsvpDeadline,
		SetlistID:          req.SetlistID,
	}

	if req.Recurrence == nil {
		if shouldHaveShareToken(scope, checkinEnabled) {
			tok, err := generateShareToken()
			if err != nil {
				return domain.EventResponse{}, err
			}
			baseInput.ShareToken = &tok
		}
		created, err := s.repo.CreateEvent(ctx, baseInput)
		if err != nil {
			return domain.EventResponse{}, err
		}
		s.notifyEventCreated(ctx, p.UserID, created)
		res := s.toEventResponse(created, info, myRole, true, true, canRsvp, time.Now().UTC())
		res.SetlistTitle = setlistTitle
		if attachedPlace != nil {
			res.Place = toEventPlaceSummary(attachedPlace)
		}
		return res, nil
	}

	loc := s.ResolveParokiLocation(ctx, p.ParokiID)
	inputs, err := expandRecurrenceInputs(baseInput, *req.Recurrence, loc)
	if err != nil {
		return domain.EventResponse{}, err
	}
	if shouldHaveShareToken(scope, checkinEnabled) {
		for i := range inputs {
			tok, err := generateShareToken()
			if err != nil {
				return domain.EventResponse{}, err
			}
			inputs[i].ShareToken = &tok
		}
	}
	createdRows, err := s.repo.CreateEventsBulk(ctx, inputs)
	if err != nil {
		return domain.EventResponse{}, err
	}
	s.notifyEventCreated(ctx, p.UserID, createdRows[0])

	res := s.toEventResponse(createdRows[0], info, myRole, true, true, canRsvp, time.Now().UTC())
	res.SetlistTitle = setlistTitle
	if attachedPlace != nil {
		res.Place = toEventPlaceSummary(attachedPlace)
	}
	return res, nil
}

// UpdateEvent updates an existing Event in the active paroki.
func (s *Service) UpdateEvent(ctx context.Context, p authx.Principal, eventID uuid.UUID, req domain.UpdateEventRequest) (domain.EventResponse, error) {
	existing, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.EventResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.EventResponse{}, err
	}

	var myRole *string
	if existing.OrgID != nil {
		isAdm, err := s.isOrgAdmin(ctx, p, *existing.OrgID)
		if err != nil {
			return domain.EventResponse{}, err
		}
		if !isAdm {
			return domain.EventResponse{}, domain.ErrForbidden
		}
		adminRole := "admin"
		myRole = &adminRole
	} else {
		isAdm, err := s.isParokiAdmin(ctx, p)
		if err != nil {
			return domain.EventResponse{}, err
		}
		if !isAdm {
			isLiturgiAdm, err := s.isLiturgiAdmin(ctx, p)
			if err != nil {
				return domain.EventResponse{}, err
			}
			allowed := isLiturgiAdm && isMisaJenis(existing.Jenis) && (req.Jenis == nil || isMisaJenis(req.Jenis))
			if !allowed && isMisaJenis(existing.Jenis) && isSetlistOnlyUpdate(req) && s.musicLeaderChecker != nil {
				allowed, err = s.musicLeaderChecker(ctx, p)
				if err != nil {
					return domain.EventResponse{}, err
				}
			}
			if !allowed {
				return domain.EventResponse{}, domain.ErrForbidden
			}
		}
		if existing.OrgID == nil && req.Scope != nil && *req.Scope == string(event.ScopeOrganisasi) {
			return domain.EventResponse{}, domain.ValidationError("scope", "ORG_REQUIRED_FOR_ORGANISASI_SCOPE", "Parish-level events cannot use organisasi scope.")
		}
	}

	if req.PlaceID != nil && req.ClearPlaceID != nil && *req.ClearPlaceID {
		return domain.EventResponse{}, domain.ValidationError("placeId", "CONFLICTING_PLACE_UPDATE", "Cannot specify both placeId and clearPlaceId.")
	}
	if req.MaxCapacity != nil && req.ClearMaxCapacity != nil && *req.ClearMaxCapacity {
		return domain.EventResponse{}, domain.ValidationError("maxCapacity", "CONFLICTING_CAPACITY_UPDATE", "Cannot specify both maxCapacity and clearMaxCapacity.")
	}
	if req.MaxCapacity != nil && *req.MaxCapacity < 1 {
		return domain.EventResponse{}, domain.ValidationError("maxCapacity", "MIN", "Max capacity must be at least 1.")
	}

	in := repo.UpdateEventInput{
		Description:     trimOptString(req.Description),
		Location:        trimOptString(req.Location),
		CheckinEnabled:  req.CheckinEnabled,
		RequireApproval: req.RequireApproval,
		RsvpEnabled:     req.RsvpEnabled,
	}
	if req.ClearMaxCapacity != nil && *req.ClearMaxCapacity {
		in.ClearMaxCapacity = true
	} else if req.MaxCapacity != nil {
		in.MaxCapacity = req.MaxCapacity
	}
	if req.ClearNote != nil && *req.ClearNote {
		in.ClearNote = true
	} else if req.Note != nil {
		in.Note = trimOptString(req.Note)
	}
	if req.ClearLocationUrl != nil && *req.ClearLocationUrl {
		in.ClearLocationURL = true
	} else if req.LocationURL != nil {
		locURL, err := validateHTTPURL("locationUrl", req.LocationURL)
		if err != nil {
			return domain.EventResponse{}, err
		}
		in.LocationURL = locURL
	}
	if req.ClearCover != nil && *req.ClearCover {
		in.ClearCover = true
	} else {
		if req.CoverURL != nil {
			covURL, err := validateHTTPURL("coverUrl", req.CoverURL)
			if err != nil {
				return domain.EventResponse{}, err
			}
			in.CoverURL = covURL
		}
		if req.CoverS3Key != nil {
			coverS3Key, err := validateEventS3Key("coverS3Key", p.ParokiID, req.CoverS3Key)
			if err != nil {
				return domain.EventResponse{}, err
			}
			in.CoverS3Key = coverS3Key
		}
	}
	if req.Attachments != nil {
		atts, err := validateAndConvertAttachments(p.ParokiID, *req.Attachments)
		if err != nil {
			return domain.EventResponse{}, err
		}
		in.Attachments = atts
		in.SetAttachments = true
	}
	if req.Jenis != nil {
		jenis, clearJenis, err := s.resolveEventJenis(ctx, p.ParokiID, req.Jenis)
		if err != nil {
			return domain.EventResponse{}, err
		}
		in.Jenis = jenis
		in.ClearJenis = clearJenis
	}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return domain.EventResponse{}, domain.ValidationError("title", "REQUIRED", "Event title cannot be empty.")
		}
		in.Title = &title
	}
	if req.Scope != nil {
		sc := event.Scope(*req.Scope)
		in.Scope = &sc
	}
	if req.Status != nil {
		st := event.Status(*req.Status)
		in.Status = &st
	}

	effStart := existing.StartAt.UTC()
	if req.StartAt != nil {
		t := req.StartAt.UTC()
		effStart = t
		in.StartAt = &t
	}
	effEnd := existing.EndAt.UTC()
	if req.EndAt != nil {
		t := req.EndAt.UTC()
		effEnd = t
		in.EndAt = &t
	}
	effDeadline := existing.RsvpDeadline
	if req.ClearRsvpDeadline != nil && *req.ClearRsvpDeadline {
		in.ClearRsvpDeadline = true
		effDeadline = nil
	} else if req.RsvpDeadline != nil {
		t := req.RsvpDeadline.UTC()
		in.RsvpDeadline = &t
		effDeadline = &t
	}

	if req.ClearSetlistID != nil && *req.ClearSetlistID {
		in.ClearSetlistID = true
	} else if req.SetlistID != nil {
		if _, err := s.validateSetlistID(ctx, p.ParokiID, req.SetlistID); err != nil {
			return domain.EventResponse{}, err
		}
		in.SetlistID = req.SetlistID
	}

	if err := validateTimeRange(effStart, effEnd, effDeadline); err != nil {
		return domain.EventResponse{}, err
	}

	applyTo, err := normalizeApplyTo(req.ApplyTo)
	if err != nil {
		return domain.EventResponse{}, err
	}

	effScope := existing.Scope
	if in.Scope != nil {
		effScope = *in.Scope
	}
	effCheckinEnabled := existing.CheckinEnabled
	if in.CheckinEnabled != nil {
		effCheckinEnabled = *in.CheckinEnabled
	}

	clearPlaceID := req.ClearPlaceID != nil && *req.ClearPlaceID
	var attachedPlace *PlaceInfo
	if clearPlaceID {
		in.ClearPlaceID = true
	} else if req.PlaceID != nil && *req.PlaceID != uuid.Nil {
		samePlace := existing.PlaceID != nil && *existing.PlaceID == *req.PlaceID
		attachedPlace, err = s.validateEventPlace(ctx, p, *req.PlaceID, existing.OrgID, effScope, samePlace)
		if err != nil {
			return domain.EventResponse{}, err
		}
		pid := *req.PlaceID
		in.PlaceID = &pid
	}

	var updated *ent.Event
	var notifyPairs []seriesUpdatePair
	if applyTo == "future" && existing.SeriesID != nil {
		updated, notifyPairs, err = s.updateFutureSeries(ctx, p, existing, req, in, effStart, effEnd, effDeadline, attachedPlace)
		if err != nil {
			return domain.EventResponse{}, err
		}
	} else {
		if existing.ShareToken == nil && shouldHaveShareToken(effScope, effCheckinEnabled) {
			tok, err := generateShareToken()
			if err != nil {
				return domain.EventResponse{}, err
			}
			in.ShareToken = &tok
		}
		if !clearPlaceID && in.PlaceID == nil && effScope != event.ScopeOrganisasi && existing.PlaceID != nil && *existing.PlaceID != uuid.Nil {
			if err := s.validateExistingPlaceForPublicVisibility(ctx, p, *existing.PlaceID); err != nil {
				return domain.EventResponse{}, err
			}
		}
		if attachedPlace != nil && (existing.PlaceID == nil || *existing.PlaceID != attachedPlace.ID) {
			applyPlaceSnapshotToUpdate(req, &in, attachedPlace)
		}
		if existing.SeriesID != nil && (req.StartAt != nil || req.EndAt != nil) {
			err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
				if err := txRepo.AcquireSeriesLock(ctx, *existing.SeriesID); err != nil {
					return err
				}
				var uerr error
				updated, uerr = txRepo.UpdateEvent(ctx, eventID, in)
				return uerr
			})
		} else {
			updated, err = s.repo.UpdateEvent(ctx, eventID, in)
		}
		if err != nil {
			return domain.EventResponse{}, err
		}
		notifyPairs = []seriesUpdatePair{{existing: existing, updated: updated}}
	}
	for _, pair := range notifyPairs {
		s.notifyEventCancelled(ctx, pair.existing, pair.updated)
		s.notifyEventUpdated(ctx, pair.existing, pair.updated)
	}

	var info OrgInfo
	if updated.OrgID != nil {
		fetched, err := s.orgs.GetOrganization(ctx, p.ParokiID, *updated.OrgID)
		if err != nil {
			return domain.EventResponse{}, err
		}
		info = *fetched
	}

	res := s.toEventResponse(updated, info, myRole, true, true, true, time.Now().UTC())
	s.populateSetlistTitle(ctx, p.ParokiID, &res)
	if err := s.populateEventPlace(ctx, p, &res); err != nil {
		return domain.EventResponse{}, err
	}
	return res, nil
}

func (s *Service) canManageEvent(ctx context.Context, p authx.Principal, existing *ent.Event) (*string, error) {
	if existing.OrgID != nil {
		isAdm, err := s.isOrgAdmin(ctx, p, *existing.OrgID)
		if err != nil {
			return nil, err
		}
		if !isAdm {
			return nil, domain.ErrForbidden
		}
		adminRole := "admin"
		return &adminRole, nil
	}
	isAdm, err := s.isParokiAdmin(ctx, p)
	if err != nil {
		return nil, err
	}
	if !isAdm && isMisaJenis(existing.Jenis) {
		isAdm, err = s.isLiturgiAdmin(ctx, p)
		if err != nil {
			return nil, err
		}
	}
	if !isAdm {
		return nil, domain.ErrForbidden
	}
	return nil, nil
}

// DeleteEvent soft-deletes an Event (or future series occurrences when applyTo == "future") in the active paroki.
func (s *Service) DeleteEvent(ctx context.Context, p authx.Principal, eventID uuid.UUID, applyTo string) error {
	normalizedApplyTo, err := normalizeApplyTo(applyTo)
	if err != nil {
		return err
	}
	existing, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.ErrEventNotFound
	}
	if err != nil {
		return err
	}

	if _, err := s.canManageEvent(ctx, p, existing); err != nil {
		return err
	}

	now := time.Now().UTC()
	if normalizedApplyTo == "future" && existing.SeriesID != nil {
		return s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
			return txRepo.SoftDeleteFutureSeriesEvents(ctx, p.ParokiID, *existing.SeriesID, existing.StartAt, now)
		})
	}
	if existing.SeriesID != nil {
		return s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
			return txRepo.SoftDeleteEvent(ctx, p.ParokiID, eventID, existing.SeriesID, now)
		})
	}
	return s.repo.SoftDeleteEvent(ctx, p.ParokiID, eventID, nil, now)
}

func (s *Service) resolveMyOrgRole(ctx context.Context, userID, orgID uuid.UUID, memberOrgIDs []uuid.UUID) (*string, error) {
	isMem := false
	for _, id := range memberOrgIDs {
		if id == orgID {
			isMem = true
			break
		}
	}
	if !isMem {
		return nil, nil
	}
	isAdm, err := s.orgs.IsAdmin(ctx, orgID, userID)
	if err != nil {
		return nil, err
	}
	role := "member"
	if isAdm {
		role = "admin"
	}
	return &role, nil
}

func (s *Service) resolveMemberRole(ctx context.Context, userID, orgID uuid.UUID) (*string, error) {
	isAdm, err := s.orgs.IsAdmin(ctx, orgID, userID)
	if err != nil {
		return nil, err
	}
	if isAdm {
		role := "admin"
		return &role, nil
	}
	isMem, err := s.orgs.IsMember(ctx, orgID, userID)
	if err != nil {
		return nil, err
	}
	if isMem {
		role := "member"
		return &role, nil
	}
	return nil, nil
}

func (s *Service) toEventResponse(row *ent.Event, info OrgInfo, myRole *string, canManage, canScanCheckin, canRsvp bool, now time.Time) domain.EventResponse {
	cutoff := row.StartAt.UTC().Add(s.cfg.RSVPGracePeriod)
	if row.RsvpDeadline != nil {
		cutoff = row.RsvpDeadline.UTC()
	}
	rsvpOpen := row.Status != event.StatusCancelled && row.RsvpEnabled && !now.After(cutoff)

	var deadline *time.Time
	if row.RsvpDeadline != nil {
		t := row.RsvpDeadline.UTC()
		deadline = &t
	}

	var createdBy uuid.UUID
	if row.CreatedBy != nil {
		createdBy = *row.CreatedBy
	}

	var recurrenceFreq *string
	if row.RecurrenceFreq != nil {
		v := string(*row.RecurrenceFreq)
		recurrenceFreq = &v
	}
	var recurrenceUntil *time.Time
	if row.RecurrenceUntil != nil {
		t := row.RecurrenceUntil.UTC()
		recurrenceUntil = &t
	}

	s3Client := s.getS3Client()
	coverURL := row.CoverURL
	if row.CoverS3Key != nil && *row.CoverS3Key != "" && s3Client != nil {
		if v, _, err := s3Client.ResolveURLs(*row.CoverS3Key, time.Hour); err == nil {
			coverURL = &v
		}
	}

	var attachments []domain.EventAttachment
	if len(row.Attachments) > 0 {
		attachments = make([]domain.EventAttachment, 0, len(row.Attachments))
		for _, a := range row.Attachments {
			viewURL := a.ViewURL
			downloadURL := a.DownloadURL
			if a.S3Key != "" && s3Client != nil {
				if v, d, err := s3Client.ResolveURLs(a.S3Key, time.Hour); err == nil {
					viewURL = v
					downloadURL = d
				}
			}
			attachments = append(attachments, domain.EventAttachment{
				Type:        a.Type,
				Title:       a.Title,
				S3Key:       a.S3Key,
				ViewURL:     viewURL,
				DownloadURL: downloadURL,
				MimeType:    a.MimeType,
				SizeBytes:   a.SizeBytes,
			})
		}
	}

	var shareToken *string
	if shouldHaveShareToken(row.Scope, row.CheckinEnabled) {
		shareToken = row.ShareToken
	}

	return domain.EventResponse{
		ID:                    row.ID,
		ParokiID:              row.ParokiID,
		OrgID:                 row.OrgID,
		OrgCode:               info.Code,
		OrgName:               info.Name,
		OrgJenis:              info.Jenis,
		CreatedBy:             createdBy,
		Title:                 row.Title,
		Jenis:                 row.Jenis,
		Description:           row.Description,
		Note:                  row.Note,
		Location:              row.Location,
		LocationURL:           row.LocationURL,
		PlaceID:               row.PlaceID,
		CoverURL:              coverURL,
		CoverS3Key:            row.CoverS3Key,
		Attachments:           attachments,
		StartAt:               row.StartAt.UTC(),
		EndAt:                 row.EndAt.UTC(),
		Scope:                 string(row.Scope),
		CheckinEnabled:        row.CheckinEnabled,
		RequireApproval:       row.RequireApproval,
		MaxCapacity:           row.MaxCapacity,
		ShareToken:            shareToken,
		RsvpEnabled:           row.RsvpEnabled,
		RsvpDeadline:          deadline,
		Status:                string(row.Status),
		SeriesID:              row.SeriesID,
		RecurrenceFreq:        recurrenceFreq,
		RecurrenceInterval:    row.RecurrenceInterval,
		RecurrenceByWeekday:   row.RecurrenceByWeekday,
		RecurrenceWeekOfMonth: row.RecurrenceWeekOfMonth,
		RecurrenceUntil:       recurrenceUntil,
		SeriesIndex:           row.SeriesIndex,
		SeriesCount:           row.SeriesCount,
		SetlistID:             row.SetlistID,
		RsvpOpen:              rsvpOpen,
		CanManage:             canManage,
		CanScanCheckin:        canScanCheckin,
		CanRsvp:               canRsvp,
		MyOrgRole:             myRole,
		CreatedAt:             row.CreatedAt,
		UpdatedAt:             row.UpdatedAt,
	}
}

func (s *Service) resolveEventJenis(ctx context.Context, parokiID uuid.UUID, raw *string) (*string, bool, error) {
	if raw == nil {
		return nil, false, nil
	}
	code := strings.ToLower(strings.TrimSpace(*raw))
	if code == "" {
		return nil, true, nil
	}
	if !eventTypeCodeRe.MatchString(code) {
		return nil, false, domain.ValidationError("jenis", "INVALID_EVENT_TYPE", "Invalid event type.")
	}
	if _, ok := defaultEventTypes[code]; ok {
		return &code, false, nil
	}
	if s.parokis != nil {
		active, err := s.parokis.HasActiveLookup(ctx, parokiID, "event_type", code)
		if err != nil {
			return nil, false, err
		}
		if active {
			return &code, false, nil
		}
	}
	return nil, false, domain.ValidationError("jenis", "INVALID_EVENT_TYPE", "Invalid event type.")
}

func validateTimeRange(startAt, endAt time.Time, rsvpDeadline *time.Time) error {
	if !endAt.After(startAt) {
		return domain.ErrInvalidTimeRange
	}
	if rsvpDeadline != nil && rsvpDeadline.After(endAt) {
		return domain.ErrInvalidTimeRange
	}
	return nil
}

func trimOptString(val *string) *string {
	if val == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*val)
	return &trimmed
}

func isMisaJenis(jenis *string) bool {
	return jenis != nil && strings.EqualFold(strings.TrimSpace(*jenis), "misa")
}

func normalizeApplyTo(raw string) (string, error) {
	applyTo := strings.ToLower(strings.TrimSpace(raw))
	if applyTo == "" {
		return "single", nil
	}
	if applyTo != "single" && applyTo != "future" {
		return "", domain.ValidationError("applyTo", "INVALID_APPLY_TO", "applyTo must be 'single' or 'future'.")
	}
	return applyTo, nil
}

var canonicalWeekdays = [7]string{"MO", "TU", "WE", "TH", "FR", "SA", "SU"}

func weekdayIndexFromCode(code string) (int, bool) {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "MO":
		return 0, true
	case "TU":
		return 1, true
	case "WE":
		return 2, true
	case "TH":
		return 3, true
	case "FR":
		return 4, true
	case "SA":
		return 5, true
	case "SU":
		return 6, true
	default:
		return 0, false
	}
}

func weekdayFromIndex(idx int) time.Weekday {
	if idx == 6 {
		return time.Sunday
	}
	return time.Weekday(idx + 1)
}

func indexFromWeekday(wd time.Weekday) int {
	return (int(wd) + 6) % 7
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func normalizeAndValidateWeekdays(raw []string, field string) ([]string, error) {
	var seen [7]bool
	for _, item := range raw {
		idx, ok := weekdayIndexFromCode(item)
		if !ok {
			return nil, domain.ValidationError(field, "INVALID_RECURRENCE_WEEKDAY", "Weekday codes must be MO, TU, WE, TH, FR, SA, or SU.")
		}
		seen[idx] = true
	}
	out := make([]string, 0, len(raw))
	for i, ok := range seen {
		if ok {
			out = append(out, canonicalWeekdays[i])
		}
	}
	return out, nil
}

type recurrenceParams struct {
	Freq             event.RecurrenceFreq
	Interval         int
	ByWeekday        []string
	WeekOfMonth      *int
	AnchorStartLocal time.Time
	TimeSourceLocal  time.Time
	WatermarkLocal   *time.Time
	NowLocal         *time.Time
	Count            *int
	UntilLocal       *time.Time
	UntilField       string
	IsExtend         bool
}

func localDateKey(t time.Time) int {
	return t.Year()*10000 + int(t.Month())*100 + t.Day()
}

func generateRecurrenceDates(params recurrenceParams, loc *time.Location) ([]time.Time, error) {
	if loc == nil {
		loc = time.UTC
	}
	anchor := params.AnchorStartLocal
	hour, minute, sec := params.TimeSourceLocal.Clock()
	nsec := params.TimeSourceLocal.Nanosecond()

	var jumpRef *time.Time
	if params.IsExtend {
		if params.WatermarkLocal != nil && params.NowLocal != nil {
			if params.NowLocal.After(*params.WatermarkLocal) {
				jumpRef = params.NowLocal
			} else {
				jumpRef = params.WatermarkLocal
			}
		} else if params.WatermarkLocal != nil {
			jumpRef = params.WatermarkLocal
		} else if params.NowLocal != nil {
			jumpRef = params.NowLocal
		}
	}

	matchesThreshold := func(cand time.Time) bool {
		if params.IsExtend {
			if params.WatermarkLocal != nil && localDateKey(cand) <= localDateKey(*params.WatermarkLocal) {
				return false
			}
			if params.NowLocal != nil && !cand.After(*params.NowLocal) {
				return false
			}
			return true
		}
		return !cand.Before(anchor)
	}

	var dates []time.Time
	appendCand := func(cand time.Time) (done bool, err error) {
		if !matchesThreshold(cand) {
			return false, nil
		}
		if params.UntilLocal != nil && cand.After(*params.UntilLocal) {
			return true, nil
		}
		if params.Count == nil && len(dates) >= domain.MaxRecurrenceOccurrences {
			field := params.UntilField
			if field == "" {
				field = "recurrence.until"
			}
			return false, domain.ValidationError(field, "RECURRENCE_LIMIT_EXCEEDED", "Recurrence cannot exceed 52 occurrences.")
		}
		dates = append(dates, cand)
		if params.Count != nil && len(dates) >= *params.Count {
			return true, nil
		}
		return false, nil
	}

	switch params.Freq {
	case event.RecurrenceFreqDaily:
		k := 0
		if jumpRef != nil {
			thresh := *jumpRef
			anchorDayUTC := time.Date(anchor.Year(), anchor.Month(), anchor.Day(), 0, 0, 0, 0, time.UTC)
			threshDayUTC := time.Date(thresh.Year(), thresh.Month(), thresh.Day(), 0, 0, 0, 0, time.UTC)
			if daysDiff := int(threshDayUTC.Sub(anchorDayUTC) / (24 * time.Hour)); daysDiff > 0 {
				k = daysDiff / params.Interval
			}
		}
		for ; ; k++ {
			cand := time.Date(anchor.Year(), anchor.Month(), anchor.Day()+k*params.Interval, hour, minute, sec, nsec, loc)
			done, err := appendCand(cand)
			if err != nil {
				return nil, err
			}
			if done {
				return dates, nil
			}
		}

	case event.RecurrenceFreqWeekly:
		wdOffsets := make([]int, 0, len(params.ByWeekday))
		for _, code := range params.ByWeekday {
			if idx, ok := weekdayIndexFromCode(code); ok {
				wdOffsets = append(wdOffsets, idx)
			}
		}
		if len(wdOffsets) == 0 {
			wdOffsets = []int{indexFromWeekday(anchor.Weekday())}
		}
		anchorOffset := indexFromWeekday(anchor.Weekday())
		anchorMondayUTC := time.Date(anchor.Year(), anchor.Month(), anchor.Day()-anchorOffset, 0, 0, 0, 0, time.UTC)
		ay, am, ad := anchorMondayUTC.Date()

		k := 0
		if jumpRef != nil {
			thresh := *jumpRef
			threshOffset := indexFromWeekday(thresh.Weekday())
			threshMondayUTC := time.Date(thresh.Year(), thresh.Month(), thresh.Day()-threshOffset, 0, 0, 0, 0, time.UTC)
			if weeksDiff := int(threshMondayUTC.Sub(anchorMondayUTC) / (7 * 24 * time.Hour)); weeksDiff > 0 {
				k = weeksDiff / params.Interval
			}
		}
		for ; ; k++ {
			for _, off := range wdOffsets {
				cand := time.Date(ay, am, ad+k*7*params.Interval+off, hour, minute, sec, nsec, loc)
				done, err := appendCand(cand)
				if err != nil {
					return nil, err
				}
				if done {
					return dates, nil
				}
			}
		}

	case event.RecurrenceFreqMonthly:
		anchorTotalMonths := anchor.Year()*12 + int(anchor.Month()) - 1
		baseDay := anchor.Day()
		k := 0
		if jumpRef != nil {
			thresh := *jumpRef
			threshTotalMonths := thresh.Year()*12 + int(thresh.Month()) - 1
			if monthsDiff := threshTotalMonths - anchorTotalMonths; monthsDiff > 0 {
				k = monthsDiff / params.Interval
			}
		}
		for ; ; k++ {
			targetTotalMonths := anchorTotalMonths + k*params.Interval
			targetYear := targetTotalMonths / 12
			targetMonth := time.Month(targetTotalMonths%12 + 1)
			var day int
			if params.WeekOfMonth != nil {
				idx, _ := weekdayIndexFromCode(params.ByWeekday[0])
				targetWD := weekdayFromIndex(idx)
				if *params.WeekOfMonth > 0 {
					firstWD := time.Date(targetYear, targetMonth, 1, 0, 0, 0, 0, time.UTC).Weekday()
					delta := (int(targetWD) - int(firstWD) + 7) % 7
					day = 1 + delta + (*params.WeekOfMonth-1)*7
				} else {
					lastDay := daysInMonth(targetYear, targetMonth)
					lastWD := time.Date(targetYear, targetMonth, lastDay, 0, 0, 0, 0, time.UTC).Weekday()
					delta := (int(lastWD) - int(targetWD) + 7) % 7
					day = lastDay - delta
				}
			} else {
				lastDay := daysInMonth(targetYear, targetMonth)
				day = min(baseDay, lastDay)
			}
			cand := time.Date(targetYear, targetMonth, day, hour, minute, sec, nsec, loc)
			done, err := appendCand(cand)
			if err != nil {
				return nil, err
			}
			if done {
				return dates, nil
			}
		}
	}
	return dates, nil
}

func expandRecurrenceInputs(base repo.CreateEventInput, rec domain.EventRecurrenceInput, loc *time.Location) ([]repo.CreateEventInput, error) {
	freq := event.RecurrenceFreq(strings.ToLower(strings.TrimSpace(rec.Freq)))
	switch freq {
	case event.RecurrenceFreqDaily, event.RecurrenceFreqWeekly, event.RecurrenceFreqMonthly:
	default:
		return nil, domain.ValidationError("recurrence.freq", "INVALID_RECURRENCE_FREQ", "Recurrence frequency must be daily, weekly, or monthly.")
	}

	interval := rec.Interval
	if interval == 0 {
		interval = 1
	}
	if interval < 1 || interval > 12 {
		return nil, domain.ValidationError("recurrence.interval", "INVALID_RECURRENCE_INTERVAL", "Recurrence interval must be between 1 and 12.")
	}

	if (rec.Count == nil && rec.Until == nil) || (rec.Count != nil && rec.Until != nil) {
		return nil, domain.ValidationError("recurrence", "INVALID_RECURRENCE_END", "Specify either count or until for recurrence.")
	}
	if rec.Count != nil && (*rec.Count < 2 || *rec.Count > domain.MaxRecurrenceOccurrences) {
		return nil, domain.ValidationError("recurrence.count", "INVALID_RECURRENCE_COUNT", "Recurrence count must be between 2 and 52.")
	}

	var byWeekday []string
	var weekOfMonth *int
	switch freq {
	case event.RecurrenceFreqDaily:
		if len(rec.ByWeekday) > 0 {
			return nil, domain.ValidationError("recurrence.byWeekday", "INVALID_RECURRENCE_RULE", "Daily recurrence cannot specify byWeekday.")
		}
		if rec.WeekOfMonth != nil {
			return nil, domain.ValidationError("recurrence.weekOfMonth", "INVALID_RECURRENCE_RULE", "Daily recurrence cannot specify weekOfMonth.")
		}
	case event.RecurrenceFreqWeekly:
		if rec.WeekOfMonth != nil {
			return nil, domain.ValidationError("recurrence.weekOfMonth", "INVALID_RECURRENCE_RULE", "Weekly recurrence cannot specify weekOfMonth.")
		}
		if len(rec.ByWeekday) > 0 {
			var err error
			byWeekday, err = normalizeAndValidateWeekdays(rec.ByWeekday, "recurrence.byWeekday")
			if err != nil {
				return nil, err
			}
		}
	case event.RecurrenceFreqMonthly:
		if rec.WeekOfMonth != nil {
			w := *rec.WeekOfMonth
			if (w < 1 || w > 4) && w != -1 {
				return nil, domain.ValidationError("recurrence.weekOfMonth", "INVALID_RECURRENCE_WEEK_OF_MONTH", "weekOfMonth must be between 1 and 4, or -1.")
			}
			weekOfMonth = &w
			var err error
			byWeekday, err = normalizeAndValidateWeekdays(rec.ByWeekday, "recurrence.byWeekday")
			if err != nil {
				return nil, err
			}
			if len(byWeekday) != 1 {
				return nil, domain.ValidationError("recurrence.byWeekday", "INVALID_RECURRENCE_WEEKDAY", "Monthly nth-weekday recurrence requires exactly one weekday.")
			}
		} else if len(rec.ByWeekday) > 0 {
			return nil, domain.ValidationError("recurrence.byWeekday", "INVALID_RECURRENCE_RULE", "Monthly day-of-month recurrence cannot specify byWeekday.")
		}
	}

	if loc == nil {
		loc = time.UTC
	}
	baseStartLocal := base.StartAt.In(loc)
	duration := base.EndAt.Sub(base.StartAt)
	var rsvpOffset *time.Duration
	if base.RsvpDeadline != nil {
		off := base.RsvpDeadline.Sub(base.StartAt)
		rsvpOffset = &off
	}

	var untilUTC *time.Time
	var untilLocal *time.Time
	if rec.Until != nil {
		u := rec.Until.UTC()
		untilUTC = &u
		ul := u.In(loc)
		untilLocal = &ul
	}

	starts, err := generateRecurrenceDates(recurrenceParams{
		Freq:             freq,
		Interval:         interval,
		ByWeekday:        byWeekday,
		WeekOfMonth:      weekOfMonth,
		AnchorStartLocal: baseStartLocal,
		TimeSourceLocal:  baseStartLocal,
		Count:            rec.Count,
		UntilLocal:       untilLocal,
		UntilField:       "recurrence.until",
	}, loc)
	if err != nil {
		return nil, err
	}
	if rec.Until != nil && len(starts) < 2 {
		return nil, domain.ValidationError("recurrence.until", "INVALID_RECURRENCE_RANGE", "Recurrence must produce at least 2 occurrences.")
	}

	seriesID := uuid.New()
	total := len(starts)
	inputs := make([]repo.CreateEventInput, 0, total)
	for i, occStartLocal := range starts {
		idx := i + 1
		in := base
		in.StartAt = occStartLocal.UTC()
		in.EndAt = occStartLocal.Add(duration).UTC()
		if rsvpOffset != nil {
			d := occStartLocal.Add(*rsvpOffset).UTC()
			in.RsvpDeadline = &d
		}
		in.SeriesID = &seriesID
		in.RecurrenceFreq = &freq
		in.RecurrenceInterval = &interval
		in.RecurrenceByWeekday = byWeekday
		in.RecurrenceWeekOfMonth = weekOfMonth
		in.RecurrenceUntil = untilUTC
		in.SeriesIndex = &idx
		in.SeriesCount = &total
		inputs = append(inputs, in)
	}
	return inputs, nil
}

// ExtendEventSeries appends new occurrences to an existing recurring event series.
func (s *Service) ExtendEventSeries(ctx context.Context, p authx.Principal, eventID uuid.UUID, req domain.ExtendEventSeriesRequest) (domain.ExtendEventSeriesResponse, error) {
	if (req.Count == nil && req.Until == nil) || (req.Count != nil && req.Until != nil) {
		return domain.ExtendEventSeriesResponse{}, domain.ValidationError("count", "INVALID_RECURRENCE_END", "Specify either count or until.")
	}
	if req.Count != nil && (*req.Count < 1 || *req.Count > domain.MaxRecurrenceOccurrences) {
		return domain.ExtendEventSeriesResponse{}, domain.ValidationError("count", "INVALID_RECURRENCE_COUNT", "Extend count must be between 1 and 52.")
	}

	target, err := s.repo.FindEventInParoki(ctx, p.ParokiID, eventID)
	if ent.IsNotFound(err) {
		return domain.ExtendEventSeriesResponse{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.ExtendEventSeriesResponse{}, err
	}
	if _, err := s.canManageEvent(ctx, p, target); err != nil {
		return domain.ExtendEventSeriesResponse{}, err
	}
	if target.SeriesID == nil || target.RecurrenceFreq == nil {
		return domain.ExtendEventSeriesResponse{}, domain.ErrNotRecurring
	}

	seriesID := *target.SeriesID
	loc := s.ResolveParokiLocation(ctx, p.ParokiID)
	now := time.Now().UTC()

	var (
		createdRows []*ent.Event
		activeCount int
		template    *ent.Event
		myRole      *string
	)
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if err := txRepo.AcquireSeriesLock(ctx, seriesID); err != nil {
			return err
		}

		reTarget, err := txRepo.FindEventInParoki(ctx, p.ParokiID, eventID)
		if ent.IsNotFound(err) {
			return domain.ErrEventNotFound
		}
		if err != nil {
			return err
		}
		if _, err := s.canManageEvent(ctx, p, reTarget); err != nil {
			return err
		}
		if reTarget.SeriesID == nil || reTarget.RecurrenceFreq == nil {
			return domain.ErrNotRecurring
		}

		tmpl, err := txRepo.GetLatestActiveInSeries(ctx, p.ParokiID, seriesID)
		if ent.IsNotFound(err) {
			return domain.ErrNotRecurring
		}
		if err != nil {
			return err
		}
		template = tmpl
		myRole, err = s.canManageEvent(ctx, p, template)
		if err != nil {
			return err
		}

		curActive, futureActive, totalRows, err := txRepo.CountSeriesRows(ctx, p.ParokiID, seriesID, now)
		if err != nil {
			return err
		}
		if req.ExpectedSeriesCount != nil && curActive != *req.ExpectedSeriesCount {
			return domain.ErrSeriesChanged
		}

		aw, err := txRepo.GetSeriesAnchorAndWatermark(ctx, p.ParokiID, seriesID)
		if err != nil {
			return err
		}
		watermarkLocal := aw.MaxStartAt.In(loc)
		nowLocal := now.In(loc)

		interval := 1
		if template.RecurrenceInterval != nil && *template.RecurrenceInterval > 0 {
			interval = *template.RecurrenceInterval
		}

		var untilUTC *time.Time
		var untilLocal *time.Time
		boundField := "count"
		if req.Until != nil {
			u := req.Until.UTC()
			untilUTC = &u
			ul := u.In(loc)
			untilLocal = &ul
			boundField = "until"
		}

		starts, err := generateRecurrenceDates(recurrenceParams{
			Freq:             *template.RecurrenceFreq,
			Interval:         interval,
			ByWeekday:        template.RecurrenceByWeekday,
			WeekOfMonth:      template.RecurrenceWeekOfMonth,
			AnchorStartLocal: aw.Anchor.StartAt.In(loc),
			TimeSourceLocal:  template.StartAt.In(loc),
			WatermarkLocal:   &watermarkLocal,
			NowLocal:         &nowLocal,
			Count:            req.Count,
			UntilLocal:       untilLocal,
			UntilField:       "until",
			IsExtend:         true,
		}, loc)
		if err != nil {
			return err
		}
		if req.Until != nil && len(starts) < 1 {
			return domain.ValidationError("until", "INVALID_RECURRENCE_RANGE", "Extend until must produce at least 1 occurrence.")
		}

		added := len(starts)
		if futureActive+added > domain.MaxSeriesActiveRows {
			return domain.ValidationError(boundField, "RECURRENCE_LIMIT_EXCEEDED", "Series cannot exceed 260 future active occurrences.")
		}
		if totalRows+added > domain.MaxSeriesTotalRows {
			return domain.ValidationError(boundField, "RECURRENCE_LIMIT_EXCEEDED", "Series cannot exceed 1000 total occurrences.")
		}

		duration := template.EndAt.Sub(template.StartAt)
		var rsvpOffset *time.Duration
		if template.RsvpDeadline != nil {
			off := template.RsvpDeadline.Sub(template.StartAt)
			rsvpOffset = &off
		}

		inputs := make([]repo.CreateEventInput, 0, added)
		for i, occStartLocal := range starts {
			idx := aw.MaxSeriesIndex + i + 1
			in := repo.CreateEventInput{
				ParokiID:              p.ParokiID,
				OrgID:                 template.OrgID,
				CreatedBy:             p.UserID,
				Title:                 template.Title,
				Jenis:                 template.Jenis,
				Description:           template.Description,
				Location:              template.Location,
				LocationURL:           template.LocationURL,
				PlaceID:               template.PlaceID,
				CoverURL:              template.CoverURL,
				CoverS3Key:            template.CoverS3Key,
				Attachments:           template.Attachments,
				StartAt:               occStartLocal.UTC(),
				EndAt:                 occStartLocal.Add(duration).UTC(),
				Scope:                 template.Scope,
				CheckinEnabled:        template.CheckinEnabled,
				RequireApproval:       template.RequireApproval,
				MaxCapacity:           template.MaxCapacity,
				VenueSecretVersion:    1,
				RsvpEnabled:           template.RsvpEnabled,
				SeriesID:              &seriesID,
				RecurrenceFreq:        template.RecurrenceFreq,
				RecurrenceInterval:    &interval,
				RecurrenceByWeekday:   template.RecurrenceByWeekday,
				RecurrenceWeekOfMonth: template.RecurrenceWeekOfMonth,
				RecurrenceUntil:       untilUTC,
				SeriesIndex:           &idx,
			}
			if rsvpOffset != nil {
				d := occStartLocal.Add(*rsvpOffset).UTC()
				in.RsvpDeadline = &d
			}
			if shouldHaveShareToken(template.Scope, template.CheckinEnabled) {
				tok, err := generateShareToken()
				if err != nil {
					return err
				}
				in.ShareToken = &tok
			}
			inputs = append(inputs, in)
		}

		createdRows, activeCount, err = txRepo.ExtendSeriesTx(ctx, p.ParokiID, seriesID, inputs)
		return err
	})
	if err != nil {
		return domain.ExtendEventSeriesResponse{}, err
	}

	var info OrgInfo
	if template.OrgID != nil {
		fetched, err := s.orgs.GetOrganization(ctx, p.ParokiID, *template.OrgID)
		if err != nil {
			return domain.ExtendEventSeriesResponse{}, err
		}
		info = *fetched
	}

	events := make([]domain.EventResponse, 0, len(createdRows))
	for _, row := range createdRows {
		res := s.toEventResponse(row, info, myRole, true, true, true, now)
		if err := s.populateEventPlace(ctx, p, &res); err != nil {
			return domain.ExtendEventSeriesResponse{}, err
		}
		events = append(events, res)
	}
	return domain.ExtendEventSeriesResponse{
		SeriesID:    seriesID,
		AddedCount:  len(events),
		SeriesCount: activeCount,
		Events:      events,
	}, nil
}

type seriesUpdatePair struct {
	existing *ent.Event
	updated  *ent.Event
}

func (s *Service) updateFutureSeries(
	ctx context.Context,
	p authx.Principal,
	existing *ent.Event,
	req domain.UpdateEventRequest,
	baseIn repo.UpdateEventInput,
	effStart, effEnd time.Time,
	effDeadline *time.Time,
	attachedPlace *PlaceInfo,
) (*ent.Event, []seriesUpdatePair, error) {
	parokiID := p.ParokiID
	loc := s.ResolveParokiLocation(ctx, parokiID)
	timeChanged := req.StartAt != nil || req.EndAt != nil
	oldStartLocal := existing.StartAt.In(loc)
	newStartLocal := effStart.In(loc)
	oldTOD := wallClockOffset(oldStartLocal)
	newTOD := wallClockOffset(newStartLocal)
	todDelta := newTOD - oldTOD
	newDuration := effEnd.Sub(effStart)

	var deadlineOffset *time.Duration
	if req.RsvpDeadline != nil && (req.ClearRsvpDeadline == nil || !*req.ClearRsvpDeadline) {
		off := effDeadline.Sub(effStart)
		deadlineOffset = &off
	}

	sameLocalDay := func(a, b time.Time) bool {
		return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
	}

	var updatedTarget *ent.Event
	var pairs []seriesUpdatePair
	err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if err := txRepo.AcquireSeriesLock(ctx, *existing.SeriesID); err != nil {
			return err
		}
		futureRows, err := txRepo.ListFutureSeriesEvents(ctx, parokiID, *existing.SeriesID, existing.StartAt)
		if err != nil {
			return err
		}
		pairs = make([]seriesUpdatePair, 0, len(futureRows))
		for _, row := range futureRows {
			rowIn := baseIn
			if timeChanged {
				rowStartLocal := row.StartAt.In(loc)
				rowEndLocal := row.EndAt.In(loc)
				rowTOD := wallClockOffset(rowStartLocal)
				targetStartLocal := time.Date(rowStartLocal.Year(), rowStartLocal.Month(), rowStartLocal.Day(), 0, 0, 0, 0, loc).Add(rowTOD + todDelta)
				targetEndLocal := targetStartLocal.Add(newDuration)
				if !sameLocalDay(targetStartLocal, rowStartLocal) || !sameLocalDay(targetEndLocal, rowEndLocal) {
					return domain.ErrCrossesMidnight
				}
				rowStartUTC := targetStartLocal.UTC()
				rowEndUTC := targetEndLocal.UTC()
				rowIn.StartAt = &rowStartUTC
				rowIn.EndAt = &rowEndUTC

				if deadlineOffset != nil {
					d := rowStartUTC.Add(*deadlineOffset)
					rowIn.RsvpDeadline = &d
				} else if req.StartAt != nil && row.RsvpDeadline != nil && !rowIn.ClearRsvpDeadline {
					origOff := row.RsvpDeadline.Sub(row.StartAt)
					d := rowStartUTC.Add(origOff)
					rowIn.RsvpDeadline = &d
				}
			} else if deadlineOffset != nil {
				d := row.StartAt.UTC().Add(*deadlineOffset)
				rowIn.RsvpDeadline = &d
			}

			rowStartEff := row.StartAt.UTC()
			if rowIn.StartAt != nil {
				rowStartEff = *rowIn.StartAt
			}
			rowEndEff := row.EndAt.UTC()
			if rowIn.EndAt != nil {
				rowEndEff = *rowIn.EndAt
			}
			var rowDeadlineEff *time.Time
			if !rowIn.ClearRsvpDeadline {
				if rowIn.RsvpDeadline != nil {
					rowDeadlineEff = rowIn.RsvpDeadline
				} else {
					rowDeadlineEff = row.RsvpDeadline
				}
			}
			if err := validateTimeRange(rowStartEff, rowEndEff, rowDeadlineEff); err != nil {
				return err
			}

			rowEffScope := row.Scope
			if rowIn.Scope != nil {
				rowEffScope = *rowIn.Scope
			}
			rowEffCheckinEnabled := row.CheckinEnabled
			if rowIn.CheckinEnabled != nil {
				rowEffCheckinEnabled = *rowIn.CheckinEnabled
			}
			if row.ShareToken == nil && shouldHaveShareToken(rowEffScope, rowEffCheckinEnabled) {
				tok, err := generateShareToken()
				if err != nil {
					return err
				}
				rowIn.ShareToken = &tok
			}
			if !rowIn.ClearPlaceID && rowIn.PlaceID == nil && rowEffScope != event.ScopeOrganisasi && row.PlaceID != nil && *row.PlaceID != uuid.Nil {
				if err := s.validateExistingPlaceForPublicVisibility(ctx, p, *row.PlaceID); err != nil {
					return err
				}
			}
			if attachedPlace != nil && (row.PlaceID == nil || *row.PlaceID != attachedPlace.ID) {
				applyPlaceSnapshotToUpdate(req, &rowIn, attachedPlace)
			}

			updated, err := txRepo.UpdateEvent(ctx, row.ID, rowIn)
			if err != nil {
				return err
			}
			pairs = append(pairs, seriesUpdatePair{existing: row, updated: updated})
			if row.ID == existing.ID {
				updatedTarget = updated
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return updatedTarget, pairs, nil
}

func wallClockOffset(t time.Time) time.Duration {
	return time.Duration(t.Hour())*time.Hour +
		time.Duration(t.Minute())*time.Minute +
		time.Duration(t.Second())*time.Second +
		time.Duration(t.Nanosecond())
}

// IsSetlistInUse reports whether setlistID is referenced by any non-deleted upcoming/ongoing scheduled Event.
func (s *Service) IsSetlistInUse(ctx context.Context, parokiID, setlistID uuid.UUID) (bool, error) {
	return s.repo.IsSetlistInUse(ctx, parokiID, setlistID, time.Now().UTC())
}

func isSetlistOnlyUpdate(req domain.UpdateEventRequest) bool {
	hasSetlistMutation := req.SetlistID != nil || (req.ClearSetlistID != nil && *req.ClearSetlistID)
	if !hasSetlistMutation {
		return false
	}
	return req.Title == nil &&
		req.Jenis == nil &&
		req.Description == nil &&
		req.Note == nil &&
		req.ClearNote == nil &&
		req.Location == nil &&
		req.LocationURL == nil &&
		req.ClearLocationUrl == nil &&
		req.PlaceID == nil &&
		req.ClearPlaceID == nil &&
		req.CoverURL == nil &&
		req.CoverS3Key == nil &&
		req.ClearCover == nil &&
		req.Attachments == nil &&
		req.StartAt == nil &&
		req.EndAt == nil &&
		req.Scope == nil &&
		req.CheckinEnabled == nil &&
		req.RequireApproval == nil &&
		req.MaxCapacity == nil &&
		req.ClearMaxCapacity == nil &&
		req.RsvpEnabled == nil &&
		req.RsvpDeadline == nil &&
		req.ClearRsvpDeadline == nil &&
		req.Status == nil
}

func (s *Service) validateSetlistID(ctx context.Context, parokiID uuid.UUID, setlistID *uuid.UUID) (*string, error) {
	if setlistID == nil {
		return nil, nil
	}
	if *setlistID == uuid.Nil || s.setlistReader == nil {
		return nil, domain.ValidationError("setlistId", "NOT_FOUND", "Setlist not found.")
	}
	title, err := s.setlistReader(ctx, parokiID, *setlistID)
	if err != nil {
		return nil, domain.ValidationError("setlistId", "NOT_FOUND", "Setlist not found.")
	}
	return &title, nil
}

func (s *Service) populateSetlistTitle(ctx context.Context, parokiID uuid.UUID, ev *domain.EventResponse) {
	if ev == nil || ev.SetlistID == nil || *ev.SetlistID == uuid.Nil || s.setlistReader == nil {
		return
	}
	if title, err := s.setlistReader(ctx, parokiID, *ev.SetlistID); err == nil && title != "" {
		ev.SetlistTitle = &title
	}
}

func (s *Service) populateSetlistTitles(ctx context.Context, parokiID uuid.UUID, events []domain.EventResponse) {
	if len(events) == 0 || s.setlistReader == nil {
		return
	}
	cache := make(map[uuid.UUID]*string)
	for i := range events {
		id := events[i].SetlistID
		if id == nil || *id == uuid.Nil {
			continue
		}
		if titlePtr, ok := cache[*id]; ok {
			events[i].SetlistTitle = titlePtr
			continue
		}
		var titlePtr *string
		if title, err := s.setlistReader(ctx, parokiID, *id); err == nil && title != "" {
			t := title
			titlePtr = &t
		}
		cache[*id] = titlePtr
		events[i].SetlistTitle = titlePtr
	}
}

func (s *Service) validateEventPlace(
	ctx context.Context,
	p authx.Principal,
	placeID uuid.UUID,
	eventOrgID *uuid.UUID,
	scope event.Scope,
	includeDeleted bool,
) (*PlaceInfo, error) {
	if s.places == nil || placeID == uuid.Nil {
		return nil, domain.ValidationError("placeId", "NOT_FOUND", "Place not found.")
	}
	placeInfo, err := s.places.GetPlaceForEvent(ctx, p, placeID, includeDeleted)
	if err != nil {
		if isNotFound(err) {
			return nil, domain.ValidationError("placeId", "NOT_FOUND", "Place not found.")
		}
		if isForbidden(err) {
			return nil, domain.ErrForbidden
		}
		return nil, err
	}
	if placeInfo == nil {
		return nil, domain.ValidationError("placeId", "NOT_FOUND", "Place not found.")
	}
	if eventOrgID == nil {
		if placeInfo.OrgID != nil {
			return nil, domain.ValidationError("placeId", "PLACE_SCOPE_MISMATCH", "Parish-wide events can only attach parish-wide places.")
		}
	} else if placeInfo.OrgID != nil && *placeInfo.OrgID != *eventOrgID {
		return nil, domain.ValidationError("placeId", "PLACE_SCOPE_MISMATCH", "Organization events can only attach parish-wide places or places owned by the same organization.")
	}
	if scope != event.ScopeOrganisasi && placeInfo.Visibility == "private" {
		return nil, domain.ValidationError("placeId", "PRIVATE_PLACE_ON_PUBLIC_EVENT", "Public events cannot attach a private place.")
	}
	return placeInfo, nil
}

func (s *Service) validateExistingPlaceForPublicVisibility(ctx context.Context, p authx.Principal, placeID uuid.UUID) error {
	if s.places == nil || placeID == uuid.Nil {
		return nil
	}
	placeInfo, err := s.places.GetPlaceForEvent(ctx, p, placeID, true)
	if err != nil {
		if isNotFound(err) {
			return nil
		}
		if isForbidden(err) {
			return domain.ValidationError("scope", "PRIVATE_PLACE_ON_PUBLIC_EVENT", "Public events cannot attach a private place.")
		}
		return err
	}
	if placeInfo != nil && placeInfo.Visibility == "private" {
		return domain.ValidationError("scope", "PRIVATE_PLACE_ON_PUBLIC_EVENT", "Public events cannot attach a private place.")
	}
	return nil
}

func shouldHaveShareToken(scope event.Scope, checkinEnabled bool) bool {
	return scope == event.ScopeTerbuka || (scope == event.ScopeParoki && checkinEnabled)
}

func generateShareToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func (s *Service) isParokiMemberOrAdmin(ctx context.Context, p authx.Principal) (bool, error) {
	isAdm, err := s.isParokiAdmin(ctx, p)
	if err != nil {
		return false, err
	}
	if isAdm {
		return true, nil
	}
	isLit, err := s.isLiturgiAdmin(ctx, p)
	if err != nil {
		return false, err
	}
	if isLit {
		return true, nil
	}
	return s.repo.IsParokiTenantMember(ctx, p.ParokiID, p.UserID)
}

func (s *Service) populateEventPlace(ctx context.Context, p authx.Principal, ev *domain.EventResponse) error {
	if ev == nil || ev.PlaceID == nil || *ev.PlaceID == uuid.Nil || s.places == nil {
		return nil
	}
	placeInfo, err := s.places.GetPlaceForEvent(ctx, p, *ev.PlaceID, true)
	if err != nil {
		if isNotFound(err) || isForbidden(err) {
			return nil
		}
		return err
	}
	if placeInfo == nil {
		return nil
	}
	if placeInfo.Visibility == "private" {
		if placeInfo.OrgID == nil || s.orgs == nil {
			return nil
		}
		isMem, err := s.orgs.IsMember(ctx, *placeInfo.OrgID, p.UserID)
		if err != nil {
			return err
		}
		if !isMem {
			return nil
		}
	}
	ev.Place = toEventPlaceSummary(placeInfo)
	return nil
}

func applyPlaceSnapshotToUpdate(req domain.UpdateEventRequest, in *repo.UpdateEventInput, placeInfo *PlaceInfo) {
	if req.Location == nil {
		if name := strings.TrimSpace(placeInfo.Name); name != "" {
			in.Location = &name
		}
	}
	if req.LocationURL == nil && (req.ClearLocationUrl == nil || !*req.ClearLocationUrl) {
		if snapURL := placeSnapshotMapURL(placeInfo); snapURL != nil {
			in.LocationURL = snapURL
			in.ClearLocationURL = false
		} else {
			in.LocationURL = nil
			in.ClearLocationURL = true
		}
	}
}

func placeSnapshotMapURL(p *PlaceInfo) *string {
	if p == nil {
		return nil
	}
	if p.MapURL != nil {
		if u := strings.TrimSpace(*p.MapURL); u != "" {
			return &u
		}
	}
	if p.Latitude != nil && p.Longitude != nil {
		u := fmt.Sprintf("https://www.google.com/maps/search/?api=1&query=%.6f,%.6f", *p.Latitude, *p.Longitude)
		return &u
	}
	return nil
}

func toEventPlaceSummary(p *PlaceInfo) *domain.EventPlaceSummary {
	if p == nil {
		return nil
	}
	return &domain.EventPlaceSummary{
		ID:           p.ID,
		Name:         p.Name,
		Address:      p.Address,
		Latitude:     p.Latitude,
		Longitude:    p.Longitude,
		RadiusMeters: p.RadiusMeters,
		MapURL:       p.MapURL,
		Deleted:      p.Deleted,
	}
}

func isNotFound(err error) bool {
	var ex *errx.Error
	return errors.As(err, &ex) && ex.Kind == errx.KindNotFound
}

func isForbidden(err error) bool {
	var ex *errx.Error
	return errors.As(err, &ex) && ex.Kind == errx.KindForbidden
}
