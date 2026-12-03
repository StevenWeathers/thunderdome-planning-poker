package thunderdome

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTimesheetRange(t *testing.T) {
	tests := []struct {
		name     string
		from, to string
		err      error
	}{
		{"a week", "2026-11-30", "2026-12-06", nil},
		{"one day", "2026-12-02", "2026-12-02", nil},
		{"a whole year, as far as it goes", "2026-01-01", "2026-12-31", nil},
		{"over the most days", "2026-01-01", "2027-01-02", ErrTimesheetInvalid},
		{"ends before it begins", "2026-12-02", "2026-12-01", ErrTimesheetInvalid},
		{"no first day", "", "2026-12-01", ErrTimesheetInvalid},
		{"no last day", "2026-12-01", "", ErrTimesheetInvalid},
		{"not a date", "yesterday", "today", ErrTimesheetInvalid},
		{"a moment is not a day", "2026-12-01T00:00:00Z", "2026-12-02", ErrTimesheetInvalid},
		{"a day that doesn't exist", "2026-02-30", "2026-03-02", ErrTimesheetInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := NewTimesheetRange(tt.from, tt.to)

			assert.ErrorIs(t, err, tt.err)
		})
	}

	t.Run("the days are read as they are written", func(t *testing.T) {
		from, to, err := NewTimesheetRange("2026-11-30", "2026-12-06")

		require.NoError(t, err)
		assert.Equal(t, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), from)
		assert.Equal(t, time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC), to)
	})
}
