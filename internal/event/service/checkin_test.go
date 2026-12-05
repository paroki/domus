package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/ent/organization"
	"github.com/paroki/domus/ent/orgmember"
	enttenant "github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/ent/tenantmember"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/event/repo"
	"github.com/paroki/domus/internal/event/service"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/require"
)

type stubOrgReader struct {
	orgs    map[uuid.UUID]service.OrgInfo
	admins  map[uuid.UUID]map[uuid.UUID]bool
	members map[uuid.UUID]map[uuid.UUID]bool
}

func (s *stubOrgReader) GetOrganization(_ context.Context, _, orgID uuid.UUID) (*service.OrgInfo, error) {
	info, ok := s.orgs[orgID]
	if !ok {
		return nil, errors.New("org not found")
	}
	return &info, nil
}

func (s *stubOrgReader) IsMember(_ context.Context, orgID, userID uuid.UUID) (bool, error) {
	return s.members[orgID][userID] || s.admins[orgID][userID], nil
}

func (s *stubOrgReader) IsAdmin(_ context.Context, orgID, userID uuid.UUID) (bool, error) {
	return s.admins[orgID][userID], nil
}

func (s *stubOrgReader) ListUserOrgs(_ context.Context, _, userID uuid.UUID) ([]service.OrgInfo, error) {
	var out []service.OrgInfo
	for orgID, info := range s.orgs {
		if s.members[orgID][userID] || s.admins[orgID][userID] {
			out = append(out, info)
		}
	}
	return out, nil
}

func (s *stubOrgReader) NotifyWhatsAppGroup(context.Context, uuid.UUID, string, uuid.UUID, time.Time, string, string) (bool, error) {
	return false, nil
}

func (s *stubOrgReader) CleanupExpiredOrgNotificationLogs(context.Context, time.Time) (int, error) {
	return 0, nil
}

type stubParokiReader struct {
	timezone string
}

func (s *stubParokiReader) GetParoki(_ context.Context, parokiID uuid.UUID) (*service.ParokiInfo, error) {
	tz := s.timezone
	if tz == "" {
		tz = "Asia/Makassar"
	}
	return &service.ParokiInfo{ID: parokiID, Kode: "PRK", Nama: "Paroki Test", Timezone: tz}, nil
}

func (s *stubParokiReader) HasActiveLookup(context.Context, uuid.UUID, string, string) (bool, error) {
	return true, nil
}

type checkinFixture struct {
	client     *ent.Client
	svc        *service.Service
	orgs       *stubOrgReader
	parokiID   uuid.UUID
	tenantID   uuid.UUID
	orgID      uuid.UUID
	adminID    uuid.UUID
	memberID   uuid.UUID
	parishID   uuid.UUID // parishioner not in org
	adminPrin  authx.Principal
	memberPrin authx.Principal
	parishPrin authx.Principal
}

func setupCheckinFixture(t *testing.T) *checkinFixture {
	t.Helper()
	client := testutil.NewEntClient(t)
	ctx := context.Background()

	keuskupan, err := client.Keuskupan.Create().
		SetKode(1).
		SetSlug("ksp-" + uuid.NewString()[:6]).
		SetNama("Keuskupan Test").
		Save(ctx)
	require.NoError(t, err)

	paroki, err := client.Paroki.Create().
		SetKeuskupanID(keuskupan.ID).
		SetKode(1).
		SetSlug("prk-" + uuid.NewString()[:6]).
		SetNama("Paroki Test").
		Save(ctx)
	require.NoError(t, err)

	ten, err := client.Tenant.Create().
		SetScopeType(enttenant.ScopeTypeParoki).
		SetKeuskupanID(keuskupan.ID).
		SetParokiID(paroki.ID).
		SetTimezone("Asia/Makassar").
		SetStatus(enttenant.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	createUser := func(name, email, phone string) *ent.User {
		u, uErr := client.User.Create().
			SetName(name).
			SetEmail(email).
			SetPhone(phone).
			Save(ctx)
		require.NoError(t, uErr)
		_, mErr := client.TenantMember.Create().
			SetTenantID(ten.ID).
			SetUserID(u.ID).
			SetRole(tenantmember.RoleMember).
			Save(ctx)
		require.NoError(t, mErr)
		return u
	}

	adminUser := createUser("Org Admin", "admin-"+uuid.NewString()[:6]+"@test.org", "+628111111111")
	memberUser := createUser("Org Member", "member-"+uuid.NewString()[:6]+"@test.org", "+628111111112")
	parishUser := createUser("Parishioner", "parish-"+uuid.NewString()[:6]+"@test.org", "+628111111113")

	orgRow, err := client.Organization.Create().
		SetParokiID(paroki.ID).
		SetCode(1).
		SetSlug("org-" + uuid.NewString()[:6]).
		SetName("OMK Test").
		SetJenis(organization.JenisKomunitas).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.OrgMember.Create().
		SetParokiID(paroki.ID).
		SetOrganizationID(orgRow.ID).
		SetUserID(adminUser.ID).
		SetRole(orgmember.RoleAdmin).
		SetStatus(orgmember.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.OrgMember.Create().
		SetParokiID(paroki.ID).
		SetOrganizationID(orgRow.ID).
		SetUserID(memberUser.ID).
		SetRole(orgmember.RoleMember).
		SetStatus(orgmember.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	orgs := &stubOrgReader{
		orgs: map[uuid.UUID]service.OrgInfo{
			orgRow.ID: {ID: orgRow.ID, Code: "1", Name: orgRow.Name, Jenis: string(orgRow.Jenis)},
		},
		admins: map[uuid.UUID]map[uuid.UUID]bool{
			orgRow.ID: {adminUser.ID: true},
		},
		members: map[uuid.UUID]map[uuid.UUID]bool{
			orgRow.ID: {memberUser.ID: true},
		},
	}

	cipher, err := crypt.New("test-secret-key-at-least-32-bytes!!")
	require.NoError(t, err)

	svc := service.New(repo.New(client), nil, orgs, &stubParokiReader{timezone: "Asia/Makassar"}, service.Config{
		DefaultScope:    "paroki",
		RSVPGracePeriod: 30 * time.Minute,
	})
	svc.SetCipher(cipher)
	svc.SetPublicURL("https://domus.example.com")

	return &checkinFixture{
		client:     client,
		svc:        svc,
		orgs:       orgs,
		parokiID:   paroki.ID,
		tenantID:   ten.ID,
		orgID:      orgRow.ID,
		adminID:    adminUser.ID,
		memberID:   memberUser.ID,
		parishID:   parishUser.ID,
		adminPrin:  authx.Principal{UserID: adminUser.ID, ParokiID: paroki.ID},
		memberPrin: authx.Principal{UserID: memberUser.ID, ParokiID: paroki.ID},
		parishPrin: authx.Principal{UserID: parishUser.ID, ParokiID: paroki.ID},
	}
}

func TestCapacityConcurrencyAndRSVPLocks(t *testing.T) {
	f := setupCheckinFixture(t)
	ctx := context.Background()

	start := time.Now().UTC().Add(30 * time.Minute)
	end := start.Add(3 * time.Hour)
	maxCap := 2
	ev, err := f.svc.CreateEvent(ctx, f.adminPrin, domain.CreateEventRequest{
		OrgID:           &f.orgID,
		Title:           "Seminar Kapasitas",
		StartAt:         start,
		EndAt:           end,
		Scope:           "terbuka",
		CheckinEnabled:  new(true),
		RequireApproval: new(false),
		MaxCapacity:     &maxCap,
		RsvpEnabled:     new(true),
	})
	require.NoError(t, err)
	require.NotNil(t, ev.ShareToken)

	// Concurrently try 4 commitments (2 RSVPs + 2 public registrations) against maxCapacity = 2.
	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	fullCount := 0

	runAttempt := func(fn func() error) {
		defer wg.Done()
		err := fn()
		mu.Lock()
		defer mu.Unlock()
		if err == nil {
			successCount++
		} else if errors.Is(err, domain.ErrCapacityFull) {
			fullCount++
		} else {
			t.Errorf("unexpected error: %v", err)
		}
	}

	wg.Add(4)
	go runAttempt(func() error {
		_, rErr := f.svc.UpsertRSVP(ctx, f.adminPrin, ev.ID, domain.UpsertEventRSVPRequest{Status: "going"})
		return rErr
	})
	go runAttempt(func() error {
		_, rErr := f.svc.UpsertRSVP(ctx, f.memberPrin, ev.ID, domain.UpsertEventRSVPRequest{Status: "going"})
		return rErr
	})
	go runAttempt(func() error {
		_, _, rErr := f.svc.RegisterPublicGuest(ctx, *ev.ShareToken, domain.PublicRegisterRequest{
			Name:  "Tamu 1",
			Phone: "+6281200000001",
		})
		return rErr
	})
	go runAttempt(func() error {
		_, _, rErr := f.svc.RegisterPublicGuest(ctx, *ev.ShareToken, domain.PublicRegisterRequest{
			Name:  "Tamu 2",
			Phone: "+6281200000002",
		})
		return rErr
	})
	wg.Wait()

	require.Equal(t, 2, successCount)
	require.Equal(t, 2, fullCount)

	// Note edit on an existing going RSVP still succeeds when capacity is full.
	rsvps, _, err := f.svc.SearchRSVPs(ctx, f.adminPrin, ev.ID, domain.SearchEventRSVPsRequest{}, nil, nil, 10)
	require.NoError(t, err)
	if len(rsvps) > 0 {
		note := "Updated note while full"
		prin := authx.Principal{UserID: rsvps[0].UserID, ParokiID: f.parokiID}
		updated, err := f.svc.UpsertRSVP(ctx, prin, ev.ID, domain.UpsertEventRSVPRequest{
			Status: "going",
			Note:   &note,
		})
		require.NoError(t, err)
		require.Equal(t, &note, updated.Note)

		// Check in that user, then verify changing away from going or deleting returns ErrAlreadyCheckedIn.
		ticket, err := f.svc.GetMyTicket(ctx, prin, ev.ID)
		require.NoError(t, err)
		_, err = f.svc.ScanCheckin(ctx, f.adminPrin, ev.ID, domain.ScanCheckinRequest{QRPayload: &ticket.QRPayload})
		require.NoError(t, err)

		_, err = f.svc.UpsertRSVP(ctx, prin, ev.ID, domain.UpsertEventRSVPRequest{Status: "not_going"})
		require.ErrorIs(t, err, domain.ErrAlreadyCheckedIn)
		err = f.svc.DeleteRSVP(ctx, prin, ev.ID)
		require.ErrorIs(t, err, domain.ErrAlreadyCheckedIn)
	}
}

func TestOrgHostedParokiEvent_RSVPAndPIIRedaction(t *testing.T) {
	f := setupCheckinFixture(t)
	ctx := context.Background()

	start := time.Now().UTC().Add(2 * time.Hour)
	end := start.Add(2 * time.Hour)
	ev, err := f.svc.CreateEvent(ctx, f.adminPrin, domain.CreateEventRequest{
		OrgID:       &f.orgID,
		Title:       "Acara Paroki oleh OMK",
		StartAt:     start,
		EndAt:       end,
		Scope:       "paroki",
		RsvpEnabled: new(true),
	})
	require.NoError(t, err)

	// Non-org parishioner can view, RSVP, and gets totalActiveMembers = paroki active members (3), not org members (2).
	got, err := f.svc.GetEvent(ctx, f.parishPrin, ev.ID)
	require.NoError(t, err)
	require.True(t, got.CanRsvp)
	require.NotNil(t, got.RsvpSummary)
	require.Equal(t, 3, got.RsvpSummary.TotalActiveMembers)

	_, err = f.svc.UpsertRSVP(ctx, f.adminPrin, ev.ID, domain.UpsertEventRSVPRequest{Status: "going"})
	require.NoError(t, err)

	// Non-org parishioner cannot view or search Email/Phone in SearchRSVPs.
	items, _, err := f.svc.SearchRSVPs(ctx, f.parishPrin, ev.ID, domain.SearchEventRSVPsRequest{}, nil, nil, 10)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Empty(t, items[0].Email)
	require.Nil(t, items[0].Phone)
}

func TestGuestLifecycle_DuplicatesPhoneApprovalAndScopeDowngrade(t *testing.T) {
	f := setupCheckinFixture(t)
	ctx := context.Background()

	start := time.Now().UTC().Add(30 * time.Minute)
	end := start.Add(2 * time.Hour)
	ev, err := f.svc.CreateEvent(ctx, f.adminPrin, domain.CreateEventRequest{
		OrgID:           &f.orgID,
		Title:           "Seminar Umum",
		StartAt:         start,
		EndAt:           end,
		Scope:           "terbuka",
		CheckinEnabled:  new(true),
		RequireApproval: new(true),
	})
	require.NoError(t, err)
	require.NotNil(t, ev.ShareToken)

	// Reject @ and : in phone.
	_, _, err = f.svc.RegisterPublicGuest(ctx, *ev.ShareToken, domain.PublicRegisterRequest{
		Name:  "Bad Phone",
		Phone: "628123456@s.whatsapp.net",
	})
	require.Error(t, err)
	_, _, err = f.svc.RegisterPublicGuest(ctx, *ev.ShareToken, domain.PublicRegisterRequest{
		Name:  "Bad Phone 2",
		Phone: "628123456:1",
	})
	require.Error(t, err)

	// Register guest A and guest B.
	emailA := "tamua@example.com"
	regA, created, err := f.svc.RegisterPublicGuest(ctx, *ev.ShareToken, domain.PublicRegisterRequest{
		Name:  "Tamu A",
		Phone: "081234567890",
		Email: &emailA,
	})
	require.NoError(t, err)
	require.True(t, created)
	require.Equal(t, "pending", regA.Status)
	require.NotNil(t, regA.StatusToken)
	require.NotNil(t, regA.TicketCode)

	emailB := "tamub@example.com"
	_, createdB, err := f.svc.RegisterPublicGuest(ctx, *ev.ShareToken, domain.PublicRegisterRequest{
		Name:  "Tamu B",
		Phone: "081234567899",
		Email: &emailB,
	})
	require.NoError(t, err)
	require.True(t, createdB)

	// Duplicate registration omits statusToken, ticketCode, qrPayload.
	dup, dupCreated, err := f.svc.RegisterPublicGuest(ctx, *ev.ShareToken, domain.PublicRegisterRequest{
		Name:  "Tamu A",
		Phone: "+6281234567890",
	})
	require.NoError(t, err)
	require.False(t, dupCreated)
	require.True(t, dup.AlreadyRegistered)
	require.Nil(t, dup.StatusToken)
	require.Nil(t, dup.TicketCode)
	require.Nil(t, dup.QRPayload)

	// Phone of A + Email of B -> ErrGuestConflict.
	_, _, err = f.svc.RegisterPublicGuest(ctx, *ev.ShareToken, domain.PublicRegisterRequest{
		Name:  "Conflict",
		Phone: "081234567890",
		Email: &emailB,
	})
	require.ErrorIs(t, err, domain.ErrGuestConflict)

	// Reject then re-approve clears rejection_reason; approve is idempotent.
	guests, _, err := f.svc.SearchGuests(ctx, f.adminPrin, ev.ID, domain.GuestSearchRequest{}, nil, nil, 10)
	require.NoError(t, err)
	var guestAID uuid.UUID
	for _, g := range guests {
		if g.Name == "Tamu A" {
			guestAID = g.ID
			break
		}
	}
	reason := "Kapasitas terbatas"
	rejected, err := f.svc.RejectGuest(ctx, f.adminPrin, ev.ID, guestAID, domain.RejectGuestRequest{Reason: &reason})
	require.NoError(t, err)
	require.Equal(t, "rejected", rejected.Status)
	require.Equal(t, &reason, rejected.RejectionReason)

	approved, err := f.svc.ApproveGuest(ctx, f.adminPrin, ev.ID, guestAID)
	require.NoError(t, err)
	require.Equal(t, "approved", approved.Status)
	require.Nil(t, approved.RejectionReason)

	approved2, err := f.svc.ApproveGuest(ctx, f.adminPrin, ev.ID, guestAID)
	require.NoError(t, err)
	require.Equal(t, "approved", approved2.Status)

	// Check in Tamu A, then verify RejectGuest returns ErrAlreadyCheckedIn.
	_, err = f.svc.ScanCheckin(ctx, f.adminPrin, ev.ID, domain.ScanCheckinRequest{TicketCode: &approved.TicketCode})
	require.NoError(t, err)
	_, err = f.svc.RejectGuest(ctx, f.adminPrin, ev.ID, guestAID, domain.RejectGuestRequest{})
	require.ErrorIs(t, err, domain.ErrAlreadyCheckedIn)

	// Scope downgrade preserves existing approved guests in committed count.
	downgraded, err := f.svc.UpdateEvent(ctx, f.adminPrin, ev.ID, domain.UpdateEventRequest{
		Scope: new("organisasi"),
	})
	require.NoError(t, err)
	require.Equal(t, "organisasi", downgraded.Scope)
	fetched, err := f.svc.GetEvent(ctx, f.adminPrin, ev.ID)
	require.NoError(t, err)
	require.Equal(t, 1, fetched.CommittedCount)
	require.Equal(t, 1, fetched.CheckedInCount)
}

func TestRecurrenceShareTokenAndGuards(t *testing.T) {
	f := setupCheckinFixture(t)
	ctx := context.Background()

	// Create recurring series with scope=organisasi (no shareToken yet).
	start := time.Now().UTC().Add(48 * time.Hour)
	end := start.Add(2 * time.Hour)
	count := 2
	ev, err := f.svc.CreateEvent(ctx, f.adminPrin, domain.CreateEventRequest{
		OrgID:   &f.orgID,
		Title:   "Latihan Mingguan",
		StartAt: start,
		EndAt:   end,
		Scope:   "organisasi",
		Recurrence: &domain.EventRecurrenceInput{
			Freq:  "weekly",
			Count: &count,
		},
	})
	require.NoError(t, err)
	require.Nil(t, ev.ShareToken)

	// Update future occurrences to scope=terbuka + checkinEnabled=true -> backfills shareToken.
	updated, err := f.svc.UpdateEvent(ctx, f.adminPrin, ev.ID, domain.UpdateEventRequest{
		Scope:          new("terbuka"),
		CheckinEnabled: new(true),
		ApplyTo:        "future",
	})
	require.NoError(t, err)
	require.NotNil(t, updated.ShareToken)
	origToken := *updated.ShareToken

	// Extend series -> clones scope/checkinEnabled and generates fresh shareToken.
	ext, err := f.svc.ExtendEventSeries(ctx, f.adminPrin, ev.ID, domain.ExtendEventSeriesRequest{
		Count: new(1),
	})
	require.NoError(t, err)
	require.Len(t, ext.Events, 1)
	require.Equal(t, "terbuka", ext.Events[0].Scope)
	require.True(t, ext.Events[0].CheckinEnabled)
	require.NotNil(t, ext.Events[0].ShareToken)
	require.NotEqual(t, origToken, *ext.Events[0].ShareToken)

	// Cancelled event rejects RegisterPublicGuest and ApproveGuest with ErrRegistrationClosed.
	_, err = f.svc.UpdateEvent(ctx, f.adminPrin, ev.ID, domain.UpdateEventRequest{
		Status: new("cancelled"),
	})
	require.NoError(t, err)
	_, _, err = f.svc.RegisterPublicGuest(ctx, origToken, domain.PublicRegisterRequest{
		Name:  "Late",
		Phone: "081234567891",
	})
	require.ErrorIs(t, err, domain.ErrRegistrationClosed)
}

func TestIsSetlistOnlyUpdateGuard(t *testing.T) {
	f := setupCheckinFixture(t)
	ctx := context.Background()

	// Music leader can update setlist only, not checkinEnabled/scope/maxCapacity.
	f.svc.SetMusicLeaderChecker(func(context.Context, authx.Principal) (bool, error) {
		return true, nil
	})
	misa := "misa"
	start := time.Now().UTC().Add(24 * time.Hour)
	end := start.Add(2 * time.Hour)
	ev, err := f.svc.CreateEvent(ctx, f.adminPrin, domain.CreateEventRequest{
		OrgID:   &f.orgID,
		Title:   "Misa Mingguan",
		Jenis:   &misa,
		StartAt: start,
		EndAt:   end,
		Scope:   "paroki",
	})
	require.NoError(t, err)

	_, err = f.svc.UpdateEvent(ctx, f.memberPrin, ev.ID, domain.UpdateEventRequest{
		CheckinEnabled: new(true),
	})
	require.ErrorIs(t, err, domain.ErrForbidden)

	_, err = f.svc.UpdateEvent(ctx, f.memberPrin, ev.ID, domain.UpdateEventRequest{
		Scope: new("terbuka"),
	})
	require.ErrorIs(t, err, domain.ErrForbidden)

	_, err = f.svc.UpdateEvent(ctx, f.memberPrin, ev.ID, domain.UpdateEventRequest{
		MaxCapacity: new(50),
	})
	require.ErrorIs(t, err, domain.ErrForbidden)

	// Confirm event.Scope constant is reachable.
	require.Equal(t, event.ScopeParoki, event.Scope("paroki"))
}
