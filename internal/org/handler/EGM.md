# Org Handler

## Overview
Exposes Fiber v3 HTTP endpoints under `/orgs` for organization CRUD/search, membership management, public/authenticated invite workflows, leadership periods (`periode`), and position trees (`jabatan`).

## Interface
- `[handler.go:Handler]`, `[handler.go:New]`, `[handler.go:Register]` — Handler struct, constructor, and route registration under `/orgs`.
- `[org.go:SearchOrganizations]`, `[org.go:GetOrganization]`, `[org.go:CreateOrganization]`, `[org.go:UpdateOrganization]`, `[org.go:DeleteOrganization]` — Organization search (`POST /orgs/search`) and CRUD endpoints.
- `[member.go:SearchOrgMembers]`, `[member.go:AddOrgMember]`, `[member.go:UpdateOrgMember]`, `[member.go:RemoveOrgMember]` — Organization member search and CRUD endpoints under `/orgs/:id/members`.
- `[invite.go:SearchOrgInvites]`, `[invite.go:CreateOrgInvite]`, `[invite.go:RevokeOrgInvite]`, `[invite.go:PreviewOrgInvite]`, `[invite.go:RedeemOrgInvite]` — Invite management under `/orgs/:id/invites`, public preview `GET /orgs/invites/:code`, and authenticated redemption `POST /orgs/invites/:code/redeem`.
- `[periode.go:SearchOrgPeriode]`, `[periode.go:GetOrgPeriode]`, `[periode.go:CreateOrgPeriode]`, `[periode.go:UpdateOrgPeriode]`, `[periode.go:DeleteOrgPeriode]` — Organization period endpoints under `/orgs/:id/periode`.
- `[jabatan.go:SearchOrgJabatan]`, `[jabatan.go:GetOrgJabatan]`, `[jabatan.go:CreateOrgJabatan]`, `[jabatan.go:UpdateOrgJabatan]`, `[jabatan.go:DeleteOrgJabatan]` — Organization position endpoints under `/orgs/:id/jabatan`.

## Invariants
- `[handler.go:Register]` registers static `/orgs/invites/:code` and `/orgs/invites/:code/redeem` routes before parameterized `/orgs/:id` routes to avoid path conflicts, and requires tenant context on all non-invite-redemption routes.
- `[handler.go:decodeStrictJSON]` rejects unknown JSON fields and trailing tokens (`DisallowUnknownFields`) and runs Fiber's `StructValidator`.
- `[periode.go:SearchOrgPeriode]` encodes cursors using `(TanggalMulai, ID)`; `[jabatan.go:SearchOrgJabatan]` encodes compound cursors as `(CreatedAt, "<urutan>:<id>")` parsed by `[jabatan.go:parseJabatanCursorAndLimit]`.

## Side Effects
- None (delegates persistence, Casbin updates, and session switching to `internal/org/service`).

## Verification
- Run: `go test ./internal/org/handler/...`
