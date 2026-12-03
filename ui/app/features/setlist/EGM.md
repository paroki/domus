# setlist

## Overview

Reusable Master Setlist UI feature module (`ui/app/features/setlist/`) for managing parish-wide and organization-owned song lists with Cantus catalog auto-fill and universal event linkage via `useSetlistEventExtension`.

## Interface

- `app` [app.ts:app] — Launcher `AppDef` entry registering Master Setlist (`/setlist`) in `~/apps`.
- `default` [routes.ts:default] — Route definitions for `/setlist`, `/setlist/new`, `/setlist/:setlistId`, and `/setlist/:setlistId/edit`.
- `api/` — TanStack Query keys (`setlistKeys`), schema types (`types.ts`), error resolver (`resolveSetlistError`), queries (`useSetlistSearch`, `useSetlistPickerOptions`, `useSetlistDetail`, `useSetlistCantusSearch`, `useSetlistOrgs`, `useSetlistSongPartLookups`), and mutations (`useCreateSetlist`, `useUpdateSetlist`, `useDeleteSetlist`, `useCreateSetlistItem`, `useUpdateSetlistItem`, `useDeleteSetlistItem`, `useUpdateEventSetlist`).
- `model.ts` — `DEFAULT_SETLIST_SONG_PARTS`, `resolveSongPartOptions`, `songPartLabel`, `defaultSongPartUrutan`, `mergeCantusIntoSetlistItem`, `canCreateParishSetlist`, `sortSetlistItems`.
- `pages/SetlistListPage.tsx` — Searchable directory with scope filter (`Semua`, `Paroki`, `Organisasi Saya`) and item count badges.
- `pages/SetlistFormPage.tsx` — Create/edit setlist form supporting Paroki vs admin organization owner selection and optional `?eventId=` auto-link on creation.
- `pages/SetlistDetailPage.tsx` — Master setlist detail with ordered song items, Cantus catalog search auto-fill, inline item add/edit/delete, and Danger Zone deletion.
- `components/SetlistEventSection.tsx` — Exports `useSetlistEventExtension` for `UnifiedEventDetailPage` to render the universal `Setlist` tab with attach/change/detach controls.

## Invariants

- Strictly isolated from sibling `~/features/*` imports; event cache invalidation uses query key prefixes (`["event"]`) directly.
- `useSetlistEventExtension` exposes the `"setlist"` tab only when `ctx.hasParish` and (`Boolean(ctx.setlistId) || ctx.isParishMass || ctx.canManage`).

## Side Effects

- `useUpdateEventSetlist` mutates `PATCH /events/{id}` and invalidates both `setlistKeys.all` and `["event", "detail", eventId]` / `["event", "list"]`.

## Verification

- Run: `bun test app/features/setlist/model.test.ts` (from `ui/`)
- Run: `mise run qc:ui`
