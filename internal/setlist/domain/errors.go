package domain

import "github.com/paroki/domus/internal/platform/errx"

// Sentinel errors for the setlist feature.
var (
	ErrSetlistNotFound     = errx.NotFound("SETLIST_NOT_FOUND", "Setlist not found.")
	ErrSetlistItemNotFound = errx.NotFound("SETLIST_ITEM_NOT_FOUND", "Setlist item not found.")
	ErrForbidden           = errx.Forbidden("SETLIST_FORBIDDEN", "You do not have permission to manage this setlist.")
)

// ValidationError constructs a 422 VALIDATION_ERROR domain error for a single field.
func ValidationError(field, code, message string) error {
	return errx.ValidationError(errx.FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
