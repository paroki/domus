# Liturgi Repository

## Overview
Encapsulates Ent ORM persistence queries and mutations for liturgical bidang mappings (`LiturgiBidang`), officer assignments (`LiturgiPetugas`), song entries (`LiturgiLagu`), and cross-entity lookups against users, organizations, parish tenant memberships, and scheduled Mass events.

## Interface
- `[repo.go:Repository]`, `[repo.go:New]` — Ent-backed repository struct and constructor.
- `[repo.go:ListBidang]`, `[repo.go:FindBidang]`, `[repo.go:UpsertBidang]` — Read and upsert parish `LiturgiBidang` rows keyed by `(parokiID, roleSlug)`.
- `[repo.go:LoadUsers]`, `[repo.go:LoadOrgs]`, `[repo.go:IsActiveUserInParoki]` — Batch hydration helpers and active parish user membership check.
- `[repo.go:PetugasEventFilter]`, `[repo.go:ListMatchingEventIDsForPetugas]`, `[repo.go:ListPetugasForEvents]`, `[repo.go:ListLaguForEvents]` — Event-ID filtering via officer rows and ordered batch loaders for schedule enrichment.
- `[petugas.go:CreatePetugasInput]`, `[petugas.go:UpdatePetugasInput]`, `[petugas.go:FindPetugasByID]`, `[petugas.go:CreatePetugas]`, `[petugas.go:UpdatePetugas]`, `[petugas.go:DeletePetugas]` — CRUD operations on `LiturgiPetugas`.
- `[petugas.go:GetActiveUserNameInParoki]`, `[petugas.go:ListActiveOrgMemberUserIDs]`, `[petugas.go:ListActivePetugasForEvent]`, `[petugas.go:ListScheduledMassEventsBetween]` — Assignee resolution and reminder-window queries.
- `[lagu.go:CreateLaguInput]`, `[lagu.go:UpdateLaguInput]`, `[lagu.go:FindLaguByID]`, `[lagu.go:CreateLagu]`, `[lagu.go:UpdateLagu]`, `[lagu.go:DeleteLagu]`, `[lagu.go:IsCantusInUse]` — CRUD operations on `LiturgiLagu` and active-event cantus reference check.

## Invariants
- `[repo.go:ListPetugasForEvents]` returns rows ordered by `role ASC, created_at ASC`; `[repo.go:ListLaguForEvents]` returns rows ordered by `urutan ASC, created_at ASC`.
- `[petugas.go:FindPetugasByID]` and `[lagu.go:FindLaguByID]` scope lookups to the triple `(parokiID, eventID, id)` for tenant and schedule isolation.
- `[petugas.go:ListScheduledMassEventsBetween]` only matches non-deleted, `scheduled` parish-level (`org_id IS NULL`) events with `jenis = "misa"`.
- `[lagu.go:IsCantusInUse]` only reports `true` when a referencing `LiturgiLagu` row belongs to a non-deleted `Event`.

## Side Effects
- `[repo.go:UpsertBidang]`, `[petugas.go:CreatePetugas]`, `[petugas.go:UpdatePetugas]`, `[petugas.go:DeletePetugas]`, `[lagu.go:CreateLagu]`, `[lagu.go:UpdateLagu]`, `[lagu.go:DeleteLagu]` — Execute Ent database inserts, updates, and hard deletes on `liturgi_bidang`, `liturgi_petugas`, and `liturgi_lagu`.

## Verification
- Run: `go test ./internal/liturgi/repo/...`
