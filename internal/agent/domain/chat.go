package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	// MaxAgentFileBytes is the maximum allowed size for a single agent chat attachment (20 MiB).
	MaxAgentFileBytes = 20 << 20
	// MaxChatAttachments is the maximum number of attachments per chat turn.
	MaxChatAttachments = 5
)

// PageContextInput describes the active UI route the user is viewing.
type PageContextInput struct {
	Path  string `json:"path"`
	Title string `json:"title,omitempty"`
}

// ChatAttachmentInput describes an uploaded S3 file attached to a chat turn.
type ChatAttachmentInput struct {
	Filename  string `json:"filename" validate:"required"`
	MimeType  string `json:"mimeType" validate:"required"`
	SizeBytes int64  `json:"sizeBytes" validate:"required"`
	S3Key     string `json:"s3Key" validate:"required"`
}

// UploadAgentFileResponse is returned by POST /api/agent/files/upload.
type UploadAgentFileResponse struct {
	Filename    string `json:"filename"`
	MimeType    string `json:"mimeType"`
	SizeBytes   int64  `json:"sizeBytes"`
	S3Key       string `json:"s3Key"`
	ViewURL     string `json:"viewUrl"`
	DownloadURL string `json:"downloadUrl"`
}

// ChatRequest is the payload for POST /api/agent/chat.
type ChatRequest struct {
	SessionID   *uuid.UUID            `json:"sessionId,omitempty"`
	Message     string                `json:"message"`
	Attachments []ChatAttachmentInput `json:"attachments,omitempty"`
	Retry       bool                  `json:"retry,omitempty"`
	PageContext *PageContextInput     `json:"pageContext,omitempty"`
}

// QuestionOption represents a selectable choice in an agent_ask_user prompt.
type QuestionOption struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
}

// QuestionPayload is emitted via SSE event "question" and persisted in message meta.
type QuestionPayload struct {
	Question    string           `json:"question"`
	Options     []QuestionOption `json:"options"`
	MultiSelect bool             `json:"multiSelect"`
	AllowCustom bool             `json:"allowCustom"`
}

// NavigationPayload is emitted via SSE event "navigate" and persisted in message meta.
type NavigationPayload struct {
	Path         string `json:"path"`
	Label        string `json:"label"`
	Description  string `json:"description,omitempty"`
	AutoRedirect bool   `json:"autoRedirect"`
}

// RecentGroupMessage represents an ephemeral WhatsApp group message pulled for turn context.
type RecentGroupMessage struct {
	SenderName string
	Content    string
	Timestamp  time.Time
	IsFromBot  bool
}

// QuotedMessage represents the quoted/replied-to message in a WhatsApp group turn.
type QuotedMessage struct {
	SenderName string
	Content    string
}

// GroupTurnRequest is the input for non-SSE WhatsApp group agent execution.
type GroupTurnRequest struct {
	OrgID          uuid.UUID
	OrgName        string
	OrgJenis       string
	OrgDescription string
	OrgAgentPrompt string
	SenderName     string
	MessageID      string
	Text           string
	Quoted         *QuotedMessage
	RecentMessages []RecentGroupMessage
	Attachments    []ChatAttachmentInput
}
