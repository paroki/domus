# Domus API Response Standard

*   **Author:** Anthonius Munthi
*   **Status:** Approved
*   **Date:** 2026-12-01

--------------------------------------------------------------------------------

## Overview

This document defines the HTTP JSON request and response contract, transport-agnostic domain error mapping, keyset cursor pagination, and Fiber v3 feature registration pattern for all `/api/*` endpoints in Domus. Per-feature endpoints are documented via Swaggo v2 annotations and generated into `api/swagger.json` and `ui/app/shared/api/schema.d.ts`.

## The Problem

Without a single HTTP contract shared between backend feature handlers and the React frontend, endpoints drift in envelope structure, error shapes, pagination mechanics, and HTTP status mappings. Features would leak `net/http` or Fiber types into domain logic, return inconsistent validation errors, or expose internal `5xx` failure details to clients.

## Goals

*   Enforce a single mutually exclusive JSON envelope (`{ data, meta? }` on success, `{ error }` on failure) across all `/api/*` endpoints.
*   Decouple feature `domain/` packages from HTTP transport by mapping transport-agnostic `errx.Error` kinds centrally in `httpx.ErrorHandler`.
*   Standardize opaque base64url keyset cursor pagination and `POST /api/<resource>/search` request/response shapes.
*   Keep Fiber feature mounting decoupled via consumer-side structural typing (`app.Feature`).
*   Provide typed frontend helpers (`openapi-fetch` + `unwrap`, `unwrapMeta`, `unwrapVoid`) matching the backend contract.

## Non-Goals

*   Defining individual feature business endpoints or domain schemas (owned by per-feature design docs and Swaggo v2 annotations).
*   Implementing filter, sort, or query hash binding inside `httpx.Cursor`.
*   Supporting `PUT` route handlers for full-resource replacement (partial updates use `PATCH` exclusively).

## Open Questions

None.

## Critical User Journeys (CUJs)

### CUJ 1: Paginated Resource Search via Keyset Cursor

*   **Given**: An authenticated client calls `POST /api/<resource>/search` with optional `q`, `filter`, `sort`, `cursor`, and `limit` fields.
*   **When**: The backend handler parses the request, queries the repository, and returns results through `httpx.List`.
*   **Then**: The server responds with HTTP `200`, `{ "data": [...], "meta": { "nextCursor": "...", "hasMore": true, "limit": 20 } }`, serializing empty lists as `[]` rather than `null`, and the frontend `useInfiniteQuery` advances pages using `meta.nextCursor`.

### CUJ 2: Domain and Validation Error Handling

*   **Given**: A client submits a mutation containing missing, malformed, or unknown fields, or triggers a domain error sentinel from `internal/<feature>/domain/errors.go`.
*   **When**: The request fails decoding, struct validation (`validator.ValidationErrors`), or domain execution (`*errx.Error`).
*   **Then**: `httpx.ErrorHandler` maps the error to the canonical HTTP status and `{ "error": { "code", "message", "requestId", "details?" } }` payload, redacting all `5xx` internal details, and the frontend `unwrap*` helper throws a typed `ApiError` for localized UI copy lookup.

### CUJ 3: Feature Route Registration

*   **Given**: A new backend feature implements `Register(api fiber.Router)` without importing `internal/app`.
*   **When**: The feature instance is passed to `app.GetFiber(cfg, logger, features...)`.
*   **Then**: Go structural typing satisfies `app.Feature`, mounts the feature's route groups under `/api`, and wires optional MCP interfaces (`PrincipalResolver`, `SetMCPServer`) if implemented.

## Technical Plan (Architecture)

### Code Entrypoints

*   HTTP envelope, helpers, error handler, cursor pagination: `internal/platform/httpx/` (`response.go`, `errors.go`, `pagination.go`)
*   Transport-agnostic domain error kinds: `internal/platform/errx/errx.go`
*   Fiber server, middleware, CORS, health, feature mounting: `internal/app/fiber.go`, `internal/app/feature.go`
*   Frontend typed API client and unwrappers: `ui/app/shared/api/client.ts`

### Data Models and Envelopes

#### Go HTTP Envelope (`internal/platform/httpx/response.go`)

```go
type Envelope[T any] struct {
	Data  T             `json:"data,omitempty"`
	Meta  *Meta         `json:"meta,omitempty"`
	Error *ErrorPayload `json:"error,omitempty"`
}

type Meta struct {
	NextCursor string `json:"nextCursor,omitempty"`
	HasMore    bool   `json:"hasMore"`
	Limit      int    `json:"limit"`
	Total      *int   `json:"total,omitempty"`
}

type ErrorPayload struct {
	Code      string       `json:"code"`
	Message   string       `json:"message"`
	RequestID string       `json:"requestId,omitempty"`
	Details   []FieldError `json:"details,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}
```

*   `Envelope[T].MarshalJSON` emits mutually exclusive JSON shapes:
    *   When `Error != nil`: `{ "error": { ... } }` (omits `data` and `meta`).
    *   When `Error == nil`: `{ "data": ..., "meta": ... }` (`meta` omitted when `nil`).
*   `httpx.List` normalizes a `nil` slice to `[]T{}` so list `data` always serializes as `[]`.

#### TypeScript Client Shapes (`ui/app/shared/api/client.ts`)

```ts
export interface ApiMeta {
  nextCursor?: string;
  hasMore?: boolean;
  limit?: number;
  total?: number;
}

export interface FieldError {
  field: string;
  code: string;
  message: string;
}

export interface ApiErrorPayload {
  code?: string;
  message?: string;
  requestId?: string;
  details?: Partial<FieldError>[];
}

export interface ApiEnvelope<T> {
  data?: T;
  meta?: ApiMeta | null;
  error?: ApiErrorPayload | null;
}
```

#### Keyset Cursor Shape (`internal/platform/httpx/pagination.go`)

```go
const (
	DefaultLimit = 20
	MaxLimit     = 100
)

type PageRequest struct {
	Cursor string `query:"cursor"`
	Limit  int    `query:"limit"`
}

type Cursor struct {
	CreatedAt time.Time `json:"t"`
	ID        string    `json:"id"`
}
```

*   `EncodeCursor(createdAt time.Time, id string) string` converts `createdAt` to UTC, marshals `Cursor`, and encodes it with `base64.RawURLEncoding`.
*   `DecodeCursor(raw string) (Cursor, error)` decodes `base64.RawURLEncoding`, unmarshals JSON, and requires non-empty `ID` and non-zero `CreatedAt`.
*   Filter, sort, and query hash binding is not implemented on `httpx.Cursor`.

#### Payload Conventions

| Aspect | Rule | Example |
| :--- | :--- | :--- |
| JSON field | camelCase | `fullName`, `baptismDate`, `stationId` |
| ID | UUID v7 string | `"0193a4c2-7b1e-7c3a-9f00-..."` |
| Timestamp | RFC 3339, UTC (`Z`) | `"createdAt": "2026-11-19T04:21:00Z"` |
| Date-only | `YYYY-MM-DD`, no TZ | `"birthDate": "1990-05-12"` |
| Enum | lowercase string (snake if multi-word) | `"status": "active"`, `"sacrament": "first_communion"` |
| Relation | `<entity>Id` (+ optional read-only embedded object) | `"stationId": "..."` |
| Empty | omit optional fields (`omitempty`), avoid `null` | -- |

### APIs and Interfaces

#### Standard Endpoint Patterns

| Operation | Method and Path | Body | Success |
| :--- | :--- | :--- | :--- |
| Health | `GET /api/health` | -- | 200 `{ data: { status: "ok" } }` |
| Search / list | `POST /api/<resource>/search` | `SearchRequest` | 200 `{ data: T[], meta }` |
| Get | `GET /api/<resource>/{id}` | -- | 200 `{ data: T }` |
| Create | `POST /api/<resource>` | `Create<T>Request` | 201 `{ data: T }` |
| Update (partial) | `PATCH /api/<resource>/{id}` | `Update<T>Request` | 200 `{ data: T }` |
| Delete | `DELETE /api/<resource>/{id}` | -- | 204 (no body) |

*   No `.Put(...)` route handlers exist in `internal/`. `PATCH` performs partial updates via pointer fields.
*   CORS middleware in `internal/app/fiber.go` includes `fiber.MethodPut` in `AllowMethods` (`GET`, `POST`, `PATCH`, `PUT`, `DELETE`, `OPTIONS`) alongside `AllowHeaders` (`Authorization`, `Content-Type`, `X-Paroki-Id`, `X-Keuskupan-Id`, `X-Client-Mode`).

#### Success and Failure Response Examples

```json
// Single resource (200 / 201)
{ "data": { "id": "0193a4c2-...", "fullName": "Yohanes", "createdAt": "2026-11-19T04:21:00Z" } }

// List / search (200)
{
  "data": [ { "id": "..." }, { "id": "..." } ],
  "meta": {
    "nextCursor": "eyJ0IjoiMjAyNi0xMS0xOVQwNDoyMTowMFoiLCJpZCI6Ii4uLiJ9",
    "hasMore": true,
    "limit": 20
  }
}

// Failure (422)
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "One or more fields failed validation.",
    "requestId": "0193a4c2-...",
    "details": [
      { "field": "birthDate", "code": "REQUIRED", "message": "failed required validation" },
      { "field": "address.city", "code": "MAX", "message": "failed max=100 validation" }
    ]
  }
}
```

#### Search Request Shape

```json
{
  "q": "yohanes",
  "filter": { "status": "active", "stationId": ["0193...", "0194..."] },
  "sort": "-createdAt",
  "cursor": "eyJ0...",
  "limit": 20
}
```

| Field | Rule |
| :--- | :--- |
| `q` | Optional free-text search (searchable fields defined per resource). |
| `filter` | Optional typed object per resource. Scalar value = equality, array = `IN`. Keys in camelCase. |
| `sort` | Optional, 1 field, `-` prefix = desc. Whitelisted per resource. Default `-createdAt`. |
| `cursor` | Optional opaque base64url string from previous `meta.nextCursor`. Empty = first page. |
| `limit` | Optional, default `20` (`DefaultLimit`), max `100` (`MaxLimit`). Out of range returns `422 VALIDATION_ERROR`. |

#### Go Response Helpers (`internal/platform/httpx/response.go`)

*   `httpx.OK[T](c fiber.Ctx, data T) error` -> `200`
*   `httpx.Created[T](c fiber.Ctx, data T) error` -> `201`
*   `httpx.List[T](c fiber.Ctx, items []T, meta Meta) error` -> `200`
*   `httpx.NoContent(c fiber.Ctx) error` -> `204`

#### Feature Registration Contract (`internal/app/feature.go`)

```go
type Feature interface {
	Register(api fiber.Router) // receives /api group; feature may mount >= 1 prefix via api.Group(...)
}
```

*   Defined on the consumer side (`internal/app`). Features must not import `internal/app`; Go structural typing verifies satisfaction at `app.GetFiber(cfg, logger, features...)`.
*   `app.GetFiber` also inspects optional structural interfaces on passed features: `PrincipalResolver() mcpx.PrincipalResolver` and `SetMCPServer(*mcp.Server)`.

#### Frontend Client and TanStack Query (`ui/app/shared/api/client.ts`)

*   `api`: `openapi-fetch` client configured with `baseUrl: "/api"` and `resolveApiUrl` for Tauri remote server URLs.
*   Request middleware injects `X-Keuskupan-Id`, `X-Paroki-Id`, and (in Tauri) `X-Client-Mode: native` + `Authorization: Bearer <token>`.
*   Helpers: `unwrap<T>(promise, featureErrors?)`, `unwrapMeta<T>(promise, featureErrors?)`, `unwrapVoid(promise, featureErrors?)`. On error, throws `ApiError(status, code, message, requestId, details)`.

```ts
useInfiniteQuery({
  queryKey: keys.search(body),
  queryFn: ({ pageParam }) =>
    unwrapMeta(api.POST("/parishioners/search", { body: { ...body, cursor: pageParam } })),
  initialPageParam: undefined as string | undefined,
  getNextPageParam: (last) => (last.meta.hasMore ? last.meta.nextCursor : undefined),
});
```

### Behavior, Invariants, and Side Effects

*   **Server-managed fields:** `id`, `createdAt`, `updatedAt`, register/auto numbers, and derived fields are read-only. Request DTOs are separate from response DTOs; feature handlers use `json.Decoder` with `DisallowUnknownFields()` so unknown or read-only fields fail with `400 BAD_REQUEST`.
*   **Middleware pipeline (`internal/app/fiber.go`):** `requestid.New()` -> `recover.New()` -> `cors.New(...)` -> `sentryMiddleware` -> structured `slog` request logger.
*   **Timeouts and body limit:** `ReadTimeout: 10s`, `WriteTimeout: 0` (to avoid terminating SSE streams), `IdleTimeout: 60s`, `BodyLimit: 25 MiB`, `TrustProxy: true` (private and loopback).
*   **Logging side effects in `httpx.ErrorHandler`:** Logs `request_id`, `method`, `path`, `status`, `code`, and `err` via `logger.ErrorContext` for `status >= 500` and `logger.WarnContext` for `400 <= status < 500`.

### Errors and Edge Cases

#### Domain Error Mapping (`internal/platform/errx/errx.go` -> `internal/platform/httpx/errors.go`)

`domain/` packages must not import `net/http` or `httpx`; they construct `*errx.Error` sentinels mapped by `httpx.ErrorHandler` via `statusForKind`:

| `errx.Kind` | HTTP Status | Default `error.code` | Constructor in `errx` |
| :--- | :--- | :--- | :--- |
| `KindInvalid` | `400` | `BAD_REQUEST` | `errx.Invalid(code, msg)` |
| `KindUnauthorized` | `401` | `UNAUTHORIZED` | `errx.Unauthorized(code, msg)` |
| `KindForbidden` | `403` | `FORBIDDEN` | `errx.Forbidden(code, msg)` |
| `KindNotFound` | `404` | `NOT_FOUND` | `errx.NotFound(code, msg)` |
| `KindConflict` | `409` | `CONFLICT` | `errx.Conflict(code, msg)` |
| `KindGone` | `410` | `GONE` | `errx.Gone(code, msg)` |
| `KindValidation` | `422` | `VALIDATION_ERROR` | `errx.ValidationError(details...)` |
| `KindRateLimited` | `429` | `RATE_LIMITED` | `errx.RateLimited(code, msg)` |
| `KindUnavailable` | `503` | `SERVICE_UNAVAILABLE` | `errx.Unavailable(code, msg)` |
| `KindInternal` | `500` | `INTERNAL_ERROR` | `errx.Internal(code, msg, cause)` |

#### Additional Error Rules

*   `error.requestId` is populated from `requestid.FromContext(c)` (`omitempty` when absent).
*   `error.code` is a stable `SCREAMING_SNAKE_CASE` API contract; UI maps `code` to localized messages in `features/<feature>/api/errors.ts`.
*   Any `5xx` error (`*httpx.AppError` with `Status >= 500`, `errx.KindInternal`, `*fiber.Error` with `Code >= 500`, or unknown error) returns `code: "INTERNAL_ERROR"` and `"An unexpected internal error occurred."` without leaking internal errors or stack traces.
*   `validator.ValidationErrors` maps to `422 VALIDATION_ERROR` with `FieldError{ Field: lowerFirstRune(fe.Field()), Code: toUpperSnake(fe.Tag()), Message: "failed <tag>[=<param>] validation" }`.
*   Invalid pagination cursor (malformed base64url, invalid JSON, empty `id`, or zero `t`) returns `400 INVALID_CURSOR`.
*   `ParsePageRequest`: non-integer `limit` returns `422 VALIDATION_ERROR` (`code: "INVALID"`); `limit < 0 || limit > 100` returns `422 VALIDATION_ERROR` (`code: "RANGE"`).

### Locked Design Decisions (D1-D10)

| # | Decision |
| :--- | :--- |
| D1 | Envelope `{ data, meta, error }`, mutually exclusive via `MarshalJSON`: success = `{ data, meta? }`, failure = `{ error }`. |
| D2 | `error = { code, message, requestId?, details? }` (`httpx.ErrorPayload`). `code` is stable `SCREAMING_SNAKE_CASE`; `message` is English developer fallback; `requestId` is populated from Fiber `requestid`. |
| D3 | `details` (validation errors, 422) = `[{ field, code, message }]`. |
| D4 | Feature sentinel errors use transport-agnostic `errx.Error` (`Kind`, `Code`, `Message`, `Details`, `Cause`) in `domain/errors.go`; `httpx.ErrorHandler` maps all 10 `errx.Kind` values to HTTP statuses. |
| D5 | JSON fields camelCase, IDs UUID v7 string, timestamps RFC 3339 UTC, date-only `YYYY-MM-DD`, enums lowercase string. |
| D6 | Pagination uses opaque base64url keyset cursor `{ t, id }` (`httpx.Cursor`). `Meta` carries `{ nextCursor?, hasMore, limit, total? }` (`total` optional, `omitempty`). |
| D7 | All paginated lists use `POST /api/<resource>/search` with a typed request body. |
| D8 | Mutations use `POST` (`201` create or `200` idempotent action), `PATCH` (`200` partial update), and `DELETE` (`204` no body). No `.Put(...)` route handlers exist (CORS `AllowMethods` retains `PUT`). |
| D9 | Server-managed fields are read-only; request DTOs are separate from response DTOs; unknown fields fail with `400 BAD_REQUEST`. |
| D10 | Path prefixes are owned by each feature via `app.Feature` (`Register(api fiber.Router)`). |

## Alternatives Considered

### Alternative A: GET Query Parameters for Paginated Search and Filtering

*   **Pros**: Cacheable by HTTP intermediaries and directly bookmarkable in browser URLs.
*   **Cons**: Nested filter objects and array `IN` filters require brittle query-string encoding, risk hitting URL length limits, and weaken OpenAPI/TypeScript type generation.
*   **Reason for Rejection**: Rejected by author: `POST /api/<resource>/search` with a typed JSON body provides clean schema generation in Swaggo v2 and `openapi-fetch` and handles complex filter arrays cleanly.

### Alternative B: Offset-Based Pagination (`page` / `offset`)

*   **Pros**: Allows direct jumps to arbitrary page numbers and requires no cursor encoding.
*   **Cons**: Suffers from duplicate or skipped rows when concurrent writes occur and degrades linearly on large parish datasets.
*   **Reason for Rejection**: Rejected by author: keyset cursor pagination (`{ t, id }`) provides stable ordering and O(log n) indexed scans with UUIDv7 timestamps.

### Alternative C: Returning `net/http` or `*fiber.Error` Directly from Domain Packages

*   **Pros**: Removes one error-mapping layer between domain services and HTTP handlers.
*   **Cons**: Couples domain logic to Fiber and HTTP status codes, making MCP tools and background schedulers depend on HTTP abstractions.
*   **Reason for Rejection**: Rejected by author: transport-agnostic `*errx.Error` sentinels keep `domain/` and `service/` packages reusable across HTTP, MCP, and background workers.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security & Privacy**: All `5xx` errors are redacted to `INTERNAL_ERROR` with a generic message to prevent leaking stack traces, SQL errors, or internal host details. Request decoding enforces `DisallowUnknownFields()` to block mass-assignment of server-managed fields.
*   **Performance & Latency**: `WriteTimeout: 0` prevents premature termination of Server-Sent Events (SSE) streams; `ReadTimeout: 10s`, `IdleTimeout: 60s`, and `BodyLimit: 25 MiB` bound resource usage per request. Keyset pagination caps page size at `MaxLimit = 100`.
*   **Rollout & Rollback**: All API contract changes regenerate `api/swagger.json` and `ui/app/shared/api/schema.d.ts` via `mise run api`, keeping frontend and backend types synchronized at compile time.

--------------------------------------------------------------------------------

### Additional Resources

*   [Domus EGM Overview](../../EGM.md)
*   [Design Sitemap](./SITEMAP.md)
*   [Global Conventions](./conventions.md)
*   [Tauri v2 Native Client](./tauri.md)

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Target Files to Create/Modify

#### 1. `internal/platform/httpx/response.go` (Implemented)

*   **Type / Scope**: Go Platform HTTP Envelope Module
*   **Proposed Changes**: Implements `Envelope[T]`, `Meta`, `ErrorPayload`, `FieldError`, mutually exclusive `MarshalJSON`, and response helpers (`OK`, `Created`, `List` with nil-slice normalization, `NoContent`).

#### 2. `internal/platform/httpx/errors.go` (Implemented)

*   **Type / Scope**: Go Platform HTTP Error Handler
*   **Proposed Changes**: Implements `httpx.ErrorHandler`, `statusForKind` mapping all 10 `errx.Kind` values, `validator.ValidationErrors` conversion, `*httpx.AppError` / `*fiber.Error` handling, `5xx` redaction, and structured `slog` logging.

#### 3. `internal/platform/httpx/pagination.go` (Implemented)

*   **Type / Scope**: Go Platform Pagination Module
*   **Proposed Changes**: Implements `DefaultLimit`, `MaxLimit`, `PageRequest`, `Cursor`, `EncodeCursor`, `DecodeCursor`, and `ParsePageRequest` with `400 INVALID_CURSOR` and `422 VALIDATION_ERROR` handling.

#### 4. `internal/platform/errx/errx.go` (Implemented)

*   **Type / Scope**: Go Transport-Agnostic Error Package
*   **Proposed Changes**: Defines the 10 `errx.Kind` enums, `errx.Error`, and constructors (`Invalid`, `Unauthorized`, `Forbidden`, `NotFound`, `Conflict`, `Gone`, `ValidationError`, `RateLimited`, `Unavailable`, `Internal`).

#### 5. `internal/app/fiber.go` and `internal/app/feature.go` (Implemented)

*   **Type / Scope**: Go Application Server and Feature Contract
*   **Proposed Changes**: Defines `app.Feature`, configures Fiber v3 server timeouts/body limit/proxy trust, wires middleware pipeline (`requestid`, `recover`, `cors`, `sentryMiddleware`, `slog`), and mounts feature routes under `/api` alongside optional MCP interfaces.

#### 6. `ui/app/shared/api/client.ts` (Implemented)

*   **Type / Scope**: TypeScript Shared API Client
*   **Proposed Changes**: Configures `openapi-fetch` client with `baseUrl: "/api"`, Tauri `resolveApiUrl`, tenant/auth header middleware, `ApiError`, and `unwrap` / `unwrapMeta` / `unwrapVoid` helpers.

### Verification Plan

*   **Compilation/Build**: `mise run api` (regenerates `api/swagger.json` and `ui/app/shared/api/schema.d.ts`) and `go build ./...`.
*   **Unit Tests**: `go test ./internal/platform/httpx/... ./internal/platform/errx/... ./internal/app/...`.
*   **E2E/Integration**: Verify `httpx.Envelope[T]` serialization, `httpx.ErrorHandler` mapping across all 10 `errx.Kind` statuses and `5xx` redaction, cursor round-trip encoding/decoding, and frontend `unwrap*` / `useInfiniteQuery` integration.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM*
