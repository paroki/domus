# Klerus Handler

## Overview
Exposes Fiber v3 HTTP endpoints under `/klerus` for searching, viewing, creating, updating, and deleting clergy profiles and their diocesan/deanery/parish assignments.

## Interface
- `[handler.go:Handler]`, `[handler.go:New]`: HTTP handler struct and constructor wrapping `*service.Service`.
- `[handler.go:Handler.Register]`: Mounts `/klerus` routes (`POST /search`, `POST /penugasan/search`, `GET /:id`, `POST ""`, `PATCH /:id`, `DELETE /:id`, `POST /:id/penugasan`, `PATCH /:id/penugasan/:penugasanId`, `DELETE /:id/penugasan/:penugasanId`) behind `auth`, `requireAuth`, and `requireRead` (on read routes).
- `[handler.go:Handler.SearchKlerus]`, `[handler.go:Handler.GetKlerus]`, `[handler.go:Handler.CreateKlerus]`, `[handler.go:Handler.UpdateKlerus]`, `[handler.go:Handler.DeleteKlerus]`: Clergy profile CRUD and cursor-paginated search endpoints.
- `[handler.go:Handler.SearchPenugasan]`, `[handler.go:Handler.CreatePenugasan]`, `[handler.go:Handler.UpdatePenugasan]`, `[handler.go:Handler.DeletePenugasan]`: Assignment CRUD and cursor-paginated search endpoints.

## Invariants
- `[handler.go:decodeStrictJSON]`, `[handler.go:decodeEmptyOrStrictJSON]`, `[handler.go:decodeStrictBytes]`: Rejects unknown JSON fields and trailing tokens; mutation endpoints require a non-empty JSON body.
- `[handler.go:parseCursorAndLimit]`: Decodes `httpx.DecodeCursor` into `(CreatedAt, UUID)` and clamps `limit` to `[1, httpx.MaxLimit]` (default `httpx.DefaultLimit`).
- `[handler.go:principalFromCtx]`: Write handlers extract `authx.Principal` via `authx.FromContext` and return `401 Unauthorized` if missing or `uuid.Nil`.

## Side Effects
- `[handler.go:Handler.Register]`: Registers routes on the supplied `fiber.Router`.
- `[handler.go:Handler.CreateKlerus]`, `[handler.go:Handler.UpdateKlerus]`, `[handler.go:Handler.DeleteKlerus]`, `[handler.go:Handler.CreatePenugasan]`, `[handler.go:Handler.UpdatePenugasan]`, `[handler.go:Handler.DeletePenugasan]`: Delegates database mutations and reference leader syncs to `service.Service`.

## Verification
- Run: `go test ./internal/klerus/handler/...`
