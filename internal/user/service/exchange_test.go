package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroki/domus/internal/user/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExchangeStore_SingleUseAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	store := newExchangeStore()
	store.now = func() time.Time { return now }

	sess := &domain.AuthSessionResponse{
		User: domain.UserResponse{
			ID:    uuid.New(),
			Email: "native@paroki.org",
			Name:  "Native User",
		},
		ExpiresAt: now.Add(24 * time.Hour),
	}

	code, err := store.create("raw-session-token", sess)
	require.NoError(t, err)
	require.NotEmpty(t, code)

	// Happy path
	redeemed, err := store.redeem(code)
	require.NoError(t, err)
	assert.Equal(t, "raw-session-token", redeemed.Token)
	assert.Equal(t, sess.User.Email, redeemed.User.Email)

	// Replay rejected
	_, err = store.redeem(code)
	assert.ErrorIs(t, err, domain.ErrOAuthExchangeInvalid)

	// Expiry rejected after 60s
	expiredCode, err := store.create("raw-session-token-2", sess)
	require.NoError(t, err)
	now = now.Add(61 * time.Second)
	_, err = store.redeem(expiredCode)
	assert.ErrorIs(t, err, domain.ErrOAuthExchangeInvalid)
}
