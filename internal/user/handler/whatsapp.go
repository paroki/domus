package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/httpx"
)

// WhatsAppWebhook handles inbound GOWA WhatsApp webhooks.
//
//	@Summary		WhatsApp GOWA webhook
//	@Description	Receives inbound GOWA WhatsApp webhooks, verifies HMAC-SHA256 signature fail-closed, and dispatches asynchronously.
//	@ID				whatsappWebhook
//	@Tags			WhatsApp
//	@Accept			json
//	@Produce		json
//	@Param			X-Hub-Signature-256	header		string	true	"GOWA HMAC-SHA256 webhook signature (sha256=<hex>)"
//	@Param			body				body		object	true	"GOWA webhook payload"
//	@Success		200					{object}	httpx.Envelope[any]
//	@Failure		400					{object}	httpx.Envelope[any]
//	@Failure		401					{object}	httpx.Envelope[any]
//	@Router			/whatsapp/hooks [post]
func (h *Handler) WhatsAppWebhook(c fiber.Ctx) error {
	gowaClient := h.getGowaClient()
	if gowaClient == nil || !gowaClient.HasWebhookSecret() {
		return httpx.Unauthorized("WhatsApp webhook is not configured.")
	}

	rawBody := c.Body()
	if !gowaClient.VerifyWebhookSignature(rawBody, c.Get(gowa.SignatureHeader)) {
		return httpx.Unauthorized("Invalid WhatsApp webhook signature.")
	}

	payload, err := gowa.ParseWebhook(rawBody)
	if err != nil {
		return httpx.BadRequest("Invalid WhatsApp webhook payload.")
	}

	if fn := h.getWhatsAppWebhookHandler(); fn != nil {
		fn(payload)
	}
	return httpx.OK(c, map[string]bool{"ok": true})
}
