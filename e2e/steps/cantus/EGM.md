# Cantus Step Definitions

## Overview

Registers Cucumber BDD step definitions for the Cantus liturgical song and mazmur catalog (`cantus.feature`), covering cantus admin role provisioning/sign-in, song and mazmur wizard creation, directory filtering, inline edits, read-only member checks, and deactivation/soft-deletion.

## Interface

- Cucumber step definitions (`[cantus.steps.ts:Given]`, `[cantus.steps.ts:When]`, `[cantus.steps.ts:Then]`): Registers user/admin auth steps (`a global user ... exists`, `I am signed in as cantus admin ...`, `I sign in as regular global user ...`, `I sign in as super admin`) and delegates UI steps to `this.pages.cantus` and `this.pages.user.users`.

## Invariants

- `ensureUserExists` accepts HTTP `201` or `409` on `POST /users` and verifies user existence via `POST /users/search` (`[cantus.steps.ts:ensureUserExists]`).
- `signInAsCantusAdmin` ensures the user exists, patches `{ isCantusAdmin: true }` via Super Admin API, and replaces browser cookies and `world.client` token (`[cantus.steps.ts:signInAsCantusAdmin]`).

## Side Effects

- Creates users, updates `isCantusAdmin` flags via `TestClient`, clears/replaces Playwright browser cookies, and mutates cantus catalog entries through `CantusPage` (`[cantus.steps.ts:ensureUserExists]`, `[cantus.steps.ts:signInAsCantusAdmin]`, `[cantus.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
