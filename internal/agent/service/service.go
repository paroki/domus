package service

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/cloudwego/eino/components/model"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/agentprovider"
	"github.com/paroki/domus/internal/agent/domain"
	"github.com/paroki/domus/internal/agent/driver"
	"github.com/paroki/domus/internal/agent/repo"
	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/platform/setting"
)

const (
	settingModelGabriel   = "agent.model.gabriel"
	settingModelEmbedding = "agent.model.embedding"
	settingModelVision    = "agent.model.vision"
)

// ChatModelFactory constructs a ToolCallingChatModel for a resolved provider and model ID.
type ChatModelFactory func(ctx context.Context, provider, baseURL, apiKey, modelID string) (model.ToolCallingChatModel, error)

// Service implements business logic for agent sessions, messages, and long-term memories.
type Service struct {
	repo         *repo.Repository
	db           *ent.Client
	drivers      *driver.Registry
	cipher       *crypt.Cipher
	settings     *setting.Store
	mcpServer    *mcp.Server
	s3Mu         sync.RWMutex
	s3Client     *s3x.Client
	logger       *slog.Logger
	chatFactory  ChatModelFactory
	sessionMu    sync.Mutex
	busySessions map[uuid.UUID]*sessionLock
	extractSem   chan struct{}
}

// New constructs an agent Service.
func New(
	r *repo.Repository,
	db *ent.Client,
	drivers *driver.Registry,
	cipher *crypt.Cipher,
	settings *setting.Store,
	logger *slog.Logger,
) *Service {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Service{
		repo:         r,
		db:           db,
		drivers:      drivers,
		cipher:       cipher,
		settings:     settings,
		logger:       logger,
		busySessions: make(map[uuid.UUID]*sessionLock),
		extractSem:   make(chan struct{}, 2),
	}
}

// SetMCPServer binds the shared in-process MCP server for agent tool execution.
func (s *Service) SetMCPServer(srv *mcp.Server) {
	s.mcpServer = srv
}

// SetChatModelFactory overrides chat model creation (intended for unit tests with fake models).
func (s *Service) SetChatModelFactory(fn ChatModelFactory) {
	s.chatFactory = fn
}

// SetS3Client sets or clears the active S3 client used for agent chat file uploads.
func (s *Service) SetS3Client(c *s3x.Client) {
	s.s3Mu.Lock()
	defer s.s3Mu.Unlock()
	s.s3Client = c
}

func (s *Service) getS3Client() *s3x.Client {
	s.s3Mu.RLock()
	defer s.s3Mu.RUnlock()
	return s.s3Client
}

// GetStatus reports whether Gabriel is configured with a valid provider and API key.
func (s *Service) GetStatus(ctx context.Context) domain.AgentStatusResponse {
	_, _, _, err := s.resolveSettingModel(ctx, settingModelGabriel, false)
	return domain.AgentStatusResponse{Enabled: err == nil}
}

func (s *Service) resolveSettingModel(ctx context.Context, key string, fallbackToGabriel bool) (*ent.AgentProvider, string, string, error) {
	if s.settings == nil || s.db == nil {
		return nil, "", "", domain.ErrProviderUnavailable
	}
	raw := strings.TrimSpace(s.settings.Get(key))
	if raw == "" && fallbackToGabriel && key != settingModelGabriel {
		raw = strings.TrimSpace(s.settings.Get(settingModelGabriel))
	}
	if raw == "" {
		return nil, "", "", domain.ErrProviderUnavailable
	}
	provPart, modelID, ok := strings.Cut(raw, ":")
	if !ok || strings.TrimSpace(modelID) == "" {
		return nil, "", "", domain.ErrProviderUnavailable
	}
	provID, err := uuid.Parse(strings.TrimSpace(provPart))
	if err != nil {
		return nil, "", "", domain.ErrProviderUnavailable
	}
	prov, plainKey, err := s.loadProviderWithKey(ctx, provID)
	if err != nil {
		if fallbackToGabriel && key != settingModelGabriel {
			return s.resolveSettingModel(ctx, settingModelGabriel, false)
		}
		return nil, "", "", err
	}
	return prov, plainKey, strings.TrimSpace(modelID), nil
}

func (s *Service) loadProviderWithKey(ctx context.Context, provID uuid.UUID) (*ent.AgentProvider, string, error) {
	row, err := s.db.AgentProvider.Query().Where(agentprovider.IDEQ(provID)).Only(ctx)
	if err != nil {
		return nil, "", domain.ErrProviderUnavailable
	}
	plainKey := row.APIKey
	if s.cipher != nil && strings.HasPrefix(plainKey, crypt.StringPrefixV1) {
		decrypted, err := s.cipher.DecryptString(plainKey)
		if err != nil {
			return nil, "", domain.ErrProviderUnavailable
		}
		plainKey = decrypted
	}
	if strings.TrimSpace(plainKey) == "" {
		return nil, "", domain.ErrProviderUnavailable
	}
	return row, plainKey, nil
}

func (s *Service) embedTextBestEffort(ctx context.Context, text string) []float32 {
	if s.settings == nil || s.db == nil || s.drivers == nil {
		return nil
	}
	raw := strings.TrimSpace(s.settings.Get(settingModelEmbedding))
	if raw == "" {
		return nil
	}
	provPart, modelID, ok := strings.Cut(raw, ":")
	if !ok || strings.TrimSpace(modelID) == "" {
		return nil
	}
	provID, err := uuid.Parse(strings.TrimSpace(provPart))
	if err != nil {
		return nil
	}
	row, err := s.db.AgentProvider.Query().Where(agentprovider.IDEQ(provID)).Only(ctx)
	if err != nil {
		s.logger.WarnContext(ctx, "embedding provider lookup failed; falling back to BM25-only", "providerId", provID, "err", err)
		return nil
	}
	plainKey := row.APIKey
	if s.cipher != nil && strings.HasPrefix(plainKey, crypt.StringPrefixV1) {
		decrypted, err := s.cipher.DecryptString(plainKey)
		if err != nil {
			s.logger.WarnContext(ctx, "embedding API key decrypt failed; falling back to BM25-only", "providerId", provID, "err", err)
			return nil
		}
		plainKey = decrypted
	}
	return s.drivers.EmbedTextBestEffort(ctx, string(row.Provider), row.BaseURL, plainKey, strings.TrimSpace(modelID), text, s.logger)
}

func (s *Service) resolveDefaultGabrielModel(ctx context.Context) (*uuid.UUID, string) {
	if s.settings == nil || s.db == nil {
		return nil, ""
	}
	raw := strings.TrimSpace(s.settings.Get(settingModelGabriel))
	if raw == "" {
		return nil, ""
	}
	provPart, modelID, ok := strings.Cut(raw, ":")
	if !ok || strings.TrimSpace(modelID) == "" {
		return nil, ""
	}
	provID, err := uuid.Parse(strings.TrimSpace(provPart))
	if err != nil {
		return nil, ""
	}
	exists, err := s.db.AgentProvider.Query().Where(agentprovider.IDEQ(provID)).Exist(ctx)
	if err != nil || !exists {
		return nil, ""
	}
	return &provID, strings.TrimSpace(modelID)
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return httpx.DefaultLimit
	}
	if limit > httpx.MaxLimit {
		return httpx.MaxLimit
	}
	return limit
}
