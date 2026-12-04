package domain

import "github.com/paroki/domus/internal/platform/errx"

// Sentinel errors for the place feature.
var (
	ErrPlaceNotFound     = errx.NotFound("PLACE_NOT_FOUND", "Place not found.")
	ErrForbidden         = errx.Forbidden("PLACE_FORBIDDEN", "You do not have permission to perform this place action.")
	ErrPlaceInUse        = errx.Conflict("PLACE_IN_USE", "Place is currently referenced by one or more active events and cannot be made private.")
	ErrUnsupportedMapURL = errx.New(errx.KindValidation, "PLACE_UNSUPPORTED_MAP_URL", "Map URL is not a supported Google Maps URL or coordinates could not be extracted.")
	ErrMapResolveFailed  = errx.New(errx.KindUnavailable, "PLACE_MAP_RESOLVE_FAILED", "Failed to resolve map URL.")
)

// ValidationError constructs a 422 VALIDATION_ERROR domain error for a single field.
func ValidationError(field, code, message string) error {
	return errx.ValidationError(errx.FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
