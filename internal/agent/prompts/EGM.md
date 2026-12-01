# internal/agent/prompts

## Overview
Embeds the default Markdown system prompts for the Domus AI multi-agent supervisor (`Gabriel`), its five specialist sub-agents (`Mikael`, `Rafael`, `Yosef`, `Gregorius`, `Sesilia`), and the background `MemoryExtractor`.

## Interface
- Exported embedded prompt strings `Gabriel`, `Mikael`, `Rafael`, `Yosef`, `Gregorius`, `Sesilia`, and `MemoryExtractor` `[prompts.go:Gabriel,prompts.go:Mikael,prompts.go:Rafael,prompts.go:Yosef,prompts.go:Gregorius,prompts.go:Sesilia,prompts.go:MemoryExtractor]`

## Invariants
- Each exported prompt variable is compiled into the binary at build time via `//go:embed` from its corresponding `*.md` file (`gabriel.md`, `mikael.md`, `rafael.md`, `yosef.md`, `gregorius.md`, `sesilia.md`, `memory_extractor.md`) `[prompts.go:Gabriel,prompts.go:MemoryExtractor]`

## Side Effects
- None

## Verification
- Run: `go test ./internal/agent/prompts`
