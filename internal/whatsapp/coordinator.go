package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/errx"
	"github.com/paroki/domus/internal/platform/gowa"
)

const (
	// Bucket is the S3 bucket owned by the whatsapp feature.
	Bucket = "whatsapp"

	// MaxMediaBytes is the maximum allowed WhatsApp media attachment size (20 MiB).
	MaxMediaBytes int64 = 20 << 20

	maxLLMSlots         = 16
	maxReplyRunes       = 3800
	historyLimit        = 15
	historyFetchTimeout = 3 * time.Second
	turnTimeout         = 90 * time.Second
	presenceInterval    = 15 * time.Second
	cleanupInterval     = 5 * time.Minute

	dedupTTL        = 10 * time.Minute
	dedupMaxEntries = 10000

	unverifiedTTL        = 15 * time.Minute
	unverifiedMaxEntries = 10000

	linkRateTTL        = 15 * time.Minute
	linkRateMaxEntries = 2000
	linkRateMaxCount   = 5
)

// Exact Indonesian bot reply templates (docs/designs/whatsapp_org_group.md).
const (
	msgLinkSuccessFmt         = "Grup WhatsApp berhasil dihubungkan ke organisasi %s. Sekarang anggota terverifikasi bisa mention @Gabriel di grup ini."
	msgLinkInvalidCode        = "Kode tautan tidak valid atau sudah kedaluwarsa. Buat kode baru di pengaturan organisasi Domus."
	msgLinkNotAdminOrUnlinked = "Hanya admin organisasi yang akun WhatsApp-nya sudah terhubung di Domus yang dapat menautkan grup."
	msgLinkConflict           = "Grup ini tidak dapat dihubungkan. Pastikan grup belum terhubung ke organisasi lain dan organisasi ini belum memiliki grup aktif."
	msgUnverifiedOnboarding   = "Halo! Untuk menggunakan Gabriel di grup ini, pastikan nomor WhatsApp Anda sudah ditautkan di profil Domus dan Anda terdaftar sebagai anggota organisasi ini."
	msgSessionBusy            = "Gabriel sedang memproses permintaan lain di grup ini. Coba lagi sebentar ya."
	msgUnsupportedMedia       = "Maaf, Gabriel di grup WhatsApp saat ini hanya mendukung teks, gambar, dan PDF."
	msgInvalidMedia           = "Maaf, lampiran tidak dapat diproses (maksimal 20 MB, format JPG/PNG/WebP/PDF)."
)

// GowaClient defines the narrow GOWA REST operations used by Coordinator.
type GowaClient interface {
	GetDeviceInfo(ctx context.Context) (string, error)
	GetChatMessages(ctx context.Context, groupJID string, limit int) ([]gowa.ChatMessage, error)
	DownloadMedia(ctx context.Context, mediaURLOrID string, maxBytes int64) ([]byte, error)
	SendMessageReply(ctx context.Context, target, message, replyMessageID string) error
	SendChatPresence(ctx context.Context, target, action string) error
}

// UserResolver resolves linked WhatsApp channel identities into Domus principals.
type UserResolver interface {
	ResolveByChannel(ctx context.Context, provider, subject string, overrideParokiID uuid.UUID) (authx.Principal, error)
}

// OrgInfo holds the organization metadata needed by Coordinator.
type OrgInfo struct {
	ID                  uuid.UUID
	ParokiID            uuid.UUID
	Jenis               string
	Name                string
	Description         string
	WhatsAppAgentPrompt string
}

// OrgService defines the narrow organization operations used by Coordinator.
type OrgService interface {
	LookupActiveBindCode(ctx context.Context, code string) (orgID, parokiID uuid.UUID, err error)
	RedeemWhatsAppBindCode(ctx context.Context, code, groupJID string, actorUserID uuid.UUID) (orgID, parokiID uuid.UUID, orgName string, err error)
	GetByWhatsAppGroupJID(ctx context.Context, groupJID string) (*OrgInfo, error)
	IsMember(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
}

// RecentGroupMessage represents an ephemeral WhatsApp group message for turn context.
type RecentGroupMessage struct {
	SenderName string
	Content    string
	Timestamp  time.Time
	IsFromBot  bool
}

// QuotedMessage represents the quoted/replied-to message in a WhatsApp group turn.
type QuotedMessage struct {
	SenderName string
	Content    string
}

// AttachmentInput describes an uploaded attachment passed to AgentService.
type AttachmentInput struct {
	Filename  string
	MimeType  string
	SizeBytes int64
	S3Key     string
}

// UploadedFile holds the metadata returned by AgentService.UploadGroupFile.
type UploadedFile struct {
	Filename  string
	MimeType  string
	SizeBytes int64
	S3Key     string
}

// GroupTurnRequest is the narrow input for executing an AI turn on a WhatsApp group session.
type GroupTurnRequest struct {
	OrgID          uuid.UUID
	OrgName        string
	OrgJenis       string
	OrgDescription string
	OrgAgentPrompt string
	SenderName     string
	MessageID      string
	Text           string
	Quoted         *QuotedMessage
	RecentMessages []RecentGroupMessage
	Attachments    []AttachmentInput
}

// AgentService defines the narrow agent operations used by Coordinator.
type AgentService interface {
	ExecuteGroupTurn(ctx context.Context, p authx.Principal, req GroupTurnRequest) (string, error)
	UploadGroupFile(ctx context.Context, p authx.Principal, filename string, data []byte) (UploadedFile, error)
}

type orgGate struct {
	sem     chan struct{}
	waiters int
}

// Coordinator handles inbound GOWA WhatsApp group webhooks asynchronously.
type Coordinator struct {
	gowa   GowaClient
	users  UserResolver
	orgs   OrgService
	agent  AgentService
	logger *slog.Logger

	runCtx     context.Context
	cancel     context.CancelFunc
	shutdownMu sync.RWMutex
	closed     bool
	wg         sync.WaitGroup

	botJIDMu sync.Mutex
	botJID   string

	gatesMu sync.Mutex
	gates   map[uuid.UUID]*orgGate

	llmSem chan struct{}

	// ponytail: single-replica in-memory TTL maps; move to Redis when scaling beyond 1 backend replica.
	dedup             *ttlLimiter
	unverifiedLimiter *ttlLimiter
	linkLimiter       *ttlLimiter
}

// NewCoordinator constructs a Coordinator and starts its background TTL cleanup sweep.
func NewCoordinator(
	runCtx context.Context,
	gowaClient GowaClient,
	users UserResolver,
	orgs OrgService,
	agentSvc AgentService,
	logger *slog.Logger,
) *Coordinator {
	if runCtx == nil {
		runCtx = context.Background()
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	ctx, cancel := context.WithCancel(runCtx)
	c := &Coordinator{
		gowa:              gowaClient,
		users:             users,
		orgs:              orgs,
		agent:             agentSvc,
		logger:            logger,
		runCtx:            ctx,
		cancel:            cancel,
		gates:             make(map[uuid.UUID]*orgGate),
		llmSem:            make(chan struct{}, maxLLMSlots),
		dedup:             newTTLLimiter(dedupTTL, dedupMaxEntries, 1, time.Now),
		unverifiedLimiter: newTTLLimiter(unverifiedTTL, unverifiedMaxEntries, 1, time.Now),
		linkLimiter:       newTTLLimiter(linkRateTTL, linkRateMaxEntries, linkRateMaxCount, time.Now),
	}

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		c.runCleanupLoop()
	}()

	return c
}

// HandleWebhook dispatches an inbound GOWA webhook asynchronously without blocking the HTTP request.
func (c *Coordinator) HandleWebhook(payload gowa.WebhookPayload) {
	if c == nil {
		return
	}
	c.shutdownMu.RLock()
	if c.closed || c.runCtx.Err() != nil {
		c.shutdownMu.RUnlock()
		return
	}
	c.wg.Add(1)
	c.shutdownMu.RUnlock()

	go func() {
		defer c.wg.Done()
		c.processWebhook(c.runCtx, payload)
	}()
}

// Shutdown cancels in-flight workers and waits until they drain or ctx expires.
func (c *Coordinator) Shutdown(ctx context.Context) error {
	if c == nil {
		return nil
	}
	c.shutdownMu.Lock()
	if !c.closed {
		c.closed = true
		c.cancel()
	}
	c.shutdownMu.Unlock()

	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Coordinator) runCleanupLoop() {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-c.runCtx.Done():
			return
		case now := <-ticker.C:
			c.dedup.Sweep(now)
			c.unverifiedLimiter.Sweep(now)
			c.linkLimiter.Sweep(now)
		}
	}
}

func (c *Coordinator) processWebhook(ctx context.Context, payload gowa.WebhookPayload) {
	if payload.Event != "" && !strings.EqualFold(payload.Event, "message") {
		return
	}
	msg := payload.Payload
	if msg.IsFromMe || !msg.IsGroupChat() {
		return
	}
	if msgID := strings.TrimSpace(msg.ID); msgID != "" {
		if !c.dedup.Allow(msgID) {
			return
		}
	}

	botJID, err := c.getBotJID(ctx)
	if err != nil {
		c.logger.WarnContext(ctx, "whatsapp: failed to resolve bot JID", "error", err)
		return
	}
	if !msg.ShouldTriggerBot(botJID) {
		return
	}

	if code, ok := gowa.ParseLinkCommand(msg.Body); ok {
		c.handleLinkCommand(ctx, msg, code)
		return
	}
	c.handleGroupMention(ctx, msg, botJID)
}

func (c *Coordinator) getBotJID(ctx context.Context) (string, error) {
	c.botJIDMu.Lock()
	defer c.botJIDMu.Unlock()
	if c.botJID != "" {
		return c.botJID, nil
	}

	infoCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	jid, err := c.gowa.GetDeviceInfo(infoCtx)
	if err != nil {
		return "", err
	}
	jid = strings.TrimSpace(jid)
	if jid == "" {
		return "", errors.New("whatsapp: empty bot JID from GetDeviceInfo")
	}
	c.botJID = jid
	return jid, nil
}

func (c *Coordinator) handleLinkCommand(ctx context.Context, msg gowa.WebhookMessage, code string) {
	rateKey := strings.TrimSpace(msg.ChatJID) + "|" + senderRateKey(msg)
	if !c.linkLimiter.Allow(rateKey) {
		return
	}

	e164, err := msg.ExtractSenderPhone()
	if err != nil {
		c.sendReply(ctx, msg.ChatJID, msgLinkNotAdminOrUnlinked, msg.ID)
		return
	}

	_, parokiID, err := c.orgs.LookupActiveBindCode(ctx, code)
	if err != nil {
		if isErrCode(err, "WHATSAPP_BIND_CODE_INVALID") {
			c.sendReply(ctx, msg.ChatJID, msgLinkInvalidCode, msg.ID)
			return
		}
		c.logger.WarnContext(ctx, "whatsapp: lookup bind code failed", "error", err)
		return
	}

	principal, err := c.users.ResolveByChannel(ctx, "whatsapp", e164, parokiID)
	if err != nil {
		c.sendReply(ctx, msg.ChatJID, msgLinkNotAdminOrUnlinked, msg.ID)
		return
	}

	_, _, orgName, err := c.orgs.RedeemWhatsAppBindCode(ctx, code, msg.ChatJID, principal.UserID)
	if err != nil {
		switch {
		case isErrCode(err, "ORG_FORBIDDEN"):
			c.sendReply(ctx, msg.ChatJID, msgLinkNotAdminOrUnlinked, msg.ID)
		case isErrCode(err, "WHATSAPP_GROUP_ALREADY_LINKED"):
			c.sendReply(ctx, msg.ChatJID, msgLinkConflict, msg.ID)
		case isErrCode(err, "WHATSAPP_BIND_CODE_INVALID"):
			c.sendReply(ctx, msg.ChatJID, msgLinkInvalidCode, msg.ID)
		default:
			c.logger.WarnContext(ctx, "whatsapp: redeem bind code failed", "error", err)
		}
		return
	}

	c.sendReply(ctx, msg.ChatJID, fmt.Sprintf(msgLinkSuccessFmt, orgName), msg.ID)
}

func (c *Coordinator) handleGroupMention(ctx context.Context, msg gowa.WebhookMessage, botJID string) {
	orgInfo, err := c.orgs.GetByWhatsAppGroupJID(ctx, msg.ChatJID)
	if err != nil || orgInfo == nil {
		return
	}

	e164, err := msg.ExtractSenderPhone()
	if err != nil {
		c.sendUnverifiedOnboarding(ctx, msg)
		return
	}

	principal, err := c.users.ResolveByChannel(ctx, "whatsapp", e164, orgInfo.ParokiID)
	if err != nil {
		c.sendUnverifiedOnboarding(ctx, msg)
		return
	}

	isMember, err := c.orgs.IsMember(ctx, orgInfo.ID, principal.UserID)
	if err != nil {
		c.logger.WarnContext(ctx, "whatsapp: check org membership failed", "org_id", orgInfo.ID, "error", err)
		return
	}
	if !isMember {
		c.sendUnverifiedOnboarding(ctx, msg)
		return
	}
	principal.Channel = "whatsapp_group"

	releaseGate, ok := c.acquireOrgGate(ctx, orgInfo.ID)
	if !ok {
		return
	}
	defer releaseGate()

	// Re-check org link after waiting in gate in case the group was unlinked while queued.
	orgInfo, err = c.orgs.GetByWhatsAppGroupJID(ctx, msg.ChatJID)
	if err != nil || orgInfo == nil {
		return
	}

	select {
	case c.llmSem <- struct{}{}:
		defer func() { <-c.llmSem }()
	case <-ctx.Done():
		return
	}

	attachments, ok := c.processTriggerMedia(ctx, principal, msg)
	if !ok {
		return
	}

	stopPresence := c.startComposingPresence(ctx, msg.ChatJID)
	defer stopPresence()

	recent := c.fetchRecentMessages(ctx, msg.ChatJID, botJID)
	req := buildGroupTurnRequest(orgInfo, principal, msg, botJID, recent, attachments)

	turnCtx, cancelTurn := context.WithTimeout(ctx, turnTimeout)
	defer cancelTurn()

	reply, err := c.agent.ExecuteGroupTurn(turnCtx, principal, req)
	stopPresence()
	if err != nil {
		if isErrCode(err, "AGENT_SESSION_BUSY") {
			c.sendReply(ctx, msg.ChatJID, msgSessionBusy, msg.ID)
			return
		}
		c.logger.WarnContext(ctx, "whatsapp: execute group turn failed", "org_id", orgInfo.ID, "error", err)
		return
	}

	c.sendChunkedReply(ctx, msg.ChatJID, reply, msg.ID)
}

func (c *Coordinator) sendUnverifiedOnboarding(ctx context.Context, msg gowa.WebhookMessage) {
	rateKey := strings.TrimSpace(msg.ChatJID) + "|" + senderRateKey(msg)
	if !c.unverifiedLimiter.Allow(rateKey) {
		return
	}
	c.sendReply(ctx, msg.ChatJID, msgUnverifiedOnboarding, msg.ID)
}

func (c *Coordinator) acquireOrgGate(ctx context.Context, orgID uuid.UUID) (func(), bool) {
	c.gatesMu.Lock()
	gate, ok := c.gates[orgID]
	if !ok {
		gate = &orgGate{sem: make(chan struct{}, 1)}
		c.gates[orgID] = gate
	}
	gate.waiters++
	c.gatesMu.Unlock()

	releaseWaiter := func() {
		c.gatesMu.Lock()
		gate.waiters--
		if gate.waiters == 0 {
			delete(c.gates, orgID)
		}
		c.gatesMu.Unlock()
	}

	select {
	case gate.sem <- struct{}{}:
		return func() {
			<-gate.sem
			releaseWaiter()
		}, true
	case <-ctx.Done():
		releaseWaiter()
		return nil, false
	}
}

func (c *Coordinator) processTriggerMedia(
	ctx context.Context,
	principal authx.Principal,
	msg gowa.WebhookMessage,
) ([]AttachmentInput, bool) {
	if msg.Media == nil {
		return nil, true
	}

	mediaType := strings.ToLower(strings.TrimSpace(msg.Media.Type))
	mimeType := strings.ToLower(strings.TrimSpace(msg.Media.MimeType))
	if isUnsupportedMediaType(mediaType, mimeType) {
		c.sendReply(ctx, msg.ChatJID, msgUnsupportedMedia, msg.ID)
		return nil, false
	}

	mediaTarget := strings.TrimSpace(msg.Media.URL)
	if mediaTarget == "" {
		mediaTarget = strings.TrimSpace(msg.ID)
	}
	data, err := c.gowa.DownloadMedia(ctx, mediaTarget, MaxMediaBytes)
	if err != nil {
		c.logger.WarnContext(ctx, "whatsapp: download media failed", "message_id", msg.ID, "error", err)
		c.sendReply(ctx, msg.ChatJID, msgInvalidMedia, msg.ID)
		return nil, false
	}

	filename := strings.TrimSpace(msg.Media.Filename)
	if filename == "" {
		filename = defaultAttachmentFilename(mediaType, mimeType)
	}
	uploaded, err := c.agent.UploadGroupFile(ctx, principal, filename, data)
	if err != nil {
		c.logger.WarnContext(ctx, "whatsapp: upload group media failed", "message_id", msg.ID, "error", err)
		c.sendReply(ctx, msg.ChatJID, msgInvalidMedia, msg.ID)
		return nil, false
	}

	return []AttachmentInput{{
		Filename:  uploaded.Filename,
		MimeType:  uploaded.MimeType,
		SizeBytes: uploaded.SizeBytes,
		S3Key:     uploaded.S3Key,
	}}, true
}

func (c *Coordinator) startComposingPresence(ctx context.Context, groupJID string) func() {
	pCtx, cancel := context.WithCancel(ctx)
	var once sync.Once
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = c.gowa.SendChatPresence(pCtx, groupJID, "composing")
		ticker := time.NewTicker(presenceInterval)
		defer ticker.Stop()
		for {
			select {
			case <-pCtx.Done():
				return
			case <-ticker.C:
				_ = c.gowa.SendChatPresence(pCtx, groupJID, "composing")
			}
		}
	}()
	return func() {
		once.Do(func() {
			cancel()
			wg.Wait()
		})
	}
}

func (c *Coordinator) fetchRecentMessages(ctx context.Context, groupJID, botJID string) []RecentGroupMessage {
	histCtx, cancel := context.WithTimeout(ctx, historyFetchTimeout)
	defer cancel()

	raw, err := c.gowa.GetChatMessages(histCtx, groupJID, historyLimit)
	if err != nil {
		c.logger.WarnContext(ctx, "whatsapp: fetch recent chat messages failed", "group_jid", groupJID, "error", err)
		return nil
	}

	botCanon := canonicalJID(botJID)
	out := make([]RecentGroupMessage, 0, len(raw))
	for _, m := range raw {
		name := strings.TrimSpace(m.SenderName)
		if name == "" {
			name = "Anggota"
		}
		isBot := m.IsFromMe || (botCanon != "" && canonicalJID(m.SenderJID) == botCanon)
		var ts time.Time
		if rawTS := strings.TrimSpace(m.Timestamp); rawTS != "" {
			if parsed, pErr := time.Parse(time.RFC3339Nano, rawTS); pErr == nil {
				ts = parsed
			} else if parsed, pErr := time.Parse(time.RFC3339, rawTS); pErr == nil {
				ts = parsed
			}
		}
		out = append(out, RecentGroupMessage{
			SenderName: name,
			Content:    m.Content,
			Timestamp:  ts,
			IsFromBot:  isBot,
		})
	}
	return out
}

func (c *Coordinator) sendReply(ctx context.Context, groupJID, text, replyToID string) {
	if err := c.gowa.SendMessageReply(ctx, groupJID, text, replyToID); err != nil {
		c.logger.WarnContext(ctx, "whatsapp: send reply failed", "group_jid", groupJID, "error", err)
	}
}

func (c *Coordinator) sendChunkedReply(ctx context.Context, groupJID, text, replyToID string) {
	chunks := chunkReply(text, maxReplyRunes)
	for i, chunk := range chunks {
		quoteID := ""
		if i == 0 {
			quoteID = replyToID
		}
		c.sendReply(ctx, groupJID, chunk, quoteID)
	}
}

func buildGroupTurnRequest(
	orgInfo *OrgInfo,
	principal authx.Principal,
	msg gowa.WebhookMessage,
	botJID string,
	recent []RecentGroupMessage,
	attachments []AttachmentInput,
) GroupTurnRequest {
	senderName := strings.TrimSpace(msg.SenderName)
	if senderName == "" {
		senderName = strings.TrimSpace(principal.Name)
	}
	if senderName == "" {
		senderName = "Anggota"
	}

	text := strings.TrimSpace(msg.Body)
	if text == "" && msg.Media != nil {
		text = strings.TrimSpace(msg.Media.Caption)
	}

	var quoted *QuotedMessage
	if msg.QuotedMessage != nil && strings.TrimSpace(msg.QuotedMessage.Body) != "" {
		qSender := "Anggota"
		if msg.IsReplyToBot(botJID) {
			qSender = "Gabriel"
		}
		quoted = &QuotedMessage{
			SenderName: qSender,
			Content:    msg.QuotedMessage.Body,
		}
	}

	return GroupTurnRequest{
		OrgID:          orgInfo.ID,
		OrgName:        orgInfo.Name,
		OrgJenis:       orgInfo.Jenis,
		OrgDescription: orgInfo.Description,
		OrgAgentPrompt: orgInfo.WhatsAppAgentPrompt,
		SenderName:     senderName,
		MessageID:      msg.ID,
		Text:           text,
		Quoted:         quoted,
		RecentMessages: recent,
		Attachments:    attachments,
	}
}

func isUnsupportedMediaType(mediaType, mimeType string) bool {
	switch mediaType {
	case "audio", "ptt", "video", "sticker":
		return true
	}
	return strings.HasPrefix(mimeType, "audio/") || strings.HasPrefix(mimeType, "video/")
}

func defaultAttachmentFilename(mediaType, mimeType string) string {
	if strings.Contains(mimeType, "pdf") || mediaType == "document" {
		return "attachment.pdf"
	}
	if strings.Contains(mimeType, "png") {
		return "attachment.png"
	}
	if strings.Contains(mimeType, "webp") {
		return "attachment.webp"
	}
	return "attachment.jpg"
}

func senderRateKey(msg gowa.WebhookMessage) string {
	if s := strings.TrimSpace(msg.SenderJID); s != "" {
		return s
	}
	return strings.TrimSpace(msg.SenderPN)
}

func canonicalJID(jid string) string {
	raw := strings.ToLower(strings.TrimSpace(jid))
	at := strings.Index(raw, "@")
	if at == -1 {
		return raw
	}
	local := raw[:at]
	if colon := strings.Index(local, ":"); colon != -1 {
		local = local[:colon]
	}
	return local + raw[at:]
}

func isErrCode(err error, code string) bool {
	var e *errx.Error
	return errors.As(err, &e) && e.Code == code
}

func chunkReply(text string, maxRunes int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if maxRunes <= 0 || utf8.RuneCountInString(text) <= maxRunes {
		return []string{text}
	}

	runes := []rune(text)
	var chunks []string
	for len(runes) > 0 {
		if len(runes) <= maxRunes {
			if s := strings.TrimSpace(string(runes)); s != "" {
				chunks = append(chunks, s)
			}
			break
		}

		splitAt := findSplitIndex(runes[:maxRunes])
		part := strings.TrimSpace(string(runes[:splitAt]))
		if part != "" {
			chunks = append(chunks, part)
		}
		runes = []rune(strings.TrimLeft(string(runes[splitAt:]), " \t\r\n"))
	}
	return chunks
}

func findSplitIndex(window []rune) int {
	n := len(window)
	minSplit := n / 2

	// Prefer paragraph boundary (\n\n), then line boundary (\n), then space.
	for i := n - 1; i >= minSplit; i-- {
		if i > 0 && window[i] == '\n' && window[i-1] == '\n' {
			return i + 1
		}
	}
	for i := n - 1; i >= minSplit; i-- {
		if window[i] == '\n' {
			return i + 1
		}
	}
	for i := n - 1; i >= minSplit; i-- {
		if window[i] == ' ' {
			return i + 1
		}
	}
	return n
}

type ttlEntry struct {
	count     int
	expiresAt time.Time
}

// ponytail: single-replica in-memory TTL map; replace with Redis when scaling horizontally.
type ttlLimiter struct {
	mu         sync.Mutex
	ttl        time.Duration
	maxEntries int
	maxCount   int
	now        func() time.Time
	entries    map[string]ttlEntry
}

func newTTLLimiter(ttl time.Duration, maxEntries, maxCount int, now func() time.Time) *ttlLimiter {
	if now == nil {
		now = time.Now
	}
	return &ttlLimiter{
		ttl:        ttl,
		maxEntries: maxEntries,
		maxCount:   maxCount,
		now:        now,
		entries:    make(map[string]ttlEntry),
	}
}

func (l *ttlLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if ent, ok := l.entries[key]; ok && now.Before(ent.expiresAt) {
		if ent.count >= l.maxCount {
			return false
		}
		ent.count++
		l.entries[key] = ent
		return true
	}

	if len(l.entries) >= l.maxEntries {
		l.sweepLocked(now)
		if len(l.entries) >= l.maxEntries {
			for k := range l.entries {
				delete(l.entries, k)
				break
			}
		}
	}

	l.entries[key] = ttlEntry{
		count:     1,
		expiresAt: now.Add(l.ttl),
	}
	return true
}

func (l *ttlLimiter) Sweep(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweepLocked(now)
}

func (l *ttlLimiter) sweepLocked(now time.Time) {
	for k, ent := range l.entries {
		if !now.Before(ent.expiresAt) {
			delete(l.entries, k)
		}
	}
}
