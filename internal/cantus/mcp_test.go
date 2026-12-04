package cantus_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	agentservice "github.com/paroki/domus/internal/agent/service"
	"github.com/paroki/domus/internal/cantus"
	"github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/mcpx"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/internal/user"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/require"
)

func TestCantusMCPTools_RBACAndGabrielRouting(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewEntClient(t)
	enforcer, err := authz.NewEnforcer(db)
	require.NoError(t, err)

	userCfg := user.Config{
		SuperAdminEmail: "super-mcp@paroki.org",
		SuperAdminName:  "Super Admin",
		OTPTTL:          5 * time.Minute,
		OTPMaxAttempts:  5,
		SessionTTL:      24 * time.Hour,
		CookieName:      "domus_session",
	}
	userFeature := user.New(db, enforcer, userCfg, slog.New(slog.DiscardHandler))
	cantusFeature := cantus.New(db, enforcer, userFeature, nil)

	require.NoError(t, authz.RegisterFeatures(ctx, enforcer, userFeature, cantusFeature))
	require.NoError(t, userFeature.Bootstrap(ctx))

	superUser, err := db.User.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, superUser, 1)
	superAdminID := superUser[0].ID

	cantusAdminUser, err := userFeature.EnsureUser(ctx, "cantus-mcp@paroki.org", "Cantus Admin", "", "email", "cantus-mcp@paroki.org")
	require.NoError(t, err)
	require.NoError(t, enforcer.AssignRole(ctx, authz.UserSubject(cantusAdminUser.ID), cantus.RoleAdmin, authz.DomainGlobal))

	regularUser, err := userFeature.EnsureUser(ctx, "member-mcp@paroki.org", "Regular Member", "", "email", "member-mcp@paroki.org")
	require.NoError(t, err)

	srv := mcpx.NewServer("domus", userFeature, cantusFeature)

	// 1. G8: Super Admin without cantus:admin cannot call cantus_create (403 CANTUS_FORBIDDEN)
	superCtx := authx.WithPrincipal(ctx, authx.Principal{UserID: superAdminID})
	superSess, err := mcpx.ConnectInMemory(superCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = superSess.Close() })

	res, err := superSess.CallTool(superCtx, &mcp.CallToolParams{
		Name: "cantus_create",
		Arguments: map[string]any{
			"slug":  "mcp-forbidden",
			"jenis": "lagu",
			"judul": "Forbidden Song",
		},
	})
	require.NoError(t, err)
	require.True(t, res.IsError)
	require.Contains(t, res.Content[0].(*mcp.TextContent).Text, "Cantus admin role is required.")

	// 2. cantus:admin can call cantus_create and cantus_update without ParokiID
	adminCtx := authx.WithPrincipal(ctx, authx.Principal{UserID: cantusAdminUser.ID})
	adminSess, err := mcpx.ConnectInMemory(adminCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = adminSess.Close() })

	createRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name: "cantus_create",
		Arguments: map[string]any{
			"slug":     "ps-900-kristus-raja",
			"jenis":    "lagu",
			"sumber":   "PS",
			"nomor":    "PS-900",
			"judul":    "Kristus Raja Semesta",
			"kategori": "Pembuka",
			"tag":      []string{"kristus-raja", "pembuka"},
		},
	})
	require.NoError(t, err)
	require.False(t, createRes.IsError)

	var created domain.CantusResponse
	require.NoError(t, json.Unmarshal([]byte(createRes.Content[0].(*mcp.TextContent).Text), &created))
	require.Equal(t, "ps-900-kristus-raja", created.Slug)

	// Create a draft song to verify cantus_search defaults status=published
	draftRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name: "cantus_create",
		Arguments: map[string]any{
			"slug":   "ps-901-draft",
			"jenis":  "lagu",
			"judul":  "Draft Song",
			"status": "draft",
		},
	})
	require.NoError(t, err)
	require.False(t, draftRes.IsError)

	// Update via cantus_update
	updateRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name: "cantus_update",
		Arguments: map[string]any{
			"cantusId": created.ID.String(),
			"judul":    "Kristus Raja Semesta Alam",
		},
	})
	require.NoError(t, err)
	require.False(t, updateRes.IsError)

	var updated domain.CantusResponse
	require.NoError(t, json.Unmarshal([]byte(updateRes.Content[0].(*mcp.TextContent).Text), &updated))
	require.Equal(t, "Kristus Raja Semesta Alam", updated.Judul)

	// 3. Regular user can call cantus_search and cantus_get without ParokiID
	memberCtx := authx.WithPrincipal(ctx, authx.Principal{UserID: regularUser.ID})
	memberSess, err := mcpx.ConnectInMemory(memberCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = memberSess.Close() })

	searchRes, err := memberSess.CallTool(memberCtx, &mcp.CallToolParams{
		Name: "cantus_search",
		Arguments: map[string]any{
			"tag": "kristus-raja",
		},
	})
	require.NoError(t, err)
	require.False(t, searchRes.IsError)

	var searchOut cantus.MCPSearchOutput
	require.NoError(t, json.Unmarshal([]byte(searchRes.Content[0].(*mcp.TextContent).Text), &searchOut))
	require.Len(t, searchOut.Cantus, 1)
	require.Equal(t, created.ID.String(), searchOut.Cantus[0].ID)

	// cantus_search by nomor
	searchByNomorRes, err := memberSess.CallTool(memberCtx, &mcp.CallToolParams{
		Name: "cantus_search",
		Arguments: map[string]any{
			"nomor":  "PS-900",
			"sumber": "PS",
		},
	})
	require.NoError(t, err)
	require.False(t, searchByNomorRes.IsError)

	var searchByNomorOut cantus.MCPSearchOutput
	require.NoError(t, json.Unmarshal([]byte(searchByNomorRes.Content[0].(*mcp.TextContent).Text), &searchByNomorOut))
	require.Len(t, searchByNomorOut.Cantus, 1)
	require.Equal(t, created.ID.String(), searchByNomorOut.Cantus[0].ID)

	// cantus_get by slug
	getBySlugRes, err := memberSess.CallTool(memberCtx, &mcp.CallToolParams{
		Name: "cantus_get",
		Arguments: map[string]any{
			"slug": "ps-900-kristus-raja",
		},
	})
	require.NoError(t, err)
	require.False(t, getBySlugRes.IsError)

	var gotBySlug domain.CantusResponse
	require.NoError(t, json.Unmarshal([]byte(getBySlugRes.Content[0].(*mcp.TextContent).Text), &gotBySlug))
	require.Equal(t, created.ID, gotBySlug.ID)
	require.False(t, gotBySlug.CanManage)

	// 4. Sesilia LoadMCPTools routing: cantus_* tools go to sesilia
	set, err := agentservice.LoadMCPTools(memberCtx, memberSess)
	require.NoError(t, err)
	require.Empty(t, set.Mikael)

	var sesiliaNames []string
	for _, tl := range set.Sesilia {
		info, infoErr := tl.Info(memberCtx)
		require.NoError(t, infoErr)
		sesiliaNames = append(sesiliaNames, info.Name)
	}
	require.ElementsMatch(t, []string{
		"cantus_search", "cantus_get", "cantus_extract_pdf", "cantus_create", "cantus_update", "cantus_delete",
		"cantus_setlist_search", "cantus_setlist_get", "cantus_setlist_create", "cantus_setlist_clone", "cantus_setlist_set_item", "cantus_setlist_reorder",
	}, sesiliaNames)

	for _, tl := range set.Rafael {
		info, infoErr := tl.Info(memberCtx)
		require.NoError(t, infoErr)
		require.NotContains(t, []string{"cantus_extract_pdf", "cantus_create", "cantus_update", "cantus_delete"}, info.Name)
	}
}

type stubPartiturExtractor struct {
	out       cantus.PartiturExtractOutput
	err       error
	lastInput cantus.PartiturExtractInput
}

func (s *stubPartiturExtractor) ExtractCantusPartitur(_ context.Context, in cantus.PartiturExtractInput) (cantus.PartiturExtractOutput, error) {
	s.lastInput = in
	if s.err != nil {
		return cantus.PartiturExtractOutput{}, s.err
	}
	return s.out, nil
}

func TestCantusMCPTools_ExtractPDFAndDeleteAndPromote(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewEntClient(t)
	enforcer, err := authz.NewEnforcer(db)
	require.NoError(t, err)

	userCfg := user.Config{
		SuperAdminEmail: "super-pdf@paroki.org",
		SuperAdminName:  "Super Admin",
		OTPTTL:          5 * time.Minute,
		OTPMaxAttempts:  5,
		SessionTTL:      24 * time.Hour,
		CookieName:      "domus_session",
	}
	userFeature := user.New(db, enforcer, userCfg, slog.New(slog.DiscardHandler))
	cantusFeature := cantus.New(db, enforcer, userFeature, nil)
	require.NoError(t, authz.RegisterFeatures(ctx, enforcer, userFeature, cantusFeature))
	require.NoError(t, userFeature.Bootstrap(ctx))

	cantusAdmin, err := userFeature.EnsureUser(ctx, "cantus-pdf@paroki.org", "Cantus Admin", "", "email", "cantus-pdf@paroki.org")
	require.NoError(t, err)
	require.NoError(t, enforcer.AssignRole(ctx, authz.UserSubject(cantusAdmin.ID), cantus.RoleAdmin, authz.DomainGlobal))

	regularUser, err := userFeature.EnsureUser(ctx, "member-pdf@paroki.org", "Regular Member", "", "email", "member-pdf@paroki.org")
	require.NoError(t, err)

	// Mock S3 storage
	pdfBytes := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
	parokiID := uuid.New()
	callerKey := "agent/" + parokiID.String() + "/" + cantusAdmin.ID.String() + "/2026/12/abc-partitur.pdf"
	otherKey := "agent/" + parokiID.String() + "/" + regularUser.ID.String() + "/2026/12/other.pdf"

	oversizedKey := "agent/" + parokiID.String() + "/" + cantusAdmin.ID.String() + "/2026/12/oversized.pdf"
	oversized := make([]byte, domain.MaxCantusMediaBytes+1)
	copy(oversized, "%PDF-1.4")

	var s3Mu sync.Mutex
	s3Objects := map[string][]byte{
		"/domus-media/" + callerKey:    pdfBytes,
		"/domus-media/" + otherKey:     pdfBytes,
		"/domus-media/" + oversizedKey: oversized,
	}
	s3Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s3Mu.Lock()
		defer s3Mu.Unlock()
		switch r.Method {
		case http.MethodGet:
			data, ok := s3Objects[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(data)
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			s3Objects[r.URL.Path] = body
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer s3Srv.Close()

	store := setting.NewStore(db)
	cantusFeature.RegisterSettings(store)
	require.NoError(t, store.Load(ctx))
	_, err = store.Update(ctx, map[string]string{
		cantus.SettingS3Endpoint:        s3Srv.URL,
		cantus.SettingS3Region:          "us-east-1",
		cantus.SettingS3Bucket:          "domus-media",
		cantus.SettingS3AccessKeyID:     "AKIA123",
		cantus.SettingS3SecretAccessKey: "secret123",
	})
	require.NoError(t, err)

	stub := &stubPartiturExtractor{
		out: cantus.PartiturExtractOutput{
			PageCount: 1,
			Songs: []cantus.ExtractedCantusDraft{
				{
					SuggestedSlug: "ps-100-kristus-jaya",
					Jenis:         "lagu",
					Judul:         "Kristus Jaya",
				},
			},
		},
	}
	cantusFeature.SetPartiturExtractor(stub)

	srv := mcpx.NewServer("domus", userFeature, cantusFeature)

	// 1. Non-admin (403) on cantus_extract_pdf and cantus_delete
	memberCtx := authx.WithPrincipal(ctx, authx.Principal{UserID: regularUser.ID})
	memberSess, err := mcpx.ConnectInMemory(memberCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = memberSess.Close() })

	res, err := memberSess.CallTool(memberCtx, &mcp.CallToolParams{
		Name:      "cantus_extract_pdf",
		Arguments: map[string]any{"base64Data": base64.StdEncoding.EncodeToString(pdfBytes)},
	})
	require.NoError(t, err)
	require.True(t, res.IsError)
	require.Contains(t, res.Content[0].(*mcp.TextContent).Text, "Cantus admin role is required.")

	res, err = memberSess.CallTool(memberCtx, &mcp.CallToolParams{
		Name:      "cantus_delete",
		Arguments: map[string]any{"slug": "ps-100-kristus-jaya"},
	})
	require.NoError(t, err)
	require.True(t, res.IsError)
	require.Contains(t, res.Content[0].(*mcp.TextContent).Text, "Cantus admin role is required.")

	adminCtx := authx.WithPrincipal(ctx, authx.Principal{UserID: cantusAdmin.ID})
	adminSess, err := mcpx.ConnectInMemory(adminCtx, srv)
	require.NoError(t, err)
	t.Cleanup(func() { _ = adminSess.Close() })

	// 2. cantus_extract_pdf via s3Key (ownership check + happy path)
	res, err = adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name:      "cantus_extract_pdf",
		Arguments: map[string]any{"s3Key": otherKey},
	})
	require.NoError(t, err)
	require.True(t, res.IsError)
	require.Contains(t, res.Content[0].(*mcp.TextContent).Text, "Cantus admin role is required.")

	res, err = adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name:      "cantus_extract_pdf",
		Arguments: map[string]any{"s3Key": callerKey},
	})
	require.NoError(t, err)
	require.False(t, res.IsError)
	var extractOut cantus.PartiturExtractOutput
	require.NoError(t, json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &extractOut))
	require.Len(t, extractOut.Songs, 1)
	require.Equal(t, callerKey, extractOut.SourceS3Key)
	require.Equal(t, pdfBytes, stub.lastInput.Data)

	// 3. cantus_extract_pdf SSRF rejection on pdfUrl and disallowed s3Key prefix
	for _, blockedURL := range []string{
		"http://127.0.0.1/partitur.pdf",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/internal.pdf",
		"http://198.18.0.1/bench.pdf",
		"https://example.com:6379/redis.pdf",
	} {
		ssrfRes, ssrfErr := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
			Name:      "cantus_extract_pdf",
			Arguments: map[string]any{"pdfUrl": blockedURL},
		})
		require.NoError(t, ssrfErr)
		require.True(t, ssrfRes.IsError, "expected SSRF rejection for %s", blockedURL)
	}

	badPrefixRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name:      "cantus_extract_pdf",
		Arguments: map[string]any{"s3Key": "paroki/private/secret.pdf"},
	})
	require.NoError(t, err)
	require.True(t, badPrefixRes.IsError, "expected rejection for non-agent/non-cantus s3Key")

	// 4. cantus_extract_pdf invalid %PDF- magic header and >20 MiB rejection
	badMagicRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name:      "cantus_extract_pdf",
		Arguments: map[string]any{"base64Data": base64.StdEncoding.EncodeToString([]byte("NOT_A_PDF"))},
	})
	require.NoError(t, err)
	require.True(t, badMagicRes.IsError)
	require.Contains(t, badMagicRes.Content[0].(*mcp.TextContent).Text, "validation")

	tooLargeRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name:      "cantus_extract_pdf",
		Arguments: map[string]any{"s3Key": oversizedKey},
	})
	require.NoError(t, err)
	require.True(t, tooLargeRes.IsError)
	require.Contains(t, tooLargeRes.Content[0].(*mcp.TextContent).Text, "validation")

	// 5. sourceS3Key promotion on cantus_create and cantus_update (appends without overwriting existing media)
	createRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name: "cantus_create",
		Arguments: map[string]any{
			"slug":        "ps-100-kristus-jaya",
			"jenis":       "lagu",
			"judul":       "Kristus Jaya",
			"sourceS3Key": callerKey,
			"mediaTitle":  "Partitur Utama",
		},
	})
	require.NoError(t, err)
	require.False(t, createRes.IsError)
	var created cantus.MCPCantusItem
	require.NoError(t, json.Unmarshal([]byte(createRes.Content[0].(*mcp.TextContent).Text), &created))
	require.Len(t, created.Media, 1)
	require.Equal(t, "pdf", created.Media[0].Type)
	require.Equal(t, "Partitur Utama", created.Media[0].Title)
	require.True(t, strings.HasPrefix(created.Media[0].S3Key, "cantus/"))
	require.NotEmpty(t, created.Media[0].ViewURL)
	require.NotEmpty(t, created.Media[0].DownloadURL)

	updateRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name: "cantus_update",
		Arguments: map[string]any{
			"cantusId":    created.ID,
			"sourceS3Key": callerKey,
			"mediaTitle":  "Partitur Tambahan",
		},
	})
	require.NoError(t, err)
	require.False(t, updateRes.IsError)
	var updated cantus.MCPCantusItem
	require.NoError(t, json.Unmarshal([]byte(updateRes.Content[0].(*mcp.TextContent).Text), &updated))
	require.Len(t, updated.Media, 2)
	require.Equal(t, "Partitur Utama", updated.Media[0].Title)
	require.Equal(t, "Partitur Tambahan", updated.Media[1].Title)

	// 6. cantus_delete: 409 CANTUS_IN_USE guard, then happy path
	inUse := true
	cantusFeature.SetInUseChecker(func(_ context.Context, _ uuid.UUID) (bool, error) {
		return inUse, nil
	})
	delInUseRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name:      "cantus_delete",
		Arguments: map[string]any{"cantusId": created.ID},
	})
	require.NoError(t, err)
	require.True(t, delInUseRes.IsError)
	require.Contains(t, delInUseRes.Content[0].(*mcp.TextContent).Text, "currently in use")

	inUse = false
	delRes, err := adminSess.CallTool(adminCtx, &mcp.CallToolParams{
		Name:      "cantus_delete",
		Arguments: map[string]any{"slug": "ps-100-kristus-jaya"},
	})
	require.NoError(t, err)
	require.False(t, delRes.IsError)
	var delOut cantus.MCPDeleteOutput
	require.NoError(t, json.Unmarshal([]byte(delRes.Content[0].(*mcp.TextContent).Text), &delOut))
	require.True(t, delOut.Deleted)
	require.Equal(t, created.ID, delOut.CantusID)
}
