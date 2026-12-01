# Umat Step Definitions

## Overview

Registers Cucumber BDD step definitions for parishioner (`umat`), Kartu Keluarga, sacrament history, and Kamus Referensi Umat scenarios (`umat.feature`).

## Interface

- Cucumber step definitions (`[umat.steps.ts:Given]`, `[umat.steps.ts:When]`, `[umat.steps.ts:Then]`): Provisions parish members and umat admins via `ensureMemberAndUmatAdmin`, handles umat-admin/member sign-in, and delegates Kartu Keluarga, Umat wizard/masking, Sakramen, and Referensi Umat steps to `this.pages.umat`, `this.pages.user.users`, and `this.pages.ref.lookups`.

## Invariants

- `ensureMemberAndUmatAdmin` requires `world.activeParokiId` and asserts HTTP `201` or `409` from `ensureParokiTenantMember` (`[umat.steps.ts:ensureMemberAndUmatAdmin]`).

## Side Effects

- Provisions parish tenant members and umat-admin flags via Super Admin `TestClient`, adds Playwright auth cookies, updates `this.client` token/parokiId, and mutates family, parishioner, sacrament, and reference dictionary records via `UmatPage` (`[umat.steps.ts:ensureMemberAndUmatAdmin]`, `[umat.steps.ts:Given]`, `[umat.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
