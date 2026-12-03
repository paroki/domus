package gowa_test

import (
	"testing"

	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseWebhook_FieldAliases(t *testing.T) {
	t.Run("standard fields with quoted_message", func(t *testing.T) {
		raw := []byte(`{
			"event": "message",
			"device_id": "dev-1",
			"payload": {
				"id": "msg-1",
				"chat_id": "120363000111222@g.us",
				"from": "628123456789@s.whatsapp.net",
				"sender_name": "Budi",
				"is_from_me": false,
				"body": "Halo @Gabriel",
				"mentioned_jid": ["628999000111@s.whatsapp.net"],
				"quoted_message": {
					"id": "msg-0",
					"participant": "628999000111:1@s.whatsapp.net",
					"body": "Pesan sebelumnya"
				}
			}
		}`)
		wh, err := gowa.ParseWebhook(raw)
		require.NoError(t, err)
		assert.Equal(t, "message", wh.Event)
		assert.Equal(t, "dev-1", wh.DeviceID)
		assert.Equal(t, "msg-1", wh.Payload.ID)
		assert.Equal(t, "120363000111222@g.us", wh.Payload.ChatJID)
		assert.Equal(t, "628123456789@s.whatsapp.net", wh.Payload.SenderJID)
		assert.Equal(t, "Budi", wh.Payload.SenderName)
		assert.False(t, wh.Payload.IsFromMe)
		assert.Equal(t, "Halo @Gabriel", wh.Payload.Body)
		assert.Equal(t, []string{"628999000111@s.whatsapp.net"}, wh.Payload.MentionedJIDs)
		assert.Equal(t, "msg-0", wh.Payload.RepliedToID)
		assert.Equal(t, "628999000111:1@s.whatsapp.net", wh.Payload.QuotedParticipant)
		require.NotNil(t, wh.Payload.QuotedMessage)
		assert.Equal(t, "Pesan sebelumnya", wh.Payload.QuotedMessage.Body)
	})

	t.Run("defensive aliases from_me, mentions, sender_id, chat_jid, from_pn, content", func(t *testing.T) {
		raw := []byte(`{
			"event": "message",
			"device_id": "dev-2",
			"payload": {
				"message_id": "msg-2",
				"chat_jid": "120363000111222@g.us",
				"sender_id": "9988776655@lid",
				"from_pn": "628111222333",
				"push_name": "Sari",
				"from_me": true,
				"content": "Isi pesan",
				"mentions": ["628999000111@s.whatsapp.net"],
				"replied_to_id": "msg-prev",
				"quoted_participant": "628999000111@s.whatsapp.net"
			}
		}`)
		wh, err := gowa.ParseWebhook(raw)
		require.NoError(t, err)
		assert.Equal(t, "msg-2", wh.Payload.ID)
		assert.Equal(t, "120363000111222@g.us", wh.Payload.ChatJID)
		assert.Equal(t, "9988776655@lid", wh.Payload.SenderJID)
		assert.Equal(t, "628111222333", wh.Payload.SenderPN)
		assert.Equal(t, "Sari", wh.Payload.SenderName)
		assert.True(t, wh.Payload.IsFromMe)
		assert.Equal(t, "Isi pesan", wh.Payload.Body)
		assert.Equal(t, []string{"628999000111@s.whatsapp.net"}, wh.Payload.MentionedJIDs)
		assert.Equal(t, "msg-prev", wh.Payload.RepliedToID)
		assert.Equal(t, "628999000111@s.whatsapp.net", wh.Payload.QuotedParticipant)
	})

	t.Run("media nested image and document objects", func(t *testing.T) {
		rawImg := []byte(`{
			"event": "message",
			"payload": {
				"id": "msg-img",
				"chat_id": "120363000111222@g.us",
				"from": "628123456789@s.whatsapp.net",
				"image": {
					"url": "statics/media/photo.jpg",
					"mime_type": "image/jpeg",
					"caption": "Tolong baca ini"
				}
			}
		}`)
		wh, err := gowa.ParseWebhook(rawImg)
		require.NoError(t, err)
		require.NotNil(t, wh.Payload.Media)
		assert.Equal(t, "image", wh.Payload.Media.Type)
		assert.Equal(t, "statics/media/photo.jpg", wh.Payload.Media.URL)
		assert.Equal(t, "image/jpeg", wh.Payload.Media.MimeType)
		assert.Equal(t, "Tolong baca ini", wh.Payload.Body)

		rawDoc := []byte(`{
			"event": "message",
			"payload": {
				"id": "msg-doc",
				"chat_id": "120363000111222@g.us",
				"from": "628123456789@s.whatsapp.net",
				"document": {
					"media_path": "/statics/doc.pdf",
					"mimetype": "application/pdf",
					"filename": "laporan.pdf"
				}
			}
		}`)
		whDoc, err := gowa.ParseWebhook(rawDoc)
		require.NoError(t, err)
		require.NotNil(t, whDoc.Payload.Media)
		assert.Equal(t, "document", whDoc.Payload.Media.Type)
		assert.Equal(t, "/statics/doc.pdf", whDoc.Payload.Media.URL)
		assert.Equal(t, "application/pdf", whDoc.Payload.Media.MimeType)
		assert.Equal(t, "laporan.pdf", whDoc.Payload.Media.Filename)
	})

	t.Run("malformed json returns error", func(t *testing.T) {
		_, err := gowa.ParseWebhook([]byte(`{invalid`))
		require.Error(t, err)
	})
}

func TestExtractSenderPhone(t *testing.T) {
	cases := []struct {
		name      string
		senderJID string
		senderPN  string
		want      string
		wantErr   bool
	}{
		{
			name:      "standard whatsapp net jid",
			senderJID: "628123456789@s.whatsapp.net",
			want:      "+628123456789",
		},
		{
			name:      "multi-device whatsapp net jid",
			senderJID: "628123456789:5@s.whatsapp.net",
			want:      "+628123456789",
		},
		{
			name:      "lid with valid sender_pn",
			senderJID: "12345678901234@lid",
			senderPN:  "628198765432@s.whatsapp.net",
			want:      "+628198765432",
		},
		{
			name:      "lid with local phone sender_pn",
			senderJID: "12345678901234@lid",
			senderPN:  "08198765432",
			want:      "+628198765432",
		},
		{
			name:      "lid without sender_pn fails",
			senderJID: "12345678901234@lid",
			wantErr:   true,
		},
		{
			name:      "lid with invalid sender_pn fails",
			senderJID: "12345678901234@lid",
			senderPN:  "not-a-phone",
			wantErr:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := gowa.ExtractSenderPhone(tc.senderJID, tc.senderPN)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWebhookMatchers(t *testing.T) {
	const botJID = "628999000111:12@s.whatsapp.net"

	t.Run("direct mention triggers bot", func(t *testing.T) {
		msg := gowa.WebhookMessage{
			ChatJID:       "120363000111222@g.us",
			SenderJID:     "628123456789@s.whatsapp.net",
			Body:          "@628999000111 kapan rapat?",
			MentionedJIDs: []string{"628999000111@s.whatsapp.net"},
		}
		assert.True(t, msg.HasDirectBotMention(botJID))
		assert.False(t, msg.IsMassMention(botJID))
		assert.True(t, msg.ShouldTriggerBot(botJID))
	})

	t.Run("reply to bot triggers bot", func(t *testing.T) {
		msg := gowa.WebhookMessage{
			ChatJID:           "120363000111222@g.us",
			SenderJID:         "628123456789@s.whatsapp.net",
			Body:              "Bisa jelaskan lebih lanjut?",
			QuotedParticipant: "628999000111@s.whatsapp.net",
		}
		assert.True(t, msg.IsReplyToBot(botJID))
		assert.False(t, msg.IsMassMention(botJID))
		assert.True(t, msg.ShouldTriggerBot(botJID))
	})

	t.Run("@all and @everyone suppress reply-to-bot unless bot explicitly mentioned", func(t *testing.T) {
		// Reply-to-bot + @all without bot in MentionedJIDs -> suppressed
		msgAll := gowa.WebhookMessage{
			ChatJID:           "120363000111222@g.us",
			SenderJID:         "628123456789@s.whatsapp.net",
			Body:              "@all mohon perhatikan jadwal ini",
			QuotedParticipant: "628999000111@s.whatsapp.net",
		}
		assert.True(t, msgAll.IsReplyToBot(botJID))
		assert.True(t, msgAll.IsMassMention(botJID))
		assert.False(t, msgAll.ShouldTriggerBot(botJID))

		// GroupMentions flag + reply-to-bot without bot in MentionedJIDs -> suppressed
		msgFlag := gowa.WebhookMessage{
			ChatJID:           "120363000111222@g.us",
			SenderJID:         "628123456789@s.whatsapp.net",
			Body:              "Info penting",
			GroupMentions:     true,
			QuotedParticipant: "628999000111@s.whatsapp.net",
		}
		assert.True(t, msgFlag.IsMassMention(botJID))
		assert.False(t, msgFlag.ShouldTriggerBot(botJID))

		// @everyone + bot explicitly in MentionedJIDs -> allowed
		msgExplicit := gowa.WebhookMessage{
			ChatJID:       "120363000111222@g.us",
			SenderJID:     "628123456789@s.whatsapp.net",
			Body:          "@everyone dan @Gabriel tolong cek",
			MentionedJIDs: []string{"628999000111@s.whatsapp.net"},
		}
		assert.False(t, msgExplicit.IsMassMention(botJID))
		assert.True(t, msgExplicit.ShouldTriggerBot(botJID))
	})

	t.Run("is_from_me and non-group chats are ignored", func(t *testing.T) {
		fromMe := gowa.WebhookMessage{
			ChatJID:       "120363000111222@g.us",
			IsFromMe:      true,
			MentionedJIDs: []string{"628999000111@s.whatsapp.net"},
		}
		assert.False(t, fromMe.ShouldTriggerBot(botJID))

		dm := gowa.WebhookMessage{
			ChatJID:       "628123456789@s.whatsapp.net",
			MentionedJIDs: []string{"628999000111@s.whatsapp.net"},
		}
		assert.False(t, dm.ShouldTriggerBot(botJID))
	})
}

func TestParseLinkCommand(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		want   string
		wantOK bool
	}{
		{name: "digits mention + link", body: "@628999000111 /link DOMUS-ABC123", want: "DOMUS-ABC123", wantOK: true},
		{name: "gabriel mention + lowercase", body: "  @Gabriel   /link domus-xyz789  ", want: "DOMUS-XYZ789", wantOK: true},
		{name: "lowercase gabriel + uppercase cmd", body: "@gabriel /LINK AbCd12", want: "ABCD12", wantOK: true},
		{name: "plain /link command", body: "/link DOMUS-112233", want: "DOMUS-112233", wantOK: true},
		{name: "missing code", body: "@Gabriel /link", wantOK: false},
		{name: "non-link command", body: "@Gabriel /help DOMUS-123", wantOK: false},
		{name: "empty body", body: "   ", wantOK: false},
		{name: "other mention not stripped", body: "@budi /link DOMUS-123", wantOK: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := gowa.ParseLinkCommand(tc.body)
			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}
