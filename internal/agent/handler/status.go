package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/paroki/domus/internal/platform/httpx"
)

// GetStatus returns whether Gabriel AI assistant is enabled and ready.
//
//	@Summary		Get agent status
//	@Description	Checks whether the primary Gabriel AI model and provider are configured.
//	@ID				agentGetStatus
//	@Tags			agent
//	@Produce		json
//	@Security		CookieAuth
//	@Security		BearerAuth
//	@Success		200	{object}	httpx.Envelope[domain.AgentStatusResponse]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Router			/agent/status [get]
func (h *Handler) GetStatus(c fiber.Ctx) error {
	return httpx.OK(c, h.chat.GetStatus(c.Context()))
}
