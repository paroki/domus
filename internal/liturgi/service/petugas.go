package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/liturgipetugas"
	"github.com/paroki/domus/ent/liturgipetugasmemberconfirmation"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/liturgi/domain"
	"github.com/paroki/domus/internal/liturgi/repo"
	"github.com/paroki/domus/internal/platform/authx"
)

func (s *Service) canManageRole(ctx context.Context, p authx.Principal, roleSlug string) (bool, error) {
	isAdmin, err := s.isLiturgiOrParokiAdmin(p)
	if err != nil || isAdmin {
		return isAdmin, err
	}
	ministry, err := s.repo.FindBidang(ctx, p.ParokiID, roleSlug)
	if err != nil {
		if ent.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	if ministry.LeaderUserID != nil && *ministry.LeaderUserID == p.UserID {
		return true, nil
	}
	if ministry.OrgID != nil && s.orgs != nil {
		return s.orgs.IsAdmin(ctx, *ministry.OrgID, p.UserID)
	}
	return false, nil
}

func (s *Service) ensureMassScheduleExists(ctx context.Context, p authx.Principal, eventID uuid.UUID) (event.Event, error) {
	ev, err := s.events.GetEvent(ctx, p, eventID)
	if err != nil {
		return event.Event{}, mapEventError(err)
	}
	if !isParishMassEvent(ev) {
		return event.Event{}, domain.ErrJadwalNotFound
	}
	return ev, nil
}

func (s *Service) resolveTargetAssignee(
	ctx context.Context,
	parokiID uuid.UUID,
	userID, orgID *uuid.UUID,
	rawName string,
	userField, orgField, nameField string,
) (*uuid.UUID, *uuid.UUID, string, error) {
	hasUser := userID != nil && *userID != uuid.Nil
	hasOrg := orgID != nil && *orgID != uuid.Nil
	if hasUser && hasOrg {
		return nil, nil, "", domain.ValidationError(orgField, "MUTUALLY_EXCLUSIVE", "User and organization cannot both be provided.")
	}

	name := strings.TrimSpace(rawName)
	if hasUser {
		uName, ok, err := s.repo.GetActiveUserNameInParoki(ctx, parokiID, *userID)
		if err != nil {
			return nil, nil, "", err
		}
		if !ok {
			return nil, nil, "", domain.ValidationError(userField, "NOT_FOUND", "User not found in active parish.")
		}
		if name == "" {
			name = uName
		}
		uid := *userID
		return &uid, nil, name, nil
	}

	if hasOrg {
		if s.orgs == nil {
			return nil, nil, "", domain.ValidationError(orgField, "NOT_FOUND", "Organization not found in active parish.")
		}
		o, err := s.orgs.GetOrganization(ctx, parokiID, *orgID)
		if err != nil {
			return nil, nil, "", domain.ValidationError(orgField, "NOT_FOUND", "Organization not found in active parish.")
		}
		if name == "" {
			name = o.Name
		}
		oid := *orgID
		return nil, &oid, name, nil
	}

	if name == "" {
		return nil, nil, "", domain.ValidationError(nameField, "REQUIRED", "Name is required when neither user nor organization is provided.")
	}
	return nil, nil, name, nil
}

// CreatePetugas assigns an officer/minister to a parish Mass schedule.
func (s *Service) CreatePetugas(
	ctx context.Context,
	p authx.Principal,
	eventID uuid.UUID,
	req domain.CreateLiturgiPetugasRequest,
) (domain.LiturgiPetugasResponse, error) {
	if !domain.IsValidBidangRole(req.Role) {
		return domain.LiturgiPetugasResponse{}, domain.ValidationError("role", "INVALID_ROLE_SLUG", "Invalid ministry role slug.")
	}
	allowed, err := s.canManageRole(ctx, p, req.Role)
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}
	if !allowed {
		return domain.LiturgiPetugasResponse{}, domain.ErrForbidden
	}
	ev, err := s.ensureMassScheduleExists(ctx, p, eventID)
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}

	uid, oid, name, err := s.resolveTargetAssignee(ctx, p.ParokiID, req.UserID, req.OrgID, req.Name, "userId", "orgId", "name")
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}

	status := liturgipetugas.StatusAssigned
	var respondedAt *time.Time
	var respondedBy *uuid.UUID
	if req.Status != nil && *req.Status != "" {
		switch *req.Status {
		case "assigned":
			status = liturgipetugas.StatusAssigned
		case "confirmed", "declined":
			status = liturgipetugas.Status(*req.Status)
			now := time.Now().UTC()
			respondedAt = &now
			by := p.UserID
			respondedBy = &by
		default:
			return domain.LiturgiPetugasResponse{}, domain.ValidationError("status", "INVALID_STATUS", "Status must be assigned, confirmed, or declined.")
		}
	}

	created, err := s.repo.CreatePetugas(ctx, repo.CreatePetugasInput{
		ParokiID:    p.ParokiID,
		EventID:     eventID,
		Role:        req.Role,
		SlotLabel:   trimOptionalPtr(req.SlotLabel),
		UserID:      uid,
		OrgID:       oid,
		Name:        name,
		Status:      status,
		Note:        trimOptionalPtr(req.Note),
		RespondedAt: respondedAt,
		RespondedBy: respondedBy,
	})
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}

	if status != liturgipetugas.StatusDeclined {
		s.notifyPetugasAssigned(ctx, p.UserID, ev, created)
	}
	return toPetugasResponse(created, true, true, true, false), nil
}

// UpdatePetugas updates an existing officer assignment on a parish Mass schedule.
func (s *Service) UpdatePetugas(
	ctx context.Context,
	p authx.Principal,
	eventID, petugasID uuid.UUID,
	req domain.UpdateLiturgiPetugasRequest,
) (domain.LiturgiPetugasResponse, error) {
	ev, err := s.ensureMassScheduleExists(ctx, p, eventID)
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}
	existing, err := s.repo.FindPetugasByID(ctx, p.ParokiID, eventID, petugasID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.LiturgiPetugasResponse{}, domain.ErrPetugasNotFound
		}
		return domain.LiturgiPetugasResponse{}, err
	}

	allowed, err := s.canManageRole(ctx, p, string(existing.Role))
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}
	if !allowed {
		return domain.LiturgiPetugasResponse{}, domain.ErrForbidden
	}

	var upd repo.UpdatePetugasInput
	if req.Role != nil {
		if !domain.IsValidBidangRole(*req.Role) {
			return domain.LiturgiPetugasResponse{}, domain.ValidationError("role", "INVALID_ROLE_SLUG", "Invalid ministry role slug.")
		}
		if *req.Role != string(existing.Role) {
			canTarget, err := s.canManageRole(ctx, p, *req.Role)
			if err != nil {
				return domain.LiturgiPetugasResponse{}, err
			}
			if !canTarget {
				return domain.LiturgiPetugasResponse{}, domain.ErrForbidden
			}
		}
		r := *req.Role
		upd.Role = &r
	}

	if req.SlotLabel != nil {
		if strings.TrimSpace(*req.SlotLabel) == "" {
			upd.ClearSlotLabel = true
		} else {
			v := strings.TrimSpace(*req.SlotLabel)
			upd.SlotLabel = &v
		}
	}
	if req.Note != nil {
		if strings.TrimSpace(*req.Note) == "" {
			upd.ClearNote = true
		} else {
			v := strings.TrimSpace(*req.Note)
			upd.Note = &v
		}
	}
	hasReqUser := req.UserID != nil && *req.UserID != uuid.Nil
	hasReqOrg := req.OrgID != nil && *req.OrgID != uuid.Nil
	if hasReqUser && hasReqOrg {
		return domain.LiturgiPetugasResponse{}, domain.ValidationError("orgId", "MUTUALLY_EXCLUSIVE", "userId and orgId cannot both be provided.")
	}

	nextUserID := existing.UserID
	nextOrgID := existing.OrgID
	if req.ClearUser != nil && *req.ClearUser {
		nextUserID = nil
	}
	if req.ClearOrg != nil && *req.ClearOrg {
		nextOrgID = nil
	}
	if hasReqUser {
		id := *req.UserID
		nextUserID = &id
		nextOrgID = nil
	}
	if hasReqOrg {
		id := *req.OrgID
		nextOrgID = &id
		nextUserID = nil
	}

	assigneeChanged := !uuidPtrEqual(existing.UserID, nextUserID) || !uuidPtrEqual(existing.OrgID, nextOrgID)
	rawName := existing.Name
	if assigneeChanged {
		rawName = ""
	}
	if req.Name != nil {
		rawName = *req.Name
	}

	resolvedUser, resolvedOrg, resolvedName, err := s.resolveTargetAssignee(ctx, p.ParokiID, nextUserID, nextOrgID, rawName, "userId", "orgId", "name")
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}
	if resolvedUser == nil {
		upd.ClearUserID = true
	} else {
		upd.UserID = resolvedUser
	}
	if resolvedOrg == nil {
		upd.ClearOrgID = true
	} else {
		upd.OrgID = resolvedOrg
	}
	upd.Name = &resolvedName

	resetToAssigned := assigneeChanged || (req.Status != nil && *req.Status == "assigned")
	if resetToAssigned {
		st := liturgipetugas.StatusAssigned
		if req.Status != nil && *req.Status != "assigned" && !assigneeChanged {
			st = liturgipetugas.Status(*req.Status)
		}
		upd.Status = &st
		upd.ClearResponded = true
		upd.ClearSubstituteUserID = true
		upd.ClearSubstituteOrgID = true
		upd.ClearSubstituteName = true
	} else if req.Status != nil {
		switch *req.Status {
		case "confirmed", "declined":
			st := liturgipetugas.Status(*req.Status)
			now := time.Now().UTC()
			by := p.UserID
			upd.Status = &st
			upd.RespondedAt = &now
			upd.RespondedBy = &by
		default:
			return domain.LiturgiPetugasResponse{}, domain.ValidationError("status", "INVALID_STATUS", "Status must be assigned, confirmed, or declined.")
		}
	}

	updated, err := s.repo.UpdatePetugas(ctx, existing.ID, upd)
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}
	if existing.OrgID != nil && !uuidPtrEqual(existing.OrgID, updated.OrgID) {
		if err := s.repo.DeletePetugasMemberConfirmationsByPetugasID(ctx, existing.ID); err != nil {
			return domain.LiturgiPetugasResponse{}, err
		}
	}
	if assigneeChanged {
		s.notifyPetugasAssigned(ctx, p.UserID, ev, updated)
	}
	return toPetugasResponse(updated, true, true, true, hasProposedSubstitute(updated)), nil
}

// RespondPetugas records an officer confirmation or decline with optional substitute proposal.
func (s *Service) RespondPetugas(
	ctx context.Context,
	p authx.Principal,
	eventID, petugasID uuid.UUID,
	req domain.RespondLiturgiPetugasRequest,
) (domain.LiturgiPetugasResponse, error) {
	ev, err := s.ensureMassScheduleExists(ctx, p, eventID)
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}
	if req.Status != "confirmed" && req.Status != "declined" {
		return domain.LiturgiPetugasResponse{}, domain.ValidationError("status", "INVALID_STATUS", "Status must be confirmed or declined.")
	}
	if req.SubstituteUserID != nil && *req.SubstituteUserID != uuid.Nil && req.SubstituteOrgID != nil && *req.SubstituteOrgID != uuid.Nil {
		return domain.LiturgiPetugasResponse{}, domain.ValidationError("substituteOrgId", "MUTUALLY_EXCLUSIVE", "substituteUserId and substituteOrgId cannot both be provided.")
	}

	var (
		existingSnapshot     *ent.LiturgiPetugas
		updated              *ent.LiturgiPetugas
		canEdit              bool
		isPrimaryOrManager   bool
		isProposedSubstitute bool
	)

	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		existing, err := txRepo.FindPetugasByID(ctx, p.ParokiID, eventID, petugasID)
		if err != nil {
			if ent.IsNotFound(err) {
				return domain.ErrPetugasNotFound
			}
			return err
		}
		existingSnapshot = existing

		canEdit, err = s.canManageRole(ctx, p, string(existing.Role))
		if err != nil {
			return err
		}
		isPrimaryOrgAdmin := false
		if existing.OrgID != nil && s.orgs != nil {
			isPrimaryOrgAdmin, err = s.orgs.IsAdmin(ctx, *existing.OrgID, p.UserID)
			if err != nil {
				return err
			}
		}
		isPrimaryOrManager = canEdit || (existing.UserID != nil && *existing.UserID == p.UserID) || isPrimaryOrgAdmin

		if !isPrimaryOrManager {
			isSubOrgAdmin := false
			if existing.SubstituteOrgID != nil && s.orgs != nil {
				isSubOrgAdmin, err = s.orgs.IsAdmin(ctx, *existing.SubstituteOrgID, p.UserID)
				if err != nil {
					return err
				}
			}
			isProposedSubstitute = (existing.SubstituteUserID != nil && *existing.SubstituteUserID == p.UserID) || isSubOrgAdmin
			if !isProposedSubstitute {
				return domain.ErrForbidden
			}
		}

		now := time.Now().UTC()
		by := p.UserID
		st := liturgipetugas.Status(req.Status)
		var upd repo.UpdatePetugasInput

		if isProposedSubstitute {
			if req.Status == "confirmed" {
				upd = buildPromoteSubstituteUpdate(existing)
			} else {
				upd.ClearSubstituteUserID = true
				upd.ClearSubstituteOrgID = true
				upd.ClearSubstituteName = true
			}
		} else {
			if req.Status == "confirmed" {
				upd.ClearSubstituteUserID = true
				upd.ClearSubstituteOrgID = true
				upd.ClearSubstituteName = true
			} else {
				hasSubUser := req.SubstituteUserID != nil && *req.SubstituteUserID != uuid.Nil
				hasSubOrg := req.SubstituteOrgID != nil && *req.SubstituteOrgID != uuid.Nil
				subName := ""
				if req.SubstituteName != nil {
					subName = strings.TrimSpace(*req.SubstituteName)
				}
				if hasSubUser || hasSubOrg || subName != "" {
					subUser, subOrg, resolvedSubName, err := s.resolveTargetAssignee(
						ctx,
						p.ParokiID,
						req.SubstituteUserID,
						req.SubstituteOrgID,
						subName,
						"substituteUserId",
						"substituteOrgId",
						"substituteName",
					)
					if err != nil {
						return err
					}
					if subUser != nil {
						upd.SubstituteUserID = subUser
					} else {
						upd.ClearSubstituteUserID = true
					}
					if subOrg != nil {
						upd.SubstituteOrgID = subOrg
					} else {
						upd.ClearSubstituteOrgID = true
					}
					upd.SubstituteName = &resolvedSubName
				} else {
					upd.ClearSubstituteUserID = true
					upd.ClearSubstituteOrgID = true
					upd.ClearSubstituteName = true
				}
			}
		}

		upd.Status = &st
		upd.RespondedAt = &now
		upd.RespondedBy = &by
		if req.Note != nil {
			if strings.TrimSpace(*req.Note) == "" {
				upd.ClearNote = true
			} else {
				v := strings.TrimSpace(*req.Note)
				upd.Note = &v
			}
		}

		upd.ExpectedUpdatedAt = &existing.UpdatedAt
		updated, err = txRepo.UpdatePetugas(ctx, existing.ID, upd)
		if ent.IsNotFound(err) {
			return domain.ErrConflict
		}
		if err != nil {
			return err
		}
		if existing.OrgID != nil && !uuidPtrEqual(existing.OrgID, updated.OrgID) {
			return txRepo.DeletePetugasMemberConfirmationsByPetugasID(ctx, existing.ID)
		}
		return nil
	})
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}

	if isPrimaryOrManager && req.Status == "declined" {
		s.notifySubstituteProposed(ctx, p.UserID, ev, updated)
	} else if isProposedSubstitute && req.Status == "confirmed" {
		s.notifySubstituteApproved(ctx, p.UserID, ev, existingSnapshot, updated)
	}

	isSelfDuty := (existingSnapshot.UserID != nil && *existingSnapshot.UserID == p.UserID) ||
		(existingSnapshot.SubstituteUserID != nil && *existingSnapshot.SubstituteUserID == p.UserID)
	if isSelfDuty {
		if err := s.syncDutyRSVP(ctx, p, ev, req.Status); err != nil {
			return domain.LiturgiPetugasResponse{}, err
		}
	}

	canRespondAfter := isPrimaryOrManager || req.Status == "confirmed"
	return toPetugasResponse(updated, canRespondAfter, canEdit, canRespondAfter, canEdit && hasProposedSubstitute(updated)), nil
}

// syncDutyRSVP mirrors a personal duty confirmation/decline to the caller's Mass RSVP.
// Best-effort: skips when events is unwired or RSVP is disabled/closed/forbidden so duty confirmation never fails.
func (s *Service) syncDutyRSVP(ctx context.Context, p authx.Principal, ev event.Event, dutyStatus string) error {
	if s.events == nil || !ev.RsvpEnabled {
		return nil
	}
	var rsvpStatus string
	switch dutyStatus {
	case "confirmed":
		rsvpStatus = "going"
	case "declined":
		rsvpStatus = "not_going"
	default:
		return nil
	}
	_, err := s.events.UpsertRSVP(ctx, p, ev.ID, event.UpsertEventRSVPRequest{Status: rsvpStatus})
	if errors.Is(err, event.ErrRSVPClosed) || errors.Is(err, event.ErrForbidden) {
		return nil
	}
	return err
}

func buildPromoteSubstituteUpdate(existing *ent.LiturgiPetugas) repo.UpdatePetugasInput {
	nextName := existing.Name
	if existing.SubstituteName != nil && strings.TrimSpace(*existing.SubstituteName) != "" {
		nextName = strings.TrimSpace(*existing.SubstituteName)
	}
	upd := repo.UpdatePetugasInput{
		Name:                  &nextName,
		ClearSubstituteUserID: true,
		ClearSubstituteOrgID:  true,
		ClearSubstituteName:   true,
	}
	if existing.SubstituteUserID != nil {
		uid := *existing.SubstituteUserID
		upd.UserID = &uid
		upd.ClearOrgID = true
	} else if existing.SubstituteOrgID != nil {
		oid := *existing.SubstituteOrgID
		upd.OrgID = &oid
		upd.ClearUserID = true
	} else {
		upd.ClearUserID = true
		upd.ClearOrgID = true
	}
	return upd
}

// ApprovePengganti atomically promotes a proposed substitute onto the active assignment.
func (s *Service) ApprovePengganti(
	ctx context.Context,
	p authx.Principal,
	eventID, petugasID uuid.UUID,
	req domain.ApproveLiturgiPenggantiRequest,
) (domain.LiturgiPetugasResponse, error) {
	ev, err := s.ensureMassScheduleExists(ctx, p, eventID)
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}

	var (
		existing *ent.LiturgiPetugas
		updated  *ent.LiturgiPetugas
	)
	err = s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		var fErr error
		existing, fErr = txRepo.FindPetugasByID(ctx, p.ParokiID, eventID, petugasID)
		if fErr != nil {
			if ent.IsNotFound(fErr) {
				return domain.ErrPetugasNotFound
			}
			return fErr
		}

		allowed, aErr := s.canManageRole(ctx, p, string(existing.Role))
		if aErr != nil {
			return aErr
		}
		if !allowed {
			return domain.ErrForbidden
		}
		if !hasProposedSubstitute(existing) {
			return domain.ValidationError("substitute", "SUBSTITUTE_REQUIRED", "No proposed substitute exists for this assignment.")
		}

		upd := buildPromoteSubstituteUpdate(existing)

		if req.MarkConfirmed {
			st := liturgipetugas.StatusConfirmed
			now := time.Now().UTC()
			by := p.UserID
			upd.Status = &st
			upd.RespondedAt = &now
			upd.RespondedBy = &by
		} else {
			st := liturgipetugas.StatusAssigned
			upd.Status = &st
			upd.ClearResponded = true
		}

		upd.ExpectedUpdatedAt = &existing.UpdatedAt
		updated, fErr = txRepo.UpdatePetugas(ctx, existing.ID, upd)
		if ent.IsNotFound(fErr) {
			return domain.ErrConflict
		}
		if fErr != nil {
			return fErr
		}
		if existing.OrgID != nil && !uuidPtrEqual(existing.OrgID, updated.OrgID) {
			return txRepo.DeletePetugasMemberConfirmationsByPetugasID(ctx, existing.ID)
		}
		return nil
	})
	if err != nil {
		return domain.LiturgiPetugasResponse{}, err
	}

	s.notifySubstituteApproved(ctx, p.UserID, ev, existing, updated)
	return toPetugasResponse(updated, true, true, true, false), nil
}

// RespondPetugasMember records an active org member's personal attendance confirmation for an org assignment.
func (s *Service) RespondPetugasMember(
	ctx context.Context,
	p authx.Principal,
	eventID, petugasID uuid.UUID,
	req domain.RespondLiturgiPetugasMemberRequest,
) (domain.LiturgiPetugasMemberConfirmationResponse, error) {
	ev, err := s.ensureMassScheduleExists(ctx, p, eventID)
	if err != nil {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, err
	}
	if ev.Status == "cancelled" {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, domain.ValidationError("status", "EVENT_CANCELLED", "Cannot confirm attendance for a cancelled Mass schedule.")
	}
	if req.Status != "confirmed" && req.Status != "declined" {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, domain.ValidationError("status", "INVALID_STATUS", "Status must be confirmed or declined.")
	}

	existing, err := s.repo.FindPetugasByID(ctx, p.ParokiID, eventID, petugasID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.LiturgiPetugasMemberConfirmationResponse{}, domain.ErrPetugasNotFound
		}
		return domain.LiturgiPetugasMemberConfirmationResponse{}, err
	}
	if existing.OrgID == nil {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, domain.ValidationError("petugasId", "NOT_ORG_ASSIGNMENT", "Personal attendance confirmation is only available for organization assignments.")
	}
	if existing.Status == liturgipetugas.StatusDeclined {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, domain.ValidationError("status", "ASSIGNMENT_DECLINED", "Cannot confirm attendance for a declined organization assignment.")
	}

	isMember, err := s.repo.IsActiveOrgMember(ctx, *existing.OrgID, p.UserID)
	if err != nil {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, err
	}
	if !isMember {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, domain.ErrForbidden
	}

	now := time.Now().UTC()
	saved, err := s.repo.UpsertPetugasMemberConfirmation(
		ctx,
		p.ParokiID,
		existing.ID,
		p.UserID,
		liturgipetugasmemberconfirmation.Status(req.Status),
		trimOptionalPtr(req.Note),
		now,
	)
	if err != nil {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, err
	}

	if err := s.syncDutyRSVP(ctx, p, ev, req.Status); err != nil {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, err
	}

	userName := ""
	usersByID, err := s.repo.LoadUsers(ctx, []uuid.UUID{p.UserID})
	if err != nil {
		return domain.LiturgiPetugasMemberConfirmationResponse{}, err
	}
	if u, ok := usersByID[p.UserID]; ok {
		userName = u.Name
	}

	return domain.LiturgiPetugasMemberConfirmationResponse{
		ID:          saved.ID,
		PetugasID:   saved.PetugasID,
		UserID:      saved.UserID,
		UserName:    userName,
		Status:      string(saved.Status),
		Note:        saved.Note,
		RespondedAt: saved.RespondedAt,
	}, nil
}

// DeletePetugas hard-deletes an officer assignment from a parish Mass schedule.
func (s *Service) DeletePetugas(ctx context.Context, p authx.Principal, eventID, petugasID uuid.UUID) error {
	if _, err := s.ensureMassScheduleExists(ctx, p, eventID); err != nil {
		return err
	}
	existing, err := s.repo.FindPetugasByID(ctx, p.ParokiID, eventID, petugasID)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrPetugasNotFound
		}
		return err
	}
	allowed, err := s.canManageRole(ctx, p, string(existing.Role))
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrForbidden
	}
	return s.repo.DeletePetugas(ctx, existing.ID)
}

func hasProposedSubstitute(row *ent.LiturgiPetugas) bool {
	if row == nil {
		return false
	}
	return row.SubstituteUserID != nil || row.SubstituteOrgID != nil
}

func trimOptionalPtr(v *string) *string {
	if v == nil {
		return nil
	}
	t := strings.TrimSpace(*v)
	if t == "" {
		return nil
	}
	return &t
}

func uuidPtrEqual(a, b *uuid.UUID) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

// CanManageSetlist reports whether p is a leader (or mapped org admin) of the kor or organis liturgical bidang.
func (s *Service) CanManageSetlist(ctx context.Context, p authx.Principal) (bool, error) {
	if ok, err := s.canManageRole(ctx, p, "kor"); err != nil || ok {
		return ok, err
	}
	return s.canManageRole(ctx, p, "organis")
}

// ListActivePetugasRecipients returns distinct non-declined user IDs assigned to eventID, expanding org assignments.
func (s *Service) ListActivePetugasRecipients(ctx context.Context, eventID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.repo.ListActivePetugasForEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}
	seen := make(map[uuid.UUID]struct{})
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		if row.UserID != nil && *row.UserID != uuid.Nil {
			if _, ok := seen[*row.UserID]; !ok {
				seen[*row.UserID] = struct{}{}
				ids = append(ids, *row.UserID)
			}
		} else if row.OrgID != nil && *row.OrgID != uuid.Nil {
			members, err := s.repo.ListActiveOrgMemberUserIDs(ctx, *row.OrgID)
			if err != nil {
				return nil, err
			}
			for _, uid := range members {
				if uid != uuid.Nil {
					if _, ok := seen[uid]; !ok {
						seen[uid] = struct{}{}
						ids = append(ids, uid)
					}
				}
			}
		}
	}
	return ids, nil
}
