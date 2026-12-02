package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/ent/agentprovider"
	"github.com/paroki/domus/internal/agent/domain"
	"github.com/paroki/domus/internal/platform/authx"
	"github.com/paroki/domus/internal/platform/errx"
	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionLockWaitsWhenCancelling(t *testing.T) {
	svc := New(nil, nil, nil, nil, nil, nil)
	sid := uuid.New()

	require.True(t, svc.acquireSessionLock(context.Background(), sid))

	// Active turn (not cancelling) rejects concurrent acquire immediately.
	assert.False(t, svc.acquireSessionLock(context.Background(), sid))

	// Once marked cancelling, a subsequent acquire waits until unlockSession.
	svc.markSessionCancelling(sid)

	acquired := make(chan bool, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		acquired <- svc.acquireSessionLock(ctx, sid)
	}()

	select {
	case <-acquired:
		t.Fatal("expected acquireSessionLock to wait until unlockSession")
	case <-time.After(30 * time.Millisecond):
	}

	svc.unlockSession(sid)

	select {
	case ok := <-acquired:
		assert.True(t, ok)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for acquireSessionLock after unlockSession")
	}

	svc.unlockSession(sid)
}

func TestUploadFile(t *testing.T) {
	ctx := context.Background()
	p := authx.Principal{
		UserID:   uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		ParokiID: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
	}

	t.Run("unconfigured s3 returns ErrS3Unavailable", func(t *testing.T) {
		svc := New(nil, nil, nil, nil, nil, nil)
		_, err := svc.UploadFile(ctx, p, "notes.txt", []byte("hello"))
		require.ErrorIs(t, err, domain.ErrS3Unavailable)
	})

	var mu sync.Mutex
	objects := make(map[string]struct {
		body        []byte
		contentType string
	})
	s3Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/domus-media/")
		switch r.Method {
		case http.MethodPut:
			var buf [1024]byte
			n, _ := r.Body.Read(buf[:])
			mu.Lock()
			objects[key] = struct {
				body        []byte
				contentType string
			}{body: append([]byte(nil), buf[:n]...), contentType: r.Header.Get("Content-Type")}
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer s3Srv.Close()

	s3Client, err := s3x.New(s3x.Config{
		Endpoint:        s3Srv.URL,
		Bucket:          "domus-media",
		AccessKeyID:     "ak",
		SecretAccessKey: "sk",
		ForcePathStyle:  true,
	})
	require.NoError(t, err)

	svc := New(nil, nil, nil, nil, nil, nil)
	svc.SetS3Client(s3Client)

	t.Run("rejects empty and oversized files", func(t *testing.T) {
		_, err := svc.UploadFile(ctx, p, "empty.txt", nil)
		require.Error(t, err)

		oversized := make([]byte, domain.MaxAgentFileBytes+1)
		_, err = svc.UploadFile(ctx, p, "huge.txt", oversized)
		require.Error(t, err)
	})

	t.Run("rejects disallowed MIME type", func(t *testing.T) {
		_, err := svc.UploadFile(ctx, p, "page.html", []byte("<!DOCTYPE html><html><body>hi</body></html>"))
		require.Error(t, err)
		var ex *errx.Error
		require.ErrorAs(t, err, &ex)
		require.Equal(t, errx.KindValidation, ex.Kind)
	})

	t.Run("uploads pdf, markdown, and csv under tenant/user prefix", func(t *testing.T) {
		resPDF, err := svc.UploadFile(ctx, p, "Laporan Paroki 2026.pdf", []byte("%PDF-1.4\n%test"))
		require.NoError(t, err)
		require.Equal(t, "application/pdf", resPDF.MimeType)
		require.True(t, strings.HasPrefix(resPDF.S3Key, "agent/"+p.ParokiID.String()+"/"+p.UserID.String()+"/"))
		require.True(t, strings.HasSuffix(resPDF.S3Key, "-laporan-paroki-2026.pdf"))
		require.NotEmpty(t, resPDF.ViewURL)
		require.NotEmpty(t, resPDF.DownloadURL)

		resMD, err := svc.UploadFile(ctx, p, "notes.md", []byte("# Agenda\n- Rapat"))
		require.NoError(t, err)
		require.Equal(t, "text/markdown", resMD.MimeType)

		resCSV, err := svc.UploadFile(ctx, p, "data.csv", []byte("nama,nilai\nBudi,100\n"))
		require.NoError(t, err)
		require.Equal(t, "text/csv", resCSV.MimeType)
	})
}

func TestValidateChatAttachments(t *testing.T) {
	p := authx.Principal{
		UserID:   uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		ParokiID: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
	}
	validKey := "agent/" + p.ParokiID.String() + "/" + p.UserID.String() + "/2026/12/abc-doc.pdf"

	t.Run("rejects more than 5 attachments", func(t *testing.T) {
		atts := make([]domain.ChatAttachmentInput, 6)
		for i := range atts {
			atts[i] = domain.ChatAttachmentInput{
				Filename:  "doc.pdf",
				MimeType:  "application/pdf",
				SizeBytes: 100,
				S3Key:     validKey,
			}
		}
		_, err := validateChatAttachments(p, atts)
		require.Error(t, err)
		var ex *errx.Error
		require.ErrorAs(t, err, &ex)
		require.Equal(t, errx.KindValidation, ex.Kind)
	})

	t.Run("rejects path traversal with validation error", func(t *testing.T) {
		_, err := validateChatAttachments(p, []domain.ChatAttachmentInput{{
			Filename:  "doc.pdf",
			MimeType:  "application/pdf",
			SizeBytes: 100,
			S3Key:     "agent/" + p.ParokiID.String() + "/" + p.UserID.String() + "/../secret.pdf",
		}})
		require.Error(t, err)
		var ex *errx.Error
		require.ErrorAs(t, err, &ex)
		require.Equal(t, errx.KindValidation, ex.Kind)
	})

	t.Run("rejects cross-user or cross-tenant s3Key with 403 FORBIDDEN", func(t *testing.T) {
		otherUserKey := "agent/" + p.ParokiID.String() + "/" + uuid.NewString() + "/2026/12/doc.pdf"
		_, err := validateChatAttachments(p, []domain.ChatAttachmentInput{{
			Filename:  "doc.pdf",
			MimeType:  "application/pdf",
			SizeBytes: 100,
			S3Key:     otherUserKey,
		}})
		require.Error(t, err)
		var ex *errx.Error
		require.ErrorAs(t, err, &ex)
		require.Equal(t, errx.KindForbidden, ex.Kind)
	})
}

func TestBuildUserChatMessage(t *testing.T) {
	ctx := context.Background()
	p := authx.Principal{
		UserID:   uuid.New(),
		ParokiID: uuid.New(),
	}
	pdfKey := "agent/" + p.ParokiID.String() + "/" + p.UserID.String() + "/2026/12/doc.pdf"
	pngKey := "agent/" + p.ParokiID.String() + "/" + p.UserID.String() + "/2026/12/img.png"
	mdKey := "agent/" + p.ParokiID.String() + "/" + p.UserID.String() + "/2026/12/note.md"

	s3Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "doc.pdf"):
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("%PDF-1.4\n"))
		case strings.HasSuffix(r.URL.Path, "img.png"):
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\n"))
		case strings.HasSuffix(r.URL.Path, "note.md"):
			w.Header().Set("Content-Type", "text/markdown")
			_, _ = w.Write([]byte("# Halo\nIsi catatan"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer s3Srv.Close()

	s3Client, err := s3x.New(s3x.Config{
		Endpoint:        s3Srv.URL,
		Bucket:          "domus-media",
		AccessKeyID:     "ak",
		SecretAccessKey: "sk",
		ForcePathStyle:  true,
	})
	require.NoError(t, err)

	svc := New(nil, nil, nil, nil, nil, nil)
	svc.SetS3Client(s3Client)

	t.Run("gemini attaches ImageURL, FileURL for PDF, and inline text for markdown", func(t *testing.T) {
		prep := &ChatTurnPrep{
			Message: "Tolong cek lampiran ini",
			GabrielModel: resolvedModelConfig{
				provider: &ent.AgentProvider{Provider: agentprovider.ProviderGemini},
			},
			Attachments: []domain.ChatAttachmentInput{
				{Filename: "doc.pdf", MimeType: "application/pdf", SizeBytes: 9, S3Key: pdfKey},
				{Filename: "img.png", MimeType: "image/png", SizeBytes: 8, S3Key: pngKey},
				{Filename: "note.md", MimeType: "text/markdown", SizeBytes: 18, S3Key: mdKey},
			},
		}

		msg := svc.buildUserChatMessage(ctx, prep)
		require.NotEmpty(t, msg.UserInputMultiContent)
		require.Equal(t, schema.ChatMessagePartTypeText, msg.UserInputMultiContent[0].Type)
		require.Contains(t, msg.UserInputMultiContent[0].Text, "Tolong cek lampiran ini")
		require.Contains(t, msg.UserInputMultiContent[0].Text, pdfKey)
		require.Contains(t, msg.UserInputMultiContent[0].Text, "[File Content: note.md]")
		require.Contains(t, msg.UserInputMultiContent[0].Text, "# Halo\nIsi catatan")

		var hasFileURL, hasImageURL bool
		for _, part := range msg.UserInputMultiContent[1:] {
			if part.Type == schema.ChatMessagePartTypeFileURL && part.File != nil && part.File.MIMEType == "application/pdf" {
				hasFileURL = true
			}
			if part.Type == schema.ChatMessagePartTypeImageURL && part.Image != nil && part.Image.MIMEType == "image/png" {
				hasImageURL = true
			}
		}
		require.True(t, hasFileURL, "expected FileURL part for Gemini PDF")
		require.True(t, hasImageURL, "expected ImageURL part for PNG")
	})

	t.Run("non-gemini provider skips FileURL for PDF and falls back to metadata text block", func(t *testing.T) {
		prep := &ChatTurnPrep{
			Message: "",
			GabrielModel: resolvedModelConfig{
				provider: &ent.AgentProvider{Provider: agentprovider.ProviderOpenai},
			},
			Attachments: []domain.ChatAttachmentInput{
				{Filename: "doc.pdf", MimeType: "application/pdf", SizeBytes: 9, S3Key: pdfKey},
			},
		}

		msg := svc.buildUserChatMessage(ctx, prep)
		require.Empty(t, msg.UserInputMultiContent)
		require.Contains(t, msg.Content, "[Attachments]")
		require.Contains(t, msg.Content, pdfKey)
	})
}

func TestValidateChatAttachments_TotalSizeCap(t *testing.T) {
	p := authx.Principal{
		ParokiID: uuid.New(),
		UserID:   uuid.New(),
	}
	prefix := "agent/" + p.ParokiID.String() + "/" + p.UserID.String() + "/"

	okAtts, err := validateChatAttachments(p, []domain.ChatAttachmentInput{
		{Filename: "a.png", MimeType: "image/png", SizeBytes: 10 * 1024 * 1024, S3Key: prefix + "a.png"},
		{Filename: "b.png", MimeType: "image/png", SizeBytes: 10 * 1024 * 1024, S3Key: prefix + "b.png"},
	})
	require.NoError(t, err)
	require.Len(t, okAtts, 2)

	_, err = validateChatAttachments(p, []domain.ChatAttachmentInput{
		{Filename: "a.png", MimeType: "image/png", SizeBytes: 15 * 1024 * 1024, S3Key: prefix + "a.png"},
		{Filename: "b.png", MimeType: "image/png", SizeBytes: 15 * 1024 * 1024, S3Key: prefix + "b.png"},
	})
	require.Error(t, err)
	var de *errx.Error
	require.ErrorAs(t, err, &de)
	require.Equal(t, errx.KindValidation, de.Kind)
}
