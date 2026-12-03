# User HTTP Handler (`internal/user/handler`)

## Overview
Exposes Fiber v3 HTTP endpoints under `/api/auth`, `/api/me`, `/api/telegram/hooks`, `/api/whatsapp/hooks`, and `/api/users` for passwordless OTP and OAuth2 authentication, native code exchange, self-service profile/session/PAT/account/push/verification management, Telegram/WhatsApp webhook handling, and admin user directory CRUD.

## Interface
- Constructor, setters & route registration: `Handler`, `New`, `Handler.SetTelegramClient`, `Handler.SetTelegramMessageHandler`, `Handler.SetGowaClient`, `Handler.SetWhatsAppWebhookHandler`, `Handler.Register`, `ExtractSessionToken` `[handler.go:Handler,New,SetTelegramClient,SetTelegramMessageHandler,SetGowaClient,SetWhatsAppWebhookHandler,Register]` `[auth.go:ExtractSessionToken]`
- Auth handlers: `GetProviders` (`GET /auth/providers`), `GetRoles` (`GET /auth/roles`), `RequestOTP` (`POST /auth/otp`), `VerifyOTP` (`POST /auth/otp/verify`), `ExchangeAuthCode` (`POST /auth/exchange`), `Logout` (`POST /auth/logout`), `OAuthRedirect` (`GET /auth/:provider`), `OAuthCallback` (`GET /auth/:provider/callback`) `[auth.go:GetProviders,GetRoles,RequestOTP,VerifyOTP,ExchangeAuthCode,Logout,OAuthRedirect,OAuthCallback]`
- Me profile, session, token & account handlers: `GetMe` (`GET /me`), `UpdateMe` (`PATCH /me`), `SwitchSessionParoki` (`PATCH /me/session`), `SearchMySessions` (`POST /me/sessions/search`), `RevokeMySession` (`DELETE /me/sessions/:id`), `SearchMyTokens` (`POST /me/tokens/search`), `CreateMyToken` (`POST /me/tokens`), `RevokeMyToken` (`DELETE /me/tokens/:id`), `SearchMyAccounts` (`POST /me/accounts/search`), `RequestLinkAccountOTP` (`POST /me/accounts/otp`), `VerifyLinkAccount` (`POST /me/accounts/verify`), `CreateTelegramLinkToken` (`POST /me/accounts/telegram/token`), `UnlinkMyAccount` (`DELETE /me/accounts/:id`) `[me.go:GetMe,UpdateMe,SwitchSessionParoki,SearchMySessions,RevokeMySession,SearchMyTokens,CreateMyToken,RevokeMyToken,SearchMyAccounts,RequestLinkAccountOTP,VerifyLinkAccount,CreateTelegramLinkToken,UnlinkMyAccount]`
- Push device handlers: `UpsertDeviceToken` (`POST /me/push/devices`), `DeleteDeviceToken` (`DELETE /me/push/devices/:id`), `TestPushNotification` (`POST /me/push/test`) `[push.go:UpsertDeviceToken,DeleteDeviceToken,TestPushNotification]`
- Identity verification & self-umat handlers: `VerifyExtract` (`POST /me/verify/extract`), `VerifyConfirm` (`POST /me/verify/confirm`), `GetMyUmat` (`GET /me/umat`) `[verify.go:VerifyExtract,VerifyConfirm,GetMyUmat]`
- Webhook handlers: `TelegramWebhook` (`POST /telegram/hooks`), `WhatsAppWebhook` (`POST /whatsapp/hooks`) `[telegram.go:TelegramWebhook]` `[whatsapp.go:WhatsAppWebhook]`
- Admin user handlers: `SearchUsers` (`POST /users/search`), `AdminCreateUser` (`POST /users`), `AdminGetUser` (`GET /users/:id`), `AdminUpdateUser` (`PATCH /users/:id`), `AdminDeleteUser` (`DELETE /users/:id`) `[users.go:SearchUsers,AdminCreateUser,AdminGetUser,AdminUpdateUser,AdminDeleteUser]`

## Invariants
- Static `/auth` routes (`/providers`, `/roles`, `/otp`, `/otp/verify`, `/exchange`, `/logout`) are registered before parameterized `/:provider` routes `[handler.go:Register]`
- `OAuthCallback` clears all temporary OAuth cookies (`domus_oauth_state`, `domus_oauth_redirect`, `domus_oauth_invite`, `domus_oauth_client`), verifies CSRF state in constant time, sanitizes post-login redirect paths to relative single-slash paths, and redirects native clients to `domus://auth/callback?code=...` `[auth.go:OAuthCallback,sanitizeRedirect]`
- `VerifyOTP` returns the raw token in JSON only when `X-Client-Mode: native` is set; browser sessions use `HttpOnly`, `SameSite=Lax` cookies (`Secure` when request scheme is `https`) `[auth.go:VerifyOTP,setSessionCookie,isSecureRequest]`
- `WhatsAppWebhook` verifies `X-Hub-Signature-256` fail-closed via `gowa.Client.VerifyWebhookSignature` (returning `401` when `gowaClient == nil`, webhook secret is empty, or signature is invalid), decodes `gowa.WebhookPayload`, invokes the non-blocking callback `whatsappHandler`, and immediately returns `200 OK` `{ "data": { "ok": true } }` with zero DB or outbound GOWA calls `[whatsapp.go:WhatsAppWebhook]`
- `VerifyExtract` and `VerifyConfirm` enforce `authx.RequireTenant` and validate multipart image uploads (`<= 2 MiB`, sniffed JPEG/PNG/WebP) `[verify.go:readMultipartImage,VerifyExtract,VerifyConfirm]`
- JSON payloads are decoded strictly with `DisallowUnknownFields()` and single-object enforcement followed by `StructValidator` `[handler.go:decodeStrictJSON,decodeEmptyOrStrictJSON]`

## Side Effects
- Sets and clears HTTP session and OAuth state cookies on Fiber responses, writes JSON envelopes or 302 redirects, and invokes `service.Service` mutations `[auth.go:VerifyOTP,Logout,OAuthRedirect,OAuthCallback]` `[me.go:RevokeMySession]`
- Sends Telegram bot reply messages via `telegram.Client.SendMessage` during webhook processing `[telegram.go:TelegramWebhook]`

## Verification
- Run: `go test ./internal/user/handler/...`
