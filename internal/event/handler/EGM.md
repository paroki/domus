# Event Handler

## Overview
Exposes Fiber v3 HTTP endpoints under `/events` (authenticated) and `/public/events/:shareToken` (anonymous/hybrid) for tenant-scoped event search, CRUD, media upload, RFC 5545 `.ics` export, RSVP management, QR check-in, and public guest registration.

## Interface
- `[handler.go:Handler]`, `[handler.go:New]`: HTTP handler struct and constructor backed by `*service.Service`.
- `[handler.go:Handler.Register]`: Mounts `/events` routes (`POST /search`, `POST /media/upload`, `GET /:id/ics`, `GET /:id`, `POST ""`, `POST /:id/extend`, `PATCH /:id`, `DELETE /:id`, `POST /:id/rsvp`, `DELETE /:id/rsvp`, `GET /:id/rsvps/summary`, `POST /:id/rsvps/search`, `GET /:id/ticket`, `POST /:id/guests/search`, `POST /:id/guests/:guestId/approve`, `POST /:id/guests/:guestId/reject`, `POST /:id/guests/walk-in`, `POST /:id/checkins/scan`, `GET /:id/checkins/summary`, `POST /:id/checkins/search`, `GET /:id/checkins/export.csv`, `GET /:id/venue-qr`, `POST /:id/venue-qr/rotate`) behind `authMW`, `requireAuth`, `requireTenant`, and `requireEventRead` (on read routes), plus `/public/events/:shareToken` (`GET ""`, `POST /register`, `GET /status/:statusToken`, `POST /self-checkin`) behind `stripTenantHeaders` and `authMW`.
- `[event.go:Handler.SearchEvents]`, `[event.go:Handler.GetEvent]`, `[event.go:Handler.CreateEvent]`, `[event.go:Handler.ExtendEventSeries]`, `[event.go:Handler.UpdateEvent]`, `[event.go:Handler.DeleteEvent]`: Event search, lifecycle, and `POST /api/events/:id/extend` (`201 Created`) series extension endpoints.
- `[event.go:Handler.UploadMedia]`: Multipart media/document upload endpoint returning `201 Created`.
- `[event.go:Handler.GetEventICS]`: Streams an RFC 5545 `text/calendar` `.ics` download for a single visible event.
- `[rsvp.go:Handler.UpsertEventRSVP]`, `[rsvp.go:Handler.DeleteEventRSVP]`, `[rsvp.go:Handler.GetEventRSVPSummary]`, `[rsvp.go:Handler.SearchEventRSVPs]`: Attendee RSVP write, summary, and paginated roster endpoints.
- `[checkin.go:Handler.GetEventTicket]`, `[checkin.go:Handler.SearchEventGuests]`, `[checkin.go:Handler.ApproveEventGuest]`, `[checkin.go:Handler.RejectEventGuest]`, `[checkin.go:Handler.WalkInEventCheckin]`, `[checkin.go:Handler.ScanEventCheckin]`, `[checkin.go:Handler.GetEventCheckinSummary]`, `[checkin.go:Handler.SearchEventCheckins]`, `[checkin.go:Handler.ExportEventCheckinsCSV]`, `[checkin.go:Handler.GetEventVenueQR]`, `[checkin.go:Handler.RotateEventVenueQR]`: Ticket, guest moderation, walk-in, QR scan, check-in roster/summary, CSV export (`escapeCSVCell`), and venue QR endpoints.
- `[public_handler.go:Handler.GetPublicEvent]`, `[public_handler.go:Handler.RegisterPublicGuest]`, `[public_handler.go:Handler.GetPublicGuestStatus]`, `[public_handler.go:Handler.SelfCheckinPublicEvent]`: Public/hybrid event info, rate-limited guest registration (`registerLimiter`), status lookup, and failure-throttled (`selfCheckinLimiter`) self-check-in endpoints.

## Invariants
- `[handler.go:decodeStrictJSON]`, `[handler.go:decodeEmptyOrStrictJSON]`: Rejects unknown JSON fields and trailing tokens, then validates via Fiber `StructValidator` if configured.
- `[handler.go:parseCursorAndLimit]`: Decodes `httpx.DecodeCursor` into `(time.Time, uuid.UUID)` and clamps `limit` to `[1, httpx.MaxLimit]` (default `httpx.DefaultLimit`).
- `[event.go:Handler.SearchEvents]`, `[rsvp.go:Handler.SearchEventRSVPs]`: Encodes `nextCursor` using `(last.StartAt, last.ID)` for events and `(last.CreatedAt, last.ID)` for RSVPs.
- `[event.go:Handler.UpdateEvent]`: Falls back to `?applyTo=` query parameter when `req.ApplyTo` is empty in the JSON body.
- `[event.go:Handler.UploadMedia]`: Rejects empty files and files exceeding `domain.MaxEventMediaBytes` (20 MiB) using both header size and `io.LimitReader`.
- `[public_handler.go:stripTenantHeaders]`, `[handler.go:Handler.Register]`: Strips `X-Paroki-ID` on `/public/events/:shareToken/*`, rate-limits `/register` (`60/min`), and throttles failed `/self-checkin` attempts via `selfCheckinLimiter`.
- `[checkin.go:Handler.ExportEventCheckinsCSV]`: Streams UTF-8 CSV with `escapeCSVCell` formula-injection protection.

## Side Effects
- `[handler.go:Handler.Register]`: Registers routes on the supplied `fiber.Router`.
- `[event.go:Handler.GetEventICS]`: Sets `Content-Type: text/calendar; charset=utf-8` and `Content-Disposition: attachment; filename="event-<id>.ics"` headers.
- `[event.go:Handler.UploadMedia]`, `[event.go:Handler.CreateEvent]`, `[event.go:Handler.ExtendEventSeries]`, `[event.go:Handler.UpdateEvent]`, `[event.go:Handler.DeleteEvent]`, `[rsvp.go:Handler.UpsertEventRSVP]`, `[rsvp.go:Handler.DeleteEventRSVP]`, `[checkin.go:Handler.ApproveEventGuest]`, `[checkin.go:Handler.RejectEventGuest]`, `[checkin.go:Handler.WalkInEventCheckin]`, `[checkin.go:Handler.ScanEventCheckin]`, `[checkin.go:Handler.RotateEventVenueQR]`, `[public_handler.go:Handler.RegisterPublicGuest]`, `[public_handler.go:Handler.SelfCheckinPublicEvent]`: Delegates persistence, S3 uploads, and notification side effects to `service.Service`.

## Verification
- Run: `go test ./internal/event/handler/...`
