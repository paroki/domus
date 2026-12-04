package domain

import "github.com/paroki/domus/internal/platform/errx"

// Sentinel errors for the ref feature.
var (
	ErrKeuskupanNotFound   = errx.NotFound("REF_KEUSKUPAN_NOT_FOUND", "Keuskupan not found.")
	ErrKevikepanNotFound   = errx.NotFound("REF_KEVIKEPAN_NOT_FOUND", "Kevikepan not found.")
	ErrKotaNotFound        = errx.NotFound("REF_KOTA_NOT_FOUND", "Kota not found.")
	ErrKecamatanNotFound   = errx.NotFound("REF_KECAMATAN_NOT_FOUND", "Kecamatan not found.")
	ErrKelurahanNotFound   = errx.NotFound("REF_KELURAHAN_NOT_FOUND", "Kelurahan not found.")
	ErrParokiNotFound      = errx.NotFound("REF_PAROKI_NOT_FOUND", "Paroki not found.")
	ErrLookupNotFound      = errx.NotFound("REF_LOOKUP_NOT_FOUND", "Lookup not found.")
	ErrCodeConflict        = errx.Conflict("REF_CODE_CONFLICT", "Code is already in use.")
	ErrInUse               = errx.Conflict("REF_IN_USE", "Resource is still in use and cannot be deleted.")
	ErrRefForbidden        = errx.Forbidden("REF_FORBIDDEN", "You do not have permission to perform this action.")
	ErrStorageUnconfigured = errx.New(errx.KindValidation, "REF_STORAGE_UNCONFIGURED", "S3 storage is not configured in System Settings.")
)

// ValidationError constructs a 422 VALIDATION_ERROR domain error for a single field.
func ValidationError(field, code, message string) error {
	return errx.ValidationError(errx.FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
