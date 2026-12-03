# whatsapp

## Overview
Implements the stateful inbound WhatsApp group coordinator (`Coordinator`) for GOWA webhook events, handling asynchronous webhook dispatch, deduplication, rate limiting, `/link <code>` group binding, verified member mention routing, media attachment forwarding, per-org serialization, and graceful shutdown draining.

## Interface
- `[coordinator.go:MaxMediaBytes]` - Maximum media attachment size (`20 MiB`).
- `[coordinator.go:GowaClient]`, `[coordinator.go:UserResolver]`, `[coordinator.go:OrgService]`, `[coordinator.go:AgentService]` - Narrow consumer interfaces decoupling `whatsapp` from feature subpackages.
- `[coordinator.go:OrgInfo]`, `[coordinator.go:GroupTurnRequest]`, `[coordinator.go:RecentGroupMessage]`, `[coordinator.go:QuotedMessage]`, `[coordinator.go:AttachmentInput]`, `[coordinator.go:UploadedFile]` - Narrow transport-free DTOs for org metadata and group agent turns.
- `[coordinator.go:Coordinator]`, `[coordinator.go:NewCoordinator]` - Constructs the coordinator on `runCtx` and starts the 5-minute TTL cleanup loop.
- `[coordinator.go:Coordinator.HandleWebhook]` - Non-blocking webhook entrypoint spawning a `WaitGroup`-tracked goroutine on `runCtx`.
- `[coordinator.go:Coordinator.Shutdown]` - Cancels `runCtx` and drains all active worker goroutines within the caller's deadline.

## Invariants
- `[coordinator.go:Coordinator.HandleWebhook]` - Never blocks the HTTP request goroutine; ignores payloads once `Shutdown` has started.
- `[coordinator.go:Coordinator.processWebhook]` - Ignores `from_me`, non-`@g.us` chats, and `@all`/`@everyone` broadcasts unless the bot JID is explicitly mentioned; deduplicates `message_id` (10m TTL, max 10,000 entries).
- `[coordinator.go:Coordinator.acquireOrgGate]` - Serializes concurrent mentions per organization via `sem` (cap 1) with unlimited waiters, re-checks org binding after acquisition, acquires the 16-slot global LLM semaphore after `gate.sem`, and deletes the map entry when `waiters == 0`.
- `[coordinator.go:Coordinator.processTriggerMedia]` - Inspects only the triggering message's media; rejects audio/video/sticker with an unsupported-media notice and rejects oversized/invalid/failed image or PDF downloads without calling the LLM.
- `[coordinator.go:chunkReply]` - Splits replies exceeding 3,800 runes on paragraph/line/space boundaries and quotes `reply_message_id` only on the first chunk.

## Side Effects
- `[coordinator.go:Coordinator.getBotJID]` - Lazily queries `GowaClient.GetDeviceInfo` inside async workers and caches the bot JID (retrying on error).
- `[coordinator.go:Coordinator.startComposingPresence]` - Sends periodic `"composing"` chat presence every 15s during `ExecuteGroupTurn`.
- `[coordinator.go:Coordinator.handleLinkCommand]`, `[coordinator.go:Coordinator.handleGroupMention]` - Executes `/link` binding or `AgentService.ExecuteGroupTurn` (`principal.Channel = "whatsapp_group"`) and sends Indonesian replies via `GowaClient.SendMessageReply`.

## Verification
- Run: `go test -race ./internal/whatsapp/...`
