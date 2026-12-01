# pages

## Overview

Route pages for browsing the clergy directory, creating clergy profiles, inspecting/editing clergy details, and managing pastoral assignments (`penugasan`).

## Interface

- `meta`, `default` (`KlerusDirectoryPage`) [KlerusDirectoryPage.tsx:KlerusDirectoryPage] — Filterable clergy directory (`/klerus`).
- `meta`, `default` (`KlerusCreatePage`) [KlerusCreatePage.tsx:KlerusCreatePage] — Clergy profile creation form (`/klerus/new`).
- `meta`, `default` (`KlerusDetailPage`) [KlerusDetailPage.tsx:KlerusDetailPage] — Clergy profile detail, inline editing, deletion, and assignment history (`/klerus/:klerusId`).
- `meta`, `default` (`KlerusPenugasanFormPage`) [KlerusPenugasanFormPage.tsx:KlerusPenugasanFormPage] — Create/edit pastoral assignment form (`/klerus/:klerusId/penugasan/new`, `/klerus/:klerusId/penugasan/:penugasanId/edit`).

## Invariants

- None

## Side Effects

- Executes clergy and assignment mutations via `mutateAsync` and navigates on save/delete [KlerusCreatePage.tsx:KlerusCreatePage] [KlerusDetailPage.tsx:KlerusDetailPage] [KlerusPenugasanFormPage.tsx:KlerusPenugasanFormPage].

## Verification

- Run: `npm run typecheck`
