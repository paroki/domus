package app

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetConfigAndLogger(t *testing.T) {
	t.Setenv("APP_LOG_LEVEL", "debug")
	cfg, err := GetConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Fatalf("expected DEBUG level, got %v", cfg.LogLevel)
	}

	logger := GetLogger(cfg)
	if !logger.Enabled(context.Background(), slog.LevelDebug) {
		t.Fatal("expected debug level enabled")
	}
	if slog.Default() != logger {
		t.Fatal("expected default logger to be set")
	}
}

func TestGetFiber(t *testing.T) {
	cfg, err := GetConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f := GetFiber(cfg, GetLogger(cfg))

	req := httptest.NewRequest("GET", "/api/health", nil)
	resp, err := f.Test(req)
	if err != nil {
		t.Fatalf("unexpected test error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Request-ID") == "" {
		t.Fatal("expected X-Request-ID response header")
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `"status":"ok"`) {
		t.Fatalf("expected health json with status ok, got %q", string(body))
	}

	apiMissing := httptest.NewRequest("GET", "/api/unknown", nil)
	apiResp, err := f.Test(apiMissing)
	if err != nil {
		t.Fatalf("unexpected test error: %v", err)
	}
	defer func() { _ = apiResp.Body.Close() }()
	if apiResp.StatusCode != 404 {
		t.Fatalf("expected 404 for unknown /api route, got %d", apiResp.StatusCode)
	}
}

func TestGetLogger_MultiSinkFile(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "log", "dev.log")
	logger := GetLogger(Config{
		LogLevel: slog.LevelInfo,
		LogFile:  logPath,
	})
	logger.Error("test error sink", "code", "GOWA_ERR")

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(data), `"msg":"test error sink"`) {
		t.Fatalf("expected log entry in %s, got %q", logPath, string(data))
	}
}

func TestResolveLogFilePath(t *testing.T) {
	if got := resolveLogFilePath(Config{LogFile: "/var/log/domus.log", SentryEnvironment: "production"}); got != "/var/log/domus.log" {
		t.Fatalf("expected explicit APP_LOG_FILE override, got %q", got)
	}
	if got := resolveLogFilePath(Config{SentryEnvironment: "production"}); got != "" {
		t.Fatalf("expected empty default log file in production, got %q", got)
	}
	if got := resolveLogFilePath(Config{SentryEnvironment: "staging"}); got != "" {
		t.Fatalf("expected empty default log file in staging, got %q", got)
	}
}
