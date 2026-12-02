package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/paroki/domus/internal/seed"
)

// Seed loads app config, decodes the snapshot file, opens a DB pool, and runs
// the master-data seed snapshot.
func Seed(ctx context.Context, filePath string, update bool) error {
	if strings.TrimSpace(filePath) == "" {
		return fmt.Errorf("--file is required")
	}
	cfg, err := GetConfig(ctx)
	if err != nil {
		return fmt.Errorf("load app config: %w", err)
	}
	logger := GetLogger(cfg)

	snap, err := seed.DecodeFile(filePath)
	if err != nil {
		return fmt.Errorf("decode seed file: %w", err)
	}

	db, sqlDB, _, err := OpenDBPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("open db pool: %w", err)
	}
	defer func() { _ = db.Close() }()

	if _, err := seed.RunSnapshot(ctx, sqlDB, snap, seed.Options{
		Update: update,
		Logger: logger,
	}); err != nil {
		return fmt.Errorf("run seed snapshot: %w", err)
	}
	return nil
}
