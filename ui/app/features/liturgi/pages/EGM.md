# pages

## Overview

Route pages for liturgical schedule listing, creation, ministry (`bidang`) coordinator mapping, schedule details, minister assignment/response, and song selection.

## Interface

- `meta`, `default` (`LiturgiJadwalPage`) [LiturgiJadwalPage.tsx:LiturgiJadwalPage] — Searchable liturgical schedule directory (`/liturgi`).
- `meta`, `default` (`LiturgiJadwalCreatePage`) [LiturgiJadwalCreatePage.tsx:LiturgiJadwalCreatePage] — New liturgical schedule creation form (`/liturgi/new`).
- `meta`, `default` (`LiturgiBidangPage`) [LiturgiBidangPage.tsx:LiturgiBidangPage] — Liturgical ministry-to-organization mapping page (`/liturgi/bidang`).
- `meta`, `default` (`LiturgiDetailPage`) [LiturgiDetailPage.tsx:LiturgiDetailPage] — Schedule detail view managing ministers, substitute approvals, songs, and RSVPs (`/liturgi/:eventId`).
- `meta`, `default` (`LiturgiPetugasFormPage`) [LiturgiPetugasFormPage.tsx:LiturgiPetugasFormPage] — Add/edit liturgical minister assignment (`/liturgi/:eventId/petugas/new`, `/liturgi/:eventId/petugas/:petugasId/edit`).
- `meta`, `default` (`LiturgiPetugasRespondPage`) [LiturgiPetugasRespondPage.tsx:LiturgiPetugasRespondPage] — Minister confirmation/decline and substitute proposal page (`/liturgi/:eventId/petugas/:petugasId/respond`).
- `meta`, `default` (`LiturgiLaguFormPage`) [LiturgiLaguFormPage.tsx:LiturgiLaguFormPage] — Add/edit liturgical song with Cantus songbook search (`/liturgi/:eventId/lagu/new`, `/liturgi/:eventId/lagu/:laguId/edit`).

## Invariants

- None

## Side Effects

- Executes liturgical schedule, bidang, petugas, respond, approve-pengganti, and lagu mutations via `mutateAsync` [LiturgiBidangPage.tsx:LiturgiBidangPage] [LiturgiDetailPage.tsx:LiturgiDetailPage] [LiturgiJadwalCreatePage.tsx:LiturgiJadwalCreatePage] [LiturgiPetugasFormPage.tsx:LiturgiPetugasFormPage] [LiturgiPetugasRespondPage.tsx:LiturgiPetugasRespondPage] [LiturgiLaguFormPage.tsx:LiturgiLaguFormPage].
- Manages debounce timers via `window.setTimeout`/`window.clearTimeout` for schedule and Cantus searches [LiturgiJadwalPage.tsx:LiturgiJadwalPage] [LiturgiLaguFormPage.tsx:LiturgiLaguFormPage].

## Verification

- Run: `npm run typecheck`
