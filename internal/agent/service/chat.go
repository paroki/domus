package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/cantus"
	"github.com/paroki/domus/ent/cantussetlist"
	"github.com/paroki/domus/ent/event"
	"github.com/paroki/domus/ent/keluarga"
	"github.com/paroki/domus/ent/organization"
	"github.com/paroki/domus/ent/paroki"
	"github.com/paroki/domus/ent/tenant"
	"github.com/paroki/domus/ent/umat"
	entuser "github.com/paroki/domus/ent/user"
	"github.com/paroki/domus/internal/agent/domain"
	"github.com/paroki/domus/internal/agent/driver"
	"github.com/paroki/domus/internal/agent/prompts"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/errx"
	"github.com/paroki/domus/internal/platform/mcpx"
	"github.com/paroki/domus/internal/platform/s3x"
)

const (
	maxChatMessageRunes = 16000
	maxSessionTitleRune = 60
	maxInlineTextBytes  = 64 * 1024

	settingModelMikael    = "agent.model.mikael"
	settingModelRafael    = "agent.model.rafael"
	settingModelYosef     = "agent.model.yosef"
	settingModelGregorius = "agent.model.gregorius"
	settingModelSesilia   = "agent.model.sesilia"
	settingPromptGab      = "agent.prompt.gabriel"
	settingPromptMik      = "agent.prompt.mikael"
	settingPromptRaf      = "agent.prompt.rafael"
	settingPromptYos      = "agent.prompt.yosef"
	settingPromptGreg     = "agent.prompt.gregorius"
	settingPromptSes      = "agent.prompt.sesilia"
	chatTurnTimeout       = 3 * time.Minute
	chatKeepalivePeriod   = 15 * time.Second
)

type resolvedModelConfig struct {
	provider *ent.AgentProvider
	plainKey string
	modelID  string
}

// ChatTurnPrep holds all validated state and resolved dependencies prepared before opening SSE.
type ChatTurnPrep struct {
	Principal       authx.Principal
	SessionID       *uuid.UUID
	LockedSessionID uuid.UUID
	SessionTitle    string
	Message         string
	Attachments     []domain.ChatAttachmentInput
	GabrielModel    resolvedModelConfig
	MikaelModel     resolvedModelConfig
	RafaelModel     resolvedModelConfig
	YosefModel      resolvedModelConfig
	GregoriusModel  resolvedModelConfig
	SesiliaModel    resolvedModelConfig
	GabrielPrompt   string
	MikaelPrompt    string
	RafaelPrompt    string
	YosefPrompt     string
	GregoriusPrompt string
	SesiliaPrompt   string
	PromptContext   PromptContext
	History         []*schema.Message
	SkipAppendUser  bool
}

type sessionLock struct {
	cancelling bool
	done       chan struct{}
}

func (s *Service) acquireSessionLock(ctx context.Context, id uuid.UUID) bool {
	for {
		s.sessionMu.Lock()
		lock, busy := s.busySessions[id]
		if !busy {
			s.busySessions[id] = &sessionLock{done: make(chan struct{})}
			s.sessionMu.Unlock()
			return true
		}
		if !lock.cancelling {
			s.sessionMu.Unlock()
			return false
		}
		done := lock.done
		s.sessionMu.Unlock()

		select {
		case <-done:
		case <-ctx.Done():
			return false
		}
	}
}

func (s *Service) tryLockSession(id uuid.UUID) bool {
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	if _, busy := s.busySessions[id]; busy {
		return false
	}
	s.busySessions[id] = &sessionLock{done: make(chan struct{})}
	return true
}

func (s *Service) markSessionCancelling(id uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	s.sessionMu.Lock()
	if lock, ok := s.busySessions[id]; ok {
		lock.cancelling = true
	}
	s.sessionMu.Unlock()
}

func (s *Service) unlockSession(id uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	s.sessionMu.Lock()
	if lock, ok := s.busySessions[id]; ok {
		delete(s.busySessions, id)
		close(lock.done)
	}
	s.sessionMu.Unlock()
}

// PrepareChat validates input, resolves models, loads context/history, and acquires the session busy lock.
// Everything here runs synchronously before opening the SSE stream.
func (s *Service) PrepareChat(ctx context.Context, p authx.Principal, req domain.ChatRequest) (*ChatTurnPrep, error) {
	msg := strings.TrimSpace(req.Message)
	n := utf8.RuneCountInString(msg)
	if n == 0 && len(req.Attachments) == 0 {
		return nil, domain.ValidationError("message", "REQUIRED", "Message is required.")
	}
	if n > maxChatMessageRunes {
		return nil, domain.ValidationError("message", "MAX_LENGTH", "Message must be at most 16000 characters.")
	}
	attachments, err := validateChatAttachments(p, req.Attachments)
	if err != nil {
		return nil, err
	}

	var existingSess *domain.SessionResponse
	var lockedID uuid.UUID
	if req.SessionID != nil {
		sess, err := s.repo.GetSession(ctx, p.ParokiID, p.UserID, *req.SessionID)
		if err != nil {
			return nil, err
		}
		if !s.acquireSessionLock(ctx, sess.ID) {
			return nil, domain.ErrSessionBusy
		}
		lockedID = sess.ID
		existingSess = &sess
	}

	releaseOnError := func() {
		if lockedID != uuid.Nil {
			s.unlockSession(lockedID)
		}
	}

	// Resolve Gabriel model (session override if valid, otherwise agent.model.gabriel)
	models, err := s.resolveTurnModels(ctx, existingSess)
	if err != nil {
		releaseOnError()
		return nil, err
	}
	promptsCfg := s.resolveTurnPrompts()
	userName, parokiName, userTZ, resolvedParokiTZ, parokiLoc := s.loadParokiAndUserContext(ctx, p)

	var pagePath, pageTitle, activeEntity string
	if req.PageContext != nil {
		pagePath = strings.TrimSpace(req.PageContext.Path)
		pageTitle = strings.TrimSpace(req.PageContext.Title)
		if pagePath != "" {
			activeEntity = s.resolvePageContextEntity(ctx, p.ParokiID, pagePath)
		}
	}

	prefMemories, _, _, _ := s.SearchMemories(ctx, p, domain.SearchMemoriesRequest{
		Filter: &domain.MemorySearchFilter{Category: domain.MemoryCategoryPreference},
		Limit:  5,
	})
	relMemories, _, _, _ := s.SearchMemories(ctx, p, domain.SearchMemoriesRequest{Q: msg, Limit: 5})
	memories := mergeUniqueMemories(prefMemories, relMemories)

	var history []*schema.Message
	var title string
	skipAppendUser := false
	if existingSess != nil {
		title = existingSess.Title
		rows, err := s.repo.ListMessages(ctx, p.ParokiID, p.UserID, existingSess.ID, 0)
		if err != nil {
			releaseOnError()
			return nil, err
		}
		if req.Retry && len(rows) > 0 && rows[len(rows)-1].Role == "user" && strings.TrimSpace(rows[len(rows)-1].Content) == msg {
			skipAppendUser = true
			rows = rows[:len(rows)-1]
		}
		history = ProjectHistory(rows)
	} else {
		titleSeed := msg
		if titleSeed == "" && len(attachments) > 0 {
			titleSeed = attachments[0].Filename
		}
		title = cleanTitle(titleSeed)
	}

	return &ChatTurnPrep{
		Principal:       p,
		SessionID:       req.SessionID,
		LockedSessionID: lockedID,
		SessionTitle:    title,
		Message:         msg,
		Attachments:     attachments,
		GabrielModel:    models.Gabriel,
		MikaelModel:     models.Mikael,
		RafaelModel:     models.Rafael,
		YosefModel:      models.Yosef,
		GregoriusModel:  models.Gregorius,
		SesiliaModel:    models.Sesilia,
		GabrielPrompt:   promptsCfg.Gabriel,
		MikaelPrompt:    promptsCfg.Mikael,
		RafaelPrompt:    promptsCfg.Rafael,
		YosefPrompt:     promptsCfg.Yosef,
		GregoriusPrompt: promptsCfg.Gregorius,
		SesiliaPrompt:   promptsCfg.Sesilia,
		PromptContext: PromptContext{
			UserName:          userName,
			ParokiName:        parokiName,
			UserRoles:         p.Roles,
			UserTimezone:      userTZ,
			ParokiTimezone:    resolvedParokiTZ,
			CurrentTime:       time.Now().In(parokiLoc).Format("Monday, 2006-01-02T15:04:05-07:00"),
			PagePath:          pagePath,
			PageTitle:         pageTitle,
			ActiveEntity:      activeEntity,
			RetrievedMemories: memories,
		},
		History:        history,
		SkipAppendUser: skipAppendUser,
	}, nil
}

// ExecuteChatStream runs the multi-agent turn inside Fiber's SendStreamWriter callback.
// It never touches fiber.Ctx and releases the session busy lock only after persistence completes.
func (s *Service) ExecuteChatStream(prep *ChatTurnPrep, writeEvent func(StreamEvent) error) {
	defer func() {
		if prep.LockedSessionID != uuid.Nil {
			s.unlockSession(prep.LockedSessionID)
		}
	}()

	bgCtx := context.Background()
	isNew := false
	var sessionID uuid.UUID
	if prep.SessionID == nil {
		created, err := s.repo.CreateSession(bgCtx, prep.Principal.ParokiID, prep.Principal.UserID, prep.SessionTitle, nil, nil)
		if err != nil {
			s.logger.Error("failed to create agent session", "error", err)
			_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "INTERNAL_ERROR", "message": "Internal server error."}})
			return
		}
		sessionID = created.ID
		isNew = true
		s.tryLockSession(sessionID)
		prep.LockedSessionID = sessionID
	} else {
		sessionID = *prep.SessionID
	}

	if !prep.SkipAppendUser {
		var userMeta map[string]any
		if len(prep.Attachments) > 0 {
			userMeta = map[string]any{
				"attachments": prep.Attachments,
			}
		}
		if _, err := s.repo.AppendMessages(bgCtx, prep.Principal.ParokiID, prep.Principal.UserID, sessionID, []domain.AppendMessageInput{
			{Role: "user", Content: prep.Message, Meta: userMeta},
		}); err != nil {
			s.logger.Error("failed to persist user message", "sessionId", sessionID, "error", err)
			_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "INTERNAL_ERROR", "message": "Internal server error."}})
			return
		}
	}

	if err := writeEvent(StreamEvent{
		Event: "session",
		Data: map[string]any{
			"sessionId": sessionID.String(),
			"title":     prep.SessionTitle,
			"isNew":     isNew,
		},
	}); err != nil {
		return
	}

	turnCtx, turnCancel := context.WithTimeout(authx.WithPrincipal(bgCtx, prep.Principal), chatTurnTimeout)
	defer turnCancel()

	var mcpSess *mcp.ClientSession
	var mcpTools MCPToolSet
	if s.mcpServer != nil {
		var err error
		mcpSess, err = mcpx.ConnectInMemory(turnCtx, s.mcpServer)
		if err != nil {
			_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "MCP_CONNECT_FAILED", "message": err.Error()}})
			return
		}
		defer func() { _ = mcpSess.Close() }()

		mcpTools, err = LoadMCPTools(turnCtx, mcpSess)
		if err != nil {
			_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "MCP_TOOLS_FAILED", "message": err.Error()}})
			return
		}
	}

	memTools, err := NewMemoryTools(s, prep.Principal)
	if err != nil {
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "MEMORY_TOOLS_FAILED", "message": err.Error()}})
		return
	}

	eventCh := make(chan StreamEvent, 64)
	emitAsync := func(ev StreamEvent) {
		select {
		case eventCh <- ev:
		case <-turnCtx.Done():
		}
	}

	recorder := &TurnMetaRecorder{}
	uiTools, err := NewUITools(emitAsync, recorder)
	if err != nil {
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "UI_TOOLS_FAILED", "message": err.Error()}})
		return
	}

	appendTools := func(groups ...[]tool.BaseTool) []tool.BaseTool {
		var out []tool.BaseTool
		for _, g := range groups {
			out = append(out, g...)
		}
		return out
	}

	gabrielTools := appendTools(memTools, uiTools)
	mikaelTools := appendTools(mcpTools.Mikael)
	rafaelTools := appendTools(mcpTools.Rafael)
	yosefTools := appendTools(mcpTools.Yosef)
	gregoriusTools := appendTools(mcpTools.Gregorius)
	sesiliaTools := appendTools(mcpTools.Sesilia)

	newModel := func(cfg resolvedModelConfig) (model.ToolCallingChatModel, error) {
		return s.newChatModel(turnCtx, cfg)
	}

	gabModel, err := newModel(prep.GabrielModel)
	if err != nil {
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "AGENT_PROVIDER_UNAVAILABLE", "message": err.Error()}})
		return
	}
	mikModel, err := newModel(prep.MikaelModel)
	if err != nil {
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "AGENT_PROVIDER_UNAVAILABLE", "message": err.Error()}})
		return
	}
	rafModel, err := newModel(prep.RafaelModel)
	if err != nil {
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "AGENT_PROVIDER_UNAVAILABLE", "message": err.Error()}})
		return
	}
	yosModel, err := newModel(prep.YosefModel)
	if err != nil {
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "AGENT_PROVIDER_UNAVAILABLE", "message": err.Error()}})
		return
	}
	gregModel, err := newModel(prep.GregoriusModel)
	if err != nil {
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "AGENT_PROVIDER_UNAVAILABLE", "message": err.Error()}})
		return
	}
	sesModel, err := newModel(prep.SesiliaModel)
	if err != nil {
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "AGENT_PROVIDER_UNAVAILABLE", "message": err.Error()}})
		return
	}

	runner, err := buildSupervisorRunner(turnCtx, supervisorConfig{
		GabrielModel:    gabModel,
		MikaelModel:     mikModel,
		RafaelModel:     rafModel,
		YosefModel:      yosModel,
		GregoriusModel:  gregModel,
		SesiliaModel:    sesModel,
		GabrielPrompt:   prep.GabrielPrompt,
		MikaelPrompt:    prep.MikaelPrompt,
		RafaelPrompt:    prep.RafaelPrompt,
		YosefPrompt:     prep.YosefPrompt,
		GregoriusPrompt: prep.GregoriusPrompt,
		SesiliaPrompt:   prep.SesiliaPrompt,
		PromptContext:   prep.PromptContext,
		GabrielTools:    gabrielTools,
		MikaelTools:     mikaelTools,
		RafaelTools:     rafaelTools,
		YosefTools:      yosefTools,
		GregoriusTools:  gregoriusTools,
		SesiliaTools:    sesiliaTools,
		Emit:            emitAsync,
	})
	if err != nil {
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "SUPERVISOR_INIT_FAILED", "message": err.Error()}})
		return
	}

	userMsg := s.buildUserChatMessage(turnCtx, prep)
	inputMsgs := append(append([]*schema.Message(nil), prep.History...), userMsg)
	cancelOpt, cancelFn := adk.WithCancel()
	iter := runner.Run(turnCtx, inputMsgs, cancelOpt)

	type runnerResult struct {
		completedTools []domain.AppendMessageInput
		finalText      string
		finalAgent     string
		err            error
	}
	doneCh := make(chan runnerResult, 1)

	go func() {
		var res runnerResult
		res.finalAgent = "gabriel"
		var finalBuilder strings.Builder
		for {
			ev, ok := iter.Next()
			if !ok {
				break
			}
			if ev.Err != nil {
				res.err = ev.Err
				break
			}
			if ev.Output != nil && ev.Output.MessageOutput != nil {
				mv := ev.Output.MessageOutput
				msg, err := consumeStreamMessage(mv, ev.AgentName, emitAsync)
				if err != nil {
					res.err = err
					break
				}
				if msg == nil {
					continue
				}
				switch mv.Role {
				case schema.Assistant:
					if len(msg.ToolCalls) > 0 {
						records := make([]domain.ToolCallRecord, 0, len(msg.ToolCalls))
						for _, tc := range msg.ToolCalls {
							records = append(records, domain.ToolCallRecord{
								ID:        tc.ID,
								Name:      tc.Function.Name,
								Arguments: tc.Function.Arguments,
							})
						}
						res.completedTools = append(res.completedTools, domain.AppendMessageInput{
							AgentName: ev.AgentName,
							Role:      "assistant",
							Content:   msg.Content,
							ToolCalls: records,
						})
					} else if msg.Content != "" && (ev.AgentName == "" || ev.AgentName == "gabriel") {
						finalBuilder.WriteString(msg.Content)
						res.finalAgent = "gabriel"
					}
				case schema.Tool:
					var tcID, tName *string
					if msg.ToolCallID != "" {
						v := msg.ToolCallID
						tcID = &v
					}
					if mv.ToolName != "" {
						v := mv.ToolName
						tName = &v
					}
					res.completedTools = append(res.completedTools, domain.AppendMessageInput{
						AgentName:  ev.AgentName,
						Role:       "tool",
						Content:    msg.Content,
						ToolCallID: tcID,
						ToolName:   tName,
					})
				}
			}
		}
		res.finalText = finalBuilder.String()
		doneCh <- res
	}()

	ticker := time.NewTicker(chatKeepalivePeriod)
	defer ticker.Stop()

	clientDisconnected := false
	var cancelFallback *time.Timer
	defer func() {
		if cancelFallback != nil {
			cancelFallback.Stop()
		}
	}()
	onDisconnect := func() {
		clientDisconnected = true
		s.markSessionCancelling(sessionID)
		cancelFn(
			adk.WithAgentCancelMode(adk.CancelAfterToolCalls),
			adk.WithAgentCancelTimeout(3*time.Second),
			adk.WithRecursive(),
		)
		cancelFallback = time.AfterFunc(4*time.Second, turnCancel)
	}
	var res runnerResult

loop:
	for {
		select {
		case ev := <-eventCh:
			if !clientDisconnected {
				if err := writeEvent(ev); err != nil {
					onDisconnect()
				}
			}
		case <-ticker.C:
			if !clientDisconnected {
				if err := writeEvent(StreamEvent{Event: "ping"}); err != nil {
					onDisconnect()
				}
			}
		case res = <-doneCh:
			// Drain any buffered events before exiting
			for {
				select {
				case ev := <-eventCh:
					if !clientDisconnected {
						if err := writeEvent(ev); err != nil {
							clientDisconnected = true
						}
					}
				default:
					break loop
				}
			}
		}
	}

	persistCtx, persistCancel := context.WithTimeout(bgCtx, 10*time.Second)
	defer persistCancel()

	var cancelErr *adk.CancelError
	if clientDisconnected || errors.As(res.err, &cancelErr) {
		// Persist any completed assistant(tool_calls) + tool pairs; discard partial incomplete assistant text.
		if len(res.completedTools) > 0 {
			_, _ = s.repo.AppendMessages(persistCtx, prep.Principal.ParokiID, prep.Principal.UserID, sessionID, res.completedTools)
		}
		return
	}

	if res.err != nil {
		if len(res.completedTools) > 0 {
			_, _ = s.repo.AppendMessages(persistCtx, prep.Principal.ParokiID, prep.Principal.UserID, sessionID, res.completedTools)
		}
		wrappedErr := driver.WrapProviderError(res.err, prep.GabrielModel.plainKey)
		wrappedErr = driver.WrapProviderError(wrappedErr, prep.MikaelModel.plainKey)
		wrappedErr = driver.WrapProviderError(wrappedErr, prep.RafaelModel.plainKey)
		wrappedErr = driver.WrapProviderError(wrappedErr, prep.YosefModel.plainKey)
		wrappedErr = driver.WrapProviderError(wrappedErr, prep.GregoriusModel.plainKey)
		wrappedErr = driver.WrapProviderError(wrappedErr, prep.SesiliaModel.plainKey)
		_ = writeEvent(StreamEvent{
			Event: "error",
			Data: map[string]string{
				"code":    "AGENT_STREAM_ERROR",
				"message": wrappedErr.Error(),
			},
		})
		return
	}

	var meta map[string]any
	q, nav := recorder.Snapshot()
	if q != nil || nav != nil {
		meta = make(map[string]any)
		if q != nil {
			meta["question"] = q
		}
		if nav != nil {
			meta["navigation"] = nav
		}
	}
	if strings.TrimSpace(res.finalText) == "" && q != nil {
		res.finalText = q.Question
	}

	toPersist := append([]domain.AppendMessageInput(nil), res.completedTools...)
	toPersist = append(toPersist, domain.AppendMessageInput{
		AgentName: res.finalAgent,
		Role:      "assistant",
		Content:   res.finalText,
		Meta:      meta,
	})
	persisted, err := s.repo.AppendMessages(persistCtx, prep.Principal.ParokiID, prep.Principal.UserID, sessionID, toPersist)
	if err != nil {
		s.logger.Error("failed to persist assistant message", "sessionId", sessionID, "error", err)
		_ = writeEvent(StreamEvent{Event: "error", Data: map[string]string{"code": "INTERNAL_ERROR", "message": "Internal server error."}})
		return
	}

	var lastMsgID string
	if len(persisted) > 0 {
		lastMsgID = persisted[len(persisted)-1].ID.String()
	}
	_ = writeEvent(StreamEvent{
		Event: "done",
		Data: map[string]string{
			"sessionId": sessionID.String(),
			"messageId": lastMsgID,
			"agent":     res.finalAgent,
		},
	})

	s.dispatchMemoryExtraction(prep.Principal, sessionID, prep.Message, res.finalText)
}

type resolvedTurnModels struct {
	Gabriel   resolvedModelConfig
	Mikael    resolvedModelConfig
	Rafael    resolvedModelConfig
	Yosef     resolvedModelConfig
	Gregorius resolvedModelConfig
	Sesilia   resolvedModelConfig
}

type resolvedTurnPrompts struct {
	Gabriel   string
	Mikael    string
	Rafael    string
	Yosef     string
	Gregorius string
	Sesilia   string
}

func (s *Service) resolveTurnModels(ctx context.Context, existingSess *domain.SessionResponse) (resolvedTurnModels, error) {
	var gabrielCfg resolvedModelConfig
	if existingSess != nil && existingSess.ProviderID != nil && existingSess.ModelID != nil && strings.TrimSpace(*existingSess.ModelID) != "" {
		if prov, key, err := s.loadProviderWithKey(ctx, *existingSess.ProviderID); err == nil {
			gabrielCfg = resolvedModelConfig{provider: prov, plainKey: key, modelID: strings.TrimSpace(*existingSess.ModelID)}
		}
	}
	if gabrielCfg.provider == nil {
		prov, key, mid, err := s.resolveSettingModel(ctx, settingModelGabriel, false)
		if err != nil {
			return resolvedTurnModels{}, err
		}
		gabrielCfg = resolvedModelConfig{provider: prov, plainKey: key, modelID: mid}
	}

	resolveOptionalModel := func(key string) resolvedModelConfig {
		if prov, keyStr, mid, err := s.resolveSettingModel(ctx, key, true); err == nil {
			return resolvedModelConfig{provider: prov, plainKey: keyStr, modelID: mid}
		}
		return gabrielCfg
	}
	return resolvedTurnModels{
		Gabriel:   gabrielCfg,
		Mikael:    resolveOptionalModel(settingModelMikael),
		Rafael:    resolveOptionalModel(settingModelRafael),
		Yosef:     resolveOptionalModel(settingModelYosef),
		Gregorius: resolveOptionalModel(settingModelGregorius),
		Sesilia:   resolveOptionalModel(settingModelSesilia),
	}, nil
}

func (s *Service) resolveTurnPrompts() resolvedTurnPrompts {
	return resolvedTurnPrompts{
		Gabriel:   s.resolvePrompt(settingPromptGab, prompts.Gabriel),
		Mikael:    s.resolvePrompt(settingPromptMik, prompts.Mikael),
		Rafael:    s.resolvePrompt(settingPromptRaf, prompts.Rafael),
		Yosef:     s.resolvePrompt(settingPromptYos, prompts.Yosef),
		Gregorius: s.resolvePrompt(settingPromptGreg, prompts.Gregorius),
		Sesilia:   s.resolvePrompt(settingPromptSes, prompts.Sesilia),
	}
}

func (s *Service) loadParokiAndUserContext(ctx context.Context, p authx.Principal) (userName, parokiName, userTZ, resolvedParokiTZ string, parokiLoc *time.Location) {
	var parokiTZ string
	if s.db != nil {
		if u, err := s.db.User.Query().Where(entuser.IDEQ(p.UserID)).Only(ctx); err == nil {
			userName = u.Name
			userTZ = strings.TrimSpace(u.Timezone)
		}
		if pr, err := s.db.Paroki.Query().Where(paroki.IDEQ(p.ParokiID)).Only(ctx); err == nil {
			parokiName = pr.Nama
		}
		if t, err := s.db.Tenant.Query().Where(
			tenant.DeletedAtIsNil(),
			tenant.ScopeTypeEQ(tenant.ScopeTypeParoki),
			tenant.ParokiIDEQ(p.ParokiID),
			tenant.StatusEQ(tenant.StatusActive),
		).Only(ctx); err == nil && strings.TrimSpace(t.Timezone) != "" {
			parokiTZ = strings.TrimSpace(t.Timezone)
		}
	}
	parokiLoc, resolvedParokiTZ = loadTimezoneOrDefault(parokiTZ, defaultParokiTimezone)
	if userTZ == "" {
		userTZ = resolvedParokiTZ
	}
	return userName, parokiName, userTZ, resolvedParokiTZ, parokiLoc
}

func (s *Service) newChatModel(ctx context.Context, cfg resolvedModelConfig) (model.ToolCallingChatModel, error) {
	if s.chatFactory != nil {
		return s.chatFactory(ctx, string(cfg.provider.Provider), cfg.provider.BaseURL, cfg.plainKey, cfg.modelID)
	}
	return s.drivers.NewChatModel(ctx, string(cfg.provider.Provider), cfg.provider.BaseURL, cfg.plainKey, cfg.modelID)
}

// BuildUserChatMessage is exposed for unit testing via buildUserChatMessage.
func (s *Service) buildUserChatMessage(ctx context.Context, prep *ChatTurnPrep) *schema.Message {
	if len(prep.Attachments) == 0 {
		return schema.UserMessage(prep.Message)
	}

	var metaBlock strings.Builder
	metaBlock.WriteString("[Attachments]\n")

	var mediaParts []schema.MessageInputPart
	isGemini := prep.GabrielModel.provider != nil &&
		domain.ProviderName(prep.GabrielModel.provider.Provider) == domain.ProviderGemini
	s3Client := s.getS3Client()

	for _, att := range prep.Attachments {
		attClient := s3ClientForAttachmentKey(s3Client, att.S3Key)
		var viewURL, downloadURL string
		if attClient != nil {
			if v, d, err := attClient.ResolveURLs(att.S3Key, time.Hour); err == nil {
				viewURL = v
				downloadURL = d
			}
		}
		fmt.Fprintf(&metaBlock, "- filename: %s | mimeType: %s | sizeBytes: %d | s3Key: %s | viewUrl: %s | downloadUrl: %s\n",
			att.Filename, att.MimeType, att.SizeBytes, att.S3Key, viewURL, downloadURL)

		if attClient == nil {
			continue
		}
		isText := strings.HasPrefix(att.MimeType, "text/")
		isImage := strings.HasPrefix(att.MimeType, "image/")
		isPDFForGemini := att.MimeType == "application/pdf" && isGemini
		if !isText && !isImage && !isPDFForGemini {
			continue
		}

		data, _, err := attClient.GetObject(ctx, att.S3Key)
		if err != nil {
			s.logger.Warn("failed to load chat attachment from S3", "s3Key", att.S3Key, "error", err)
			continue
		}

		if isText {
			truncated := false
			if len(data) > maxInlineTextBytes {
				data = data[:maxInlineTextBytes]
				truncated = true
			}
			// Trim trailing incomplete UTF-8 runes if truncated mid-sequence.
			for len(data) > 0 && !utf8.Valid(data) {
				data = data[:len(data)-1]
			}
			fmt.Fprintf(&metaBlock, "[File Content: %s]\n%s", att.Filename, string(data))
			if truncated {
				metaBlock.WriteString("\n... [truncated]")
			}
			metaBlock.WriteString("\n[/File Content]\n")
			continue
		}

		b64 := base64.StdEncoding.EncodeToString(data)
		if isImage {
			mediaParts = append(mediaParts, schema.MessageInputPart{
				Type: schema.ChatMessagePartTypeImageURL,
				Image: &schema.MessageInputImage{
					MessagePartCommon: schema.MessagePartCommon{
						Base64Data: &b64,
						MIMEType:   att.MimeType,
					},
				},
			})
		} else if isPDFForGemini {
			mediaParts = append(mediaParts, schema.MessageInputPart{
				Type: schema.ChatMessagePartTypeFileURL,
				File: &schema.MessageInputFile{
					MessagePartCommon: schema.MessagePartCommon{
						Base64Data: &b64,
						MIMEType:   att.MimeType,
					},
					Name: att.Filename,
				},
			})
		}
	}

	text := metaBlock.String()
	if prep.Message != "" {
		text = prep.Message + "\n\n" + text
	}
	if len(mediaParts) == 0 {
		return schema.UserMessage(text)
	}
	parts := make([]schema.MessageInputPart, 0, 1+len(mediaParts))
	parts = append(parts, schema.MessageInputPart{
		Type: schema.ChatMessagePartTypeText,
		Text: text,
	})
	parts = append(parts, mediaParts...)
	return &schema.Message{
		Role:                  schema.User,
		UserInputMultiContent: parts,
	}
}

func s3ClientForAttachmentKey(client *s3x.Client, key string) *s3x.Client {
	if client == nil {
		return nil
	}
	if strings.HasPrefix(key, "whatsapp/") {
		if waClient, err := client.ForBucket("whatsapp"); err == nil {
			return waClient
		}
	}
	return client
}

func validateChatAttachments(p authx.Principal, raw []domain.ChatAttachmentInput) ([]domain.ChatAttachmentInput, error) {
	return validateChatAttachmentsWithRoot(p, "agent", raw)
}

func validateChatAttachmentsWithRoot(p authx.Principal, keyRoot string, raw []domain.ChatAttachmentInput) ([]domain.ChatAttachmentInput, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if len(raw) > domain.MaxChatAttachments {
		return nil, domain.ValidationError("attachments", "MAX_ITEMS", "At most 5 attachments are allowed per message.")
	}
	expectedPrefix := fmt.Sprintf("%s/%s/%s/", keyRoot, p.ParokiID.String(), p.UserID.String())
	out := make([]domain.ChatAttachmentInput, 0, len(raw))
	var totalBytes int64
	const maxTotalChatAttachmentBytes int64 = 25 * 1024 * 1024
	for _, att := range raw {
		filename := strings.TrimSpace(att.Filename)
		mimeType := strings.TrimSpace(att.MimeType)
		s3Key := strings.TrimSpace(att.S3Key)
		if filename == "" {
			return nil, domain.ValidationError("attachments", "REQUIRED", "Attachment filename is required.")
		}
		if _, ok := allowedAgentMIMEs[mimeType]; !ok {
			return nil, domain.ValidationError("attachments", "INVALID_MIME", "Unsupported attachment MIME type.")
		}
		if att.SizeBytes <= 0 || att.SizeBytes > domain.MaxAgentFileBytes {
			return nil, domain.ValidationError("attachments", "INVALID_SIZE", "Attachment size must be between 1 byte and 20 MiB.")
		}
		totalBytes += att.SizeBytes
		if totalBytes > maxTotalChatAttachmentBytes {
			return nil, domain.ValidationError("attachments", "MAX_TOTAL_SIZE", "Total attachment size must be at most 25 MiB.")
		}
		if s3Key == "" || strings.HasPrefix(s3Key, "/") || hasTraversalSegment(s3Key) {
			return nil, domain.ValidationError("attachments", "INVALID_S3_KEY", "Invalid attachment S3 key.")
		}
		if !strings.HasPrefix(s3Key, expectedPrefix) {
			return nil, errx.Forbidden("FORBIDDEN", "Attachment S3 key does not belong to the current user or tenant.")
		}
		out = append(out, domain.ChatAttachmentInput{
			Filename:  filename,
			MimeType:  mimeType,
			SizeBytes: att.SizeBytes,
			S3Key:     s3Key,
		})
	}
	return out, nil
}

func hasTraversalSegment(key string) bool {
	for _, seg := range strings.Split(key, "/") {
		if seg == ".." || seg == "." {
			return true
		}
	}
	return false
}

func (s *Service) resolvePrompt(key, fallback string) string {
	if s.settings != nil {
		if custom := strings.TrimSpace(s.settings.Get(key)); custom != "" {
			return custom
		}
	}
	return strings.TrimSpace(fallback)
}

func loadTimezoneOrDefault(tz, fallback string) (*time.Location, string) {
	if tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			return loc, tz
		}
	}
	if loc, err := time.LoadLocation(fallback); err == nil {
		return loc, fallback
	}
	return time.UTC, "UTC"
}

func (s *Service) resolvePageContextEntity(ctx context.Context, parokiID uuid.UUID, rawPath string) string {
	if s.db == nil {
		return ""
	}
	cleanPath := rawPath
	if idx := strings.IndexAny(cleanPath, "?#"); idx >= 0 {
		cleanPath = cleanPath[:idx]
	}
	segs := strings.Split(strings.Trim(cleanPath, "/"), "/")
	if len(segs) < 2 {
		return ""
	}

	switch segs[0] {
	case "org":
		id, err := uuid.Parse(segs[1])
		if err != nil {
			return ""
		}
		row, err := s.db.Organization.Query().
			Where(organization.IDEQ(id), organization.ParokiIDEQ(parokiID), organization.DeletedAtIsNil()).
			Only(ctx)
		if err != nil {
			return ""
		}
		return "Active Organization: " + row.Name + " (orgId: " + row.ID.String() + ")"

	case "event", "liturgi":
		id, err := uuid.Parse(segs[1])
		if err != nil {
			return ""
		}
		row, err := s.db.Event.Query().
			Where(event.IDEQ(id), event.ParokiIDEQ(parokiID), event.DeletedAtIsNil()).
			Only(ctx)
		if err != nil {
			return ""
		}
		return "Active Event: " + row.Title + " (eventId: " + row.ID.String() + ")"

	case "umat":
		if segs[1] == "keluarga" {
			if len(segs) < 3 {
				return ""
			}
			id, err := uuid.Parse(segs[2])
			if err != nil {
				return ""
			}
			row, err := s.db.Keluarga.Query().
				Where(keluarga.IDEQ(id), keluarga.ParokiIDEQ(parokiID), keluarga.DeletedAtIsNil()).
				Only(ctx)
			if err != nil {
				return ""
			}
			return "Active Keluarga: " + row.NamaKeluarga + " (keluargaId: " + row.ID.String() + ")"
		}
		if segs[1] == "new" || segs[1] == "referensi" {
			return ""
		}
		id, err := uuid.Parse(segs[1])
		if err != nil {
			return ""
		}
		row, err := s.db.Umat.Query().
			Where(umat.IDEQ(id), umat.ParokiIDEQ(parokiID), umat.DeletedAtIsNil()).
			Only(ctx)
		if err != nil {
			return ""
		}
		return "Active Umat: " + row.Nama + " (umatId: " + row.ID.String() + ")"

	case "cantus":
		if segs[1] == "setlists" {
			if len(segs) < 3 || segs[2] == "new" {
				return ""
			}
			id, err := uuid.Parse(segs[2])
			if err != nil {
				return ""
			}
			row, err := s.db.CantusSetlist.Query().
				Where(cantussetlist.IDEQ(id), cantussetlist.ParokiIDEQ(parokiID), cantussetlist.DeletedAtIsNil()).
				Only(ctx)
			if err != nil {
				return ""
			}
			if len(segs) >= 4 && segs[3] == "sing" {
				return "Active Cantus Setlist (Sing View): " + row.Title + " (setlistId: " + row.ID.String() + ")"
			}
			return "Active Cantus Setlist: " + row.Title + " (setlistId: " + row.ID.String() + ")"
		}
		if segs[1] == "new" {
			return ""
		}
		id, err := uuid.Parse(segs[1])
		if err != nil {
			return ""
		}
		row, err := s.db.Cantus.Query().
			Where(cantus.IDEQ(id), cantus.DeletedAtIsNil()).
			Only(ctx)
		if err != nil {
			return ""
		}
		return "Active Cantus: " + row.Judul + " (cantusId: " + row.ID.String() + ")"
	}
	return ""
}

func cleanTitle(msg string) string {
	cleaned := strings.Join(strings.Fields(msg), " ")
	r := []rune(cleaned)
	if len(r) <= maxSessionTitleRune {
		return cleaned
	}
	return string(r[:maxSessionTitleRune]) + "…"
}

func mergeUniqueMemories(primary, secondary []domain.MemoryResponse) []domain.MemoryResponse {
	out := make([]domain.MemoryResponse, 0, len(primary)+len(secondary))
	seen := make(map[uuid.UUID]struct{}, len(primary)+len(secondary))
	for _, m := range primary {
		if _, ok := seen[m.ID]; ok {
			continue
		}
		seen[m.ID] = struct{}{}
		out = append(out, m)
	}
	for _, m := range secondary {
		if _, ok := seen[m.ID]; ok {
			continue
		}
		seen[m.ID] = struct{}{}
		out = append(out, m)
	}
	return out
}
