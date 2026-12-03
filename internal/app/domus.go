package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/agent"
	"github.com/paroki/domus/internal/cantus"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/klerus"
	"github.com/paroki/domus/internal/liturgi"
	"github.com/paroki/domus/internal/org"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/mailx"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/seed"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/umat"
	"github.com/paroki/domus/internal/user"
)

// ponytail: fixed 30s startup timeout; expose APP_STARTUP_TIMEOUT if large migrations need more time.
const startupTimeout = 30 * time.Second

type Domus struct {
	cfg    Config
	fiber  *fiber.App
	logger *slog.Logger
}

func New(cfg Config, fiber *fiber.App, logger *slog.Logger) *Domus {
	return &Domus{
		cfg,
		fiber,
		logger,
	}
}

func (d *Domus) Serve(ctx context.Context) error {
	// ponytail: bind all interfaces and fixed 10s shutdown timeout; add APP_HOST/APP_SHUTDOWN_TIMEOUT to Config when needed.
	addr := net.JoinHostPort("0.0.0.0", d.cfg.Port)
	d.logger.InfoContext(ctx, "starting server", "addr", addr)
	return d.fiber.Listen(addr, fiber.ListenConfig{
		DisableStartupMessage: true,
		GracefulContext:       ctx,
		ShutdownTimeout:       10 * time.Second,
	})
}

type runtimeConfig struct {
	cfg      Config
	userCfg  user.Config
	orgCfg   org.Config
	eventCfg event.Config
	logger   *slog.Logger
	cipher   *crypt.Cipher
}

func loadRuntimeConfig(ctx context.Context) (runtimeConfig, error) {
	cfg, err := GetConfig(ctx)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("load app config: %w", err)
	}
	logger := GetLogger(cfg)

	userCfg, err := user.GetConfig(ctx)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("load user config: %w", err)
	}
	orgCfg, err := org.GetConfig(ctx)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("load org config: %w", err)
	}
	eventCfg, err := event.GetConfig(ctx)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("load event config: %w", err)
	}

	if err := ValidateStartupEnv(cfg, StartupOAuthConfig{
		GoogleID:     userCfg.GoogleID,
		GoogleSecret: userCfg.GoogleSecret,
		GitHubID:     userCfg.GitHubID,
		GitHubSecret: userCfg.GitHubSecret,
	}, logger); err != nil {
		return runtimeConfig{}, fmt.Errorf("validate startup env: %w", err)
	}

	cipher, err := crypt.New(cfg.Secret)
	if err != nil {
		return runtimeConfig{}, fmt.Errorf("init cipher: %w", err)
	}

	return runtimeConfig{
		cfg:      cfg,
		userCfg:  userCfg,
		orgCfg:   orgCfg,
		eventCfg: eventCfg,
		logger:   logger,
		cipher:   cipher,
	}, nil
}

// Serve loads and validates configuration, initializes infrastructure and domain
// features, starts tracked background schedulers, and runs the HTTP server until
// ctx is canceled.
func Serve(ctx context.Context) error {
	rc, err := loadRuntimeConfig(ctx)
	if err != nil {
		return err
	}

	flush, err := InitSentry(rc.cfg)
	if err != nil {
		return fmt.Errorf("init sentry: %w", err)
	}
	defer flush()

	bootCtx, bootCancel := context.WithTimeout(ctx, startupTimeout)
	defer bootCancel()

	if err := RunMigrations(bootCtx, rc.cfg, rc.logger, agent.EnsureMemorySearchSchema); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	db, sqlDB, _, err := OpenDBPool(bootCtx, rc.cfg)
	if err != nil {
		return fmt.Errorf("open db pool: %w", err)
	}
	defer func() { _ = db.Close() }()

	enforcer, err := authz.NewEnforcer(db)
	if err != nil {
		return fmt.Errorf("init authz enforcer: %w", err)
	}

	features, eventFeature, liturgiFeature, err := wireFeatures(bootCtx, rc, db, sqlDB, enforcer)
	if err != nil {
		return err
	}
	bootCancel()

	runCtx, cancelSchedulers := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() {
		cancelSchedulers()
		wg.Wait()
	}()

	startTrackedScheduler(&wg, runCtx, time.Minute, "event_reminder", rc.logger, eventFeature.RunReminderTick)
	startTrackedScheduler(&wg, runCtx, time.Minute, "liturgi_reminder", rc.logger, liturgiFeature.RunReminderTick)

	fiberApp := getFiber(rc.cfg, rc.logger, sqlDB.PingContext, features...)
	return New(rc.cfg, fiberApp, rc.logger).Serve(ctx)
}

func wireFeatures(
	ctx context.Context,
	rc runtimeConfig,
	db *ent.Client,
	sqlDB *sql.DB,
	enforcer *authz.Enforcer,
) ([]Feature, *event.Feature, *liturgi.Feature, error) {
	var userOpts []user.Option
	if strings.TrimSpace(rc.cfg.SMTPHost) != "" {
		mailer, err := mailx.New(mailx.Config{
			Host: rc.cfg.SMTPHost,
			Port: rc.cfg.SMTPPort,
			User: rc.cfg.SMTPUser,
			Pass: rc.cfg.SMTPPass,
			From: rc.cfg.SMTPFrom,
		})
		if err != nil {
			return nil, nil, nil, fmt.Errorf("init smtp mailer: %w", err)
		}
		userOpts = append(userOpts, user.WithOTPSender(user.NewMailOTPSender(mailer, rc.userCfg.OTPTTL)))
	}
	if strings.TrimSpace(rc.cfg.GowaBaseURL) != "" {
		gowaClient, err := gowa.New(gowa.Config{
			BaseURL:       rc.cfg.GowaBaseURL,
			BasicUser:     rc.cfg.GowaBasicUser,
			BasicPass:     rc.cfg.GowaBasicPass,
			DeviceID:      rc.cfg.GowaDeviceID,
			WebhookSecret: rc.cfg.GowaWebhookSecret,
		})
		if err != nil {
			return nil, nil, nil, fmt.Errorf("init gowa client: %w", err)
		}
		userOpts = append(userOpts, user.WithGowaClient(gowaClient))
	}

	userFeature := user.New(db, enforcer, rc.userCfg, rc.logger, userOpts...)
	refFeature := ref.New(db, enforcer, userFeature)
	klerusFeature := klerus.New(db, enforcer, userFeature, refFeature)
	refFeature.SetKlerusInUseChecker(klerusFeature)
	refFeature.RegisterLookupInUseChecker(klerusFeature.IsLookupInUse)
	tenantFeature := tenant.New(db, enforcer, userFeature, refFeature)
	userFeature.SetParokiTenantDirectory(tenantFeature)
	umatFeature := umat.New(db, enforcer, userFeature, refFeature, rc.cipher, umat.WithTenant(tenantFeature))
	refFeature.RegisterLookupInUseChecker(umatFeature.IsLookupInUse)
	cantusFeature := cantus.New(db, enforcer, userFeature)
	orgFeature := org.New(db, enforcer, userFeature, refFeature, rc.orgCfg, org.WithUmat(umatFeature), org.WithTenant(tenantFeature))
	umatFeature.SetOrgInUseChecker(orgFeature.HasActiveJabatanByUmat)
	userFeature.SetInviteJoiner(orgFeature)
	eventFeature := event.New(db, enforcer, userFeature, orgFeature, rc.eventCfg, event.WithRef(refFeature), event.WithTenant(tenantFeature))
	liturgiFeature := liturgi.New(db, enforcer, userFeature, orgFeature, eventFeature, liturgi.WithCantus(cantusFeature), liturgi.WithRef(refFeature), liturgi.WithTenant(tenantFeature))
	eventFeature.SetLiturgiRecipientReader(liturgiFeature.ListActivePetugasRecipients)
	cantusFeature.SetInUseChecker(liturgiFeature.IsCantusInUse)
	orgFeature.RegisterInUseChecker(eventFeature.IsOrgInUse)
	orgFeature.RegisterInUseChecker(liturgiFeature.IsOrgInUse)

	settingStore := setting.NewStore(db, setting.WithCipher(rc.cipher))
	agentFeature := agent.New(
		nil,
		rc.logger,
		agent.WithDB(db),
		agent.WithSQLDB(sqlDB),
		agent.WithUsers(userFeature),
		agent.WithCipher(rc.cipher),
		agent.WithSettings(settingStore),
	)
	userFeature.SetIdentityExtractor(agentFeature)
	userFeature.SetCensusVerifier(umatFeature)
	cantusFeature.SetPartiturExtractor(agentFeature)

	seedFeature := seed.NewFeature(
		sqlDB,
		rc.logger,
		userFeature.AuthenticateMiddleware(),
		userFeature.RequireAuth(),
		userFeature.Require(seed.PermMasterData, authz.ActionRead),
		userFeature.Require(seed.PermMasterData, authz.ActionWrite),
	)

	if err := authz.RegisterFeatures(ctx, enforcer, userFeature, refFeature, klerusFeature, tenantFeature, orgFeature, eventFeature, liturgiFeature, umatFeature, cantusFeature, agentFeature, seedFeature); err != nil {
		return nil, nil, nil, fmt.Errorf("register authz features: %w", err)
	}
	setting.RegisterFeatures(settingStore, userFeature, refFeature, orgFeature, eventFeature, cantusFeature, umatFeature, agentFeature)
	if err := settingStore.Load(ctx); err != nil {
		return nil, nil, nil, fmt.Errorf("load settings: %w", err)
	}

	settingFeature := setting.NewFeature(
		settingStore,
		userFeature.AuthenticateMiddleware(),
		userFeature.RequireAuth(),
		userFeature.Require(user.PermUsers, authz.ActionRead),
		userFeature.Require(user.PermUsers, authz.ActionWrite),
	)

	if err := userFeature.Bootstrap(ctx); err != nil {
		return nil, nil, nil, fmt.Errorf("bootstrap user feature: %w", err)
	}
	if err := refFeature.Bootstrap(ctx); err != nil {
		return nil, nil, nil, fmt.Errorf("bootstrap ref feature: %w", err)
	}

	features := []Feature{
		userFeature,
		refFeature,
		klerusFeature,
		tenantFeature,
		orgFeature,
		eventFeature,
		liturgiFeature,
		umatFeature,
		cantusFeature,
		settingFeature,
		agentFeature,
		seedFeature,
	}
	return features, eventFeature, liturgiFeature, nil
}

func startTrackedScheduler(
	wg *sync.WaitGroup,
	ctx context.Context,
	interval time.Duration,
	name string,
	logger *slog.Logger,
	tick func(context.Context, time.Time) error,
) {
	if interval <= 0 {
		interval = time.Minute
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case tickAt := <-ticker.C:
				runSafeTick(ctx, name, logger, tick, tickAt)
			}
		}
	}()
}

func runSafeTick(ctx context.Context, name string, logger *slog.Logger, tick func(context.Context, time.Time) error, tickAt time.Time) {
	defer func() {
		if r := recover(); r != nil && logger != nil {
			logger.ErrorContext(ctx, "scheduler tick panicked", "scheduler", name, "panic", r)
		}
	}()
	if err := tick(ctx, tickAt); err != nil && logger != nil {
		logger.WarnContext(ctx, "scheduler tick failed", "scheduler", name, "error", err)
	}
}
