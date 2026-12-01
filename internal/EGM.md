# internal

## Overview
Internal Go application packages for Domus, organized into vertical feature slices (`agent`, `cantus`, `event`, `klerus`, `liturgi`, `org`, `ref`, `tenant`, `umat`, `user`), application bootstrap and HTTP/MCP/database wiring (`app`), and shared infrastructure primitives (`platform`).

## Subdirectories & Boundaries
- **agent**: [./agent/EGM.md](./agent/EGM.md) — Domus AI assistant feature (Gabriel supervisor + 5 specialists), LLM provider CRUD with encrypted API keys, Eino ADK chat streaming, MCP tool bridging, ParadeDB BM25 + pgvector hybrid memory search, and AI Vision extraction.
- **app**: [./app/EGM.md](./app/EGM.md) — Application bootstrap and infrastructure wiring: environment configuration/validation, structured `slog` logging, Sentry telemetry, PostgreSQL/Ent pool with extension checks, SQL/Ent migrations, and Fiber v3 HTTP/MCP/SPA server.
- **cantus**: [./cantus/EGM.md](./cantus/EGM.md) — Global liturgical song (`cantus`) catalog with S3 media uploads, SSRF-hardened AI Vision PDF partitur extraction, in-use delete guards, Casbin RBAC, and MCP tools.
- **event**: [./event/EGM.md](./event/EGM.md) — Parish and organization event calendar with recurring series expansion, RSVP tracking, S3 attachments, RFC 5545 `.ics` export, quiet-hour-aware reminder scheduling, and timezone-aware MCP tools.
- **klerus**: [./klerus/EGM.md](./klerus/EGM.md) — Clergy (`klerus`) profile and territorial assignment management with liturgical display-name formatting, single-leader auto-rotation, write-through sync to `ref`, Casbin RBAC, and MCP tools.
- **liturgi**: [./liturgi/EGM.md](./liturgi/EGM.md) — Parish liturgy scheduling built atop Mass events, 6-bidang configuration, officer assignments and substitute approval workflow, song lists linked to `cantus`, quiet-hour-aware reminders, and MCP tools.
- **org**: [./org/EGM.md](./org/EGM.md) — Parish organization directory, member management, single/multi-use invite links, leadership periods (`periode`) with overlap protection, position hierarchies (`jabatan`), Casbin role sync, and MCP tools.
- **platform**: [./platform/EGM.md](./platform/EGM.md) — Shared infrastructure packages (`authx`, `authz`, `crypt`, `errx`, `gowa`, `httpx`, `mailx`, `mcpx`, `pushx`, `s3x`, `setting`, `telegram`) used across all vertical slices.
- **ref**: [./ref/EGM.md](./ref/EGM.md) — Reference master data for ecclesial directories (`Keuskupan`, `Kevikepan`, `Paroki`), civil geography (`Kota`, `Kecamatan`, `Kelurahan`), hybrid global/parish lookups, default `kongregasi` seeding, and read-only MCP tools.
- **tenant**: [./tenant/EGM.md](./tenant/EGM.md) — Multi-tenant workspace lifecycle (`keuskupan` and `paroki` scopes), tenant membership & Casbin role sync, parish territory (`Wilayah`, `Lingkungan`) CRUD, and read-only MCP tools.
- **umat**: [./umat/EGM.md](./umat/EGM.md) — Parish census (`Keluarga`, `Umat`), encrypted/blind-indexed PII (`NIK`, `Nomor KK`), sacraments (`UmatSakramen`), encrypted identity documents (`UmatDokumen`), 12-category `UmatReferensi`, identity verification sync, and PII-masked MCP tools.
- **user**: [./user/EGM.md](./user/EGM.md) — Authentication (multi-channel OTP, Google/GitHub OAuth2, native exchange codes, sessions, `dms_*` PATs), profile & account linking, multi-channel notifications (FCM/APNs, GOWA, Telegram), admin user CRUD, identity verification endpoints, and MCP tools.
