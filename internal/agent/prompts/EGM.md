# internal/agent/prompts

## Overview
Embeds the default Markdown system prompts for Gabriel (Domus application Frontdesk / multi-agent supervisor), its five specialist sub-agents (`Mikael`, `Rafael`, `Yosef`, `Gregorius`, `Sesilia`), and the background `MemoryExtractor`.

## Interface
- Exported embedded prompt strings `Gabriel`, `Mikael`, `Rafael`, `Yosef`, `Gregorius`, `Sesilia`, and `MemoryExtractor` `[prompts.go:Gabriel,prompts.go:Mikael,prompts.go:Rafael,prompts.go:Yosef,prompts.go:Gregorius,prompts.go:Sesilia,prompts.go:MemoryExtractor]`

## Invariants
- Each exported prompt variable is compiled into the binary at build time via `//go:embed` from its corresponding `*.md` file (`gabriel.md`, `mikael.md`, `rafael.md`, `yosef.md`, `gregorius.md`, `sesilia.md`, `memory_extractor.md`) `[prompts.go:Gabriel,prompts.go:MemoryExtractor]`
- `gabriel.md`, `mikael.md`, and `gregorius.md` enforce single-hop event routing (`Mikael` owns all `event_*` schedule queries, `Gregorius` owns liturgical duties/`petugas`) and stop-on-empty (`[]`) without re-invoking sub-agents or retrying unrequested date/status filters `[gabriel.md,mikael.md,gregorius.md]`

## Side Effects
- None

## Verification
- Run: `go test ./internal/agent/prompts`
