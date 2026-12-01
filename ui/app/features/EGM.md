# features

## Overview

Vertical domain feature modules auto-discovered by `app/apps.ts` (`./features/*/app.ts`) and `app/routes.ts` (`./features/*/routes.ts`). Each feature encapsulates its own API hooks, domain model, components, route pages, and route table.

## Subdirectories & Boundaries

- `agent`: [./agent/EGM.md](./agent/EGM.md) — Gabriel AI assistant SSE chat workspace, bottom dock, session management, and agent memories.
- `cantus`: [./cantus/EGM.md](./cantus/EGM.md) — Liturgical songbook directory, creation wizard, detail cards, and media uploads.
- `event`: [./event/EGM.md](./event/EGM.md) — Parish events, recurring schedules, cover/attachment uploads, and RSVPs.
- `klerus`: [./klerus/EGM.md](./klerus/EGM.md) — Clergy profiles and ecclesiastical pastoral assignments (`penugasan`).
- `liturgi`: [./liturgi/EGM.md](./liturgi/EGM.md) — Liturgical schedules, ministry (`bidang`) mapping, minister assignments/substitutes, and song selections.
- `org`: [./org/EGM.md](./org/EGM.md) — Parish organizations, membership rosters, invite links, governance periods (`periode`), and positions (`jabatan`).
- `ref`: [./ref/EGM.md](./ref/EGM.md) — Ecclesiastical (`gerejawi`), civil (`sipil`), and master lookup reference data under `/settings/*`.
- `settings`: [./settings/EGM.md](./settings/EGM.md) — Role-scoped settings hubs, communication channels (Telegram, WhatsApp, S3), AI providers, and agent settings.
- `tenant`: [./tenant/EGM.md](./tenant/EGM.md) — Keuskupan/paroki tenant workspaces, JSON configuration, and `wilayah`/`lingkungan` subdivisions.
- `umat`: [./umat/EGM.md](./umat/EGM.md) — Parishioner (`umat`), household (`keluarga`), sacrament (`sakramen`), and parishioner reference (`referensi`) management.
- `user`: [./user/EGM.md](./user/EGM.md) — Authentication, onboarding, `/me/*` self-service & KTP/KK verification, and `/users/*` administration.
