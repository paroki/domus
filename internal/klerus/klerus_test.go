package klerus_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/ent"
	"github.com/paroki/domus/internal/klerus"
	"github.com/paroki/domus/internal/klerus/domain"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/ref"
	"github.com/paroki/domus/internal/tenant"
	tenantrepo "github.com/paroki/domus/internal/tenant/repo"
	"github.com/paroki/domus/internal/user"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/suite"
)

type KlerusFeatureSuite struct {
	testutil.ApiTestSuite[domain.KlerusResponse]
	client        *ent.Client
	enforcer      *authz.Enforcer
	userFeature   *user.Feature
	refFeature    *ref.Feature
	klerusFeature *klerus.Feature
	tenantFeature *tenant.Feature
	cfg           user.Config
	kodeSeq       int
}

func TestKlerusFeatureSuite(t *testing.T) {
	suite.Run(t, new(KlerusFeatureSuite))
}

func (s *KlerusFeatureSuite) SetupTest() {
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
	s.refFeature = ref.New(s.client, s.enforcer, s.userFeature)
	s.klerusFeature = klerus.New(s.client, s.enforcer, s.userFeature, s.refFeature)
	s.refFeature.SetKlerusInUseChecker(s.klerusFeature)
	s.tenantFeature = tenant.New(s.client, s.enforcer, s.userFeature, s.refFeature)

	ctx := context.Background()
	s.Require().NoError(authz.RegisterFeatures(ctx, s.enforcer, s.userFeature, s.refFeature, s.klerusFeature, s.tenantFeature))
	s.Require().NoError(s.userFeature.Bootstrap(ctx))
	s.Require().NoError(s.refFeature.Bootstrap(ctx))
	s.WithFeatures(s.userFeature, s.refFeature, s.klerusFeature, s.tenantFeature)
}

func (s *KlerusFeatureSuite) issueSessionFor(email string) *http.Cookie {
	ctx := context.Background()
	users, err := s.client.User.Query().All(ctx)
	s.Require().NoError(err)
	var userID uuid.UUID
	for _, row := range users {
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
		SetUserAgent("klerus-test").
		SetIPAddress("127.0.0.1").
		SetLastActiveAt(time.Now().UTC()).
		SetExpiresAt(time.Now().UTC().Add(time.Hour)).
		Save(ctx)
	s.Require().NoError(err)
	return &http.Cookie{Name: s.cfg.CookieName, Value: rawToken}
}

func (s *KlerusFeatureSuite) asUser(cookie *http.Cookie) {
	s.ClearCookies()
	s.SetCookie(cookie)
}

func (s *KlerusFeatureSuite) createOrgFixtures(suffix string) (*ent.Keuskupan, *ent.Kevikepan, *ent.Paroki) {
	ctx := context.Background()
	s.kodeSeq++
	kode := s.kodeSeq
	keu, err := s.client.Keuskupan.Create().
		SetKode(kode).
		SetSlug("keu-" + suffix).
		SetNama("Keuskupan " + suffix).
		Save(ctx)
	s.Require().NoError(err)
	kev, err := s.client.Kevikepan.Create().
		SetKeuskupanID(keu.ID).
		SetKode(kode).
		SetSlug("kev-" + suffix).
		SetNama("Kevikepan " + suffix).
		Save(ctx)
	s.Require().NoError(err)
	par, err := s.client.Paroki.Create().
		SetKeuskupanID(keu.ID).
		SetKevikepanID(kev.ID).
		SetKode(kode).
		SetSlug("par-" + suffix).
		SetNama("Paroki " + suffix).
		Save(ctx)
	s.Require().NoError(err)
	return keu, kev, par
}

func (s *KlerusFeatureSuite) TestDomain_FormatNamaTampilan() {
	sj := "sj"
	ofmcap := "ofmcap"
	svd := "svd"
	s.Equal("Mgr. Albertus Soegijapranata, SJ", domain.FormatNamaTampilan("uskup", "religius", "Albertus Soegijapranata", &sj))
	s.Equal("Mgr. Ignasius Suharyo", domain.FormatNamaTampilan("uskup", "diosesan", "Ignasius Suharyo", nil))
	s.Equal("RD. Yohanes Budi, Pr", domain.FormatNamaTampilan("imam", "diosesan", "Yohanes Budi", nil))
	s.Equal("RP. Antonius, OFMCap", domain.FormatNamaTampilan("imam", "religius", "Antonius", &ofmcap))
	s.Equal("Diakon Petrus", domain.FormatNamaTampilan("diakon", "diosesan", "Petrus", nil))
	s.Equal("Diakon Lukas, SVD", domain.FormatNamaTampilan("diakon", "religius", "Lukas", &svd))
}

func (s *KlerusFeatureSuite) TestCreateUpdateSearch_SlugKongregasiAndValidation() {
	ctx := context.Background()
	// Idempotent bootstrap check
	s.Require().NoError(s.refFeature.Bootstrap(ctx))
	hasSVD, err := s.refFeature.HasActiveLookup(ctx, uuid.Nil, "kongregasi", "svd")
	s.Require().NoError(err)
	s.True(hasSVD)

	superCookie := s.issueSessionFor("super@paroki.org")
	s.asUser(superCookie)
	keu, _, _ := s.createOrgFixtures("1")

	// Missing kongregasi for religius -> 422
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Fransiskus Xaverius",
		"tahbisan":    "imam",
		"jenis":       "religius",
		"keuskupanId": keu.ID,
	})
	s.UnprocessableEntity()

	// Unknown kongregasi -> 422
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Fransiskus Xaverius",
		"tahbisan":    "imam",
		"jenis":       "religius",
		"kongregasi":  "unknown-order",
		"keuskupanId": keu.ID,
	})
	s.UnprocessableEntity()

	// Diosesan normalizes kongregasi to nil
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Yohanes Budi",
		"tahbisan":    "imam",
		"jenis":       "diosesan",
		"kongregasi":  "svd",
		"keuskupanId": keu.ID,
		"telepon":     "081234567890",
		"email":       "YOHANES@PAROKI.ORG",
	})
	s.Created()
	k1 := s.GetResponse().Data
	s.Equal("yohanes-budi", k1.Kode)
	s.Equal("RD. Yohanes Budi, Pr", k1.NamaTampilan)
	s.Nil(k1.Kongregasi)
	s.Require().NotNil(k1.Telepon)
	s.Equal("+6281234567890", *k1.Telepon)
	s.Require().NotNil(k1.Email)
	s.Equal("yohanes@paroki.org", *k1.Email)

	// Auto-slug collision adds numeric suffix
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Yohanes Budi",
		"tahbisan":    "imam",
		"jenis":       "religius",
		"kongregasi":  "ofmcap",
		"keuskupanId": keu.ID,
	})
	s.Created()
	k2 := s.GetResponse().Data
	s.Equal("yohanes-budi-2", k2.Kode)
	s.Equal("RP. Yohanes Budi, OFMCap", k2.NamaTampilan)

	// Exact-match filter.kode search
	s.Request("/api/klerus/search", "POST", map[string]any{
		"filter": map[string]any{
			"kode": "yohanes-budi-2",
		},
	})
	s.OK()
	list := s.PagedResponse().Data
	s.Require().Len(list, 1)
	s.Equal(k2.ID, list[0].ID)

	// Unique user_id guard -> 409 KLERUS_USER_ALREADY_LINKED
	linkedUser, err := s.userFeature.EnsureUser(ctx, "linked@paroki.org", "Linked", "", "email", "linked@paroki.org")
	s.Require().NoError(err)
	s.Request("/api/klerus/"+k1.ID.String(), "PATCH", map[string]any{
		"userId": linkedUser.ID,
	})
	s.OK()

	s.Request("/api/klerus/"+k2.ID.String(), "PATCH", map[string]any{
		"userId": linkedUser.ID,
	})
	s.Conflict()
	s.Equal("KLERUS_USER_ALREADY_LINKED", s.GetErrorResponse().Error.Code)
}

func (s *KlerusFeatureSuite) TestPenugasan_AutoRotateSyncRefAndScopeMatrix() {
	ctx := context.Background()
	superCookie := s.issueSessionFor("super@paroki.org")
	s.asUser(superCookie)
	keu, kev, par := s.createOrgFixtures("sync")

	// Create 3 clergy
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Paulus Pertama",
		"tahbisan":    "imam",
		"jenis":       "diosesan",
		"keuskupanId": keu.ID,
	})
	s.Created()
	k1 := s.GetResponse().Data

	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Petrus Kedua",
		"tahbisan":    "imam",
		"jenis":       "religius",
		"kongregasi":  "sj",
		"keuskupanId": keu.ID,
	})
	s.Created()
	k2 := s.GetResponse().Data

	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Ignasius Uskup",
		"tahbisan":    "uskup",
		"jenis":       "diosesan",
		"keuskupanId": keu.ID,
	})
	s.Created()
	k3 := s.GetResponse().Data

	// Invalid (scopeType, jabatan) -> 422
	s.Request("/api/klerus/"+k1.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "paroki",
		"parokiId":     par.ID,
		"jabatan":      "uskup",
		"tanggalMulai": "2024-01-01T00:00:00Z",
	})
	s.UnprocessableEntity()

	// Assign k1 as pastor_kepala -> syncs paroki.pastor
	s.Request("/api/klerus/"+k1.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "paroki",
		"parokiId":     par.ID,
		"jabatan":      "pastor_kepala",
		"tanggalMulai": "2024-01-01T00:00:00Z",
	})
	s.Created()
	p1 := testutil.DecodeAs[domain.KlerusPenugasanResponse](s).Data

	parRow, err := s.refFeature.GetParoki(ctx, par.ID)
	s.Require().NoError(err)
	s.Require().NotNil(parRow.Pastor)
	s.Equal("RD. Paulus Pertama, Pr", *parRow.Pastor)

	// Assign k2 as pastor_kepala at same paroki -> auto-rotates k1 off & syncs paroki.pastor
	s.Request("/api/klerus/"+k2.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "paroki",
		"parokiId":     par.ID,
		"jabatan":      "pastor_kepala",
		"tanggalMulai": "2025-06-01T00:00:00Z",
	})
	s.Created()

	s.Request("/api/klerus/"+k1.ID.String(), "GET", nil)
	s.OK()
	k1After := s.GetResponse().Data
	s.Require().Len(k1After.Penugasan, 1)
	s.False(k1After.Penugasan[0].Aktif)
	s.Require().NotNil(k1After.Penugasan[0].TanggalSelesai)
	s.Equal("2025-06-01", k1After.Penugasan[0].TanggalSelesai.UTC().Format("2006-01-02"))
	s.Equal(p1.ID, k1After.Penugasan[0].ID)

	parRow, err = s.refFeature.GetParoki(ctx, par.ID)
	s.Require().NoError(err)
	s.Require().NotNil(parRow.Pastor)
	s.Equal("RP. Petrus Kedua, SJ", *parRow.Pastor)

	// Update k2's nama -> write-through updates paroki.pastor
	s.Request("/api/klerus/"+k2.ID.String(), "PATCH", map[string]any{
		"nama": "Petrus Baru",
	})
	s.OK()
	parRow, err = s.refFeature.GetParoki(ctx, par.ID)
	s.Require().NoError(err)
	s.Require().NotNil(parRow.Pastor)
	s.Equal("RP. Petrus Baru, SJ", *parRow.Pastor)

	// Parallel active pastor_rekan & dual role vikep on k1
	s.Request("/api/klerus/"+k1.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "paroki",
		"parokiId":     par.ID,
		"jabatan":      "pastor_rekan",
		"tanggalMulai": "2025-06-01T00:00:00Z",
	})
	s.Created()
	s.Request("/api/klerus/"+k1.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "kevikepan",
		"kevikepanId":  kev.ID,
		"jabatan":      "vikep",
		"tanggalMulai": "2025-06-01T00:00:00Z",
	})
	s.Created()

	kevRow, err := s.refFeature.GetKevikepan(ctx, kev.ID)
	s.Require().NoError(err)
	s.Require().NotNil(kevRow.Vikep)
	s.Equal("RD. Paulus Pertama, Pr", *kevRow.Vikep)

	// Assign k3 as uskup -> syncs keuskupan.uskup
	s.Request("/api/klerus/"+k3.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "keuskupan",
		"keuskupanId":  keu.ID,
		"jabatan":      "uskup",
		"tanggalMulai": "2024-01-01T00:00:00Z",
	})
	s.Created()
	keuRow, err := s.refFeature.GetKeuskupan(ctx, keu.ID)
	s.Require().NoError(err)
	s.Require().NotNil(keuRow.Uskup)
	s.Equal("Mgr. Ignasius Uskup", *keuRow.Uskup)

	// Transition k2 status to emeritus -> closes active assignments & clears paroki.pastor
	s.Request("/api/klerus/"+k2.ID.String(), "PATCH", map[string]any{
		"status": "emeritus",
	})
	s.OK()
	parRow, err = s.refFeature.GetParoki(ctx, par.ID)
	s.Require().NoError(err)
	s.Nil(parRow.Pastor)
}

func (s *KlerusFeatureSuite) TestRBAC_TieredScopeAndDeleteGuards() {
	ctx := context.Background()
	superCookie := s.issueSessionFor("super@paroki.org")
	keu1, kev1, par1 := s.createOrgFixtures("rbac1")
	keu2, _, par2 := s.createOrgFixtures("rbac2")

	// Regular user: read OK, write 403
	_, err := s.userFeature.EnsureUser(ctx, "member@paroki.org", "Member", "", "email", "member@paroki.org")
	s.Require().NoError(err)
	memberCookie := s.issueSessionFor("member@paroki.org")
	s.asUser(memberCookie)

	s.Request("/api/klerus/search", "POST", map[string]any{})
	s.OK()
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Blocked",
		"tahbisan":    "imam",
		"jenis":       "diosesan",
		"keuskupanId": keu1.ID,
	})
	s.Forbidden()

	// Keuskupan admin for keu1
	keuAdmin, err := s.userFeature.EnsureUser(ctx, "keuadmin@paroki.org", "Keu Admin", "", "email", "keuadmin@paroki.org")
	s.Require().NoError(err)
	s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(keuAdmin.ID), "tenant:keuskupan-admin", authz.KeuskupanDomain(keu1.ID)))
	keuAdminCookie := s.issueSessionFor("keuadmin@paroki.org")
	s.asUser(keuAdminCookie)

	// Can create in keu1, forbidden in keu2
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Other Diocese",
		"tahbisan":    "imam",
		"jenis":       "diosesan",
		"keuskupanId": keu2.ID,
	})
	s.Forbidden()

	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Romo Keu Satu",
		"tahbisan":    "imam",
		"jenis":       "religius",
		"kongregasi":  "svd",
		"keuskupanId": keu1.ID,
	})
	s.Created()
	k1 := s.GetResponse().Data

	// Paroki admin for par1
	parAdmin, err := s.userFeature.EnsureUser(ctx, "paradmin@paroki.org", "Par Admin", "", "email", "paradmin@paroki.org")
	s.Require().NoError(err)
	s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(parAdmin.ID), "tenant:paroki-admin", authz.ParokiDomain(par1.ID)))
	parAdminCookie := s.issueSessionFor("paradmin@paroki.org")
	s.asUser(parAdminCookie)

	// Paroki admin cannot create klerus profile, cannot assign to par2, CAN assign to par1
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Blocked Profile",
		"tahbisan":    "imam",
		"jenis":       "diosesan",
		"keuskupanId": keu1.ID,
	})
	s.Forbidden()

	s.Request("/api/klerus/"+k1.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "paroki",
		"parokiId":     par2.ID,
		"jabatan":      "pastor_rekan",
		"tanggalMulai": "2025-01-01T00:00:00Z",
	})
	s.Forbidden()

	s.Request("/api/klerus/"+k1.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "paroki",
		"parokiId":     par1.ID,
		"jabatan":      "pastor_rekan",
		"tanggalMulai": "2025-01-01T00:00:00Z",
	})
	s.Created()
	p1 := testutil.DecodeAs[domain.KlerusPenugasanResponse](s).Data

	// tenant.HasParokiDependencies must report true for par1
	tRepo := tenantrepo.New(s.client)
	hasDeps, err := tRepo.HasParokiDependencies(ctx, par1.ID)
	s.Require().NoError(err)
	s.True(hasDeps)

	// Delete guards:
	// 1. DELETE /api/klerus/:id with active assignment -> 409 KLERUS_IN_USE
	s.asUser(keuAdminCookie)
	s.Request("/api/klerus/"+k1.ID.String(), "DELETE", nil)
	s.Conflict()
	s.Equal("KLERUS_IN_USE", s.GetErrorResponse().Error.Code)

	// 2. DELETE /api/ref/paroki/:id -> 409 REF_IN_USE
	s.asUser(superCookie)
	s.Request("/api/ref/paroki/"+par1.ID.String(), "DELETE", nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// 3. DELETE /api/ref/keuskupan/:id -> 409 REF_IN_USE
	s.Request("/api/ref/keuskupan/"+keu1.ID.String(), "DELETE", nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// 4. DELETE /api/ref/lookups/:id for svd -> 409 REF_IN_USE
	lookups, err := s.client.Lookup.Query().All(ctx)
	s.Require().NoError(err)
	var svdID uuid.UUID
	for _, l := range lookups {
		if l.Category == "kongregasi" && l.Code == "svd" {
			svdID = l.ID
			break
		}
	}
	s.Require().NotEqual(uuid.Nil, svdID)
	s.Request("/api/ref/lookups/"+svdID.String(), "DELETE", nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// 5. Kevikepan in-use guard
	s.asUser(keuAdminCookie)
	s.Request("/api/klerus/"+k1.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "kevikepan",
		"kevikepanId":  kev1.ID,
		"jabatan":      "lainnya",
		"tanggalMulai": "2025-01-01T00:00:00Z",
	})
	s.Created()

	s.asUser(superCookie)
	s.Request("/api/ref/kevikepan/"+kev1.ID.String(), "DELETE", nil)
	s.Conflict()
	s.Equal("REF_IN_USE", s.GetErrorResponse().Error.Code)

	// Close/delete assignments then delete k1 -> 204
	s.asUser(parAdminCookie)
	s.Request("/api/klerus/"+k1.ID.String()+"/penugasan/"+p1.ID.String(), "DELETE", nil)
	s.NoContent()

	s.asUser(keuAdminCookie)
	s.Request("/api/klerus/"+k1.ID.String(), "DELETE", nil)
	s.Conflict()

	s.Request("/api/klerus/"+k1.ID.String(), "PATCH", map[string]any{"status": "emeritus"})
	s.OK()
	s.Request("/api/klerus/"+k1.ID.String(), "DELETE", nil)
	s.NoContent()
}

func (s *KlerusFeatureSuite) TestEGMReviewHardening() {
	ctx := context.Background()
	keu, _, par := s.createOrgFixtures("hardening")

	superCookie := s.issueSessionFor("super@paroki.org")
	keuAdmin, err := s.userFeature.EnsureUser(ctx, "keu-hardening@paroki.org", "Keu Hardening", "", "email", "keu-hardening@paroki.org")
	s.Require().NoError(err)
	s.Require().NoError(s.enforcer.AssignRole(ctx, authz.UserSubject(keuAdmin.ID), "tenant:keuskupan-admin", authz.KeuskupanDomain(keu.ID)))
	keuAdminCookie := s.issueSessionFor("keu-hardening@paroki.org")

	// 1. Invalid enum returns 422 VALIDATION_ERROR (not 500)
	s.asUser(superCookie)
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":     "Invalid Enum",
		"tahbisan": "invalid",
		"jenis":    "diosesan",
	})
	s.UnprocessableEntity()

	// 2. Create valid klerus + assignment, verify GET /api/klerus/:id populates klerusNama & klerusNamaTampilan
	s.Request("/api/klerus", "POST", map[string]any{
		"nama":        "Budi Hardening",
		"tahbisan":    "imam",
		"jenis":       "diosesan",
		"keuskupanId": keu.ID,
	})
	s.Created()
	k := s.GetResponse().Data

	s.Request("/api/klerus/"+k.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":      "paroki",
		"parokiId":       par.ID,
		"jabatan":        "pastor_kepala",
		"tanggalMulai":   "2025-01-01T00:00:00Z",
		"tanggalSelesai": "2025-12-31T00:00:00Z",
		"aktif":          false,
	})
	s.Created()
	p := testutil.DecodeAs[domain.KlerusPenugasanResponse](s).Data

	s.Request("/api/klerus/"+k.ID.String(), "GET", nil)
	s.OK()
	detail := s.GetResponse().Data
	s.Require().Len(detail.Penugasan, 1)
	s.Require().NotNil(detail.Penugasan[0].KlerusNama)
	s.Equal("Budi Hardening", *detail.Penugasan[0].KlerusNama)
	s.Require().NotNil(detail.Penugasan[0].KlerusNamaTampilan)
	s.Equal("RD. Budi Hardening, Pr", *detail.Penugasan[0].KlerusNamaTampilan)

	// 3. Reactivating assignment without tanggalSelesai clears tanggalSelesai
	s.Request("/api/klerus/"+k.ID.String()+"/penugasan/"+p.ID.String(), "PATCH", map[string]any{
		"aktif": true,
	})
	s.OK()
	reactivated := testutil.DecodeAs[domain.KlerusPenugasanResponse](s).Data
	s.True(reactivated.Aktif)
	s.Nil(reactivated.TanggalSelesai)

	// 4. keuskupan-admin cannot clear keuskupanId to uuid.Nil
	s.asUser(keuAdminCookie)
	s.Request("/api/klerus/"+k.ID.String(), "PATCH", map[string]any{
		"keuskupanId": uuid.Nil,
	})
	s.Forbidden()
	s.Equal("KLERUS_FORBIDDEN", s.GetErrorResponse().Error.Code)

	// 5. Cannot activate assignment for wafat/emeritus/nonaktif klerus
	s.asUser(superCookie)
	s.Request("/api/klerus/"+k.ID.String(), "PATCH", map[string]any{
		"status": "wafat",
	})
	s.OK()

	s.Request("/api/klerus/"+k.ID.String()+"/penugasan", "POST", map[string]any{
		"scopeType":    "paroki",
		"parokiId":     par.ID,
		"jabatan":      "pastor_rekan",
		"tanggalMulai": "2026-01-01T00:00:00Z",
		"aktif":        true,
	})
	s.UnprocessableEntity()
}
