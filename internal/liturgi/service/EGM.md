# Liturgi Service

## Overview
Implements business logic, authorization checks, cross-feature coordination, and reminder scheduling for liturgical bidang configuration, parish Mass schedules (`events` with `org_id = NULL` and `jenis = "misa"`), officer assignments with substitute approval, and Mass song lists.

## Interface
- `[service.go:Service]`, `[service.go:New]`, `[service.go:SetCantus]`, `[service.go:SetRef]`, `[service.go:SetNotifier]` — Service struct, constructor, and optional cross-feature dependency setters.
- `[service.go:OrgInfo]`, `[service.go:OrgReader]`, `[service.go:CantusInfo]`, `[service.go:CantusReader]`, `[service.go:RefReader]`, `[service.go:NotificationPayload]`, `[service.go:UserNotifier]` — Dependency port interfaces for `org`, `cantus`, `ref`, and `user` notifications.
- `[service.go:ListBidang]`, `[service.go:UpdateBidang]` — List all 6 canonical bidang with `CanManage` flags and configure org/leader assignments.
- `[service.go:SearchJadwal]`, `[service.go:ListMyTugas]`, `[service.go:GetJadwal]`, `[service.go:CreateJadwal]`, `[service.go:UpdateJadwal]`, `[service.go:DeleteJadwal]` — Parish Mass schedule CRUD, caller-scoped personal duty listing, and filtered search enriched with petugas, lagu, and permissions.
- `[petugas.go:CreatePetugas]`, `[petugas.go:UpdatePetugas]`, `[petugas.go:RespondPetugas]`, `[petugas.go:ApprovePengganti]`, `[petugas.go:DeletePetugas]` — Officer assignment lifecycle, confirm/decline with substitute proposal, proposed-substitute confirm/decline parity, and atomic substitute promotion.
- `[lagu.go:CreateLagu]`, `[lagu.go:UpdateLagu]`, `[lagu.go:DeleteLagu]`, `[lagu.go:IsCantusInUse]` — Song entry CRUD with `cantusId` auto-fill and song-part lookup validation.
- `[notification.go:DefaultParokiTimezone]`, `[notification.go:ResolveParokiLocation]`, `[notification.go:RunReminderTick]`, `[notification.go:StartReminderScheduler]` — Parish timezone resolution and background `h-24h` / `h-1h` reminder dispatcher.

## Invariants
- `[service.go:CreateJadwal]`, `[service.go:UpdateJadwal]`, `[service.go:DeleteJadwal]`, and `[service.go:UpdateBidang]` require `liturgi:admin` or `tenant:paroki-admin` in the active paroki domain.
- `[service.go:GetJadwal]`, `[service.go:UpdateJadwal]`, `[service.go:DeleteJadwal]`, and `[petugas.go:ensureMassScheduleExists]` reject events that are not parish-wide Mass schedules (`org_id == nil && jenis == "misa"`).
- `[petugas.go:CreatePetugas]`, `[petugas.go:UpdatePetugas]`, and `[petugas.go:RespondPetugas]` enforce mutual exclusivity between `userId` and `orgId` (and between `substituteUserId` and `substituteOrgId`) and require a non-empty name when neither is provided.
- `[petugas.go:UpdatePetugas]` resets status to `assigned` and clears response and substitute fields whenever the target assignee changes.
- `[petugas.go:RespondPetugas]` runs inside a database transaction (`repo.WithTx`) and authorizes both primary assignees/managers and proposed substitutes (`substitute_user_id` or `org:admin` of `substitute_org_id`), promoting substitutes on `confirmed` and clearing substitute fields on `declined`.
- `[petugas.go:ApprovePengganti]` requires an existing proposed substitute (`hasProposedSubstitute`) and clears substitute fields upon promotion.
- `[lagu.go:CreateLagu]` and `[lagu.go:UpdateLagu]` restrict mutations to admins, `kor`/`organis` bidang managers, or active `kor`/`organis` assignees on the target event, and require `bagian` to be in `DefaultSongParts` or an active `liturgi_song_part` ref lookup.
- `[notification.go:RunReminderTick]` suppresses notifications during each user's local quiet hours (`22:00`–`06:00`), shifting `h-24h` reminders earlier to `20:00` local time.

## Side Effects
- `[service.go:CreateJadwal]`, `[service.go:UpdateJadwal]`, `[service.go:DeleteJadwal]` — Mutate parish Mass `Event` records via `event.Feature`.
- `[petugas.go:CreatePetugas]`, `[petugas.go:UpdatePetugas]`, `[petugas.go:RespondPetugas]`, `[petugas.go:ApprovePengganti]` — Persist `LiturgiPetugas` changes and dispatch instant user notifications via `UserNotifier.NotifyUsers`.
- `[notification.go:RunReminderTick]` — Cleans up notification logs older than 7 days and dispatches `liturgi_reminder` notifications via `UserNotifier.NotifyUser`.
- `[notification.go:StartReminderScheduler]` — Spawns a background goroutine with a `time.Ticker` (default `1m`) running until `ctx` cancellation.

## Verification
- Run: `go test ./internal/liturgi/service/...`
