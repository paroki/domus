package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Per-agent MCP tool routing constants (never hardcoded in DB prompts).
var (
	GabrielAllowedMCPTools = map[string]bool{}

	MikaelMCPPrefixes   = []string{"event_"}
	RafaelMCPPrefixes   = []string{"org_", "ref_", "tenant_", "user_", "klerus_"}
	YosefMCPPrefixes    = []string{"umat_"}
	YosefSharedMCPTools = map[string]bool{
		"ref_get_paroki":         true,
		"tenant_get_current":     true,
		"tenant_list_wilayah":    true,
		"tenant_list_lingkungan": true,
	}
	GregoriusMCPPrefixes = []string{"liturgi_"}
	GregoriusExcluded    = map[string]bool{"liturgi_set_lagu": true}
	SesiliaMCPPrefixes   = []string{"cantus_", "daftar_lagu_"}
	SesiliaSharedTools   = map[string]bool{
		"liturgi_list_misa": true,
		"liturgi_set_lagu":  true,
	}

	// ChannelWhatsAppGroup identifies the shared WhatsApp organization group channel.
	ChannelWhatsAppGroup = "whatsapp_group"

	waGroupMikaelTools = map[string]bool{
		"event_list": true,
		"event_get":  true,
	}
	waGroupRafaelTools = map[string]bool{
		"org_list_members":   true,
		"org_list_jabatan":   true,
		"ref_get_paroki":     true,
		"tenant_get_current": true,
	}
	waGroupGregoriusTools = map[string]bool{
		"liturgi_list_misa":  true,
		"liturgi_list_tugas": true,
	}
	waGroupSesiliaTools = map[string]bool{
		"cantus_search":    true,
		"cantus_get":       true,
		"daftar_lagu_list": true,
		"daftar_lagu_get":  true,
	}
)

// MCPToolSet holds partitioned MCP tools for each specialist sub-agent.
type MCPToolSet struct {
	Mikael    []tool.BaseTool
	Rafael    []tool.BaseTool
	Yosef     []tool.BaseTool
	Gregorius []tool.BaseTool
	Sesilia   []tool.BaseTool
}

type mcpToolAdapter struct {
	session     *mcp.ClientSession
	mcpTool     *mcp.Tool
	toolInfo    *schema.ToolInfo
	channel     string
	linkedOrgID uuid.UUID
}

func newMCPToolAdapter(session *mcp.ClientSession, mt *mcp.Tool, channel string, linkedOrgID uuid.UUID) (*mcpToolAdapter, error) {
	var params *schema.ParamsOneOf
	if mt.InputSchema != nil {
		raw, err := json.Marshal(mt.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("marshal mcp schema %s: %w", mt.Name, err)
		}
		var js jsonschema.Schema
		if err := json.Unmarshal(raw, &js); err != nil {
			return nil, fmt.Errorf("unmarshal mcp jsonschema %s: %w", mt.Name, err)
		}
		params = schema.NewParamsOneOfByJSONSchema(&js)
	}
	return &mcpToolAdapter{
		session:     session,
		mcpTool:     mt,
		channel:     channel,
		linkedOrgID: linkedOrgID,
		toolInfo: &schema.ToolInfo{
			Name:        mt.Name,
			Desc:        mt.Description,
			ParamsOneOf: params,
		},
	}, nil
}

func (a *mcpToolAdapter) Info(_ context.Context) (*schema.ToolInfo, error) {
	return a.toolInfo, nil
}

func (a *mcpToolAdapter) InvokableRun(ctx context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	var args map[string]any
	if trimmed := strings.TrimSpace(argumentsInJSON); trimmed != "" && trimmed != "null" {
		if err := json.Unmarshal([]byte(trimmed), &args); err != nil {
			return "", fmt.Errorf("invalid arguments JSON for %s: %w", a.mcpTool.Name, err)
		}
	}
	isGroupOrgTool := a.channel == ChannelWhatsAppGroup &&
		(a.mcpTool.Name == "org_list_members" || a.mcpTool.Name == "org_list_jabatan")
	if isGroupOrgTool {
		if args == nil {
			args = make(map[string]any)
		}
		if rawOrgID, ok := args["orgId"]; ok && rawOrgID != nil {
			reqOrgID := strings.TrimSpace(fmt.Sprint(rawOrgID))
			if reqOrgID != "" && reqOrgID != a.linkedOrgID.String() {
				return "", fmt.Errorf("tool %s error: cross-org orgId is not allowed", a.mcpTool.Name)
			}
		}
		args["orgId"] = a.linkedOrgID.String()
	}
	res, err := a.session.CallTool(ctx, &mcp.CallToolParams{
		Name:      a.mcpTool.Name,
		Arguments: args,
	})
	if err != nil {
		return "", err
	}
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	text := strings.Join(parts, "\n")
	if res.IsError {
		return fmt.Sprintf("Tool %s error: %s", a.mcpTool.Name, text), nil
	}
	if isGroupOrgTool {
		text = redactOrgPIIJSON(text)
	}
	return text, nil
}

func redactOrgPIIJSON(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return raw
	}
	var v any
	if err := json.Unmarshal([]byte(trimmed), &v); err != nil {
		return raw
	}
	stripPIIKeys(v)
	b, err := json.Marshal(v)
	if err != nil {
		return raw
	}
	return string(b)
}

func stripPIIKeys(v any) {
	switch val := v.(type) {
	case map[string]any:
		for k, child := range val {
			if strings.EqualFold(k, "phone") || strings.EqualFold(k, "email") {
				delete(val, k)
				continue
			}
			stripPIIKeys(child)
		}
	case []any:
		for _, item := range val {
			stripPIIKeys(item)
		}
	}
}

// LoadMCPTools lists tools from an open in-process MCP ClientSession and partitions them
// by Go-constant routing rules across Mikael, Rafael, Yosef, Gregorius, and Sesilia.
func LoadMCPTools(ctx context.Context, session *mcp.ClientSession) (MCPToolSet, error) {
	return LoadMCPToolsForChannel(ctx, session, "web", uuid.Nil)
}

// LoadMCPToolsForChannel lists tools from an open in-process MCP ClientSession and partitions them
// according to channel policy. On ChannelWhatsAppGroup, only the strict read-only allowlist is loaded
// (Yosef receives zero tools) and org_list_members/org_list_jabatan enforce linkedOrgID + PII redaction.
func LoadMCPToolsForChannel(
	ctx context.Context,
	session *mcp.ClientSession,
	channel string,
	linkedOrgID uuid.UUID,
) (MCPToolSet, error) {
	var set MCPToolSet
	if session == nil {
		return set, nil
	}
	isWAGroup := channel == ChannelWhatsAppGroup
	for mt, iterErr := range session.Tools(ctx, nil) {
		if iterErr != nil {
			return MCPToolSet{}, iterErr
		}
		if mt == nil {
			continue
		}

		var toMikael, toRafael, toYosef, toGregorius, toSesilia bool
		if isWAGroup {
			toMikael = waGroupMikaelTools[mt.Name]
			toRafael = waGroupRafaelTools[mt.Name]
			toGregorius = waGroupGregoriusTools[mt.Name]
			toSesilia = waGroupSesiliaTools[mt.Name]
		} else {
			toMikael = hasAnyPrefix(mt.Name, MikaelMCPPrefixes)
			toRafael = hasAnyPrefix(mt.Name, RafaelMCPPrefixes)
			toYosef = hasAnyPrefix(mt.Name, YosefMCPPrefixes) || YosefSharedMCPTools[mt.Name]
			toGregorius = hasAnyPrefix(mt.Name, GregoriusMCPPrefixes) && !GregoriusExcluded[mt.Name]
			toSesilia = hasAnyPrefix(mt.Name, SesiliaMCPPrefixes) || SesiliaSharedTools[mt.Name]
		}

		if !toMikael && !toRafael && !toYosef && !toGregorius && !toSesilia {
			continue
		}

		adapter, err := newMCPToolAdapter(session, mt, channel, linkedOrgID)
		if err != nil {
			return MCPToolSet{}, err
		}
		if toMikael {
			set.Mikael = append(set.Mikael, adapter)
		}
		if toRafael {
			set.Rafael = append(set.Rafael, adapter)
		}
		if toYosef {
			set.Yosef = append(set.Yosef, adapter)
		}
		if toGregorius {
			set.Gregorius = append(set.Gregorius, adapter)
		}
		if toSesilia {
			set.Sesilia = append(set.Sesilia, adapter)
		}
	}
	return set, nil
}

func hasAnyPrefix(name string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}
