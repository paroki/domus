# platform

## Overview
Shared infrastructure and cross-cutting platform packages used across Domus feature modules, covering identity context, RBAC authorization, at-rest encryption, domain and HTTP error/envelope conventions, cursor pagination, runtime settings, MCP server wiring, and outbound messaging/storage integrations (SMTP, WhatsApp/GOWA, Telegram, FCM/APNs push, S3).

## Subdirectories & Boundaries
- `authx`: [./authx/EGM.md](./authx/EGM.md) - Authenticated `Principal` carrier, context propagation, and tenant/keuskupan requirement helpers.
- `authz`: [./authz/EGM.md](./authz/EGM.md) - Casbin v3 RBAC-with-domains enforcer, Ent persistence adapter, role registry, and Fiber authorization middleware.
- `crypt`: [./crypt/EGM.md](./crypt/EGM.md) - HKDF-SHA256 key derivation, AES-256-GCM authenticated encryption, and HMAC-SHA256 blind indexing.
- `errx`: [./errx/EGM.md](./errx/EGM.md) - Transport-agnostic domain error types (`Kind`, `Error`, `FieldError`).
- `gowa`: [./gowa/EGM.md](./gowa/EGM.md) - GOWA WhatsApp REST client, JID/E.164 normalization, bot mention detection, and webhook HMAC verification.
- `httpx`: [./httpx/EGM.md](./httpx/EGM.md) - Standard JSON `{ data, meta, error }` envelope, cursor pagination, `AppError` constructors, and Fiber v3 `ErrorHandler`.
- `mailx`: [./mailx/EGM.md](./mailx/EGM.md) - Standard-library SMTP plain-text mailer with context deadlines, TLS/STARTTLS, and header sanitization.
- `mcpx`: [./mcpx/EGM.md](./mcpx/EGM.md) - MCP server factory, `MCPFeature` hook, Fiber Streamable HTTP adapter with `Principal` propagation, and in-memory client bridge.
- `pushx`: [./pushx/EGM.md](./pushx/EGM.md) - Native FCM HTTP v1 (RS256 OAuth2) and APNs HTTP/2 (ES256 JWT) mobile push notification sender.
- `s3x`: [./s3x/EGM.md](./s3x/EGM.md) - AWS SigV4 S3-compatible object storage client for upload, download, and presigned/public URL resolution.
- `setting`: [./setting/EGM.md](./setting/EGM.md) - Runtime setting registry, Ent-backed encrypted store, `OnChangeFunc` hot-reload validation, and `/api/settings` HTTP endpoints.
- `telegram`: [./telegram/EGM.md](./telegram/EGM.md) - Telegram Bot API client, webhook DTOs, secret verification, `/start` token parsing, and token-redacted errors.
