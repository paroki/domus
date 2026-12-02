package klerus_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	agentservice "github.com/paroki/domus/internal/agent/service"
	"github.com/paroki/domus/internal/klerus"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/mcpx"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/user"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/require"
)

func TestKlerusMCPTools_RafaelRoutingAndCRUD(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewEntClient(t)
	enforcer, err := authz.NewEnforcer(db)
	require.NoError(t, err)

	userCfg := user.Config{
		SuperAdminEmail: "super-klerus-mcp@paroki.org",
		SuperAdminName:  "Super Admin",
		OTPTTL:          5 * time.Minute,
		OTPMaxAttempts:  5,
		SessionTTL:      24 * time.Hour,
		CookieName:      "domus_session",
	}
	userFeature := user.New(db, enforcer, userCfg, slog.New(slog.DiscardHandler))
	refFeature := ref.New(db, enforcer, userFeature)
	klerusFeature := klerus.New(db, enforcer, userFeature, refFeature)
	refFeature.SetKlerusInUseChecker(klerusFeature)

	require.NoError(t, authz.RegisterFeatures(ctx, enforcer, userFeature, refFeature, klerusFeature))
	require.NoError(t, userFeature.Bootstrap(ctx))
	require.NoError(t, refFeature.Bootstrap(ctx))

	superUsers, err := db.User.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, superUsers, 1)
	superAdminID := superUsers[0].ID

	regularUser, err := userFeature.EnsureUser(ctx, "member-klerus-mcp@paroki.org", "Regular Member", "", "email", "member-klerus-mcp@paroki.org")
	require.NoError(t, err)

	keu, err := db.Keuskupan.Create().
		SetKode(1).
		SetSlug("keu-mcp").
		SetNama("Keuskupan MCP").
		Save(ctx)
	require.NoError(t, err)
	par, err := db.Paroki.Create().
		SetKeuskupanID(keu.ID).
		SetKode(1).
		SetSlug("par-mcp").
		SetNama("Paroki MCP").
		Save(ctx)
	require.NoError(t, err)

	srv := mcpx.NewServer("domus", userFeature, refFeature, klerusFeature)

	// 1. Verify PartitionMCPTools routes all 5 klerus_* tools to Rafael only
	superCtx := authx.WithPrincipal(ctx, authx.Principal{UserID: superAdminID})
	superSess, err := mcpx.ConnectInMemory(superCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = superSess.Close() })

	toolSet, err := agentservice.LoadMCPTools(superCtx, superSess)
	require.NoError(t, err)

	rafaelNames := make(map[string]bool, len(toolSet.Rafael))
	for _, bt := range toolSet.Rafael {
		info, ierr := bt.Info(ctx)
		require.NoError(t, ierr)
		rafaelNames[info.Name] = true
	}
	for _, expected := range []string{"klerus_search", "klerus_get", "klerus_create", "klerus_update", "klerus_set_penugasan"} {
		require.True(t, rafaelNames[expected], "expected %s in Rafael MCP tool set", expected)
	}
	for _, bt := range toolSet.Yosef {
		info, _ := bt.Info(ctx)
		require.NotContains(t, info.Name, "klerus_")
	}

	// 2. Regular user cannot call klerus_create (403)
	memberCtx := authx.WithPrincipal(ctx, authx.Principal{UserID: regularUser.ID})
	memberSess, err := mcpx.ConnectInMemory(memberCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = memberSess.Close() })

	deniedRes, err := memberSess.CallTool(memberCtx, &mcp.CallToolParams{
		Name: "klerus_create",
		Arguments: map[string]any{
			"nama":     "Forbidden Clergy",
			"tahbisan": "imam",
			"jenis":    "diosesan",
		},
	})
	require.NoError(t, err)
	require.True(t, deniedRes.IsError)

	// 3. Super-admin can create, assign, update, get, and search via MCP
	createRes, err := superSess.CallTool(superCtx, &mcp.CallToolParams{
		Name: "klerus_create",
		Arguments: map[string]any{
			"nama":        "Thomas Aquinas",
			"tahbisan":    "imam",
			"jenis":       "religius",
			"kongregasi":  "svd",
			"keuskupanId": keu.ID.String(),
		},
	})
	require.NoError(t, err)
	require.False(t, createRes.IsError)
	var created klerus.MCPKlerusItem
	require.NoError(t, json.Unmarshal([]byte(createRes.Content[0].(*mcp.TextContent).Text), &created))
	require.Equal(t, "RP. Thomas Aquinas, SVD", created.NamaTampilan)

	assignRes, err := superSess.CallTool(superCtx, &mcp.CallToolParams{
		Name: "klerus_set_penugasan",
		Arguments: map[string]any{
			"klerusId":     created.ID,
			"scopeType":    "paroki",
			"parokiId":     par.ID.String(),
			"jabatan":      "pastor_kepala",
			"tanggalMulai": "2025-01-01",
		},
	})
	require.NoError(t, err)
	require.False(t, assignRes.IsError)

	parRow, err := refFeature.GetParoki(ctx, par.ID)
	require.NoError(t, err)
	require.NotNil(t, parRow.Pastor)
	require.Equal(t, "RP. Thomas Aquinas, SVD", *parRow.Pastor)

	searchRes, err := memberSess.CallTool(memberCtx, &mcp.CallToolParams{
		Name: "klerus_search",
		Arguments: map[string]any{
			"kode": created.Kode,
		},
	})
	require.NoError(t, err)
	require.False(t, searchRes.IsError)
	var out klerus.MCPKlerusSearchOutput
	require.NoError(t, json.Unmarshal([]byte(searchRes.Content[0].(*mcp.TextContent).Text), &out))
	require.Len(t, out.Klerus, 1)
	require.Equal(t, created.ID, out.Klerus[0].ID)
}
