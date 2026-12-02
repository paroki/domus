package tenant_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/mcpx"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/tenant"
	"github.com/paroki/domus/internal/user"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/require"
)

func TestTenantMCPTools(t *testing.T) {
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

	require.NoError(t, authz.RegisterFeatures(ctx, enforcer, userFeature, refFeature, tenantFeature))
	require.NoError(t, userFeature.Bootstrap(ctx))

	memberUser, err := userFeature.EnsureUser(ctx, "member-mcp@paroki.org", "Regular Member", "", "email", "member-mcp@paroki.org")
	require.NoError(t, err)
	require.NoError(t, enforcer.AssignRole(ctx, authz.UserSubject(memberUser.ID), user.RoleUser, authz.DomainGlobal))

	k, err := db.Keuskupan.Create().SetKode(1).SetSlug("kaj-mcp").SetNama("KAJ MCP").Save(ctx)
	require.NoError(t, err)
	p, err := db.Paroki.Create().SetKeuskupanID(k.ID).SetKode(1).SetSlug("p1-mcp").SetNama("Paroki 1").Save(ctx)
	require.NoError(t, err)

	_, err = db.Tenant.Create().
		SetScopeType("keuskupan").
		SetKeuskupanID(k.ID).
		SetTimezone("Asia/Makassar").
		Save(ctx)
	require.NoError(t, err)

	_, err = db.Tenant.Create().
		SetScopeType("paroki").
		SetKeuskupanID(k.ID).
		SetParokiID(p.ID).
		SetTimezone("Asia/Jakarta").
		Save(ctx)
	require.NoError(t, err)

	w, err := db.Wilayah.Create().SetParokiID(p.ID).SetKode(1).SetSlug("w1").SetNama("Wilayah Satu").Save(ctx)
	require.NoError(t, err)
	_, err = db.Lingkungan.Create().SetParokiID(p.ID).SetWilayahID(w.ID).SetKode(1).SetSlug("l1").SetNama("Lingkungan Satu").Save(ctx)
	require.NoError(t, err)

	srv := mcpx.NewServer("domus", userFeature, refFeature, tenantFeature)

	// 1. Paroki context
	parokiCtx := authx.WithPrincipal(ctx, authx.Principal{
		UserID:   memberUser.ID,
		ParokiID: p.ID,
		Email:    memberUser.Email,
		Name:     memberUser.Name,
	})
	cliSess, err := mcpx.ConnectInMemory(parokiCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cliSess.Close() })

	res, err := cliSess.CallTool(parokiCtx, &mcp.CallToolParams{
		Name:      "tenant_get_current",
		Arguments: map[string]any{},
	})
	require.NoError(t, err)
	require.False(t, res.IsError)
	var gotTenant tenant.MCPTenant
	require.NoError(t, json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &gotTenant))
	require.Equal(t, "paroki", gotTenant.ScopeType)
	require.Equal(t, "Asia/Jakarta", gotTenant.Timezone)
	require.Equal(t, p.Nama, gotTenant.Nama)

	res, err = cliSess.CallTool(parokiCtx, &mcp.CallToolParams{
		Name:      "tenant_list_wilayah",
		Arguments: map[string]any{},
	})
	require.NoError(t, err)
	require.False(t, res.IsError)
	var gotW tenant.TenantListWilayahOutput
	require.NoError(t, json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &gotW))
	require.Len(t, gotW.Wilayah, 1)
	require.Equal(t, 1, gotW.Wilayah[0].Kode)

	res, err = cliSess.CallTool(parokiCtx, &mcp.CallToolParams{
		Name:      "tenant_list_lingkungan",
		Arguments: map[string]any{"wilayahId": w.ID.String()},
	})
	require.NoError(t, err)
	require.False(t, res.IsError)
	var gotL tenant.TenantListLingkunganOutput
	require.NoError(t, json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &gotL))
	require.Len(t, gotL.Lingkungan, 1)
	require.Equal(t, 1, gotL.Lingkungan[0].Kode)

	// 2. Keuskupan context
	keuskupanCtx := authx.WithPrincipal(ctx, authx.Principal{
		UserID:      memberUser.ID,
		KeuskupanID: &k.ID,
		Email:       memberUser.Email,
		Name:        memberUser.Name,
	})
	kSess, err := mcpx.ConnectInMemory(keuskupanCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = kSess.Close() })

	res, err = kSess.CallTool(keuskupanCtx, &mcp.CallToolParams{
		Name:      "tenant_get_current",
		Arguments: map[string]any{},
	})
	require.NoError(t, err)
	require.False(t, res.IsError)
	var gotK tenant.MCPTenant
	require.NoError(t, json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &gotK))
	require.Equal(t, "keuskupan", gotK.ScopeType)
	require.Equal(t, k.Nama, gotK.Nama)
}
