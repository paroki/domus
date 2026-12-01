# telegram

## Overview
Provides the Telegram Bot API HTTP client, inbound webhook payload types, constant-time webhook secret verification, `/start <token>` deep-link parsing, and bot username resolution with token redaction in error messages.

## Interface
- `[telegram.go:DefaultBaseURL]` - Default Telegram Bot API endpoint (`"https://api.telegram.org"`).
- `[telegram.go:SecretTokenHeader]` - Webhook secret header name (`"X-Telegram-Bot-Api-Secret-Token"`).
- `[telegram.go:Config]` - Client configuration (`BotToken`, `BotUsername`, `WebhookSecret`, `BaseURL`, `HTTPClient`).
- `[telegram.go:Client]` - Thread-safe Telegram Bot API client.
- `[telegram.go:Update]`, `[telegram.go:Message]`, `[telegram.go:MessageEntity]`, `[telegram.go:Chat]`, `[telegram.go:User]` - Inbound Telegram webhook DTOs.
- `[telegram.go:Message.HasMedia]` - Reports whether a message carries photo, audio, voice, video, video note, sticker, document, or animation attachments.
- `[telegram.go:New]` - Validates `BotToken` and `BaseURL` (defaulting to `DefaultBaseURL` and 10s HTTP timeout) and constructs a `*Client`.
- `[telegram.go:Client.BotUsername]`, `[telegram.go:Client.ResolveBotUsername]` - Returns cached bot username or fetches and caches it via `getMe`.
- `[telegram.go:Client.DeepLinkURL]` - Builds `https://t.me/<botUsername>?start=<token>`.
- `[telegram.go:Client.HasWebhookSecret]`, `[telegram.go:Client.VerifyWebhookSecret]`, `[telegram.go:VerifyWebhookSecret]` - Constant-time webhook secret verification.
- `[telegram.go:Client.SendMessage]` - Sends a plain-text message via `POST /bot<token>/sendMessage`.
- `[telegram.go:Client.SendChatAction]` - Sends a transient chat action (e.g. `"typing"`) via `POST /bot<token>/sendChatAction`.
- `[telegram.go:ParseStartToken]` - Extracts the token from `"/start <token>"` or `"/start@bot <token>"`.

## Invariants
- `[telegram.go:New]` - Requires a non-empty `BotToken` and valid `http://` or `https://` `BaseURL`; strips leading `@` from `BotUsername`.
- `[telegram.go:VerifyWebhookSecret]` - Fails closed (returns `false`) when either `expectedSecret` or `headerValue` is empty.
- `[telegram.go:Client.SendMessage]` - Rejects `chatID == 0` or empty/whitespace-only text.
- `[telegram.go:Client.redactErr]` - Replaces `botToken` with `"[REDACTED]"` in HTTP transport and URL errors so credentials are never leaked.

## Side Effects
- `[telegram.go:Client.ResolveBotUsername]` - Acquires `mu` write lock, sends an outbound HTTP `GET` to `/bot<token>/getMe`, and caches `botUsername` in memory.
- `[telegram.go:Client.SendMessage]`, `[telegram.go:Client.SendChatAction]` - Executes outbound HTTP `POST` requests to the Telegram Bot API.

## Verification
- Run: `go test ./internal/platform/telegram`
