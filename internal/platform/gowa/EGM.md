# gowa

## Overview
Implements the WhatsApp integration client for GOWA (`go-whatsapp-web-multidevice`), handling outbound REST messaging (including quoted replies), device info & chat history retrieval, byte-capped media downloads, JID/E.164 normalization, HMAC-SHA256 webhook signature verification, and inbound webhook payload parsing/matching.

## Interface
- `[gowa.go:SignatureHeader]` - Webhook signature header name (`"X-Hub-Signature-256"`).
- `[gowa.go:DeviceIDHeader]` - Multi-device header name (`"X-Device-Id"`).
- `[gowa.go:Config]` - Client configuration (`BaseURL`, `BasicUser`, `BasicPass`, `DeviceID`, `WebhookSecret`, `HTTPClient`).
- `[gowa.go:Client]` - Outbound GOWA REST client and webhook verifier.
- `[gowa.go:New]` - Validates `Config` and builds a `*Client` (default HTTP timeout 10s).
- `[gowa.go:ErrInvalidJID]`, `[gowa.go:ErrMediaTooLarge]`, `[webhook.go:ErrUnresolvedLID]` - Sentinel errors for unregistered JIDs, oversized media downloads, and unresolvable `@lid` senders.
- `[gowa.go:Client.HasWebhookSecret]` - Reports whether a non-empty webhook signing secret is configured.
- `[gowa.go:Client.SendMessage]`, `[gowa.go:Client.SendMessageReply]` - Sends a text message (optionally quoting `replyMessageID`) to a personal phone/JID or `@g.us` group JID via `POST /send/message`.
- `[gowa.go:Client.SendChatPresence]` - Sends a chat presence action (e.g. `"composing"`) via `POST /send/chat-presence`.
- `[gowa.go:Client.GetDeviceInfo]` - Queries `GET /devices/{device_id}` and returns the device's WhatsApp JID.
- `[gowa.go:ChatMessage]`, `[gowa.go:Client.GetChatMessages]` - Fetches recent group messages via `GET /chat/{jid}/messages?limit={limit}` with a 3-second default timeout.
- `[gowa.go:Client.DownloadMedia]` - Downloads media from a GOWA URL, relative path, or message ID with a strict `maxBytes` ceiling.
- `[gowa.go:Client.VerifyWebhookSignature]`, `[gowa.go:VerifyWebhookSignature]` - Constant-time HMAC-SHA256 verification of `"sha256=<hex>"` webhook signatures.
- `[gowa.go:FormatTargetJID]` - Resolves a personal phone/JID to `<digits>@s.whatsapp.net` or preserves `<local>@g.us` group JIDs.
- `[gowa.go:NormalizeJID]` - Normalizes personal WhatsApp JIDs or phone numbers to canonical E.164 (`+628...`), rejecting non-personal JID domains.
- `[webhook.go:WebhookPayload]`, `[webhook.go:WebhookMessage]`, `[webhook.go:QuotedMessage]`, `[webhook.go:MediaAttachment]`, `[webhook.go:ParseWebhook]` - Decodes standard GOWA webhook envelopes with defensive field alias handling.
- `[webhook.go:ExtractSenderPhone]`, `[webhook.go:WebhookMessage.ExtractSenderPhone]` - Extracts canonical E.164 phone from `@s.whatsapp.net` or `@lid` + `sender_pn`.
- `[webhook.go:WebhookMessage.IsGroupChat]`, `[webhook.go:WebhookMessage.HasDirectBotMention]`, `[webhook.go:WebhookMessage.IsReplyToBot]`, `[webhook.go:WebhookMessage.IsMassMention]`, `[webhook.go:WebhookMessage.ShouldTriggerBot]` - Group routing, direct mention vs reply-to-bot matching, and `@all`/`@everyone` suppression.
- `[webhook.go:ParseLinkCommand]` - Strips leading `@<digits>`/`@Gabriel` mention token and parses `/link <code>` case-insensitively.

## Invariants
- `[gowa.go:New]` - Requires a valid `http://` or `https://` `BaseURL` with a non-empty host.
- `[gowa.go:NormalizeJID]` - Rejects `@g.us`, `@lid`, `@broadcast`, and unknown JID domains; converts leading `0` to `+62` and enforces `^\+[1-9][0-9]{6,14}$`.
- `[gowa.go:VerifyWebhookSignature]` - Fails closed (returns `false`) when `secret` is empty or the `"sha256="` prefix / hex encoding is invalid.
- `[gowa.go:Client.SendMessage]`, `[gowa.go:Client.SendMessageReply]` - Rejects empty or whitespace-only message text.
- `[gowa.go:Client.DownloadMedia]` - Enforces `maxBytes` via `io.LimitReader(resp.Body, maxBytes+1)` and returns `ErrMediaTooLarge` when exceeded; never forwards BasicAuth/`X-Device-Id` to external URLs outside `baseURL`.
- `[gowa.go:Client.GetChatMessages]` - Enforces a 3-second default timeout when caller context has no tighter deadline.
- `[webhook.go:WebhookMessage.IsMassMention]` - `@all`/`@everyone`/`group_mentions` takes precedence over reply-to-bot unless the bot JID is explicitly present in `MentionedJIDs`.

## Side Effects
- `[gowa.go:Client.SendMessage]` - Executes an outbound HTTP `POST` request to `<baseURL>/send/message` with optional HTTP Basic Auth and `X-Device-Id` header.
- `[gowa.go:Client.GetDeviceInfo]`, `[gowa.go:Client.GetChatMessages]`, `[gowa.go:Client.DownloadMedia]` - Executes outbound HTTP `GET` requests to GOWA.

## Verification
- Run: `go test ./internal/platform/gowa`
