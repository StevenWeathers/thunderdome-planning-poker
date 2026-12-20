package thunderdome

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTimeCategoryInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		color string
		order int
		want  TimeCategoryInput
		err   error
	}{
		{"trims the name", "  Standup ", "blue", 1, TimeCategoryInput{Name: "Standup", Color: "blue", SortOrder: 1}, nil},
		{"no color is gray", "Standup", "", 0, TimeCategoryInput{Name: "Standup", Color: "gray"}, nil},
		{"no name", "  ", "blue", 0, TimeCategoryInput{}, ErrTimeCategoryInvalid},
		{"a name too long", strings.Repeat("a", TimeCategoryMaxNameLength+1), "blue", 0, TimeCategoryInput{}, ErrTimeCategoryInvalid},
		{"the longest name", strings.Repeat("a", TimeCategoryMaxNameLength), "blue", 0,
			TimeCategoryInput{Name: strings.Repeat("a", TimeCategoryMaxNameLength), Color: "blue"}, nil},
		{"not a color", "Standup", "chartreuse", 0, TimeCategoryInput{}, ErrTimeCategoryInvalid},
		{"a negative order", "Standup", "blue", -1, TimeCategoryInput{}, ErrTimeCategoryInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTimeCategoryInput(tt.input, tt.color, tt.order, false)

			assert.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewTimeEntryInput(t *testing.T) {
	now := time.Date(2026, 12, 2, 9, 30, 15, 500, time.UTC)

	tests := []struct {
		name        string
		category    string
		minutes     int
		startedAt   string
		description string
		err         error
	}{
		{"valid", "c1", 15, "2026-12-01T09:00:00Z", "daily standup", nil},
		{"no start is now", "c1", 15, "", "", nil},
		{"the most time", "c1", TimeEntryMaxMinutes, "", "", nil},
		{"no category", "", 15, "", "", ErrTimeEntryInvalid},
		{"no time", "c1", 0, "", "", ErrTimeEntryInvalid},
		{"too much time", "c1", TimeEntryMaxMinutes + 1, "", "", ErrTimeEntryInvalid},
		{"a start that can't be read", "c1", 15, "yesterday", "", ErrTimeEntryInvalid},
		{"a description too long", "c1", 15, "", strings.Repeat("a", TimeEntryMaxDescriptionLength+1), ErrTimeEntryInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewTimeEntryInput(tt.category, "", tt.minutes, tt.startedAt, tt.description, now)

			assert.ErrorIs(t, err, tt.err)
		})
	}

	t.Run("a start is read in any zone and kept in UTC", func(t *testing.T) {
		got, err := NewTimeEntryInput("c1", "", 15, "2026-12-01T09:00:00-05:00", "", now)

		require.NoError(t, err)
		assert.Equal(t, time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC), got.StartedAt)
	})

	t.Run("no start is now, to the second", func(t *testing.T) {
		got, err := NewTimeEntryInput("c1", "", 15, "", "", now)

		require.NoError(t, err)
		assert.Equal(t, time.Date(2026, 12, 2, 9, 30, 15, 0, time.UTC), got.StartedAt)
	})

	t.Run("the description is trimmed", func(t *testing.T) {
		got, err := NewTimeEntryInput("c1", "", 15, "", "  retro  ", now)

		require.NoError(t, err)
		assert.Equal(t, "retro", got.Description)
	})
}
