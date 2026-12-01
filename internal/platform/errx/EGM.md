# errx

## Overview
Defines transport-agnostic domain errors (`Error` and `Kind`) so service and domain packages can classify failures without depending on HTTP, Fiber, or MCP packages.

## Interface
- `[errx.go:Kind]` - Enum classifying domain errors (`KindInternal`, `KindInvalid`, `KindUnauthorized`, `KindForbidden`, `KindNotFound`, `KindConflict`, `KindGone`, `KindValidation`, `KindRateLimited`, `KindUnavailable`).
- `[errx.go:FieldError]` - Struct holding `Field`, `Code`, and `Message` for field-level validation failures.
- `[errx.go:Error]` - Domain error struct implementing `error` and `Unwrap()` with `Kind`, `Code`, `Message`, `Details`, and `Cause`.
- `[errx.go:New]` - Constructs an `*Error` with explicit `Kind`, `code`, and `message`.
- `[errx.go:Invalid]`, `[errx.go:Unauthorized]`, `[errx.go:Forbidden]`, `[errx.go:NotFound]`, `[errx.go:Conflict]`, `[errx.go:Gone]`, `[errx.go:RateLimited]`, `[errx.go:Unavailable]` - Kind-specific constructors.
- `[errx.go:ValidationError]` - Constructs a `KindValidation` error with code `"VALIDATION_ERROR"` and variadic `FieldError` details.
- `[errx.go:Internal]` - Constructs a `KindInternal` error wrapping an underlying `cause`.

## Invariants
- `[errx.go:Error.Error]` - Falls back in order: `Message` -> `Code` -> `Cause.Error()` -> `"internal error"`.
- `[errx.go:Error.Unwrap]` - Returns `Cause` to support `errors.Is` and `errors.As`.

## Side Effects
- None

## Verification
- Run: `go test ./internal/platform/errx`
