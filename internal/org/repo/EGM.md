# Org Repository

## Overview
Provides Ent-backed persistence and transaction helpers for `Organization`, `OrgMember`, `OrgInvite`, `OrgPeriode`, `OrgJabatan`, and cross-entity usage checks against events and liturgical records.

## Interface
- `[repo.go:Repository]`, `[repo.go:New]`, `[repo.go:WithTx]`, `[repo.go:FindUserByID]`, `[repo.go:FindUserByEmail]` — Repository constructor, transaction wrapper, and active user lookups.
- `[org.go:OrgInput]`, `[org.go:SearchOrgs]`, `[org.go:FindOrgInParoki]`, `[org.go:FindOrgByCodeIncludeDeleted]`, `[org.go:CreateOrg]`, `[org.go:ReactivateOrg]`, `[org.go:UpdateOrg]`, `[org.go:SoftDeleteOrg]`, `[org.go:HasChildOrgs]`, `[org.go:HasOrgEvents]`, `[org.go:HasOrgPeriode]`, `[org.go:ListUserOrgsInParoki]` — Organization CRUD, soft-delete reactivation, referential-usage checks, and user membership queries.
- `[member.go:OrgMemberInput]`, `[member.go:SearchOrgMembers]`, `[member.go:FindOrgMember]`, `[member.go:FindActiveOrgMember]`, `[member.go:ListActiveOrgRolesForUser]`, `[member.go:CreateOrgMember]`, `[member.go:UpdateOrgMember]`, `[member.go:DeleteOrgMember]`, `[member.go:CountActiveOrgAdmins]` — Membership CRUD, paginated search with user hydration, and active-admin counting.
- `[invite.go:OrgInviteInput]`, `[invite.go:CreateOrgInvite]`, `[invite.go:SearchOrgInvites]`, `[invite.go:FindOrgInviteInOrg]`, `[invite.go:RevokeOrgInvite]`, `[invite.go:FindOrgInviteByCode]`, `[invite.go:HasActiveOrgInviteByCode]`, `[invite.go:FindActiveOrgAndParoki]`, `[invite.go:IncrementOrgInviteUsedCount]` — Invite link persistence, status filtering, and atomic usage increment.
- `[periode.go:OrgPeriodeInput]`, `[periode.go:SearchOrgPeriode]`, `[periode.go:FindOrgPeriodeInOrg]`, `[periode.go:FindOrgPeriodeByKodeIncludeDeleted]`, `[periode.go:HasOverlappingOrgPeriode]`, `[periode.go:ClearCurrentOrgPeriode]`, `[periode.go:CreateOrgPeriode]`, `[periode.go:ReactivateOrgPeriode]`, `[periode.go:UpdateOrgPeriode]`, `[periode.go:SoftDeleteOrgPeriode]` — Period CRUD, overlap detection, and `is_current` rotation queries.
- `[jabatan.go:OrgJabatanInput]`, `[jabatan.go:SearchOrgJabatan]`, `[jabatan.go:FindOrgJabatanInOrg]`, `[jabatan.go:FindCurrentOrgPeriode]`, `[jabatan.go:HasOrgJabatanChildren]`, `[jabatan.go:HasOrgJabatanByPeriode]`, `[jabatan.go:CreateOrgJabatan]`, `[jabatan.go:UpdateOrgJabatan]`, `[jabatan.go:SoftDeleteOrgJabatan]` — Position node CRUD and hierarchy queries.

## Invariants
- `[invite.go:IncrementOrgInviteUsedCount]` atomically enforces `revoked_at IS NULL` and `used_count < max_uses` in the SQL `WHERE` clause, returning `domain.ErrInviteMaxUsesReached` if 0 rows are affected.
- `[org.go:HasOrgEvents]` checks non-deleted `Event`, `LiturgiBidang`, and `LiturgiPetugas` rows attached to non-deleted `Event`s before allowing organization deletion.
- `[periode.go:SearchOrgPeriode]` orders results by `tanggal_mulai DESC, id DESC`; `[jabatan.go:SearchOrgJabatan]` orders results by `urutan ASC, created_at ASC, id ASC`.

## Side Effects
- `[repo.go:WithTx]` — Opens, commits, or rolls back SQL database transactions via `ent.Client.Tx`.
- `[org.go:CreateOrg]`, `[org.go:ReactivateOrg]`, `[org.go:UpdateOrg]`, `[org.go:SoftDeleteOrg]`, `[member.go:CreateOrgMember]`, `[member.go:UpdateOrgMember]`, `[member.go:DeleteOrgMember]`, `[invite.go:CreateOrgInvite]`, `[invite.go:RevokeOrgInvite]`, `[invite.go:IncrementOrgInviteUsedCount]`, `[periode.go:ClearCurrentOrgPeriode]`, `[periode.go:CreateOrgPeriode]`, `[periode.go:ReactivateOrgPeriode]`, `[periode.go:UpdateOrgPeriode]`, `[periode.go:SoftDeleteOrgPeriode]`, `[jabatan.go:CreateOrgJabatan]`, `[jabatan.go:UpdateOrgJabatan]`, `[jabatan.go:SoftDeleteOrgJabatan]` — Mutate `organization`, `org_member`, `org_invite`, `org_periode`, and `org_jabatan` tables.

## Verification
- Run: `go test ./internal/org/repo/...`
