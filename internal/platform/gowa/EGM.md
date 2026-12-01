# gowa

## Overview
Implements the WhatsApp integration client for GOWA (`go-whatsapp-web-multidevice`), handling outbound REST messaging, chat presence indicators, JID/E.164 normalization, group mention detection, and HMAC-SHA256 webhook signature verification.

## Interface
- `[gowa.go:SignatureHeader]` - Webhook signature header name (`"X-Hub-Signature-256"`).
- `[gowa.go:DeviceIDHeader]` - Multi-device header name (`"X-Device-Id"`).
- `[gowa.go:Config]` - Client configuration (`BaseURL`, `BasicUser`, `BasicPass`, `DeviceID`, `BotNumber`, `WebhookSecret`, `HTTPClient`).
- `[gowa.go:Client]` - Outbound GOWA REST client and webhook verifier.
- `[gowa.go:New]` - Validates `Config` and builds a `*Client` (default HTTP timeout 10s).
- `[gowa.go:Client.SendMessage]` - Sends a text message to a personal phone/JID or `@g.us` group JID via `POST /send/message`.
- `[gowa.go:Client.SendChatPresence]` - Sends a chat presence action (e.g. `"composing"`) via `POST /send/chat-presence`.
- `[gowa.go:Client.VerifyWebhookSignature]`, `[gowa.go:VerifyWebhookSignature]` - Constant-time HMAC-SHA256 verification of `"sha256=<hex>"` webhook signatures.
- `[gowa.go:Client.IsBotMention]` - Reports whether a mention string matches the configured `BotNumber` digits.
- `[gowa.go:FormatTargetJID]` - Resolves a personal phone/JID to `<digits>@s.whatsapp.net` or preserves `<local>@g.us` group JIDs.
- `[gowa.go:NormalizeJID]` - Normalizes personal WhatsApp JIDs or phone numbers to canonical E.164 (`+628...`), rejecting non-personal JID domains.

## Invariants
- `[gowa.go:New]` - Requires a valid `http://` or `https://` `BaseURL` with a non-empty host.
- `[gowa.go:NormalizeJID]` - Rejects `@g.us`, `@lid`, `@broadcast`, and unknown JID domains; converts leading `0` to `+62` and enforces `^\+[1-9][0-9]{6,14}$`.
- `[gowa.go:VerifyWebhookSignature]` - Fails closed (returns `false`) when `secret` is empty or the `"sha256="` prefix / hex encoding is invalid.
- `[gowa.go:Client.SendMessage]` - Rejects empty or whitespace-only message text.

## Side Effects
- `[gowa.go:Client.SendMessage]` - Executes an outbound HTTP `POST` request to `<baseURL>/send/message` with optional HTTP Basic Auth and `X-Device-Id` header.
- `[gowa.go:Client.SendChatPresence]` - Executes an outbound HTTP `POST` request to `<baseURL>/send/chat-presence`.

## Verification
- Run: `go test ./internal/platform/gowa`
