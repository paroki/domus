package service_test

import (
	"testing"
	"time"

	"github.com/paroki/domus/internal/org/service"
	"github.com/stretchr/testify/assert"
)

func TestEvalWhatsAppReminderWindows(t *testing.T) {
	wita, err := time.LoadLocation("Asia/Makassar")
	if err != nil {
		t.Fatalf("load Asia/Makassar: %v", err)
	}

	// Helper to build local time in WITA.
	at := func(day, hour, min int) time.Time {
		return time.Date(2026, 6, day, hour, min, 0, 0, wita)
	}

	tests := []struct {
		name    string
		startAt time.Time
		now     time.Time
		loc     *time.Location
		want    []string
	}{
		// Early morning (< 10:00): target is H-1 20:00 local.
		{
			name:    "early morning before H-1 20:00",
			startAt: at(10, 8, 0),
			now:     at(9, 19, 59),
			loc:     wita,
			want:    nil,
		},
		{
			name:    "early morning at H-1 20:00",
			startAt: at(10, 8, 0),
			now:     at(9, 20, 0),
			loc:     wita,
			want:    []string{"advance"},
		},
		{
			name:    "early morning quiet hours 22:00 defers advance",
			startAt: at(10, 8, 0),
			now:     at(9, 22, 0),
			loc:     wita,
			want:    nil,
		},
		{
			name:    "early morning quiet hours 05:30 defers advance",
			startAt: at(10, 8, 0),
			now:     at(10, 5, 30),
			loc:     wita,
			want:    nil,
		},
		{
			name:    "early morning catch-up at 06:00 after quiet hours",
			startAt: at(10, 8, 0),
			now:     at(10, 6, 0),
			loc:     wita,
			want:    []string{"advance"},
		},
		{
			name:    "early morning inside h-1h",
			startAt: at(10, 8, 0),
			now:     at(10, 7, 0),
			loc:     wita,
			want:    []string{"h-1h"},
		},
		{
			name:    "06:00 mass h-1h at 05:00 not blocked by quiet hours",
			startAt: at(10, 6, 0),
			now:     at(10, 5, 0),
			loc:     wita,
			want:    []string{"h-1h"},
		},
		{
			name:    "06:30 mass catch-up at 06:00 skips advance because already in h-1h",
			startAt: at(10, 6, 30),
			now:     at(10, 6, 0),
			loc:     wita,
			want:    []string{"h-1h"},
		},

		// Daytime (>= 10:00, after 11:00): target is H-0 10:00 local.
		{
			name:    "daytime before H-0 10:00",
			startAt: at(10, 18, 0),
			now:     at(10, 9, 59),
			loc:     wita,
			want:    nil,
		},
		{
			name:    "daytime at H-0 10:00",
			startAt: at(10, 18, 0),
			now:     at(10, 10, 0),
			loc:     wita,
			want:    []string{"advance"},
		},
		{
			name:    "daytime at H-0 17:00 enters h-1h",
			startAt: at(10, 18, 0),
			now:     at(10, 17, 0),
			loc:     wita,
			want:    []string{"h-1h"},
		},

		// 10:00-11:00 collision: advance skipped, only h-1h fires.
		{
			name:    "10:30 start at 09:00 before h-1h",
			startAt: at(10, 10, 30),
			now:     at(10, 9, 0),
			loc:     wita,
			want:    nil,
		},
		{
			name:    "10:30 start at 09:30 triggers h-1h only",
			startAt: at(10, 10, 30),
			now:     at(10, 9, 30),
			loc:     wita,
			want:    []string{"h-1h"},
		},
		{
			name:    "10:00 start at 09:00 triggers h-1h only",
			startAt: at(10, 10, 0),
			now:     at(10, 9, 0),
			loc:     wita,
			want:    []string{"h-1h"},
		},
		{
			name:    "11:00 start at 10:00 triggers h-1h only (no advance collision)",
			startAt: at(10, 11, 0),
			now:     at(10, 10, 0),
			loc:     wita,
			want:    []string{"h-1h"},
		},

		// Event already started or past.
		{
			name:    "at startAt returns nil",
			startAt: at(10, 18, 0),
			now:     at(10, 18, 0),
			loc:     wita,
			want:    nil,
		},
		{
			name:    "after startAt returns nil",
			startAt: at(10, 18, 0),
			now:     at(10, 18, 5),
			loc:     wita,
			want:    nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := service.EvalWhatsAppReminderWindows(tc.startAt, tc.now, tc.loc)
			assert.Equal(t, tc.want, got)
		})
	}
}
