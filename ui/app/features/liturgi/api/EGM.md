# api

## Overview

TanStack Query hooks, CRUD/response mutations, error resolution, and DTOs for liturgical ministries (`bidang`), schedules (`jadwal`), ministers (`petugas`), songs (`lagu`), and event RSVPs.

## Interface

- `useUpdateLiturgiBidang`, `useCreateLiturgiJadwal`, `useUpdateLiturgiJadwal`, `useDeleteLiturgiJadwal`, `useCreateLiturgiPetugas`, `useUpdateLiturgiPetugas`, `useDeleteLiturgiPetugas`, `useRespondLiturgiPetugas`, `useRespondLiturgiPetugasFeed`, `useApproveLiturgiPengganti`, `useCreateLiturgiLagu`, `useUpdateLiturgiLagu`, `useDeleteLiturgiLagu`, `useUpsertLiturgiRSVP`, `useDeleteLiturgiRSVP` [actions.ts:useCreateLiturgiJadwal] — Mutations for `/liturgi/bidang/{roleSlug}`, `/liturgi/jadwal/*` (petugas, respond, approve-pengganti, lagu), and `/events/{id}/rsvp`.
- `resolveLiturgiError` [errors.ts:resolveLiturgiError] — Resolves liturgical error codes (`LITURGI_MINISTRY_NOT_FOUND`, `LITURGI_MINISTRY_INVALID_ROLE`, `LITURGI_JADWAL_NOT_FOUND`, `LITURGI_SCHEDULE_INVALID_RANGE`, `LITURGI_PETUGAS_NOT_FOUND`, `LITURGI_PETUGAS_FORBIDDEN`, `LITURGI_PETUGAS_INVALID_STATUS`, `LITURGI_LAGU_NOT_FOUND`, `LITURGI_LAGU_FORBIDDEN`, `EVENT_RSVP_CLOSED`, `EVENT_RSVP_DISABLED`).
- `liturgiKeys` [keys.ts:liturgiKeys] — TanStack Query key factory for bidang, jadwal lists/details, and Cantus lookups.
- `liturgiBidangOptions`, `useLiturgiBidang`, `liturgiJadwalInfiniteOptions`, `useLiturgiJadwalList`, `liturgiJadwalDetailOptions`, `useLiturgiJadwal`, `useActiveParoki`, `useLiturgiOrgs`, `useLiturgiParokiMembers`, `useLiturgiSongPartLookups`, `useLiturgiCantusSearch` [queries.ts:useLiturgiJadwalList] — Query hooks for `/liturgi/*`, `/tenant/current`, `/orgs/search`, `/ref/lookups/search`, `/tenant/tenants/{id}/members/search`, and `/cantus/search`.
- `LiturgiBidang`, `UpdateLiturgiBidangRequest`, `LiturgiJadwal`, `LiturgiPetugas`, `LiturgiLagu`, `LiturgiRSVP`, `LiturgiRSVPSummary`, `SearchLiturgiJadwalRequest`, `LiturgiJadwalSearchFilter`, `CreateLiturgiJadwalRequest`, `UpdateLiturgiJadwalRequest`, `CreateLiturgiPetugasRequest`, `UpdateLiturgiPetugasRequest`, `RespondLiturgiPetugasRequest`, `ApproveLiturgiPenggantiRequest`, `CreateLiturgiLaguRequest`, `UpdateLiturgiLaguRequest`, `UpsertEventRSVPRequest`, `Paroki`, `ParokiMember`, `Organization`, `Lookup`, `CantusItem`, `SearchCantusRequest` [types.ts:LiturgiJadwal] — OpenAPI-derived DTO types.

## Invariants

- None

## Side Effects

- Executes HTTP calls to `/liturgi/*`, `/events/{id}/rsvp`, `/cantus/search`, `/orgs/search`, `/ref/lookups/search`, and `/tenant/*`, invalidating `liturgiKeys` caches on mutation [actions.ts:useCreateLiturgiJadwal] [queries.ts:useLiturgiJadwalList].

## Verification

- Run: `npm run typecheck`
