package domain

import "github.com/paroki/domus/internal/platform/errx"

// Sentinel errors for the org feature.
var (
	ErrOrgNotFound                = errx.NotFound("ORG_NOT_FOUND", "Organization not found.")
	ErrCodeConflict               = errx.Conflict("ORG_CODE_CONFLICT", "Organization code is already in use in this paroki.")
	ErrSlugConflict               = errx.Conflict("ORG_SLUG_CONFLICT", "Organization slug is already in use in this paroki.")
	ErrInUse                      = errx.Conflict("ORG_IN_USE", "Organization has active child organizations or records and cannot be deleted.")
	ErrForbidden                  = errx.Forbidden("ORG_FORBIDDEN", "You do not have permission to perform this organization action.")
	ErrMemberNotFound             = errx.NotFound("ORG_MEMBER_NOT_FOUND", "Organization member not found.")
	ErrMemberConflict             = errx.Conflict("ORG_MEMBER_ALREADY_EXISTS", "User is already a member of this organization.")
	ErrLastAdminRequired          = errx.Conflict("ORG_LAST_ADMIN_REQUIRED", "At least one active organization admin is required.")
	ErrInviteNotFound             = errx.NotFound("ORG_INVITE_NOT_FOUND", "Organization invite link not found.")
	ErrInviteExpired              = errx.Gone("ORG_INVITE_EXPIRED", "Organization invite link has expired.")
	ErrInviteRevoked              = errx.Gone("ORG_INVITE_REVOKED", "Organization invite link has been revoked.")
	ErrInviteMaxUsesReached       = errx.Conflict("ORG_INVITE_MAX_USES_REACHED", "Organization invite link has reached its maximum uses.")
	ErrInviteCodeConflict         = errx.Conflict("ORG_INVITE_CODE_CONFLICT", "Organization invite code is already active.")
	ErrPeriodeNotFound            = errx.NotFound("ORG_PERIODE_NOT_FOUND", "Organization period not found.")
	ErrPeriodeOverlap             = errx.Conflict("ORG_PERIODE_OVERLAP", "Organization period dates overlap an existing period.")
	ErrJabatanNotFound            = errx.NotFound("ORG_JABATAN_NOT_FOUND", "Organization position not found.")
	ErrWhatsAppBindCodeInvalid    = errx.Invalid("WHATSAPP_BIND_CODE_INVALID", "WhatsApp bind code is invalid or expired.")
	ErrWhatsAppGroupAlreadyLinked = errx.Conflict("WHATSAPP_GROUP_ALREADY_LINKED", "This organization or WhatsApp group is already linked.")
	ErrWhatsAppPromptTooLong      = errx.New(errx.KindValidation, "WHATSAPP_PROMPT_TOO_LONG", "WhatsApp agent prompt must not exceed 2,000 characters.")
	ErrStorageUnconfigured        = errx.New(errx.KindValidation, "ORG_STORAGE_UNCONFIGURED", "S3 storage is not configured in System Settings.")
)

// ValidationError constructs a 422 VALIDATION_ERROR domain error for a single field.
func ValidationError(field, code, message string) error {
	return errx.ValidationError(errx.FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
