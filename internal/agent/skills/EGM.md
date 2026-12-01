# internal/agent/skills

## Overview
Embeds Gabriel's Markdown domain skills (`*/SKILL.md`) at compile time and exposes them as an in-memory Eino `skill.Backend` for the supervisor's skill middleware.

## Interface
- `Backend` struct implementing `skill.Backend`, `NewBackend() (*Backend, error)`, `(*Backend).List(ctx) ([]skill.FrontMatter, error)`, and `(*Backend).Get(ctx, name) (skill.Skill, error)` `[embed.go:Backend,embed.go:NewBackend,embed.go:Backend.List,embed.go:Backend.Get]`

## Invariants
- All embedded `*/SKILL.md` files must begin with terminated YAML frontmatter (`---\n...\n---\n`) containing a non-empty `name` field, and skill names must be globally unique `[embed.go:NewBackend,embed.go:parseSkillFile]`
- `List` returns embedded skill frontmatter in deterministic lexicographical file order (`sort.Strings`) `[embed.go:NewBackend,embed.go:Backend.List]`

## Side Effects
- None

## Verification
- Run: `go test ./internal/agent/skills`
