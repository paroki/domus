# httpx

## Overview
Provides the standard Domus HTTP JSON response envelope (`{ data, meta, error }`), keyset cursor pagination helpers, structured `AppError` constructors, and a centralized Fiber v3 `ErrorHandler` that maps `AppError`, `errx.Error`, validator errors, and `fiber.Error`.

## Interface
- `[response.go:Envelope]` - Generic JSON envelope (`Data`, `Meta`, `Error`) with custom `MarshalJSON` keeping `error` and `data`/`meta` mutually exclusive.
- `[response.go:Meta]`, `[response.go:ErrorPayload]`, `[response.go:FieldError]` - Response metadata and error payload DTOs.
- `[response.go:OK]`, `[response.go:Created]`, `[response.go:List]`, `[response.go:NoContent]` - Fiber response writers for 200, 201, paginated 200, and 204 responses.
- `[pagination.go:DefaultLimit]`, `[pagination.go:MaxLimit]` - Pagination bounds (`20`, `100`).
- `[pagination.go:PageRequest]`, `[pagination.go:Cursor]` - Query binding struct and `(CreatedAt, ID)` keyset cursor payload.
- `[pagination.go:ParsePageRequest]`, `[pagination.go:EncodeCursor]`, `[pagination.go:DecodeCursor]` - Cursor pagination query parsing and URL-safe base64 encoding/decoding.
- `[errors.go:ErrBadRequest]`, `[errors.go:ErrInvalidCursor]`, `[errors.go:ErrUnauthorized]`, `[errors.go:ErrForbidden]`, `[errors.go:ErrNotFound]`, `[errors.go:ErrConflict]`, `[errors.go:ErrGone]`, `[errors.go:ErrValidation]`, `[errors.go:ErrRateLimited]`, `[errors.go:ErrInternal]` - Sentinel errors for `errors.Is` matching.
- `[errors.go:AppError]` - Structured HTTP error implementing `error` and `Unwrap()`.
- `[errors.go:NewError]`, `[errors.go:BadRequest]`, `[errors.go:InvalidCursor]`, `[errors.go:Unauthorized]`, `[errors.go:Forbidden]`, `[errors.go:NotFound]`, `[errors.go:Conflict]`, `[errors.go:Gone]`, `[errors.go:ValidationError]`, `[errors.go:RateLimited]`, `[errors.go:InternalError]` - `AppError` constructors.
- `[errors.go:ErrorStatus]` - Maps any error to its HTTP status code using `ErrorHandler` rules.
- `[errors.go:ErrorHandler]` - Fiber v3 error handler formatting errors into `Envelope[any]` with `requestId` and structured `slog` logging.

## Invariants
- `[response.go:Envelope.MarshalJSON]` - Serializes only `error` when `Error != nil`, and only `data` (plus optional `meta`) otherwise.
- `[response.go:List]` - Coerces a `nil` slice to `[]T{}` so JSON `data` is never `null`.
- `[pagination.go:ParsePageRequest]` - Defaults `Limit == 0` to `DefaultLimit` (20) and rejects `Limit < 0 || Limit > MaxLimit` (100) with 422 `ValidationError`.
- `[pagination.go:DecodeCursor]` - Rejects invalid base64, invalid JSON, empty `ID`, or zero `CreatedAt` with 400 `InvalidCursor`.
- `[errors.go:ErrorHandler]` - Masks all 5xx and `errx.KindInternal` responses as `"INTERNAL_ERROR"` with a generic message to avoid leaking internal error details.

## Side Effects
- `[errors.go:ErrorHandler]` - Logs 5xx errors via `logger.ErrorContext` and 4xx errors via `logger.WarnContext`, and writes the HTTP JSON error response to `fiber.Ctx`.
- `[response.go:OK]`, `[response.go:Created]`, `[response.go:List]`, `[response.go:NoContent]` - Writes HTTP status and JSON/empty body to `fiber.Ctx`.

## Verification
- Run: `go test ./internal/platform/httpx`
