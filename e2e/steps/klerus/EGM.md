# Klerus Step Definitions

## Overview

Registers Cucumber BDD step definitions for clergy directory and parish assignment scenarios (`klerus.feature`), tracking created clergy IDs per scenario in a `WeakMap<DomusWorld, Map<string, string>>`.

## Interface

- Cucumber step definitions (`[klerus.steps.ts:When]`, `[klerus.steps.ts:Then]`): Registers parish-scoped super admin sign-in, clergy registration, detail navigation, assignment creation, pastor display-name API verification, and directory assertions via `this.pages.klerus`.

## Invariants

- `klerusIds` (`WeakMap`) isolates recorded clergy name-to-ID mappings per `DomusWorld` scenario instance (`[klerus.steps.ts:klerusIds]`, `[klerus.steps.ts:getKlerusMap]`).
- Parish-scoped steps require `this.activeParokiId` to be set before execution (`[klerus.steps.ts:When]`, `[klerus.steps.ts:Then]`).
- `When("I sign in as super admin on the active paroki")` asserts HTTP `204` on `PATCH /me/session` (`[klerus.steps.ts:When]`).
- `Then("the active paroki pastor display name is {string}")` asserts HTTP `200` on `GET /ref/paroki/:id` and exact equality on `data.pastor` (`[klerus.steps.ts:Then]`).

## Side Effects

- Patches active parish session (`PATCH /me/session`), replaces Playwright browser cookies, queries `/ref/paroki/:id`, and mutates clergy/assignment records via `KlerusPage` (`[klerus.steps.ts:When]`, `[klerus.steps.ts:Then]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
