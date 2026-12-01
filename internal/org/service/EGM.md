# Org Service

## Overview
Implements business logic, Casbin role synchronization, hierarchy cycle detection, invite redemption, leadership period overlap/current rotation, and position-person (`userId` / `umatId` / `nama`) resolution for parish organizations.

## Interface
- `[service.go:Service]`, `[service.go:New]`, `[service.go:SetUmatReader]`, `[service.go:SetRefValidator]`, `[service.go:InviteConfig]` — Service struct, constructor (default TTL `24h`, max TTL `168h`), and optional dependency setters.
- `[service.go:UserEnsurer]`, `[service.go:UmatReader]`, `[service.go:RefValidator]`, `[service.go:SessionSwitcher]` — Cross-feature dependency port interfaces.
- `[service.go:GetOrganization]`, `[service.go:IsMember]`, `[service.go:IsAdmin]`, `[service.go:ListUserOrgs]` — Cross-feature read helpers.
- `[org.go:SearchOrganizations]`, `[org.go:GetOrganizationForCaller]`, `[org.go:CreateOrganization]`, `[org.go:UpdateOrganization]`, `[org.go:DeleteOrganization]` — Organization lifecycle management with soft-delete code reactivation and parent-cycle prevention.
- `[member.go:SearchOrgMembers]`, `[member.go:AddOrgMember]`, `[member.go:UpdateOrgMember]`, `[member.go:RemoveOrgMember]` — Membership management with user onboarding, last-admin guard, and Casbin role sync.
- `[invite.go:CreateOrgInvite]`, `[invite.go:SearchOrgInvites]`, `[invite.go:RevokeOrgInvite]`, `[invite.go:PreviewOrgInvite]`, `[invite.go:ValidateInviteCode]`, `[invite.go:RedeemInvite]`, `[invite.go:RedeemInviteForUser]` — Time-limited multi-use invite lifecycle and idempotent redemption.
- `[periode.go:SearchOrgPeriode]`, `[periode.go:GetOrgPeriode]`, `[periode.go:CreateOrgPeriode]`, `[periode.go:UpdateOrgPeriode]`, `[periode.go:DeleteOrgPeriode]` — Leadership period CRUD with date-range overlap checks and atomic `isCurrent` rotation.
- `[jabatan.go:SearchOrgJabatan]`, `[jabatan.go:GetOrgJabatan]`, `[jabatan.go:CurrentOrgPeriodeID]`, `[jabatan.go:CreateOrgJabatan]`, `[jabatan.go:UpdateOrgJabatan]`, `[jabatan.go:DeleteOrgJabatan]` — Position tree CRUD with same-period parent cycle checks and `userId`/`umatId`/`nama` synchronization.

## Invariants
- `[org.go:CreateOrganization]` and `[org.go:DeleteOrganization]` require `tenant:paroki-admin`; `[org.go:UpdateOrganization]` allows `org:admin` or `tenant:paroki-admin`.
- `[org.go:validateOrgRefs]` forbids self-parenting and cycles in the organization parent chain; `[org.go:DeleteOrganization]` rejects deletion when child orgs, events/liturgy references, or active periods exist (`ErrInUse`).
- `[member.go:AddOrgMember]` restricts non-`org:admin` paroki admins to appointing `org:admin` only; `[member.go:UpdateOrgMember]` and `[member.go:RemoveOrgMember]` prevent demoting, deactivating, or removing the last active admin (`guardNotLastOrgAdmin` -> `ErrLastAdminRequired`).
- `[invite.go:CreateOrgInvite]` enforces `TTLSeconds <= MaxTTL`, normalizes custom codes against `^[a-z0-9][a-z0-9_-]{2,31}$`, and rejects active code collisions (`ErrInviteCodeConflict`).
- `[invite.go:redeemInviteInternal]` re-validates invite usability inside a DB transaction, upgrades existing active members to `admin` without consuming an extra use, and increments `used_count` atomically for new or reactivated members.
- `[periode.go:CreateOrgPeriode]` and `[periode.go:UpdateOrgPeriode]` require `YYYY-MM-DD` dates with `tanggalMulai <= tanggalSelesai`, reject overlapping date ranges (`ErrPeriodeOverlap`), and clear sibling `isCurrent` flags atomically inside a transaction.
- `[jabatan.go:validateJabatanParent]` requires parent positions to exist in the same `(orgID, periodeID)` with no cycles; `[jabatan.go:resolveJabatanPerson]` rejects mismatched `userId` and `umatId` (`PERSON_MISMATCH`) and auto-links/backfills `nama`.

## Side Effects
- `[org.go:CreateOrganization]`, `[member.go:AddOrgMember]`, `[member.go:UpdateOrgMember]`, `[member.go:RemoveOrgMember]`, `[invite.go:redeemInviteInternal]` — Mutate Casbin role assignments (`org:admin` / `org:member` in `org:<id>` domain) via `authz.Enforcer`.
- `[org.go:CreateOrganization]`, `[member.go:AddOrgMember]` — May create user accounts via `UserEnsurer.EnsureUser` and parish tenant memberships via `RefValidator.EnsureParokiTenantMember`.
- `[invite.go:redeemInviteInternal]` — Ensures parish tenant membership and switches the caller's active session paroki via `SessionSwitcher.SwitchSessionParoki`.

## Verification
- Run: `go test ./internal/org/service/...`
