# org

## Overview

Parish organization (`org`) feature module managing organizations, membership rosters, shareable invite links (including public join with OTP), governance periods (`periode`), and hierarchical positions (`jabatan`).

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Organizations in `~/apps`.
- `ROLE_PAROKI_ADMIN`, `OrgJenis`, `ORG_JENIS`, `DEFAULT_POSITION_SUGGESTIONS`, `INVITE_TTL_OPTIONS`, `isParokiAdmin`, `slugifyCode`, `jenisLabel`, `providerLabel`, `inviteStatusMeta`, `computeInviteStatus`, `buildInviteJoinUrl`, `JabatanTreeItem`, `OrgJabatanNode`, `buildJabatanTree`, `flattenJabatanTreeForSelect` [model.ts:buildJabatanTree] — Admin role check, invite status/URL helpers, and hierarchical `jabatan` tree construction/flattening.
- `default` [routes.ts:default] — Authenticated route definitions under `/org/*` (public `/org/join` and `/org/join/:code` are mounted in `app/routes.ts`).
- `api`: [./api/EGM.md](./api/EGM.md) — Organization, member, invite, periode, jabatan, and OTP query/mutation hooks and DTOs.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Directory, create, detail, invite creation, public join, periode form, and jabatan form pages.

## Invariants

- Parish-level organization administration checks `ROLE_PAROKI_ADMIN` (`"tenant:paroki-admin"`) via `isParokiAdmin` [model.ts:ROLE_PAROKI_ADMIN] [model.ts:isParokiAdmin].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
