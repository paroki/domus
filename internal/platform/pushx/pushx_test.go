package pushx

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/SherClockHolmes/webpush-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func generateTestServiceAccount(t *testing.T, tokenURL string) (string, *rsa.PrivateKey) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	pkcs8, err := x509.MarshalPKCS8PrivateKey(priv)
	require.NoError(t, err)
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})

	sa, err := json.Marshal(map[string]string{
		"project_id":   "domus-test-project",
		"private_key":  string(pemBytes),
		"client_email": "fcm@domus-test-project.iam.gserviceaccount.com",
		"token_uri":    tokenURL,
	})
	require.NoError(t, err)
	return string(sa), priv
}

func generateTestAPNsKey(t *testing.T) (string, *ecdsa.PrivateKey) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	pkcs8, err := x509.MarshalPKCS8PrivateKey(priv)
	require.NoError(t, err)
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
	return string(pemBytes), priv
}

func TestSender_SendFCM_SuccessAndInvalidToken(t *testing.T) {
	var oauthCalls atomic.Int32
	var gotAssertion string
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		oauthCalls.Add(1)
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "urn:ietf:params:oauth:grant-type:jwt-bearer", r.Form.Get("grant_type"))
		gotAssertion = r.Form.Get("assertion")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"fcm-access-123","expires_in":3600}`)
	}))
	defer oauthSrv.Close()

	var fcmStatus int32 = http.StatusOK
	var fcmRespBody string
	var gotAuth string
	var gotBody map[string]any

	fcmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/projects/domus-test-project/messages:send", r.URL.Path)
		gotAuth = r.Header.Get("Authorization")
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &gotBody))
		w.WriteHeader(int(fcmStatus))
		if fcmRespBody != "" {
			_, _ = io.WriteString(w, fcmRespBody)
		}
	}))
	defer fcmSrv.Close()

	saJSON, rsaKey := generateTestServiceAccount(t, oauthSrv.URL)
	sender, err := New(Config{
		FCMServiceAccountJSON: saJSON,
		FCMBaseURL:            fcmSrv.URL,
	})
	require.NoError(t, err)
	assert.True(t, sender.HasFCM())
	assert.False(t, sender.HasAPNs())

	err = sender.SendFCM(context.Background(), "fcm-device-token-1", Message{
		Title: "Domus",
		Body:  "Jadwal baru",
		Data:  map[string]string{"url": "/events"},
	})
	require.NoError(t, err)
	assert.Equal(t, "Bearer fcm-access-123", gotAuth)
	assert.Equal(t, int32(1), oauthCalls.Load())

	// Verify RS256 assertion signature
	parts := strings.Split(gotAssertion, ".")
	require.Len(t, parts, 3)
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	require.NoError(t, err)
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	require.NoError(t, rsa.VerifyPKCS1v15(&rsaKey.PublicKey, crypto.SHA256, digest[:], sig))

	// Cached OAuth token reused on second call; UNREGISTERED returns ErrTokenInvalid
	fcmStatus = http.StatusNotFound
	fcmRespBody = `{"error":{"code":404,"status":"NOT_FOUND","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"UNREGISTERED"}]}}`
	err = sender.SendFCM(context.Background(), "fcm-device-token-1", Message{Title: "Domus", Body: "Test"})
	assert.ErrorIs(t, err, ErrTokenInvalid)
	assert.Equal(t, int32(1), oauthCalls.Load())

	// INVALID_ARGUMENT also returns ErrTokenInvalid
	fcmStatus = http.StatusBadRequest
	fcmRespBody = `{"error":{"code":400,"status":"INVALID_ARGUMENT","message":"The registration token is not a valid FCM registration token"}}`
	err = sender.SendFCM(context.Background(), "bad-token", Message{Title: "Domus", Body: "Test"})
	assert.ErrorIs(t, err, ErrTokenInvalid)
}

func TestSender_SendAPNs_SuccessAndInvalidToken(t *testing.T) {
	var apnsStatus int32 = http.StatusOK
	var apnsRespBody string
	var gotAuth, gotTopic, gotPushType string
	var gotPath string

	apnsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("authorization")
		gotTopic = r.Header.Get("apns-topic")
		gotPushType = r.Header.Get("apns-push-type")
		w.WriteHeader(int(apnsStatus))
		if apnsRespBody != "" {
			_, _ = io.WriteString(w, apnsRespBody)
		}
	}))
	defer apnsSrv.Close()

	pemKey, ecKey := generateTestAPNsKey(t)
	sender, err := New(Config{
		APNSTeamID:     "TEAM123456",
		APNSKeyID:      "KEY1234567",
		APNSBundleID:   "org.paroki.domus",
		APNSPrivateKey: pemKey,
		APNSBaseURL:    apnsSrv.URL,
		HTTPClient:     apnsSrv.Client(),
	})
	require.NoError(t, err)
	assert.True(t, sender.HasAPNs())
	assert.False(t, sender.HasFCM())

	err = sender.SendAPNs(context.Background(), "apns-device-token-1", Message{
		Title: "Domus",
		Body:  "Pengingat jadwal",
		Data:  map[string]string{"url": "/me"},
	})
	require.NoError(t, err)
	assert.Equal(t, "/3/device/apns-device-token-1", gotPath)
	assert.Equal(t, "org.paroki.domus", gotTopic)
	assert.Equal(t, "alert", gotPushType)
	require.True(t, strings.HasPrefix(gotAuth, "bearer "))

	// Verify ES256 JWT signature
	jwtStr := strings.TrimPrefix(gotAuth, "bearer ")
	parts := strings.Split(jwtStr, ".")
	require.Len(t, parts, 3)
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	require.NoError(t, err)
	require.Len(t, sig, 64)
	rVal := new(big.Int).SetBytes(sig[:32])
	sVal := new(big.Int).SetBytes(sig[32:])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	assert.True(t, ecdsa.Verify(&ecKey.PublicKey, digest[:], rVal, sVal))

	// 410 Gone returns ErrTokenInvalid
	apnsStatus = http.StatusGone
	apnsRespBody = `{"reason":"Unregistered"}`
	err = sender.SendAPNs(context.Background(), "apns-device-token-1", Message{Title: "Domus", Body: "Test"})
	assert.ErrorIs(t, err, ErrTokenInvalid)

	// 400 BadDeviceToken returns ErrTokenInvalid
	apnsStatus = http.StatusBadRequest
	apnsRespBody = `{"reason":"BadDeviceToken"}`
	err = sender.SendAPNs(context.Background(), "bad-apns-token", Message{Title: "Domus", Body: "Test"})
	assert.ErrorIs(t, err, ErrTokenInvalid)
}

func TestSender_SendWebPush_SuccessAndGone(t *testing.T) {
	privVAPID, pubVAPID, err := webpush.GenerateVAPIDKeys()
	require.NoError(t, err)

	// Generate a valid P-256 subscription key pair for encryption.
	subKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	ecdhKey, err := subKey.ECDH()
	require.NoError(t, err)
	p256dh := base64.RawURLEncoding.EncodeToString(ecdhKey.PublicKey().Bytes())
	authBytes := make([]byte, 16)
	_, err = rand.Read(authBytes)
	require.NoError(t, err)
	authSecret := base64.RawURLEncoding.EncodeToString(authBytes)

	var status int32 = http.StatusCreated
	var gotAuth string
	var gotTTL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotTTL = r.Header.Get("TTL")
		w.WriteHeader(int(atomic.LoadInt32(&status)))
	}))
	defer srv.Close()

	subJSON, err := json.Marshal(map[string]any{
		"endpoint": srv.URL + "/push/sub-1",
		"keys": map[string]string{
			"p256dh": p256dh,
			"auth":   authSecret,
		},
	})
	require.NoError(t, err)

	sender, err := New(Config{
		VAPIDPublicKey:  pubVAPID,
		VAPIDPrivateKey: privVAPID,
		VAPIDSubject:    "mailto:admin@domus.local",
		HTTPClient:      srv.Client(),
	})
	require.NoError(t, err)
	assert.True(t, sender.HasWebPush())

	err = sender.SendWebPush(context.Background(), string(subJSON), Message{
		Title: "Domus",
		Body:  "Jadwal tugas baru",
		Data:  map[string]string{"url": "/liturgi"},
	})
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(gotAuth, "vapid "))
	assert.Equal(t, "86400", gotTTL)

	atomic.StoreInt32(&status, http.StatusGone)
	err = sender.SendWebPush(context.Background(), string(subJSON), Message{Title: "Domus", Body: "Test"})
	assert.ErrorIs(t, err, ErrTokenInvalid)

	unconfigured, err := New(Config{})
	require.NoError(t, err)
	assert.False(t, unconfigured.HasWebPush())
	err = unconfigured.SendWebPush(context.Background(), string(subJSON), Message{Title: "Domus", Body: "Test"})
	assert.ErrorIs(t, err, ErrWebPushNotConfigured)
}
