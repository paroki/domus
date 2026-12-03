# internal/agent

## Overview
Facade package for the Domus AI assistant feature. Wires LLM provider management, encrypted API key storage, model routing and persona prompt settings, Casbin RBAC registration, HTTP route mounting, MCP server binding, and AI Vision extraction bridges across its internal subpackages.

## Interface
- Re-exported permissions `PermProviders`, `PermChat`, upload cap `MaxFileBytes` (`domain.MaxAgentFileBytes`, 20 MiB), and DDL helper `EnsureMemorySearchSchema(ctx, sqlDB)` `[agent.go:MaxFileBytes,agent.go:PermProviders,agent.go:PermChat,agent.go:EnsureMemorySearchSchema]`
- Feature facade and options: `Feature`, `Option`, `WithDB`, `WithSQLDB`, `WithUsers`, `WithCipher`, `WithSettings`, and `New(drivers, logger, opts...) *Feature` `[agent.go:Feature,agent.go:Option,agent.go:New]`
- Wiring and cross-feature methods: `(*Feature).SQLDB`, `SetMCPServer`, `MCPServer`, `Drivers`, `ExtractIdentityDocument`, `ExtractCantusPartitur`, `ExecuteGroupTurn`, `UploadGroupFile`, `SoftDeleteOrgGroupSession`, `SetChatModelFactory`, `SetS3Client`, `RegisterPermissions`, and `Register` `[agent.go:Feature.SetMCPServer,agent.go:Feature.ExtractIdentityDocument,agent.go:Feature.ExtractCantusPartitur,agent.go:Feature.ExecuteGroupTurn,agent.go:Feature.UploadGroupFile,agent.go:Feature.SoftDeleteOrgGroupSession,agent.go:Feature.RegisterPermissions,agent.go:Feature.Register]`
- Provider CRUD and model catalog sync: `(*Feature).ListProviders`, `CreateProvider`, `UpdateProvider`, `DeleteProvider`, and `SyncProviderModels` `[providers.go:Feature.ListProviders,providers.go:Feature.CreateProvider,providers.go:Feature.UpdateProvider,providers.go:Feature.DeleteProvider,providers.go:Feature.SyncProviderModels]`
- Setting keys `SettingModelGabriel`, `SettingModelMikael`, `SettingModelRafael`, `SettingModelYosef`, `SettingModelGregorius`, `SettingModelSesilia`, `SettingModelMemoryExtractor`, `SettingModelEmbedding`, `SettingModelVision`, `SettingPromptGabriel`, `SettingPromptMikael`, `SettingPromptRafael`, `SettingPromptYosef`, `SettingPromptGregorius`, `SettingPromptSesilia`, `SettingPromptMemoryExtractor`, and `(*Feature).RegisterSettings` `[settings.go:SettingModelGabriel,settings.go:SettingPromptGabriel,settings.go:Feature.RegisterSettings]`
- Subpackages:
  - [domain](./domain/EGM.md) — Agent DTOs, Casbin permissions, limits, and sentinel errors
  - [driver](./driver/EGM.md) — Multi-provider LLM model discovery, Eino chat/embedder adapters, and error redaction
  - [handler](./handler/EGM.md) — Fiber v3 HTTP/SSE endpoints under `/api/agent`
  - [prompts](./prompts/EGM.md) — Embedded Markdown system prompts for Gabriel, specialists, and memory extractor
  - [repo](./repo/EGM.md) — Ent + ParadeDB BM25/halfvec(768) RRF persistence for sessions, messages, and memories
  - [service](./service/EGM.md) — Eino ADK multi-agent supervisor orchestration, MCP/UI/memory tools, uploads, and vision OCR
  - [skills](./skills/EGM.md) — Embedded `*/SKILL.md` Eino `skill.Backend` for Gabriel

## Invariants
- Provider API keys are encrypted at rest with `crypt.Cipher` when configured and always returned masked (`maskAPIKey`) in `AgentProviderResponse` `[providers.go:encryptAPIKey,providers.go:decryptAPIKey,providers.go:maskAPIKey]`
- `DeleteProvider` refuses deletion with `domain.ErrProviderInUse` if any `agent.model.*` setting references `<providerID>:` `[providers.go:Feature.DeleteProvider]`
- `RegisterSettings` `OnChange` validates all non-empty `agent.model.*` values against `<providerUUID>:<modelId>` and verifies the referenced `AgentProvider` exists in the database `[settings.go:Feature.RegisterSettings]`
- `RegisterPermissions` grants `PermProviders` read/write to `user.RoleSuperAdmin` and `PermChat` read/write to `user.RoleUser` in `authz.DomainGlobal` `[agent.go:Feature.RegisterPermissions]`

## Side Effects
- Persists `AgentProvider` records in PostgreSQL and performs best-effort 5-second upstream model discovery (`drivers.DiscoverModels`) on provider create and credential updates `[providers.go:Feature.CreateProvider,providers.go:Feature.UpdateProvider,providers.go:Feature.SyncProviderModels]`
- Clears all stored `agent_memories.embedding` vectors (`UPDATE "agent_memories" SET "embedding" = NULL`) via raw `sqlDB` when `agent.model.embedding` changes after initialization `[settings.go:Feature.RegisterSettings]`
- Reconfigures or clears the active `s3x.Client` on `service.Service` whenever `storage.s3.*` settings change `[settings.go:Feature.RegisterSettings,agent.go:Feature.SetS3Client]`
- Registers Casbin policies in `authz.Enforcer` and mounts `/api/agent/*` routes on Fiber `[agent.go:Feature.RegisterPermissions,agent.go:Feature.Register]`

## Verification
- Run: `go test ./internal/agent/...`
