# Liturgi Step Definitions

## Overview

Registers Cucumber BDD step definitions for liturgical schedules, ministry-to-organization/leader mappings, officer (`petugas`) assignments and substitute approvals, Cantus-linked and manual liturgy songs, and `CANTUS_IN_USE` deletion protection (`liturgi.feature`).

## Interface

- Cucumber step definitions (`[liturgi.steps.ts:Given]`, `[liturgi.steps.ts:When]`, `[liturgi.steps.ts:Then]`): Seeds choir organizations, liturgical ministries, Mass schedules, and Cantus songs via `TestClient`, manages user sign-in on the active parish, delegates UI flows to `this.pages.liturgi` and `this.pages.user.users`, and asserts `409 CANTUS_IN_USE` via API.

## Invariants

- Seeding helpers assert exact API status codes: `201`/`409` for parish/org membership, `201` for `POST /orgs`, `POST /liturgi/jadwal`, and `POST /cantus`, and `200` for `PATCH /liturgi/bidang/*` (`[liturgi.steps.ts:ensureParokiMember]`, `[liturgi.steps.ts:ensureParokiOrg]`, `[liturgi.steps.ts:Given]`).
- `Then("deleting the referenced cantus song is rejected with 409 CANTUS_IN_USE")` requires `this.activeCantusId` and asserts `DELETE /cantus/:id` returns HTTP `409` with `error.code === "CANTUS_IN_USE"` (`[liturgi.steps.ts:Then]`).
- `signInOnActiveParoki` requires `world.activeParokiId`, replaces Playwright browser cookies, and sets both token and `parokiId` on `world.client` (`[liturgi.steps.ts:signInOnActiveParoki]`).

## Side Effects

- Seeds users, organizations, ministry mappings, Mass schedules, and Cantus entries via `TestClient`, mutates `world.activeOrgId`, `world.activeLiturgiEventId`, and `world.activeCantusId`, and drives browser mutations through `LiturgiPage` (`[liturgi.steps.ts:Given]`, `[liturgi.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
