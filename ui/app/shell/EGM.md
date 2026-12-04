# shell

## Overview

Authenticated application shell providing the persistent header (with tenant/paroki switcher, user menu, and theme toggle), active tenant context synchronization, bottom Gabriel AI dock, and the home launcher/event feeds view.

## Interface

- `default` (`AppShell`) [AppShell.tsx:AppShell] — Authenticated layout wrapper syncing `me.activeKeuskupanId`/`me.activeParokiId` into the API client, rendering `<Header />`, `<Outlet />`, and conditionally `<AgentBottomDock />`.
- `Header` [Header.tsx:Header] — Top navigation bar with home/agent links, searchable tenant/paroki switcher dropdown, user menu, logout trigger, and `<ThemeToggle />`.
- `HomeEventFeeds` [HomeEventFeeds.tsx:HomeEventFeeds] — Combined upcoming events and liturgical duty assignments feed with inline RSVP and duty-response actions; duty cards link to `/event/:eventId?tab=petugas`.
- `meta`, `default` (`UnifiedEventDetailPage`) [UnifiedEventDetailPage.tsx:UnifiedEventDetailPage] — Mounted at `/event/:eventId`; renders `EventDetailPage` composing `useLiturgiEventExtension` (Mass duty/legacy song tabs) and `useDaftarLaguEventExtension` (universal `Daftar Lagu` tab), hiding legacy `lagu` when `daftarLaguId` is linked or legacy `liturgi_lagu` is empty.
- `meta`, `default` (`HomePage`) [HomePage.tsx:HomePage] — Landing page switching between Event Feeds and the searchable role-filtered app launcher menu, with active paroki onboarding prompt when none is selected.
- `ThemeToggle` [ThemeToggle.tsx:ThemeToggle] — Accessible menuitem controls cycling color mode (`system` → `light` → `dark`) and palette (`green` ↔ `terracotta`).

## Invariants

- `AppShell` hides `<AgentBottomDock />` when `pathname` is `"/agent"` or starts with `"/agent/"` [AppShell.tsx:AppShell].
- When `me.activeKeuskupanId` or `me.activeParokiId` changes after initial mount, `AppShell` invalidates all TanStack Query caches except `["user", "me"]` [AppShell.tsx:AppShell].
- `HomePage` filters registered `apps` by caller roles and requires an active paroki before enabling parish feeds/services [HomePage.tsx:HomePage].

## Side Effects

- `AppShell` mutates active tenant headers via `setActiveKeuskupanId`/`setActiveParokiId` and invalidates TanStack Query caches on tenant change [AppShell.tsx:AppShell].
- `Header` registers `document` listeners for dropdown dismissal, invokes `useSwitchTenant` / `useLogout` mutations, and navigates via `useNavigate` [Header.tsx:Header].
- `HomeEventFeeds` queries events and liturgical schedules (`useEvents`, `useLiturgiJadwalList`, `api.GET`) and executes RSVP/duty response mutations (`useUpsertEventRSVP`, `useRespondLiturgiPetugasFeed`) [HomeEventFeeds.tsx:HomeEventFeeds].
- `HomePage` queries session/paroki lists (`useMe`, `useSessionParoki`), switches active paroki via `useSwitchParoki`, and reads/writes URL search parameters (`useSearchParams`) [HomePage.tsx:HomePage].
- `ThemeToggle` persists theme/mode updates via `useTheme().setMode` and `useTheme().setTheme` [ThemeToggle.tsx:ThemeToggle].

## Verification

- Run: `npm run typecheck`
