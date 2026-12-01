package handler

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"github.com/gofiber/fiber/v3"
	"github.com/paroki/domus/internal/agent/domain"
	"github.com/paroki/domus/internal/agent/service"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
)

// UploadFile uploads a chat attachment file to S3 object storage.
//
//	@Summary		Upload agent chat attachment
//	@Description	Uploads a PDF, image, or text/markdown/csv file (max 20 MiB) to S3 for agent chat attachments.
//	@ID				uploadAgentFile
//	@Tags			Agent
//	@Accept			mpfd
//	@Produce		json
//	@Param			file	formData	file	true	"Attachment file (max 20 MiB)"
//	@Success		201		{object}	httpx.Envelope[domain.UploadAgentFileResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/agent/files/upload [post]
func (h *Handler) UploadFile(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return domain.ValidationError("file", "REQUIRED", "File is required.")
	}
	if fh.Size > domain.MaxAgentFileBytes {
		return domain.ValidationError("file", "FILE_TOO_LARGE", "File exceeds 20 MiB maximum size.")
	}
	f, err := fh.Open()
	if err != nil {
		return httpx.BadRequest("Failed to read uploaded file.")
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, domain.MaxAgentFileBytes+1))
	if err != nil {
		return httpx.BadRequest("Failed to read uploaded file.")
	}
	if len(data) == 0 {
		return domain.ValidationError("file", "REQUIRED", "File is required.")
	}
	if len(data) > domain.MaxAgentFileBytes {
		return domain.ValidationError("file", "FILE_TOO_LARGE", "File exceeds 20 MiB maximum size.")
	}

	res, err := h.chat.UploadFile(c.Context(), p, fh.Filename, data)
	if err != nil {
		return err
	}
	return httpx.Created(c, res)
}

// Chat streams a multi-agent AI assistant response over Server-Sent Events (SSE).
//
//	@Summary		Chat with AI assistant (SSE)
//	@Description	Validates request, resolves active model/session, and streams SSE events (session, agent_transfer, tool_start, tool_end, question, navigate, token, done, error).
//	@ID				chatWithAgent
//	@Tags			Agent
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			body	body		domain.ChatRequest	true	"Chat request"
//	@Success		200		{string}	string				"text/event-stream"
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		404		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Failure		422		{object}	httpx.Envelope[any]
//	@Router			/agent/chat [post]
func (h *Handler) Chat(c fiber.Ctx) error {
	p, err := authx.RequireTenant(c.Context())
	if err != nil {
		return err
	}
	var req domain.ChatRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		return err
	}
	prep, err := h.chat.PrepareChat(c.Context(), p, req)
	if err != nil {
		return err
	}

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	return c.SendStreamWriter(func(w *bufio.Writer) {
		h.chat.ExecuteChatStream(prep, func(ev service.StreamEvent) error {
			if ev.Event == "ping" {
				if _, err := w.WriteString(": ping\n\n"); err != nil {
					return err
				}
				return w.Flush()
			}
			data, err := json.Marshal(ev.Data)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Event, data); err != nil {
				return err
			}
			return w.Flush()
		})
	})
}
