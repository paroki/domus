package gowa_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewValidation(t *testing.T) {
	_, err := gowa.New(gowa.Config{})
	require.Error(t, err)

	_, err = gowa.New(gowa.Config{BaseURL: "ftp://wa.example.com"})
	require.Error(t, err)

	_, err = gowa.New(gowa.Config{BaseURL: "https://"})
	require.Error(t, err)

	c, err := gowa.New(gowa.Config{BaseURL: "https://gowa.example.com/"})
	require.NoError(t, err)
	require.NotNil(t, c)
}

func TestNormalizeJID(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "personal jid", input: "628123456789@s.whatsapp.net", want: "+628123456789"},
		{name: "multi-device jid", input: "628123456789:12@s.whatsapp.net", want: "+628123456789"},
		{name: "uppercase domain", input: "628123456789@S.WHATSAPP.NET", want: "+628123456789"},
		{name: "local zero prefix", input: "0812-3456-789", want: "+628123456789"},
		{name: "canonical e164", input: "+628123456789", want: "+628123456789"},
		{name: "group jid rejected", input: "120363000111222@g.us", wantErr: true},
		{name: "lid jid rejected", input: "123456789@lid", wantErr: true},
		{name: "broadcast jid rejected", input: "status@broadcast", wantErr: true},
		{name: "empty rejected", input: "   ", wantErr: true},
		{name: "non-numeric rejected", input: "abc@s.whatsapp.net", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := gowa.NormalizeJID(tc.input)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestVerifyWebhookSignature(t *testing.T) {
	secret := "gowa-secret-xyz"
	body := []byte(`{"event":"message","from":"628123456789@s.whatsapp.net"}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	assert.True(t, gowa.VerifyWebhookSignature(secret, body, sig))
	assert.False(t, gowa.VerifyWebhookSignature("", body, sig))
	assert.False(t, gowa.VerifyWebhookSignature(secret, body, ""))
	assert.False(t, gowa.VerifyWebhookSignature(secret, body, "md5=deadbeef"))
	assert.False(t, gowa.VerifyWebhookSignature(secret, []byte(`{"tampered":true}`), sig))
	assert.False(t, gowa.VerifyWebhookSignature("wrong-secret", body, sig))
}

func TestSendMessage(t *testing.T) {
	var gotPath, gotUser, gotPass, gotDevice string
	var gotOK bool
	var gotBody map[string]string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotUser, gotPass, gotOK = r.BasicAuth()
		gotDevice = r.Header.Get(gowa.DeviceIDHeader)
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":"SUCCESS"}`))
	}))
	defer srv.Close()

	c, err := gowa.New(gowa.Config{
		BaseURL:   srv.URL,
		BasicUser: "admin",
		BasicPass: "secret-pass",
		DeviceID:  "device-01",
	})
	require.NoError(t, err)

	require.NoError(t, c.SendMessage(context.Background(), "+628123456789", "Kode OTP: 654321"))
	assert.Equal(t, "/send/message", gotPath)
	assert.True(t, gotOK)
	assert.Equal(t, "admin", gotUser)
	assert.Equal(t, "secret-pass", gotPass)
	assert.Equal(t, "device-01", gotDevice)
	assert.Equal(t, "628123456789@s.whatsapp.net", gotBody["phone"])
	assert.Equal(t, "Kode OTP: 654321", gotBody["message"])
}

func TestSendMessage_UpstreamFailureDoesNotLeakPass(t *testing.T) {
	const pass = "super-secret-gowa-pass"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("unauthorized"))
	}))
	defer srv.Close()

	c, err := gowa.New(gowa.Config{
		BaseURL:   srv.URL,
		BasicUser: "admin",
		BasicPass: pass,
	})
	require.NoError(t, err)

	err = c.SendMessage(context.Background(), "+628123456789", "hello")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "401")
	assert.NotContains(t, err.Error(), pass)
}

func TestFormatTargetJID_AndSendChatPresence(t *testing.T) {
	jid, err := gowa.FormatTargetJID("+628123456789")
	require.NoError(t, err)
	assert.Equal(t, "628123456789@s.whatsapp.net", jid)

	groupJID, err := gowa.FormatTargetJID("120363000111222@g.us")
	require.NoError(t, err)
	assert.Equal(t, "120363000111222@g.us", groupJID)

	_, err = gowa.FormatTargetJID("status@broadcast")
	require.Error(t, err)
	_, err = gowa.FormatTargetJID("12345@lid")
	require.Error(t, err)

	var paths []string
	var payloads []map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		var body map[string]string
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		payloads = append(payloads, body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	secret := "gowa-client-secret"
	c, err := gowa.New(gowa.Config{
		BaseURL:       srv.URL,
		DeviceID:      "dev-1",
		WebhookSecret: secret,
	})
	require.NoError(t, err)

	body := []byte(`{"event":"message"}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	assert.True(t, c.VerifyWebhookSignature(body, sig))
	assert.False(t, c.VerifyWebhookSignature(body, "sha256=bad"))

	require.NoError(t, c.SendChatPresence(context.Background(), "120363000111222@g.us", "composing"))
	require.NoError(t, c.SendMessage(context.Background(), "120363000111222@g.us", "Halo grup"))

	require.Len(t, paths, 2)
	assert.Equal(t, "/send/chat-presence", paths[0])
	assert.Equal(t, "120363000111222@g.us", payloads[0]["phone"])
	assert.Equal(t, "composing", payloads[0]["action"])
	assert.Equal(t, "/send/message", paths[1])
	assert.Equal(t, "120363000111222@g.us", payloads[1]["phone"])
}

func TestClient_SendMessage_InvalidJID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":"INVALID_JID","message":"Phone 6281234567890@s.whatsapp.net is not on whatsapp"}`))
	}))
	defer srv.Close()

	c, err := gowa.New(gowa.Config{BaseURL: srv.URL, HTTPClient: srv.Client()})
	require.NoError(t, err)

	err = c.SendMessage(context.Background(), "+6281234567890", "hello")
	require.Error(t, err)
	assert.ErrorIs(t, err, gowa.ErrInvalidJID)
}

func TestClient_HasWebhookSecret_And_SendMessageReply(t *testing.T) {
	var gotBody map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cNoSecret, err := gowa.New(gowa.Config{BaseURL: srv.URL})
	require.NoError(t, err)
	assert.False(t, cNoSecret.HasWebhookSecret())
	var nilClient *gowa.Client
	assert.False(t, nilClient.HasWebhookSecret())

	cWithSecret, err := gowa.New(gowa.Config{BaseURL: srv.URL, WebhookSecret: "sec"})
	require.NoError(t, err)
	assert.True(t, cWithSecret.HasWebhookSecret())

	require.NoError(t, cWithSecret.SendMessageReply(context.Background(), "120363000111222@g.us", "Siap!", "msg-42"))
	assert.Equal(t, "120363000111222@g.us", gotBody["phone"])
	assert.Equal(t, "Siap!", gotBody["message"])
	assert.Equal(t, "msg-42", gotBody["reply_message_id"])
}

func TestClient_GetDeviceInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/devices/dev-01", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":"SUCCESS","results":{"jid":"628999000111:12@s.whatsapp.net"}}`))
	}))
	defer srv.Close()

	c, err := gowa.New(gowa.Config{BaseURL: srv.URL, DeviceID: "dev-01"})
	require.NoError(t, err)

	jid, err := c.GetDeviceInfo(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "628999000111:12@s.whatsapp.net", jid)

	cNoDev, err := gowa.New(gowa.Config{BaseURL: srv.URL})
	require.NoError(t, err)
	_, err = cNoDev.GetDeviceInfo(context.Background())
	require.Error(t, err)
}

func TestClient_GetChatMessages(t *testing.T) {
	t.Run("parses results.data and applies default timeout", func(t *testing.T) {
		var gotPath, gotLimit string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			gotLimit = r.URL.Query().Get("limit")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{
				"code": "SUCCESS",
				"results": {
					"data": [
						{"id":"m1","sender_jid":"628111@s.whatsapp.net","sender_name":"Ana","content":"Halo"},
						{"message_id":"m2","from":"628222@s.whatsapp.net","push_name":"Budi","body":"Hai","from_me":true}
					]
				}
			}`))
		}))
		defer srv.Close()

		c, err := gowa.New(gowa.Config{BaseURL: srv.URL})
		require.NoError(t, err)

		msgs, err := c.GetChatMessages(context.Background(), "120363000111222@g.us", 15)
		require.NoError(t, err)
		assert.Equal(t, "/chat/120363000111222@g.us/messages", gotPath)
		assert.Equal(t, "15", gotLimit)
		require.Len(t, msgs, 2)
		assert.Equal(t, "m1", msgs[0].ID)
		assert.Equal(t, "Ana", msgs[0].SenderName)
		assert.Equal(t, "Halo", msgs[0].Content)
		assert.Equal(t, "m2", msgs[1].ID)
		assert.True(t, msgs[1].IsFromMe)
	})

	t.Run("honors tighter caller deadline", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(150 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		c, err := gowa.New(gowa.Config{BaseURL: srv.URL})
		require.NoError(t, err)

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		_, err = c.GetChatMessages(ctx, "120363000111222@g.us", 10)
		require.Error(t, err)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})
}

func TestClient_DownloadMedia_MaxBytes(t *testing.T) {
	payload := bytes.Repeat([]byte("A"), 1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/statics/ok.jpg":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(payload[:512])
		case "/statics/chunked-too-big.bin":
			// Flush headers without Content-Length to exercise io.LimitReader cap.
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			_, _ = w.Write(payload)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := gowa.New(gowa.Config{BaseURL: srv.URL})
	require.NoError(t, err)

	got, err := c.DownloadMedia(context.Background(), "statics/ok.jpg", 512)
	require.NoError(t, err)
	assert.Len(t, got, 512)

	_, err = c.DownloadMedia(context.Background(), "/statics/chunked-too-big.bin", 512)
	require.Error(t, err)
	assert.ErrorIs(t, err, gowa.ErrMediaTooLarge)
}
