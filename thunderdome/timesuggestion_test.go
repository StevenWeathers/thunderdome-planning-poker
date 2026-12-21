package thunderdome

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSuggestedMinutes(t *testing.T) {
	tests := []struct {
		name string
		span time.Duration
		want int
	}{
		{"rounds to the nearest minute", 44*time.Minute + 40*time.Second, 45},
		{"is at least a minute", 5 * time.Second, 1},
		{"is capped at 8 hours", 30 * time.Hour, 480},
		{"keeps exactly 8 hours", 8 * time.Hour, 480},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SuggestedMinutes(tt.span)

			require.NotNil(t, got)
			assert.Equal(t, tt.want, *got)
		})
	}

	t.Run("is nothing for an empty or backwards span", func(t *testing.T) {
		assert.Nil(t, SuggestedMinutes(0))
		assert.Nil(t, SuggestedMinutes(-time.Minute))
	})
}

func TestSuggestedCategoryID(t *testing.T) {
	categories := []*TimeCategory{
		{ID: "a", Name: "Standup"},
		{ID: "b", Name: "planning", Archived: true},
		{ID: "c", Name: "Planning"},
		{ID: "d", Name: "RETROSPECTIVE"},
	}

	assert.Equal(t, "c", SuggestedCategoryID(categories, TimeSourcePoker), "ignores case and archived ones")
	assert.Equal(t, "d", SuggestedCategoryID(categories, TimeSourceRetro))
	assert.Empty(t, SuggestedCategoryID(categories, TimeSourceStoryboard), "none is named Refinement")
	assert.Empty(t, SuggestedCategoryID(nil, TimeSourcePoker))
}

func TestIsTimeSource(t *testing.T) {
	for _, source := range []string{TimeSourcePoker, TimeSourceRetro, TimeSourceStoryboard} {
		assert.True(t, IsTimeSource(source), source)
	}
	for _, source := range []string{"", "poker", "WIKI"} {
		assert.False(t, IsTimeSource(source), source)
	}
}
