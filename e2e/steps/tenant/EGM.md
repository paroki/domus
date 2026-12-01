# Tenant Step Definitions

## Overview

Registers Cucumber BDD step definitions for multi-tenant onboarding (`tenant.feature`), keuskupan membership administration, and keuskupan-scoped admin sign-in.

## Interface

- Cucumber step definitions (`[tenant.steps.ts:When]`, `[tenant.steps.ts:Then]`): Registers tenant onboarding (`I onboard a {string} tenant for {string} with timezone {string}`), tenant detail verification, keuskupan membership management via `this.pages.user.users`, keuskupan admin sign-in, and users filter button clicks.

## Invariants

- `When("I onboard a {string} tenant for {string} with timezone {string}")` waits for redirect to `/^\/tenant\/[^/]+$/` excluding `/tenant/new` (`[tenant.steps.ts:When]`).
- `When("I sign in as keuskupan admin ...")` looks up the keuskupan ID via `POST /ref/keuskupan/search`, asserts it exists, stores `this.activeKeuskupanId`, and replaces browser cookies and `this.client` token (`[tenant.steps.ts:When]`).

## Side Effects

- Activates new tenants via browser form submission, queries `/ref/keuskupan/search`, mutates `this.activeKeuskupanId`, clears/sets Playwright browser cookies, and assigns keuskupan memberships (`[tenant.steps.ts:When]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
