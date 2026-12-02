package app

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/gofiber/fiber/v3"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSPACachingAndFallback(t *testing.T) {
	distFS := fstest.MapFS{
		"index.html":            {Data: []byte("<!doctype html><html><body>domus</body></html>")},
		"manifest.webmanifest":  {Data: []byte(`{"name":"Domus"}`)},
		"sw.js":                 {Data: []byte("self.addEventListener('install', () => {});")},
		"assets/app-123.js":     {Data: []byte("console.log('ok');")},
		"assets/pdf.worker.mjs": {Data: []byte("export default {};")},
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: httpx.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))),
	})
	mountSPA(app, distFS)

	t.Run("root index.html is not cached", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
		assert.Contains(t, resp.Header.Get(fiber.HeaderContentType), "text/html")
		assert.Equal(t, "no-cache, no-store, must-revalidate", resp.Header.Get(fiber.HeaderCacheControl))
	})

	t.Run("root index.html ignores If-Modified-Since to avoid stale 304", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(fiber.HeaderIfModifiedSince, "Mon, 01 Jan 0001 00:00:00 GMT")
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
		assert.Contains(t, resp.Header.Get(fiber.HeaderContentType), "text/html")
		assert.Equal(t, "no-cache, no-store, must-revalidate", resp.Header.Get(fiber.HeaderCacheControl))
	})

	t.Run("SPA route fallback returns 200 with no-cache", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/login", nil))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
		assert.Contains(t, resp.Header.Get(fiber.HeaderContentType), "text/html")
		assert.Equal(t, "no-cache, no-store, must-revalidate", resp.Header.Get(fiber.HeaderCacheControl))
	})

	t.Run("missing asset returns 404 with no-store instead of index.html", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/assets/nonexistent-12345.js", nil))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
		assert.NotContains(t, resp.Header.Get(fiber.HeaderContentType), "text/html")
		assert.Equal(t, "no-store", resp.Header.Get(fiber.HeaderCacheControl))
	})

	t.Run("existing hashed asset is cached as immutable", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/assets/app-123.js", nil))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
		assert.Equal(t, "public, max-age=31536000, immutable", resp.Header.Get(fiber.HeaderCacheControl))
	})

	t.Run("mjs module worker is served with javascript MIME type", func(t *testing.T) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/assets/pdf.worker.mjs", nil))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
		assert.Contains(t, resp.Header.Get(fiber.HeaderContentType), "javascript")
	})

	t.Run("sw.js and manifest.webmanifest are never cached", func(t *testing.T) {
		for _, path := range []string{"/sw.js", "/manifest.webmanifest"} {
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
			require.NoError(t, err)
			_ = resp.Body.Close()

			assert.Equal(t, fiber.StatusOK, resp.StatusCode)
			assert.Equal(t, "no-cache, no-store, must-revalidate", resp.Header.Get(fiber.HeaderCacheControl))
		}
	})
}

func TestCORSMiddleware(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	app := GetFiber(Config{CORSOrigins: "https://preview.example.com, http://localhost:1420"}, logger)

	t.Run("allows Tauri WebView origins", func(t *testing.T) {
		for _, origin := range []string{"tauri://localhost", "http://tauri.localhost", "https://tauri.localhost"} {
			req := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
			req.Header.Set(fiber.HeaderOrigin, origin)
			req.Header.Set(fiber.HeaderAccessControlRequestMethod, fiber.MethodPost)
			req.Header.Set(fiber.HeaderAccessControlRequestHeaders, "Authorization, Content-Type, X-Paroki-Id, X-Keuskupan-Id, X-Client-Mode")

			resp, err := app.Test(req)
			require.NoError(t, err)
			_ = resp.Body.Close()

			assert.Equal(t, fiber.StatusNoContent, resp.StatusCode)
			assert.Equal(t, origin, resp.Header.Get(fiber.HeaderAccessControlAllowOrigin))
			assert.Contains(t, resp.Header.Get(fiber.HeaderAccessControlAllowHeaders), "X-Client-Mode")
			assert.Contains(t, resp.Header.Get(fiber.HeaderAccessControlAllowHeaders), "Authorization")
		}
	})

	t.Run("allows configured APP_CORS_ORIGINS", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		req.Header.Set(fiber.HeaderOrigin, "https://preview.example.com")

		resp, err := app.Test(req)
		require.NoError(t, err)
		_ = resp.Body.Close()

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
		assert.Equal(t, "https://preview.example.com", resp.Header.Get(fiber.HeaderAccessControlAllowOrigin))
	})

	t.Run("blocks unlisted origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		req.Header.Set(fiber.HeaderOrigin, "https://evil.example.com")

		resp, err := app.Test(req)
		require.NoError(t, err)
		_ = resp.Body.Close()

		assert.Empty(t, resp.Header.Get(fiber.HeaderAccessControlAllowOrigin))
	})
}
