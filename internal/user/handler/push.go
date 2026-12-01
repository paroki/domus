package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user/domain"
)

// UpsertDeviceToken registers or updates a native push device token for the authenticated user.
//
//	@Summary		Register native push device token
//	@Description	Idempotently upserts an FCM (android) or APNs (ios) device token bound to the authenticated user and current session.
//	@ID				upsertMePushDevice
//	@Tags			Me
//	@Accept			json
//	@Produce		json
//	@Param			body	body		domain.RegisterDeviceTokenRequest	true	"Native push device token payload"
//	@Success		200		{object}	httpx.Envelope[domain.DeviceTokenResponse]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/me/push/devices [post]
func (h *Handler) UpsertDeviceToken(c fiber.Ctx) error {
	p, ok := authx.FromContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	var req domain.RegisterDeviceTokenRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	res, err := h.service.UpsertDeviceToken(c.Context(), p, req)
	if err != nil {
		return err
	}
	return httpx.OK(c, res)
}

// DeleteDeviceToken removes a registered native push device token owned by the authenticated user.
//
//	@Summary		Delete native push device token
//	@Description	Deletes the matching native push device token owned by the authenticated user.
//	@ID				deleteMePushDevice
//	@Tags			Me
//	@Produce		json
//	@Param			id	path	string	true	"Device Token ID"
//	@Success		204
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		404	{object}	httpx.Envelope[any]
//	@Failure		422	{object}	httpx.Envelope[any]
//	@Router			/me/push/devices/{id} [delete]
func (h *Handler) DeleteDeviceToken(c fiber.Ctx) error {
	p, ok := authx.FromContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httpx.BadRequest("Invalid device token ID.")
	}
	if err := h.service.DeleteDeviceToken(c.Context(), p, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// TestPushNotification dispatches a test notification across the caller's enabled channels.
//
//	@Summary		Send test notification
//	@Description	Dispatches a test notification to the authenticated user's enabled push, WhatsApp, or Telegram channels.
//	@ID				testMePush
//	@Tags			Me
//	@Produce		json
//	@Success		204
//	@Failure		400	{object}	httpx.Envelope[any]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Router			/me/push/test [post]
func (h *Handler) TestPushNotification(c fiber.Ctx) error {
	p, ok := authx.FromContext(c.Context())
	if !ok {
		return httpx.Unauthorized("Authentication is required.")
	}
	if err := h.service.TestPushNotification(c.Context(), p); err != nil {
		return err
	}
	return httpx.NoContent(c)
}
