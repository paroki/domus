package service_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent/agentmemory"
	"github.com/paroki/domus/internal/agent/domain"
	"github.com/paroki/domus/internal/agent/driver"
	"github.com/paroki/domus/internal/agent/repo"
	"github.com/paroki/domus/internal/agent/service"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/crypt"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/require"
)

type fakeGroupChatModel struct {
	mu       sync.Mutex
	bound    []*schema.ToolInfo
	response string
}

func (m *fakeGroupChatModel) Generate(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage(m.response, nil), nil
}

func (m *fakeGroupChatModel) Stream(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	sr, sw := schema.Pipe[*schema.Message](1)
	sw.Send(schema.AssistantMessage(m.response, nil), nil)
	sw.Close()
	return sr, nil
}

func (m *fakeGroupChatModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	m.mu.Lock()
	m.bound = append([]*schema.ToolInfo(nil), tools...)
	m.mu.Unlock()
	return m, nil
}

func TestGroupSessionIsolationAndMultiSenderHistory(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewEntClient(t)
	r := repo.New(db, nil)
	svc := service.New(r, db, driver.NewRegistry(nil), nil, nil, slog.New(slog.DiscardHandler))

	keuskupan, err := db.Keuskupan.Create().SetKode(1).SetSlug("kaj").SetNama("KAJ").Save(ctx)
	require.NoError(t, err)
	paroki, err := db.Paroki.Create().SetKeuskupanID(keuskupan.ID).SetKode(1).SetSlug("p1").SetNama("Paroki 1").Save(ctx)
	require.NoError(t, err)
	user1, err := db.User.Create().SetEmail("u1@paroki.org").SetName("Budi").Save(ctx)
	require.NoError(t, err)
	user2, err := db.User.Create().SetEmail("u2@paroki.org").SetName("Ani").Save(ctx)
	require.NoError(t, err)
	orgID := uuid.New()

	// Create a shared whatsapp_group session and a web session.
	groupSess, err := r.GetOrCreateOrgGroupSession(ctx, paroki.ID, orgID, "OMK")
	require.NoError(t, err)
	require.Nil(t, groupSess.UserID)

	// Calling GetOrCreateOrgGroupSession again returns the same active session.
	groupSess2, err := r.GetOrCreateOrgGroupSession(ctx, paroki.ID, orgID, "OMK")
	require.NoError(t, err)
	require.Equal(t, groupSess.ID, groupSess2.ID)

	webSess, err := r.CreateSession(ctx, paroki.ID, user1.ID, "Web Chat", nil, nil)
	require.NoError(t, err)
	require.NotNil(t, webSess.UserID)
	require.Equal(t, user1.ID, *webSess.UserID)

	// Web session queries MUST NOT see or modify whatsapp_group sessions.
	p1 := authx.Principal{UserID: user1.ID, ParokiID: paroki.ID}
	items, _, hasMore, err := svc.SearchSessions(ctx, p1, domain.SearchSessionsRequest{Limit: 20})
	require.NoError(t, err)
	require.False(t, hasMore)
	require.Len(t, items, 1)
	require.Equal(t, webSess.ID, items[0].ID)

	_, err = svc.GetSession(ctx, p1, groupSess.ID)
	require.ErrorIs(t, err, domain.ErrSessionNotFound)

	newTitle := "Hacked"
	_, err = svc.UpdateSession(ctx, p1, groupSess.ID, domain.UpdateSessionRequest{Title: &newTitle})
	require.ErrorIs(t, err, domain.ErrSessionNotFound)

	err = svc.DeleteSession(ctx, p1, groupSess.ID)
	require.ErrorIs(t, err, domain.ErrSessionNotFound)

	// Append multi-sender turns to the shared group session and verify ListMessages returns all members' turns.
	_, err = r.AppendMessages(ctx, paroki.ID, user1.ID, groupSess.ID, []domain.AppendMessageInput{
		{Role: "user", Content: "[Budi]: Halo Gabriel"},
		{AgentName: "gabriel", Role: "assistant", Content: "Halo Budi!"},
	})
	require.NoError(t, err)
	_, err = r.AppendMessages(ctx, paroki.ID, user2.ID, groupSess.ID, []domain.AppendMessageInput{
		{Role: "user", Content: "[Ani]: Jadwal misa?"},
	})
	require.NoError(t, err)

	msgs, err := r.ListMessages(ctx, paroki.ID, user1.ID, groupSess.ID, 0)
	require.NoError(t, err)
	require.Len(t, msgs, 3)
	require.Equal(t, "[Budi]: Halo Gabriel", msgs[0].Content)
	require.Equal(t, "Halo Budi!", msgs[1].Content)
	require.Equal(t, "[Ani]: Jadwal misa?", msgs[2].Content)

	// SoftDeleteOrgGroupSession soft-deletes the group session and is idempotent.
	require.NoError(t, svc.SoftDeleteOrgGroupSession(ctx, paroki.ID, orgID))
	require.NoError(t, svc.SoftDeleteOrgGroupSession(ctx, paroki.ID, orgID))

	// After soft-delete, GetOrCreateOrgGroupSession creates a fresh session.
	groupSess3, err := r.GetOrCreateOrgGroupSession(ctx, paroki.ID, orgID, "OMK")
	require.NoError(t, err)
	require.NotEqual(t, groupSess.ID, groupSess3.ID)
}

func TestUploadGroupFile_StrictMIMEAndSizeCap(t *testing.T) {
	ctx := context.Background()
	p := authx.Principal{
		UserID:   uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		ParokiID: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
	}

	var lastPutPath string
	s3Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			lastPutPath = r.URL.Path
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer s3Srv.Close()

	s3Client, err := s3x.New(s3x.Config{
		Endpoint:        s3Srv.URL,
		Bucket:          "domus-media",
		AccessKeyID:     "test-key",
		SecretAccessKey: "test-secret",
		ForcePathStyle:  true,
	})
	require.NoError(t, err)

	svc := service.New(nil, nil, nil, nil, nil, nil)
	svc.SetS3Client(s3Client)

	// Reject text/plain, text/markdown, text/csv, and arbitrary binary.
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"notes.txt", []byte("plain text note")},
		{"readme.md", []byte("# markdown heading")},
		{"data.csv", []byte("a,b,c\n1,2,3\n")},
		{"bin.exe", []byte{0x00, 0x01, 0x02, 0x03, 0x04}},
	} {
		_, err := svc.UploadGroupFile(ctx, p, tc.name, tc.data)
		require.Error(t, err, "expected rejection for %s", tc.name)
	}

	// Reject payloads > 20 MiB.
	oversized := make([]byte, domain.MaxAgentFileBytes+1)
	copy(oversized, []byte("%PDF-1.4\n"))
	_, err = svc.UploadGroupFile(ctx, p, "big.pdf", oversized)
	require.Error(t, err)

	// Accept valid PNG and PDF into shared bucket under whatsapp/ prefix.
	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x00, 0x00, 0x0d, 'I', 'H', 'D', 'R'}
	resPNG, err := svc.UploadGroupFile(ctx, p, "poster.png", pngBytes)
	require.NoError(t, err)
	require.Equal(t, "image/png", resPNG.MimeType)
	require.True(t, strings.HasPrefix(resPNG.S3Key, "whatsapp/"+p.ParokiID.String()+"/"+p.UserID.String()+"/"))
	require.Equal(t, "/domus-media/"+resPNG.S3Key, lastPutPath)

	resPDF, err := svc.UploadGroupFile(ctx, p, "agenda.pdf", []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n"))
	require.NoError(t, err)
	require.Equal(t, "application/pdf", resPDF.MimeType)
	require.Equal(t, "/domus-media/"+resPDF.S3Key, lastPutPath)
}

func TestExecuteGroupTurn_NonSSEAndNoPersonalToolsOrMemory(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewEntClient(t)
	r := repo.New(db, nil)
	cph, err := crypt.New(strings.Repeat("a", 32))
	require.NoError(t, err)
	settings := setting.NewStore(db, setting.WithCipher(cph))
	settings.Register(setting.Descriptor{Key: "agent.model.gabriel"})
	require.NoError(t, settings.Load(ctx))
	svc := service.New(r, db, driver.NewRegistry(nil), cph, settings, slog.New(slog.DiscardHandler))

	keuskupan, err := db.Keuskupan.Create().SetKode(1).SetSlug("kaj").SetNama("KAJ").Save(ctx)
	require.NoError(t, err)
	paroki, err := db.Paroki.Create().SetKeuskupanID(keuskupan.ID).SetKode(1).SetSlug("p1").SetNama("Paroki 1").Save(ctx)
	require.NoError(t, err)
	u, err := db.User.Create().SetEmail("budi@paroki.org").SetName("Budi").Save(ctx)
	require.NoError(t, err)

	encKey, err := cph.EncryptString("test-secret-key")
	require.NoError(t, err)
	prov, err := db.AgentProvider.Create().
		SetName("Test OpenAI").
		SetProvider("openai").
		SetBaseURL("https://api.example.com/v1").
		SetAPIKey(encKey).
		Save(ctx)
	require.NoError(t, err)
	_, err = settings.Update(ctx, map[string]string{"agent.model.gabriel": prov.ID.String() + ":gpt-4o-mini"})
	require.NoError(t, err)

	fakeModel := &fakeGroupChatModel{response: "Rapat OMK hari Sabtu pukul 18.00."}
	svc.SetChatModelFactory(func(_ context.Context, _, _, _, _ string) (model.ToolCallingChatModel, error) {
		return fakeModel, nil
	})

	orgID := uuid.New()
	p := authx.Principal{UserID: u.ID, ParokiID: paroki.ID}
	reply, err := svc.ExecuteGroupTurn(ctx, p, domain.GroupTurnRequest{
		OrgID:      orgID,
		OrgName:    "OMK St. Yosep",
		OrgJenis:   "organisasi",
		SenderName: "Budi",
		MessageID:  "wamid-123",
		Text:       "Kapan rapat?",
	})
	require.NoError(t, err)
	require.Equal(t, "Rapat OMK hari Sabtu pukul 18.00.", reply)

	// Verify persisted user message has [<SenderName>]: prefix.
	sess, err := r.GetOrCreateOrgGroupSession(ctx, paroki.ID, orgID, "OMK St. Yosep")
	require.NoError(t, err)
	msgs, err := r.ListMessages(ctx, paroki.ID, u.ID, sess.ID, 0)
	require.NoError(t, err)
	require.Len(t, msgs, 2)
	require.Equal(t, "[Budi]: Kapan rapat?", msgs[0].Content)
	require.Equal(t, "Rapat OMK hari Sabtu pukul 18.00.", msgs[1].Content)

	// Verify yosef, ui_tools, and memory tools were NOT bound to Gabriel.
	fakeModel.mu.Lock()
	boundNames := make([]string, 0, len(fakeModel.bound))
	for _, tl := range fakeModel.bound {
		boundNames = append(boundNames, tl.Name)
	}
	fakeModel.mu.Unlock()
	for _, forbidden := range []string{"yosef", "agent_ask_user", "agent_navigate", "agent_remember", "agent_forget"} {
		require.NotContains(t, boundNames, forbidden)
	}

	// Verify no AgentMemory rows were created.
	memCount, err := db.AgentMemory.Query().Where(agentmemory.ParokiIDEQ(paroki.ID)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 0, memCount)
}
