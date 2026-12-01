# Organization Page Objects

## Overview

Provides Playwright Page Object Models for the organization directory (`OrgsPage`), organization detail/invites/periods/hierarchy management (`OrgDetailPage`), and invite code redemption/guest OTP join flows (`OrgJoinPage`).

## Interface

- `OrgsPage` (`[orgs.page.ts:OrgsPage]`): Extends `BasePage`; exposes directory operations (`expectLoaded`, `expectCreateButtonVisible`, `createOrg`, `filterByKind`, `search`, `toggleMyOrgs`, `expectOrgCardVisible`, `openOrgDetail`).
- `OrgDetailPage` (`[org-detail.page.ts:OrgDetailPage]`): Extends `BasePage`; exposes profile/roster checks (`expectLoaded`, `expectEditAndDeleteVisibility`, `updateProfile`, `expectDescriptionVisible`, `expectRosterReadOnly`, `expectRosterRestrictedBanner`, `leaveOrganization`, `expectErrorAlert`), invite management (`createInvite`, `expectInviteVisible`, `revokeInvite`, `expectInvitesSectionVisible`), stewardship periods (`openNewPeriodeForm`, `fillAndSubmitPeriodeForm`, `expectPeriodeVisible`, `expectPeriodeNotVisible`, `makePeriodeCurrent`, `togglePeriodeStatus`, `deletePeriode`), and position hierarchy (`createJabatan`, `expectJabatanVisible`, `expectJabatanNotVisible`, `deleteJabatan`).
- `OrgJoinPage` (`[org-join.page.ts:OrgJoinPage]`): Extends `BasePage`; exposes invite code entry and redemption (`submitCodeEntry`, `expectPreviewLoaded`, `expectInvalidOrRevoked`, `requestGuestOtp`, `verifyGuestOtp`, `redeemAsAuthenticatedUser`).

## Invariants

- `OrgsPage.createOrg` waits for a `POST` response whose URL includes `/api/orgs` before verifying directory reload (`[orgs.page.ts:createOrg]`).
- `OrgsPage.expectOrgCardVisible` asserts the `"Masuk sebagai Admin"` button is never rendered on organization cards (`[orgs.page.ts:expectOrgCardVisible]`).
- `OrgDetailPage.expectRosterReadOnly` asserts none of `"Tambah Anggota"`, `"Ubah Jabatan"`, `"Jadikan Admin"`, or `"Jadikan Anggota"` buttons exist on `/org/:orgId` (`[org-detail.page.ts:expectRosterReadOnly]`).
- `OrgJoinPage.expectInvalidOrRevoked` asserts no `/^Gabung ke /` join button is rendered (`[org-join.page.ts:expectInvalidOrRevoked]`).

## Side Effects

- Creates, updates, and deletes organizations, invite codes, stewardship periods, and positions, and triggers guest OTP requests via browser interactions (`[orgs.page.ts:OrgsPage]`, `[org-detail.page.ts:OrgDetailPage]`, `[org-join.page.ts:OrgJoinPage]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
