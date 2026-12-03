package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/org/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

// ensure domain package is referenced for Swag annotations.
var _ domain.WhatsAppBindCodeResponse

// GenerateWhatsAppBindCode generates a 10-minute single-use WhatsApp group bind code.
//
//	@Summary		Generate WhatsApp bind code
//	@Description	Generates a 10-minute single-use bind code to link a WhatsApp group to an organization (requires org:admin or tenant:paroki-admin).
//	@ID				generateOrgWhatsAppBindCode
//	@Tags			Org
//	@Produce		json
//	@Param			id	path		string	true	"Organization UUID"
//	@Success		200	{object}	httpx.Envelope[domain.WhatsAppBindCodeResponse]
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		409	{object}	httpx.Envelope[any]
//	@Router			/orgs/{id}/whatsapp/bind-code [post]
func (h *Handler) GenerateWhatsAppBindCode(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid organization ID.")
	}
	res, err := h.service.GenerateWhatsAppBindCode(c.Context(), p, id)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// UnlinkWhatsAppGroup removes the WhatsApp group binding from an organization.
//
//	@Summary		Unlink WhatsApp group
//	@Description	Clears the linked WhatsApp group and active bind code on an organization and cleans up its group session (requires org:admin or tenant:paroki-admin).
//	@ID				unlinkOrgWhatsAppGroup
//	@Tags			Org
//	@Produce		json
//	@Param			id	path	string	true	"Organization UUID"
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Router			/orgs/{id}/whatsapp [delete]
func (h *Handler) UnlinkWhatsAppGroup(c fiber.Ctx) error {
	p, ok := authx.UserContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid organization ID.")
	}
	if err := h.service.UnlinkWhatsAppGroup(c.Context(), p, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}
