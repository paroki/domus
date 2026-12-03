package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGowaOTPSender_SendOTP_SplitsIntroAndCode(t *testing.T) {
	tests := []struct {
		name      string
		channel   string
		wantIntro string
	}{
		{
			name:      "whatsapp login",
			channel:   domain.ProviderWhatsApp,
			wantIntro: "Kode OTP login Domus Anda (berlaku 5 menit). Jangan berikan kode ini kepada siapa pun:",
		},
		{
			name:      "whatsapp link",
			channel:   channelWhatsAppLink,
			wantIntro: "Kode verifikasi WhatsApp Domus Anda (berlaku 5 menit). Jangan berikan kode ini kepada siapa pun:",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var messages []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, "/send/message", r.URL.Path)
				var body struct {
					Phone   string `json:"phone"`
					Message string `json:"message"`
				}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.Equal(t, "6281234567890@s.whatsapp.net", body.Phone)
				messages = append(messages, body.Message)
				w.WriteHeader(http.StatusOK)
			}))
			defer srv.Close()

			client, err := gowa.New(gowa.Config{BaseURL: srv.URL, HTTPClient: srv.Client()})
			require.NoError(t, err)

			sender := NewGowaOTPSender(client, 5*time.Minute)
			require.NoError(t, sender.SendOTP(context.Background(), tc.channel, "+6281234567890", "489201"))

			require.Len(t, messages, 2)
			assert.Equal(t, tc.wantIntro, messages[0])
			assert.Equal(t, "489201", messages[1])
		})
	}
}

func TestGowaOTPSender_SendOTP_UnsupportedChannel(t *testing.T) {
	client, err := gowa.New(gowa.Config{BaseURL: "http://127.0.0.1:1"})
	require.NoError(t, err)

	sender := NewGowaOTPSender(client, 5*time.Minute)
	err = sender.SendOTP(context.Background(), domain.ProviderEmail, "+6281234567890", "489201")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported channel")
}

func TestGowaOTPSender_SendOTP_InvalidJID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":"INVALID_JID","message":"Phone 6281234567890@s.whatsapp.net is not on whatsapp"}`))
	}))
	defer srv.Close()

	client, err := gowa.New(gowa.Config{BaseURL: srv.URL, HTTPClient: srv.Client()})
	require.NoError(t, err)

	sender := NewGowaOTPSender(client, 5*time.Minute)
	err = sender.SendOTP(context.Background(), domain.ProviderWhatsApp, "+6281234567890", "489201")
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrWhatsAppNotRegistered)
	assert.Equal(t, http.StatusBadRequest, httpx.ErrorStatus(err))
}
