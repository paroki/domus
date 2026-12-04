package cantus_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/cantus"
	"github.com/paroki/domus/internal/cantus/domain"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/setting"
	"github.com/paroki/domus/internal/user"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/suite"
)

type CantusFeatureSuite struct {
	testutil.ApiTestSuite[domain.CantusResponse]
	client        *ent.Client
	enforcer      *authz.Enforcer
	userFeature   *user.Feature
	cantusFeature *cantus.Feature
	cfg           user.Config
}

func TestCantusFeatureSuite(t *testing.T) {
	suite.Run(t, new(CantusFeatureSuite))
}

func (s *CantusFeatureSuite) SetupTest() {
	s.ApiTestSuite.SetupTest()
	s.client = testutil.NewEntClient(s.T())
	enforcer, err := authz.NewEnforcer(s.client)
	s.Require().NoError(err)
	s.enforcer = enforcer
	s.cfg = user.Config{
		SuperAdminEmail: "super@paroki.org",
		SuperAdminName:  "Super Admin",
		OTPTTL:          5 * time.Minute,
		OTPMaxAttempts:  5,
		OTPCooldown:     60 * time.Second,
		SessionTTL:      24 * time.Hour,
		CookieName:      "domus_session",
	}
	s.userFeature = user.New(s.client, s.enforcer, s.cfg, slog.New(slog.DiscardHandler))
	s.cantusFeature = cantus.New(s.client, s.enforcer, s.userFeature, nil)
	s.Require().NoError(authz.RegisterFeatures(context.Background(), s.enforcer, s.userFeature, s.cantusFeature))
	s.Require().NoError(s.userFeature.Bootstrap(context.Background()))
	s.WithFeatures(s.userFeature, s.cantusFeature)
}

func (s *CantusFeatureSuite) issueSessionFor(email string) *http.Cookie {
	ctx := context.Background()
	u, err := s.client.User.Query().Where().All(ctx)
	s.Require().NoError(err)
	var userID uuid.UUID
	for _, row := range u {
		if row.Email == email {
			userID = row.ID
			break
		}
	}
	s.Require().NotEqual(uuid.Nil, userID)
	rawToken := "tok-" + uuid.NewString()
	sum := sha256.Sum256([]byte(rawToken))
	_, err = s.client.UserSession.Create().
		SetUserID(userID).
		SetTokenHash(hex.EncodeToString(sum[:])).
		SetUserAgent("cantus-test").
		SetIPAddress("127.0.0.1").
		SetLastActiveAt(time.Now().UTC()).
		SetExpiresAt(time.Now().UTC().Add(time.Hour)).
		Save(ctx)
	s.Require().NoError(err)
	return &http.Cookie{Name: s.cfg.CookieName, Value: rawToken}
}

func (s *CantusFeatureSuite) createUserWithRoles(email, name string, cantusAdmin bool) (uuid.UUID, *http.Cookie) {
	ctx := context.Background()
	u, err := s.userFeature.EnsureUser(ctx, email, name, "", "email", email)
	s.Require().NoError(err)
	if cantusAdmin {
		s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(u.ID), cantus.RoleAdmin, authz.DomainGlobal))
	}
	return u.ID, s.issueSessionFor(email)
}

func (s *CantusFeatureSuite) TestRBAC_G8LeastPrivilegeAndCrossParishAccess() {
	superCookie := s.issueSessionFor("super@paroki.org")
	_, memberCookie := s.createUserWithRoles("member@paroki.org", "Regular Member", false)
	_, cantusAdminCookie := s.createUserWithRoles("cantus@paroki.org", "Cantus Admin", true)

	payload := map[string]any{
		"slug":  "ps-542-tuhan-kasihanilah",
		"jenis": "lagu",
		"judul": "Tuhan Kasihanilah Kami",
	}

	// Regular user (without cantus:admin) -> 403 CANTUS_FORBIDDEN
	s.SetCookie(memberCookie)
	s.Request("/api/cantus", http.MethodPost, payload)
	s.Forbidden()
	s.Equal("CANTUS_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Super Admin (without cantus:admin) -> 403 CANTUS_FORBIDDEN (G8 strict least privilege)
	s.ClearCookies()
	s.SetCookie(superCookie)
	s.Request("/api/cantus", http.MethodPost, payload)
	s.Forbidden()
	s.Equal("CANTUS_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Cantus Admin -> 201 Created without X-Paroki-Id header
	s.ClearCookies()
	s.SetCookie(cantusAdminCookie)
	s.Request("/api/cantus", http.MethodPost, payload)
	s.Created()
	created := s.GetResponse().Data
	s.True(created.CanManage)
	s.Equal("ps-542-tuhan-kasihanilah", created.Slug)

	// Regular user can read without X-Paroki-Id and sees canManage=false
	s.ClearCookies()
	s.SetCookie(memberCookie)
	s.Request("/api/cantus/"+created.ID.String(), http.MethodGet, nil)
	s.OK()
	fetched := s.GetResponse().Data
	s.False(fetched.CanManage)
	s.Equal(created.ID, fetched.ID)

	// Super Admin without cantus:admin cannot PATCH or DELETE
	s.ClearCookies()
	s.SetCookie(superCookie)
	s.Request("/api/cantus/"+created.ID.String(), http.MethodPatch, map[string]any{"judul": "Hack"})
	s.Forbidden()
	s.Equal("CANTUS_FORBIDDEN", s.GetErrorResponse().Error.Code)

	s.Request("/api/cantus/"+created.ID.String(), http.MethodDelete, nil)
	s.Forbidden()
	s.Equal("CANTUS_FORBIDDEN", s.GetErrorResponse().Error.Code)
}

func (s *CantusFeatureSuite) TestCRUD_ConflictReactivateInUseAndFacade() {
	_, adminCookie := s.createUserWithRoles("cantus-crud@paroki.org", "Cantus CRUD", true)
	s.SetCookie(adminCookie)

	sumber := "PS"
	nomor := "PS-321"
	kategori := "Pembuka"
	nada := "1=D"
	lirik := "Datanglah ya Roh Kudus"
	s.Request("/api/cantus", http.MethodPost, domain.CreateCantusRequest{
		Slug:      "  PS-321_Roh_Kudus ",
		Jenis:     "lagu",
		Sumber:    &sumber,
		Nomor:     &nomor,
		Judul:     "Datanglah Ya Roh Kudus",
		Kategori:  &kategori,
		Tag:       []string{"pentakosta", " ", "pentakosta", "pembuka"},
		NadaDasar: &nada,
		Lirik:     &lirik,
		Kredit:    map[string]string{"syair": "Tim Puji Syukur"},
		Media: []domain.CantusMedia{
			{Type: "pdf", Title: "Partitur", ViewURL: "https://cdn.example.com/ps321.pdf"},
		},
	})
	s.Created()
	created := s.GetResponse().Data
	s.Equal("ps-321_roh_kudus", created.Slug)
	s.Equal([]string{"pentakosta", "pembuka"}, created.Tag)
	s.Equal(domain.StatusPublished, created.Status)

	// Cross-feature GetCantus facade
	facadeRow, err := s.cantusFeature.GetCantus(context.Background(), created.ID)
	s.Require().NoError(err)
	s.Equal(created.Slug, facadeRow.Slug)

	// Duplicate active slug -> 409 CANTUS_CODE_CONFLICT
	s.Request("/api/cantus", http.MethodPost, map[string]any{
		"slug":  "ps-321_roh_kudus",
		"jenis": "lagu",
		"judul": "Duplicate",
	})
	s.Conflict()
	s.Equal("CANTUS_CODE_CONFLICT", s.GetErrorResponse().Error.Code)

	// Partial PATCH update
	newJudul := "Datanglah Roh Kudus (Revisi)"
	statusDraft := domain.StatusDraft
	s.Request("/api/cantus/"+created.ID.String(), http.MethodPatch, domain.UpdateCantusRequest{
		Judul:  &newJudul,
		Status: &statusDraft,
	})
	s.OK()
	updated := s.GetResponse().Data
	s.Equal(newJudul, updated.Judul)
	s.Equal(domain.StatusDraft, updated.Status)

	// InUseChecker blocks DELETE with 409 CANTUS_IN_USE
	s.cantusFeature.SetInUseChecker(func(_ context.Context, id uuid.UUID) (bool, error) {
		return id == created.ID, nil
	})
	s.Request("/api/cantus/"+created.ID.String(), http.MethodDelete, nil)
	s.Conflict()
	s.Equal("CANTUS_IN_USE", s.GetErrorResponse().Error.Code)

	// Release InUseChecker -> DELETE returns 204
	s.cantusFeature.SetInUseChecker(func(_ context.Context, _ uuid.UUID) (bool, error) {
		return false, nil
	})
	s.Request("/api/cantus/"+created.ID.String(), http.MethodDelete, nil)
	s.NoContent()

	// GET after soft-delete -> 404 CANTUS_NOT_FOUND
	s.Request("/api/cantus/"+created.ID.String(), http.MethodGet, nil)
	s.NotFound()
	s.Equal("CANTUS_NOT_FOUND", s.GetErrorResponse().Error.Code)

	// Recreating with same slug reactivates in-place
	s.Request("/api/cantus", http.MethodPost, map[string]any{
		"slug":  "ps-321_roh_kudus",
		"jenis": "mazmur",
		"judul": "Mazmur Reactivated",
	})
	s.Created()
	reactivated := s.GetResponse().Data
	s.Equal(created.ID, reactivated.ID)
	s.Equal("mazmur", reactivated.Jenis)
	s.Equal("Mazmur Reactivated", reactivated.Judul)
	s.Equal(domain.StatusPublished, reactivated.Status)
	s.Nil(reactivated.Sumber)
}

func (s *CantusFeatureSuite) TestValidation_MediaURLSchemeAndSlug() {
	_, adminCookie := s.createUserWithRoles("cantus-val@paroki.org", "Cantus Val", true)
	s.SetCookie(adminCookie)

	// Invalid slug
	s.Request("/api/cantus", http.MethodPost, map[string]any{
		"slug":  "Invalid Slug!",
		"jenis": "lagu",
		"judul": "Test",
	})
	s.UnprocessableEntity()
	s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)

	// Invalid media URLs (javascript:, data:, relative)
	for _, badURL := range []string{
		"javascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"/relative/path.pdf",
		"ftp://files.example.com/a.mp3",
	} {
		s.Request("/api/cantus", http.MethodPost, map[string]any{
			"slug":  "valid-slug-test",
			"jenis": "lagu",
			"judul": "Valid Title",
			"media": []map[string]any{
				{"type": "pdf", "viewUrl": badURL},
			},
		})
		s.UnprocessableEntity()
		s.Equal("VALIDATION_ERROR", s.GetErrorResponse().Error.Code)
	}
}

func (s *CantusFeatureSuite) TestSearch_FiltersTagContainmentAndCursor() {
	_, adminCookie := s.createUserWithRoles("cantus-search@paroki.org", "Cantus Search", true)
	s.SetCookie(adminCookie)

	entries := []map[string]any{
		{
			"slug":      "ps-001-pembuka",
			"jenis":     "lagu",
			"sumber":    "PS",
			"nomor":     "PS-001",
			"judul":     "Bersyukurlah Kepada Tuhan",
			"kategori":  "Pembuka",
			"tag":       []string{"syukur", "paskah"},
			"nadaDasar": "D",
			"kredit":    map[string]string{"lagu": "Antonius"},
		},
		{
			"slug":      "mz-010-tuhan-gembalaku",
			"jenis":     "mazmur",
			"sumber":    "Mazmur",
			"nomor":     "MT-010",
			"judul":     "Tuhan Adalah Gembalaku",
			"kategori":  "Mazmur Tanggapan",
			"tag":       []string{"gembala", "paskah"},
			"nadaDasar": "C",
			"lirik":     "Sekalipun aku berjalan dalam lembah kelam",
		},
		{
			"slug":   "profan-001",
			"jenis":  "profan",
			"judul":  "Mars Lingkungan",
			"tag":    []string{"komunitas"},
			"status": "draft",
		},
	}
	for _, e := range entries {
		s.Request("/api/cantus", http.MethodPost, e)
		s.Created()
	}

	// JSONB tag containment search ("gembala")
	s.Request("/api/cantus/search", http.MethodPost, domain.SearchCantusRequest{
		Filter: &domain.CantusSearchFilter{Tag: "gembala"},
	})
	s.OK()
	tagRes := s.PagedResponse().Data
	s.Len(tagRes, 1)
	s.Equal("mz-010-tuhan-gembalaku", tagRes[0].Slug)

	// Text search q matching kredit ("Antonius")
	s.Request("/api/cantus/search", http.MethodPost, domain.SearchCantusRequest{Q: "Antonius"})
	s.OK()
	qRes := s.PagedResponse().Data
	s.Len(qRes, 1)
	s.Equal("ps-001-pembuka", qRes[0].Slug)

	// Keyset pagination limit=1 + cursor mismatch -> 400 INVALID_CURSOR
	s.Request("/api/cantus/search", http.MethodPost, domain.SearchCantusRequest{Limit: 1})
	s.OK()
	page1 := s.PagedResponse()
	s.Len(page1.Data, 1)
	s.True(page1.Meta.HasMore)
	s.NotEmpty(page1.Meta.NextCursor)

	// Valid cursor with same query
	s.Request("/api/cantus/search", http.MethodPost, domain.SearchCantusRequest{
		Cursor: page1.Meta.NextCursor,
		Limit:  1,
	})
	s.OK()
	page2 := s.PagedResponse()
	s.Len(page2.Data, 1)
	s.NotEqual(page1.Data[0].ID, page2.Data[0].ID)

	// Cursor mismatch with different filter -> 400 INVALID_CURSOR
	s.Request("/api/cantus/search", http.MethodPost, domain.SearchCantusRequest{
		Q:      "different",
		Cursor: page1.Meta.NextCursor,
		Limit:  1,
	})
	s.BadRequest()
	s.Equal("INVALID_CURSOR", s.GetErrorResponse().Error.Code)
}

func (s *CantusFeatureSuite) TestS3SettingsValidationAndUpload() {
	ctx := context.Background()
	_, memberCookie := s.createUserWithRoles("member-s3@paroki.org", "Member", false)
	_, cantusAdminCookie := s.createUserWithRoles("admin-s3@paroki.org", "Cantus Admin", true)

	// Unconfigured S3 -> 422 CANTUS_STORAGE_UNCONFIGURED
	s.SetCookie(cantusAdminCookie)
	s.RequestMultipart("/api/cantus/media/upload", http.MethodPost, "file", "partitur.pdf", []byte("%PDF-1.4\n%test\n"))
	s.UnprocessableEntity()
	s.Equal("CANTUS_STORAGE_UNCONFIGURED", s.GetErrorResponse().Error.Code)

	// Non-admin -> 403 CANTUS_FORBIDDEN
	s.ClearCookies()
	s.SetCookie(memberCookie)
	s.RequestMultipart("/api/cantus/media/upload", http.MethodPost, "file", "partitur.pdf", []byte("%PDF-1.4\n%test\n"))
	s.Forbidden()
	s.Equal("CANTUS_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// Register S3 settings and test validation
	store := setting.NewStore(s.client)
	s.cantusFeature.RegisterSettings(store)
	s.Require().NoError(store.Load(ctx))

	// Partial config fails validation
	_, err := store.Update(ctx, map[string]string{
		cantus.SettingS3Endpoint: "https://s3.example.com",
	})
	s.Require().Error(err)

	// Invalid URL fails validation
	_, err = store.Update(ctx, map[string]string{
		cantus.SettingS3Endpoint:        "ftp://s3.example.com",
		cantus.SettingS3Bucket:          "domus-media",
		cantus.SettingS3AccessKeyID:     "ak",
		cantus.SettingS3SecretAccessKey: "sk",
	})
	s.Require().Error(err)

	// Valid config pointing to httptest server
	var putCount int
	var lastPutPath string
	var lastPutBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			putCount++
			lastPutPath = r.URL.Path
			lastPutBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err = store.Update(ctx, map[string]string{
		cantus.SettingS3Endpoint:        srv.URL,
		cantus.SettingS3Region:          "us-east-1",
		cantus.SettingS3Bucket:          "domus-media",
		cantus.SettingS3AccessKeyID:     "AKIA123",
		cantus.SettingS3SecretAccessKey: "secret123",
	})
	s.Require().NoError(err)

	// Upload PDF
	s.ClearCookies()
	s.SetCookie(cantusAdminCookie)
	pdfBytes := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
	s.RequestMultipart("/api/cantus/media/upload", http.MethodPost, "file", "partitur.pdf", pdfBytes)
	s.Created()
	upRes := testutil.DecodeAs[domain.UploadCantusMediaResponse](&s.ApiTestSuite).Data
	s.Equal("pdf", upRes.Type)
	s.Equal("application/pdf", upRes.MimeType)
	s.True(strings.HasPrefix(upRes.S3Key, "cantus/"))
	s.True(strings.HasSuffix(upRes.S3Key, ".pdf"))
	s.Contains(upRes.ViewURL, "X-Amz-Signature=")
	s.Contains(upRes.DownloadURL, "response-content-disposition=attachment")
	s.Equal(1, putCount)
	s.Equal("/domus-media/"+upRes.S3Key, lastPutPath)
	s.Equal(pdfBytes, lastPutBody)

	// Upload MP3 with octet-stream fallback
	mp3Bytes := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05}
	s.RequestMultipart("/api/cantus/media/upload", http.MethodPost, "file", "lagu.mp3", mp3Bytes)
	s.Created()
	mp3Res := testutil.DecodeAs[domain.UploadCantusMediaResponse](&s.ApiTestSuite).Data
	s.Equal("audio", mp3Res.Type)
	s.Equal("audio/mpeg", mp3Res.MimeType)
	s.True(strings.HasSuffix(mp3Res.S3Key, ".mp3"))

	// Invalid MIME -> 422 VALIDATION_ERROR (INVALID_MIME)
	s.RequestMultipart("/api/cantus/media/upload", http.MethodPost, "file", "notes.txt", []byte("plain text file"))
	s.UnprocessableEntity()
	errRes := s.GetErrorResponse()
	s.Equal("VALIDATION_ERROR", errRes.Error.Code)
	s.Require().NotEmpty(errRes.Error.Details)
	s.Equal("INVALID_MIME", errRes.Error.Details[0].Code)
}

func (s *CantusFeatureSuite) TestCantusS3KeyValidationAndURLHydration() {
	ctx := context.Background()
	_, cantusAdminCookie := s.createUserWithRoles("admin-hydrate@paroki.org", "Cantus Admin", true)
	s.SetCookie(cantusAdminCookie)

	// Leading slash in s3Key -> 422 INVALID_S3_KEY
	s.Request("/api/cantus", http.MethodPost, map[string]any{
		"slug":  "ps-bad-key-1",
		"jenis": "lagu",
		"judul": "Bad Key 1",
		"media": []map[string]any{
			{"type": "pdf", "s3Key": "/cantus/2026/05/a.pdf"},
		},
	})
	s.UnprocessableEntity()
	s.Equal("INVALID_S3_KEY", s.GetErrorResponse().Error.Details[0].Code)

	// Path traversal in s3Key -> 422 INVALID_S3_KEY
	s.Request("/api/cantus", http.MethodPost, map[string]any{
		"slug":  "ps-bad-key-2",
		"jenis": "lagu",
		"judul": "Bad Key 2",
		"media": []map[string]any{
			{"type": "pdf", "s3Key": "cantus/../secret.pdf"},
		},
	})
	s.UnprocessableEntity()

	// Disallowed prefix in media s3Key -> 422 INVALID_S3_KEY
	s.Request("/api/cantus", http.MethodPost, map[string]any{
		"slug":  "ps-bad-key-prefix",
		"jenis": "lagu",
		"judul": "Bad Key Prefix",
		"media": []map[string]any{
			{"type": "pdf", "s3Key": "agent/other/secret.pdf"},
		},
	})
	s.UnprocessableEntity()
	s.Equal("INVALID_S3_KEY", s.GetErrorResponse().Error.Details[0].Code)

	// Configure S3 with PublicBaseURL and verify URL hydration on Create & Get
	store := setting.NewStore(s.client)
	s.cantusFeature.RegisterSettings(store)
	s.Require().NoError(store.Load(ctx))
	_, err := store.Update(ctx, map[string]string{
		cantus.SettingS3Endpoint:        "https://s3.example.com",
		cantus.SettingS3Region:          "us-east-1",
		cantus.SettingS3Bucket:          "domus-media",
		cantus.SettingS3AccessKeyID:     "AKIA123",
		cantus.SettingS3SecretAccessKey: "secret123",
		cantus.SettingS3PublicBaseURL:   "https://cdn.example.com",
	})
	s.Require().NoError(err)

	s.Request("/api/cantus", http.MethodPost, map[string]any{
		"slug":  "ps-s3-hydrated",
		"jenis": "lagu",
		"judul": "Lagu Dengan S3",
		"media": []map[string]any{
			{"type": "pdf", "title": "Partitur", "s3Key": "cantus/2026/05/partitur.pdf"},
		},
	})
	s.Created()
	created := s.GetResponse().Data
	s.Require().Len(created.Media, 1)
	s.Equal("cantus/2026/05/partitur.pdf", created.Media[0].S3Key)
	s.Equal("https://cdn.example.com/cantus/2026/05/partitur.pdf", created.Media[0].ViewURL)
	s.Equal("https://cdn.example.com/cantus/2026/05/partitur.pdf", created.Media[0].DownloadURL)

	// Also verify Get hydrates URLs
	s.Request("/api/cantus/"+created.ID.String(), http.MethodGet, nil)
	s.OK()
	fetched := s.GetResponse().Data
	s.Require().Len(fetched.Media, 1)
	s.Equal("https://cdn.example.com/cantus/2026/05/partitur.pdf", fetched.Media[0].ViewURL)
}
