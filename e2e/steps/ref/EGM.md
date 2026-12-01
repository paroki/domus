# Reference & Parish Admin Step Definitions

## Overview

Registers Cucumber BDD step definitions for ecclesiastical/civil reference administration (`paroki.feature`) and parish-admin operational profile, wilayah/lingkungan, and lookup dictionary workflows (`paroki-admin.feature`).

## Interface

- Parish admin ref steps (`[paroki-admin.steps.ts:Given]`, `[paroki-admin.steps.ts:When]`, `[paroki-admin.steps.ts:Then]`): Drives tenant operational profile updates (`this.pages.ref.profile`), wilayah/lingkungan CRUD and auto-code verification (`this.pages.ref.wilayah`), global lookup seeding (`POST /ref/lookups`), and parish lookup creation/read-only checks (`this.pages.ref.lookups`).
- Global ref steps (`[paroki.steps.ts:When]`, `[paroki.steps.ts:Then]`): Drives settings hub visibility (`this.pages.ref.settings`), Keuskupan and Paroki CRUD (`this.pages.ref.paroki`), global lookup CRUD (`this.pages.ref.lookups`), and Kevikepan/Kota/Kecamatan/Kelurahan CRUD (`this.pages.ref.kevikepanSipil`).

## Invariants

- `Given("a global lookup exists in category ...")` appends a base-36 timestamp suffix to `code` and asserts HTTP `201` or `409` on `POST /ref/lookups` via Super Admin `TestClient` (`[paroki-admin.steps.ts:Given]`).

## Side Effects

- Seeds global lookups via `TestClient` (`POST /ref/lookups`) and mutates Keuskupan, Kevikepan, Paroki, Kota, Kecamatan, Kelurahan, Wilayah, Lingkungan, tenant profile, and lookup records via browser interactions (`[paroki-admin.steps.ts:Given]`, `[paroki-admin.steps.ts:When]`, `[paroki.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
