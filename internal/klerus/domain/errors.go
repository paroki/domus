package domain

import "github.com/paroki/domus/internal/platform/errx"

// Sentinel errors for the klerus feature.
var (
	ErrKlerusNotFound          = errx.NotFound("KLERUS_NOT_FOUND", "Klerus not found.")
	ErrKlerusPenugasanNotFound = errx.NotFound("KLERUS_PENUGASAN_NOT_FOUND", "Klerus penugasan not found.")
	ErrKlerusCodeConflict      = errx.Conflict("KLERUS_CODE_CONFLICT", "Klerus code is already in use.")
	ErrKlerusUserAlreadyLinked = errx.Conflict("KLERUS_USER_ALREADY_LINKED", "User is already linked to another klerus.")
	ErrKlerusInUse             = errx.Conflict("KLERUS_IN_USE", "Klerus has active assignments and cannot be deleted.")
	ErrKlerusForbidden         = errx.Forbidden("KLERUS_FORBIDDEN", "You do not have permission to perform this action.")
)

// ValidationError constructs a 422 VALIDATION_ERROR domain error for a single field.
func ValidationError(field, code, message string) error {
	return errx.ValidationError(errx.FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
