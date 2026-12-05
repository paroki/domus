# Event Handler

## Overview
Exposes Fiber v3 HTTP endpoints under `/events` for tenant-scoped event search, CRUD, media upload, RFC 5545 `.ics` export, and attendee RSVP management.

## Interface
- `[handler.go:Handler]`, `[handler.go:New]`: HTTP handler struct and constructor backed by `*service.Service`.
- `[handler.go:Handler.Register]`: Mounts `/events` routes (`POST /search`, `POST /media/upload`, `GET /:id/ics`, `GET /:id`, `POST ""`, `POST /:id/extend`, `PATCH /:id`, `DELETE /:id`, `POST /:id/rsvp`, `DELETE /:id/rsvp`, `GET /:id/rsvps/summary`, `POST /:id/rsvps/search`) behind `authMW`, `requireAuth`, `requireTenant`, and `requireEventRead` (on read routes).
- `[event.go:Handler.SearchEvents]`, `[event.go:Handler.GetEvent]`, `[event.go:Handler.CreateEvent]`, `[event.go:Handler.ExtendEventSeries]`, `[event.go:Handler.UpdateEvent]`, `[event.go:Handler.DeleteEvent]`: Event search, lifecycle, and `POST /api/events/:id/extend` (`201 Created`) series extension endpoints.
- `[event.go:Handler.UploadMedia]`: Multipart media/document upload endpoint returning `201 Created`.
- `[event.go:Handler.GetEventICS]`: Streams an RFC 5545 `text/calendar` `.ics` download for a single visible event.
- `[rsvp.go:Handler.UpsertEventRSVP]`, `[rsvp.go:Handler.DeleteEventRSVP]`, `[rsvp.go:Handler.GetEventRSVPSummary]`, `[rsvp.go:Handler.SearchEventRSVPs]`: Attendee RSVP write, summary, and paginated roster endpoints.

## Invariants
- `[handler.go:decodeStrictJSON]`, `[handler.go:decodeEmptyOrStrictJSON]`: Rejects unknown JSON fields and trailing tokens, then validates via Fiber `StructValidator` if configured.
- `[handler.go:parseCursorAndLimit]`: Decodes `httpx.DecodeCursor` into `(time.Time, uuid.UUID)` and clamps `limit` to `[1, httpx.MaxLimit]` (default `httpx.DefaultLimit`).
- `[event.go:Handler.SearchEvents]`, `[rsvp.go:Handler.SearchEventRSVPs]`: Encodes `nextCursor` using `(last.StartAt, last.ID)` for events and `(last.CreatedAt, last.ID)` for RSVPs.
- `[event.go:Handler.UpdateEvent]`: Falls back to `?applyTo=` query parameter when `req.ApplyTo` is empty in the JSON body.
- `[event.go:Handler.UploadMedia]`: Rejects empty files and files exceeding `domain.MaxEventMediaBytes` (20 MiB) using both header size and `io.LimitReader`.

## Side Effects
- `[handler.go:Handler.Register]`: Registers routes on the supplied `fiber.Router`.
- `[event.go:Handler.GetEventICS]`: Sets `Content-Type: text/calendar; charset=utf-8` and `Content-Disposition: attachment; filename="event-<id>.ics"` headers.
- `[event.go:Handler.UploadMedia]`, `[event.go:Handler.CreateEvent]`, `[event.go:Handler.ExtendEventSeries]`, `[event.go:Handler.UpdateEvent]`, `[event.go:Handler.DeleteEvent]`, `[rsvp.go:Handler.UpsertEventRSVP]`, `[rsvp.go:Handler.DeleteEventRSVP]`: Delegates persistence, S3 uploads, and notification side effects to `service.Service`.

## Verification
- Run: `go test ./internal/event/handler/...`
