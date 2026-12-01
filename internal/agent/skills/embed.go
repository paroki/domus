// Package skills embeds Gabriel's domain skills and exposes them as an Eino skill.Backend.
package skills

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/cloudwego/eino/adk/middlewares/skill"
	"gopkg.in/yaml.v3"
)

//go:embed */SKILL.md
var skillFS embed.FS

// Backend implements skill.Backend over the embedded SKILL.md files.
type Backend struct {
	skills map[string]skill.Skill
	order  []string
}

// NewBackend parses all embedded */SKILL.md files into an in-memory skill.Backend.
func NewBackend() (*Backend, error) {
	entries, err := fs.Glob(skillFS, "*/SKILL.md")
	if err != nil {
		return nil, fmt.Errorf("skills: glob: %w", err)
	}
	sort.Strings(entries)

	b := &Backend{
		skills: make(map[string]skill.Skill, len(entries)),
		order:  make([]string, 0, len(entries)),
	}
	for _, entry := range entries {
		raw, readErr := skillFS.ReadFile(entry)
		if readErr != nil {
			return nil, fmt.Errorf("skills: read %s: %w", entry, readErr)
		}
		sk, parseErr := parseSkillFile(entry, string(raw))
		if parseErr != nil {
			return nil, parseErr
		}
		if _, dup := b.skills[sk.Name]; dup {
			return nil, fmt.Errorf("skills: duplicate skill name %q", sk.Name)
		}
		b.skills[sk.Name] = sk
		b.order = append(b.order, sk.Name)
	}
	return b, nil
}

// List returns the frontmatter of all embedded skills in deterministic order.
func (b *Backend) List(_ context.Context) ([]skill.FrontMatter, error) {
	out := make([]skill.FrontMatter, 0, len(b.order))
	for _, name := range b.order {
		out = append(out, b.skills[name].FrontMatter)
	}
	return out, nil
}

// Get returns the full skill definition by name.
func (b *Backend) Get(_ context.Context, name string) (skill.Skill, error) {
	sk, ok := b.skills[name]
	if !ok {
		return skill.Skill{}, fmt.Errorf("skill %q not found", name)
	}
	return sk, nil
}

func parseSkillFile(filePath, raw string) (skill.Skill, error) {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	if !strings.HasPrefix(normalized, "---\n") {
		return skill.Skill{}, fmt.Errorf("skills: %s missing YAML frontmatter", filePath)
	}
	rest := strings.TrimPrefix(normalized, "---\n")
	idx := strings.Index(rest, "\n---\n")
	if idx < 0 {
		return skill.Skill{}, fmt.Errorf("skills: %s unterminated YAML frontmatter", filePath)
	}
	fmRaw := rest[:idx]
	body := strings.TrimSpace(rest[idx+len("\n---\n"):])

	var fm skill.FrontMatter
	if err := yaml.Unmarshal([]byte(fmRaw), &fm); err != nil {
		return skill.Skill{}, fmt.Errorf("skills: %s invalid frontmatter: %w", filePath, err)
	}
	if strings.TrimSpace(fm.Name) == "" {
		return skill.Skill{}, fmt.Errorf("skills: %s missing frontmatter name", filePath)
	}
	return skill.Skill{
		FrontMatter:   fm,
		Content:       body,
		BaseDirectory: path.Dir(filePath),
	}, nil
}
