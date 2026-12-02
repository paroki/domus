package main

import (
	"strings"
	"time"

	"github.com/paroki/domus/internal/agent"
	"github.com/paroki/domus/internal/app"
	"github.com/paroki/domus/internal/cantus"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/klerus"
	"github.com/paroki/domus/internal/liturgi"
	"github.com/paroki/domus/internal/org"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/internal/platform/mailx"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/seed"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/umat"
	"github.com/paroki/domus/internal/user"
	"github.com/spf13/cobra"
)

func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start HTTP server",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			cfg, err := app.GetConfig(ctx)
			if err != nil {
				return err
			}
			logger := app.GetLogger(cfg)
			userCfg, err := user.GetConfig(ctx)
			if err != nil {
				return err
			}
			if err := app.ValidateStartupEnv(cfg, app.StartupOAuthConfig{
				GoogleID:     userCfg.GoogleID,
				GoogleSecret: userCfg.GoogleSecret,
				GitHubID:     userCfg.GitHubID,
				GitHubSecret: userCfg.GitHubSecret,
			}, logger); err != nil {
				return err
			}
			cipher, err := crypt.New(cfg.Secret)
			if err != nil {
				return err
			}

			flush, err := app.InitSentry(cfg)
			if err != nil {
				return err
			}
			defer flush()
			if err := app.RunMigrations(ctx, cfg, logger, agent.EnsureMemorySearchSchema); err != nil {
				return err
			}

			db, sqlDB, _, err := app.OpenDBPool(ctx, cfg)
			if err != nil {
				return err
			}
			defer func() { _ = db.Close() }()

			enforcer, err := authz.NewEnforcer(db)
			if err != nil {
				return err
			}

			var userOpts []user.Option
			if strings.TrimSpace(cfg.SMTPHost) != "" {
				mailer, err := mailx.New(mailx.Config{
					Host: cfg.SMTPHost,
					Port: cfg.SMTPPort,
					User: cfg.SMTPUser,
					Pass: cfg.SMTPPass,
					From: cfg.SMTPFrom,
				})
				if err != nil {
					return err
				}
				userOpts = append(userOpts, user.WithOTPSender(user.NewMailOTPSender(mailer, userCfg.OTPTTL)))
			}
			userFeature := user.New(db, enforcer, userCfg, logger, userOpts...)
			refFeature := ref.New(db, enforcer, userFeature)
			klerusFeature := klerus.New(db, enforcer, userFeature, refFeature)
			refFeature.SetKlerusInUseChecker(klerusFeature)
			tenantFeature := tenant.New(db, enforcer, userFeature, refFeature)
			userFeature.SetParokiTenantDirectory(tenantFeature)
			umatFeature := umat.New(db, enforcer, userFeature, refFeature, cipher, umat.WithTenant(tenantFeature))
			cantusFeature := cantus.New(db, enforcer, userFeature)
			orgCfg, err := org.GetConfig(ctx)
			if err != nil {
				return err
			}
			orgFeature := org.New(db, enforcer, userFeature, refFeature, orgCfg, org.WithUmat(umatFeature), org.WithTenant(tenantFeature))
			userFeature.SetInviteJoiner(orgFeature)
			eventCfg, err := event.GetConfig(ctx)
			if err != nil {
				return err
			}
			eventFeature := event.New(db, enforcer, userFeature, orgFeature, eventCfg, event.WithRef(refFeature), event.WithTenant(tenantFeature))
			liturgiFeature := liturgi.New(db, enforcer, userFeature, orgFeature, eventFeature, liturgi.WithCantus(cantusFeature), liturgi.WithRef(refFeature), liturgi.WithTenant(tenantFeature))
			cantusFeature.SetInUseChecker(liturgiFeature.IsCantusInUse)
			settingStore := setting.NewStore(db, setting.WithCipher(cipher))
			agentFeature := agent.New(
				nil,
				logger,
				agent.WithDB(db),
				agent.WithSQLDB(sqlDB),
				agent.WithUsers(userFeature),
				agent.WithCipher(cipher),
				agent.WithSettings(settingStore),
			)
			userFeature.SetIdentityExtractor(agentFeature)
			userFeature.SetCensusVerifier(umatFeature)
			cantusFeature.SetPartiturExtractor(agentFeature)
			seedFeature := seed.NewFeature(
				sqlDB,
				logger,
				userFeature.AuthenticateMiddleware(),
				userFeature.RequireAuth(),
				userFeature.Require(seed.PermMasterData, authz.ActionRead),
				userFeature.Require(seed.PermMasterData, authz.ActionWrite),
			)
			if err := authz.RegisterFeatures(ctx, enforcer, userFeature, refFeature, klerusFeature, tenantFeature, orgFeature, eventFeature, liturgiFeature, umatFeature, cantusFeature, agentFeature, seedFeature); err != nil {
				return err
			}
			setting.RegisterFeatures(settingStore, userFeature, refFeature, orgFeature, eventFeature, cantusFeature, agentFeature)
			if err := settingStore.Load(ctx); err != nil {
				return err
			}
			settingFeature := setting.NewFeature(
				settingStore,
				userFeature.AuthenticateMiddleware(),
				userFeature.RequireAuth(),
				userFeature.Require(user.PermUsers, authz.ActionRead),
				userFeature.Require(user.PermUsers, authz.ActionWrite),
			)
			if err := userFeature.Bootstrap(ctx); err != nil {
				return err
			}
			if err := refFeature.Bootstrap(ctx); err != nil {
				return err
			}
			eventFeature.StartReminderScheduler(ctx, time.Minute, logger)
			liturgiFeature.StartReminderScheduler(ctx, time.Minute, logger)

			fiberApp := app.GetFiber(cfg, logger, userFeature, refFeature, klerusFeature, tenantFeature, orgFeature, eventFeature, liturgiFeature, umatFeature, cantusFeature, settingFeature, agentFeature, seedFeature)
			return app.New(cfg, fiberApp, logger).Serve(ctx)
		},
	}
}
