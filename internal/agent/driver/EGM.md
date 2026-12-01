# internal/agent/driver

## Overview
Provides multi-provider LLM HTTP model discovery, Eino `ToolCallingChatModel` construction, 768-dimension Eino `Embedder` construction with BM25 fallback, and provider error normalization with API key redaction across Gemini, Anthropic, OpenAI, and OpenRouter.

## Interface
- `Registry` and `NewRegistry(httpClient *http.Client) *Registry` `[driver.go:Registry,driver.go:NewRegistry]`
- `(*Registry).DiscoverModels(ctx, provider, baseURL, apiKey) ([]domain.ProviderModelItem, error)` `[driver.go:Registry.DiscoverModels]`
- `(*Registry).NewChatModel(ctx, provider, baseURL, apiKey, modelID) (model.ToolCallingChatModel, error)` `[eino_model.go:Registry.NewChatModel]`
- `EmbeddingDimensions` (768), `(*Registry).NewEmbedder(ctx, provider, baseURL, apiKey, modelID) (embedding.Embedder, error)`, and `(*Registry).EmbedTextBestEffort(ctx, provider, baseURL, apiKey, modelID, text, logger) []float32` `[eino_embedder.go:EmbeddingDimensions,eino_embedder.go:Registry.NewEmbedder,eino_embedder.go:Registry.EmbedTextBestEffort]`
- `WrapProviderError(err error, apiKey string) error` `[eino_errors.go:WrapProviderError]`

## Invariants
- `NewRegistry` clones `http.DefaultTransport` with a 60-second `ResponseHeaderTimeout` when `httpClient` is `nil` `[driver.go:NewRegistry]`
- Every upstream error returned from HTTP discovery, chat generation/streaming, or embedding setup passes through `redactAPIKey` / `WrapProviderError` so raw API keys are replaced with `[REDACTED]` and mapped to domain sentinels (`ErrProviderAuthFailed`, `ErrProviderRateLimited`, `ErrProviderRequestInvalid`, `ErrProviderOverloaded`, `ErrProviderUnavailable`) `[driver.go:redactAPIKey,driver.go:providerStatusSentinel,eino_errors.go:WrapProviderError]`
- `NewChatModel` wraps provider models in `wrappedChatModel` so `Generate`, `Stream`, and `WithTools` consistently normalize errors, and configures Anthropic Claude with `defaultClaudeMaxTokens` (4096) and `AutoCacheControl` `[eino_model.go:NewChatModel,eino_model.go:wrappedChatModel]`
- `NewEmbedder` enforces `EmbeddingDimensions` (768) for Gemini, OpenAI, and OpenRouter and rejects Anthropic (`ErrProviderUnavailable`); `EmbedTextBestEffort` returns `nil` on any error, blank input, or dimension mismatch for BM25-only fallback `[eino_embedder.go:EmbeddingDimensions,eino_embedder.go:Registry.NewEmbedder,eino_embedder.go:Registry.EmbedTextBestEffort]`

## Side Effects
- Performs outbound HTTPS GET requests to provider `/models` endpoints (`generativelanguage.googleapis.com`, `api.anthropic.com`, `api.openai.com`, `openrouter.ai`, or custom `baseURL`) `[anthropic.go:discoverAnthropicModels,gemini.go:discoverGeminiModels,openai.go:discoverOpenAIModels]`
- Performs outbound LLM chat and embedding API requests via Eino provider SDK clients (`genai`, `claude`, `openai`, `openrouter`) `[eino_model.go:Registry.NewChatModel,eino_embedder.go:Registry.NewEmbedder]`
- Logs warnings via `slog.Logger` when `EmbedTextBestEffort` degrades to BM25-only `[eino_embedder.go:Registry.EmbedTextBestEffort]`

## Verification
- Run: `go test ./internal/agent/driver`
