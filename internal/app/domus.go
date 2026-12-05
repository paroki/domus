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
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/agent"
	agentdomain "github.com/paroki/domus/internal/agent/domain"
	"github.com/paroki/domus/internal/cantus"
	"github.com/paroki/domus/internal/event"
	"github.com/paroki/domus/internal/klerus"
	"github.com/paroki/domus/internal/liturgi"
	"github.com/paroki/domus/internal/org"
	"github.com/paroki/domus/internal/place"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/internal/platform/gowa"
	"github.com/paroki/domus/internal/platform/mailx"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/seed"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/umat"
	"github.com/paroki/domus/internal/user"
	"github.com/paroki/domus/internal/whatsapp"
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

	runCtx, cancelSchedulers := context.WithCancel(ctx)
	features, eventFeature, liturgiFeature, waCoordinator, err := wireFeatures(bootCtx, runCtx, rc, db, sqlDB, enforcer)
	if err != nil {
		cancelSchedulers()
		return err
	}
	bootCancel()

	var wg sync.WaitGroup
	defer func() {
		cancelSchedulers()
		if waCoordinator != nil || eventFeature != nil {
			drainCtx, drainCancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer drainCancel()
			if waCoordinator != nil {
				if err := waCoordinator.Shutdown(drainCtx); err != nil && rc.logger != nil {
					rc.logger.WarnContext(ctx, "whatsapp coordinator shutdown timed out", "error", err)
				}
			}
			if eventFeature != nil {
				if err := eventFeature.Shutdown(drainCtx); err != nil && rc.logger != nil {
					rc.logger.WarnContext(ctx, "event feature shutdown timed out", "error", err)
				}
			}
		}
		wg.Wait()
	}()

	startTrackedScheduler(&wg, runCtx, time.Minute, "event_reminder", rc.logger, eventFeature.RunReminderTick)
	startTrackedScheduler(&wg, runCtx, time.Minute, "liturgi_reminder", rc.logger, liturgiFeature.RunReminderTick)

	fiberApp := getFiber(rc.cfg, rc.logger, sqlDB.PingContext, features...)
	return New(rc.cfg, fiberApp, rc.logger).Serve(ctx)
}

func wireFeatures(
	ctx context.Context,
	runCtx context.Context,
	rc runtimeConfig,
	db *ent.Client,
	sqlDB *sql.DB,
	enforcer *authz.Enforcer,
) ([]Feature, *event.Feature, *liturgi.Feature, *whatsapp.Coordinator, error) {
	var userOpts []user.Option
	var mailer *mailx.Mailer
	if strings.TrimSpace(rc.cfg.SMTPHost) != "" {
		var err error
		mailer, err = mailx.New(mailx.Config{
			Host: rc.cfg.SMTPHost,
			Port: rc.cfg.SMTPPort,
			User: rc.cfg.SMTPUser,
			Pass: rc.cfg.SMTPPass,
			From: rc.cfg.SMTPFrom,
		})
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("init smtp mailer: %w", err)
		}
		userOpts = append(userOpts, user.WithOTPSender(user.NewMailOTPSender(mailer, rc.userCfg.OTPTTL)))
	}
	var gowaClient *gowa.Client
	if strings.TrimSpace(rc.cfg.GowaBaseURL) != "" {
		var err error
		gowaClient, err = gowa.New(gowa.Config{
			BaseURL:       rc.cfg.GowaBaseURL,
			BasicUser:     rc.cfg.GowaBasicUser,
			BasicPass:     rc.cfg.GowaBasicPass,
			DeviceID:      rc.cfg.GowaDeviceID,
			WebhookSecret: rc.cfg.GowaWebhookSecret,
		})
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("init gowa client: %w", err)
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
	orgOpts := []org.Option{org.WithUmat(umatFeature), org.WithTenant(tenantFeature)}
	if gowaClient != nil {
		orgOpts = append(orgOpts, org.WithGowaClient(gowaClient))
	}
	orgFeature := org.New(db, enforcer, userFeature, refFeature, rc.orgCfg, orgOpts...)
	cantusFeature := cantus.New(db, enforcer, userFeature, orgFeature)
	umatFeature.SetOrgInUseChecker(orgFeature.HasActiveJabatanByUmat)
	userFeature.SetInviteJoiner(orgFeature)
	eventFeature := event.New(
		db,
		enforcer,
		userFeature,
		orgFeature,
		rc.eventCfg,
		event.WithRef(refFeature),
		event.WithTenant(tenantFeature),
		event.WithPublicURL(rc.cfg.PublicURL),
		event.WithCrypt(rc.cipher),
		event.WithGowa(gowaClient),
		event.WithMailer(mailer),
	)
	placeFeature := place.New(db, enforcer, userFeature, orgFeature)
	placeFeature.SetEventInUseChecker(eventFeature.HasPublicEventUsingPlace)
	eventFeature.SetPlaceReader(eventPlaceAdapter{places: placeFeature})
	liturgiFeature := liturgi.New(db, enforcer, userFeature, orgFeature, eventFeature, liturgi.WithRef(refFeature), liturgi.WithTenant(tenantFeature), liturgi.WithPublicURL(rc.cfg.PublicURL))
	cantusFeature.SetMusicLeaderChecker(liturgiFeature.CanManageSetlist)
	cantusFeature.SetSetlistInUseChecker(eventFeature.IsSetlistInUse)
	eventFeature.SetLiturgiRecipientReader(liturgiFeature.ListActivePetugasRecipients)
	eventFeature.SetMusicLeaderChecker(liturgiFeature.CanManageSetlist)
	eventFeature.SetSetlistReader(func(ctx context.Context, parokiID, setlistID uuid.UUID) (string, error) {
		summary, err := cantusFeature.GetSetlistSummary(ctx, parokiID, setlistID)
		if err != nil {
			return "", err
		}
		return summary.Title, nil
	})
	orgFeature.RegisterInUseChecker(eventFeature.IsOrgInUse)
	orgFeature.RegisterInUseChecker(placeFeature.IsOrgInUse)
	orgFeature.RegisterInUseChecker(liturgiFeature.IsOrgInUse)
	orgFeature.RegisterInUseChecker(cantusFeature.IsOrgInUse)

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
	orgFeature.SetWhatsAppUnlinkHook(agentFeature.SoftDeleteOrgGroupSession)
	var waCoordinator *whatsapp.Coordinator
	if gowaClient != nil {
		waCoordinator = whatsapp.NewCoordinator(
			runCtx,
			gowaClient,
			userFeature,
			whatsappOrgAdapter{orgs: orgFeature},
			whatsappAgentAdapter{agent: agentFeature},
			rc.logger,
		)
		userFeature.SetWhatsAppWebhookHandler(waCoordinator.HandleWebhook)
	}
	userFeature.SetIdentityExtractor(agentFeature)
	userFeature.SetCensusVerifier(umatFeature)
	cantusFeature.SetPartiturExtractor(agentFeature)

	if strings.TrimSpace(rc.cfg.S3Endpoint) != "" {
		s3Client, err := s3x.New(s3x.Config{
			Endpoint:        rc.cfg.S3Endpoint,
			Region:          rc.cfg.S3Region,
			Bucket:          rc.cfg.S3Bucket,
			AccessKeyID:     rc.cfg.S3AccessKeyID,
			SecretAccessKey: rc.cfg.S3SecretAccessKey,
			ForcePathStyle:  true,
		})
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("init s3 client: %w", err)
		}
		if err := s3Client.EnsureBucket(ctx); err != nil {
			return nil, nil, nil, nil, fmt.Errorf("ensure s3 bucket %q: %w", rc.cfg.S3Bucket, err)
		}
		cantusFeature.SetS3Client(s3Client)
		eventFeature.SetS3Client(s3Client)
		umatFeature.SetS3Client(s3Client)
		agentFeature.SetS3Client(s3Client)
		orgFeature.SetS3Client(s3Client)
		refFeature.SetS3Client(s3Client)
	}

	seedFeature := seed.NewFeature(
		sqlDB,
		rc.logger,
		userFeature.AuthenticateMiddleware(),
		userFeature.RequireAuth(),
		userFeature.Require(seed.PermMasterData, authz.ActionRead),
		userFeature.Require(seed.PermMasterData, authz.ActionWrite),
	)

	if err := authz.RegisterFeatures(ctx, enforcer, userFeature, refFeature, klerusFeature, tenantFeature, orgFeature, eventFeature, placeFeature, liturgiFeature, umatFeature, cantusFeature, agentFeature, seedFeature); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("register authz features: %w", err)
	}
	setting.RegisterFeatures(settingStore, userFeature, refFeature, orgFeature, agentFeature)
	if err := settingStore.Load(ctx); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("load settings: %w", err)
	}

	settingFeature := setting.NewFeature(
		settingStore,
		userFeature.AuthenticateMiddleware(),
		userFeature.RequireAuth(),
		userFeature.Require(user.PermUsers, authz.ActionRead),
		userFeature.Require(user.PermUsers, authz.ActionWrite),
	)

	if err := userFeature.Bootstrap(ctx); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("bootstrap user feature: %w", err)
	}
	if err := refFeature.Bootstrap(ctx); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("bootstrap ref feature: %w", err)
	}

	features := []Feature{
		userFeature,
		refFeature,
		klerusFeature,
		tenantFeature,
		orgFeature,
		eventFeature,
		placeFeature,
		liturgiFeature,
		umatFeature,
		cantusFeature,
		settingFeature,
		agentFeature,
		seedFeature,
	}
	return features, eventFeature, liturgiFeature, waCoordinator, nil
}

type eventPlaceAdapter struct {
	places *place.Feature
}

func (a eventPlaceAdapter) GetPlaceForEvent(ctx context.Context, p authx.Principal, placeID uuid.UUID, includeDeleted bool) (*event.PlaceInfo, error) {
	pl, err := a.places.GetPlaceForEvent(ctx, p, placeID, includeDeleted)
	if err != nil {
		return nil, err
	}
	return &event.PlaceInfo{
		ID:           pl.ID,
		OrgID:        pl.OrgID,
		Visibility:   pl.Visibility,
		Name:         pl.Name,
		Address:      pl.Address,
		Latitude:     pl.Latitude,
		Longitude:    pl.Longitude,
		RadiusMeters: pl.RadiusMeters,
		MapURL:       pl.MapURL,
		Deleted:      pl.DeletedAt != nil,
	}, nil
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

type whatsappOrgAdapter struct {
	orgs *org.Feature
}

func (a whatsappOrgAdapter) LookupActiveBindCode(ctx context.Context, code string) (uuid.UUID, uuid.UUID, error) {
	return a.orgs.LookupActiveBindCode(ctx, code)
}

func (a whatsappOrgAdapter) RedeemWhatsAppBindCode(ctx context.Context, code, groupJID string, actorUserID uuid.UUID) (uuid.UUID, uuid.UUID, string, error) {
	return a.orgs.RedeemWhatsAppBindCode(ctx, code, groupJID, actorUserID)
}

func (a whatsappOrgAdapter) GetByWhatsAppGroupJID(ctx context.Context, groupJID string) (*whatsapp.OrgInfo, error) {
	o, err := a.orgs.GetByWhatsAppGroupJID(ctx, groupJID)
	if err != nil || o == nil {
		return nil, err
	}
	info := &whatsapp.OrgInfo{
		ID:       o.ID,
		ParokiID: o.ParokiID,
		Jenis:    o.Jenis,
		Name:     o.Name,
	}
	if o.Description != nil {
		info.Description = *o.Description
	}
	if o.WhatsAppAgentPrompt != nil {
		info.WhatsAppAgentPrompt = *o.WhatsAppAgentPrompt
	}
	return info, nil
}

func (a whatsappOrgAdapter) IsMember(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	return a.orgs.IsMember(ctx, orgID, userID)
}

type whatsappAgentAdapter struct {
	agent *agent.Feature
}

func (a whatsappAgentAdapter) ExecuteGroupTurn(ctx context.Context, p authx.Principal, req whatsapp.GroupTurnRequest) (string, error) {
	recent := make([]agentdomain.RecentGroupMessage, len(req.RecentMessages))
	for i, m := range req.RecentMessages {
		recent[i] = agentdomain.RecentGroupMessage{
			SenderName: m.SenderName,
			Content:    m.Content,
			Timestamp:  m.Timestamp,
			IsFromBot:  m.IsFromBot,
		}
	}
	var quoted *agentdomain.QuotedMessage
	if req.Quoted != nil {
		quoted = &agentdomain.QuotedMessage{
			SenderName: req.Quoted.SenderName,
			Content:    req.Quoted.Content,
		}
	}
	attachments := make([]agentdomain.ChatAttachmentInput, len(req.Attachments))
	for i, att := range req.Attachments {
		attachments[i] = agentdomain.ChatAttachmentInput{
			Filename:  att.Filename,
			MimeType:  att.MimeType,
			SizeBytes: att.SizeBytes,
			S3Key:     att.S3Key,
		}
	}
	return a.agent.ExecuteGroupTurn(ctx, p, agentdomain.GroupTurnRequest{
		OrgID:          req.OrgID,
		OrgName:        req.OrgName,
		OrgJenis:       req.OrgJenis,
		OrgDescription: req.OrgDescription,
		OrgAgentPrompt: req.OrgAgentPrompt,
		SenderName:     req.SenderName,
		MessageID:      req.MessageID,
		Text:           req.Text,
		Quoted:         quoted,
		RecentMessages: recent,
		Attachments:    attachments,
	})
}

func (a whatsappAgentAdapter) UploadGroupFile(ctx context.Context, p authx.Principal, filename string, data []byte) (whatsapp.UploadedFile, error) {
	res, err := a.agent.UploadGroupFile(ctx, p, filename, data)
	if err != nil {
		return whatsapp.UploadedFile{}, err
	}
	return whatsapp.UploadedFile{
		Filename:  res.Filename,
		MimeType:  res.MimeType,
		SizeBytes: res.SizeBytes,
		S3Key:     res.S3Key,
	}, nil
}
