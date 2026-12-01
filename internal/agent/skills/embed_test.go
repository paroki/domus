package skills_test

import (
	"context"
	"testing"

	"github.com/paroki/domus/internal/agent/skills"
	"github.com/stretchr/testify/require"
)

func TestBackend_ListAndGet(t *testing.T) {
	b, err := skills.NewBackend()
	require.NoError(t, err)

	list, err := b.List(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, list)

	var found bool
	for _, fm := range list {
		if fm.Name == "user-onboarding" {
			found = true
			require.NotEmpty(t, fm.Description)
		}
	}
	require.True(t, found, "expected user-onboarding skill in embedded list")

	sk, err := b.Get(context.Background(), "user-onboarding")
	require.NoError(t, err)
	require.Equal(t, "user-onboarding", sk.Name)
	require.Contains(t, sk.Content, "agent_ask_user")
	require.Contains(t, sk.Content, "agent_remember")
	require.Contains(t, sk.Content, "agent_navigate")

	_, err = b.Get(context.Background(), "non-existent")
	require.Error(t, err)
}
