package domain

import "github.com/paroki/domus/internal/platform/errx"

// Sentinel errors for the event feature.
var (
	ErrEventNotFound       = errx.NotFound("EVENT_NOT_FOUND", "Event not found.")
	ErrForbidden           = errx.Forbidden("EVENT_FORBIDDEN", "You do not have permission to perform this event action.")
	ErrInvalidTimeRange    = errx.Invalid("EVENT_INVALID_TIME_RANGE", "Event end time must be after start time, and RSVP deadline cannot exceed end time.")
	ErrRSVPClosed          = errx.Conflict("EVENT_RSVP_CLOSED", "RSVP is closed for this event.")
	ErrStorageUnconfigured = errx.New(errx.KindValidation, "EVENT_STORAGE_UNCONFIGURED", "S3 storage is not configured in System Settings.")
	ErrNotRecurring        = errx.New(errx.KindValidation, "EVENT_NOT_RECURRING", "Event is not part of a recurring series.")
	ErrSeriesChanged       = errx.Conflict("SERIES_CHANGED", "Event series has changed; refresh and try again.")
	ErrCrossesMidnight     = errx.New(errx.KindValidation, "CROSSES_MIDNIGHT", "Rescheduling future series cannot cross midnight onto another calendar day.")
	ErrCapacityFull        = errx.Conflict("EVENT_CAPACITY_FULL", "Event capacity is full.")
	ErrCheckinClosed       = errx.Conflict("EVENT_CHECKIN_CLOSED", "Check-in is closed for this event.")
	ErrRegistrationClosed  = errx.Conflict("EVENT_REGISTRATION_CLOSED", "Registration is closed for this event.")
	ErrRSVPNotGoing        = errx.Conflict("EVENT_RSVP_NOT_GOING", "Active going RSVP is required for check-in.")
	ErrAlreadyCheckedIn    = errx.Conflict("EVENT_ALREADY_CHECKED_IN", "Attendee is already checked in.")
	ErrGuestNotFound       = errx.NotFound("EVENT_GUEST_NOT_FOUND", "Guest registration not found.")
	ErrGuestNotApproved    = errx.Conflict("EVENT_GUEST_NOT_APPROVED", "Guest registration is not approved.")
	ErrGuestRejected       = errx.Forbidden("EVENT_GUEST_REJECTED", "Guest registration has been rejected.")
	ErrGuestConflict       = errx.Conflict("EVENT_GUEST_CONFLICT", "Phone and email match different guest registrations.")
	ErrInvalidTicket       = errx.New(errx.KindValidation, "EVENT_INVALID_TICKET", "Invalid or tampered ticket.")
	ErrPublicGuestDisabled = errx.Forbidden("EVENT_PUBLIC_GUEST_DISABLED", "Public guest registration is disabled for this event.")
	ErrVenueQRPrivate      = errx.New(errx.KindValidation, "EVENT_VENUE_QR_PRIVATE", "Venue QR check-in is not available for organization-only events.")
)

// ValidationError constructs a 422 VALIDATION_ERROR domain error for a single field.
func ValidationError(field, code, message string) error {
	return errx.ValidationError(errx.FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
