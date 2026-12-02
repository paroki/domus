package main

import (
	"fmt"

	"github.com/paroki/domus/internal/app"
	"github.com/paroki/domus/internal/seed"
	"github.com/spf13/cobra"
)

func newSeedCmd() *cobra.Command {
	var (
		filePath string
		update   bool
	)

	cmd := &cobra.Command{
		Use:   "seed",
		Short: "Seed master reference data from a .json.gz or .json snapshot file",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if filePath == "" {
				return fmt.Errorf("--file is required")
			}
			ctx := cmd.Context()
			cfg, err := app.GetConfig(ctx)
			if err != nil {
				return err
			}
			logger := app.GetLogger(cfg)
			snap, err := seed.DecodeFile(filePath)
			if err != nil {
				return err
			}
			db, sqlDB, _, err := app.OpenDBPool(ctx, cfg)
			if err != nil {
				return err
			}
			defer func() { _ = db.Close() }()

			_, err = seed.RunSnapshot(ctx, sqlDB, snap, seed.Options{
				Update: update,
				Logger: logger,
			})
			return err
		},
	}
	cmd.Flags().StringVarP(&filePath, "file", "f", "", "Path to seed snapshot file (.json.gz or .json)")
	cmd.Flags().BoolVar(&update, "update", false, "Update existing records on conflict instead of insert-only")
	return cmd
}
