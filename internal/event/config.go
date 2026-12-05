package event

import (
	"context"
	"time"
)

// Config holds configuration for the event feature.
type Config struct {
	// ponytail: fixed event defaults; add env tags when per-deployment tuning needed.
	DefaultScope    string
	RSVPGracePeriod time.Duration
}

// GetConfig returns the default event feature configuration.
func GetConfig(_ context.Context) (Config, error) {
	return Config{
		DefaultScope:    "paroki",
		RSVPGracePeriod: 30 * time.Minute,
	}, nil
}
