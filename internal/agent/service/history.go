package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
	"github.com/paroki/domus/internal/agent/domain"
)

const (
	maxHistoryMessages = 40
	maxToolNoteRunes   = 2000
)

// ProjectHistory converts up to the last 40 persisted AgentMessage rows into clean
// cross-turn user/assistant messages, preserving attachment metadata, folding tool results
// into compact assistant notes, and coalescing consecutive user messages with "\n\n".
func ProjectHistory(rows []domain.MessageResponse) []*schema.Message {
	if len(rows) > maxHistoryMessages {
		rows = rows[len(rows)-maxHistoryMessages:]
	}

	var out []*schema.Message
	for _, row := range rows {
		switch row.Role {
		case "user":
			text := formatUserHistoryContent(row.Content, row.Meta)
			if text == "" {
				continue
			}
			if n := len(out); n > 0 && out[n-1].Role == schema.User {
				out[n-1].Content += "\n\n" + text
			} else {
				out = append(out, schema.UserMessage(text))
			}
		case "assistant":
			text := strings.TrimSpace(row.Content)
			if text == "" {
				continue
			}
			out = append(out, schema.AssistantMessage(text, nil))
		case "tool":
			name := "tool"
			if row.ToolName != nil && strings.TrimSpace(*row.ToolName) != "" {
				name = strings.TrimSpace(*row.ToolName)
			}
			note := fmt.Sprintf("[Tool %s]: %s", name, truncateRunes(strings.TrimSpace(row.Content), maxToolNoteRunes))
			if n := len(out); n > 0 && out[n-1].Role == schema.Assistant {
				out[n-1].Content += "\n" + note
			} else {
				out = append(out, schema.AssistantMessage(note, nil))
			}
		}
	}
	return out
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

func formatUserHistoryContent(content string, meta map[string]any) string {
	text := strings.TrimSpace(content)
	atts := extractHistoryAttachments(meta)
	if len(atts) == 0 {
		return text
	}

	var b strings.Builder
	b.WriteString("[Attachments]\n")
	for _, att := range atts {
		fmt.Fprintf(&b, "- filename: %s | mimeType: %s | sizeBytes: %d | s3Key: %s\n",
			att.Filename, att.MimeType, att.SizeBytes, att.S3Key)
	}
	attBlock := strings.TrimSpace(b.String())
	if text == "" {
		return attBlock
	}
	return text + "\n\n" + attBlock
}

func extractHistoryAttachments(meta map[string]any) []domain.ChatAttachmentInput {
	if len(meta) == 0 {
		return nil
	}
	raw, ok := meta["attachments"]
	if !ok || raw == nil {
		return nil
	}
	if typed, ok := raw.([]domain.ChatAttachmentInput); ok {
		return typed
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var out []domain.ChatAttachmentInput
	if err := json.Unmarshal(encoded, &out); err != nil {
		return nil
	}
	return out
}
