# Domus E2E Test Suite

## Overview

Cucumber.js + Playwright end-to-end test suite for Domus, running Gherkin feature specifications (`features/**/*.feature`) against the full Go API and React Router UI stack with local mock LLM/SMTP servers and combined Go/Istanbul coverage reporting.

## Interface

- Scripts (`[package.json:scripts]`): `bun run e2e` executes `mkdir -p reports && bun --bun ./node_modules/.bin/cucumber-js`; `bun run typecheck` executes `tsc --noEmit`.
- Cucumber profile (`[cucumber.json:default]`): Loads `features/**/*.feature`, imports `support/world.ts`, `support/hooks.ts`, and `steps/**/*.ts`, and outputs `progress` plus `html:reports/cucumber.html`.
- TypeScript config (`[tsconfig.json:compilerOptions]`): Strict ESNext bundler config with `noEmit: true` and `types: ["bun"]`.
- Child packages:
  - `./pages/README.md` — `BasePage`, `createPages` factory (`AppPages`), and all 11 domain Playwright Page Object packages.
  - `./steps/README.md` — Shared navigation steps and all 12 domain Cucumber step definition packages.
  - `./support/README.md` — Config, `TestClient`, `DomusWorld`, PostgreSQL auth/bootstrap helpers, Cucumber hooks, mock LLM/SMTP servers, and full-stack server manager.

## Invariants

- Cucumber imports `support/world.ts` and `support/hooks.ts` before `steps/**/*.ts` so `DomusWorld`, browser contexts, and role tag hooks (`@super-admin`, `@authenticated`, `@paroki-admin`, `@org-admin`, `@org-member`) are registered before step execution (`[cucumber.json:default]`).

## Side Effects

- Running `bun run e2e` creates `e2e/reports/`, resets the configured PostgreSQL test database (`APP_DB_URL`) when `E2E_AUTO_START !== "false"`, starts Go API, React Router UI, Chromium, and mock LLM/SMTP servers, and writes HTML reports and Go/UI coverage artifacts (`[package.json:scripts]`, `[cucumber.json:default]`).

## Verification

- Typecheck: `bun run typecheck` (from `e2e/`)
- Full E2E suite: `bun run e2e` (from `e2e/`)
