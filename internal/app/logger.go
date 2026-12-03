package app

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const defaultDevLogFile = "tmp/log/domus.log"

func resolveLogFilePath(cfg Config) string {
	if path := strings.TrimSpace(cfg.LogFile); path != "" {
		return path
	}
	if testing.Testing() {
		return ""
	}
	env := strings.ToLower(strings.TrimSpace(cfg.SentryEnvironment))
	if env == "" || env == "development" {
		return defaultDevLogFile
	}
	return ""
}

// GetLogger builds the application slog JSON logger (stdout, plus file sink when configured or in development).
func GetLogger(cfg Config) *slog.Logger {
	var out io.Writer = os.Stdout
	var fileErr error
	logPath := resolveLogFilePath(cfg)
	if logPath != "" {
		if err := os.MkdirAll(filepath.Dir(logPath), 0o750); err != nil {
			fileErr = err
		} else if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640); err != nil {
			fileErr = err
		} else {
			out = io.MultiWriter(os.Stdout, f)
		}
	}

	logger := slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{
		Level:     cfg.LogLevel,
		AddSource: cfg.LogLevel == slog.LevelDebug,
	}))
	slog.SetDefault(logger)
	if fileErr != nil {
		logger.Warn("failed to open log file; using stdout only", "path", logPath, "err", fileErr)
	}
	return logger
}
