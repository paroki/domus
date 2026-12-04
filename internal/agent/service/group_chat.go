package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/agent/domain"
	"github.com/paroki/domus/internal/agent/driver"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/mcpx"
)

const groupTurnTimeout = 90 * time.Second

// SoftDeleteOrgGroupSession soft-deletes the active shared WhatsApp group session for (parokiID, orgID).
func (s *Service) SoftDeleteOrgGroupSession(ctx context.Context, parokiID, orgID uuid.UUID) error {
	return s.repo.SoftDeleteOrgGroupSession(ctx, parokiID, orgID)
}

// ExecuteGroupTurn runs a non-SSE AI turn on the shared organization WhatsApp group session.
// It enforces the read-only MCP allowlist, skips SPA ui_tools and personal memory tools/extraction,
// attributes persisted user turns as [<SenderName>]: <message>, and bounds execution to 90s.
func (s *Service) ExecuteGroupTurn(ctx context.Context, p authx.Principal, req domain.GroupTurnRequest) (string, error) {
	if req.OrgID == uuid.Nil {
		return "", domain.ValidationError("orgId", "REQUIRED", "Organization ID is required.")
	}
	msg := strings.TrimSpace(req.Text)
	n := utf8.RuneCountInString(msg)
	if n == 0 && len(req.Attachments) == 0 {
		return "", domain.ValidationError("text", "REQUIRED", "Message is required.")
	}
	if n > maxChatMessageRunes {
		return "", domain.ValidationError("text", "MAX_LENGTH", "Message must be at most 16000 characters.")
	}
	attachments, err := validateChatAttachmentsWithRoot(p, "whatsapp", req.Attachments)
	if err != nil {
		return "", err
	}

	sessTitle := strings.TrimSpace(req.OrgName)
	if sessTitle == "" {
		sessTitle = "Grup WhatsApp"
	}
	sess, err := s.repo.GetOrCreateOrgGroupSession(ctx, p.ParokiID, req.OrgID, sessTitle)
	if err != nil {
		return "", err
	}
	if !s.acquireSessionLock(ctx, sess.ID) {
		return "", domain.ErrSessionBusy
	}
	defer s.unlockSession(sess.ID)

	models, err := s.resolveTurnModels(ctx, &sess)
	if err != nil {
		return "", err
	}
	promptsCfg := s.resolveTurnPrompts()
	userName, parokiName, userTZ, resolvedParokiTZ, parokiLoc := s.loadParokiAndUserContext(ctx, p)

	senderName := strings.TrimSpace(req.SenderName)
	if senderName == "" {
		senderName = strings.TrimSpace(userName)
	}
	if senderName == "" {
		senderName = "Anggota"
	}

	rows, err := s.repo.ListMessages(ctx, p.ParokiID, p.UserID, sess.ID, 0)
	if err != nil {
		return "", err
	}
	history := ProjectHistory(rows)

	formattedUserMsg := fmt.Sprintf("[%s]: %s", senderName, msg)
	if msg == "" {
		formattedUserMsg = fmt.Sprintf("[%s]: (lampiran)", senderName)
	}

	userMeta := map[string]any{
		"senderName": senderName,
	}
	if strings.TrimSpace(req.MessageID) != "" {
		userMeta["whatsappMessageId"] = strings.TrimSpace(req.MessageID)
	}
	if len(attachments) > 0 {
		userMeta["attachments"] = attachments
	}
	bgCtx := context.Background()
	if _, err := s.repo.AppendMessages(bgCtx, p.ParokiID, p.UserID, sess.ID, []domain.AppendMessageInput{
		{Role: "user", Content: formattedUserMsg, Meta: userMeta},
	}); err != nil {
		return "", err
	}

	turnCtx, turnCancel := context.WithTimeout(authx.WithPrincipal(ctx, p), groupTurnTimeout)
	defer turnCancel()

	var mcpSess *mcp.ClientSession
	var mcpTools MCPToolSet
	if s.mcpServer != nil {
		mcpSess, err = mcpx.ConnectInMemory(turnCtx, s.mcpServer)
		if err != nil {
			return "", err
		}
		defer func() { _ = mcpSess.Close() }()

		mcpTools, err = LoadMCPToolsForChannel(turnCtx, mcpSess, ChannelWhatsAppGroup, req.OrgID)
		if err != nil {
			return "", err
		}
	}

	gabModel, err := s.newChatModel(turnCtx, models.Gabriel)
	if err != nil {
		return "", err
	}
	mikModel, err := s.newChatModel(turnCtx, models.Mikael)
	if err != nil {
		return "", err
	}
	rafModel, err := s.newChatModel(turnCtx, models.Rafael)
	if err != nil {
		return "", err
	}
	gregModel, err := s.newChatModel(turnCtx, models.Gregorius)
	if err != nil {
		return "", err
	}
	sesModel, err := s.newChatModel(turnCtx, models.Sesilia)
	if err != nil {
		return "", err
	}

	pctx := PromptContext{
		Channel:             ChannelWhatsAppGroup,
		UserName:            senderName,
		ParokiName:          parokiName,
		UserRoles:           p.Roles,
		UserTimezone:        userTZ,
		ParokiTimezone:      resolvedParokiTZ,
		CurrentTime:         time.Now().In(parokiLoc).Format("Monday, 2006-01-02T15:04:05-07:00"),
		OrgName:             req.OrgName,
		OrgJenis:            req.OrgJenis,
		OrgDescription:      req.OrgDescription,
		OrgAgentPrompt:      req.OrgAgentPrompt,
		QuotedMessage:       req.Quoted,
		RecentGroupMessages: req.RecentMessages,
	}

	runner, err := buildSupervisorRunner(turnCtx, supervisorConfig{
		GabrielModel:    gabModel,
		MikaelModel:     mikModel,
		RafaelModel:     rafModel,
		GregoriusModel:  gregModel,
		SesiliaModel:    sesModel,
		GabrielPrompt:   promptsCfg.Gabriel,
		MikaelPrompt:    promptsCfg.Mikael,
		RafaelPrompt:    promptsCfg.Rafael,
		GregoriusPrompt: promptsCfg.Gregorius,
		SesiliaPrompt:   promptsCfg.Sesilia,
		PromptContext:   pctx,
		GabrielTools:    nil, // No UI tools or personal memory tools on whatsapp_group
		MikaelTools:     mcpTools.Mikael,
		RafaelTools:     mcpTools.Rafael,
		YosefTools:      nil, // Yosef excluded on whatsapp_group
		GregoriusTools:  mcpTools.Gregorius,
		SesiliaTools:    mcpTools.Sesilia,
		Emit:            nil,
	})
	if err != nil {
		return "", err
	}

	userMsg := s.buildUserChatMessage(turnCtx, &ChatTurnPrep{
		Principal:    p,
		Message:      formattedUserMsg,
		Attachments:  attachments,
		GabrielModel: models.Gabriel,
	})
	inputMsgs := append(append([]*schema.Message(nil), history...), userMsg)
	iter := runner.Run(turnCtx, inputMsgs)

	var completedTools []domain.AppendMessageInput
	var finalBuilder strings.Builder
	finalAgent := "gabriel"
	var runErr error

	for {
		ev, ok := iter.Next()
		if !ok {
			break
		}
		if ev.Err != nil {
			runErr = ev.Err
			break
		}
		if ev.Output != nil && ev.Output.MessageOutput != nil {
			mv := ev.Output.MessageOutput
			consumed, err := consumeStreamMessage(mv, ev.AgentName, nil)
			if err != nil {
				runErr = err
				break
			}
			if consumed == nil {
				continue
			}
			switch mv.Role {
			case schema.Assistant:
				if len(consumed.ToolCalls) > 0 {
					records := make([]domain.ToolCallRecord, 0, len(consumed.ToolCalls))
					for _, tc := range consumed.ToolCalls {
						records = append(records, domain.ToolCallRecord{
							ID:        tc.ID,
							Name:      tc.Function.Name,
							Arguments: tc.Function.Arguments,
						})
					}
					completedTools = append(completedTools, domain.AppendMessageInput{
						AgentName: ev.AgentName,
						Role:      "assistant",
						Content:   consumed.Content,
						ToolCalls: records,
					})
				} else if consumed.Content != "" && (ev.AgentName == "" || ev.AgentName == "gabriel") {
					finalBuilder.WriteString(consumed.Content)
					finalAgent = "gabriel"
				}
			case schema.Tool:
				var tcID, tName *string
				if consumed.ToolCallID != "" {
					v := consumed.ToolCallID
					tcID = &v
				}
				if mv.ToolName != "" {
					v := mv.ToolName
					tName = &v
				}
				completedTools = append(completedTools, domain.AppendMessageInput{
					AgentName:  ev.AgentName,
					Role:       "tool",
					Content:    consumed.Content,
					ToolCallID: tcID,
					ToolName:   tName,
				})
			}
		}
	}

	persistCtx, persistCancel := context.WithTimeout(bgCtx, 10*time.Second)
	defer persistCancel()

	if runErr != nil {
		if len(completedTools) > 0 {
			_, _ = s.repo.AppendMessages(persistCtx, p.ParokiID, p.UserID, sess.ID, completedTools)
		}
		wrappedErr := driver.WrapProviderError(runErr, models.Gabriel.plainKey)
		wrappedErr = driver.WrapProviderError(wrappedErr, models.Mikael.plainKey)
		wrappedErr = driver.WrapProviderError(wrappedErr, models.Rafael.plainKey)
		wrappedErr = driver.WrapProviderError(wrappedErr, models.Gregorius.plainKey)
		wrappedErr = driver.WrapProviderError(wrappedErr, models.Sesilia.plainKey)
		return "", wrappedErr
	}

	finalText := strings.TrimSpace(finalBuilder.String())
	toPersist := append([]domain.AppendMessageInput(nil), completedTools...)
	toPersist = append(toPersist, domain.AppendMessageInput{
		AgentName: finalAgent,
		Role:      "assistant",
		Content:   finalText,
	})
	if _, err := s.repo.AppendMessages(persistCtx, p.ParokiID, p.UserID, sess.ID, toPersist); err != nil {
		return "", err
	}

	return finalText, nil
}
