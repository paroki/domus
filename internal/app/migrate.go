package app

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"slices"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/paroki/domus/ent/migrate"
	"github.com/paroki/domus/migrations"
)

// SchemaHook runs custom DDL after Ent auto-migration (e.g. ParadeDB/pgvector indexes).
type SchemaHook func(ctx context.Context, sqlDB *sql.DB) error

// RunMigrations applies database schema updates. When cfg.AutoMigrate is true,
// it runs Ent's Schema.Create (non-destructive) followed by any SchemaHooks.
// Otherwise it applies embedded SQL migrations from migrations.FS.
func RunMigrations(ctx context.Context, cfg Config, logger *slog.Logger, hooks ...SchemaHook) error {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	if cfg.AutoMigrate {
		client, sqlDB, _, err := OpenDBPool(ctx, cfg)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()

		if err := preMigrateLegacySchema(ctx, sqlDB); err != nil {
			return fmt.Errorf("pre-migrate legacy schema: %w", err)
		}
		if err := client.Schema.Create(
			ctx,
			migrate.WithDropIndex(true),
			migrate.WithDropColumn(true),
		); err != nil {
			return fmt.Errorf("auto-migrate ent schema: %w", err)
		}
		if _, err := sqlDB.ExecContext(ctx, `DROP TABLE IF EXISTS "umat_referensi"`); err != nil {
			return fmt.Errorf("drop legacy umat_referensi: %w", err)
		}
		for _, hook := range hooks {
			if hook == nil {
				continue
			}
			if err := hook(ctx, sqlDB); err != nil {
				return fmt.Errorf("run schema hook: %w", err)
			}
		}
		logger.InfoContext(ctx, "auto-migrated database schema")
		return nil
	}
	return runMigrationsFromFS(ctx, cfg, logger, migrations.FS)
}

func runMigrationsFromFS(ctx context.Context, cfg Config, logger *slog.Logger, fsys fs.FS) error {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	db, err := openRawDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	if err := checkPostgresExtensions(ctx, db); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx, `
		DO $$
		BEGIN
			IF to_regclass('schema_migrations') IS NOT NULL AND to_regclass('app_schema_migrations') IS NULL THEN
				ALTER TABLE schema_migrations RENAME TO app_schema_migrations;
			END IF;
		END $$;
		CREATE TABLE IF NOT EXISTS app_schema_migrations (
			version TEXT PRIMARY KEY,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		return fmt.Errorf("create app_schema_migrations table: %w", err)
	}

	files, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return fmt.Errorf("list migration files: %w", err)
	}
	slices.Sort(files)

	for _, name := range files {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		sum := sha256.Sum256(raw)
		checksum := hex.EncodeToString(sum[:])

		var existing string
		err = db.QueryRowContext(ctx, "SELECT checksum FROM app_schema_migrations WHERE version = $1", name).Scan(&existing)
		switch {
		case err == nil:
			if existing != checksum {
				return fmt.Errorf("migration checksum mismatch for %s: expected %s, got %s", name, existing, checksum)
			}
			continue
		case errors.Is(err, sql.ErrNoRows):
			// Not yet applied; proceed inside a transaction.
		default:
			return fmt.Errorf("check migration %s: %w", name, err)
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration tx %s: %w", name, err)
		}
		stmt := string(raw)
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO app_schema_migrations (version, checksum) VALUES ($1, $2)", name, checksum); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", name, err)
		}
		logger.InfoContext(ctx, "applied migration", "version", name)
	}

	return nil
}

func openRawDB(ctx context.Context, cfg Config) (*sql.DB, error) {
	if !strings.HasPrefix(cfg.DatabaseURL, "postgres://") && !strings.HasPrefix(cfg.DatabaseURL, "postgresql://") {
		return nil, fmt.Errorf("unsupported database scheme: %q", cfg.DatabaseURL)
	}

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return db, nil
}

// preMigrateLegacySchema idempotently upgrades pre-release dev/staging tables to the
// {feature,app}_-prefixed schema layout before Ent Schema.Create runs.
func preMigrateLegacySchema(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return nil
	}
	renames := [][2]string{
		{"settings", "app_settings"},
		{"casbin_rules", "app_casbin_rules"},
		{"schema_migrations", "app_schema_migrations"},
		{"keuskupan", "ref_keuskupan"},
		{"kevikepan", "ref_kevikepan"},
		{"paroki", "ref_paroki"},
		{"kota", "ref_kota"},
		{"kecamatan", "ref_kecamatan"},
		{"kelurahan", "ref_kelurahan"},
		{"lookups", "ref_lookups"},
		{"wilayah", "tenant_wilayah"},
		{"lingkungan", "tenant_lingkungan"},
		{"keluarga", "umat_keluarga"},
		{"organizations", "orgs"},
	}
	for _, pair := range renames {
		stmt := fmt.Sprintf(`
			DO $$
			BEGIN
				IF to_regclass('%s') IS NOT NULL AND to_regclass('%s') IS NULL THEN
					ALTER TABLE %q RENAME TO %q;
				END IF;
			END $$`, pair[0], pair[1], pair[0], pair[1])
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("rename table %s -> %s: %w", pair[0], pair[1], err)
		}
	}

	upgrades := []string{
		`DO $$
		BEGIN
			IF to_regclass('umat_referensi') IS NOT NULL AND to_regclass('ref_lookups') IS NOT NULL THEN
				INSERT INTO ref_lookups (id, created_at, updated_at, created_by, updated_by, deleted_at, paroki_id, category, code, label, sort_order, active)
				SELECT id, created_at, updated_at, created_by, updated_by, deleted_at, NULL, category, code, label, sort_order, active
				FROM umat_referensi
				ON CONFLICT DO NOTHING;
			END IF;
		END $$`,
		`DO $$
		BEGIN
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'users' AND column_name = 'cantus_admin') THEN
				ALTER TABLE users ADD COLUMN IF NOT EXISTS roles jsonb NOT NULL DEFAULT '[]'::jsonb;
				UPDATE users SET roles = '["cantus:admin"]'::jsonb WHERE cantus_admin = true AND (roles IS NULL OR roles = '[]'::jsonb);
			END IF;
		END $$`,
		`DO $$
		BEGIN
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'tenant_members' AND column_name = 'umat_admin') THEN
				ALTER TABLE tenant_members ADD COLUMN IF NOT EXISTS roles jsonb NOT NULL DEFAULT '[]'::jsonb;
				UPDATE tenant_members
				SET roles = (
					SELECT COALESCE(jsonb_agg(r), '[]'::jsonb)
					FROM (
						SELECT 'umat:admin' AS r WHERE umat_admin = true
						UNION ALL
						SELECT 'liturgi:admin' AS r WHERE liturgi_admin = true
					) s
				)
				WHERE roles IS NULL OR roles = '[]'::jsonb;
			END IF;
		END $$`,
		`DO $$
		BEGIN
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'liturgi_bidang' AND column_name = 'role_slug')
				AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'liturgi_bidang' AND column_name = 'role') THEN
				ALTER TABLE liturgi_bidang RENAME COLUMN role_slug TO role;
			END IF;
		END $$`,
		`DO $$
		BEGIN
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'umat_keluarga' AND column_name = 'aktif')
				AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'umat_keluarga' AND column_name = 'active') THEN
				ALTER TABLE umat_keluarga RENAME COLUMN aktif TO active;
			END IF;
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'klerus_penugasan' AND column_name = 'aktif')
				AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'klerus_penugasan' AND column_name = 'active') THEN
				ALTER TABLE klerus_penugasan RENAME COLUMN aktif TO active;
			END IF;
		END $$`,
		`DO $$
		BEGIN
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'klerus' AND column_name = 'tanggal_lahir' AND data_type LIKE 'timestamp%') THEN
				ALTER TABLE klerus ALTER COLUMN tanggal_lahir TYPE character varying USING TO_CHAR(tanggal_lahir AT TIME ZONE 'UTC', 'YYYY-MM-DD');
			END IF;
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'klerus' AND column_name = 'tanggal_tahbisan' AND data_type LIKE 'timestamp%') THEN
				ALTER TABLE klerus ALTER COLUMN tanggal_tahbisan TYPE character varying USING TO_CHAR(tanggal_tahbisan AT TIME ZONE 'UTC', 'YYYY-MM-DD');
			END IF;
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'klerus_penugasan' AND column_name = 'tanggal_mulai' AND data_type LIKE 'timestamp%') THEN
				ALTER TABLE klerus_penugasan ALTER COLUMN tanggal_mulai TYPE character varying USING TO_CHAR(tanggal_mulai AT TIME ZONE 'UTC', 'YYYY-MM-DD');
			END IF;
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'klerus_penugasan' AND column_name = 'tanggal_selesai' AND data_type LIKE 'timestamp%') THEN
				ALTER TABLE klerus_penugasan ALTER COLUMN tanggal_selesai TYPE character varying USING TO_CHAR(tanggal_selesai AT TIME ZONE 'UTC', 'YYYY-MM-DD');
			END IF;
		END $$`,
		`DO $$
		BEGIN
			IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'umat_dokumen' AND column_name = 'data_enc')
				AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'umat_dokumen' AND column_name = 's3_key') THEN
				DELETE FROM umat_dokumen;
			END IF;
		END $$`,
	}
	for _, stmt := range upgrades {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
