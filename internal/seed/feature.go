package seed

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/gofiber/fiber/v3"
	"github.com/paroki/domus/internal/platform/authz"
	"github.com/paroki/domus/internal/platform/httpx"
	"github.com/paroki/domus/internal/user"
)

const maxUploadBytes = 20 << 20 // 20 MiB compressed upload limit

// PermMasterData is the Casbin resource permission governing master data seeding.
var PermMasterData = authz.Permission("seed", "master-data")

// SnapshotCounts holds row counts across all seeded master-data tables.
type SnapshotCounts struct {
	Kota          int64 `json:"kota"`
	Kecamatan     int64 `json:"kecamatan"`
	Kelurahan     int64 `json:"kelurahan"`
	Lookups       int64 `json:"lookups"`
	Keuskupan     int64 `json:"keuskupan"`
	Kevikepan     int64 `json:"kevikepan"`
	Paroki        int64 `json:"paroki"`
	Wilayah       int64 `json:"wilayah"`
	Lingkungan    int64 `json:"lingkungan"`
	UmatReferensi int64 `json:"umat_referensi"`
	Total         int64 `json:"total"`
}

// StatusResponse reports current database row counts and active seed progress.
type StatusResponse struct {
	Current  SnapshotCounts `json:"current"`
	Running  bool           `json:"running"`
	Progress *Progress      `json:"progress,omitempty"`
}

// RunResponse reports uploaded snapshot counts, affected rows, and updated database counts after a seed run.
type RunResponse struct {
	Version    int            `json:"version"`
	Update     bool           `json:"update"`
	Snapshot   SnapshotCounts `json:"snapshot"`
	Affected   SnapshotCounts `json:"affected"`
	Current    SnapshotCounts `json:"current"`
	DurationMs int64          `json:"duration_ms"`
}

// Feature exposes superadmin-only HTTP endpoints for inspecting and running uploaded master-data seeds.
type Feature struct {
	db           *sql.DB
	logger       *slog.Logger
	authMW       fiber.Handler
	requireAuth  fiber.Handler
	requireRead  fiber.Handler
	requireWrite fiber.Handler

	running  atomic.Bool
	progMu   sync.RWMutex
	progress *Progress
}

// NewFeature constructs the seed HTTP Feature.
func NewFeature(
	db *sql.DB,
	logger *slog.Logger,
	authMW fiber.Handler,
	requireAuth fiber.Handler,
	requireRead fiber.Handler,
	requireWrite fiber.Handler,
) *Feature {
	return &Feature{
		db:           db,
		logger:       logger,
		authMW:       authMW,
		requireAuth:  requireAuth,
		requireRead:  requireRead,
		requireWrite: requireWrite,
	}
}

// Register mounts /seed endpoints under /api.
func (f *Feature) Register(api fiber.Router) {
	g := api.Group("/seed", f.authMW, f.requireAuth)
	g.Get("", f.requireRead, f.Status)
	g.Post("", f.requireWrite, f.Execute)
}

// RegisterPermissions grants seed:master-data read/write exclusively to super admins.
func (f *Feature) RegisterPermissions(ctx context.Context, e *authz.Enforcer) error {
	if e == nil {
		return nil
	}
	if err := e.AddPermissionForRole(ctx, user.RoleSuperAdmin, authz.DomainGlobal, PermMasterData, authz.ActionRead); err != nil {
		return err
	}
	return e.AddPermissionForRole(ctx, user.RoleSuperAdmin, authz.DomainGlobal, PermMasterData, authz.ActionWrite)
}

// Status returns current database row counts and active seed progress.
//
//	@Summary		Get master data seed status
//	@Description	Returns current live database row counts and active seed progress if a seed is running.
//	@ID				getSeedStatus
//	@Tags			Seed
//	@Produce		json
//	@Success		200	{object}	httpx.Envelope[StatusResponse]
//	@Failure		401	{object}	httpx.Envelope[any]
//	@Failure		403	{object}	httpx.Envelope[any]
//	@Router			/seed [get]
func (f *Feature) Status(c fiber.Ctx) error {
	current, err := queryCurrentCounts(c.Context(), f.db)
	if err != nil {
		return err
	}
	f.progMu.RLock()
	var prog *Progress
	if f.progress != nil {
		cp := *f.progress
		prog = &cp
	}
	f.progMu.RUnlock()

	return httpx.OK(c, StatusResponse{
		Current:  current,
		Running:  f.running.Load(),
		Progress: prog,
	})
}

// Execute runs a master-data seed transaction from an uploaded .json.gz or .json snapshot file.
//
//	@Summary		Upload and run master data seed
//	@Description	Accepts a multipart upload (.json.gz or .json) and seeds ecclesial, civil geography, parish territory, and umat reference data. Defaults to insert-only (ON CONFLICT DO NOTHING); set update=true to overwrite existing rows.
//	@ID				runSeed
//	@Tags			Seed
//	@Accept			mpfd
//	@Produce		json
//	@Param			file	formData	file	true	"Seed snapshot file (.json.gz or .json)"
//	@Param			update	formData	boolean	false	"Overwrite existing rows on conflict"
//	@Success		200		{object}	httpx.Envelope[RunResponse]
//	@Failure		400		{object}	httpx.Envelope[any]
//	@Failure		401		{object}	httpx.Envelope[any]
//	@Failure		403		{object}	httpx.Envelope[any]
//	@Failure		409		{object}	httpx.Envelope[any]
//	@Router			/seed [post]
func (f *Feature) Execute(c fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil {
		return httpx.BadRequest("File seed (.json.gz atau .json) wajib diunggah.")
	}
	if fh.Size > maxUploadBytes {
		return httpx.BadRequest("Ukuran file seed melebihi batas maksimal 20 MB.")
	}
	update, err := parseBoolForm(c.FormValue("update"))
	if err != nil {
		return httpx.BadRequest("Nilai parameter update harus true atau false.")
	}

	rc, err := fh.Open()
	if err != nil {
		return httpx.BadRequest("Gagal membuka file seed yang diunggah.")
	}
	defer func() { _ = rc.Close() }()

	snap, err := DecodeAuto(rc)
	if err != nil {
		return httpx.BadRequest("Format file seed tidak valid: " + err.Error())
	}

	if !f.running.CompareAndSwap(false, true) {
		return httpx.Conflict("Proses seed data master sedang berjalan.")
	}
	defer func() {
		f.progMu.Lock()
		f.progress = nil
		f.progMu.Unlock()
		f.running.Store(false)
	}()

	rep, err := RunSnapshot(c.Context(), f.db, snap, Options{
		Update: update,
		Logger: f.logger,
		OnProgress: func(p Progress) {
			f.progMu.Lock()
			cp := p
			f.progress = &cp
			f.progMu.Unlock()
		},
	})
	if err != nil {
		return err
	}
	current, err := queryCurrentCounts(c.Context(), f.db)
	if err != nil {
		return err
	}
	return httpx.OK(c, RunResponse{
		Version:    snap.Version,
		Update:     update,
		Snapshot:   countsFromSnapshot(snap),
		Affected:   countsFromReport(rep),
		Current:    current,
		DurationMs: rep.Elapsed.Milliseconds(),
	})
}

func parseBoolForm(raw string) (bool, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false, nil
	}
	return strconv.ParseBool(trimmed)
}

func countsFromSnapshot(s *Snapshot) SnapshotCounts {
	c := SnapshotCounts{
		Kota:          int64(len(s.Kota)),
		Kecamatan:     int64(len(s.Kecamatan)),
		Kelurahan:     int64(len(s.Kelurahan)),
		Lookups:       int64(len(s.Lookups)),
		Keuskupan:     int64(len(s.Keuskupan)),
		Kevikepan:     int64(len(s.Kevikepan)),
		Paroki:        int64(len(s.Paroki)),
		Wilayah:       int64(len(s.Wilayah)),
		Lingkungan:    int64(len(s.Lingkungan)),
		UmatReferensi: int64(len(s.UmatReferensi)),
	}
	c.Total = c.sum()
	return c
}

func countsFromReport(r Report) SnapshotCounts {
	c := SnapshotCounts{
		Kota:          r.Kota,
		Kecamatan:     r.Kecamatan,
		Kelurahan:     r.Kelurahan,
		Lookups:       r.Lookups,
		Keuskupan:     r.Keuskupan,
		Kevikepan:     r.Kevikepan,
		Paroki:        r.Paroki,
		Wilayah:       r.Wilayah,
		Lingkungan:    r.Lingkungan,
		UmatReferensi: r.UmatReferensi,
	}
	c.Total = c.sum()
	return c
}

func (c SnapshotCounts) sum() int64 {
	return c.Kota + c.Kecamatan + c.Kelurahan + c.Lookups +
		c.Keuskupan + c.Kevikepan + c.Paroki + c.Wilayah +
		c.Lingkungan + c.UmatReferensi
}

func queryCurrentCounts(ctx context.Context, db *sql.DB) (SnapshotCounts, error) {
	var c SnapshotCounts
	err := db.QueryRowContext(ctx, `
		SELECT
			(SELECT count(*) FROM kota WHERE deleted_at IS NULL),
			(SELECT count(*) FROM kecamatan WHERE deleted_at IS NULL),
			(SELECT count(*) FROM kelurahan WHERE deleted_at IS NULL),
			(SELECT count(*) FROM lookups WHERE deleted_at IS NULL AND paroki_id IS NULL),
			(SELECT count(*) FROM keuskupan WHERE deleted_at IS NULL),
			(SELECT count(*) FROM kevikepan WHERE deleted_at IS NULL),
			(SELECT count(*) FROM paroki WHERE deleted_at IS NULL),
			(SELECT count(*) FROM wilayah WHERE deleted_at IS NULL),
			(SELECT count(*) FROM lingkungan WHERE deleted_at IS NULL),
			(SELECT count(*) FROM umat_referensi WHERE deleted_at IS NULL)
	`).Scan(
		&c.Kota,
		&c.Kecamatan,
		&c.Kelurahan,
		&c.Lookups,
		&c.Keuskupan,
		&c.Kevikepan,
		&c.Paroki,
		&c.Wilayah,
		&c.Lingkungan,
		&c.UmatReferensi,
	)
	if err != nil {
		return SnapshotCounts{}, fmt.Errorf("query current seed counts: %w", err)
	}
	c.Total = c.sum()
	return c, nil
}
