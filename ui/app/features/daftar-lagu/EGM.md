# daftar-lagu

## Overview

Reusable Daftar Lagu UI feature module (`ui/app/features/daftar-lagu/`) for managing parish-wide and organization-owned song lists with Cantus catalog auto-fill and universal event linkage via `useDaftarLaguEventExtension`.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Daftar Lagu (`/daftar-lagu`) in `~/apps`.
- `default` [routes.ts:default] — Route definitions for `/daftar-lagu`, `/daftar-lagu/new`, `/daftar-lagu/:daftarLaguId`, and `/daftar-lagu/:daftarLaguId/edit`.
- `api/` — TanStack Query keys (`daftarLaguKeys`), schema types (`types.ts`), error resolver (`resolveDaftarLaguError`), queries (`useDaftarLaguSearch`, `useDaftarLaguPickerOptions`, `useDaftarLaguDetail`, `useDaftarLaguCantusSearch`, `useDaftarLaguOrgs`, `useDaftarLaguSongPartLookups`), and mutations (`useCreateDaftarLagu`, `useUpdateDaftarLagu`, `useDeleteDaftarLagu`, `useCreateDaftarLaguItem`, `useUpdateDaftarLaguItem`, `useDeleteDaftarLaguItem`, `useUpdateEventDaftarLagu`).
- `model.ts` — `DEFAULT_DAFTAR_LAGU_SONG_PARTS`, `resolveSongPartOptions`, `songPartLabel`, `defaultSongPartUrutan`, `mergeCantusIntoDaftarLaguItem`, `canCreateParishDaftarLagu`, `sortDaftarLaguItems`.
- `pages/DaftarLaguListPage.tsx` — Searchable directory with scope filter (`Semua`, `Paroki`, `Organisasi Saya`) and item count badges.
- `pages/DaftarLaguFormPage.tsx` — Create/edit daftar lagu form supporting Paroki vs admin organization owner selection and optional `?eventId=` auto-link on creation.
- `pages/DaftarLaguDetailPage.tsx` — Daftar Lagu detail with ordered song items, Cantus catalog search auto-fill, inline item add/edit/delete, and Danger Zone deletion.
- `components/DaftarLaguEventSection.tsx` — Exports `useDaftarLaguEventExtension` for `UnifiedEventDetailPage` to render the universal `Daftar Lagu` tab with attach/change/detach controls.

## Invariants

- Strictly isolated from sibling `~/features/*` imports; event cache invalidation uses query key prefixes (`["event"]`) directly.
- `useDaftarLaguEventExtension` exposes the `"daftar-lagu"` tab only when `ctx.hasParish` and (`Boolean(ctx.daftarLaguId) || ctx.isParishMass || ctx.canManage`).

## Side Effects

- `useUpdateEventDaftarLagu` mutates `PATCH /events/{id}` and invalidates both `daftarLaguKeys.all` and `["event", "detail", eventId]` / `["event", "list"]`.

## Verification

- Run: `bun test app/features/daftar-lagu/model.test.ts` (from `ui/`)
- Run: `mise run qc:ui`
