# testutil

## Overview
Shared testing helpers for Fiber v3 HTTP API integration suites (`ApiTestSuite`) and schema-isolated PostgreSQL/ParadeDB Ent clients (`NewEntClient`, `NewEntClientWithDB`).

## Interface
- `ApiTestSuite[T any]` (`[api.go:ApiTestSuite]`): Generic `testify/suite.Suite` providing Fiber v3 HTTP test helpers:
  - Suite lifecycle: `WithFeatures` (`[api.go:WithFeatures]`), `SetApp` (`[api.go:SetApp]`), `SetupSuite` (`[api.go:SetupSuite]`), `SetupTest` (`[api.go:SetupTest]`).
  - Request state: `GetHttpResponse` (`[api.go:GetHttpResponse]`), `SetHeader` (`[api.go:SetHeader]`), `SetCookie` (`[api.go:SetCookie]`), `ClearCookies` (`[api.go:ClearCookies]`).
  - Request execution: `Request` (`[api.go:Request]`), `RequestWithToken` (`[api.go:RequestWithToken]`), `RequestMultipart` (`[api.go:RequestMultipart]`).
  - Response decoding: `GetResponse` (`[api.go:GetResponse]`), `PagedResponse` (`[api.go:PagedResponse]`), `GetErrorResponse` (`[api.go:GetErrorResponse]`).
  - Status assertions: `AssertStatus` (`[api.go:AssertStatus]`), `OK` (`[api.go:OK]`), `Created` (`[api.go:Created]`), `NoContent` (`[api.go:NoContent]`), `BadRequest` (`[api.go:BadRequest]`), `Unauthorized` (`[api.go:Unauthorized]`), `Forbidden` (`[api.go:Forbidden]`), `NotFound` (`[api.go:NotFound]`), `Conflict` (`[api.go:Conflict]`), `UnprocessableEntity` (`[api.go:UnprocessableEntity]`).
- `DecodeAs[R any](s interface{ GetHttpResponse() *http.Response }) httpx.Envelope[R]` (`[api.go:DecodeAs]`): Decodes `resp.Body` into `httpx.Envelope[R]` and restores `resp.Body` for subsequent reads.
- `NewEntClient(t testing.TB) *ent.Client` (`[ent.go:NewEntClient]`): Creates an isolated Ent client with migrated schema on PostgreSQL/ParadeDB.
- `NewEntClientWithDB(t testing.TB) (*ent.Client, *sql.DB, string)` (`[ent.go:NewEntClientWithDB]`): Creates an isolated Ent client and returns its `*sql.DB` and dialect name (`postgres`).
- Subdirectories:
  - `mocks`: `./mocks/README.md` - Generated GoMock implementations (`MockPingService`, `MockPingServiceMockRecorder`, `NewMockPingService`).

## Invariants
- `SetupTest` resets `Cookies`, `Headers`, `BearerToken`, `HttpResponse`, and `Context` (`context.Background()`) before each test (`[api.go:SetupTest]`).
- `RequestWithToken` restores the previous `BearerToken` after the request completes (`[api.go:RequestWithToken]`).
- `Request` and `RequestMultipart` lazily initialize `s.App` via `SetupSuite` when nil and enforce a 10-second `fiber.TestConfig` timeout (`[api.go:Request]`, `[api.go:RequestMultipart]`).
- `DecodeAs` restores `resp.Body` via `io.NopCloser(bytes.NewReader(raw))` after reading; panics if `t == nil` and the response is nil or read/unmarshal fails (`[api.go:DecodeAs]`).
- `NewEntClientWithDB` defaults to `defaultTestDSN` (`postgres://domus:domus@localhost:5432/domus_test?sslmode=disable`) when `TEST_DSN` is unset (`[ent.go:NewEntClientWithDB]`, `[ent.go:defaultTestDSN]`).
- Each `newPostgresEntClient` call isolates tests in a unique PostgreSQL schema `test_<pid>_<counter>` with `search_path=<schema>,public` (`[ent.go:newPostgresEntClient]`, `[ent.go:entDBCounter]`).

## Side Effects
- Executes in-process HTTP requests against `s.App` and mutates `s.HttpResponse` (`[api.go:Request]`, `[api.go:RequestMultipart]`).
- Reads `TEST_DSN` from the process environment (`[ent.go:NewEntClientWithDB]`).
- Opens PostgreSQL connections via `pgx`, runs `CREATE EXTENSION IF NOT EXISTS vector` and `CREATE EXTENSION IF NOT EXISTS pg_search CASCADE`, creates a unique schema, migrates Ent schema via `enttest.NewClient`, and registers `t.Cleanup` to close the client and execute `DROP SCHEMA IF EXISTS <schema> CASCADE` (`[ent.go:newPostgresEntClient]`).

## Verification
- Run: `go test ./...`
