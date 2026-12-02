package pushx

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

const (
	defaultFCMBaseURL      = "https://fcm.googleapis.com"
	defaultFCMTokenURL     = "https://oauth2.googleapis.com/token"
	fcmScope               = "https://www.googleapis.com/auth/firebase.messaging"
	defaultAPNSProdURL     = "https://api.push.apple.com"
	defaultAPNSSandboxURL  = "https://api.sandbox.push.apple.com"
	apnsTokenRefreshWindow = 50 * time.Minute
)

var (
	// ErrTokenInvalid indicates the push provider rejected the device token as unregistered or invalid.
	ErrTokenInvalid = errors.New("pushx: device token invalid")
	// ErrFCMNotConfigured indicates FCM credentials are not configured on the sender.
	ErrFCMNotConfigured = errors.New("pushx: fcm not configured")
	// ErrAPNsNotConfigured indicates APNs credentials are not configured on the sender.
	ErrAPNsNotConfigured = errors.New("pushx: apns not configured")
	// ErrWebPushNotConfigured indicates VAPID credentials are not configured on the sender.
	ErrWebPushNotConfigured = errors.New("pushx: web push not configured")
)

// Message represents a native push notification payload.
type Message struct {
	Title string
	Body  string
	Data  map[string]string
}

// Config configures native FCM HTTP v1 and APNs HTTP/2 delivery.
type Config struct {
	FCMProjectID          string
	FCMServiceAccountJSON string
	FCMBaseURL            string // optional override for tests

	APNSTeamID     string
	APNSKeyID      string
	APNSBundleID   string
	APNSPrivateKey string
	APNSSandbox    bool
	APNSBaseURL    string // optional override for tests

	VAPIDPublicKey  string
	VAPIDPrivateKey string
	VAPIDSubject    string

	HTTPClient *http.Client
}

type fcmServiceAccount struct {
	ProjectID   string `json:"project_id"`
	PrivateKey  string `json:"private_key"`
	ClientEmail string `json:"client_email"`
	TokenURI    string `json:"token_uri"`
}

type fcmClient struct {
	projectID   string
	clientEmail string
	privateKey  *rsa.PrivateKey
	tokenURL    string
	baseURL     string

	mu          sync.Mutex
	accessToken string
	expiresAt   time.Time
}

type apnsClient struct {
	teamID     string
	keyID      string
	bundleID   string
	privateKey *ecdsa.PrivateKey
	baseURL    string

	mu       sync.Mutex
	jwtToken string
	issuedAt time.Time
}

// Sender delivers native push notifications via FCM HTTP v1, APNs HTTP/2, and W3C Web Push.
type Sender struct {
	fcm             *fcmClient
	apns            *apnsClient
	vapidPublicKey  string
	vapidPrivateKey string
	vapidSubject    string
	httpClient      *http.Client
}

// New constructs a Sender from FCM and/or APNs configuration.
func New(cfg Config) (*Sender, error) {
	client := cfg.HTTPClient
	if client == nil {
		tr := http.DefaultTransport.(*http.Transport).Clone()
		tr.ForceAttemptHTTP2 = true
		client = &http.Client{
			Timeout:   10 * time.Second,
			Transport: tr,
		}
	}

	s := &Sender{httpClient: client}

	if rawSA := strings.TrimSpace(cfg.FCMServiceAccountJSON); rawSA != "" {
		var sa fcmServiceAccount
		if err := json.Unmarshal([]byte(rawSA), &sa); err != nil {
			return nil, fmt.Errorf("pushx: invalid fcm service account json: %w", err)
		}
		projectID := strings.TrimSpace(cfg.FCMProjectID)
		if projectID == "" {
			projectID = strings.TrimSpace(sa.ProjectID)
		}
		if projectID == "" || strings.TrimSpace(sa.ClientEmail) == "" || strings.TrimSpace(sa.PrivateKey) == "" {
			return nil, errors.New("pushx: incomplete fcm service account credentials")
		}
		rsaKey, err := parseRSAPrivateKey(sa.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("pushx: invalid fcm private key: %w", err)
		}
		tokenURL := strings.TrimSpace(sa.TokenURI)
		if tokenURL == "" {
			tokenURL = defaultFCMTokenURL
		}
		baseURL := strings.TrimRight(strings.TrimSpace(cfg.FCMBaseURL), "/")
		if baseURL == "" {
			baseURL = defaultFCMBaseURL
		}
		s.fcm = &fcmClient{
			projectID:   projectID,
			clientEmail: strings.TrimSpace(sa.ClientEmail),
			privateKey:  rsaKey,
			tokenURL:    tokenURL,
			baseURL:     baseURL,
		}
	}

	if rawKey := strings.TrimSpace(cfg.APNSPrivateKey); rawKey != "" {
		teamID := strings.TrimSpace(cfg.APNSTeamID)
		keyID := strings.TrimSpace(cfg.APNSKeyID)
		bundleID := strings.TrimSpace(cfg.APNSBundleID)
		if teamID == "" || keyID == "" || bundleID == "" {
			return nil, errors.New("pushx: incomplete apns credentials")
		}
		ecKey, err := parseECDSAPrivateKey(rawKey)
		if err != nil {
			return nil, fmt.Errorf("pushx: invalid apns private key: %w", err)
		}
		baseURL := strings.TrimRight(strings.TrimSpace(cfg.APNSBaseURL), "/")
		if baseURL == "" {
			if cfg.APNSSandbox {
				baseURL = defaultAPNSSandboxURL
			} else {
				baseURL = defaultAPNSProdURL
			}
		}
		s.apns = &apnsClient{
			teamID:     teamID,
			keyID:      keyID,
			bundleID:   bundleID,
			privateKey: ecKey,
			baseURL:    baseURL,
		}
	}

	vapidPub := strings.TrimSpace(cfg.VAPIDPublicKey)
	vapidPriv := strings.TrimSpace(cfg.VAPIDPrivateKey)
	vapidSub := strings.TrimSpace(cfg.VAPIDSubject)
	if vapidPub != "" || vapidPriv != "" || vapidSub != "" {
		if vapidPub == "" || vapidPriv == "" || vapidSub == "" {
			return nil, errors.New("pushx: incomplete vapid credentials")
		}
		if !strings.HasPrefix(vapidSub, "mailto:") && !strings.HasPrefix(vapidSub, "https://") {
			return nil, errors.New("pushx: vapid subject must start with mailto: or https://")
		}
		s.vapidPublicKey = vapidPub
		s.vapidPrivateKey = vapidPriv
		s.vapidSubject = vapidSub
	}

	return s, nil
}

// HasFCM reports whether FCM delivery is configured.
func (s *Sender) HasFCM() bool {
	return s != nil && s.fcm != nil
}

// HasAPNs reports whether APNs delivery is configured.
func (s *Sender) HasAPNs() bool {
	return s != nil && s.apns != nil
}

// HasWebPush reports whether W3C Web Push (VAPID) delivery is configured.
func (s *Sender) HasWebPush() bool {
	return s != nil && s.vapidPublicKey != "" && s.vapidPrivateKey != "" && s.vapidSubject != ""
}

// SendFCM delivers msg to an Android/FCM registration token via FCM HTTP v1.
func (s *Sender) SendFCM(ctx context.Context, token string, msg Message) error {
	if s == nil || s.fcm == nil {
		return ErrFCMNotConfigured
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return ErrTokenInvalid
	}

	accessToken, err := s.getFCMAccessToken(ctx)
	if err != nil {
		return err
	}

	payload := map[string]any{
		"message": map[string]any{
			"token": token,
			"notification": map[string]string{
				"title": msg.Title,
				"body":  msg.Body,
			},
			"data": msg.Data,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("%s/v1/projects/%s/messages:send", s.fcm.baseURL, url.PathEscape(s.fcm.projectID))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	if isFCMTokenInvalid(respBody) {
		return ErrTokenInvalid
	}
	return fmt.Errorf("pushx: fcm returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
}

// SendAPNs delivers msg to an iOS device token via APNs HTTP/2.
func (s *Sender) SendAPNs(ctx context.Context, token string, msg Message) error {
	if s == nil || s.apns == nil {
		return ErrAPNsNotConfigured
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return ErrTokenInvalid
	}

	jwtToken, err := s.getAPNsJWT()
	if err != nil {
		return err
	}

	payload := map[string]any{
		"aps": map[string]any{
			"alert": map[string]string{
				"title": msg.Title,
				"body":  msg.Body,
			},
			"sound": "default",
		},
	}
	if len(msg.Data) > 0 {
		payload["data"] = msg.Data
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("%s/3/device/%s", s.apns.baseURL, url.PathEscape(token))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("authorization", "bearer "+jwtToken)
	req.Header.Set("apns-topic", s.apns.bundleID)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("content-type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	if resp.StatusCode == http.StatusGone {
		return ErrTokenInvalid
	}
	if resp.StatusCode == http.StatusBadRequest && isAPNsBadToken(respBody) {
		return ErrTokenInvalid
	}
	return fmt.Errorf("pushx: apns returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
}

// SendWebPush delivers msg to a serialized W3C PushSubscription JSON payload using VAPID.
func (s *Sender) SendWebPush(ctx context.Context, subJSON string, msg Message) error {
	if !s.HasWebPush() {
		return ErrWebPushNotConfigured
	}
	var sub webpush.Subscription
	if err := json.Unmarshal([]byte(strings.TrimSpace(subJSON)), &sub); err != nil {
		return fmt.Errorf("%w: invalid web push subscription json", ErrTokenInvalid)
	}
	if strings.TrimSpace(sub.Endpoint) == "" || strings.TrimSpace(sub.Keys.P256dh) == "" || strings.TrimSpace(sub.Keys.Auth) == "" {
		return fmt.Errorf("%w: incomplete web push subscription", ErrTokenInvalid)
	}

	payload, err := json.Marshal(map[string]string{
		"title": msg.Title,
		"body":  msg.Body,
		"url":   msg.Data["url"],
	})
	if err != nil {
		return err
	}

	resp, err := webpush.SendNotificationWithContext(ctx, payload, &sub, &webpush.Options{
		Subscriber:      s.vapidSubject,
		VAPIDPublicKey:  s.vapidPublicKey,
		VAPIDPrivateKey: s.vapidPrivateKey,
		TTL:             86400,
		HTTPClient:      s.httpClient,
	})
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return ErrTokenInvalid
	}
	return fmt.Errorf("pushx: web push returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
}

func (s *Sender) getFCMAccessToken(ctx context.Context) (string, error) {
	now := time.Now().UTC()
	s.fcm.mu.Lock()
	if s.fcm.accessToken != "" && now.Before(s.fcm.expiresAt.Add(-time.Minute)) {
		tok := s.fcm.accessToken
		s.fcm.mu.Unlock()
		return tok, nil
	}
	s.fcm.mu.Unlock()

	assertion, err := signRS256JWT(s.fcm.privateKey, map[string]string{
		"alg": "RS256",
		"typ": "JWT",
	}, map[string]any{
		"iss":   s.fcm.clientEmail,
		"scope": fcmScope,
		"aud":   s.fcm.tokenURL,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("pushx: sign fcm assertion: %w", err)
	}

	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("assertion", assertion)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.fcm.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("pushx: fcm oauth token request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("pushx: fcm oauth status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var tokResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(respBody, &tokResp); err != nil || tokResp.AccessToken == "" {
		return "", fmt.Errorf("pushx: invalid fcm oauth response")
	}
	ttl := time.Duration(tokResp.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = time.Hour
	}

	s.fcm.mu.Lock()
	s.fcm.accessToken = tokResp.AccessToken
	s.fcm.expiresAt = now.Add(ttl)
	s.fcm.mu.Unlock()
	return tokResp.AccessToken, nil
}

func (s *Sender) getAPNsJWT() (string, error) {
	now := time.Now().UTC()
	s.apns.mu.Lock()
	defer s.apns.mu.Unlock()

	if s.apns.jwtToken != "" && now.Sub(s.apns.issuedAt) < apnsTokenRefreshWindow {
		return s.apns.jwtToken, nil
	}

	tok, err := signES256JWT(s.apns.privateKey, map[string]string{
		"alg": "ES256",
		"kid": s.apns.keyID,
	}, map[string]any{
		"iss": s.apns.teamID,
		"iat": now.Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("pushx: sign apns jwt: %w", err)
	}
	s.apns.jwtToken = tok
	s.apns.issuedAt = now
	return tok, nil
}

func signRS256JWT(key *rsa.PrivateKey, header, claims any) (string, error) {
	hb, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	cb, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	input := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(cb)
	digest := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func signES256JWT(key *ecdsa.PrivateKey, header, claims any) (string, error) {
	hb, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	cb, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	input := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(cb)
	digest := sha256.Sum256([]byte(input))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return input + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func parseRSAPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(strings.ReplaceAll(pemStr, `\n`, "\n")))
	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if rsaKey, ok := key.(*rsa.PrivateKey); ok {
			return rsaKey, nil
		}
		return nil, errors.New("pkcs8 key is not RSA")
	}
	if rsaKey, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return rsaKey, nil
	}
	return nil, errors.New("unsupported RSA private key format")
}

func parseECDSAPrivateKey(pemStr string) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(strings.ReplaceAll(pemStr, `\n`, "\n")))
	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if ecKey, ok := key.(*ecdsa.PrivateKey); ok {
			return ecKey, nil
		}
		return nil, errors.New("pkcs8 key is not ECDSA")
	}
	if ecKey, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return ecKey, nil
	}
	return nil, errors.New("unsupported ECDSA private key format")
}

func isFCMTokenInvalid(body []byte) bool {
	var errResp struct {
		Error struct {
			Status  string `json:"status"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &errResp); err != nil {
		return false
	}
	if errResp.Error.Status == "UNREGISTERED" || errResp.Error.Status == "INVALID_ARGUMENT" {
		return true
	}
	for _, d := range errResp.Error.Details {
		if d.ErrorCode == "UNREGISTERED" || d.ErrorCode == "INVALID_ARGUMENT" {
			return true
		}
	}
	return false
}

func isAPNsBadToken(body []byte) bool {
	var errResp struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(body, &errResp); err != nil {
		return false
	}
	return errResp.Reason == "BadDeviceToken" || errResp.Reason == "Unregistered"
}
