package authx_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrincipalMethods(t *testing.T) {
	uid := uuid.Must(uuid.NewV7())
	pid := uuid.Must(uuid.NewV7())

	noTenant := authx.Principal{
		UserID:  uid,
		Email:   "admin@paroki.org",
		Name:    "Admin",
		Channel: "web",
	}
	assert.Equal(t, "user:"+uid.String(), noTenant.Subject())
	assert.False(t, noTenant.HasTenant())
	assert.Empty(t, noTenant.ParokiDomain())

	withTenant := authx.Principal{
		UserID:      uid,
		ParokiID:    pid,
		KeuskupanID: &pid,
		Roles:       []string{"tenant:paroki-admin"},
		Channel:     "mcp",
	}
	assert.True(t, withTenant.HasTenant())
	assert.Equal(t, "paroki:"+pid.String(), withTenant.ParokiDomain())
	assert.True(t, withTenant.HasKeuskupan())
	assert.Equal(t, "keuskupan:"+pid.String(), withTenant.KeuskupanDomain())

	assert.False(t, noTenant.HasKeuskupan())
	assert.Empty(t, noTenant.KeuskupanDomain())
	nilKeuskupan := authx.Principal{UserID: uid, KeuskupanID: &uuid.Nil}
	assert.False(t, nilKeuskupan.HasKeuskupan())
	assert.Empty(t, nilKeuskupan.KeuskupanDomain())
}

func TestPrincipalContext(t *testing.T) {
	_, ok := authx.UserContext(context.Background())
	assert.False(t, ok)

	//lint:ignore SA1012 verify nil context guard
	_, ok = authx.UserContext(nil) //nolint:staticcheck // testing nil context guard
	assert.False(t, ok)

	p := authx.Principal{
		UserID:    uuid.Must(uuid.NewV7()),
		SessionID: uuid.Must(uuid.NewV7()),
		Email:     "toni@paroki.org",
		Name:      "Toni",
		Channel:   "web",
	}
	ctx := authx.WithPrincipal(context.Background(), p)
	got, ok := authx.UserContext(ctx)
	require.True(t, ok)
	assert.Equal(t, p, got)

	got2, ok := authx.FromContext(ctx)
	require.True(t, ok)
	assert.Equal(t, p, got2)
}

func TestRequireTenant(t *testing.T) {
	_, err := authx.RequireTenant(context.Background())
	require.Error(t, err)
	assert.True(t, errors.Is(err, httpx.ErrUnauthorized))

	uid := uuid.Must(uuid.NewV7())
	noTenantCtx := authx.WithPrincipal(context.Background(), authx.Principal{UserID: uid})
	_, err = authx.RequireTenant(noTenantCtx)
	require.ErrorIs(t, err, authx.ErrTenantRequired)

	pid := uuid.Must(uuid.NewV7())
	tenantCtx := authx.WithPrincipal(context.Background(), authx.Principal{UserID: uid, ParokiID: pid})
	p, err := authx.RequireTenant(tenantCtx)
	require.NoError(t, err)
	assert.Equal(t, uid, p.UserID)
	assert.Equal(t, pid, p.ParokiID)
}

func TestRequireKeuskupan(t *testing.T) {
	uid := uuid.Must(uuid.NewV7())
	kid := uuid.Must(uuid.NewV7())

	app := fiber.New(fiber.Config{
		ErrorHandler: httpx.ErrorHandler(nil),
	})
	app.Get("/unauth", authx.RequireKeuskupan, func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})
	app.Get("/no-keuskupan", func(c fiber.Ctx) error {
		c.SetContext(authx.WithPrincipal(c.Context(), authx.Principal{UserID: uid}))
		return c.Next()
	}, authx.RequireKeuskupan, func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})
	app.Get("/with-keuskupan", func(c fiber.Ctx) error {
		c.SetContext(authx.WithPrincipal(c.Context(), authx.Principal{UserID: uid, KeuskupanID: &kid}))
		return c.Next()
	}, authx.RequireKeuskupan, func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/unauth", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/no-keuskupan", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/with-keuskupan", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
