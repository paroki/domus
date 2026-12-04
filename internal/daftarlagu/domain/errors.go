package domain

import "github.com/paroki/domus/internal/platform/errx"

// Sentinel errors for the daftarlagu feature.
var (
	ErrDaftarLaguNotFound     = errx.NotFound("DAFTAR_LAGU_NOT_FOUND", "Daftar lagu not found.")
	ErrDaftarLaguItemNotFound = errx.NotFound("DAFTAR_LAGU_ITEM_NOT_FOUND", "Daftar lagu item not found.")
	ErrForbidden              = errx.Forbidden("DAFTAR_LAGU_FORBIDDEN", "You do not have permission to manage this daftar lagu.")
)

// ValidationError constructs a 422 VALIDATION_ERROR domain error for a single field.
func ValidationError(field, code, message string) error {
	return errx.ValidationError(errx.FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
