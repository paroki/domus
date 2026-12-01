# mcpx

## Overview
Bootstraps the Model Context Protocol (MCP) server for Domus, providing the `MCPFeature` registration hook, a built-in `system_ping` diagnostic tool, a Fiber v3 Streamable HTTP handler adapter that propagates `authx.Principal`, and an in-memory client/server transport bridge for in-process agents.

## Interface
- `[mcpx.go:MCPFeature]` - Interface (`RegisterMCP(s *mcp.Server)`) implemented by feature facades exposing MCP tools.
- `[mcpx.go:PrincipalResolver]` - Function type `func(c fiber.Ctx) (authx.Principal, bool)` extracting authenticated identity from Fiber requests.
- `[mcpx.go:PingInput]`, `[mcpx.go:PingOutput]` - Schema types for the built-in `system_ping` tool.
- `[mcpx.go:NewServer]` - Initializes an `*mcp.Server` (defaulting empty `appName` to `"domus"`), registers `system_ping`, and calls `RegisterFeatures`.
- `[mcpx.go:RegisterFeatures]` - Invokes `RegisterMCP` on every passed feature implementing `MCPFeature`.
- `[mcpx.go:NewHandler]` - Adapts `mcp.NewStreamableHTTPHandler` (with `JSONResponse: true`) to Fiber v3 and forwards `authx.Principal` into the `http.Request` context.
- `[mcpx.go:ConnectInMemory]` - Connects an in-process `"domus-agent"` `*mcp.ClientSession` to `server` via `mcp.NewInMemoryTransports()`, binding `ctx` (including any `authx.Principal`) to tool invocations.

## Invariants
- `[mcpx.go:NewServer]` - Always registers the `system_ping` tool and defaults empty `appName` to `"domus"`.
- `[mcpx.go:NewHandler]` - Propagates the resolved `authx.Principal` from Fiber's local context into `http.Request.Context()` before invoking the MCP HTTP handler.
- `[mcpx.go:ConnectInMemory]` - Closes the server session if `client.Connect` fails.

## Side Effects
- `[mcpx.go:ConnectInMemory]` - Spawns in-memory client/server MCP transport sessions tied to `ctx`.
- `[mcpx.go:NewHandler]` - Mutates `fiber.Ctx` context via `c.SetContext` when `resolver` returns a `Principal`, and writes Streamable HTTP JSON responses.

## Verification
- Run: `go test ./internal/platform/mcpx`
