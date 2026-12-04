# Domus Design Specifications

This directory contains the canonical Elephant-Goldfish Model (EGM) design specifications for **Domus** (`paroki/domus`). New specifications drafted via `/egm:egm-brainstorm` or `/egm:egm-draft` belong directly in `docs/designs/<feature_name>.md` (lowercase `snake_case`) and must be registered in this index.

## Core & Platform Specifications

| Link | Date | Author | Components | Description |
| :--- | :--- | :--- | :--- | :--- |
| [api.md](api.md) | 2026-12-01 | Anthonius Munthi | `internal/platform/httpx`, `internal/platform/errx`, `internal/app` | HTTP API envelope (`httpx.Envelope`), cursor pagination, `errx.Kind` error mapping, CORS, and OpenAPI conventions |
| [conventions.md](conventions.md) | 2026-12-01 | Anthonius Munthi | `internal/`, `ent/`, `ui/app/`, `ui/src-tauri/` | Monolith architecture, Ent schema rules, Casbin v3 RBAC, Inductive UI patterns, and Tauri v2 client conventions |
| [media_viewer.md](media_viewer.md) | 2026-12-02 | Anthonius | `ui/app/shared/ui/media-viewer/` | Shared client-side PDF (`pdfjs-dist` canvas) and image viewer for web and Tauri desktop/mobile WebViews |
| [tauri.md](tauri.md) | 2026-12-01 | Anthonius Munthi | `ui/src-tauri/`, `ui/app/shared/platform/`, `internal/platform/pushx` | Tauri v2 desktop/mobile wrapper, native keyring auth, and planned self-updater and native push milestones |
| [pwa.md](pwa.md) | 2026-12-02 | Anthonius | `ui/public/`, `ui/app/`, `internal/app/fiber.go`, `internal/platform/pushx`, `internal/user/` | Installable iOS/Android PWA, offline read-only Event & Tugas, and W3C Web Push (VAPID) |

## Feature Specifications

| Link | Date | Author | Components | Description |
| :--- | :--- | :--- | :--- | :--- |
| [agent.md](agent.md) | 2026-12-01 | Anthonius Munthi | `internal/agent/`, `ui/app/features/agent/` | Eino multi-agent supervisor parish AI assistant, MCP tools, ParadeDB hybrid RAG memory, S3 media, and AI Vision facades |
| [cantus.md](cantus.md) | 2026-12-01 | Anthonius Munthi | `internal/cantus/`, `ui/app/features/cantus/` | Global Catholic hymnal and psalm catalog with lyrics, liturgical tags, S3 sheet music, and AI PDF extraction |
| [cantus_setlist.md](cantus_setlist.md) | 2026-12-04 | Anthonius | `internal/cantus/`, `internal/event/`, `internal/liturgi/`, `internal/agent/`, `ui/app/features/cantus/` | Parish/org-scoped reusable setlists under `cantus`, atomic reorder, clone, Sing View with `MediaViewer`, and removal of `daftarlagu` and `liturgi_lagu` |
| [codex.md](codex.md) | 2026-12-04 | Anthonius | `internal/codex/`, `internal/org/`, `internal/agent/`, `internal/ref/`, `internal/app/`, `ui/app/features/codex/` | Organization-owned LLM Wiki in PostgreSQL + ParadeDB hybrid RAG, S3 raw sources, async ingest worker with circuit breakers, Gabriel MCP tools, and Obsidian `.zip` export |
| [event.md](event.md) | 2026-12-01 | Anthonius Munthi | `internal/event/`, `ui/app/features/event/` | Parish and organization events, S3 media, RSVP, `.ics` export, and reminder scheduling |
| [event_checkin.md](event_checkin.md) | 2026-12-04 | Anthonius | `ent/schema/event*.go`, `internal/event/`, `ui/app/features/event/` | Per-event `max_capacity`, unified QR check-in, public guest registration with manual approval, and printable venue QR self check-in |
| [event_recurrence.md](event_recurrence.md) | 2026-12-04 | Anthonius Munthi | `ent/schema/event.go`, `internal/event/`, `ui/app/features/event/` | Single source of truth for recurring event series: nth-weekday monthly, multi-day weekly, month-end clamping, `single`/`future` mutations, and on-demand series extension |
| [klerus.md](klerus.md) | 2026-12-01 | Anthonius Munthi | `internal/klerus/`, `ui/app/features/klerus/` | Catholic clergy directory (`klerus`) and parish/diocese assignment history (`klerus_penugasan`) with auto-sync to `ref` |
| [liturgi.md](liturgi.md) | 2026-12-02 | Anthonius Munthi | `internal/liturgi/`, `ui/app/features/liturgi/` | Liturgical ministry divisions (`liturgi_bidang`), minister scheduling (`liturgi_petugas`), song lineups, and reminders |
| [org.md](org.md) | 2026-12-01 | Anthonius Munthi | `internal/org/`, `ui/app/features/org/` | Parish organizations, term periods (`org_periode`), hierarchical positions (`org_jabatan`), memberships, and invite codes |
| [place.md](place.md) | 2026-12-04 | Anthonius | `internal/place/`, `internal/event/`, `ui/app/features/place/`, `ui/app/features/event/` | Parish-scoped reusable venues with address, GPS coordinates, geofence radius, short-link resolver, and optional `event` integration |
| [ref.md](ref.md) | 2026-12-01 | Anthonius Munthi | `internal/ref/`, `ui/app/features/ref/` | Ecclesiastical macro directory (`keuskupan`, `kevikepan`, `paroki`), civil divisions, and hybrid reference lookups |
| [tenant.md](tenant.md) | 2026-12-01 | Anthonius Munthi | `internal/tenant/`, `ui/app/features/tenant/` | Multi-tenant diocese and parish workspaces, membership delegation, and parish territorial hierarchy (`wilayah`, `lingkungan`) |
| [umat.md](umat.md) | 2026-12-01 | Anthonius Munthi | `internal/umat/`, `ui/app/features/umat/` | Per-parish parishioner census (*Buku Induk Data Umat*), households (`keluarga`), sacraments, and AES-256-GCM encrypted PII |
| [user.md](user.md) | 2026-12-01 | Anthonius Munthi | `internal/user/`, `ui/app/features/user/` | Passwordless auth (OTP/OAuth2), personal API tokens (`dms_`), onboarding, identity verification, and native push tokens |
| [whatsapp_org_group.md](whatsapp_org_group.md) | 2026-12-03 | Anthonius | `internal/platform/gowa/`, `internal/user/`, `internal/org/`, `internal/agent/`, `internal/event/`, `internal/liturgi/`, `internal/app/`, `ui/app/features/org/` | 1:1 WhatsApp group binding for organizations, mention-triggered Gabriel replies with PII redaction, and scheduled event/liturgy group reminders |

## Module Dependency Map

Read `A --> B` as **B depends on A**.

```mermaid
flowchart LR
  user["user (/auth, /me, /users)"] --> ref["ref (/ref)"]
  user --> tenant["tenant (/tenant)"]
  ref --> tenant
  user --> klerus["klerus (/klerus)"]
  ref --> klerus
  tenant --> klerus
  user --> org["org (/orgs)"]
  ref --> org
  tenant --> org
  user --> place["place (/places)"]
  tenant --> place
  org --> place
  user --> event["event (/events)"]
  ref --> event
  tenant --> event
  org --> event
  place -.-> event
  user --> cantus["cantus (/cantus)"]
  tenant --> cantus
  org --> cantus
  user --> liturgi["liturgi (/liturgi)"]
  ref --> liturgi
  tenant --> liturgi
  org --> liturgi
  event --> liturgi
  user --> umat["umat (/umat)"]
  ref --> umat
  tenant --> umat
  umat --> org
  user --> agent["agent (/agent)"]
  ref --> agent
  tenant --> agent
  klerus --> agent
  org --> agent
  event --> agent
  cantus --> agent
  liturgi --> agent
  umat -.-> agent
  user --> codex["codex (/codex)"]
  tenant --> codex
  org --> codex
  agent --> codex
  codex -.-> agent
  user --> tauri["tauri (ui/src-tauri)"]
  all(("SPA & /api/*")) --> tauri
  user --> all
  tenant --> all
```
