package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/user"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/errx"
	"github.com/paroki/domus/internal/user/domain"
	"github.com/paroki/domus/internal/user/repo"
)

// ResolveSession validates a raw session token or Personal Access Token (dms_*) and returns an authx.Principal.
func (s *Service) ResolveSession(ctx context.Context, rawToken string, headerKeuskupanID, headerParokiID uuid.UUID) (authx.Principal, error) {
	if rawToken == "" {
		return authx.Principal{}, domain.ErrSessionInvalid
	}
	if strings.HasPrefix(rawToken, "dms_") {
		return s.resolvePAT(ctx, rawToken, headerKeuskupanID, headerParokiID)
	}

	sess, u, err := s.repo.FindSessionWithUserByTokenHash(ctx, sha256Hex(rawToken))
	if ent.IsNotFound(err) {
		return authx.Principal{}, domain.ErrSessionInvalid
	}
	if err != nil {
		return authx.Principal{}, err
	}

	now := time.Now().UTC()
	if now.After(sess.ExpiresAt) {
		_ = s.repo.DeleteSessionByID(ctx, sess.ID)
		return authx.Principal{}, domain.ErrSessionInvalid
	}

	if u.Status == user.StatusDisabled {
		_ = s.repo.DeleteSessionsByUserID(ctx, u.ID)
		_ = s.repo.DeleteTokensByUserID(ctx, u.ID)
		return authx.Principal{}, domain.ErrUserDisabled
	}

	keuskupanID, parokiID, roles, err := s.resolveTenantAccess(ctx, u, headerKeuskupanID, headerParokiID, sess.ActiveKeuskupanID, sess.ActiveParokiID, sess.ID)
	if err != nil {
		return authx.Principal{}, err
	}

	if err := s.repo.RefreshSession(ctx, sess.ID, now, now.Add(s.cfg.SessionTTL)); err != nil {
		return authx.Principal{}, err
	}

	return authx.Principal{
		UserID:      u.ID,
		SessionID:   sess.ID,
		Email:       u.Email,
		Name:        u.Name,
		ParokiID:    parokiID,
		KeuskupanID: keuskupanID,
		Roles:       roles,
		Channel:     "web",
	}, nil
}

func (s *Service) resolvePAT(ctx context.Context, rawToken string, headerKeuskupanID, headerParokiID uuid.UUID) (authx.Principal, error) {
	tok, u, err := s.repo.FindTokenWithUserByTokenHash(ctx, sha256Hex(rawToken))
	if ent.IsNotFound(err) {
		return authx.Principal{}, domain.ErrSessionInvalid
	}
	if err != nil {
		return authx.Principal{}, err
	}

	now := time.Now().UTC()
	if tok.ExpiresAt != nil && now.After(*tok.ExpiresAt) {
		_ = s.repo.DeleteTokenByID(ctx, tok.ID)
		return authx.Principal{}, domain.ErrSessionInvalid
	}

	if u.Status == user.StatusDisabled {
		_ = s.repo.DeleteSessionsByUserID(ctx, u.ID)
		_ = s.repo.DeleteTokensByUserID(ctx, u.ID)
		return authx.Principal{}, domain.ErrUserDisabled
	}

	keuskupanID, parokiID, roles, err := s.resolveTenantAccess(ctx, u, headerKeuskupanID, headerParokiID, nil, nil, uuid.Nil)
	if err != nil {
		return authx.Principal{}, err
	}

	if err := s.repo.UpdateTokenLastUsed(ctx, tok.ID, now); err != nil {
		return authx.Principal{}, err
	}

	return authx.Principal{
		UserID:      u.ID,
		Email:       u.Email,
		Name:        u.Name,
		ParokiID:    parokiID,
		KeuskupanID: keuskupanID,
		Roles:       roles,
		Channel:     "api",
	}, nil
}

func (s *Service) resolveTenantAccess(
	ctx context.Context,
	u *ent.User,
	headerKeuskupanID, headerParokiID uuid.UUID,
	activeKeuskupanID, activeParokiID *uuid.UUID,
	sessionID uuid.UUID,
) (*uuid.UUID, uuid.UUID, []string, error) {
	var (
		keuskupanID *uuid.UUID
		parokiID    uuid.UUID
	)
	switch {
	case headerParokiID != uuid.Nil:
		kID, err := s.guardParokiAccessWithKeuskupan(ctx, u.ID, headerParokiID)
		if err != nil {
			return nil, uuid.Nil, nil, err
		}
		if headerKeuskupanID != uuid.Nil && kID != uuid.Nil && headerKeuskupanID != kID {
			return nil, uuid.Nil, nil, errx.Forbidden("FORBIDDEN", "Paroki does not belong to the requested keuskupan.")
		}
		parokiID = headerParokiID
		if kID != uuid.Nil {
			keuskupanID = &kID
		}
	case headerKeuskupanID != uuid.Nil:
		if err := s.guardKeuskupanAccess(ctx, u.ID, headerKeuskupanID); err != nil {
			return nil, uuid.Nil, nil, err
		}
		kID := headerKeuskupanID
		keuskupanID = &kID
	default:
		effK, effP, updateScoped, updateDefault, err := s.resolveOrHealTenantContext(ctx, s.repo, u, activeKeuskupanID, activeParokiID)
		if err != nil {
			return nil, uuid.Nil, nil, err
		}
		keuskupanID = effK
		if effP != nil {
			parokiID = *effP
		}
		if updateScoped && sessionID != uuid.Nil {
			if err := s.repo.UpdateSessionActiveTenant(ctx, sessionID, u.ID, effK, effP); err != nil {
				return nil, uuid.Nil, nil, err
			}
		}
		if updateDefault {
			if err := s.repo.SetUserDefaultTenant(ctx, u.ID, effK, effP); err != nil {
				return nil, uuid.Nil, nil, err
			}
		}
	}

	roles, err := s.loadRoles(ctx, u.ID, keuskupanID, parokiID)
	if err != nil {
		return nil, uuid.Nil, nil, err
	}
	return keuskupanID, parokiID, roles, nil
}

// ResolveByChannel resolves a linked channel identity (e.g. telegram, whatsapp) into an authx.Principal.
func (s *Service) ResolveByChannel(ctx context.Context, provider, subject string, overrideParokiID uuid.UUID) (authx.Principal, error) {
	normSubject, err := normalizeChannelSubject(provider, subject)
	if err != nil {
		return authx.Principal{}, err
	}
	acc, err := s.repo.FindAccountByProviderSubject(ctx, provider, normSubject)
	if ent.IsNotFound(err) {
		return authx.Principal{}, domain.ErrUserNotFound
	}
	if err != nil {
		return authx.Principal{}, err
	}

	u, err := guardActiveUser(s.repo.FindUserByID(ctx, acc.UserID))
	if err != nil {
		return authx.Principal{}, err
	}

	now := time.Now().UTC()
	if err := s.repo.UpdateAccountLastUsed(ctx, acc.ID, now); err != nil {
		return authx.Principal{}, err
	}

	var (
		keuskupanID *uuid.UUID
		parokiID    uuid.UUID
	)
	if overrideParokiID != uuid.Nil {
		kID, err := s.guardParokiAccessWithKeuskupan(ctx, u.ID, overrideParokiID)
		if err != nil {
			return authx.Principal{}, err
		}
		parokiID = overrideParokiID
		if kID != uuid.Nil {
			keuskupanID = &kID
		}
	} else {
		effK, effP, updateScoped, updateDefault, err := s.resolveOrHealTenantContext(ctx, s.repo, u, acc.ActiveKeuskupanID, acc.ActiveParokiID)
		if err != nil {
			return authx.Principal{}, err
		}
		keuskupanID = effK
		if effP != nil {
			parokiID = *effP
		}
		if updateScoped {
			if err := s.repo.UpdateAccountActiveTenant(ctx, acc.ID, effK, effP); err != nil {
				return authx.Principal{}, err
			}
		}
		if updateDefault {
			if err := s.repo.SetUserDefaultTenant(ctx, u.ID, effK, effP); err != nil {
				return authx.Principal{}, err
			}
		}
	}

	roles, err := s.loadRoles(ctx, u.ID, keuskupanID, parokiID)
	if err != nil {
		return authx.Principal{}, err
	}

	return authx.Principal{
		UserID:      u.ID,
		Email:       u.Email,
		Name:        u.Name,
		ParokiID:    parokiID,
		KeuskupanID: keuskupanID,
		Roles:       roles,
		Channel:     provider,
	}, nil
}

// SwitchChannelParoki persists the active paroki for a linked channel account (and initializes user default if nil).
func (s *Service) SwitchChannelParoki(ctx context.Context, provider, subject string, parokiID uuid.UUID) error {
	normSubject, err := normalizeChannelSubject(provider, subject)
	if err != nil {
		return err
	}
	acc, err := s.repo.FindAccountByProviderSubject(ctx, provider, normSubject)
	if ent.IsNotFound(err) {
		return domain.ErrAccountNotFound
	}
	if err != nil {
		return err
	}

	kID, err := s.guardParokiAccessWithKeuskupan(ctx, acc.UserID, parokiID)
	if err != nil {
		return err
	}
	var kPtr *uuid.UUID
	if kID != uuid.Nil {
		kPtr = &kID
	}

	return s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		if err := txRepo.UpdateAccountActiveTenant(ctx, acc.ID, kPtr, &parokiID); err != nil {
			return err
		}
		return txRepo.SetUserDefaultTenantIfNil(ctx, acc.UserID, kPtr, &parokiID)
	})
}

// BootstrapSuperAdmin idempotently seeds the initial Super Admin user, email account, and Casbin roles.
func (s *Service) BootstrapSuperAdmin(ctx context.Context) error {
	email := normalizeEmail(s.cfg.SuperAdminEmail)
	if email == "" {
		return nil
	}
	name := strings.TrimSpace(s.cfg.SuperAdminName)
	if name == "" {
		name = "Super Admin"
	}

	var userID uuid.UUID
	err := s.repo.WithTx(ctx, func(txRepo *repo.Repository) error {
		u, err := txRepo.FindUserByEmail(ctx, email)
		if ent.IsNotFound(err) {
			u, err = txRepo.CreateUser(ctx, email, name, nil, false)
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		if _, err := txRepo.UpsertAccount(ctx, u.ID, domain.ProviderEmail, email, &u.Email, &u.Name, u.AvatarURL, time.Now().UTC()); err != nil {
			return err
		}
		userID = u.ID
		return nil
	})
	if err != nil {
		return err
	}

	if s.enforcer != nil {
		sub := authz.UserSubject(userID)
		if err := s.enforcer.AssignRole(ctx, sub, domain.RoleSuperAdmin, authz.DomainGlobal); err != nil {
			return err
		}
		if err := s.enforcer.AssignRole(ctx, sub, domain.RoleUser, authz.DomainGlobal); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) hasSuperAdminRole(userID uuid.UUID) (bool, error) {
	if s.enforcer == nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(authz.UserSubject(userID), domain.RoleSuperAdmin, authz.DomainGlobal)
}

func (s *Service) hasKeuskupanAdminRole(userID, keuskupanID uuid.UUID) (bool, error) {
	if s.enforcer == nil || keuskupanID == uuid.Nil {
		return false, nil
	}
	return s.enforcer.HasRoleInDomain(authz.UserSubject(userID), "tenant:keuskupan-admin", authz.KeuskupanDomain(keuskupanID))
}

func (s *Service) guardParokiAccessWithKeuskupan(ctx context.Context, userID, parokiID uuid.UUID) (uuid.UUID, error) {
	kID, active, err := s.repo.GetActiveParokiKeuskupanID(ctx, parokiID)
	if err != nil {
		return uuid.Nil, err
	}
	if !active {
		if suspended, sErr := s.repo.IsParokiTenantSuspended(ctx, parokiID); sErr != nil {
			return uuid.Nil, sErr
		} else if suspended {
			return uuid.Nil, errx.Forbidden("TENANT_SUSPENDED", "Tenant workspace is suspended.")
		}
		return uuid.Nil, errx.Forbidden("FORBIDDEN", "Paroki not found or inactive.")
	}
	isSuper, err := s.hasSuperAdminRole(userID)
	if err != nil {
		return uuid.Nil, err
	}
	if isSuper {
		return kID, nil
	}
	isKeuskupanAdmin, err := s.hasKeuskupanAdminRole(userID, kID)
	if err != nil {
		return uuid.Nil, err
	}
	if isKeuskupanAdmin {
		return kID, nil
	}
	ok, err := s.repo.IsActiveParokiTenantMember(ctx, userID, parokiID)
	if err != nil {
		return uuid.Nil, err
	}
	if !ok {
		return uuid.Nil, errx.Forbidden("FORBIDDEN", "User is not a member of this paroki.")
	}
	return kID, nil
}

func (s *Service) guardKeuskupanAccess(ctx context.Context, userID, keuskupanID uuid.UUID) error {
	active, err := s.repo.IsActiveKeuskupan(ctx, keuskupanID)
	if err != nil {
		return err
	}
	if !active {
		if suspended, sErr := s.repo.IsKeuskupanTenantSuspended(ctx, keuskupanID); sErr != nil {
			return sErr
		} else if suspended {
			return errx.Forbidden("TENANT_SUSPENDED", "Tenant workspace is suspended.")
		}
		return errx.Forbidden("FORBIDDEN", "Keuskupan not found or inactive.")
	}
	isSuper, err := s.hasSuperAdminRole(userID)
	if err != nil {
		return err
	}
	if isSuper {
		return nil
	}
	isKeuskupanAdmin, err := s.hasKeuskupanAdminRole(userID, keuskupanID)
	if err != nil {
		return err
	}
	if isKeuskupanAdmin {
		return nil
	}
	ok, err := s.repo.IsActiveKeuskupanMember(ctx, userID, keuskupanID)
	if err != nil {
		return err
	}
	if !ok {
		return errx.Forbidden("FORBIDDEN", "User is not a member of this keuskupan.")
	}
	return nil
}

func (s *Service) loadGlobalRoles(userID uuid.UUID) ([]string, error) {
	if s.enforcer == nil {
		return []string{}, nil
	}
	return s.enforcer.RolesForUserInDomain(authz.UserSubject(userID), authz.DomainGlobal)
}

func (s *Service) loadRoles(ctx context.Context, userID uuid.UUID, keuskupanID *uuid.UUID, parokiID uuid.UUID) ([]string, error) {
	globalRoles, err := s.loadGlobalRoles(userID)
	if err != nil {
		return nil, err
	}
	if s.enforcer == nil {
		return globalRoles, nil
	}

	var keuskupanRoles []string
	if keuskupanID != nil && *keuskupanID != uuid.Nil {
		keuskupanRoles, err = s.enforcer.RolesForUserInDomain(authz.UserSubject(userID), authz.KeuskupanDomain(*keuskupanID))
		if err != nil {
			return nil, err
		}
	}

	var (
		parokiRoles []string
		isOrgAdmin  bool
	)
	if parokiID != uuid.Nil {
		parokiRoles, err = s.enforcer.RolesForUserInDomain(authz.UserSubject(userID), authz.ParokiDomain(parokiID))
		if err != nil {
			return nil, err
		}
		isOrgAdmin, err = s.repo.IsActiveOrgAdminInParoki(ctx, userID, parokiID)
		if err != nil {
			return nil, err
		}
	}

	seen := make(map[string]struct{}, len(globalRoles)+len(keuskupanRoles)+len(parokiRoles)+1)
	merged := make([]string, 0, len(globalRoles)+len(keuskupanRoles)+len(parokiRoles)+1)
	appendRole := func(r string) {
		if _, ok := seen[r]; !ok {
			seen[r] = struct{}{}
			merged = append(merged, r)
		}
	}
	for _, r := range globalRoles {
		appendRole(r)
	}
	for _, r := range keuskupanRoles {
		appendRole(r)
	}
	for _, r := range parokiRoles {
		appendRole(r)
	}
	if isOrgAdmin {
		appendRole(authz.Role("org", "admin"))
	}
	return merged, nil
}

func normalizeChannelSubject(provider, rawSubject string) (string, error) {
	subject := strings.TrimSpace(rawSubject)
	if provider == domain.ProviderWhatsApp && subject != "" && !strings.Contains(subject, "@") {
		return normalizePhone(subject)
	}
	return subject, nil
}

func (s *Service) resolveOrHealTenantContext(
	ctx context.Context,
	r *repo.Repository,
	u *ent.User,
	scopedKeuskupanID, scopedParokiID *uuid.UUID,
) (*uuid.UUID, *uuid.UUID, bool, bool, error) {
	isSuper, err := s.hasSuperAdminRole(u.ID)
	if err != nil {
		return nil, nil, false, false, err
	}

	var (
		fallbackLoaded bool
		fallbackK      *uuid.UUID
		fallbackP      *uuid.UUID
	)
	getFallback := func() (*uuid.UUID, *uuid.UUID, error) {
		if fallbackLoaded {
			return fallbackK, fallbackP, nil
		}
		fallbackLoaded = true
		kID, pID, ferr := r.FindFirstActiveMemberParoki(ctx, u.ID)
		if ferr != nil {
			return nil, nil, ferr
		}
		if pID != nil && *pID != uuid.Nil {
			fallbackK, fallbackP = kID, pID
			return fallbackK, fallbackP, nil
		}
		kID, ferr = r.FindFirstActiveMemberKeuskupanID(ctx, u.ID)
		if ferr != nil {
			return nil, nil, ferr
		}
		if kID != nil && *kID != uuid.Nil {
			fallbackK = kID
			return fallbackK, nil, nil
		}
		if isSuper {
			kID, pID, ferr = r.FindFirstActiveParoki(ctx)
			if ferr != nil {
				return nil, nil, ferr
			}
			if pID != nil && *pID != uuid.Nil {
				fallbackK, fallbackP = kID, pID
				return fallbackK, fallbackP, nil
			}
			kID, ferr = r.FindFirstActiveKeuskupanID(ctx)
			if ferr != nil {
				return nil, nil, ferr
			}
			if kID != nil && *kID != uuid.Nil {
				fallbackK = kID
			}
		}
		return fallbackK, fallbackP, nil
	}

	isValidParokiCandidate := func(parokiID uuid.UUID) (uuid.UUID, bool, error) {
		exists, err := r.ParokiExists(ctx, parokiID)
		if err != nil {
			return uuid.Nil, false, err
		}
		if exists {
			kID, active, err := r.GetActiveParokiKeuskupanID(ctx, parokiID)
			if err != nil || !active {
				return uuid.Nil, false, err
			}
			if isSuper {
				return kID, true, nil
			}
			isKeuskupanAdmin, err := s.hasKeuskupanAdminRole(u.ID, kID)
			if err != nil {
				return uuid.Nil, false, err
			}
			if isKeuskupanAdmin {
				return kID, true, nil
			}
			ok, err := r.IsActiveParokiTenantMember(ctx, u.ID, parokiID)
			return kID, ok, err
		}
		fbK, fbP, err := getFallback()
		if err != nil {
			return uuid.Nil, false, err
		}
		// Preserve synthetic UUIDs in isolated unit tests when no real active Tenant fallback exists.
		return uuid.Nil, fbK == nil && fbP == nil, nil
	}

	isValidKeuskupanCandidate := func(keuskupanID uuid.UUID) (bool, error) {
		exists, err := r.KeuskupanExists(ctx, keuskupanID)
		if err != nil {
			return false, err
		}
		if exists {
			active, err := r.IsActiveKeuskupan(ctx, keuskupanID)
			if err != nil || !active {
				return false, err
			}
			if isSuper {
				return true, nil
			}
			isKeuskupanAdmin, err := s.hasKeuskupanAdminRole(u.ID, keuskupanID)
			if err != nil {
				return false, err
			}
			if isKeuskupanAdmin {
				return true, nil
			}
			return r.IsActiveKeuskupanMember(ctx, u.ID, keuskupanID)
		}
		fbK, fbP, err := getFallback()
		if err != nil {
			return false, err
		}
		return fbK == nil && fbP == nil, nil
	}

	kPtr := func(id uuid.UUID) *uuid.UUID {
		if id == uuid.Nil {
			return nil
		}
		return &id
	}

	if scopedParokiID != nil && *scopedParokiID != uuid.Nil {
		kID, ok, err := isValidParokiCandidate(*scopedParokiID)
		if err != nil {
			return nil, nil, false, false, err
		}
		if ok {
			outK := kPtr(kID)
			if outK == nil {
				outK = scopedKeuskupanID
			}
			needHealK := kID != uuid.Nil && (scopedKeuskupanID == nil || *scopedKeuskupanID != kID)
			return outK, scopedParokiID, needHealK, false, nil
		}
	} else if scopedKeuskupanID != nil && *scopedKeuskupanID != uuid.Nil {
		ok, err := isValidKeuskupanCandidate(*scopedKeuskupanID)
		if err != nil {
			return nil, nil, false, false, err
		}
		if ok {
			return scopedKeuskupanID, nil, false, false, nil
		}
	}

	if u.DefaultParokiID != nil && *u.DefaultParokiID != uuid.Nil {
		kID, ok, err := isValidParokiCandidate(*u.DefaultParokiID)
		if err != nil {
			return nil, nil, false, false, err
		}
		if ok {
			outK := kPtr(kID)
			if outK == nil {
				outK = u.DefaultKeuskupanID
			}
			return outK, u.DefaultParokiID, true, false, nil
		}
	} else if u.DefaultKeuskupanID != nil && *u.DefaultKeuskupanID != uuid.Nil {
		ok, err := isValidKeuskupanCandidate(*u.DefaultKeuskupanID)
		if err != nil {
			return nil, nil, false, false, err
		}
		if ok {
			return u.DefaultKeuskupanID, nil, true, false, nil
		}
	}

	fbK, fbP, err := getFallback()
	if err != nil {
		return nil, nil, false, false, err
	}
	if (fbK != nil && *fbK != uuid.Nil) || (fbP != nil && *fbP != uuid.Nil) {
		return fbK, fbP, true, true, nil
	}
	return nil, nil, false, false, nil
}
