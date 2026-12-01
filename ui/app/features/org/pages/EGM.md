# pages

## Overview

Route pages for browsing parish organizations, creating/managing organizations, generating and redeeming invite links (including public `/org/join/:code` OTP onboarding), and managing governance periods and hierarchical positions.

## Interface

- `meta`, `default` (`OrgsPage`) [OrgsPage.tsx:OrgsPage] — Organization directory (`/org`).
- `meta`, `default` (`OrgCreatePage`) [OrgCreatePage.tsx:OrgCreatePage] — New organization creation form (`/org/new`).
- `meta`, `default` (`OrgDetailPage`) [OrgDetailPage.tsx:OrgDetailPage] — Organization detail view with member, invite, periode, and jabatan tree management (`/org/:orgId`).
- `meta`, `default` (`OrgInviteCreatePage`) [OrgInviteCreatePage.tsx:OrgInviteCreatePage] — Invite link generator (`/org/:orgId/invites/new`).
- `meta`, `default` (`OrgJoinPage`) [OrgJoinPage.tsx:OrgJoinPage] — Public invite preview, inline OTP sign-in, and invite redemption page (`/org/join`, `/org/join/:code`).
- `meta`, `default` (`OrgPeriodeFormPage`) [OrgPeriodeFormPage.tsx:OrgPeriodeFormPage] — Create/edit governance period (`/org/:orgId/periode/new`, `/org/:orgId/periode/:periodeId/edit`).
- `meta`, `default` (`OrgJabatanFormPage`) [OrgJabatanFormPage.tsx:OrgJabatanFormPage] — Create/edit organization position (`/org/:orgId/periode/:periodeId/jabatan/new`, `/org/:orgId/periode/:periodeId/jabatan/:jabatanId/edit`).

## Invariants

- None

## Side Effects

- Executes organization, member, invite, periode, jabatan, and OTP mutations via `mutateAsync` [OrgCreatePage.tsx:OrgCreatePage] [OrgDetailPage.tsx:OrgDetailPage] [OrgInviteCreatePage.tsx:OrgInviteCreatePage] [OrgJoinPage.tsx:OrgJoinPage] [OrgPeriodeFormPage.tsx:OrgPeriodeFormPage] [OrgJabatanFormPage.tsx:OrgJabatanFormPage].
- Copies invite links to `navigator.clipboard` in `OrgDetailPage` [OrgDetailPage.tsx:OrgDetailPage].

## Verification

- Run: `npm run typecheck`
