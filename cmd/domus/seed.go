package main

import (
	"github.com/paroki/domus/internal/app"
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
			return app.Seed(cmd.Context(), filePath, update)
		},
	}
	cmd.Flags().StringVarP(&filePath, "file", "f", "", "Path to seed snapshot file (.json.gz or .json)")
	cmd.Flags().BoolVar(&update, "update", false, "Update existing records on conflict instead of insert-only")
	return cmd
}
