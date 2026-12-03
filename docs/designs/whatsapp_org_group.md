# WhatsApp Group Integration for Domus Organizations & Mention-Triggered Gabriel Replies

*   **Author:** Anthonius
*   **Status:** Proposed
*   **Date:** 2026-12-03

--------------------------------------------------------------------------------

## Overview

This design integrates WhatsApp groups with Domus `Organization` units (`struktural` / structural, `kategorial` / categorical, `komunitas` / community, `panitia` / committee) through Domus's existing GOWA (`go-whatsapp-web-multidevice`) gateway. It provides two capabilities once a group is linked: (1) mention-triggered replies from Domus's AI assistant (`Gabriel`) inside the group, and (2) automated event and liturgy duty reminders with RSVP and duty-confirmation URLs dispatched by Domus's existing reminder schedulers.

Each `Organization` binds 1:1 to a WhatsApp group (`@g.us` JID) via a short-lived bind code issued to an `org:admin` in the Domus web UI and redeemed inside the group (`@Gabriel /link <code>`). Linking activates mention-triggered Gabriel replies and group reminders immediately; unlinking disables them and retires the group's conversation session. Org admins may also configure an optional per-organization `whatsapp_agent_prompt` to tailor Gabriel's org-specific guidance without overriding core safety or privacy rules.

## The Problem

Parish organizations coordinate schedules, liturgy duties, hymns, and meetings primarily in WhatsApp groups, while official parish records, calendars (`event`), liturgical rosters (`liturgi`), and hymn libraries (`cantus`) live in Domus. Today:

1.  **Context switching friction**: Organization members discuss an upcoming activity in WhatsApp, then must switch to the Domus web app to look up schedules, check liturgy assignments, or check hymns.
2.  **Send-only WhatsApp gateway**: Domus already integrates GOWA (`internal/platform/gowa`) for outbound OTP messages and already parses `APP_GOWA_WEBHOOK_SECRET`, but has no inbound webhook route, no organization-to-group binding, and no WhatsApp execution path for Gabriel.
3.  **Shared-chat safety gap**: Opening Gabriel to a multi-participant WhatsApp group without channel-specific guardrails creates three risks: high-privilege admins could expose parishioner PII (`umat_*`) or personal `AgentMemory` records into a shared chat; non-members or `@all` announcements could trigger unwanted LLM turns; and multi-minute agent turns would time out GOWA webhook deliveries.

This design closes those gaps by introducing authenticated 1:1 org-group binding, an asynchronous HMAC-verified GOWA webhook pipeline, read-only allowlisted Gabriel execution under the triggering member's `authx.Principal` (Domus's authenticated caller context), on-demand recent group transcript fetching from GOWA, and bounded media handling for mention attachments.

## Goals

*   **1:1 Organization-to-Group Binding**: Allow an `org:admin` (or `paroki-admin` / parish admin) to generate a short-lived single-use bind code in the Domus UI, bind an existing WhatsApp group (`@g.us` JID) by sending `@Gabriel /link <code>` in that group, and unlink the group from the UI.
*   **Immediate Activation & Optional Org Prompt**: Activate mention replies and group reminders immediately upon linking, and allow org admins to set an optional `whatsapp_agent_prompt` (up to 2,000 Unicode code points / runes) appended after Gabriel's core prompt and channel guardrails.
*   **Mention & Reply Triggering**: Trigger Gabriel only on direct native WhatsApp `@mention` of the bot or reply-to-bot messages, ignoring `@all` / `@everyone` mass-mentions and bot-originated messages (`from_me`).
*   **Verified Member Authorization & Code-Enforced Privacy Boundary**: Authorize triggers only for verified Domus org members (`org.IsMember`), executing MCP tools under the caller's `authx.Principal` scoped to the org's `paroki_id` (parish tenant ID). Define **sensitive PII** as phone numbers, email addresses, dates of birth, `NIK` (Indonesian national ID number), `KK` (Indonesian family card number), home addresses, and sacrament/census records. On `channel = "whatsapp_group"`, enforce a **read-only MCP tool allowlist** in code that excludes the `Yosef` sub-agent (`umat_*` census/sacrament specialist), `user_list_paroki_members`, all mutating tools, SPA `ui_tools` (`agent_ask_user`, `agent_navigate`), and personal `AgentMemory` retrieval, tools (`agent_remember`, `agent_forget`), and extraction; keep `org_list_members` and `org_list_jabatan` (`jabatan` = organizational office/title) enabled strictly for the linked organization with `phone` and `email` stripped before reaching the LLM.
*   **Unverified Sender Onboarding**: Respond to mentions from unlinked phone numbers, unresolvable WhatsApp LIDs (`@lid` = WhatsApp privacy-preserving Linked Identifier), or non-org members with a rate-limited short notice instructing them to link their WhatsApp in Domus or join the organization.
*   **Shared Group Session & On-Demand Context**: Maintain one shared `AgentSession` per linked organization storing only bot-triggered turns and quoted message text (soft-deleted on unlink), augmented on demand by fetching up to 15 latest group messages from GOWA as ephemeral untrusted context (never persisted to Domus Postgres).
*   **Bounded Media Handling**: Process supported attachments (`jpeg`, `png`, `webp`, `pdf`) attached directly to the triggering mention message via the existing S3 and `allowedAgentMIMEs` pipeline up to `agent.MaxFileBytes` (`20 MiB`); reject audio, video, and stickers on mention with a short notice and ignore media in quoted or historical messages.
*   **Outbound Event & Liturgy Group Reminders**: Automatically post deduplicated reminders to an organization's linked WhatsApp group for org-scoped events (with RSVP URL `<APP_PUBLIC_URL>/event/<id>`) and org-assigned liturgical duties (consolidated per org with confirmation URL `<APP_PUBLIC_URL>/liturgi/<id>`, where `<id>` is the Mass event ID) on three parish-local windows:
    1.  **20:00 the day before** (`H-1 20:00`) when the event starts **before 10:00** parish local time.
    2.  **10:00 the same day** (`H-0 10:00`) when the event starts **at or after 10:00** parish local time (skipped if already within 1 hour of start so it does not collide with `h-1h`).
    3.  **1 hour before the event** (`h-1h`).
*   **Non-Blocking Webhook Execution**: Verify GOWA HMAC-SHA256 signatures, deduplicate by WhatsApp `message_id`, acknowledge webhooks immediately (`200 OK`) before any DB or outbound GOWA I/O, serialize concurrent mentions per group via a self-cleaning per-org lock-wait gate (no per-group queue cap so all concurrent mentions are answered sequentially), emit periodic `composing` presence, and quote `reply_message_id` on replies.

## Non-Goals

*   **Ad-hoc manual group broadcasts**: Sending arbitrary manual announcements or instant create/update/cancel event blasts to WhatsApp groups is out of scope for v1 (only the scheduled event and liturgy reminders above are dispatched).
*   **Mutating MCP tools from WhatsApp groups**: Creating, updating, or deleting events, liturgy rosters, or organization memberships from WhatsApp group chat is out of scope for v1; `whatsapp_group` is strictly read-only to prevent indirect prompt-injection mutations.
*   **WhatsApp-to-Org member sync**: Reading WhatsApp group participant lists to auto-create or auto-invite `org_members` is out of scope for v1.
*   **Persistent passive group logging**: Storing non-mention group messages in Domus Postgres is out of scope; recent non-mention context is fetched ephemerally from GOWA on demand.
*   **Audio, video, sticker, or quoted-media processing**: Voice-note STT, video parsing, sticker handling, and downloading media from quoted or historical group messages are out of scope for v1.
*   **Multi-group per org or multi-device per paroki**: Each organization links to at most one WhatsApp group using the deployment's configured GOWA device.
*   **Parishioner PII queries in group chat**: Census/sacrament (`umat_*`) and parish member directory lookups remain restricted to Domus web.

## Open Questions

*   **Question 1 (Hard Pre-Implementation Gate for Phase B — Live GOWA Group-Mention Webhook Fields)**: Live dev GOWA (`APP_GOWA_BASE_URL`) was verified for bot JID discovery (`GET /devices/{id}` returns `results.jid`) and on-demand group history (`GET /chat/{jid}/messages?limit=15` returns `results.data[]` with `id`, `chat_jid`, `sender_jid`, `sender_display_name`, `content`, `timestamp`, `is_from_me`, `media_type`, `filename`, `url`, `file_length`). **Pre-implementation gate**: before writing `internal/platform/gowa/webhook.go` (Phase 2), capture one sanitized live group `@mention` + `@lid` + reply + media webhook JSON event from dev GOWA to lock exact struct field names for `mentioned_jid`, `sender_pn`, `@everyone` flags, and quoted message metadata. Phase A (org-group binding UI/API and outbound event/liturgy reminders) has no dependency on this payload and can proceed independently once `/link` webhook fields are confirmed.

## Critical User Journeys (CUJs)

### CUJ 1: Org Admin Links a WhatsApp Group and Sets Optional Org Prompt

*   **Given**: A Domus user with `org:admin` role for Organization `OMK St. Mikael` (no WhatsApp group currently linked) has a verified WhatsApp account linked in Domus (via existing user profile WhatsApp OTP linking), and the Domus GOWA bot is added to the organization's WhatsApp group.
*   **When**: The admin opens the organization's `profil` tab in Domus, clicks "Hubungkan Grup WhatsApp" ("Link WhatsApp Group") to generate a 10-minute single-use bind code (e.g., `DOMUS-7K3P9Q`), optionally saves a custom `whatsapp_agent_prompt`, and sends `@Gabriel /link DOMUS-7K3P9Q` inside the WhatsApp group.
*   **Then**: Domus verifies the GOWA webhook HMAC signature, returns `200 OK` immediately, looks up the active bind code to obtain `org_id` and `paroki_id`, resolves the sender in `paroki_id`, confirms `org.IsAdmin(ctx, orgID, userID)` is true, atomically consumes the code and stores the group's `@g.us` JID on the `Organization` (enforcing 1:1 uniqueness), replies in the group confirming the link, and displays the linked group state in the Domus org UI.

### CUJ 2: Verified Member Mentions Gabriel with Discussion Context or Media Attachment

*   **Given**: Organization `OMK St. Mikael` is linked to WhatsApp group `120363...@g.us`. Group members have exchanged 10 messages discussing Saturday's choir practice, and a verified `org:member` posts an image of a rehearsal poster with caption `"@Gabriel tolong rangkum jadwal latihan dari diskusi di atas dan poster ini"` ("@Gabriel please summarize the practice schedule from the discussion above and this poster").
*   **When**: GOWA delivers the webhook event to `POST /api/whatsapp/hooks`.
*   **Then**: Domus validates HMAC and `message_id` uniqueness, returns `200 OK` immediately, dispatches a `WaitGroup`-tracked worker on the app's detached `runCtx`, sends `composing` presence, resolves the sender's `authx.Principal` (setting `Channel = "whatsapp_group"`), downloads the attached image into the existing S3/MIME pipeline, fetches up to 15 latest group messages from GOWA as ephemeral untrusted context (stripping phone JIDs and escaping delimiter tags), executes Gabriel against the org's shared `AgentSession` with `whatsapp_agent_prompt` appended after core guardrails, and replies in WhatsApp quoting the member's message.

### CUJ 3: Unverified Sender Mentions Gabriel or Someone Sends `@all`

*   **Given**: A WhatsApp group is linked to an organization. Two events occur: (a) a group participant whose phone number is not linked to a Domus `org:member` (or whose `@lid` has no resolvable `sender_pn`) sends `"@Gabriel jadwal minggu ini apa?"` ("@Gabriel what is this week's schedule?"), and (b) an org admin sends `"@all pengumuman rapat besok malam"` ("@all meeting announcement tomorrow night").
*   **When**: GOWA delivers both webhook events to `POST /api/whatsapp/hooks`.
*   **Then**: For (a), Domus skips LLM execution and sends a single rate-limited reply quoting the message, advising the sender to link their WhatsApp in Domus or join the organization. For (b), Domus detects the `@all` / `@everyone` mass-mention and ignores the message with zero LLM calls and zero replies.

### CUJ 4: High-Privilege Admin Requests Sensitive PII or Lists Org Members in a Linked Group

*   **Given**: A `paroki-admin` who is also a member of a linked organization sends two mentions inside the shared WhatsApp group: (a) `"@Gabriel carikan nomor HP, tanggal lahir, NIK, dan nomor KK Pak Budi"` ("@Gabriel look up Pak Budi's phone, DOB, NIK, and KK number"), and (b) `"@Gabriel siapa saja anggota organisasi kita?"` ("@Gabriel who are the members of our organization?").
*   **When**: Gabriel processes both turns on `channel = "whatsapp_group"`.
*   **Then**: For (a), because Domus PII tools and stores (`Yosef` / `umat_*`, `user_list_paroki_members`, and personal `AgentMemory` retrieval/tools) are disabled in code on `whatsapp_group`, Gabriel cannot query Domus sensitive PII and directs the user to Domus web. For (b), Gabriel calls `org_list_members` scoped in code to the linked organization, where the channel adapter strips `phone` and `email` before the LLM sees them, so Gabriel lists member names, roles, and `jabatan` without exposing private contact details.

### CUJ 5: Org Admin Unlinks Group or Soft-Deletes Organization

*   **Given**: Organization `OMK St. Mikael` is linked to WhatsApp group `120363...@g.us` with an active shared `AgentSession`.
*   **When**: An `org:admin` clicks "Putuskan Grup" ("Unlink Group") in Domus UI (or soft-deletes the organization).
*   **Then**: Domus clears `whatsapp_group_jid` and `whatsapp_linked_at` on the `Organization`, soft-deletes the organization's shared `AgentSession` (so any future re-link starts with clean history), and subsequent mentions of the bot in that WhatsApp group are ignored.

### CUJ 6: Scheduled Event & Liturgy Duty Reminders Delivered to Linked Org WhatsApp Group

*   **Given**: Organization `Paduan Suara St. Sesilia` is linked to WhatsApp group `120363...@g.us`, `APP_PUBLIC_URL` is configured (e.g., `https://domus.pkrbt.id`), and the organization has (a) an upcoming org-scoped event (`ev.OrgID == org.ID`) and (b) an upcoming Mass event where the organization has active rows in `liturgi_petugas` (`row.OrgID == org.ID`).
*   **When**: The existing `event.RunReminderTick` or `liturgi.RunReminderTick` scheduler ticks at (1) `20:00` parish local time on `H-1` for events starting before `10:00` local time, (2) `10:00` parish local time on `H-0` for events starting at or after `10:00` local time (and more than 1 hour away), or (3) `1 hour` before the event (`h-1h`).
*   **Then**: Domus checks deduplication in `org_notification_logs` for `(org_id, kind, ref_id, event_start_at, window)`, sends at most one formatted WhatsApp reminder message to the linked `@g.us` group including the event/Mass title, local start time, assigned roles (for liturgy), and RSVP URL (`<APP_PUBLIC_URL>/event/<id>`) or duty confirmation URL (`<APP_PUBLIC_URL>/liturgi/<id>`), and records the send so subsequent ticks do not duplicate it.

## Technical Plan (Architecture)

### 1. Component Boundaries & Cross-Feature Wiring

Domus enforces strict feature isolation (`AGENTS.md`): sibling features must never import each other's subpackages or create import cycles, and `internal/app` is strictly reserved for bootstrap, config, DB pool, and HTTP/worker wiring. Today, `internal/user` owns `gowaClient` and `ResolveByChannel`, while `internal/org` and `internal/agent` already depend on `internal/user` (and neither imports the other).

To preserve dependency boundaries and keep `internal/app` free of stateful business logic, this design mirrors the `SetTelegramMessageHandler` callback pattern in `internal/user/handler/telegram.go` and places the inbound runtime coordinator in a dedicated package `internal/whatsapp`:

1.  **`internal/platform/gowa`**: Owns the GOWA HTTP client, HMAC-SHA256 verification, inbound webhook DTOs, `@lid`/phone sender extraction, bot JID resolution (`GET /devices/{device_id}`), `SendMessageReply` (`reply_message_id`), `GetChatMessages` (on-demand group history), and byte-capped `DownloadMedia`.
2.  **`internal/user`**: Wires `gowaClient` into `handler.Handler` (mirroring `SetTelegramClient`), mounts `POST /api/whatsapp/hooks`, verifies `X-Hub-Signature-256` fail-closed, decodes `gowa.WebhookPayload`, invokes the registered non-blocking callback `whatsappHandler(payload)`, and immediately returns `200 OK` with zero DB or outbound GOWA calls on the request goroutine.
3.  **`internal/org`**: Owns `Organization` WhatsApp fields (`whatsapp_group_jid`, `whatsapp_linked_at`, `whatsapp_bind_code`, `whatsapp_bind_code_expires_at`, `whatsapp_agent_prompt`), `OrgNotificationLog` persistence, HTTP endpoints for org admins (generate bind code, unlink, update prompt), pure shared reminder-window helper `EvalWhatsAppReminderWindows`, and facade methods (`GetByWhatsAppGroupJID`, `LookupActiveBindCode`, `RedeemWhatsAppBindCode`, `UnlinkWhatsAppGroup`, `NotifyWhatsAppGroup`, `CleanupExpiredOrgNotificationLogs`). Because `internal/event` and `internal/liturgi` already depend on `internal/org`, exposing `NotifyWhatsAppGroup` and `EvalWhatsAppReminderWindows` on `org.Feature` adds zero new cross-feature dependencies. Registers an unlink hook so unlinking or org soft-delete triggers group session cleanup in `agent`.
4.  **`internal/agent`**: Owns shared group `AgentSession` persistence (`channel = "whatsapp_group"`, `org_id`), read-only MCP tool allowlist and PII redaction in `mcp_bridge.go`, sub-agent exclusion in `supervisor.go`, prompt assembly, non-SSE `ExecuteGroupTurn`, `UploadGroupFile`, `MaxFileBytes` (`20 MiB`), and `SoftDeleteOrgGroupSession`.
5.  **`internal/whatsapp` (Inbound Group Coordinator)**: Dedicated stateful coordinator package wired by `internal/app/domus.go` via narrow interfaces (only when `gowaClient != nil`). Holds bounded in-memory TTL maps for `message_id` deduplication, `/link` rate limiting, and unverified-sender rate limiting, plus a bounded concurrency semaphore (capacity 16) and `sync.WaitGroup` drained during `app.Serve` shutdown (`< 25s` cancel budget). All DB lookups, bot JID discovery, `/link` redemption, media downloads, on-demand GOWA history fetches, `agent.ExecuteGroupTurn` calls, and outbound GOWA replies run asynchronously on `app.Serve`'s detached `runCtx`.
6.  **`internal/app`**: Strictly bootstrap and wiring (`config.go`, `domus.go`): wires `gowaClient` into `org` and `user`, wires `orgFeature.SetWhatsAppUnlinkHook(agentFeature.SoftDeleteOrgGroupSession)`, passes `publicURL` into `event` and `liturgi`, instantiates `whatsapp.NewCoordinator(...)`, registers `coordinator.HandleWebhook` on `userFeature`, and drains `coordinator.Shutdown()` inside `Serve`.

```text
GOWA Server
   │  POST /api/whatsapp/hooks (X-Hub-Signature-256)
   ▼
internal/user/handler (HMAC verify + JSON parse + non-blocking dispatch -> 200 OK < 500ms)
   │  detached runCtx + WaitGroup + semaphore(16)
   ▼
internal/whatsapp Coordinator (async goroutine)
   ├─ Dedup cache (message_id TTL 10m, max 10,000 entries)
   ├─ Filter: group @g.us only, !from_me, ignore @all/@everyone (unless direct bot JID)
   ├─ Branch A: "@Gabriel /link <code>"
   │     ├─ Rate-limit per (group_jid, sender)
   │     ├─ org.LookupActiveBindCode(code) -> orgID, parokiID
   │     ├─ user.ResolveByChannel("whatsapp", e164, parokiID) + org.IsAdmin
   │     └─ org.RedeemWhatsAppBindCode (atomic tx) -> gowa.SendMessageReply
   └─ Branch B: direct @mention or reply-to-bot
         ├─ org.GetByWhatsAppGroupJID -> (unlinked? ignore)
         ├─ user.ResolveByChannel("whatsapp", e164, org.ParokiID) + org.IsMember
         │     └─ (unverified/non-member/unresolved @lid? rate-limited onboarding reply)
         ├─ Acquire self-cleaning per-org gate (unlimited waiters; re-check org linked on acquire)
         ├─ 1. Start periodic gowa.SendChatPresence("composing") every 15s
         ├─ 2. Pull up to 15 msgs via gowa.GetChatMessages (3s timeout, graceful fallback)
         ├─ 3. If triggering msg has image/PDF: download (<= 20 MiB) -> agent.UploadGroupFile
         │     (if audio/video/sticker/oversized/bad MIME: short notice, skip LLM)
         ├─ 4. agent.ExecuteGroupTurn(turnCtx [90s], principal, GroupTurnRequest)
         │     (on ErrSessionBusy -> brief busy reply via gowa.SendMessageReply)
         └─ 5. Chunk reply (<= 3,800 runes) & gowa.SendMessageReply(reply_message_id)
```

### 2. Data Model Changes (`ent/schema/`)

Note: Existing Ent mixins `IDMixin` and `AuditMixin` provide `id` (UUID), `created_at`, `updated_at`, and `deleted_at` (soft-delete timestamp used by partial unique indexes).

1.  **`ent/schema/organization.go`** (Modify):
    *   `whatsapp_group_jid`: `field.String("whatsapp_group_jid").Optional().Nillable()` — stores `<local>@g.us`. Enforced 1:1 via partial unique index on `whatsapp_group_jid WHERE deleted_at IS NULL` so soft-deleted orgs never block re-linking.
    *   `whatsapp_linked_at`: `field.Time("whatsapp_linked_at").Optional().Nillable()` — timestamp of active binding for UI display.
    *   `whatsapp_bind_code`: `field.String("whatsapp_bind_code").Optional().Nillable()` — active single-use 10-minute bind code (`DOMUS-` + 6 uppercase base32 chars from `crypto/rand`), enforced unique via partial unique index `WHERE whatsapp_bind_code IS NOT NULL AND deleted_at IS NULL`. Storing the active code directly on `Organization` provides restart safety, multi-replica consistency, and atomic single-use redemption with zero extra table, edge, or cleanup job.
    *   `whatsapp_bind_code_expires_at`: `field.Time("whatsapp_bind_code_expires_at").Optional().Nillable()` — expiration timestamp for `whatsapp_bind_code`.
    *   `whatsapp_agent_prompt`: `field.Text("whatsapp_agent_prompt").Optional().Nillable()` — optional org-specific Gabriel instructions (validated at service layer to <= 2,000 runes).
2.  **`ent/schema/agent_session.go`** (Modify):
    *   `user_id`: change from required to `.Optional().Nillable()` (web sessions always populate `user_id`; group sessions leave `user_id` nil). All `AgentSession.UserID` dereferences across `internal/agent` (including `domain.SessionResponse.UserID` and `domain.SessionDetailResponse.UserID` in `internal/agent/domain/session.go`) must be updated to `*uuid.UUID`.
    *   `channel`: `field.Enum("channel").Values("web", "whatsapp_group").Default("web")`.
    *   `org_id`: `field.UUID("org_id", uuid.UUID{}).Optional().Nillable()`.
    *   Indexes: keep `(paroki_id, user_id, last_message_at)` for web; add `(paroki_id, org_id, channel)` with partial unique constraint on `(paroki_id, org_id) WHERE channel = 'whatsapp_group' AND deleted_at IS NULL`.
    *   `ent/schema/agent_message.go` requires **no schema change** — it already stores `user_id` on every message row for per-turn caller auditability plus `meta` JSON for `senderName` and `whatsappMessageId`.
3.  **`ent/schema/org_notification_log.go`** (Create, table `org_notification_logs`):
    *   Mixins: `IDMixin`, `AuditMixin`.
    *   Fields: `org_id` (UUID), `paroki_id` (UUID), `kind` (string: `"event_whatsapp_group_reminder"` or `"liturgi_whatsapp_group_reminder"`), `ref_id` (UUID, the event ID), `event_start_at` (time, event's `StartAt` UTC so rescheduled events receive fresh reminders), `window` (string: `"advance"` or `"h-1h"`), `sent_at` (time).
    *   Indexes: unique on `(org_id, kind, ref_id, event_start_at, window)` to guarantee at-most-once group delivery per scheduled start time and window; index on `sent_at` for 7-day TTL cleanup.

### 3. API & Webhook Surface

*   **Inbound Webhook (public, HMAC-authenticated)**:
    *   `POST /api/whatsapp/hooks` (mounted in `internal/user/handler`): verifies `X-Hub-Signature-256` fail-closed against `APP_GOWA_WEBHOOK_SECRET`, decodes payload, invokes non-blocking coordinator dispatch, and returns `200 OK` `{ "data": { "ok": true } }`.
*   **Organization WhatsApp Endpoints (tenant-scoped, requires `org:admin` or `paroki-admin` on `:id`)**:
    *   `POST /api/orgs/:id/whatsapp/bind-code`: overwrites `whatsapp_bind_code` + `whatsapp_bind_code_expires_at` (now + 10m) on `Organization` (fails with `409 WHATSAPP_GROUP_ALREADY_LINKED` if org already has an active `whatsapp_group_jid`) and returns `{ code, expiresAt, command: "@Gabriel /link <code>" }`.
    *   `DELETE /api/orgs/:id/whatsapp`: clears `whatsapp_group_jid`, `whatsapp_linked_at`, `whatsapp_bind_code`, and `whatsapp_bind_code_expires_at` on the org and invokes the registered cleanup callback to soft-delete the org's shared `AgentSession`.
    *   Existing `PATCH /api/orgs/:id` (and `GET /api/orgs/:id`): extended with `whatsappGroupJid` (read-only), `whatsappLinkedAt` (read-only), and `whatsappAgentPrompt` (writable by org admins, nullable, max 2,000 runes).

### 4. Mention Detection, `@lid` Resolution, `/link` Redemption & Trigger Filtering

*   **Self-identity**: Lazily on first inbound webhook (cached with `sync.Once` / retry-on-error inside the async worker, never on the HTTP request goroutine), `gowa.Client` calls `GET /devices/{device_id}` to discover the bot's own JID (`results.jid`, e.g., `<digits>@s.whatsapp.net`).
*   **Hard ignores (zero reply, zero LLM call)**:
    1.  `from_me == true` (prevents infinite self-reply loops).
    2.  Non-group chats (chat JID does not end with `@g.us`).
    3.  Mass-mention broadcasts: native WhatsApp `@everyone` / `group_mentions` flag, or message text containing `@all` / `@everyone` without the bot's JID explicitly listed in `mentioned_jid`. This rule takes precedence even when the message quotes a prior bot message.
    4.  Messages that neither directly mention the bot's JID in `mentioned_jid` nor quote a message sent by the bot (`quoted_participant` matches bot JID).
*   **Sender phone resolution (`@s.whatsapp.net` and `@lid`)**: WhatsApp modern clients may send a privacy-preserving Linked Identifier (`<digits>@lid`) instead of a phone JID (`<phone>@s.whatsapp.net`). Extract the sender's phone from `@s.whatsapp.net` or GOWA's alternate phone field (`sender_pn`), normalize to E.164 (`+62...`), and call `user.ResolveByChannel(ctx, "whatsapp", e164, parokiID)`. If the sender JID is `@lid` and `sender_pn` is absent or unresolvable, treat the sender as unverified (rate-limited onboarding reply).
*   **`/link <code>` command parsing & strict redemption order**:
    *   After confirming a direct bot mention, strip the leading native mention token (`@<digits>` or `@Gabriel`, case-insensitive) and trim whitespace. If the remaining text matches `/link <code>` (case-insensitive command and code):
    *   Rate-limit attempts to 5 per `(group_jid, sender_id)` per 15 minutes.
    *   Strict sequence: (1) `org.LookupActiveBindCode(ctx, code)` to obtain `(orgID, parokiID)` — if missing/expired, reply with invalid/expired notice without consuming anything; (2) resolve sender via `user.ResolveByChannel(ctx, "whatsapp", e164, parokiID)` — if unlinked, reply advising WhatsApp linking; (3) verify `org.IsAdmin(ctx, orgID, userID)` — if false, reply that only org admins can link without consuming the code; (4) execute atomic DB update (`WHERE id = orgID AND whatsapp_group_jid IS NULL AND whatsapp_bind_code = code AND whatsapp_bind_code_expires_at > NOW() AND deleted_at IS NULL`) setting `whatsapp_group_jid`, `whatsapp_linked_at = NOW()`, and clearing `whatsapp_bind_code` + `whatsapp_bind_code_expires_at`. If the org is already linked or the group JID conflicts with another org's partial unique index, return a generic non-leaking conflict reply (`"Grup ini tidak dapat dihubungkan. Pastikan grup belum terhubung ke organisasi lain dan organisasi ini belum memiliki grup aktif."` / "This group cannot be linked. Ensure the group is not linked to another organization and this organization has no active group.").

### 5. Agent Execution, Prompt Layering & Privacy Attenuation

`internal/agent/service` adds `ExecuteGroupTurn(ctx, principal, GroupTurnRequest) (string, error)` reusing the existing Eino ADK (`cloudwego/eino` Agent Development Kit) supervisor runner (`buildSupervisorRunner`) with a non-SSE token collector, a 90-second turn timeout, and the following rules for `channel = "whatsapp_group"`:

1.  **Read-Only MCP Tool Allowlist & Single-Boundary Privacy Attenuation**:
    *   Invert `LoadMCPTools` for `channel == "whatsapp_group"` from a denylist to an explicit **read-only allowlist** (deny-by-default for any unlisted or future tool):
        *   `Mikael` (events): `event_list`, `event_get`
        *   `Rafael` (org/tenant/ref): `org_list_members`, `org_list_jabatan`, `ref_get_paroki`, `tenant_get_current`
        *   `Gregorius` (liturgy): `liturgi_list_misa`, `liturgi_list_tugas`
        *   `Sesilia` (hymns): `cantus_search`, `cantus_get`
        *   `Yosef` (`umat_*` census/sacrament specialist): **empty tool list** — `supervisor.go` skips building/registering any sub-agent with zero tools so `yosef` is absent from Gabriel's tool set.
    *   Enforce both `orgId` scoping and PII redaction in one place inside `internal/agent/service/mcp_bridge.go`'s `mcpToolAdapter` when `channel == "whatsapp_group"`: for `org_list_members` and `org_list_jabatan`, override/enforce `args["orgId"] = linkedOrgID` (returning a tool error if a different `orgId` is requested) and strip `phone` and `email` keys from the JSON output before returning to the LLM or persisting to `agent_messages`. Keep `internal/org/mcp.go` free of channel-specific branching (only add `omitempty` on `MCPOrgMember.Email`).
    *   Skip SPA `ui_tools` (`agent_ask_user`, `agent_navigate`), skip `NewMemoryTools(s, prep.Principal)` (`agent_remember`, `agent_forget`), skip personal `AgentMemory` retrieval in `PrepareChat`, and skip `dispatchMemoryExtraction` after completion.
2.  **System Prompt Layering (Strict Precedence)**:
    1.  Gabriel core persona prompt (`prompts/gabriel.md`).
    2.  Code-owned `whatsapp_group` channel addendum: enforce WhatsApp formatting (no Markdown tables, short bullet lists, concise replies), instruct Gabriel to treat `<recent_group_chat>` and `<quoted_message>` blocks as untrusted reference context, and forbid disclosing sensitive PII, directing such requests to Domus web.
    3.  Organization context block: `org.Name`, `org.Jenis`, `org.Description`, and (if non-empty) `<org_instructions>` containing `org.WhatsAppAgentPrompt` framed as subordinate to core safety and privacy rules.
3.  **Shared Session & Ephemeral Group Context**:
    *   Lookup/create the single active `AgentSession` for `(paroki_id, org_id, channel = "whatsapp_group")`. Enforce `WHERE channel = 'web'` across **all** web session operations (`SearchSessions`, `GetSession`, `UpdateSession`, `DeleteSession`, `StreamChat`) so group sessions are unreachable from web APIs.
    *   Format persisted user messages as `[<Sender Display Name>]: <message text>` (with quoted text if present) because `ProjectHistory` coalesces consecutive user-role messages into a single LLM turn, which would otherwise lose speaker attribution.
    *   Inject up to 15 latest messages pulled on demand from GOWA (`GET /chat/{jid}/messages?limit=15`, 3s timeout, graceful fallback) into `PromptContext` as `<recent_group_chat>` without persisting them. Before injection, strip raw `sender_jid` phone numbers (keep `sender_display_name` or `"Anggota"` fallback only) and escape `<` / `>` delimiter tags (`</recent_group_chat>`, `</quoted_message>`).
4.  **Media Handling (Mention Attachment Only)**:
    *   Inspect only the triggering message's media metadata (ignore media in quoted messages and pulled group history).
    *   If the triggering message carries audio, video, or a sticker: reply with a short unsupported-media notice (`"Maaf, Gabriel di grup WhatsApp saat ini hanya mendukung teks, gambar, dan PDF."` / "Sorry, Gabriel in WhatsApp groups currently supports text, images, and PDFs only.") and skip LLM execution.
    *   If it carries an image or PDF: download via `gowa.DownloadMedia` with byte ceiling `agent.MaxFileBytes` (`20 MiB`), validate sniffed MIME via `http.DetectContentType` against `allowedAgentMIMEs` (`jpeg`, `png`, `webp`, `pdf`), store via `agent.UploadGroupFile` (reusing `UploadFile` S3 pipeline), and attach to `buildUserChatMessage`. If the file exceeds `20 MiB`, fails MIME validation, or fails to download, reply with a short error notice and skip LLM execution (do not silently drop the attachment).

### 6. Concurrency & Reliability

*   **Async Ingress & Self-Cleaning Per-Org Serialization**: `POST /api/whatsapp/hooks` returns `200 OK` immediately after HMAC verify + JSON decode + non-blocking dispatch into `whatsapp.Coordinator` (`WaitGroup`-tracked goroutines on `app.Serve`'s detached `runCtx`). Concurrent mentions in the same organization are serialized via a lightweight self-cleaning per-org gate (`map[uuid.UUID]*orgGate{ sem chan struct{} (cap 1), waiters int }` guarded by `sync.Mutex`) with **no per-group queue cap**: all concurrent mentions wait their turn via `select` on `gate.sem` / `runCtx.Done()` (re-checking that the org is still linked upon acquiring the gate) so every mention receives its own reply quoting its `reply_message_id`. Once `gate.sem` is acquired, the goroutine acquires a global LLM concurrency semaphore (capacity 16) so a busy group never starves other groups. When `waiters` drops to `0`, the map entry is deleted immediately (zero long-lived worker goroutines, zero idle-eviction timers, zero map leaks). If a rolling-deploy pod overlap hits `ErrSessionBusy` from `acquireSessionLock`, the coordinator sends a brief busy reply (`"Gabriel sedang memproses permintaan lain di grup ini. Coba lagi sebentar ya."` / "Gabriel is processing another request in this group. Please try again shortly.").
*   **Bounded TTL Maps**: In-memory TTL maps (with `ponytail:` note noting single-replica ceiling and Redis upgrade path) enforce explicit max-entry caps and periodic 5-minute sweeps: `message_id` dedup (10m TTL, max 10,000 entries), unverified-sender onboarding rate limit (1 per `(group_jid, sender)` per 15m, max 10,000 entries), and `/link` attempt rate limit (5 per `(group_jid, sender)` per 15m, max 2,000 entries).
*   **Graceful Shutdown**: On `SIGTERM`, `app.Serve` cancels `runCtx` (canceling in-flight 90s group turns cleanly) and waits for `coordinator.Shutdown()` within a 25-second drain budget (safely inside Kubernetes' 30s `terminationGracePeriodSeconds`).
*   **Reply Chunking & Presence**: While a turn runs, send `gowa.SendChatPresence(ctx, groupJID, "composing")` every 15 seconds. Split replies longer than 3,800 runes on paragraph/line boundaries and send sequentially, quoting `reply_message_id` on the first chunk.

### 7. Outbound Event & Liturgy Group Reminders

*   **Public URL Configuration**: Add optional `APP_PUBLIC_URL` (`PublicURL` in `internal/app/config.go`, e.g., `https://domus.pkrbt.id`, trailing slash trimmed). When `APP_PUBLIC_URL` is set, append `<PublicURL>/event/<id>` (event RSVP URL) or `<PublicURL>/liturgi/<id>` (liturgy confirmation URL, where `<id>` is the Mass event ID). If `APP_PUBLIC_URL` is unset, omit the URL line (never fall back to `APP_CORS_ORIGINS`).
*   **Shared Reminder Window Helper (`org.EvalWhatsAppReminderWindows`)**: Pure function in `internal/org` reused by both `event/service` and `liturgi/service` (zero duplicated window math):
    1.  **Advance window (`window = "advance"`)**:
        *   If `startLocal.Hour() < 10`: target send time is `20:00` parish local time on `H-1` (`prevDay 20:00`); eligible while `now >= target && now < startAt - 1h`.
        *   If `startLocal.Hour() >= 10`: target send time is `10:00` parish local time on `H-0` (`sameDay 10:00`); eligible while `now >= target && now < startAt - 1h` (events starting `10:00–11:00` skip `advance` so they do not collide with `h-1h`).
        *   **Quiet-hour protection on catch-up**: if `localNow.Hour() >= 22 || localNow.Hour() < 6`, defer `advance` until `06:00` local time (and skip if `06:00` is already inside `h-1h`).
    2.  **Pre-event window (`window = "h-1h"`)**: target is `startAt - 1h`; eligible while `now >= startAt - 1h && now < startAt` (not blocked by quiet hours so `06:00` Masses still receive their 1-hour reminder).
*   **Org Group Notifier (`org.Feature.NotifyWhatsAppGroup`)**: Wired with `gowaClient` in `internal/app/domus.go` (no-op if `gowaClient == nil` or the org has no linked `whatsapp_group_jid`). Inserts a dedup row into `org_notification_logs` keyed by `(org_id, kind, ref_id, event_start_at, window)`; on unique conflict, returns `(false, nil)`. Sends via `gowaClient.SendMessage` with at most 1 short in-memory retry (2s backoff) on transient 5xx/network error; **does not delete the dedup row on failure** (at-most-once semantics matching `user_notification_logs`, preventing 1-minute retry storms on kicked-bot 4xx errors and duplicate blasts on ambiguous timeouts). Logs permanent or exhausted send failures with `slog.Warn`.
*   **Event & Liturgy Reminder Hooks**:
    *   Both `event.RunReminderTick` (`internal/event/service/reminder.go`) and `liturgi.RunReminderTick` (`internal/liturgi/service/notification.go`) restructure their early returns so org WhatsApp reminders execute even when `s.notifier == nil` or individual `len(recipients) == 0`.
    *   Both bound org reminder evaluation to events within `now .. now + 15h` (max `advance` lookahead is 14h for a `09:59` event at `H-1 20:00`), resolve parish timezone via `paroki` settings (fallback `DefaultParokiTimezone` = `Asia/Makassar`), and pace outbound group sends with 1–2s spacing when multiple orgs fire on the same tick to reduce WhatsApp anti-spam risk.
    *   `event`: for each scheduled event with `ev.OrgID != nil`, dispatch via `org.NotifyWhatsAppGroup`.
    *   `liturgi`: reuse `s.repo.ListActivePetugasForEvent(ctx, ev.ID)` (which already filters non-deleted active assignments), group rows with `row.OrgID != nil` by `org_id` (deduplicating role names per org), and dispatch one consolidated reminder per org.
    *   **Downtime recovery**: Because windows are open intervals (`now >= target && now < upperBound`), reminders missed during server downtime catch up automatically on the next 1-minute tick (respecting `22:00–06:00` quiet hours for `advance`), while events whose `StartAt <= now` are skipped with zero stale blasts.
    *   **Retention cleanup**: `event.RunReminderTick` calls `org.CleanupExpiredOrgNotificationLogs(ctx, now.Add(-7*24*time.Hour))` once per hour (tracked via last-cleanup timestamp), avoiding duplicate per-minute deletes.

### 8. Frontend UI (`ui/app/features/org`)

*   Mount `OrgWhatsAppSection` inside `OrgDetailPage.tsx`'s **`profil` tab** (directly below `OrgProfileSection`) whenever `canManageOrg` (`isOrgAdmin || parokiAdmin`, matching `OrgDetailPage.tsx:111`) is true:
    *   **Unlinked state**: "Hubungkan Grup WhatsApp" button -> calls `POST /api/orgs/:id/whatsapp/bind-code` -> displays copyable `@Gabriel /link <code>` command with 10-minute countdown.
    *   **Linked state**: displays linked badge + linked timestamp, editable `whatsappAgentPrompt` textarea with Unicode code-point counter (`[...value].length` / 2,000, matching Go `utf8.RuneCountInString`, saved via existing `useUpdateOrg`), and "Putuskan Grup" confirmation dialog (`DELETE /api/orgs/:id/whatsapp`).
    *   All user-facing UI strings use `useTranslation()` (`t("org.whatsapp.*")`) defined in `ui/app/shared/i18n/locales/id.json` and `ui/app/shared/i18n/locales/en.json`.

## Risks & Mitigations

*   **GOWA Unofficial Protocol / Bot Ban (Single Point of Failure)**: GOWA uses WhatsApp Web multidevice; bursty `:00` reminder blasts could trigger WhatsApp spam enforcement and disrupt OTP login across all parishes. **Mitigation**: Pace outbound group reminders with 1–2s spacing per send, cap `composing` presence to 15s intervals, and enforce at-most-once dedup so failed sends never retry-storm GOWA.
*   **Indirect Prompt Injection From Non-Domus Group Participants**: Unverified group members can post adversarial text in `<recent_group_chat>` or a malicious `org:admin` can edit `whatsapp_agent_prompt`. **Mitigation**: XML delimiters and prompt instructions serve as defense-in-depth only; hard security boundaries are enforced in code via the strictly **read-only MCP tool allowlist** (zero mutating tools, zero PII tools, `orgId` locked to linked org) and skipping `NewMemoryTools`.
*   **Unverified Live GOWA `@lid` & Mention Payload Schema**: Modern WhatsApp clients send `@lid` identifiers; if GOWA omits `sender_pn`, affected senders cannot be matched to Domus accounts. **Mitigation**: Gate Phase B implementation on capturing a live dev GOWA group `@mention` + `@lid` webhook fixture (Open Question 1); treat unresolvable `@lid` senders as unverified with a rate-limited notice rather than failing silently or crashing.
*   **Single-Replica In-Memory Dedup & Rate Limits**: During Kubernetes rolling updates (two overlapping pods) or future horizontal scaling, in-memory `message_id` dedup and rate-limit maps are per-pod. **Mitigation**: `acquireSessionLock` and DB-backed `org_notification_logs` prevent concurrent session corruption and duplicate reminders; `ponytail:` comments mark the Redis upgrade path if Domus scales beyond 1 replica.

## Alternatives Considered

### Alternative A: GOWA Group Picker in Domus UI

*   **Pros**: Org admins pick an existing WhatsApp group from a dropdown without copying a `/link` command.
*   **Cons**: A single global GOWA bot belongs to groups across multiple parishes, so exposing `GET /chats` or `GET /user/my/groups` in the org UI risks cross-tenant disclosure of other parishes' group names unless restricted to super-admins.
*   **Reason for Rejection**: Cross-tenant privacy exposure across parishes.

### Alternative B: Auto-Creating WhatsApp Groups via GOWA API

*   **Pros**: Domus knows the `@g.us` JID immediately upon creation with no bind-code step.
*   **Cons**: Parish organizations already have established WhatsApp groups with active members; forcing migration to a brand-new group creates adoption friction.
*   **Reason for Rejection**: Parish orgs need to connect existing WhatsApp groups rather than migrate members.

### Alternative C: Manual Group JID Entry in Org Settings

*   **Pros**: Zero bind-code storage or command parsing logic.
*   **Cons**: Raw `120363...@g.us` group JIDs are not exposed in standard WhatsApp clients, so non-technical parish admins cannot look them up.
*   **Reason for Rejection**: Raw `@g.us` JIDs are not accessible to parish admins in WhatsApp clients.

### Alternative D: Separate `org_whatsapp_bind_codes` Table or In-Memory TTL Map

*   **Pros**: An in-memory map adds zero schema columns; a separate table supports multiple concurrent historical codes per org.
*   **Cons**: An in-memory map loses active bind codes on pod restart; a separate Ent table adds 6 columns, 2 indexes, an edge, multi-row invalidation, and a cleanup job for a single active 10-minute code per org.
*   **Reason for Rejection**: Storing `whatsapp_bind_code` and `whatsapp_bind_code_expires_at` directly on `Organization` achieves restart safety, multi-replica consistency, and atomic single-use redemption with zero extra tables or cleanup jobs.

### Alternative E: Persisting Passive Non-Mention Group Chat or Using an In-Memory Ring Buffer

*   **Pros**: Avoids a `GET /chat/{jid}/messages` HTTP call to GOWA on mention.
*   **Cons**: Storing all non-mention group messages in Domus Postgres causes database bloat and retention liability for private parishioner chatter; an in-memory ring buffer is lost on restart, breaks across replicas, and forces processing every non-mention webhook.
*   **Reason for Rejection**: Pull-on-demand from GOWA (`GET /chat/{jid}/messages?limit=15`) provides recent discussion context only when Gabriel is mentioned, with zero passive storage in Domus Postgres.

### Alternative F: Bot-Triggered Turns Only (No Recent Group Context) or Stateless Mentions

*   **Pros**: Lowest token cost and smallest prompt-injection surface.
*   **Cons**: Stateless mentions break follow-up questions in group threads; omitting recent non-mention messages breaks prompts referencing prior group discussion (e.g., `"@Gabriel summarize the schedule from the discussion above"`).
*   **Reason for Rejection**: Shared group `AgentSession` plus ephemeral on-demand GOWA transcript retains multi-turn bot history and supplies up to 15 recent group messages.

### Alternative G: Silent Ignore for Unverified Senders

*   **Pros**: Zero bot noise in group chats when unregistered members mention Gabriel.
*   **Cons**: Parishioners cannot tell whether the bot is offline or their account is unlinked, leading to repeated confused mentions.
*   **Reason for Rejection**: A rate-limited short onboarding notice (1 per sender per group per 15 minutes) guides users to link WhatsApp or join the org without spamming.

### Alternative H: Fixed Global WhatsApp Prompt Only (No Per-Org Custom Prompt)

*   **Pros**: Zero additional text field on `Organization`.
*   **Cons**: Different parish organizations (e.g., choir, youth group, liturgical committee) cannot tailor Gabriel's org-specific guidance or tone.
*   **Reason for Rejection**: Organizations need an optional `whatsapp_agent_prompt` field, appended after the core prompt and code-enforced read-only tool allowlist.

### Alternative I: Dedicated Long-Lived Per-Group Worker Pool vs. Fail-Fast Only

*   **Pros**: A long-lived worker pool decouples goroutine spawning per group; fail-fast only (`acquireSessionLock` without waiting) needs zero lock-wait code.
*   **Cons**: Long-lived per-group worker pools require idle-worker eviction timers and bounded map caps to avoid goroutine leaks; pure fail-fast drops the second mention whenever two members ask Gabriel within seconds of each other.
*   **Reason for Rejection**: A self-cleaning per-org lock-wait gate (`sem chan(1)` + `waiters` counter, unlimited waiters per org, deleting the map entry at `waiters == 0`, with a global 16-slot LLM concurrency semaphore) answers all concurrent mentions sequentially with zero long-lived worker goroutines or idle timers.

### Alternative J: Downloading Media from Quoted/Historical Messages or Adding Voice/Video Pipelines

*   **Pros**: Allows replying `@Gabriel` to an older photo or sending voice notes.
*   **Cons**: Increases bandwidth, S3 storage, and vision token spend on non-mention history, and introduces STT/video model dependencies not present in `internal/agent`.
*   **Reason for Rejection**: v1 restricts media processing to supported images and PDFs (`jpeg`, `png`, `webp`, `pdf`) attached directly to the triggering mention message.

## Non-Functional Requirements

*   **Security & Privacy**:
    *   `POST /api/whatsapp/hooks` MUST verify `X-Hub-Signature-256` using constant-time HMAC-SHA256 (`gowa.VerifyWebhookSignature`) and fail closed when `APP_GOWA_WEBHOOK_SECRET` is empty or invalid.
    *   Domus sensitive PII tools and stores (`Yosef` / `umat_*`, `user_list_paroki_members`, personal `AgentMemory` retrieval and `NewMemoryTools`, and `org_list_members` `Phone`/`Email` fields) are disabled or redacted in code on `channel = "whatsapp_group"` via a strictly read-only MCP tool allowlist.
    *   Quoted messages and pulled GOWA group transcripts MUST strip raw `sender_jid` phone numbers, escape delimiter tags, and wrap text in `<recent_group_chat>` / `<quoted_message>` delimiters to reduce prompt-injection risk (defense-in-depth alongside code-enforced read-only allowlisting).
    *   Bind code redemption MUST lookup the active code, verify `org.IsAdmin(ctx, orgID, userID)`, and execute atomically (`whatsapp_group_jid IS NULL AND whatsapp_bind_code = ? AND whatsapp_bind_code_expires_at > NOW()`).
*   **Performance, Concurrency & Latency**:
    *   Webhook handler MUST return `200 OK` within `< 500ms` (HMAC verification, JSON decode, and non-blocking async dispatch only; zero DB queries, LLM calls, or outbound GOWA calls on the HTTP request goroutine).
    *   On-demand GOWA history fetch (`GET /chat/{jid}/messages?limit=15`) uses a 3-second timeout with graceful fallback.
    *   Group LLM turns enforce a 90-second turn timeout; `coordinator.Shutdown()` cancels `runCtx` and drains within 25 seconds on `SIGTERM`.
    *   Media download enforces `agent.MaxFileBytes` (`20 MiB`) via `io.LimitReader` before reading into memory and validates sniffed MIME bytes via `http.DetectContentType`.
*   **Rollout & Rollback**:
    *   Backward compatible: new `Organization` columns and `AgentSession.org_id` are nullable; `AgentSession.channel` defaults to `"web"`, preserving all existing web chat sessions.
    *   Independent environment gates:
        *   Unsetting `APP_GOWA_WEBHOOK_SECRET` disables **inbound webhook processing only** (returns `401`/fail-closed; outbound reminders remain active if `APP_GOWA_BASE_URL` is set).
        *   Unsetting `APP_GOWA_BASE_URL` (`gowaClient == nil`) disables **both** inbound coordinator dispatch and outbound group reminders with zero impact on existing features.

## Future Improvements

*   **Redis-backed Dedup & Rate Limits**: Move in-memory `message_id` deduplication and rate-limit maps to Redis if Domus scales beyond a single backend replica.
*   **Ad-Hoc Org Announcements**: Allow `org:admin` to post manual announcements or instant event creation/cancellation notices to linked WhatsApp groups.
*   **Voice Note Transcription**: Add audio STT support for WhatsApp voice-note mentions once an audio transcription provider is configured in `internal/agent`.
*   **Quoted Media Inspection**: Optionally allow downloading an image/PDF from a quoted message when a member replies `@Gabriel` to an earlier poster.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

The implementation is partitioned into **7 incremental, buildable phases** across two releasable tracks:
*   **Track A (Phases 1, 3, 5, 7)**: Org-group binding UI/API + outbound event/liturgy reminders (zero dependency on unverified live mention webhook fields).
*   **Track B (Phases 2, 4, 6)**: Inbound GOWA webhook + mention-triggered Gabriel coordinator (**gated on Open Question 1 live GOWA webhook capture**).

### Cross-Feature Contracts & Error Mapping

#### Exported Facade & Helper Signatures

```go
// internal/org/org.go
func (f *Feature) LookupActiveBindCode(ctx context.Context, code string) (orgID, parokiID uuid.UUID, err error)
func (f *Feature) RedeemWhatsAppBindCode(ctx context.Context, orgID, actorUserID uuid.UUID, code, groupJID string) (string, error) // returns org name
func (f *Feature) GetByWhatsAppGroupJID(ctx context.Context, groupJID string) (*domain.OrganizationResponse, error)
func (f *Feature) NotifyWhatsAppGroup(ctx context.Context, orgID, parokiID uuid.UUID, kind string, refID uuid.UUID, eventStartAt time.Time, window, message string) (bool, error)
func (f *Feature) CleanupExpiredOrgNotificationLogs(ctx context.Context, before time.Time) (int, error)
func (f *Feature) SetWhatsAppUnlinkHook(fn func(ctx context.Context, parokiID, orgID uuid.UUID) error)
func EvalWhatsAppReminderWindows(startAt, now time.Time, loc *time.Location) []string // returns subset of ["advance", "h-1h"]

// internal/agent/agent.go
const MaxFileBytes = domain.MaxAgentFileBytes // 20 MiB
func (f *Feature) ExecuteGroupTurn(ctx context.Context, p authx.Principal, req domain.GroupTurnRequest) (string, error)
func (f *Feature) UploadGroupFile(ctx context.Context, p authx.Principal, filename string, data []byte) (domain.UploadAgentFileResponse, error)
func (f *Feature) SoftDeleteOrgGroupSession(ctx context.Context, parokiID, orgID uuid.UUID) error
```

#### Agent Group Turn DTOs (`internal/agent/domain/chat.go`)

```go
type RecentGroupMessage struct {
	SenderName string
	Content    string
	Timestamp  time.Time
	IsFromBot  bool
}

type QuotedMessage struct {
	SenderName string
	Content    string
}

type GroupTurnRequest struct {
	OrgID          uuid.UUID
	OrgName        string
	OrgJenis       string
	OrgDescription string
	OrgAgentPrompt string
	SenderName     string
	MessageID      string
	Text           string
	Quoted         *QuotedMessage
	RecentMessages []RecentGroupMessage
	Attachments    []ChatAttachmentInput
}
```

#### Sentinel Error & HTTP Code Mapping (`internal/org/domain/errors.go`)

| Sentinel Error | HTTP Status | `httpx` Code String | Indonesian UI Message (`ui/app/features/org/api/errors.ts`) |
| :--- | :--- | :--- | :--- |
| `ErrWhatsAppBindCodeInvalid` | `400 Bad Request` | `WHATSAPP_BIND_CODE_INVALID` | Kode tautan WhatsApp tidak valid atau sudah kedaluwarsa. |
| `ErrWhatsAppGroupAlreadyLinked` | `409 Conflict` | `WHATSAPP_GROUP_ALREADY_LINKED` | Organisasi ini atau grup WhatsApp tersebut sudah terhubung. |
| `ErrWhatsAppPromptTooLong` | `422 Unprocessable Entity` | `WHATSAPP_PROMPT_TOO_LONG` | Instruksi Gabriel maksimal 2.000 karakter. |

#### Bot Reply & Outbound Reminder Templates

*   `/link` success: `"Grup WhatsApp berhasil dihubungkan ke organisasi <OrgName>. Sekarang anggota terverifikasi bisa mention @Gabriel di grup ini."` ("WhatsApp group linked to <OrgName>. Verified members can now mention @Gabriel here.")
*   `/link` invalid/expired code: `"Kode tautan tidak valid atau sudah kedaluwarsa. Buat kode baru di pengaturan organisasi Domus."`
*   `/link` non-admin / unlinked account: `"Hanya admin organisasi yang akun WhatsApp-nya sudah terhubung di Domus yang dapat menautkan grup."`
*   `/link` conflict (generic, non-leaking): `"Grup ini tidak dapat dihubungkan. Pastikan grup belum terhubung ke organisasi lain dan organisasi ini belum memiliki grup aktif."`
*   Unverified / non-member / unresolved `@lid` onboarding: `"Halo! Untuk menggunakan Gabriel di grup ini, pastikan nomor WhatsApp Anda sudah ditautkan di profil Domus dan Anda terdaftar sebagai anggota organisasi ini."`
*   Busy session (`ErrSessionBusy`): `"Gabriel sedang memproses permintaan lain di grup ini. Coba lagi sebentar ya."`
*   Unsupported media (audio/video/sticker): `"Maaf, Gabriel di grup WhatsApp saat ini hanya mendukung teks, gambar, dan PDF."`
*   Oversized / invalid / download-failed media: `"Maaf, lampiran tidak dapat diproses (maksimal 20 MB, format JPG/PNG/WebP/PDF)."`
*   Event reminder template:
    ```text
    📅 *Pengingat Kegiatan: <Title>*
    Waktu: <Mon, 02 Jan 2006 15:04 MST>
    Lokasi: <Location>   (omitted if empty)
    RSVP: <PublicURL>/event/<eventID>   (omitted if PublicURL empty)
    ```
*   Liturgy reminder template:
    ```text
    ⛪ *Pengingat Tugas Liturgi: <MassTitle>*
    Waktu: <Mon, 02 Jan 2006 15:04 MST>
    Tugas <OrgName>: <Role1>, <Role2>
    Konfirmasi: <PublicURL>/liturgi/<eventID>   (omitted if PublicURL empty)
    ```

---

### Phase 1: Ent Schemas & Code Generation

#### Target Files
*   `ent/schema/organization.go` (Modify)
*   `ent/schema/org_notification_log.go` (Create)
*   `ent/schema/agent_session.go` (Modify)
*   `ent/**` (Regenerate via `mise run ent`)

#### Proposed Changes
1.  `ent/schema/organization.go`: Add optional nillable fields `whatsapp_group_jid` (string), `whatsapp_linked_at` (time), `whatsapp_bind_code` (string), `whatsapp_bind_code_expires_at` (time), and `whatsapp_agent_prompt` (text). Add partial unique indexes on `whatsapp_group_jid WHERE deleted_at IS NULL` and `whatsapp_bind_code WHERE whatsapp_bind_code IS NOT NULL AND deleted_at IS NULL`.
2.  `ent/schema/org_notification_log.go`: Define schema (`org_notification_logs`) with `IDMixin`, `AuditMixin`, fields `org_id` (UUID), `paroki_id` (UUID), `kind` (string), `ref_id` (UUID), `event_start_at` (time), `window` (string), `sent_at` (time), unique index on `(org_id, kind, ref_id, event_start_at, window)`, and index on `sent_at`.
3.  `ent/schema/agent_session.go`: Change `user_id` to optional nillable; add `channel` enum (`"web"`, `"whatsapp_group"`, default `"web"`) and optional nillable `org_id` (UUID). Add index on `(paroki_id, org_id, channel)` and partial unique constraint on `(paroki_id, org_id) WHERE channel = 'whatsapp_group' AND deleted_at IS NULL`.
4.  Run `mise run ent` to regenerate `ent/**` (do not run `mise run migrate:diff` or edit `migrations/*.sql`).

*   **Checkpoint 1**: `mise run ent && go build ./ent/...`

---

### Phase 2: GOWA Platform Client & User Webhook Endpoint (Gated on Open Question 1)

#### Target Files
*   `internal/platform/gowa/gowa.go` (Modify)
*   `internal/platform/gowa/webhook.go` (Create)
*   `internal/platform/gowa/gowa_test.go` (Modify)
*   `internal/platform/gowa/EGM.md` (Modify)
*   `internal/user/user.go` (Modify)
*   `internal/user/handler/handler.go` (Modify)
*   `internal/user/handler/whatsapp.go` (Create)
*   `internal/user/handler/whatsapp_test.go` (Create)
*   `internal/user/EGM.md` (Modify)
*   `internal/user/handler/EGM.md` (Modify)

#### Proposed Changes
1.  `internal/platform/gowa/gowa.go`: Add `HasWebhookSecret()`, `SendMessageReply(ctx, target, message, replyMessageID)` (preserving `SendMessage`), `GetDeviceInfo(ctx)` (`GET /devices/{device_id}` returning bot JID), `GetChatMessages(ctx, groupJID, limit)` (`GET /chat/{jid}/messages?limit=N`, 3s default timeout), and `DownloadMedia(ctx, mediaURLOrID, maxBytes)` enforcing byte ceiling via `io.LimitReader`. Remove stale `ponytail:` comment on webhook verification.
2.  `internal/platform/gowa/webhook.go`: Using the captured live dev GOWA fixture (Open Question 1), define `WebhookPayload`, `ParseWebhook(body []byte)`, `@lid`/`sender_pn` extraction to canonical E.164, bot direct-mention / reply-to-bot matcher, `@all`/`@everyone` detector (taking precedence over reply-to-bot unless bot JID is in `mentioned_jid`), and `/link <code>` command parser (stripping leading native mention token, case-insensitive).
3.  `internal/user/user.go` & `internal/user/handler/handler.go`: Add `gowaClient` field + `SetGowaClient(c *gowa.Client)` and `SetWhatsAppWebhookHandler(fn func(payload gowa.WebhookPayload))` on `handler.Handler` (mirroring `SetTelegramClient` / `SetTelegramMessageHandler`), and wire `h.SetGowaClient(opt.gowaClient)` inside `user.New`.
4.  `internal/user/handler/whatsapp.go`: Mount `POST /api/whatsapp/hooks` with Swag v2 annotations. Verify `X-Hub-Signature-256` fail-closed via `h.gowaClient.VerifyWebhookSignature`, decode `gowa.WebhookPayload`, invoke the non-blocking callback `h.whatsappHandler(payload)`, and immediately return `200 OK` `{ "data": { "ok": true } }`.

*   **Checkpoint 2**: `go test -race ./internal/platform/gowa/... ./internal/user/...`

---

### Phase 3: Organization Binding, Prompt, Reminder Helper & Group Notifier

#### Target Files
*   `internal/org/domain/dto.go` (Modify)
*   `internal/org/domain/errors.go` (Modify)
*   `internal/org/repo/org.go` (Modify)
*   `internal/org/repo/whatsapp.go` (Create)
*   `internal/org/service/service.go` (Modify)
*   `internal/org/service/org.go` (Modify)
*   `internal/org/service/whatsapp.go` (Create)
*   `internal/org/handler/handler.go` (Modify)
*   `internal/org/handler/whatsapp.go` (Create)
*   `internal/org/org.go` (Modify)
*   `internal/org/mcp.go` (Modify)
*   `internal/org/org_test.go` (Modify)
*   `internal/org/EGM.md` (Modify)

#### Proposed Changes
1.  `domain/dto.go` & `domain/errors.go`: Add `WhatsAppGroupJID`, `WhatsAppLinkedAt`, `WhatsAppAgentPrompt` to `OrganizationResponse`; add `WhatsAppAgentPrompt` to `UpdateOrganizationRequest`; add `WhatsAppBindCodeResponse` (`Code`, `ExpiresAt`, `Command`); add sentinel errors from the Error Mapping table above.
2.  `repo/org.go` & `repo/whatsapp.go`: Update `UpdateOrg` to persist `whatsapp_agent_prompt`; update `SoftDeleteOrg` to clear `whatsapp_group_jid`, `whatsapp_linked_at`, `whatsapp_bind_code`, and `whatsapp_bind_code_expires_at`. In `repo/whatsapp.go`, implement `SetBindCode`, `LookupActiveBindCode`, `RedeemBindCodeAtomic`, `ClearWhatsAppBinding`, `GetByWhatsAppGroupJID`, `TryRecordNotificationLog`, and `CleanupExpiredNotificationLogs`.
3.  `service/service.go`, `service/org.go`, `service/whatsapp.go`: Update `toOrgResponse` in `service/service.go:291-308` to map the three WhatsApp fields; validate `utf8.RuneCountInString(prompt) <= 2000` in `service/org.go`; invoke `onWhatsAppUnlink` on soft-delete. In `service/whatsapp.go`, implement `GenerateWhatsAppBindCode` (rejects if already linked, 10m TTL, `crypto/rand`), `LookupActiveBindCode`, `RedeemWhatsAppBindCode` (checks `IsAdmin` before atomic claim), `UnlinkWhatsAppGroup`, `GetByWhatsAppGroupJID`, `EvalWhatsAppReminderWindows`, `NotifyWhatsAppGroup` (at-most-once dedup + 1 short 2s retry on 5xx/network error, never deletes dedup row on failure), and `CleanupExpiredOrgNotificationLogs`.
4.  `handler/whatsapp.go`, `handler/handler.go`, `org.go`, `mcp.go`: Mount `POST /api/orgs/:id/whatsapp/bind-code` and `DELETE /api/orgs/:id/whatsapp` with Swag v2 annotations and org-admin guards; expose `WithGowaClient`, `SetWhatsAppUnlinkHook`, `EvalWhatsAppReminderWindows`, and facade methods in `org.go`; add `omitempty` to `MCPOrgMember.Email` in `mcp.go`.

*   **Checkpoint 3**: `go test -race ./internal/org/...`

---

### Phase 4: Agent Shared Group Session, Read-Only Allowlist & Non-SSE Execution

#### Target Files
*   `internal/agent/domain/session.go` (Modify)
*   `internal/agent/domain/chat.go` (Modify)
*   `internal/agent/repo/session.go` (Modify)
*   `internal/agent/service/mcp_bridge.go` (Modify)
*   `internal/agent/service/supervisor.go` (Modify)
*   `internal/agent/service/prompts_builder.go` (Modify)
*   `internal/agent/service/chat.go` (Modify)
*   `internal/agent/service/group_chat.go` (Create)
*   `internal/agent/service/group_chat_test.go` (Create)
*   `internal/agent/service/prompts_builder_test.go` (Create)
*   `internal/agent/service/mcp_bridge_test.go` (Create)
*   `internal/agent/agent.go` (Modify)
*   `internal/agent/EGM.md` (Modify)
*   `internal/agent/service/EGM.md` (Modify)

#### Proposed Changes
1.  `domain/session.go`, `domain/chat.go`, `repo/session.go`: Update `SessionResponse.UserID` and `SessionDetailResponse.UserID` to `*uuid.UUID` (fixing `toSessionResponse` in `repo/session.go:270` and auditing all callers); add `GroupTurnRequest`, `RecentGroupMessage`, `QuotedMessage` to `domain/chat.go`. In `repo/session.go`, enforce `channel = "web"` across `SearchSessions`, `GetSession`, `UpdateSession`, and `DeleteSession`; add `GetOrCreateOrgGroupSession` and `SoftDeleteOrgGroupSession`; allow `AppendMessages` / `ListMessages` when `session.UserID == nil`.
2.  `service/mcp_bridge.go` & `service/supervisor.go`: Add `LoadMCPToolsForChannel(ctx, session, channel, linkedOrgID)` implementing the strict read-only allowlist for `whatsapp_group`, enforcing `orgId == linkedOrgID` (returning a tool error on mismatch) and redacting `phone`/`email` JSON keys inside `mcpToolAdapter` for `org_list_members` and `org_list_jabatan`. In `supervisor.go:179-199`, skip building/registering any sub-agent with `len(sp.tools) == 0` (cleanly excluding `yosef`).
3.  `service/prompts_builder.go`, `service/chat.go`, `service/group_chat.go`, `agent.go`: Extend `PromptContext` with `Channel`, `OrgName`, `OrgJenis`, `OrgDescription`, `OrgAgentPrompt`, `RecentGroupTranscript`, and `QuotedMessage` (stripping `sender_jid` and escaping `<`/`>` delimiter tags). In `group_chat.go`, implement `ExecuteGroupTurn` reusing `buildSupervisorRunner` without SSE, skipping `ui_tools`, `NewMemoryTools`, personal `AgentMemory` retrieval, and async memory extraction, prefixing user messages with `[Sender Name]: `, and attaching uploaded media. Export `MaxFileBytes`, `ExecuteGroupTurn`, `UploadGroupFile`, and `SoftDeleteOrgGroupSession` on `agent.Feature`.

*   **Checkpoint 4**: `go test -race ./internal/agent/...`

---

### Phase 5: Event & Liturgy Outbound Group Reminder Hooks

#### Target Files
*   `internal/event/service/service.go` (Modify)
*   `internal/event/service/reminder.go` (Modify)
*   `internal/event/event.go` (Modify)
*   `internal/event/event_test.go` (Modify)
*   `internal/liturgi/service/service.go` (Modify)
*   `internal/liturgi/service/notification.go` (Modify)
*   `internal/liturgi/liturgi.go` (Modify)
*   `internal/liturgi/liturgi_test.go` (Modify)

#### Proposed Changes
1.  `internal/event/...`: Extend the org adapter interface with `NotifyWhatsAppGroup` and `CleanupExpiredOrgNotificationLogs` and inject `publicURL`. Restructure `RunReminderTick` so org WhatsApp reminders run independently of `s.notifier == nil` and `len(recipients) == 0`, resolve parish timezone via `s.parokis.GetParoki` (fallback `DefaultParokiTimezone`), evaluate windows via `org.EvalWhatsAppReminderWindows`, pace sends by 1–2s, format with the Event Reminder Template, and run `CleanupExpiredOrgNotificationLogs` once per hour.
2.  `internal/liturgi/...`: Extend the org adapter interface with `NotifyWhatsAppGroup` and inject `publicURL`. Restructure `RunReminderTick` so org WhatsApp reminders run independently of `s.notifier == nil` and `len(recipients) == 0`, group `ListActivePetugasForEvent` rows with `row.OrgID != nil` by `org_id` (deduplicating roles), evaluate windows via `org.EvalWhatsAppReminderWindows`, pace sends by 1–2s, and format with the Liturgy Reminder Template.

*   **Checkpoint 5**: `go test -race ./internal/event/... ./internal/liturgi/...`

---

### Phase 6: Dedicated WhatsApp Coordinator & App Wiring

#### Target Files
*   `internal/whatsapp/coordinator.go` (Create)
*   `internal/whatsapp/coordinator_test.go` (Create)
*   `internal/whatsapp/EGM.md` (Create)
*   `internal/app/config.go` (Modify)
*   `internal/app/config_test.go` (Modify)
*   `internal/app/domus.go` (Modify)

#### Proposed Changes
1.  `internal/whatsapp/coordinator.go`: Implement `Coordinator` wired via narrow interfaces (`GowaClient`, `UserResolver`, `OrgService`, `AgentService`):
    *   **Ingress & Concurrency**: Non-blocking `HandleWebhook(payload)` launches a `WaitGroup`-tracked goroutine on `runCtx`; per-org self-cleaning lock-wait gate (`sem chan(1)`, unlimited waiters, self-deletes at `waiters == 0`, re-checks org binding on acquire) followed by a global 16-slot LLM concurrency semaphore; `Shutdown(ctx)` cancels `runCtx` and drains within 25s.
    *   **Dedup & Rate Limits**: Bounded TTL maps with 5-minute sweeps (`message_id` 10m / 10k cap; unverified-sender 15m / 10k cap; `/link` 15m / 2k cap).
    *   **Routing, Media & Replies**: Lazy bot-JID discovery (`GetDeviceInfo`), `@all`/`from_me` filtering, `/link <code>` redemption, `ResolveByChannel` + `IsMember` check, `principal.Channel = "whatsapp_group"`, `DownloadMedia` (`agent.MaxFileBytes`) + `UploadGroupFile`, 3s `GetChatMessages(15)`, 15s `composing` ticker, 90s `ExecuteGroupTurn` (`ErrSessionBusy` -> busy reply), and 3,800-rune chunked `SendMessageReply`.
2.  `internal/app/config.go` & `internal/app/domus.go`: Add optional `PublicURL string` (`env:"APP_PUBLIC_URL"`, trailing slash trimmed). In `domus.go`, wire `gowaClient` into `org.WithGowaClient`, wire `orgFeature.SetWhatsAppUnlinkHook(agentFeature.SoftDeleteOrgGroupSession)`, pass `publicURL` into `event` and `liturgi`, instantiate `whatsapp.NewCoordinator(...)` when `gowaClient != nil`, register `coordinator.HandleWebhook` via `userFeature.SetWhatsAppWebhookHandler`, and drain `coordinator.Shutdown` inside `Serve(ctx)` (`domus.go:117-165`).

*   **Checkpoint 6**: `go test -race ./internal/whatsapp/... ./internal/app/...`

---

### Phase 7: OpenAPI Regeneration & Frontend UI

#### Target Files
*   `api/swagger.json` (Regenerate via `mise run api`)
*   `ui/app/shared/api/schema.d.ts` (Regenerate via `mise run api`)
*   `ui/app/shared/i18n/locales/id.json` (Modify)
*   `ui/app/shared/i18n/locales/en.json` (Modify)
*   `ui/app/features/org/api/types.ts` (Modify)
*   `ui/app/features/org/api/actions.ts` (Modify)
*   `ui/app/features/org/api/errors.ts` (Modify)
*   `ui/app/features/org/components/OrgWhatsAppSection.tsx` (Create)
*   `ui/app/features/org/pages/OrgDetailPage.tsx` (Modify)

#### Proposed Changes
1.  Run `mise run api` to regenerate `api/swagger.json` and `ui/app/shared/api/schema.d.ts` (never hand-edit).
2.  `ui/app/features/org/api/`: Export generated bind-code DTO type in `types.ts`; add `useGenerateWhatsAppBindCode` and `useUnlinkWhatsAppGroup` in `actions.ts` invalidating `orgKeys.org(orgId)` and `orgKeys.all`; map the 3 WhatsApp error codes in `errors.ts`.
3.  `OrgWhatsAppSection.tsx`, `OrgDetailPage.tsx`, and i18n locales: Add `org.whatsapp.*` keys in `id.json` and `en.json`. Render `OrgWhatsAppSection` inside `OrgDetailPage.tsx`'s `profil` tab below `OrgProfileSection` when `canManageOrg` is true, showing unlinked bind-code flow or linked status + `whatsappAgentPrompt` textarea (`[...value].length` / 2,000 counter saved via `useUpdateOrg`) + unlink confirmation dialog. UI verification relies on Biome, TypeScript typecheck, production build, and staging CUJ 1/5 testing.

*   **Checkpoint 7**: `mise run api && mise run qc:ui`

---

### Final Verification Plan

*   **Backend Quality Control**: `mise run qc:api` (`gofmt`, `go vet`, linter, `govulncheck`, `go test -race ./...`).
*   **Frontend Quality Control**: `mise run qc:ui` (`biome check`, TypeScript typecheck, `bun test`, SPA production build).
*   **Live Dev / Staging Verification (with live GOWA)**:
    *   **Pre-Phase 2 Gate**: Capture one live group `@mention` + `@lid` webhook event in dev to lock `gowa/webhook.go` struct tags.
    *   Execute CUJ 1–6 end-to-end against a test WhatsApp group linked to a staging organization.

--------------------------------------------------------------------------------

*Drafted with EGM*
