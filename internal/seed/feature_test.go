package seed_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/seed"
	"github.com/paroki/domus/internal/user"
	"github.com/paroki/domus/testutil"
	"github.com/stretchr/testify/suite"
)

type SeedAPISuite struct {
	testutil.ApiTestSuite[seed.StatusResponse]
	allow bool
}

func (s *SeedAPISuite) SetupTest() {
	s.ApiTestSuite.SetupTest()
	s.allow = true

	client, sqlDB, _ := testutil.NewEntClientWithDB(s.T())
	enforcer, err := authz.NewEnforcer(client)
	s.Require().NoError(err)

	pass := func(c fiber.Ctx) error { return c.Next() }
	guard := func(c fiber.Ctx) error {
		if !s.allow {
			return httpx.Forbidden("Akses ditolak.")
		}
		return c.Next()
	}

	feat := seed.NewFeature(sqlDB, nil, pass, pass, guard, guard)
	s.Require().NoError(authz.RegisterFeatures(context.Background(), enforcer, feat))

	// Verify Casbin policy grants seed:master-data only to super_admin.
	ok, err := enforcer.Enforce(user.RoleSuperAdmin, authz.DomainGlobal, seed.PermMasterData, authz.ActionWrite)
	s.Require().NoError(err)
	s.True(ok)
	ok, err = enforcer.Enforce(user.RoleUser, authz.DomainGlobal, seed.PermMasterData, authz.ActionRead)
	s.Require().NoError(err)
	s.False(ok)

	s.WithFeatures(feat)
}

func (s *SeedAPISuite) TestStatusAndUploadExecute() {
	gzPayload := encodeSnapshotGzip(s.T(), sampleSnapshot())
	const expectedTotal int64 = 11

	// 1. Forbidden when non-superadmin.
	s.allow = false
	s.Request("/api/seed", http.MethodGet, nil)
	s.Forbidden()
	s.RequestMultipart("/api/seed", http.MethodPost, "file", "master.json.gz", gzPayload)
	s.Forbidden()
	s.allow = true

	// 2. Initial status shows 0 live rows and not running.
	s.Request("/api/seed", http.MethodGet, nil)
	s.OK()
	status := s.GetResponse().Data
	s.False(status.Running)
	s.Equal(int64(0), status.Current.Total)

	// 3. Upload gzipped seed snapshot (insert-only).
	s.RequestMultipart("/api/seed", http.MethodPost, "file", "master.json.gz", gzPayload)
	s.OK()
	res1 := testutil.DecodeAs[seed.RunResponse](&s.ApiTestSuite).Data
	s.Equal(1, res1.Version)
	s.False(res1.Update)
	s.Equal(expectedTotal, res1.Snapshot.Total)
	s.Equal(expectedTotal, res1.Affected.Total)
	s.Equal(expectedTotal, res1.Current.Total)

	// 4. Re-uploading with default insert-only affects 0 rows.
	s.RequestMultipart("/api/seed", http.MethodPost, "file", "master.json.gz", gzPayload)
	s.OK()
	res2 := testutil.DecodeAs[seed.RunResponse](&s.ApiTestSuite).Data
	s.Equal(int64(0), res2.Affected.Total)
	s.Equal(expectedTotal, res2.Current.Total)

	// 5. Status now reflects seeded live counts.
	s.Request("/api/seed", http.MethodGet, nil)
	s.OK()
	statusAfter := s.GetResponse().Data
	s.Equal(expectedTotal, statusAfter.Current.Total)

	// 6. Missing file or corrupt payload returns 400.
	s.Request("/api/seed", http.MethodPost, nil)
	s.BadRequest()
	s.RequestMultipart("/api/seed", http.MethodPost, "file", "broken.json.gz", []byte("not-valid-json"))
	s.BadRequest()
}

func TestSeedAPISuite(t *testing.T) {
	suite.Run(t, new(SeedAPISuite))
}
