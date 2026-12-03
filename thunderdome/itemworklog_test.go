package thunderdome

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewItemWorklogInput(t *testing.T) {
	now := time.Date(2026, 12, 2, 15, 4, 5, 123, time.UTC)
	at := func(value string) time.Time {
		parsed, err := time.Parse(time.RFC3339, value)
		assert.NoError(t, err)
		return parsed.UTC()
	}
	minutes := func(n int) *int { return &n }

	tests := []struct {
		name        string
		spent       int
		remaining   *int
		startedAt   string
		description string
		want        ItemWorklogInput
		err         error
	}{
		{"now when no start", 90, nil, "", "",
			ItemWorklogInput{TimeSpentMinutes: 90, StartedAt: at("2026-12-02T15:04:05Z")}, nil},
		{"every field", 60, minutes(120), "2026-11-30T09:30:00Z", "pairing\non the import",
			ItemWorklogInput{TimeSpentMinutes: 60, RemainingMinutes: minutes(120), StartedAt: at("2026-11-30T09:30:00Z"),
				Description: "pairing\non the import"}, nil},
		{"an offset is kept as the same moment", 5, nil, "2026-12-01T09:30:00-05:00", "",
			ItemWorklogInput{TimeSpentMinutes: 5, StartedAt: at("2026-12-01T14:30:00Z")}, nil},
		{"nothing remaining is an estimate", 5, minutes(0), "2026-12-01T09:00:00Z", "",
			ItemWorklogInput{TimeSpentMinutes: 5, RemainingMinutes: minutes(0), StartedAt: at("2026-12-01T09:00:00Z")}, nil},
		{"no time", 0, nil, "", "", ItemWorklogInput{}, ErrWorklogInvalid},
		{"negative time", -5, nil, "", "", ItemWorklogInput{}, ErrWorklogInvalid},
		{"too much time", ItemWorklogMaxMinutes + 1, nil, "", "", ItemWorklogInput{}, ErrWorklogInvalid},
		{"negative remaining", 5, minutes(-1), "", "", ItemWorklogInput{}, ErrWorklogInvalid},
		{"too much remaining", 5, minutes(ItemWorklogMaxMinutes + 1), "", "", ItemWorklogInput{}, ErrWorklogInvalid},
		{"a date is not a moment", 5, nil, "2026-12-01", "", ItemWorklogInput{}, ErrWorklogInvalid},
		{"not a moment", 5, nil, "yesterday", "", ItemWorklogInput{}, ErrWorklogInvalid},
		{"description too long", 5, nil, "", strings.Repeat("a", ItemWorklogMaxDescriptionLength+1), ItemWorklogInput{}, ErrWorklogInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewItemWorklogInput(tt.spent, tt.remaining, tt.startedAt, tt.description, now)

			assert.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}
