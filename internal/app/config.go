package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/sethvargo/go-envconfig/v2"
)

type Config struct {
	Port        string     `env:"APP_PORT, default=8080"`
	LogLevel    slog.Level `env:"APP_LOG_LEVEL, default=info"`
	LogFile     string     `env:"APP_LOG_FILE"`
	DatabaseURL string     `env:"APP_DB_URL, default=postgres://domus:domus@localhost:5432/domus?sslmode=disable"`
	AutoMigrate bool       `env:"APP_AUTO_MIGRATE, default=false"`
	Secret      string     `env:"APP_SECRET"`
	CORSOrigins string     `env:"APP_CORS_ORIGINS"`
	PublicURL   string     `env:"APP_PUBLIC_URL"`

	// Sentry is disabled when APP_SENTRY_DSN is empty.
	SentryDSN         string `env:"APP_SENTRY_DSN"`
	SentryEnvironment string `env:"APP_SENTRY_ENVIRONMENT, default=development"`
	SentryRelease     string `env:"APP_SENTRY_RELEASE"`

	// SMTP is disabled when APP_SMTP_HOST is empty (disables email OTP channel).
	SMTPHost string `env:"APP_SMTP_HOST"`
	SMTPPort int    `env:"APP_SMTP_PORT, default=587"`
	SMTPUser string `env:"APP_SMTP_USER"`
	SMTPPass string `env:"APP_SMTP_PASS"`
	SMTPFrom string `env:"APP_SMTP_FROM, default=Domus <no-reply@example.com>"`

	// GOWA is disabled when APP_GOWA_BASE_URL is empty (disables WhatsApp OTP & notifications).
	GowaBaseURL       string `env:"APP_GOWA_BASE_URL"`
	GowaBasicUser     string `env:"APP_GOWA_BASIC_USER"`
	GowaBasicPass     string `env:"APP_GOWA_BASIC_PASS"`
	GowaDeviceID      string `env:"APP_GOWA_DEVICE_ID"`
	GowaWebhookSecret string `env:"APP_GOWA_WEBHOOK_SECRET"`

	// S3 is disabled when APP_S3_ENDPOINT is empty (disables media uploads).
	S3Endpoint        string `env:"APP_S3_ENDPOINT"`
	S3Bucket          string `env:"APP_S3_BUCKET"`
	S3Region          string `env:"APP_S3_REGION, default=us-east-1"`
	S3AccessKeyID     string `env:"APP_S3_ACCESS_KEY_ID"`
	S3SecretAccessKey string `env:"APP_S3_SECRET_ACCESS_KEY"`
}

// StartupOAuthConfig carries OAuth2 credentials checked during startup env validation.
type StartupOAuthConfig struct {
	GoogleID     string
	GoogleSecret string
	GitHubID     string
	GitHubSecret string
}

// ValidateStartupEnv validates optional integration environment variable groups,
// failing fast on partial configurations and logging warnings when fully disabled.
func ValidateStartupEnv(cfg Config, oauth StartupOAuthConfig, logger *slog.Logger) error {
	if logger == nil {
		logger = slog.Default()
	}

	var errs []error

	if _, err := crypt.New(cfg.Secret); err != nil {
		errs = append(errs, fmt.Errorf("invalid APP_SECRET: %w", err))
	}

	// SMTP allows host alone, but auth credentials require user+pass+host.
	errs = append(errs, validateHostWithOptionalAuth(
		"smtp",
		cfg.SMTPHost, "APP_SMTP_HOST",
		cfg.SMTPUser, "APP_SMTP_USER",
		cfg.SMTPPass, "APP_SMTP_PASS",
		"optional integration disabled; email OTP channel disabled",
		logger,
	)...)

	errs = append(errs, validateGowaConfig(cfg, logger)...)
	errs = append(errs, validateS3Config(cfg, logger)...)

	// OAuth2 pairs require both client ID and secret when either is set.
	errs = append(errs, validateOAuthPair("oauth_google", oauth.GoogleID, "AUTH_GOOGLE_ID", oauth.GoogleSecret, "AUTH_GOOGLE_SECRET", logger)...)
	errs = append(errs, validateOAuthPair("oauth_github", oauth.GitHubID, "AUTH_GITHUB_ID", oauth.GitHubSecret, "AUTH_GITHUB_SECRET", logger)...)

	return errors.Join(errs...)
}

func validateHostWithOptionalAuth(
	integration, hostVal, hostEnv, userVal, userEnv, passVal, passEnv, disabledMsg string,
	logger *slog.Logger,
) []error {
	hasHost := strings.TrimSpace(hostVal) != ""
	hasUser := strings.TrimSpace(userVal) != ""
	hasPass := strings.TrimSpace(passVal) != ""

	var errs []error

	if hasUser != hasPass {
		errs = append(errs, fmt.Errorf("partial %s configuration: both %s and %s must be set together", integration, userEnv, passEnv))
	}
	if (hasUser || hasPass) && !hasHost {
		errs = append(errs, fmt.Errorf("partial %s configuration: %s is required when %s or %s is set", integration, hostEnv, userEnv, passEnv))
	}
	if !hasHost && !hasUser && !hasPass {
		logger.Warn(disabledMsg, "integration", integration, "missing_env", []string{hostEnv})
	}
	return errs
}

func validateOAuthPair(integration, idVal, idEnv, secretVal, secretEnv string, logger *slog.Logger) []error {
	hasID := strings.TrimSpace(idVal) != ""
	hasSecret := strings.TrimSpace(secretVal) != ""
	if hasID != hasSecret {
		return []error{fmt.Errorf("partial %s configuration: both %s and %s must be set together", integration, idEnv, secretEnv)}
	}
	if !hasID && !hasSecret {
		logger.Warn("optional integration disabled", "integration", integration, "missing_env", []string{idEnv, secretEnv})
	}
	return nil
}

func validateGowaConfig(cfg Config, logger *slog.Logger) []error {
	hasBase := strings.TrimSpace(cfg.GowaBaseURL) != ""
	hasUser := strings.TrimSpace(cfg.GowaBasicUser) != ""
	hasPass := strings.TrimSpace(cfg.GowaBasicPass) != ""
	hasExtra := strings.TrimSpace(cfg.GowaDeviceID) != "" ||
		strings.TrimSpace(cfg.GowaWebhookSecret) != ""

	if !hasBase && !hasUser && !hasPass && !hasExtra {
		logger.Warn("optional integration disabled; whatsapp OTP channel disabled", "integration", "gowa", "missing_env", []string{"APP_GOWA_BASE_URL"})
		return nil
	}

	var errs []error
	if !hasBase {
		errs = append(errs, errors.New("partial gowa configuration: APP_GOWA_BASE_URL is required when GOWA env vars are set"))
	} else if _, err := gowa.New(gowa.Config{BaseURL: cfg.GowaBaseURL}); err != nil {
		errs = append(errs, fmt.Errorf("invalid APP_GOWA_BASE_URL: %w", err))
	}
	if hasUser != hasPass {
		errs = append(errs, errors.New("partial gowa configuration: both APP_GOWA_BASIC_USER and APP_GOWA_BASIC_PASS must be set together"))
	}
	return errs
}

func validateS3Config(cfg Config, logger *slog.Logger) []error {
	hasEndpoint := strings.TrimSpace(cfg.S3Endpoint) != ""
	hasBucket := strings.TrimSpace(cfg.S3Bucket) != ""
	hasAccessKey := strings.TrimSpace(cfg.S3AccessKeyID) != ""
	hasSecretKey := strings.TrimSpace(cfg.S3SecretAccessKey) != ""

	if !hasEndpoint && !hasBucket && !hasAccessKey && !hasSecretKey {
		logger.Warn("optional integration disabled; S3 media upload disabled", "integration", "s3", "missing_env", []string{"APP_S3_ENDPOINT", "APP_S3_BUCKET", "APP_S3_ACCESS_KEY_ID", "APP_S3_SECRET_ACCESS_KEY"})
		return nil
	}

	var errs []error
	if !hasEndpoint {
		errs = append(errs, errors.New("partial s3 configuration: APP_S3_ENDPOINT is required when S3 env vars are set"))
	}
	if !hasBucket {
		errs = append(errs, errors.New("partial s3 configuration: APP_S3_BUCKET is required when S3 env vars are set"))
	}
	if !hasAccessKey {
		errs = append(errs, errors.New("partial s3 configuration: APP_S3_ACCESS_KEY_ID is required when S3 env vars are set"))
	}
	if !hasSecretKey {
		errs = append(errs, errors.New("partial s3 configuration: APP_S3_SECRET_ACCESS_KEY is required when S3 env vars are set"))
	}
	if len(errs) == 0 {
		if _, err := s3x.New(s3x.Config{
			Endpoint:        cfg.S3Endpoint,
			Region:          cfg.S3Region,
			Bucket:          cfg.S3Bucket,
			AccessKeyID:     cfg.S3AccessKeyID,
			SecretAccessKey: cfg.S3SecretAccessKey,
			ForcePathStyle:  true,
		}); err != nil {
			errs = append(errs, fmt.Errorf("invalid S3 configuration: %w", err))
		}
	}
	return errs
}

func GetConfig(ctx context.Context) (Config, error) {
	var cfg Config
	err := envconfig.Process(ctx, &cfg)
	cfg.PublicURL = strings.TrimRight(strings.TrimSpace(cfg.PublicURL), "/")
	return cfg, err
}
