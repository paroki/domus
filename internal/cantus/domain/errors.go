package domain

import "github.com/paroki/domus/internal/platform/errx"

// Sentinel errors for the cantus feature.
var (
	ErrCantusNotFound            = errx.NotFound("CANTUS_NOT_FOUND", "Cantus entry not found.")
	ErrCantusCodeConflict        = errx.Conflict("CANTUS_CODE_CONFLICT", "A cantus entry with this slug already exists.")
	ErrCantusInUse               = errx.Conflict("CANTUS_IN_USE", "Cantus entry is currently in use and cannot be deleted.")
	ErrCantusForbidden           = errx.Forbidden("CANTUS_FORBIDDEN", "Cantus admin role is required.")
	ErrCantusStorageUnconfigured = errx.New(errx.KindValidation, "CANTUS_STORAGE_UNCONFIGURED", "Penyimpanan S3 belum dikonfigurasi di Pengaturan Sistem.")
	ErrPartiturExtractFailed     = errx.Invalid("CANTUS_PARTITUR_EXTRACT_FAILED", "Failed to extract cantus partitur from PDF.")
	ErrSetlistForbidden          = errx.Forbidden("CANTUS_SETLIST_FORBIDDEN", "You do not have permission to manage this setlist.")
	ErrSetlistNotFound           = errx.NotFound("CANTUS_SETLIST_NOT_FOUND", "Cantus setlist not found.")
	ErrSetlistItemNotFound       = errx.NotFound("CANTUS_SETLIST_ITEM_NOT_FOUND", "Cantus setlist item not found.")
	ErrSetlistInUse              = errx.Conflict("CANTUS_SETLIST_IN_USE", "Cantus setlist is currently referenced by an active scheduled event.")
)

// ValidationError constructs a 422 VALIDATION_ERROR domain error for a single field.
func ValidationError(field, code, message string) error {
	return errx.ValidationError(errx.FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
