# liturgi

## Overview

Liturgical scheduling (`liturgi`) feature module for managing ministries (`bidang`), Mass/liturgy schedules (`jadwal`), minister assignments (`petugas`) with confirmation/substitute approval workflows, and liturgical song selections (`lagu`).

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Liturgi in `~/apps`.
- `ROLE_PAROKI_ADMIN`, `ROLE_LITURGI_ADMIN`, `canManageLiturgiGlobal`, `LITURGI_ROLE_SLUGS`, `LiturgiRoleSlug`, `LiturgiBidangMeta`, `LITURGI_BIDANG`, `getLiturgiBidangMeta`, `DEFAULT_LITURGI_SONG_PARTS`, `petugasStatusMeta`, `isUserAssignedToSchedule`, `groupPetugasByRole`, `DEFAULT_PAROKI_TIMEZONE`, `formatParokiTimezoneShort`, `toLocalDatetimeInputValue`, `fromLocalDatetimeInputValue`, `formatLiturgiRange`, `scheduleStatusMeta`, `formatRespondedAt`, `hasSubstituteProposal`, `formatSubstituteLabel`, `resolveSongPartOptions`, `songPartLabel`, `LaguFormValues`, `mergeCantusIntoLaguForm` [model.ts:canManageLiturgiGlobal] — Role checks, ministry metadata, status/substitute helpers, timezone-aware formatting, and Cantus song merging.
- `default` [routes.ts:default] — Route definitions for `/liturgi`, `/liturgi/bidang`, nested `petugas`/`lagu` forms, and legacy redirects (`/liturgi/new` → `/event/new?jenis=misa`, `/liturgi/:eventId` and `/liturgi/:eventId/edit` → `/event/:eventId?tab=...`).
- `api`: [./api/EGM.md](./api/EGM.md) — Liturgical schedule/bidang/petugas/lagu/RSVP queries, mutations, error resolver, and DTOs.
- `components`: `LiturgiEventSections` (`useLiturgiEventExtension`) [components/LiturgiEventSections.tsx] — Petugas/lagu tab extension injected into the unified event detail for parish Mass; also `LiturgiPetugasTab`, `LiturgiLaguTab`, `LiturgiScheduleContextCard`.
- `pages`: [./pages/EGM.md](./pages/EGM.md) — Schedule list, bidang mapping, petugas form/respond, lagu form pages, and legacy redirects.

## Invariants

- Global liturgical administration requires `ROLE_PAROKI_ADMIN` (`"tenant:paroki-admin"`) or `ROLE_LITURGI_ADMIN` (`"liturgi:admin"`) via `canManageLiturgiGlobal` [model.ts:canManageLiturgiGlobal].
- Liturgi detail/create/edit UI is retired: post-save navigation and links target `/event/:eventId?tab=petugas|lagu`.
- Liturgical datetime helpers default to `DEFAULT_PAROKI_TIMEZONE` (`"Asia/Makassar"`) [model.ts:DEFAULT_PAROKI_TIMEZONE].

## Side Effects

- None

## Verification

- Run: `npm run typecheck`
