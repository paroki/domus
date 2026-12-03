# User Feature (`internal/user`)

## Overview
Root facade for user identity, multi-channel authentication (OTP, Google/GitHub OAuth2, sessions, PATs), RBAC middleware, runtime-configurable messaging/push settings (Telegram, FCM/APNs), env-injected GOWA WhatsApp client, multi-channel notifications, identity verification integration, and MCP user tools.

## Interface
- Configuration: `Config`, `GetConfig` (env vars: `USER_SUPER_ADMIN_EMAIL`, `USER_SUPER_ADMIN_NAME`, `AUTH_GOOGLE_ID`, `AUTH_GOOGLE_SECRET`, `AUTH_GITHUB_ID`, `AUTH_GITHUB_SECRET`) `[config.go:Config,GetConfig]`
- Re-exported types & context helpers: `Principal`, `NotificationPayload`, `IdentityImageInput`, `IdentityExtractInput`, `ExtractedKTP`, `ExtractedKKMember`, `ExtractedKK`, `IdentityExtraction`, `VerifyPreviewResult`, `VerifyConfirmDocument`, `VerifyConfirmInput`, `VerifyConfirmResult`, `SelfDokumenMeta`, `SelfUmatInfo`, `SelfKeluargaInfo`, `SelfUmatProfile`, `IdentityExtractor`, `CensusVerifier`, `InviteJoiner`, `FromContext`, `UserContext`, `WithPrincipal`, `RequireTenant` `[user.go:Principal,NotificationPayload,IdentityExtractor,CensusVerifier,InviteJoiner,FromContext,UserContext,WithPrincipal,RequireTenant]`
- Casbin roles, permissions & setting keys: `RoleSuperAdmin`, `RoleUser`, `PermUsers`, `SettingTelegramBotToken`, `SettingPushFCMProjectID`, `SettingPushFCMServiceAccountJSON`, `SettingPushAPNSTeamID`, `SettingPushAPNSKeyID`, `SettingPushAPNSBundleID`, `SettingPushAPNSPrivateKey`, `SettingPushAPNSSandbox` `[user.go:RoleSuperAdmin,RoleUser,PermUsers,SettingTelegramBotToken,SettingPushFCMProjectID,SettingPushFCMServiceAccountJSON,SettingPushAPNSTeamID,SettingPushAPNSKeyID,SettingPushAPNSBundleID,SettingPushAPNSPrivateKey,SettingPushAPNSSandbox]`
- Constructor & options: `Feature`, `Option`, `WithOTPSender`, `WithGowaClient`, `WithTelegramClient`, `WithChannelOTPSender`, `WithChannelNotification`, `NewMailOTPSender`, `WithOAuthProvider`, `ParokiTenantMemberItem`, `ParokiTenantDirectory`, `New` `[user.go:Feature,Option,WithOTPSender,WithGowaClient,WithTelegramClient,WithChannelOTPSender,WithChannelNotification,NewMailOTPSender,WithOAuthProvider,ParokiTenantMemberItem,ParokiTenantDirectory,New]`
- Registration, middleware & resolvers: `Feature.Register`, `Feature.RegisterSettings`, `Feature.RegisterPermissions`, `Feature.Bootstrap`, `Feature.AuthenticateMiddleware`, `Feature.RequireAuth`, `Feature.Require`, `Feature.PrincipalResolver` `[user.go:Register,RegisterSettings,RegisterPermissions,Bootstrap,AuthenticateMiddleware,RequireAuth,Require,PrincipalResolver]`
- Cross-feature facade & setters: `Feature.TelegramClient`, `Feature.GowaClient`, `Feature.NotifyUser`, `Feature.NotifyUsers`, `Feature.ResolveUserTimezones`, `Feature.CleanupExpiredNotificationLogs`, `Feature.RegisterOAuthProvider`, `Feature.ResolveByChannel`, `Feature.SwitchChannelParoki`, `Feature.EnsureUser`, `Feature.SetInviteJoiner`, `Feature.SetIdentityExtractor`, `Feature.SetCensusVerifier`, `Feature.SetParokiTenantDirectory`, `Feature.SwitchSessionParoki`, `Feature.CompleteTelegramLink`, `Feature.SetTelegramMessageHandler`, `Feature.SetWhatsAppWebhookHandler`, `Feature.GetUser` `[user.go:TelegramClient,GowaClient,NotifyUser,NotifyUsers,ResolveUserTimezones,CleanupExpiredNotificationLogs,RegisterOAuthProvider,ResolveByChannel,SwitchChannelParoki,EnsureUser,SetInviteJoiner,SetIdentityExtractor,SetCensusVerifier,SetParokiTenantDirectory,SwitchSessionParoki,CompleteTelegramLink,SetTelegramMessageHandler,SetWhatsAppWebhookHandler,GetUser]`
- MCP tool registration & schemas: `Feature.RegisterMCP` (`user_get_me`, `user_list_paroki_members`), `UserGetMeInput`, `MCPUserMe`, `UserListParokiTenantMembersInput`, `UserListParokiTenantMembersOutput` `[mcp.go:RegisterMCP,UserGetMeInput,MCPUserMe,UserListParokiTenantMembersInput,UserListParokiTenantMembersOutput]`
- Subdirectories:
  - `./domain/README.md` — Constants, ports, DTOs, verification types, and sentinel errors
  - `./handler/EGM.md` — Fiber v3 HTTP endpoints for `/auth`, `/me`, `/telegram/hooks`, `/whatsapp/hooks`, and `/users`
  - `./repo/README.md` — Ent-backed PostgreSQL persistence for users, sessions, PATs, accounts, OTPs, and push tokens
  - `./service/README.md` — Authentication, tenant context healing, notifications, admin user CRUD, and verification orchestration

## Invariants
- `GetConfig` defaults `OTPTTL=5m`, `OTPMaxAttempts=5`, `OTPCooldown=60s`, `SessionTTL=720h`, and `CookieName="domus_session"` `[config.go:GetConfig]`
- `AuthenticateMiddleware` parses `X-Keuskupan-Id` and `X-Paroki-Id` headers (returning 400 on malformed UUIDs), ignores invalid/expired sessions so downstream `RequireAuth` decides, and immediately surfaces `domain.ErrUserDisabled` `[user.go:AuthenticateMiddleware]`
- `mcpUserListParokiTenantMembers` requires an authenticated active paroki tenant and one of `user:super-admin`, `tenant:paroki-admin`, `tenant:keuskupan-admin`, or `umat:admin`, clamping limit to `1..100` (default 25) `[mcp.go:mcpUserListParokiTenantMembers]`
- `RegisterSettings` hot-reloads Telegram and FCM/APNs clients under `clientMu` without overwriting custom-injected notification channels when settings are cleared `[user.go:RegisterSettings]`

## Side Effects
- Registers Telegram and FCM/APNs runtime setting descriptors and an `OnChange` hot-reload listener in `setting.Store` that constructs/replaces `telegram.Client` and `pushx.Sender` instances `[user.go:RegisterSettings]`
- Registers `user:super-admin` and `user:user` role descriptors and `user:users` Casbin policies in `authz.Enforcer`, and seeds the initial super-admin via `Bootstrap` `[user.go:RegisterPermissions,Bootstrap]`
- Mounts Fiber HTTP routes onto the shared API router and registers 2 MCP tools onto `mcp.Server` `[user.go:Register]` `[mcp.go:RegisterMCP]`

## Verification
- Run: `go test ./internal/user/...`
