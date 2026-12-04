package service_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/agent/service"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/mcpx"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/user"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/require"
)

func TestLoadMCPTools_RoutingAndTenantIsolation(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewEntClient(t)
	enforcer, err := authz.NewEnforcer(db)
	require.NoError(t, err)

	userCfg := user.Config{
		SuperAdminEmail: "super@paroki.org",
		SuperAdminName:  "Super Admin",
		OTPTTL:          5 * time.Minute,
		OTPMaxAttempts:  5,
		SessionTTL:      24 * time.Hour,
		CookieName:      "domus_session",
	}
	userFeature := user.New(db, enforcer, userCfg, slog.New(slog.DiscardHandler))
	refFeature := ref.New(db, enforcer, userFeature)
	tenantFeature := tenant.New(db, enforcer, userFeature, refFeature)
	userFeature.SetParokiTenantDirectory(tenantFeature)
	require.NoError(t, authz.RegisterFeatures(ctx, enforcer, userFeature, refFeature, tenantFeature))
	require.NoError(t, userFeature.Bootstrap(ctx))

	u, err := userFeature.EnsureUser(ctx, "umat@paroki.org", "Umat", "", "email", "umat@paroki.org")
	require.NoError(t, err)
	keuskupan, err := db.Keuskupan.Create().SetKode(1).SetSlug("kaj").SetNama("KAJ").Save(ctx)
	require.NoError(t, err)
	paroki, err := db.Paroki.Create().SetKeuskupanID(keuskupan.ID).SetKode(1).SetSlug("p1").SetNama("Paroki Satu").Save(ctx)
	require.NoError(t, err)

	srv := mcpx.NewServer("domus", userFeature, refFeature)
	noopHandler := func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, map[string]string, error) {
		return nil, map[string]string{"ok": "1"}, nil
	}
	for _, name := range []string{
		"event_list",
		"umat_search",
		"liturgi_list_misa",
		"liturgi_list_tugas",
		"liturgi_create_misa",
		"liturgi_respond_tugas",
		"liturgi_set_lagu",
		"cantus_search",
		"cantus_create",
		"daftar_lagu_list",
		"daftar_lagu_create",
	} {
		mcp.AddTool(srv, &mcp.Tool{Name: name, Description: name}, noopHandler)
	}

	turnCtx := authx.WithPrincipal(ctx, authx.Principal{UserID: u.ID, ParokiID: paroki.ID})
	sess, err := mcpx.ConnectInMemory(turnCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })

	set, err := service.LoadMCPTools(turnCtx, sess)
	require.NoError(t, err)

	collectNames := func(tools []tool.BaseTool) []string {
		names := make([]string, 0, len(tools))
		for _, tl := range tools {
			info, infoErr := tl.Info(turnCtx)
			require.NoError(t, infoErr)
			names = append(names, info.Name)
		}
		return names
	}

	mikaelNames := collectNames(set.Mikael)
	rafaelNames := collectNames(set.Rafael)
	yosefNames := collectNames(set.Yosef)
	gregoriusNames := collectNames(set.Gregorius)
	sesiliaNames := collectNames(set.Sesilia)

	require.Equal(t, []string{"event_list"}, mikaelNames)

	require.Contains(t, rafaelNames, "ref_get_paroki")
	require.Contains(t, rafaelNames, "user_get_me")
	require.NotContains(t, rafaelNames, "agent_remember")
	require.NotContains(t, rafaelNames, "cantus_search")

	require.Contains(t, yosefNames, "umat_search")
	require.Contains(t, yosefNames, "ref_get_paroki")
	require.NotContains(t, yosefNames, "user_get_me")

	require.Contains(t, gregoriusNames, "liturgi_list_misa")
	require.Contains(t, gregoriusNames, "liturgi_list_tugas")
	require.Contains(t, gregoriusNames, "liturgi_create_misa")
	require.Contains(t, gregoriusNames, "liturgi_respond_tugas")
	require.NotContains(t, gregoriusNames, "liturgi_set_lagu")

	require.Contains(t, sesiliaNames, "cantus_search")
	require.Contains(t, sesiliaNames, "cantus_create")
	require.Contains(t, sesiliaNames, "daftar_lagu_list")
	require.Contains(t, sesiliaNames, "daftar_lagu_create")
	require.Contains(t, sesiliaNames, "liturgi_list_misa")
	require.Contains(t, sesiliaNames, "liturgi_set_lagu")
	require.NotContains(t, sesiliaNames, "liturgi_create_misa")
	require.NotContains(t, sesiliaNames, "liturgi_list_tugas")
	require.NotContains(t, sesiliaNames, "liturgi_respond_tugas")

	var refGetParoki tool.InvokableTool
	for _, tl := range set.Rafael {
		info, infoErr := tl.Info(turnCtx)
		require.NoError(t, infoErr)
		if info.Name == "ref_get_paroki" {
			refGetParoki = tl.(tool.InvokableTool)
			break
		}
	}
	require.NotNil(t, refGetParoki)
	out, err := refGetParoki.InvokableRun(turnCtx, `{}`)
	require.NoError(t, err)
	require.Contains(t, out, paroki.ID.String())
}

func TestLoadMCPToolsForChannel_WhatsAppGroupAllowlistAndPII(t *testing.T) {
	ctx := context.Background()
	linkedOrgID := uuid.New()
	otherOrgID := uuid.New()

	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0"}, nil)
	noopHandler := func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, map[string]string, error) {
		return nil, map[string]string{"ok": "1"}, nil
	}

	// Register all 10 allowlisted tools + disallowed write/PII tools.
	for _, name := range []string{
		"event_list", "event_get", "event_create",
		"org_list_jabatan", "ref_get_paroki", "tenant_get_current", "user_get_me", "klerus_list",
		"umat_search", "umat_get",
		"liturgi_list_misa", "liturgi_list_tugas", "liturgi_create_misa", "liturgi_set_lagu",
		"cantus_search", "cantus_get", "cantus_create",
	} {
		mcp.AddTool(srv, &mcp.Tool{Name: name, Description: name}, noopHandler)
	}

	type orgMembersArgs struct {
		OrgID string `json:"orgId"`
	}
	var seenOrgID string
	mcp.AddTool(srv, &mcp.Tool{Name: "org_list_members", Description: "list members"}, func(_ context.Context, _ *mcp.CallToolRequest, args orgMembersArgs) (*mcp.CallToolResult, map[string]any, error) {
		seenOrgID = args.OrgID
		return nil, map[string]any{
			"members": []map[string]any{
				{
					"id":    uuid.NewString(),
					"name":  "Budi Santoso",
					"role":  "ketua",
					"phone": "+6281234567890",
					"email": "budi@example.com",
				},
			},
		}, nil
	})

	sess, err := mcpx.ConnectInMemory(ctx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })

	set, err := service.LoadMCPToolsForChannel(ctx, sess, service.ChannelWhatsAppGroup, linkedOrgID)
	require.NoError(t, err)

	collectNames := func(tools []tool.BaseTool) []string {
		names := make([]string, 0, len(tools))
		for _, tl := range tools {
			info, infoErr := tl.Info(ctx)
			require.NoError(t, infoErr)
			names = append(names, info.Name)
		}
		return names
	}

	require.ElementsMatch(t, []string{"event_list", "event_get"}, collectNames(set.Mikael))
	require.ElementsMatch(t, []string{"org_list_members", "org_list_jabatan", "ref_get_paroki", "tenant_get_current"}, collectNames(set.Rafael))
	require.Empty(t, set.Yosef)
	require.ElementsMatch(t, []string{"liturgi_list_misa", "liturgi_list_tugas"}, collectNames(set.Gregorius))
	require.ElementsMatch(t, []string{"cantus_search", "cantus_get"}, collectNames(set.Sesilia))

	var orgMembersTool tool.InvokableTool
	for _, tl := range set.Rafael {
		info, infoErr := tl.Info(ctx)
		require.NoError(t, infoErr)
		if info.Name == "org_list_members" {
			orgMembersTool = tl.(tool.InvokableTool)
			break
		}
	}
	require.NotNil(t, orgMembersTool)

	// Cross-org orgId must be rejected with an error.
	_, err = orgMembersTool.InvokableRun(ctx, `{"orgId":"`+otherOrgID.String()+`"}`)
	require.Error(t, err)

	// Omitted orgId is locked to linkedOrgID and phone/email are stripped from output.
	out, err := orgMembersTool.InvokableRun(ctx, `{}`)
	require.NoError(t, err)
	require.Equal(t, linkedOrgID.String(), seenOrgID)

	var parsed map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	members := parsed["members"].([]any)
	require.Len(t, members, 1)
	member := members[0].(map[string]any)
	require.Equal(t, "Budi Santoso", member["name"])
	require.NotContains(t, member, "phone")
	require.NotContains(t, member, "email")
}
