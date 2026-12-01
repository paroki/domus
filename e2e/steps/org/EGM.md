# Organization Step Definitions

## Overview

Registers Cucumber BDD step definitions for organization admin workflows (`org-admin.feature`) and parish-admin organization directory & membership administration (`paroki-admin.feature`), including invites, stewardship periods, position hierarchy (`jabatan`), and launcher visibility.

## Interface

- Org admin steps (`[org-admin.steps.ts:Given]`, `[org-admin.steps.ts:When]`, `[org-admin.steps.ts:Then]`): Seeds org members (`POST /orgs/:id/members`) and parishioners (`POST /umat`), verifies launcher tiles/empty settings, and drives org detail profile edits, invite creation/revocation, period CRUD/activation, and root/child `jabatan` CRUD via `this.pages.org.detail`, `this.pages.org.orgs`, `this.pages.user.users`, `this.pages.shell.home`, and `this.pages.ref.settings`.
- Parish admin org steps (`[paroki-admin.steps.ts:Given]`, `[paroki-admin.steps.ts:When]`, `[paroki-admin.steps.ts:Then]`): Seeds parish members (`ensureParokiTenantMember`) and wilayah (`POST /tenant/wilayah`), manages parish/org membership roles via `this.pages.user.users`, and drives org directory creation/filtering/search via `this.pages.org.orgs`.

## Invariants

- Org member, parish member, and wilayah seeding steps require `this.activeOrgId` or `this.activeParokiId` and assert HTTP `201` or `409` (`[org-admin.steps.ts:Given]`, `[paroki-admin.steps.ts:Given]`).
- `Given("a parishioner named {string} exists in the active parish")` ensures `umatadmin.e2e@domus.test` has `umatAdmin: true`, logs in as that user, and asserts HTTP `201` on `POST /umat` (`[org-admin.steps.ts:Given]`).
- `Then("I see org invite with code {string} status {string} usage {string}")` asserts exact equality between the rendered invite code and `expectedCode` (`[org-admin.steps.ts:Then]`).

## Side Effects

- Seeds org members, parish members, parishioners, and wilayah via `TestClient` and mutates organizations, invites, periods, positions, and memberships via Playwright interactions (`[org-admin.steps.ts:Given]`, `[org-admin.steps.ts:When]`, `[paroki-admin.steps.ts:Given]`, `[paroki-admin.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
