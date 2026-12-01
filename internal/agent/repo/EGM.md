# internal/agent/repo

## Overview
Implements PostgreSQL persistence for AI conversation sessions, messages, and long-term memories using Ent ORM alongside raw `*sql.DB` ParadeDB BM25 and `pgvector` `halfvec(768)` HNSW hybrid RRF search.

## Interface
- `EmbeddingDimensions` (768), `Repository`, `New(client *ent.Client, sqlDB *sql.DB) *Repository`, and `EnsureMemorySearchSchema(ctx, sqlDB) error` `[repo.go:EmbeddingDimensions,repo.go:Repository,repo.go:New,repo.go:EnsureMemorySearchSchema]`
- Memory persistence and search: `(*Repository).CreateMemory`, `UpdateMemory`, `DeleteMemory`, `ClearAllEmbeddings`, and `SearchMemories` `[memory.go:Repository.CreateMemory,memory.go:Repository.UpdateMemory,memory.go:Repository.DeleteMemory,memory.go:Repository.ClearAllEmbeddings,memory.go:Repository.SearchMemories]`
- Session and message persistence: `(*Repository).CreateSession`, `GetSession`, `UpdateSession`, `SoftDeleteSession`, `SearchSessions`, `AppendMessages`, and `ListMessages` `[session.go:Repository.CreateSession,session.go:Repository.GetSession,session.go:Repository.UpdateSession,session.go:Repository.SoftDeleteSession,session.go:Repository.SearchSessions,session.go:Repository.AppendMessages,session.go:Repository.ListMessages]`

## Invariants
- All session, message, and memory reads/writes are strictly scoped by `(parokiID, userID)`; session queries additionally filter `DeletedAtIsNil()` and return `domain.ErrSessionNotFound` when missing `[session.go:Repository.GetSession,memory.go:Repository.UpdateMemory,memory.go:Repository.DeleteMemory]`
- `formatHalfvecLiteral` enforces exact `EmbeddingDimensions` (768) and rejects `NaN` or `Inf` values before writing `halfvec(768)` SQL literals `[repo.go:formatHalfvecLiteral]`
- `SearchMemories` uses deterministic keyset pagination `(created_at DESC, id DESC)` when `q` is empty, ParadeDB BM25-only search when `q` is non-empty without a 768-d vector, and Reciprocal Rank Fusion (`k=60`) combining BM25 and cosine HNSW (`<=>`) when `len(vec) == 768` `[memory.go:Repository.SearchMemories,memory.go:Repository.searchMemoriesBM25,memory.go:Repository.searchMemoriesRRF]`
- `SearchMemories` and `SearchSessions` clamp `limit` to `[1, 100]` (defaulting to `20` when `<= 0`) `[memory.go:Repository.SearchMemories,session.go:Repository.SearchSessions]`
- `AppendMessages` inserts message batches and updates `session.last_message_at` atomically within a single Ent database transaction `[session.go:Repository.AppendMessages]`

## Side Effects
- Executes DDL in `EnsureMemorySearchSchema` to add `agent_memories.embedding halfvec(768)` and create `agent_memories_bm25_idx` (BM25) and `agent_memories_embedding_hnsw_idx` (HNSW) `[repo.go:EnsureMemorySearchSchema]`
- Performs PostgreSQL reads/writes via Ent and raw `sqlDB.ExecContext` / `sqlDB.QueryContext` on `agent_sessions`, `agent_messages`, and `agent_memories` `[memory.go:Repository.CreateMemory,memory.go:Repository.ClearAllEmbeddings,session.go:Repository.AppendMessages]`

## Verification
- Run: `go test ./internal/agent/repo`
