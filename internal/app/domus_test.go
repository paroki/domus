package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadRuntimeConfig_FailFast(t *testing.T) {
	t.Run("rejects missing APP_SECRET", func(t *testing.T) {
		t.Setenv("APP_SECRET", "")
		t.Setenv("AUTH_GOOGLE_ID", "")
		t.Setenv("AUTH_GOOGLE_SECRET", "")

		_, err := loadRuntimeConfig(context.Background())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "APP_SECRET")
	})

	t.Run("rejects partial OAuth config before DB", func(t *testing.T) {
		t.Setenv("APP_SECRET", "0123456789abcdef0123456789abcdef")
		t.Setenv("AUTH_GOOGLE_ID", "only-id")
		t.Setenv("AUTH_GOOGLE_SECRET", "")

		_, err := loadRuntimeConfig(context.Background())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "AUTH_GOOGLE_SECRET")
	})

	t.Run("succeeds with valid secret", func(t *testing.T) {
		t.Setenv("APP_SECRET", "0123456789abcdef0123456789abcdef")
		t.Setenv("AUTH_GOOGLE_ID", "")
		t.Setenv("AUTH_GOOGLE_SECRET", "")
		t.Setenv("AUTH_GITHUB_ID", "")
		t.Setenv("AUTH_GITHUB_SECRET", "")
		t.Setenv("APP_SMTP_HOST", "")
		t.Setenv("APP_SMTP_USER", "")
		t.Setenv("APP_SMTP_PASS", "")

		rc, err := loadRuntimeConfig(context.Background())
		require.NoError(t, err)
		assert.NotNil(t, rc.cipher)
		assert.NotNil(t, rc.logger)
	})
}

func TestStartTrackedScheduler_DrainsAndRecoversPanic(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	var calls atomic.Int32

	startTrackedScheduler(&wg, ctx, 5*time.Millisecond, "test_scheduler", logger, func(context.Context, time.Time) error {
		n := calls.Add(1)
		if n == 1 {
			panic("boom")
		}
		if n == 2 {
			return errors.New("transient tick error")
		}
		cancel()
		return nil
	})

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("scheduler did not drain in time")
	}

	assert.GreaterOrEqual(t, calls.Load(), int32(3))
}

func TestReadyHandlerAndHelmetHeaders(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("ready returns 200 when check passes and sets helmet headers", func(t *testing.T) {
		app := getFiber(Config{}, logger, func(context.Context) error { return nil })
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/ready", nil))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
		assert.Equal(t, "nosniff", resp.Header.Get("X-Content-Type-Options"))
		assert.Equal(t, "SAMEORIGIN", resp.Header.Get("X-Frame-Options"))
	})

	t.Run("ready returns 503 when DB check fails", func(t *testing.T) {
		app := getFiber(Config{}, logger, func(context.Context) error {
			return errors.New("connection refused")
		})
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/ready", nil))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, fiber.StatusServiceUnavailable, resp.StatusCode)
	})
}
