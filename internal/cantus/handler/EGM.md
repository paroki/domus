# Cantus Handler

## Overview
Exposes Fiber v3 HTTP endpoints under `/cantus` for searching, viewing, creating, updating, soft-deleting, and uploading media for the global cantus catalog.

## Interface
- `[handler.go:Handler]`, `[handler.go:New]`: HTTP handler struct and constructor wrapping `*service.Service`.
- `[handler.go:Handler.Register]`: Mounts `/cantus` routes (`POST /search`, `POST /media/upload`, `GET /:id`, `POST /`, `PATCH /:id`, `DELETE /:id`) with `auth`, `requireAuth`, `requireRead`, and `requireWrite` middleware.
- `[handler.go:Handler.UploadMedia]`: Handles multipart form upload (`file`, optional `title`) and returns `201 Created`.
- `[handler.go:Handler.Search]`: Handles JSON search requests with keyset cursor pagination and returns `200 OK` with `httpx.Meta`.
- `[handler.go:Handler.Get]`: Fetches a single cantus entry by UUID path param.
- `[handler.go:Handler.Create]`: Creates or reactivates a cantus entry and returns `201 Created`.
- `[handler.go:Handler.Update]`: Partially updates a cantus entry by UUID path param.
- `[handler.go:Handler.Delete]`: Soft-deletes a cantus entry by UUID path param and returns `204 No Content`.

## Invariants
- `[handler.go:decodeStrictJSON]`, `[handler.go:decodeEmptyOrStrictJSON]`: Request JSON decoding disallows unknown fields, rejects trailing tokens, and runs the Fiber app `StructValidator` when configured.
- `[handler.go:UploadMedia]`: Enforces non-empty file and `domain.MaxCantusMediaBytes` limit both on multipart header size and bounded `io.LimitReader` read.
- `[handler.go:parseSearchCursorAndLimit]`, `[handler.go:computeSearchHash]`: Pagination cursors are base64url-encoded JSON containing a SHA-256 prefix hash of the normalized query and filter; mismatched query hashes return `httpx.InvalidCursor`. Limits clamp to `[1, httpx.MaxLimit]` with default `httpx.DefaultLimit`.

## Side Effects
- `[handler.go:Handler.Register]`: Registers routes on the supplied `fiber.Router`.
- `[handler.go:Handler.UploadMedia]`: Reads uploaded file bytes into memory and delegates S3 upload to `service.Service.UploadMedia`.
- `[handler.go:Handler.Create]`, `[handler.go:Handler.Update]`, `[handler.go:Handler.Delete]`: Delegates database and S3 mutations to `service.Service`.

## Verification
- Run: `go test ./internal/cantus/handler/...`
