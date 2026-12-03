package handler_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/user"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/suite"
)

type WhatsAppHandlerSuite struct {
	testutil.ApiTestSuite[any]
	client   *ent.Client
	enforcer *authz.Enforcer
	secret   string
}

func TestWhatsAppHandlerSuite(t *testing.T) {
	suite.Run(t, new(WhatsAppHandlerSuite))
}

func (s *WhatsAppHandlerSuite) SetupTest() {
	s.ApiTestSuite.SetupTest()
	s.client = testutil.NewEntClient(s.T())
	enforcer, err := authz.NewEnforcer(s.client)
	s.Require().NoError(err)
	s.enforcer = enforcer
	s.secret = "gowa-webhook-secret-test"
}

func (s *WhatsAppHandlerSuite) sign(body []byte) string {
	mac := hmac.New(sha256.New, []byte(s.secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (s *WhatsAppHandlerSuite) mountFeature(gowaClient *gowa.Client) *user.Feature {
	opts := []user.Option{user.WithOTPSender(&stubOTPSender{})}
	if gowaClient != nil {
		opts = append(opts, user.WithGowaClient(gowaClient))
	}
	f := user.New(
		s.client,
		s.enforcer,
		user.Config{
			OTPTTL:         5 * time.Minute,
			OTPMaxAttempts: 5,
			SessionTTL:     24 * time.Hour,
			CookieName:     "domus_session",
		},
		slog.New(slog.DiscardHandler),
		opts...,
	)
	s.Require().NoError(f.RegisterPermissions(context.Background(), s.enforcer))
	s.WithFeatures(f)
	return f
}

func (s *WhatsAppHandlerSuite) TestWhatsAppWebhook_UnconfiguredClientOrEmptySecretReturns401() {
	raw := []byte(`{"event":"message","payload":{"id":"m1"}}`)

	// Nil GOWA client -> 401
	s.mountFeature(nil)
	s.SetHeader(gowa.SignatureHeader, s.sign(raw))
	s.Request("/api/whatsapp/hooks", http.MethodPost, string(raw))
	s.Unauthorized()

	// Configured GOWA client with empty WebhookSecret -> 401 (fail-closed)
	noSecretClient, err := gowa.New(gowa.Config{BaseURL: "https://gowa.example.com"})
	s.Require().NoError(err)
	s.mountFeature(noSecretClient)
	s.SetHeader(gowa.SignatureHeader, s.sign(raw))
	s.Request("/api/whatsapp/hooks", http.MethodPost, string(raw))
	s.Unauthorized()
}

func (s *WhatsAppHandlerSuite) TestWhatsAppWebhook_MissingOrInvalidHMACReturns401() {
	gowaClient, err := gowa.New(gowa.Config{
		BaseURL:       "https://gowa.example.com",
		WebhookSecret: s.secret,
	})
	s.Require().NoError(err)
	s.mountFeature(gowaClient)

	raw := []byte(`{"event":"message","payload":{"id":"m1"}}`)

	// Missing header -> 401
	s.Request("/api/whatsapp/hooks", http.MethodPost, string(raw))
	s.Unauthorized()

	// Invalid signature -> 401
	s.SetHeader(gowa.SignatureHeader, "sha256=deadbeef")
	s.Request("/api/whatsapp/hooks", http.MethodPost, string(raw))
	s.Unauthorized()
}

func (s *WhatsAppHandlerSuite) TestWhatsAppWebhook_MalformedJSONWithValidHMACReturns400() {
	gowaClient, err := gowa.New(gowa.Config{
		BaseURL:       "https://gowa.example.com",
		WebhookSecret: s.secret,
	})
	s.Require().NoError(err)
	s.mountFeature(gowaClient)

	raw := []byte(`{not-valid-json`)
	s.SetHeader(gowa.SignatureHeader, s.sign(raw))
	s.Request("/api/whatsapp/hooks", http.MethodPost, string(raw))
	s.BadRequest()
}

func (s *WhatsAppHandlerSuite) TestWhatsAppWebhook_ValidHMACDispatchesCallbackAndReturns200() {
	gowaClient, err := gowa.New(gowa.Config{
		BaseURL:       "https://gowa.example.com",
		WebhookSecret: s.secret,
	})
	s.Require().NoError(err)
	f := s.mountFeature(gowaClient)

	var received *gowa.WebhookPayload
	f.SetWhatsAppWebhookHandler(func(p gowa.WebhookPayload) {
		cp := p
		received = &cp
	})

	raw := []byte(`{
		"event": "message",
		"device_id": "dev-01",
		"payload": {
			"id": "msg-100",
			"chat_id": "120363000111222@g.us",
			"from": "628123456789@s.whatsapp.net",
			"body": "@Gabriel halo"
		}
	}`)
	s.SetHeader(gowa.SignatureHeader, s.sign(raw))
	s.Request("/api/whatsapp/hooks", http.MethodPost, string(raw))
	s.OK()

	env := s.GetResponse()
	dataMap, ok := env.Data.(map[string]any)
	s.Require().True(ok)
	s.Equal(true, dataMap["ok"])

	s.Require().NotNil(received)
	s.Equal("message", received.Event)
	s.Equal("dev-01", received.DeviceID)
	s.Equal("msg-100", received.Payload.ID)
	s.Equal("120363000111222@g.us", received.Payload.ChatJID)
	s.Equal("@Gabriel halo", received.Payload.Body)
}
