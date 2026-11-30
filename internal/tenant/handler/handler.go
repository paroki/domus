package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/tenant/service"
)

// Handler exposes HTTP endpoints for tenant workspaces, memberships, and parish territory.
type Handler struct {
	service *service.Service
}

// New constructs a tenant Handler backed by svc.
func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// Register mounts /tenant/* routes onto api (/api).
func (h *Handler) Register(
	api fiber.Router,
	authMW fiber.Handler,
	requireAuth fiber.Handler,
	requireTenant fiber.Handler,
	requireManageRead fiber.Handler,
	requireTeritorialRead fiber.Handler,
) {
	root := api.Group("/tenant", authMW, requireAuth)
	root.Get("/current", requireManageRead, h.GetCurrentTenant)
	root.Patch("/current", h.UpdateCurrentTenant)

	tenants := root.Group("/tenants")
	tenants.Post("/search", requireManageRead, h.SearchTenants)
	tenants.Get("/:id", requireManageRead, h.GetTenant)
	tenants.Post("", h.CreateTenant)
	tenants.Patch("/:id", h.UpdateTenant)
	tenants.Delete("/:id", h.DeleteTenant)

	tenants.Post("/:id/members/search", h.SearchTenantMembers)
	tenants.Post("/:id/members", h.AddTenantMember)
	tenants.Patch("/:id/members/:userId", h.UpdateTenantMember)
	tenants.Delete("/:id/members/:userId", h.RemoveTenantMember)

	wilayah := root.Group("/wilayah", requireTenant)
	wilayah.Post("/search", requireTeritorialRead, h.SearchWilayah)
	wilayah.Get("/:id", requireTeritorialRead, h.GetWilayah)
	wilayah.Post("", h.CreateWilayah)
	wilayah.Patch("/:id", h.UpdateWilayah)
	wilayah.Delete("/:id", h.DeleteWilayah)

	lingkungan := root.Group("/lingkungan", requireTenant)
	lingkungan.Post("/search", requireTeritorialRead, h.SearchLingkungan)
	lingkungan.Get("/:id", requireTeritorialRead, h.GetLingkungan)
	lingkungan.Post("", h.CreateLingkungan)
	lingkungan.Patch("/:id", h.UpdateLingkungan)
	lingkungan.Delete("/:id", h.DeleteLingkungan)
}

func decodeStrictJSON(c fiber.Ctx, dst any) error {
	body := bytes.TrimSpace(c.Body())
	if len(body) > 0 {
		dec := json.NewDecoder(bytes.NewReader(body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(dst); err != nil {
			return httpx.BadRequest("Invalid request body.")
		}
		if err := dec.Decode(&struct{}{}); err != io.EOF {
			return httpx.BadRequest("Invalid request body.")
		}
	}
	if v := c.App().Config().StructValidator; v != nil {
		if err := v.Validate(dst); err != nil {
			return err
		}
	}
	return nil
}

func decodeEmptyOrStrictJSON(c fiber.Ctx, dst any) error {
	if len(bytes.TrimSpace(c.Body())) == 0 {
		return nil
	}
	return decodeStrictJSON(c, dst)
}

func parseCursorAndLimit(rawCursor string, rawLimit int) (*time.Time, *uuid.UUID, int, error) {
	limit := rawLimit
	if limit <= 0 {
		limit = httpx.DefaultLimit
	}
	if limit > httpx.MaxLimit {
		limit = httpx.MaxLimit
	}
	if rawCursor == "" {
		return nil, nil, limit, nil
	}
	cur, err := httpx.DecodeCursor(rawCursor)
	if err != nil {
		return nil, nil, 0, err
	}
	id, err := uuid.Parse(cur.ID)
	if err != nil {
		return nil, nil, 0, httpx.InvalidCursor("Invalid pagination cursor.")
	}
	t := cur.CreatedAt
	return &t, &id, limit, nil
}
