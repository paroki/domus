package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServeCmd_FailsFastOnMissingSecret(t *testing.T) {
	t.Setenv("APP_SECRET", "")
	t.Setenv("APP_DB_URL", "postgres://invalid:invalid@127.0.0.1:1/invalid?sslmode=disable")

	cmd := newRootCmd()
	cmd.SetArgs([]string{"serve"})

	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APP_SECRET")
}
