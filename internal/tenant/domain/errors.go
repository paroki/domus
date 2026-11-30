package domain

import "github.com/paroki/domus/internal/platform/errx"

// Sentinel errors for the tenant feature.
var (
	ErrTenantNotFound           = errx.NotFound("TENANT_NOT_FOUND", "Tenant not found.")
	ErrTenantMemberNotFound     = errx.NotFound("TENANT_MEMBER_NOT_FOUND", "Tenant member not found.")
	ErrWilayahNotFound          = errx.NotFound("TENANT_WILAYAH_NOT_FOUND", "Wilayah not found.")
	ErrLingkunganNotFound       = errx.NotFound("TENANT_LINGKUNGAN_NOT_FOUND", "Lingkungan not found.")
	ErrTenantAlreadyExists      = errx.Conflict("TENANT_ALREADY_EXISTS", "Tenant already exists.")
	ErrCodeConflict             = errx.Conflict("TENANT_CODE_CONFLICT", "Code is already in use.")
	ErrInUse                    = errx.Conflict("TENANT_IN_USE", "Resource is still in use and cannot be deleted.")
	ErrTenantMemberAlreadyExist = errx.Conflict("TENANT_MEMBER_ALREADY_EXISTS", "User is already a member of this tenant.")
	ErrLastAdminRequired        = errx.Conflict("TENANT_LAST_ADMIN_REQUIRED", "At least one tenant admin is required.")
	ErrTenantForbidden          = errx.Forbidden("TENANT_FORBIDDEN", "You do not have permission to perform this action.")
	ErrTenantSuspended          = errx.Forbidden("TENANT_SUSPENDED", "Tenant workspace is suspended.")
)

// ValidationError constructs a 422 VALIDATION_ERROR domain error for a single field.
func ValidationError(field, code, message string) error {
	return errx.ValidationError(errx.FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
