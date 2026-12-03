# pages

## Overview

Route pages for liturgical schedule listing, ministry (`bidang`) coordinator mapping, minister assignment/response, song selection, and legacy redirects into the unified event detail.

## Interface

- `meta`, `default` (`LiturgiJadwalPage`) [LiturgiJadwalPage.tsx:LiturgiJadwalPage] — Searchable liturgical schedule directory (`/liturgi`).
- `default` (`LiturgiNewRedirectPage`) [LiturgiNewRedirectPage.tsx] — Redirects `/liturgi/new` to `/event/new?jenis=misa`.
- `meta`, `default` (`LiturgiBidangPage`) [LiturgiBidangPage.tsx:LiturgiBidangPage] — Liturgical ministry-to-organization mapping page (`/liturgi/bidang`).
- `default` (`LiturgiDetailRedirectPage`) [LiturgiDetailRedirectPage.tsx] — Redirects `/liturgi/:eventId` to `/event/:eventId?tab=petugas|lagu`.
- `default` (`LiturgiEditRedirectPage`) [LiturgiEditRedirectPage.tsx] — Redirects `/liturgi/:eventId/edit` to the unified event detail edit mode.
- `meta`, `default` (`LiturgiPetugasFormPage`) [LiturgiPetugasFormPage.tsx:LiturgiPetugasFormPage] — Add/edit liturgical minister assignment (`/liturgi/:eventId/petugas/new`, `/liturgi/:eventId/petugas/:petugasId/edit`).
- `meta`, `default` (`LiturgiPetugasRespondPage`) [LiturgiPetugasRespondPage.tsx:LiturgiPetugasRespondPage] — Minister confirmation/decline and substitute proposal page (`/liturgi/:eventId/petugas/:petugasId/respond`).
- `meta`, `default` (`LiturgiLaguFormPage`) [LiturgiLaguFormPage.tsx:LiturgiLaguFormPage] — Add/edit liturgical song with Cantus songbook search (`/liturgi/:eventId/lagu/new`, `/liturgi/:eventId/lagu/:laguId/edit`).

## Invariants

- None

## Side Effects

- Executes liturgical schedule, bidang, petugas, respond, approve-pengganti, and lagu mutations via `mutateAsync` [LiturgiBidangPage.tsx:LiturgiBidangPage] [LiturgiPetugasFormPage.tsx:LiturgiPetugasFormPage] [LiturgiPetugasRespondPage.tsx:LiturgiPetugasRespondPage] [LiturgiLaguFormPage.tsx:LiturgiLaguFormPage].
- Manages debounce timers via `window.setTimeout`/`window.clearTimeout` for schedule and Cantus searches [LiturgiJadwalPage.tsx:LiturgiJadwalPage] [LiturgiLaguFormPage.tsx:LiturgiLaguFormPage].

## Verification

- Run: `npm run typecheck`
