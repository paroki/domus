# pushx

## Overview
Delivers native mobile push notifications using Go standard library crypto and HTTP primitives for both Firebase Cloud Messaging (FCM HTTP v1 with RS256 OAuth2 token exchange) and Apple Push Notification service (APNs HTTP/2 with ES256 JWT authentication).

## Interface
- `[pushx.go:ErrTokenInvalid]` - Returned when a push token is empty or rejected by FCM/APNs as invalid or unregistered.
- `[pushx.go:ErrFCMNotConfigured]`, `[pushx.go:ErrAPNsNotConfigured]` - Returned when sending through an unconfigured provider.
- `[pushx.go:Message]` - Push notification payload (`Title`, `Body`, `Data`).
- `[pushx.go:Config]` - Configuration for FCM service account JSON/project ID, APNs team/key/bundle/ECDSA private key/sandbox flag, optional base URL overrides, and custom `HTTPClient`.
- `[pushx.go:Sender]` - Push delivery client managing cached FCM OAuth2 access tokens and APNs JWTs.
- `[pushx.go:New]` - Parses and validates FCM RSA and/or APNs ECDSA PEM credentials and constructs a `*Sender` (default HTTP/2-enabled client with 10s timeout).
- `[pushx.go:Sender.HasFCM]`, `[pushx.go:Sender.HasAPNs]` - Reports whether each provider is configured.
- `[pushx.go:Sender.SendFCM]` - Sends a notification to an Android/FCM token via `POST /v1/projects/{project}/messages:send`.
- `[pushx.go:Sender.SendAPNs]` - Sends an alert notification to an iOS device token via `POST /3/device/{token}`.

## Invariants
- `[pushx.go:New]` - Rejects incomplete credentials or malformed RSA/ECDSA PEM keys when `FCMServiceAccountJSON` or `APNSPrivateKey` is provided.
- `[pushx.go:Sender.SendFCM]` - Returns `ErrFCMNotConfigured` if FCM is unconfigured, `ErrTokenInvalid` on empty token or `UNREGISTERED`/`INVALID_ARGUMENT` FCM responses, and refreshes cached OAuth2 tokens 1 minute before expiry.
- `[pushx.go:Sender.SendAPNs]` - Returns `ErrAPNsNotConfigured` if APNs is unconfigured, `ErrTokenInvalid` on empty token, HTTP 410, or HTTP 400 with `BadDeviceToken`/`Unregistered`, and refreshes cached ES256 JWTs every 50 minutes (`apnsTokenRefreshWindow`).

## Side Effects
- `[pushx.go:Sender.SendFCM]` - Acquires `fcmClient.mu`, signs an RS256 JWT using `crypto/rand`, sends an outbound HTTPS `POST` to the Google OAuth2 token endpoint when refreshing tokens, caches the access token in memory, and sends an outbound HTTPS `POST` to FCM.
- `[pushx.go:Sender.SendAPNs]` - Acquires `apnsClient.mu`, signs and caches an ES256 JWT using `crypto/rand`, and sends an outbound HTTP/2 `POST` to APNs.

## Verification
- Run: `go test ./internal/platform/pushx`
