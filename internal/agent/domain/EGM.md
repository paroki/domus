# internal/agent/domain

## Overview
Defines domain types, request/response DTOs, authorization permissions, upload/chat limits, and sentinel errors for the Domus AI agent feature.

## Interface
- `ProviderName` and provider constants `ProviderGemini`, `ProviderAnthropic`, `ProviderOpenAI`, `ProviderOpenRouter`, `ProviderNone`, plus `ProviderModelItem` `[agent.go:ProviderName,agent.go:ProviderModelItem]`
- Casbin permission keys `PermProviders` (`agent.providers`) and `PermChat` (`agent.chat`) `[authz.go:PermProviders,authz.go:PermChat]`
- Chat/upload limits `MaxAgentFileBytes` (20 MiB) and `MaxChatAttachments` (5), plus chat/UI DTOs `PageContextInput`, `ChatAttachmentInput`, `UploadAgentFileResponse`, `ChatRequest`, `QuestionOption`, `QuestionPayload`, and `NavigationPayload` `[chat.go:MaxAgentFileBytes,chat.go:MaxChatAttachments,chat.go:ChatRequest,chat.go:QuestionPayload,chat.go:NavigationPayload]`
- Provider and status DTOs `ProviderModelDTO`, `SyncProviderModelsResponse`, `AgentProviderResponse`, `CreateAgentProviderRequest`, `UpdateAgentProviderRequest`, and `AgentStatusResponse` `[dto.go:AgentProviderResponse,dto.go:CreateAgentProviderRequest,dto.go:UpdateAgentProviderRequest,dto.go:AgentStatusResponse]`
- Sentinel errors (`ErrProviderNotFound`, `ErrSessionNotFound`, `ErrSessionBusy`, `ErrMemoryNotFound`, `ErrProviderInUse`, `ErrProviderUnavailable`, `ErrProviderAuthFailed`, `ErrProviderRateLimited`, `ErrProviderOverloaded`, `ErrProviderRequestInvalid`, `ErrS3Unavailable`, `ErrVerifyExtractionFailed`) and `ValidationError(field, code, message)` `[errors.go:ErrProviderNotFound,errors.go:ValidationError]`
- Memory category constants `MemoryCategoryPreference`, `MemoryCategoryFact`, `MemoryCategoryContext` and DTOs `MemoryResponse`, `CreateMemoryInput`, `MemorySearchFilter`, `SearchMemoriesRequest`, `CreateMemoryRequest`, `UpdateMemoryRequest` `[memory.go:MemoryCategoryPreference,memory.go:MemoryResponse,memory.go:SearchMemoriesRequest]`
- Session/message DTOs `ToolCallRecord`, `SessionResponse`, `MessageResponse`, `AppendMessageInput`, `SearchSessionsRequest`, `SessionDetailResponse`, and `UpdateSessionRequest` `[session.go:SessionResponse,session.go:MessageResponse,session.go:SessionDetailResponse,session.go:UpdateSessionRequest]`

## Invariants
- Chat file attachments are capped at `MaxAgentFileBytes` (20 MiB) per file and `MaxChatAttachments` (5) per turn `[chat.go:MaxAgentFileBytes,chat.go:MaxChatAttachments]`
- Provider types in `CreateAgentProviderRequest` and `UpdateAgentProviderRequest` are constrained by struct validation to `gemini`, `anthropic`, `openai`, or `openrouter` `[dto.go:CreateAgentProviderRequest,dto.go:UpdateAgentProviderRequest]`
- Memory categories are constrained to `preference`, `fact`, or `context`, and search limits are bounded to `1..100` `[memory.go:MemorySearchFilter,memory.go:SearchMemoriesRequest,session.go:SearchSessionsRequest]`
- Sending an empty string on `UpdateSessionRequest.ProviderID` or `UpdateSessionRequest.ModelID` signals clearing both model override fields back to `NULL` `[session.go:UpdateSessionRequest]`

## Side Effects
- None

## Verification
- Run: `go test ./internal/agent/domain`
