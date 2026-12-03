package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/errx"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testBotJID   = "628111000111@s.whatsapp.net"
	testGroupJID = "120363001122334455@g.us"
)

type sentMessage struct {
	Target  string
	Message string
	ReplyTo string
}

type fakeGowa struct {
	mu           sync.Mutex
	botJID       string
	deviceErr    error
	deviceCalls  atomic.Int32
	history      []gowa.ChatMessage
	historyErr   error
	mediaData    []byte
	mediaErr     error
	sent         []sentMessage
	presences    []string
	sentNotifyCh chan struct{}
}

func newFakeGowa() *fakeGowa {
	return &fakeGowa{
		botJID:       testBotJID,
		sentNotifyCh: make(chan struct{}, 64),
	}
}

func (f *fakeGowa) GetDeviceInfo(_ context.Context) (string, error) {
	f.deviceCalls.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deviceErr != nil {
		return "", f.deviceErr
	}
	return f.botJID, nil
}

func (f *fakeGowa) GetChatMessages(_ context.Context, _ string, _ int) ([]gowa.ChatMessage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.historyErr != nil {
		return nil, f.historyErr
	}
	return append([]gowa.ChatMessage(nil), f.history...), nil
}

func (f *fakeGowa) DownloadMedia(_ context.Context, _ string, _ int64) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.mediaErr != nil {
		return nil, f.mediaErr
	}
	return append([]byte(nil), f.mediaData...), nil
}

func (f *fakeGowa) SendMessageReply(_ context.Context, target, message, replyMessageID string) error {
	f.mu.Lock()
	f.sent = append(f.sent, sentMessage{
		Target:  target,
		Message: message,
		ReplyTo: replyMessageID,
	})
	f.mu.Unlock()
	select {
	case f.sentNotifyCh <- struct{}{}:
	default:
	}
	return nil
}

func (f *fakeGowa) SendChatPresence(_ context.Context, _ string, action string) error {
	f.mu.Lock()
	f.presences = append(f.presences, action)
	f.mu.Unlock()
	return nil
}

func (f *fakeGowa) sentMessages() []sentMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentMessage(nil), f.sent...)
}

type fakeUsers struct {
	mu         sync.Mutex
	principals map[string]authx.Principal
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{principals: make(map[string]authx.Principal)}
}

func (f *fakeUsers) ResolveByChannel(_ context.Context, _ string, subject string, overrideParokiID uuid.UUID) (authx.Principal, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.principals[subject]
	if !ok {
		return authx.Principal{}, errx.NotFound("USER_NOT_FOUND", "user not found")
	}
	if overrideParokiID != uuid.Nil {
		p.ParokiID = overrideParokiID
	}
	return p, nil
}

type fakeOrgs struct {
	mu        sync.Mutex
	orgsByJID map[string]*OrgInfo
	bindCodes map[string]struct{ orgID, parokiID uuid.UUID }
	members   map[string]bool
	redeemFn  func(code, groupJID string, actorUserID uuid.UUID) (uuid.UUID, uuid.UUID, string, error)
}

func newFakeOrgs() *fakeOrgs {
	return &fakeOrgs{
		orgsByJID: make(map[string]*OrgInfo),
		bindCodes: make(map[string]struct{ orgID, parokiID uuid.UUID }),
		members:   make(map[string]bool),
	}
}

func (f *fakeOrgs) LookupActiveBindCode(_ context.Context, code string) (uuid.UUID, uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	entry, ok := f.bindCodes[strings.ToUpper(strings.TrimSpace(code))]
	if !ok {
		return uuid.Nil, uuid.Nil, errx.Invalid("WHATSAPP_BIND_CODE_INVALID", "invalid")
	}
	return entry.orgID, entry.parokiID, nil
}

func (f *fakeOrgs) RedeemWhatsAppBindCode(_ context.Context, code, groupJID string, actorUserID uuid.UUID) (uuid.UUID, uuid.UUID, string, error) {
	if f.redeemFn != nil {
		return f.redeemFn(code, groupJID, actorUserID)
	}
	return uuid.Nil, uuid.Nil, "", errx.Invalid("WHATSAPP_BIND_CODE_INVALID", "invalid")
}

func (f *fakeOrgs) GetByWhatsAppGroupJID(_ context.Context, groupJID string) (*OrgInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	org, ok := f.orgsByJID[groupJID]
	if !ok {
		return nil, errx.NotFound("ORG_NOT_FOUND", "not found")
	}
	cp := *org
	return &cp, nil
}

func (f *fakeOrgs) IsMember(_ context.Context, orgID, userID uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.members[orgID.String()+"|"+userID.String()], nil
}

type fakeAgent struct {
	mu       sync.Mutex
	calls    []GroupTurnRequest
	turnFn   func(ctx context.Context, p authx.Principal, req GroupTurnRequest) (string, error)
	uploadFn func(ctx context.Context, p authx.Principal, filename string, data []byte) (UploadedFile, error)
}

func (f *fakeAgent) ExecuteGroupTurn(ctx context.Context, p authx.Principal, req GroupTurnRequest) (string, error) {
	f.mu.Lock()
	f.calls = append(f.calls, req)
	fn := f.turnFn
	f.mu.Unlock()
	if fn != nil {
		return fn(ctx, p, req)
	}
	return "Siap, ini jawabannya.", nil
}

func (f *fakeAgent) UploadGroupFile(ctx context.Context, p authx.Principal, filename string, data []byte) (UploadedFile, error) {
	if f.uploadFn != nil {
		return f.uploadFn(ctx, p, filename, data)
	}
	return UploadedFile{
		Filename:  filename,
		MimeType:  "image/png",
		SizeBytes: int64(len(data)),
		S3Key:     "agent/test/" + filename,
	}, nil
}

func (f *fakeAgent) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func waitForSentCount(t *testing.T, gw *fakeGowa, want int) []sentMessage {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		got := gw.sentMessages()
		if len(got) >= want {
			return got
		}
		select {
		case <-gw.sentNotifyCh:
		case <-deadline:
			t.Fatalf("timed out waiting for %d sent messages, got %d", want, len(got))
		}
	}
}

func mentionPayload(msgID, senderJID, body string) gowa.WebhookPayload {
	return gowa.WebhookPayload{
		Event: "message",
		Payload: gowa.WebhookMessage{
			ID:            msgID,
			ChatJID:       testGroupJID,
			SenderJID:     senderJID,
			SenderName:    "Budi",
			Body:          body,
			MentionedJIDs: []string{testBotJID},
		},
	}
}

func TestCoordinator_DedupAndIgnores(t *testing.T) {
	gw := newFakeGowa()
	users := newFakeUsers()
	orgs := newFakeOrgs()
	ag := &fakeAgent{}

	parokiID := uuid.New()
	orgID := uuid.New()
	userID := uuid.New()
	orgs.orgsByJID[testGroupJID] = &OrgInfo{ID: orgID, ParokiID: parokiID, Name: "OMK"}
	orgs.members[orgID.String()+"|"+userID.String()] = true
	users.principals["+628123456789"] = authx.Principal{UserID: userID, Name: "Budi"}

	coord := NewCoordinator(context.Background(), gw, users, orgs, ag, slog.New(slog.DiscardHandler))
	defer func() { _ = coord.Shutdown(context.Background()) }()

	// Ignored: from_me
	pFromMe := mentionPayload("m-from-me", "628123456789@s.whatsapp.net", "halo")
	pFromMe.Payload.IsFromMe = true
	coord.HandleWebhook(pFromMe)

	// Ignored: @all without direct bot mention
	pAll := gowa.WebhookPayload{
		Event: "message",
		Payload: gowa.WebhookMessage{
			ID:        "m-all",
			ChatJID:   testGroupJID,
			SenderJID: "628123456789@s.whatsapp.net",
			Body:      "@all rapat besok",
		},
	}
	coord.HandleWebhook(pAll)

	// Ignored: non-group chat
	pDM := mentionPayload("m-dm", "628123456789@s.whatsapp.net", "halo")
	pDM.Payload.ChatJID = "628123456789@s.whatsapp.net"
	coord.HandleWebhook(pDM)

	// Valid mention sent twice with same message ID -> deduplicated to 1 turn
	pValid := mentionPayload("m-dup", "628123456789@s.whatsapp.net", "@Gabriel kapan rapat?")
	coord.HandleWebhook(pValid)
	coord.HandleWebhook(pValid)

	sent := waitForSentCount(t, gw, 1)
	require.Len(t, sent, 1)
	assert.Equal(t, "m-dup", sent[0].ReplyTo)
	assert.Equal(t, 1, ag.callCount())
}

func TestCoordinator_LinkFlowAndRateLimit(t *testing.T) {
	gw := newFakeGowa()
	users := newFakeUsers()
	orgs := newFakeOrgs()
	ag := &fakeAgent{}

	parokiID := uuid.New()
	orgID := uuid.New()
	adminID := uuid.New()
	memberID := uuid.New()
	orgs.bindCodes["DOMUS-ABC123"] = struct{ orgID, parokiID uuid.UUID }{orgID: orgID, parokiID: parokiID}
	users.principals["+628111111111"] = authx.Principal{UserID: adminID, Name: "Admin"}
	users.principals["+628222222222"] = authx.Principal{UserID: memberID, Name: "Member"}
	orgs.redeemFn = func(code, groupJID string, actorUserID uuid.UUID) (uuid.UUID, uuid.UUID, string, error) {
		if actorUserID != adminID {
			return uuid.Nil, uuid.Nil, "", errx.Forbidden("ORG_FORBIDDEN", "not admin")
		}
		if code == "DOMUS-CONFLICT" {
			return uuid.Nil, uuid.Nil, "", errx.Conflict("WHATSAPP_GROUP_ALREADY_LINKED", "conflict")
		}
		return orgID, parokiID, "OMK Paroki", nil
	}

	coord := NewCoordinator(context.Background(), gw, users, orgs, ag, slog.New(slog.DiscardHandler))
	defer func() { _ = coord.Shutdown(context.Background()) }()

	// 1. Invalid code
	coord.HandleWebhook(mentionPayload("link-1", "628111111111@s.whatsapp.net", "@Gabriel /link DOMUS-BAD"))
	sent := waitForSentCount(t, gw, 1)
	assert.Equal(t, msgLinkInvalidCode, sent[0].Message)

	// 2. Non-admin
	coord.HandleWebhook(mentionPayload("link-2", "628222222222@s.whatsapp.net", "@Gabriel /link DOMUS-ABC123"))
	sent = waitForSentCount(t, gw, 2)
	assert.Equal(t, msgLinkNotAdminOrUnlinked, sent[1].Message)

	// 3. Conflict
	orgs.bindCodes["DOMUS-CONFLICT"] = struct{ orgID, parokiID uuid.UUID }{orgID: orgID, parokiID: parokiID}
	coord.HandleWebhook(mentionPayload("link-3", "628111111111@s.whatsapp.net", "@Gabriel /link DOMUS-CONFLICT"))
	sent = waitForSentCount(t, gw, 3)
	assert.Equal(t, msgLinkConflict, sent[2].Message)

	// 4. Success
	coord.HandleWebhook(mentionPayload("link-4", "628111111111@s.whatsapp.net", "@Gabriel /link DOMUS-ABC123"))
	sent = waitForSentCount(t, gw, 4)
	assert.Equal(t, fmt.Sprintf(msgLinkSuccessFmt, "OMK Paroki"), sent[3].Message)

	// 5. Rate limit: 5 attempts per (group_jid, sender) per 15m; 6th+ is dropped silently.
	// Admin already used 3 attempts (link-1, link-3, link-4). 2 more allowed, 6th dropped.
	coord.HandleWebhook(mentionPayload("link-5", "628111111111@s.whatsapp.net", "@Gabriel /link DOMUS-ABC123"))
	coord.HandleWebhook(mentionPayload("link-6", "628111111111@s.whatsapp.net", "@Gabriel /link DOMUS-ABC123"))
	waitForSentCount(t, gw, 6)
	coord.HandleWebhook(mentionPayload("link-7", "628111111111@s.whatsapp.net", "@Gabriel /link DOMUS-ABC123"))
	require.NoError(t, coord.Shutdown(context.Background()))
	assert.Len(t, gw.sentMessages(), 6)
}

func TestCoordinator_UnverifiedSenderRateLimitedOnboarding(t *testing.T) {
	gw := newFakeGowa()
	users := newFakeUsers()
	orgs := newFakeOrgs()
	ag := &fakeAgent{}

	orgs.orgsByJID[testGroupJID] = &OrgInfo{ID: uuid.New(), ParokiID: uuid.New(), Name: "OMK"}

	coord := NewCoordinator(context.Background(), gw, users, orgs, ag, slog.New(slog.DiscardHandler))

	// Unresolved @lid sender (no sender_pn) -> onboarding reply once, second within 15m suppressed.
	coord.HandleWebhook(mentionPayload("unv-1", "999888777@lid", "@Gabriel halo"))
	coord.HandleWebhook(mentionPayload("unv-2", "999888777@lid", "@Gabriel halo lagi"))

	sent := waitForSentCount(t, gw, 1)
	require.NoError(t, coord.Shutdown(context.Background()))

	got := gw.sentMessages()
	require.Len(t, got, 1)
	assert.Equal(t, msgUnverifiedOnboarding, sent[0].Message)
	assert.Equal(t, 0, ag.callCount())
}

func TestCoordinator_PerOrgSerializationAndSelfCleanup(t *testing.T) {
	gw := newFakeGowa()
	users := newFakeUsers()
	orgs := newFakeOrgs()

	parokiID := uuid.New()
	orgID := uuid.New()
	userID := uuid.New()
	orgs.orgsByJID[testGroupJID] = &OrgInfo{ID: orgID, ParokiID: parokiID, Name: "OMK"}
	orgs.members[orgID.String()+"|"+userID.String()] = true
	users.principals["+628123456789"] = authx.Principal{UserID: userID, Name: "Budi"}

	var inFlight atomic.Int32
	var maxConcurrent atomic.Int32
	ag := &fakeAgent{
		turnFn: func(_ context.Context, p authx.Principal, req GroupTurnRequest) (string, error) {
			assert.Equal(t, "whatsapp_group", p.Channel)
			cur := inFlight.Add(1)
			for {
				prev := maxConcurrent.Load()
				if cur <= prev || maxConcurrent.CompareAndSwap(prev, cur) {
					break
				}
			}
			time.Sleep(40 * time.Millisecond)
			inFlight.Add(-1)
			return "reply-" + req.MessageID, nil
		},
	}

	coord := NewCoordinator(context.Background(), gw, users, orgs, ag, slog.New(slog.DiscardHandler))

	for i := 0; i < 4; i++ {
		coord.HandleWebhook(mentionPayload(fmt.Sprintf("ser-%d", i), "628123456789@s.whatsapp.net", "@Gabriel cek"))
	}

	waitForSentCount(t, gw, 4)
	require.NoError(t, coord.Shutdown(context.Background()))

	assert.Equal(t, int32(1), maxConcurrent.Load(), "concurrent mentions in same org must serialize")
	coord.gatesMu.Lock()
	assert.Empty(t, coord.gates, "gate entry must self-delete when waiters == 0")
	coord.gatesMu.Unlock()
}

func TestCoordinator_MediaHandlingAndBusyReply(t *testing.T) {
	gw := newFakeGowa()
	users := newFakeUsers()
	orgs := newFakeOrgs()
	ag := &fakeAgent{}

	parokiID := uuid.New()
	orgID := uuid.New()
	userID := uuid.New()
	orgs.orgsByJID[testGroupJID] = &OrgInfo{ID: orgID, ParokiID: parokiID, Name: "OMK"}
	orgs.members[orgID.String()+"|"+userID.String()] = true
	users.principals["+628123456789"] = authx.Principal{UserID: userID, Name: "Budi"}

	coord := NewCoordinator(context.Background(), gw, users, orgs, ag, slog.New(slog.DiscardHandler))
	defer func() { _ = coord.Shutdown(context.Background()) }()

	// 1. Unsupported media (audio) -> notice, skip LLM
	pAudio := mentionPayload("med-audio", "628123456789@s.whatsapp.net", "@Gabriel dengar ini")
	pAudio.Payload.Media = &gowa.MediaAttachment{Type: "audio", MimeType: "audio/ogg"}
	coord.HandleWebhook(pAudio)
	sent := waitForSentCount(t, gw, 1)
	assert.Equal(t, msgUnsupportedMedia, sent[0].Message)
	assert.Equal(t, 0, ag.callCount())

	// 2. Oversized media -> error notice, skip LLM
	gw.mu.Lock()
	gw.mediaErr = gowa.ErrMediaTooLarge
	gw.mu.Unlock()
	pBig := mentionPayload("med-big", "628123456789@s.whatsapp.net", "@Gabriel baca ini")
	pBig.Payload.Media = &gowa.MediaAttachment{Type: "image", URL: "https://gowa.local/img.png"}
	coord.HandleWebhook(pBig)
	sent = waitForSentCount(t, gw, 2)
	assert.Equal(t, msgInvalidMedia, sent[1].Message)
	assert.Equal(t, 0, ag.callCount())

	// 3. Valid image -> downloaded, uploaded, passed to ExecuteGroupTurn; ErrSessionBusy -> busy reply
	gw.mu.Lock()
	gw.mediaErr = nil
	gw.mediaData = []byte("fake-png-bytes")
	gw.mu.Unlock()
	ag.mu.Lock()
	ag.turnFn = func(_ context.Context, _ authx.Principal, req GroupTurnRequest) (string, error) {
		require.Len(t, req.Attachments, 1)
		return "", errx.Conflict("AGENT_SESSION_BUSY", "busy")
	}
	ag.mu.Unlock()

	pImg := mentionPayload("med-ok", "628123456789@s.whatsapp.net", "@Gabriel lihat poster")
	pImg.Payload.Media = &gowa.MediaAttachment{Type: "image", URL: "https://gowa.local/poster.png", Filename: "poster.png"}
	coord.HandleWebhook(pImg)
	sent = waitForSentCount(t, gw, 3)
	assert.Equal(t, msgSessionBusy, sent[2].Message)
	assert.Equal(t, 1, ag.callCount())
}

func TestCoordinator_ChunkedReplyAndShutdownDrain(t *testing.T) {
	gw := newFakeGowa()
	users := newFakeUsers()
	orgs := newFakeOrgs()

	parokiID := uuid.New()
	orgID := uuid.New()
	userID := uuid.New()
	orgs.orgsByJID[testGroupJID] = &OrgInfo{ID: orgID, ParokiID: parokiID, Name: "OMK"}
	orgs.members[orgID.String()+"|"+userID.String()] = true
	users.principals["+628123456789"] = authx.Principal{UserID: userID, Name: "Budi"}

	longReply := strings.Repeat("a", 3000) + "\n\n" + strings.Repeat("b", 1200)
	started := make(chan struct{})
	ag := &fakeAgent{
		turnFn: func(ctx context.Context, _ authx.Principal, _ GroupTurnRequest) (string, error) {
			close(started)
			// Respect cancellation during Shutdown
			select {
			case <-time.After(30 * time.Millisecond):
				return longReply, nil
			case <-ctx.Done():
				return "", ctx.Err()
			}
		},
	}

	coord := NewCoordinator(context.Background(), gw, users, orgs, ag, slog.New(slog.DiscardHandler))
	coord.HandleWebhook(mentionPayload("long-1", "628123456789@s.whatsapp.net", "@Gabriel rangkum"))

	<-started
	sent := waitForSentCount(t, gw, 2)
	require.Len(t, sent, 2)
	assert.Equal(t, "long-1", sent[0].ReplyTo)
	assert.Equal(t, "", sent[1].ReplyTo)
	assert.LessOrEqual(t, utf8.RuneCountInString(sent[0].Message), maxReplyRunes)
	assert.LessOrEqual(t, utf8.RuneCountInString(sent[1].Message), maxReplyRunes)

	// Verify Shutdown drains cleanly and ignores subsequent webhooks.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	require.NoError(t, coord.Shutdown(shutdownCtx))

	coord.HandleWebhook(mentionPayload("after-shutdown", "628123456789@s.whatsapp.net", "@Gabriel halo"))
	assert.Equal(t, 1, ag.callCount())

	// Also verify chunkReply handles no-whitespace strings cleanly.
	chunks := chunkReply(strings.Repeat("x", 4000), maxReplyRunes)
	require.Len(t, chunks, 2)
	assert.Equal(t, maxReplyRunes, utf8.RuneCountInString(chunks[0]))
	assert.Equal(t, 200, utf8.RuneCountInString(chunks[1]))
	assert.False(t, errors.Is(context.Background().Err(), context.Canceled))
}
