package seed

import (
	"bufio"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	batchSize          = 500
	maxDecodedBytes    = 64 << 20 // 64 MiB decompressed JSON safety limit
	totalSeedStepCount = 10
)

// Snapshot holds the PII-free master reference dataset exported from scraper.
type Snapshot struct {
	Version       int                `json:"version"`
	Kota          []KotaRow          `json:"kota"`
	Kecamatan     []KecamatanRow     `json:"kecamatan"`
	Kelurahan     []KelurahanRow     `json:"kelurahan"`
	Lookups       []LookupRow        `json:"lookups"`
	Keuskupan     []KeuskupanRow     `json:"keuskupan"`
	Kevikepan     []KevikepanRow     `json:"kevikepan"`
	Paroki        []ParokiRow        `json:"paroki"`
	Wilayah       []WilayahRow       `json:"wilayah"`
	Lingkungan    []LingkunganRow    `json:"lingkungan"`
	UmatReferensi []UmatReferensiRow `json:"umat_referensi"`
}

type KotaRow struct {
	Kode int    `json:"kode"`
	Slug string `json:"slug"`
	Nama string `json:"nama"`
}

type KecamatanRow struct {
	KotaKode int    `json:"kota_kode"`
	Kode     int    `json:"kode"`
	Slug     string `json:"slug"`
	Nama     string `json:"nama"`
}

type KelurahanRow struct {
	KecamatanKode int     `json:"kecamatan_kode"`
	Kode          int     `json:"kode"`
	Slug          string  `json:"slug"`
	Nama          string  `json:"nama"`
	KodePos       *string `json:"kode_pos,omitempty"`
}

type LookupRow struct {
	Category  string `json:"category"`
	Code      string `json:"code"`
	Label     string `json:"label"`
	SortOrder int    `json:"sort_order"`
}

type KeuskupanRow struct {
	Kode int    `json:"kode"`
	Slug string `json:"slug"`
	Nama string `json:"nama"`
}

type KevikepanRow struct {
	KeuskupanKode int    `json:"keuskupan_kode"`
	Kode          int    `json:"kode"`
	Slug          string `json:"slug"`
	Nama          string `json:"nama"`
}

type ParokiRow struct {
	KeuskupanKode int      `json:"keuskupan_kode"`
	KevikepanKode *int     `json:"kevikepan_kode,omitempty"`
	IndukKode     *int     `json:"induk_kode,omitempty"`
	Kode          int      `json:"kode"`
	Slug          string   `json:"slug"`
	KodeResmi     *string  `json:"kode_resmi,omitempty"`
	Nama          string   `json:"nama"`
	Pelindung     *string  `json:"pelindung,omitempty"`
	Alamat        *string  `json:"alamat,omitempty"`
	KotaKode      *int     `json:"kota_kode,omitempty"`
	KecamatanKode *int     `json:"kecamatan_kode,omitempty"`
	KelurahanKode *int     `json:"kelurahan_kode,omitempty"`
	Telepon       *string  `json:"telepon,omitempty"`
	Fax           *string  `json:"fax,omitempty"`
	Email         *string  `json:"email,omitempty"`
	StatusParoki  *string  `json:"status_paroki,omitempty"`
	Latitude      *float64 `json:"latitude,omitempty"`
	Longitude     *float64 `json:"longitude,omitempty"`
	Active        *bool    `json:"active,omitempty"`
}

type WilayahRow struct {
	ParokiKode int    `json:"paroki_kode"`
	Kode       int    `json:"kode"`
	Slug       string `json:"slug"`
	Nama       string `json:"nama"`
	Jenis      string `json:"jenis"`
}

type LingkunganRow struct {
	ParokiKode  int    `json:"paroki_kode"`
	WilayahKode int    `json:"wilayah_kode"`
	Kode        int    `json:"kode"`
	Slug        string `json:"slug"`
	Nama        string `json:"nama"`
}

type UmatReferensiRow struct {
	Category  string `json:"category"`
	Code      string `json:"code"`
	Label     string `json:"label"`
	SortOrder int    `json:"sort_order"`
}

// Progress reports the current table step during a seed run.
type Progress struct {
	Step       int    `json:"step"`
	TotalSteps int    `json:"total_steps"`
	Table      string `json:"table"`
	Rows       int64  `json:"rows"`
}

// Options controls seed execution behavior.
type Options struct {
	// Update enables ON CONFLICT DO UPDATE for existing rows (default: insert-only DO NOTHING).
	Update     bool
	Logger     *slog.Logger
	OnProgress func(Progress)
}

// Report summarizes affected row counts per entity table.
type Report struct {
	Kota          int64
	Kecamatan     int64
	Kelurahan     int64
	Lookups       int64
	Keuskupan     int64
	Kevikepan     int64
	Paroki        int64
	Wilayah       int64
	Lingkungan    int64
	UmatReferensi int64
	Elapsed       time.Duration
}

// DecodeFile opens path and decodes a gzip-compressed or plain JSON seed snapshot.
func DecodeFile(path string) (*Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open seed file: %w", err)
	}
	defer func() { _ = f.Close() }()
	return DecodeAuto(f)
}

// DecodeAuto decodes either a gzip-compressed (.json.gz) or plain JSON seed snapshot.
func DecodeAuto(r io.Reader) (*Snapshot, error) {
	br := bufio.NewReader(r)
	magic, err := br.Peek(2)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("peek seed stream: %w", err)
	}
	if len(magic) == 2 && magic[0] == 0x1f && magic[1] == 0x8b {
		return DecodeGzip(br)
	}
	return decodeJSON(br)
}

// DecodeGzip decodes a gzip-compressed JSON seed snapshot.
func DecodeGzip(r io.Reader) (*Snapshot, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("open gzip seed: %w", err)
	}
	defer func() { _ = gz.Close() }()
	return decodeJSON(gz)
}

func decodeJSON(r io.Reader) (*Snapshot, error) {
	var snap Snapshot
	if err := json.NewDecoder(io.LimitReader(r, maxDecodedBytes)).Decode(&snap); err != nil {
		return nil, fmt.Errorf("decode seed json: %w", err)
	}
	if snap.Version != 1 {
		return nil, fmt.Errorf("unsupported seed snapshot version: %d", snap.Version)
	}
	return &snap, nil
}

// RunSnapshot applies snap to db inside a single transaction in dependency order.
func RunSnapshot(ctx context.Context, db *sql.DB, snap *Snapshot, opts Options) (Report, error) {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	emit := func(step int, table string, rows int64) {
		if opts.OnProgress != nil {
			opts.OnProgress(Progress{
				Step:       step,
				TotalSteps: totalSeedStepCount,
				Table:      table,
				Rows:       rows,
			})
		}
	}
	started := time.Now()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Report{}, fmt.Errorf("begin seed tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var rep Report
	now := time.Now().UTC()

	emit(1, "kota", int64(len(snap.Kota)))
	if rep.Kota, err = seedKota(ctx, tx, snap.Kota, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed kota: %w", err)
	}
	kotaIDs, err := loadCodeIDMap(ctx, tx, "SELECT kode, id FROM ref_kota WHERE deleted_at IS NULL")
	if err != nil {
		return Report{}, fmt.Errorf("load kota ids: %w", err)
	}

	emit(2, "kecamatan", int64(len(snap.Kecamatan)))
	if rep.Kecamatan, err = seedKecamatan(ctx, tx, snap.Kecamatan, kotaIDs, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed kecamatan: %w", err)
	}
	kecIDs, err := loadCodeIDMap(ctx, tx, "SELECT kode, id FROM ref_kecamatan WHERE deleted_at IS NULL")
	if err != nil {
		return Report{}, fmt.Errorf("load kecamatan ids: %w", err)
	}

	emit(3, "kelurahan", int64(len(snap.Kelurahan)))
	if rep.Kelurahan, err = seedKelurahan(ctx, tx, snap.Kelurahan, kecIDs, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed kelurahan: %w", err)
	}
	kelIDs, err := loadCodeIDMap(ctx, tx, "SELECT kode, id FROM ref_kelurahan WHERE deleted_at IS NULL")
	if err != nil {
		return Report{}, fmt.Errorf("load kelurahan ids: %w", err)
	}

	emit(4, "lookups", int64(len(snap.Lookups)))
	if rep.Lookups, err = seedLookups(ctx, tx, snap.Lookups, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed lookups: %w", err)
	}

	emit(5, "keuskupan", int64(len(snap.Keuskupan)))
	if rep.Keuskupan, err = seedKeuskupan(ctx, tx, snap.Keuskupan, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed keuskupan: %w", err)
	}
	keuskupanIDs, err := loadCodeIDMap(ctx, tx, "SELECT kode, id FROM ref_keuskupan WHERE deleted_at IS NULL")
	if err != nil {
		return Report{}, fmt.Errorf("load keuskupan ids: %w", err)
	}

	emit(6, "kevikepan", int64(len(snap.Kevikepan)))
	if rep.Kevikepan, err = seedKevikepan(ctx, tx, snap.Kevikepan, keuskupanIDs, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed kevikepan: %w", err)
	}
	kevikepanIDs, err := loadScopedCodeIDMap(ctx, tx, "SELECT keuskupan_id, kode, id FROM ref_kevikepan WHERE deleted_at IS NULL")
	if err != nil {
		return Report{}, fmt.Errorf("load kevikepan ids: %w", err)
	}

	emit(7, "paroki", int64(len(snap.Paroki)))
	if rep.Paroki, err = seedParoki(ctx, tx, snap.Paroki, keuskupanIDs, kevikepanIDs, kotaIDs, kecIDs, kelIDs, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed paroki: %w", err)
	}
	parokiIDs, err := loadCodeIDMap(ctx, tx, "SELECT kode, id FROM ref_paroki WHERE deleted_at IS NULL")
	if err != nil {
		return Report{}, fmt.Errorf("load paroki ids: %w", err)
	}

	if err := linkParokiInduk(ctx, tx, snap.Paroki, parokiIDs, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("link paroki induk: %w", err)
	}

	emit(8, "wilayah", int64(len(snap.Wilayah)))
	if rep.Wilayah, err = seedWilayah(ctx, tx, snap.Wilayah, parokiIDs, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed wilayah: %w", err)
	}
	wilayahIDs, err := loadScopedCodeIDMap(ctx, tx, "SELECT paroki_id, kode, id FROM tenant_wilayah WHERE deleted_at IS NULL")
	if err != nil {
		return Report{}, fmt.Errorf("load wilayah ids: %w", err)
	}

	emit(9, "lingkungan", int64(len(snap.Lingkungan)))
	if rep.Lingkungan, err = seedLingkungan(ctx, tx, snap.Lingkungan, parokiIDs, wilayahIDs, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed lingkungan: %w", err)
	}

	emit(10, "umat_referensi", int64(len(snap.UmatReferensi)))
	if rep.UmatReferensi, err = seedUmatReferensi(ctx, tx, snap.UmatReferensi, now, opts.Update); err != nil {
		return Report{}, fmt.Errorf("seed umat_referensi: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Report{}, fmt.Errorf("commit seed tx: %w", err)
	}

	rep.Elapsed = time.Since(started)
	logger.InfoContext(ctx, "seeded master reference data",
		"update", opts.Update,
		"kota", rep.Kota,
		"kecamatan", rep.Kecamatan,
		"kelurahan", rep.Kelurahan,
		"lookups", rep.Lookups,
		"keuskupan", rep.Keuskupan,
		"kevikepan", rep.Kevikepan,
		"paroki", rep.Paroki,
		"wilayah", rep.Wilayah,
		"lingkungan", rep.Lingkungan,
		"umat_referensi", rep.UmatReferensi,
		"elapsed", rep.Elapsed.String(),
	)
	return rep, nil
}

type scopedKey struct {
	parent uuid.UUID
	kode   int
}

func newID() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}

func loadCodeIDMap(ctx context.Context, tx *sql.Tx, query string) (map[int]uuid.UUID, error) {
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make(map[int]uuid.UUID)
	for rows.Next() {
		var code int
		var id uuid.UUID
		if err := rows.Scan(&code, &id); err != nil {
			return nil, err
		}
		out[code] = id
	}
	return out, rows.Err()
}

func loadScopedCodeIDMap(ctx context.Context, tx *sql.Tx, query string) (map[scopedKey]uuid.UUID, error) {
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make(map[scopedKey]uuid.UUID)
	for rows.Next() {
		var parent, id uuid.UUID
		var code int
		if err := rows.Scan(&parent, &code, &id); err != nil {
			return nil, err
		}
		out[scopedKey{parent: parent, kode: code}] = id
	}
	return out, rows.Err()
}

func execBatchedInsert(
	ctx context.Context,
	tx *sql.Tx,
	prefix string,
	cols int,
	suffix string,
	rows [][]any,
) (int64, error) {
	var total int64
	for start := 0; start < len(rows); start += batchSize {
		end := min(start+batchSize, len(rows))
		chunk := rows[start:end]

		var b strings.Builder
		b.WriteString(prefix)
		args := make([]any, 0, len(chunk)*cols)
		argIdx := 1
		for i, r := range chunk {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("(")
			for j := range cols {
				if j > 0 {
					b.WriteString(",")
				}
				fmt.Fprintf(&b, "$%d", argIdx)
				argIdx++
			}
			b.WriteString(")")
			args = append(args, r...)
		}
		b.WriteString(" ")
		b.WriteString(suffix)

		res, err := tx.ExecContext(ctx, b.String(), args...)
		if err != nil {
			return total, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}

func seedKota(ctx context.Context, tx *sql.Tx, items []KotaRow, now time.Time, update bool) (int64, error) {
	rows := make([][]any, 0, len(items))
	for _, it := range items {
		rows = append(rows, []any{newID(), now, now, it.Kode, it.Slug, it.Nama, true})
	}
	suffix := "ON CONFLICT (kode) WHERE deleted_at IS NULL DO NOTHING"
	if update {
		suffix = "ON CONFLICT (kode) WHERE deleted_at IS NULL DO UPDATE SET slug = EXCLUDED.slug, nama = EXCLUDED.nama, updated_at = EXCLUDED.updated_at"
	}
	return execBatchedInsert(ctx, tx, "INSERT INTO ref_kota (id, created_at, updated_at, kode, slug, nama, active) VALUES ", 7, suffix, rows)
}

func seedKecamatan(ctx context.Context, tx *sql.Tx, items []KecamatanRow, kotaIDs map[int]uuid.UUID, now time.Time, update bool) (int64, error) {
	rows := make([][]any, 0, len(items))
	for _, it := range items {
		kotaID, ok := kotaIDs[it.KotaKode]
		if !ok {
			continue
		}
		rows = append(rows, []any{newID(), now, now, kotaID, it.Kode, it.Slug, it.Nama, true})
	}
	suffix := "ON CONFLICT (kota_id, kode) WHERE deleted_at IS NULL DO NOTHING"
	if update {
		suffix = "ON CONFLICT (kota_id, kode) WHERE deleted_at IS NULL DO UPDATE SET slug = EXCLUDED.slug, nama = EXCLUDED.nama, updated_at = EXCLUDED.updated_at"
	}
	return execBatchedInsert(ctx, tx, "INSERT INTO ref_kecamatan (id, created_at, updated_at, kota_id, kode, slug, nama, active) VALUES ", 8, suffix, rows)
}

func seedKelurahan(ctx context.Context, tx *sql.Tx, items []KelurahanRow, kecIDs map[int]uuid.UUID, now time.Time, update bool) (int64, error) {
	rows := make([][]any, 0, len(items))
	for _, it := range items {
		kecID, ok := kecIDs[it.KecamatanKode]
		if !ok {
			continue
		}
		rows = append(rows, []any{newID(), now, now, kecID, it.Kode, it.Slug, it.Nama, it.KodePos, true})
	}
	suffix := "ON CONFLICT (kecamatan_id, kode) WHERE deleted_at IS NULL DO NOTHING"
	if update {
		suffix = "ON CONFLICT (kecamatan_id, kode) WHERE deleted_at IS NULL DO UPDATE SET slug = EXCLUDED.slug, nama = EXCLUDED.nama, kode_pos = EXCLUDED.kode_pos, updated_at = EXCLUDED.updated_at"
	}
	return execBatchedInsert(ctx, tx, "INSERT INTO ref_kelurahan (id, created_at, updated_at, kecamatan_id, kode, slug, nama, kode_pos, active) VALUES ", 9, suffix, rows)
}

func seedLookups(ctx context.Context, tx *sql.Tx, items []LookupRow, now time.Time, update bool) (int64, error) {
	rows := make([][]any, 0, len(items))
	for _, it := range items {
		rows = append(rows, []any{newID(), now, now, nil, it.Category, it.Code, it.Label, it.SortOrder, true})
	}
	suffix := "ON CONFLICT (category, code) WHERE paroki_id IS NULL AND deleted_at IS NULL DO NOTHING"
	if update {
		suffix = "ON CONFLICT (category, code) WHERE paroki_id IS NULL AND deleted_at IS NULL DO UPDATE SET label = EXCLUDED.label, sort_order = EXCLUDED.sort_order, updated_at = EXCLUDED.updated_at"
	}
	return execBatchedInsert(ctx, tx, "INSERT INTO ref_lookups (id, created_at, updated_at, paroki_id, category, code, label, sort_order, active) VALUES ", 9, suffix, rows)
}

func seedKeuskupan(ctx context.Context, tx *sql.Tx, items []KeuskupanRow, now time.Time, update bool) (int64, error) {
	rows := make([][]any, 0, len(items))
	for _, it := range items {
		rows = append(rows, []any{newID(), now, now, it.Kode, it.Slug, it.Nama, true})
	}
	suffix := "ON CONFLICT (kode) WHERE deleted_at IS NULL DO NOTHING"
	if update {
		suffix = "ON CONFLICT (kode) WHERE deleted_at IS NULL DO UPDATE SET slug = EXCLUDED.slug, nama = EXCLUDED.nama, updated_at = EXCLUDED.updated_at"
	}
	return execBatchedInsert(ctx, tx, "INSERT INTO ref_keuskupan (id, created_at, updated_at, kode, slug, nama, active) VALUES ", 7, suffix, rows)
}

func seedKevikepan(ctx context.Context, tx *sql.Tx, items []KevikepanRow, keuskupanIDs map[int]uuid.UUID, now time.Time, update bool) (int64, error) {
	rows := make([][]any, 0, len(items))
	for _, it := range items {
		keuskupanID, ok := keuskupanIDs[it.KeuskupanKode]
		if !ok {
			continue
		}
		rows = append(rows, []any{newID(), now, now, keuskupanID, it.Kode, it.Slug, it.Nama, true})
	}
	suffix := "ON CONFLICT (keuskupan_id, kode) WHERE deleted_at IS NULL DO NOTHING"
	if update {
		suffix = "ON CONFLICT (keuskupan_id, kode) WHERE deleted_at IS NULL DO UPDATE SET slug = EXCLUDED.slug, nama = EXCLUDED.nama, updated_at = EXCLUDED.updated_at"
	}
	return execBatchedInsert(ctx, tx, "INSERT INTO ref_kevikepan (id, created_at, updated_at, keuskupan_id, kode, slug, nama, active) VALUES ", 8, suffix, rows)
}

func optUUID(m map[int]uuid.UUID, code *int) *uuid.UUID {
	if code == nil {
		return nil
	}
	id, ok := m[*code]
	if !ok {
		return nil
	}
	return &id
}

func seedParoki(
	ctx context.Context,
	tx *sql.Tx,
	items []ParokiRow,
	keuskupanIDs map[int]uuid.UUID,
	kevikepanIDs map[scopedKey]uuid.UUID,
	kotaIDs map[int]uuid.UUID,
	kecIDs map[int]uuid.UUID,
	kelIDs map[int]uuid.UUID,
	now time.Time,
	update bool,
) (int64, error) {
	rows := make([][]any, 0, len(items))
	for _, it := range items {
		keuskupanID, ok := keuskupanIDs[it.KeuskupanKode]
		if !ok {
			continue
		}
		var kevikepanID *uuid.UUID
		if it.KevikepanKode != nil {
			if id, exists := kevikepanIDs[scopedKey{parent: keuskupanID, kode: *it.KevikepanKode}]; exists {
				kevikepanID = &id
			}
		}
		active := true
		if it.Active != nil {
			active = *it.Active
		}
		rows = append(rows, []any{
			newID(),
			now,
			now,
			keuskupanID,
			kevikepanID,
			it.Kode,
			it.Slug,
			it.KodeResmi,
			it.Nama,
			it.Pelindung,
			it.Alamat,
			optUUID(kotaIDs, it.KotaKode),
			optUUID(kecIDs, it.KecamatanKode),
			optUUID(kelIDs, it.KelurahanKode),
			it.Telepon,
			it.Fax,
			it.Email,
			it.Latitude,
			it.Longitude,
			it.StatusParoki,
			active,
		})
	}
	suffix := "ON CONFLICT (kode) WHERE deleted_at IS NULL DO NOTHING"
	if update {
		suffix = `ON CONFLICT (kode) WHERE deleted_at IS NULL DO UPDATE SET
			keuskupan_id = EXCLUDED.keuskupan_id,
			kevikepan_id = EXCLUDED.kevikepan_id,
			slug = EXCLUDED.slug,
			kode_resmi = EXCLUDED.kode_resmi,
			nama = EXCLUDED.nama,
			pelindung = EXCLUDED.pelindung,
			alamat = EXCLUDED.alamat,
			kota_id = EXCLUDED.kota_id,
			kecamatan_id = EXCLUDED.kecamatan_id,
			kelurahan_id = EXCLUDED.kelurahan_id,
			telepon = EXCLUDED.telepon,
			fax = EXCLUDED.fax,
			email = EXCLUDED.email,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			status_paroki = EXCLUDED.status_paroki,
			active = EXCLUDED.active,
			updated_at = EXCLUDED.updated_at`
	}
	prefix := "INSERT INTO ref_paroki (id, created_at, updated_at, keuskupan_id, kevikepan_id, kode, slug, kode_resmi, nama, pelindung, alamat, kota_id, kecamatan_id, kelurahan_id, telepon, fax, email, latitude, longitude, status_paroki, active) VALUES "
	return execBatchedInsert(ctx, tx, prefix, 21, suffix, rows)
}

func linkParokiInduk(ctx context.Context, tx *sql.Tx, items []ParokiRow, parokiIDs map[int]uuid.UUID, now time.Time, update bool) error {
	query := "UPDATE ref_paroki SET induk_id = $1, updated_at = $2 WHERE id = $3 AND induk_id IS NULL"
	if update {
		query = "UPDATE ref_paroki SET induk_id = $1, updated_at = $2 WHERE id = $3"
	}
	for _, it := range items {
		if it.IndukKode == nil {
			continue
		}
		childID, okChild := parokiIDs[it.Kode]
		parentID, okParent := parokiIDs[*it.IndukKode]
		if !okChild || !okParent || childID == parentID {
			continue
		}
		if _, err := tx.ExecContext(ctx, query, parentID, now, childID); err != nil {
			return err
		}
	}
	return nil
}

func seedWilayah(ctx context.Context, tx *sql.Tx, items []WilayahRow, parokiIDs map[int]uuid.UUID, now time.Time, update bool) (int64, error) {
	rows := make([][]any, 0, len(items))
	for _, it := range items {
		parokiID, ok := parokiIDs[it.ParokiKode]
		if !ok {
			continue
		}
		jenis := it.Jenis
		if jenis != "stasi" {
			jenis = "wilayah"
		}
		rows = append(rows, []any{newID(), now, now, parokiID, jenis, it.Kode, it.Slug, it.Nama, true})
	}
	suffix := "ON CONFLICT (paroki_id, kode) WHERE deleted_at IS NULL DO NOTHING"
	if update {
		suffix = "ON CONFLICT (paroki_id, kode) WHERE deleted_at IS NULL DO UPDATE SET jenis = EXCLUDED.jenis, slug = EXCLUDED.slug, nama = EXCLUDED.nama, updated_at = EXCLUDED.updated_at"
	}
	return execBatchedInsert(ctx, tx, "INSERT INTO tenant_wilayah (id, created_at, updated_at, paroki_id, jenis, kode, slug, nama, active) VALUES ", 9, suffix, rows)
}

func seedLingkungan(ctx context.Context, tx *sql.Tx, items []LingkunganRow, parokiIDs map[int]uuid.UUID, wilayahIDs map[scopedKey]uuid.UUID, now time.Time, update bool) (int64, error) {
	rows := make([][]any, 0, len(items))
	for _, it := range items {
		parokiID, ok := parokiIDs[it.ParokiKode]
		if !ok {
			continue
		}
		wilayahID, ok := wilayahIDs[scopedKey{parent: parokiID, kode: it.WilayahKode}]
		if !ok {
			continue
		}
		rows = append(rows, []any{newID(), now, now, parokiID, wilayahID, it.Kode, it.Slug, it.Nama, true})
	}
	suffix := "ON CONFLICT (paroki_id, kode) WHERE deleted_at IS NULL DO NOTHING"
	if update {
		suffix = "ON CONFLICT (paroki_id, kode) WHERE deleted_at IS NULL DO UPDATE SET wilayah_id = EXCLUDED.wilayah_id, slug = EXCLUDED.slug, nama = EXCLUDED.nama, updated_at = EXCLUDED.updated_at"
	}
	return execBatchedInsert(ctx, tx, "INSERT INTO tenant_lingkungan (id, created_at, updated_at, paroki_id, wilayah_id, kode, slug, nama, active) VALUES ", 9, suffix, rows)
}

func seedUmatReferensi(ctx context.Context, tx *sql.Tx, items []UmatReferensiRow, now time.Time, update bool) (int64, error) {
	lookups := make([]LookupRow, 0, len(items))
	for _, it := range items {
		lookups = append(lookups, LookupRow(it))
	}
	return seedLookups(ctx, tx, lookups, now, update)
}
