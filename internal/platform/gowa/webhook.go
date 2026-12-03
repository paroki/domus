package gowa

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// ErrUnresolvedLID indicates a @lid sender JID without a valid fallback sender_pn.
var ErrUnresolvedLID = errors.New("gowa: @lid sender has no valid sender_pn")

var (
	massMentionRe    = regexp.MustCompile(`(?i)(?:^|\s)@(?:all|everyone)(?:\b|$)`)
	leadingMentionRe = regexp.MustCompile(`(?i)^(?:@(?:[0-9]+|gabriel)(?:\s+|$))+`)
)

// WebhookPayload is the standard GOWA (go-whatsapp-web-multidevice) webhook envelope.
type WebhookPayload struct {
	Event    string         `json:"event"`
	DeviceID string         `json:"device_id"`
	Payload  WebhookMessage `json:"payload"`
}

// QuotedMessage holds the quoted/replied-to message context from a GOWA webhook.
type QuotedMessage struct {
	ID          string `json:"id,omitempty"`
	Participant string `json:"participant,omitempty"`
	Body        string `json:"body,omitempty"`
}

// MediaAttachment holds normalized media metadata from a GOWA webhook message.
type MediaAttachment struct {
	Type     string `json:"type,omitempty"`
	URL      string `json:"url,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	Filename string `json:"filename,omitempty"`
	Caption  string `json:"caption,omitempty"`
}

// WebhookMessage is the normalized inbound message payload decoded by ParseWebhook.
type WebhookMessage struct {
	ID                string           `json:"id"`
	ChatJID           string           `json:"chat_jid"`
	SenderJID         string           `json:"sender_jid"`
	SenderPN          string           `json:"sender_pn,omitempty"`
	SenderName        string           `json:"sender_name,omitempty"`
	IsFromMe          bool             `json:"is_from_me"`
	Body              string           `json:"body"`
	Timestamp         string           `json:"timestamp,omitempty"`
	MentionedJIDs     []string         `json:"mentioned_jid,omitempty"`
	GroupMentions     bool             `json:"group_mentions,omitempty"`
	RepliedToID       string           `json:"replied_to_id,omitempty"`
	QuotedParticipant string           `json:"quoted_participant,omitempty"`
	QuotedMessage     *QuotedMessage   `json:"quoted_message,omitempty"`
	Media             *MediaAttachment `json:"media,omitempty"`
}

type rawWebhookEnvelope struct {
	Event    string          `json:"event"`
	DeviceID string          `json:"device_id"`
	Payload  json.RawMessage `json:"payload"`
}

type rawWebhookMessage struct {
	ID         string `json:"id"`
	MessageID  string `json:"message_id"`
	ChatID     string `json:"chat_id"`
	ChatJID    string `json:"chat_jid"`
	From       string `json:"from"`
	SenderID   string `json:"sender_id"`
	SenderJID  string `json:"sender_jid"`
	SenderPN   string `json:"sender_pn"`
	FromPN     string `json:"from_pn"`
	SenderName string `json:"sender_name"`
	PushName   string `json:"push_name"`
	FromName   string `json:"from_name"`
	IsFromMe   *bool  `json:"is_from_me"`
	FromMe     *bool  `json:"from_me"`
	Body       string `json:"body"`
	Content    string `json:"content"`
	Message    string `json:"message"`
	Text       string `json:"text"`
	Timestamp  string `json:"timestamp"`

	Mentions      []string `json:"mentions"`
	MentionedJID  []string `json:"mentioned_jid"`
	MentionedJIDs []string `json:"mentioned_jids"`

	GroupMentions *bool `json:"group_mentions"`
	Everyone      *bool `json:"everyone"`
	IsEveryone    *bool `json:"is_everyone"`

	RepliedToID        string          `json:"replied_to_id"`
	QuotedID           string          `json:"quoted_id"`
	QuotedMessageID    string          `json:"quoted_message_id"`
	QuotedParticipant  string          `json:"quoted_participant"`
	RepliedParticipant string          `json:"replied_to_participant"`
	QuotedMessage      json.RawMessage `json:"quoted_message"`

	MediaType string          `json:"media_type"`
	MediaURL  string          `json:"media_url"`
	MediaPath string          `json:"media_path"`
	URL       string          `json:"url"`
	MimeType  string          `json:"mime_type"`
	Mimetype  string          `json:"mimetype"`
	Filename  string          `json:"filename"`
	FileName  string          `json:"file_name"`
	Caption   string          `json:"caption"`
	Media     json.RawMessage `json:"media"`
	Image     json.RawMessage `json:"image"`
	Document  json.RawMessage `json:"document"`
	Video     json.RawMessage `json:"video"`
	Audio     json.RawMessage `json:"audio"`
	Sticker   json.RawMessage `json:"sticker"`
}

// ParseWebhook decodes a standard GOWA webhook JSON envelope with defensive field alias handling.
func ParseWebhook(body []byte) (WebhookPayload, error) {
	var env rawWebhookEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return WebhookPayload{}, err
	}

	out := WebhookPayload{
		Event:    strings.TrimSpace(env.Event),
		DeviceID: strings.TrimSpace(env.DeviceID),
	}

	if len(env.Payload) == 0 || string(env.Payload) == "null" {
		return out, nil
	}

	var raw rawWebhookMessage
	if err := json.Unmarshal(env.Payload, &raw); err != nil {
		return WebhookPayload{}, err
	}

	senderJID := firstNonEmpty(raw.SenderJID, raw.SenderID, raw.From)
	chatJID := firstNonEmpty(raw.ChatJID, raw.ChatID)
	if chatJID == "" {
		chatJID = senderJID
	}

	msg := WebhookMessage{
		ID:                firstNonEmpty(raw.ID, raw.MessageID),
		ChatJID:           chatJID,
		SenderJID:         senderJID,
		SenderPN:          firstNonEmpty(raw.SenderPN, raw.FromPN),
		SenderName:        firstNonEmpty(raw.SenderName, raw.PushName, raw.FromName),
		IsFromMe:          firstBool(raw.IsFromMe, raw.FromMe),
		Body:              firstNonEmpty(raw.Body, raw.Content, raw.Message, raw.Text),
		Timestamp:         strings.TrimSpace(raw.Timestamp),
		MentionedJIDs:     firstSlice(raw.MentionedJID, raw.Mentions, raw.MentionedJIDs),
		GroupMentions:     firstBool(raw.GroupMentions, raw.Everyone, raw.IsEveryone),
		RepliedToID:       firstNonEmpty(raw.RepliedToID, raw.QuotedID, raw.QuotedMessageID),
		QuotedParticipant: firstNonEmpty(raw.QuotedParticipant, raw.RepliedParticipant),
	}

	if len(raw.QuotedMessage) > 0 && string(raw.QuotedMessage) != "null" {
		var q struct {
			ID          string `json:"id"`
			MessageID   string `json:"message_id"`
			Participant string `json:"participant"`
			SenderJID   string `json:"sender_jid"`
			From        string `json:"from"`
			Body        string `json:"body"`
			Content     string `json:"content"`
			Text        string `json:"text"`
		}
		if err := json.Unmarshal(raw.QuotedMessage, &q); err == nil {
			qm := &QuotedMessage{
				ID:          firstNonEmpty(q.ID, q.MessageID, msg.RepliedToID),
				Participant: firstNonEmpty(q.Participant, q.SenderJID, q.From, msg.QuotedParticipant),
				Body:        firstNonEmpty(q.Body, q.Content, q.Text),
			}
			msg.QuotedMessage = qm
			if msg.RepliedToID == "" {
				msg.RepliedToID = qm.ID
			}
			if msg.QuotedParticipant == "" {
				msg.QuotedParticipant = qm.Participant
			}
		}
	}

	msg.Media = parseMediaAttachment(&raw)
	if msg.Body == "" && msg.Media != nil && msg.Media.Caption != "" {
		msg.Body = msg.Media.Caption
	}

	out.Payload = msg
	return out, nil
}

func parseMediaAttachment(raw *rawWebhookMessage) *MediaAttachment {
	typed := []struct {
		kind string
		raw  json.RawMessage
	}{
		{kind: "image", raw: raw.Image},
		{kind: "document", raw: raw.Document},
		{kind: "video", raw: raw.Video},
		{kind: "audio", raw: raw.Audio},
		{kind: "sticker", raw: raw.Sticker},
		{kind: raw.MediaType, raw: raw.Media},
	}

	for _, item := range typed {
		if len(item.raw) == 0 || string(item.raw) == "null" {
			continue
		}
		var asString string
		if json.Unmarshal(item.raw, &asString) == nil && strings.TrimSpace(asString) != "" {
			return &MediaAttachment{
				Type:     strings.TrimSpace(item.kind),
				URL:      strings.TrimSpace(asString),
				MimeType: firstNonEmpty(raw.MimeType, raw.Mimetype),
				Filename: firstNonEmpty(raw.Filename, raw.FileName),
				Caption:  strings.TrimSpace(raw.Caption),
			}
		}
		var obj struct {
			Type      string `json:"type"`
			MediaType string `json:"media_type"`
			URL       string `json:"url"`
			MediaURL  string `json:"media_url"`
			MediaPath string `json:"media_path"`
			Path      string `json:"path"`
			ID        string `json:"id"`
			MimeType  string `json:"mime_type"`
			Mimetype  string `json:"mimetype"`
			Filename  string `json:"filename"`
			FileName  string `json:"file_name"`
			Caption   string `json:"caption"`
		}
		if json.Unmarshal(item.raw, &obj) == nil {
			att := &MediaAttachment{
				Type:     firstNonEmpty(obj.Type, obj.MediaType, item.kind),
				URL:      firstNonEmpty(obj.URL, obj.MediaURL, obj.MediaPath, obj.Path, obj.ID),
				MimeType: firstNonEmpty(obj.MimeType, obj.Mimetype, raw.MimeType, raw.Mimetype),
				Filename: firstNonEmpty(obj.Filename, obj.FileName, raw.Filename, raw.FileName),
				Caption:  firstNonEmpty(obj.Caption, raw.Caption),
			}
			if att.URL != "" || att.MimeType != "" || att.Filename != "" || att.Type != "" {
				return att
			}
		}
	}

	flatURL := firstNonEmpty(raw.MediaURL, raw.MediaPath, raw.URL)
	flatMime := firstNonEmpty(raw.MimeType, raw.Mimetype)
	flatFile := firstNonEmpty(raw.Filename, raw.FileName)
	flatType := strings.TrimSpace(raw.MediaType)
	if flatURL != "" || flatMime != "" || flatFile != "" || flatType != "" {
		return &MediaAttachment{
			Type:     flatType,
			URL:      flatURL,
			MimeType: flatMime,
			Filename: flatFile,
			Caption:  strings.TrimSpace(raw.Caption),
		}
	}
	return nil
}

// IsGroupChat reports whether the message was received in a WhatsApp group (@g.us).
func (m WebhookMessage) IsGroupChat() bool {
	return strings.HasSuffix(strings.ToLower(strings.TrimSpace(m.ChatJID)), "@g.us")
}

// ExtractSenderPhone resolves the sender's canonical E.164 phone number (+62...) from SenderJID or SenderPN.
// For @lid senders, SenderPN is required.
func (m WebhookMessage) ExtractSenderPhone() (string, error) {
	return ExtractSenderPhone(m.SenderJID, m.SenderPN)
}

// ExtractSenderPhone resolves a canonical E.164 phone number from senderJID (@s.whatsapp.net or @lid + senderPN).
func ExtractSenderPhone(senderJID, senderPN string) (string, error) {
	rawJID := strings.TrimSpace(senderJID)
	rawPN := strings.TrimSpace(senderPN)

	if strings.HasSuffix(strings.ToLower(rawJID), "@lid") {
		if rawPN == "" {
			return "", ErrUnresolvedLID
		}
		e164, err := NormalizeJID(rawPN)
		if err != nil {
			return "", ErrUnresolvedLID
		}
		return e164, nil
	}

	if rawJID != "" {
		return NormalizeJID(rawJID)
	}
	if rawPN != "" {
		return NormalizeJID(rawPN)
	}
	return "", errors.New("gowa: sender JID and sender_pn are empty")
}

// HasDirectBotMention reports whether botJID is explicitly present in MentionedJIDs.
func (m WebhookMessage) HasDirectBotMention(botJID string) bool {
	want := canonicalJID(botJID)
	if want == "" {
		return false
	}
	for _, mentioned := range m.MentionedJIDs {
		if canonicalJID(mentioned) == want {
			return true
		}
	}
	return false
}

// IsReplyToBot reports whether the message quotes/replies to a message sent by botJID.
func (m WebhookMessage) IsReplyToBot(botJID string) bool {
	want := canonicalJID(botJID)
	if want == "" {
		return false
	}
	if canonicalJID(m.QuotedParticipant) == want {
		return true
	}
	if m.QuotedMessage != nil && canonicalJID(m.QuotedMessage.Participant) == want {
		return true
	}
	return false
}

// IsMassMention reports whether the message is a mass mention (@everyone/group_mentions or @all/@everyone in text)
// without botJID explicitly listed in MentionedJIDs.
func (m WebhookMessage) IsMassMention(botJID string) bool {
	if m.HasDirectBotMention(botJID) {
		return false
	}
	if m.GroupMentions {
		return true
	}
	return massMentionRe.MatchString(m.Body)
}

// ShouldTriggerBot reports whether an inbound message should wake the WhatsApp group bot.
func (m WebhookMessage) ShouldTriggerBot(botJID string) bool {
	if m.IsFromMe || !m.IsGroupChat() {
		return false
	}
	if m.IsMassMention(botJID) {
		return false
	}
	return m.HasDirectBotMention(botJID) || m.IsReplyToBot(botJID)
}

// ParseLinkCommand strips any leading native mention token (@<digits> or @Gabriel, case-insensitive)
// and parses a `/link <code>` command, returning the uppercase bind code.
func ParseLinkCommand(body string) (string, bool) {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return "", false
	}
	trimmed = leadingMentionRe.ReplaceAllString(trimmed, "")
	fields := strings.Fields(strings.TrimSpace(trimmed))
	if len(fields) < 2 {
		return "", false
	}
	if !strings.EqualFold(fields[0], "/link") {
		return "", false
	}
	code := strings.TrimSpace(fields[1])
	if code == "" {
		return "", false
	}
	return strings.ToUpper(code), true
}

func canonicalJID(jid string) string {
	raw := strings.ToLower(strings.TrimSpace(jid))
	if raw == "" {
		return ""
	}
	at := strings.Index(raw, "@")
	if at == -1 {
		return raw
	}
	local := raw[:at]
	domain := raw[at:]
	if colon := strings.Index(local, ":"); colon != -1 {
		local = local[:colon]
	}
	return local + domain
}

func firstBool(ptrs ...*bool) bool {
	for _, p := range ptrs {
		if p != nil {
			return *p
		}
	}
	return false
}

func firstSlice(slices ...[]string) []string {
	for _, s := range slices {
		if len(s) > 0 {
			return s
		}
	}
	return nil
}
