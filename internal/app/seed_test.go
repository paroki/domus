package app

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSeed_FailsFastWithoutDB(t *testing.T) {
	t.Run("rejects empty file path", func(t *testing.T) {
		err := Seed(context.Background(), "", false)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "--file is required")
	})

	t.Run("rejects missing file before opening DB", func(t *testing.T) {
		t.Setenv("APP_DB_URL", "postgres://invalid:invalid@127.0.0.1:1/invalid?sslmode=disable")
		err := Seed(context.Background(), "/nonexistent/seed.json", false)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "decode seed file")
	})
}
