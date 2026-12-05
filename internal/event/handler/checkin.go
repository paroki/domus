package handler

import (
	"bufio"
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/event/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

const csvExportBatchSize = 500

// GetEventTicket returns the authenticated attendee's signed check-in QR payload.
//
//	@Summary		Get my event ticket
//	@Description	Returns the caller's signed check-in QR payload and attendance status for an event with an active going RSVP.
//	@ID				getEventTicket
//	@Tags			Event
//	@Produce		json
//	@Param			id	path		string	true	"Event UUID"
//	@Success		200	{object}	httpx.Envelope[domain.EventTicketResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Router			/events/{id}/ticket [get]
func (h *Handler) GetEventTicket(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	res, err := h.service.GetMyTicket(c.Context(), p, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// SearchEventGuests searches guest registrations for an Event.
//
//	@Summary		Search event guests
//	@Description	Searches public and walk-in guest registrations for an event with cursor pagination (redacts PII for non-managers).
//	@ID				searchEventGuests
//	@Tags			Event
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Event UUID"
//	@Param			body	body		domain.GuestSearchRequest	false	"Search parameters"
//	@Success		200		{object}	httpx.Envelope[[]domain.EventGuestResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Router			/events/{id}/guests/search [post]
func (h *Handler) SearchEventGuests(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	var req domain.GuestSearchRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorT, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchGuests(c.Context(), p, id, req, cursorT, cursorID, limit)
	if err != nil {
		return err
	}
	var nextCursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nextCursor = httpx.EncodeCursor(last.CreatedAt, last.ID.String())
	}
	return httpx.List(c, items, httpx.Meta{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	})
}

// ApproveEventGuest approves a guest registration for an Event.
//
//	@Summary		Approve event guest
//	@Description	Approves a guest registration (enforcing max capacity) and dispatches a ticket status notification.
//	@ID				approveEventGuest
//	@Tags			Event
//	@Produce		json
//	@Param			id		path		string	true	"Event UUID"
//	@Param			guestId	path		string	true	"Guest UUID"
//	@Success		200		{object}	httpx.Envelope[domain.EventGuestResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Router			/events/{id}/guests/{guestId}/approve [post]
func (h *Handler) ApproveEventGuest(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	guestID, err := uuid.Parse(c.Params("guestId"))
	if err != nil {
		return httpx.BadRequest("Invalid guest ID.")
	}
	res, err := h.service.ApproveGuest(c.Context(), p, id, guestID)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// RejectEventGuest rejects a guest registration for an Event.
//
//	@Summary		Reject event guest
//	@Description	Rejects a guest registration that has not yet checked in.
//	@ID				rejectEventGuest
//	@Tags			Event
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Event UUID"
//	@Param			guestId	path		string						true	"Guest UUID"
//	@Param			body	body		domain.RejectGuestRequest	false	"Rejection reason"
//	@Success		200		{object}	httpx.Envelope[domain.EventGuestResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Router			/events/{id}/guests/{guestId}/reject [post]
func (h *Handler) RejectEventGuest(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	guestID, err := uuid.Parse(c.Params("guestId"))
	if err != nil {
		return httpx.BadRequest("Invalid guest ID.")
	}
	var req domain.RejectGuestRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.RejectGuest(c.Context(), p, id, guestID, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// WalkInEventCheckin registers and checks in a walk-in guest at the event desk.
//
//	@Summary		Walk-in guest check-in
//	@Description	Registers (or matches) an approved walk-in guest and records check-in during the open check-in window.
//	@ID				walkInEventCheckin
//	@Tags			Event
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Event UUID"
//	@Param			body	body		domain.WalkInCheckinRequest	true	"Walk-in guest payload"
//	@Success		200		{object}	httpx.Envelope[domain.WalkInCheckinResponse]
//	@Success		201		{object}	httpx.Envelope[domain.WalkInCheckinResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/events/{id}/guests/walk-in [post]
func (h *Handler) WalkInEventCheckin(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	var req domain.WalkInCheckinRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, created, err := h.service.WalkInCheckin(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	if created {
		return httpx.Created(c, res)
	}
	return httpx.OK(c, res)
}

// ScanEventCheckin checks in an attendee via signed QR payload or 6-character ticket code.
//
//	@Summary		Scan event check-in
//	@Description	Records check-in for a user or approved guest via signed QR payload or 6-character ticket code.
//	@ID				scanEventCheckin
//	@Tags			Event
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Event UUID"
//	@Param			body	body		domain.ScanCheckinRequest	true	"Scan check-in payload"
//	@Success		200		{object}	httpx.Envelope[domain.ScanCheckinResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/events/{id}/checkins/scan [post]
func (h *Handler) ScanEventCheckin(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	var req domain.ScanCheckinRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.ScanCheckin(c.Context(), p, id, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// GetEventCheckinSummary returns live capacity and attendance counts for an Event.
//
//	@Summary		Get event check-in summary
//	@Description	Returns committed count, checked-in count, remaining capacity slots, and pending guest count.
//	@ID				getEventCheckinSummary
//	@Tags			Event
//	@Produce		json
//	@Param			id	path		string	true	"Event UUID"
//	@Success		200	{object}	httpx.Envelope[domain.CheckinSummaryResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/events/{id}/checkins/summary [get]
func (h *Handler) GetEventCheckinSummary(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	res, err := h.service.GetCheckinSummary(c.Context(), p, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// SearchEventCheckins searches check-in attendance records for an Event.
//
//	@Summary		Search event check-ins
//	@Description	Searches check-in attendance records for an event with cursor pagination (redacts PII for non-managers).
//	@ID				searchEventCheckins
//	@Tags			Event
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Event UUID"
//	@Param			body	body		domain.CheckinSearchRequest	false	"Search parameters"
//	@Success		200		{object}	httpx.Envelope[[]domain.EventCheckinResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Router			/events/{id}/checkins/search [post]
func (h *Handler) SearchEventCheckins(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	var req domain.CheckinSearchRequest
	if err := decodeEmptyOrStrictJSON(c, &req); err != nil {
		return err
	}
	cursorT, cursorID, limit, err := parseCursorAndLimit(req.Cursor, req.Limit)
	if err != nil {
		return err
	}
	items, hasMore, err := h.service.SearchCheckins(c.Context(), p, id, req, cursorT, cursorID, limit)
	if err != nil {
		return err
	}
	var nextCursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nextCursor = httpx.EncodeCursor(last.CheckedInAt, last.ID.String())
	}
	return httpx.List(c, items, httpx.Meta{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	})
}

// ExportEventCheckinsCSV streams check-in attendance records as a CSV file.
//
//	@Summary		Export event check-ins CSV
//	@Description	Streams all check-in attendance records for an event as CSV with parish timezone timestamps (managers only).
//	@ID				exportEventCheckinsCSV
//	@Tags			Event
//	@Produce		text/csv
//	@Param			id	path		string	true	"Event UUID"
//	@Success		200	{file}		file
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/events/{id}/checkins/export.csv [get]
func (h *Handler) ExportEventCheckinsCSV(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	loc, err := h.service.PrepareCheckinExport(c.Context(), p, id)
	if err != nil {
		return err
	}

	c.Set("Content-Type", "text/csv; charset=utf-8")
	c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="event-%s-checkins.csv"`, id.String()))

	return c.SendStreamWriter(func(w *bufio.Writer) {
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"Type", "Name", "Phone", "Email", "Source", "Method", "TicketCode", "CheckedInAt"})

		ctx := context.Background()
		var cursorAt *time.Time
		var cursorID *uuid.UUID
		for {
			rows, bErr := h.service.ListCheckinsBatch(ctx, id, cursorAt, cursorID, csvExportBatchSize)
			if bErr != nil || len(rows) == 0 {
				break
			}
			for _, row := range rows {
				typ := "guest"
				name := derefString(row.GuestName)
				phone := derefString(row.GuestPhone)
				email := derefString(row.GuestEmail)
				source := derefString(row.GuestSource)
				ticketCode := derefString(row.GuestTicketCode)
				if row.UserID != nil {
					typ = "user"
					name = derefString(row.UserName)
					phone = derefString(row.UserPhone)
					email = derefString(row.UserEmail)
					source = ""
					ticketCode = ""
				}
				_ = cw.Write([]string{
					escapeCSVCell(typ),
					escapeCSVCell(name),
					escapeCSVCell(phone),
					escapeCSVCell(email),
					escapeCSVCell(source),
					escapeCSVCell(row.Method),
					escapeCSVCell(ticketCode),
					escapeCSVCell(row.CheckedInAt.In(loc).Format(time.RFC3339)),
				})
			}
			cw.Flush()
			_ = w.Flush()

			if len(rows) < csvExportBatchSize {
				break
			}
			last := rows[len(rows)-1]
			t := last.CheckedInAt
			cid := last.ID
			cursorAt = &t
			cursorID = &cid
		}
		cw.Flush()
		_ = w.Flush()
	})
}

// GetEventVenueQR returns the signed venue self-check-in QR URL for an Event.
//
//	@Summary		Get event venue QR
//	@Description	Returns the signed venue self-check-in URL and current secret version for printable posters.
//	@ID				getEventVenueQR
//	@Tags			Event
//	@Produce		json
//	@Param			id	path		string	true	"Event UUID"
//	@Success		200	{object}	httpx.Envelope[domain.VenueQRResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Failure		422	{object}	httpx.Envelope[any]
//	@Router			/events/{id}/venue-qr [get]
func (h *Handler) GetEventVenueQR(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	res, err := h.service.GetVenueQR(c.Context(), p, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// RotateEventVenueQR rotates the venue QR secret version and returns the new signed URL.
//
//	@Summary		Rotate event venue QR
//	@Description	Increments venue_secret_version (invalidating older printed posters) and returns the new signed URL.
//	@ID				rotateEventVenueQR
//	@Tags			Event
//	@Produce		json
//	@Param			id	path		string	true	"Event UUID"
//	@Success		200	{object}	httpx.Envelope[domain.VenueQRResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Failure		422	{object}	httpx.Envelope[any]
//	@Router			/events/{id}/venue-qr/rotate [post]
func (h *Handler) RotateEventVenueQR(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid event ID.")
	}
	res, err := h.service.RotateVenueQR(c.Context(), p, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func escapeCSVCell(val string) string {
	if val == "" {
		return ""
	}
	if strings.ContainsAny(val[:1], "=+-@\t\r") {
		return "'" + val
	}
	return val
}
