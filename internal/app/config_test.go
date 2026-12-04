package app

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetConfig_AutoMigrateDefaultAndOptIn(t *testing.T) {
	t.Setenv("APP_AUTO_MIGRATE", "")
	cfg, err := GetConfig(context.Background())
	require.NoError(t, err)
	assert.False(t, cfg.AutoMigrate)

	t.Setenv("APP_AUTO_MIGRATE", "true")
	cfg, err = GetConfig(context.Background())
	require.NoError(t, err)
	assert.True(t, cfg.AutoMigrate)
}

const testAppSecret = "0123456789abcdef0123456789abcdef"

func TestValidateStartupEnv_AllEmptyLogsWarningsAndSucceeds(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn}))

	err := ValidateStartupEnv(Config{Secret: testAppSecret}, StartupOAuthConfig{}, logger)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	require.Len(t, lines, 5)

	seen := make(map[string]map[string]any, 5)
	for _, line := range lines {
		var entry map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &entry))
		assert.Equal(t, "WARN", entry["level"])
		integration, _ := entry["integration"].(string)
		seen[integration] = entry
	}

	assert.Equal(t, []any{"APP_SMTP_HOST"}, seen["smtp"]["missing_env"])
	assert.Contains(t, seen["smtp"]["msg"], "email OTP channel disabled")
	assert.Equal(t, []any{"APP_GOWA_BASE_URL"}, seen["gowa"]["missing_env"])
	assert.Contains(t, seen["gowa"]["msg"], "whatsapp OTP channel disabled")
	assert.Equal(t, []any{"APP_S3_ENDPOINT", "APP_S3_BUCKET", "APP_S3_ACCESS_KEY_ID", "APP_S3_SECRET_ACCESS_KEY"}, seen["s3"]["missing_env"])
	assert.Contains(t, seen["s3"]["msg"], "S3 media upload disabled")
	assert.Equal(t, []any{"AUTH_GOOGLE_ID", "AUTH_GOOGLE_SECRET"}, seen["oauth_google"]["missing_env"])
	assert.Equal(t, []any{"AUTH_GITHUB_ID", "AUTH_GITHUB_SECRET"}, seen["oauth_github"]["missing_env"])
}

func TestValidateStartupEnv_FullyConfiguredNoErrorOrWarnings(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn}))

	cfg := Config{
		Secret:            testAppSecret,
		SMTPHost:          "smtp.example.com",
		SMTPUser:          "mailer",
		SMTPPass:          "smtp-pass",
		GowaBaseURL:       "https://gowa.example.com",
		S3Endpoint:        "https://s3.example.com",
		S3Bucket:          "domus",
		S3Region:          "us-east-1",
		S3AccessKeyID:     "AKIA123",
		S3SecretAccessKey: "secret123",
	}
	oauth := StartupOAuthConfig{
		GoogleID:     "g-id",
		GoogleSecret: "g-secret",
		GitHubID:     "gh-id",
		GitHubSecret: "gh-secret",
	}

	err := ValidateStartupEnv(cfg, oauth, logger)
	require.NoError(t, err)
	assert.Empty(t, strings.TrimSpace(buf.String()))

	// Host without auth credentials is also valid for SMTP.
	cfgNoAuth := cfg
	cfgNoAuth.SMTPUser = ""
	cfgNoAuth.SMTPPass = ""
	err = ValidateStartupEnv(cfgNoAuth, oauth, logger)
	require.NoError(t, err)
	assert.Empty(t, strings.TrimSpace(buf.String()))
}

func TestValidateStartupEnv_PartialErrors(t *testing.T) {
	cases := []struct {
		name     string
		cfg      Config
		oauth    StartupOAuthConfig
		contains []string
	}{
		{
			name:     "secret empty",
			cfg:      Config{},
			contains: []string{"APP_SECRET"},
		},
		{
			name:     "secret too short",
			cfg:      Config{Secret: "short-secret"},
			contains: []string{"APP_SECRET"},
		},
		{
			name:     "smtp user without pass",
			cfg:      Config{Secret: testAppSecret, SMTPHost: "smtp.example.com", SMTPUser: "user"},
			contains: []string{"APP_SMTP_USER", "APP_SMTP_PASS"},
		},
		{
			name:     "smtp auth without host",
			cfg:      Config{Secret: testAppSecret, SMTPUser: "user", SMTPPass: "pass"},
			contains: []string{"APP_SMTP_HOST"},
		},
		{
			name:     "oauth google missing secret",
			cfg:      Config{Secret: testAppSecret},
			oauth:    StartupOAuthConfig{GoogleID: "g-id"},
			contains: []string{"AUTH_GOOGLE_ID", "AUTH_GOOGLE_SECRET"},
		},
		{
			name:     "oauth github missing id",
			cfg:      Config{Secret: testAppSecret},
			oauth:    StartupOAuthConfig{GitHubSecret: "gh-secret"},
			contains: []string{"AUTH_GITHUB_ID", "AUTH_GITHUB_SECRET"},
		},
		{
			name:     "gowa webhook secret without base url",
			cfg:      Config{Secret: testAppSecret, GowaWebhookSecret: "sec"},
			contains: []string{"APP_GOWA_BASE_URL"},
		},
		{
			name:     "gowa basic user without pass",
			cfg:      Config{Secret: testAppSecret, GowaBaseURL: "https://gowa.example.com", GowaBasicUser: "admin"},
			contains: []string{"APP_GOWA_BASIC_USER", "APP_GOWA_BASIC_PASS"},
		},
		{
			name:     "gowa invalid base url",
			cfg:      Config{Secret: testAppSecret, GowaBaseURL: "ftp://gowa.example.com"},
			contains: []string{"APP_GOWA_BASE_URL"},
		},
		{
			name:     "s3 endpoint without bucket or credentials",
			cfg:      Config{Secret: testAppSecret, S3Endpoint: "https://s3.example.com"},
			contains: []string{"APP_S3_BUCKET", "APP_S3_ACCESS_KEY_ID", "APP_S3_SECRET_ACCESS_KEY"},
		},
		{
			name:     "s3 credentials without endpoint or bucket",
			cfg:      Config{Secret: testAppSecret, S3AccessKeyID: "ak", S3SecretAccessKey: "sk"},
			contains: []string{"APP_S3_ENDPOINT", "APP_S3_BUCKET"},
		},
		{
			name:     "s3 bucket without endpoint or credentials",
			cfg:      Config{Secret: testAppSecret, S3Bucket: "domus"},
			contains: []string{"APP_S3_ENDPOINT", "APP_S3_ACCESS_KEY_ID", "APP_S3_SECRET_ACCESS_KEY"},
		},
		{
			name:     "s3 invalid endpoint url",
			cfg:      Config{Secret: testAppSecret, S3Endpoint: "ftp://s3.example.com", S3Bucket: "domus", S3AccessKeyID: "ak", S3SecretAccessKey: "sk"},
			contains: []string{"endpoint"},
		},
		{
			name:     "s3 invalid bucket name",
			cfg:      Config{Secret: testAppSecret, S3Endpoint: "https://s3.example.com", S3Bucket: "bad/bucket", S3AccessKeyID: "ak", S3SecretAccessKey: "sk"},
			contains: []string{"bucket"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateStartupEnv(tc.cfg, tc.oauth, slog.New(slog.DiscardHandler))
			require.Error(t, err)
			for _, sub := range tc.contains {
				assert.Contains(t, err.Error(), sub)
			}
		})
	}
}

func TestValidateStartupEnv_CollectsAllErrorsAndHandlesNilLogger(t *testing.T) {
	err := ValidateStartupEnv(
		Config{
			SMTPPass: "p",
		},
		StartupOAuthConfig{
			GoogleID:     "gid",
			GitHubSecret: "ghsec",
		},
		nil,
	)
	require.Error(t, err)
	msg := err.Error()
	for _, envVar := range []string{
		"APP_SECRET",
		"APP_SMTP_USER",
		"APP_SMTP_PASS",
		"APP_SMTP_HOST",
		"AUTH_GOOGLE_ID",
		"AUTH_GOOGLE_SECRET",
		"AUTH_GITHUB_ID",
		"AUTH_GITHUB_SECRET",
	} {
		assert.Contains(t, msg, envVar)
	}
}

func TestGetConfig_PublicURL(t *testing.T) {
	t.Setenv("APP_CORS_ORIGINS", "https://cors.example.com")
	t.Setenv("APP_PUBLIC_URL", " https://domus.pkrbt.id/// ")

	cfg, err := GetConfig(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "https://domus.pkrbt.id", cfg.PublicURL)

	t.Setenv("APP_PUBLIC_URL", "")
	cfg, err = GetConfig(context.Background())
	require.NoError(t, err)
	assert.Empty(t, cfg.PublicURL, "PublicURL must never fall back to APP_CORS_ORIGINS")
}
