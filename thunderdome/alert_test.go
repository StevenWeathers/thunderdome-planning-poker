package thunderdome

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAlertLiveAt(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	at := func(offset time.Duration) *time.Time {
		v := now.Add(offset)
		return &v
	}

	tests := []struct {
		name  string
		alert Alert
		want  bool
	}{
		{"active without times", Alert{Active: true}, true},
		{"off without times", Alert{}, false},
		{"off within its times", Alert{StartsAt: at(-time.Hour), EndsAt: at(time.Hour)}, false},
		{"starts later", Alert{Active: true, StartsAt: at(time.Nanosecond)}, false},
		{"starts now", Alert{Active: true, StartsAt: at(0)}, true},
		{"started", Alert{Active: true, StartsAt: at(-time.Hour)}, true},
		{"ends later", Alert{Active: true, EndsAt: at(time.Nanosecond)}, true},
		{"ends now", Alert{Active: true, EndsAt: at(0)}, false},
		{"ended", Alert{Active: true, EndsAt: at(-time.Hour)}, false},
		{"between start and end", Alert{Active: true, StartsAt: at(-time.Hour), EndsAt: at(time.Hour)}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.alert.LiveAt(now))
		})
	}
}
