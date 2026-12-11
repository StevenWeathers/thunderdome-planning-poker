package workitem

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSlowAfter(t *testing.T) {
	// cycle times of 1 to count days, newest first so that they need sorting, with some that never started
	finished := func(count int, unstarted int) []*thunderdome.CycleTimeItem {
		items := make([]*thunderdome.CycleTimeItem, 0, count+unstarted)
		for i := count; i > 0; i-- {
			days := float64(i)
			items = append(items, &thunderdome.CycleTimeItem{CycleDays: &days})
		}
		for range unstarted {
			items = append(items, &thunderdome.CycleTimeItem{})
		}

		return items
	}

	t.Run("needs 10 items with a cycle time", func(t *testing.T) {
		assert.Nil(t, slowAfter(nil))
		assert.Nil(t, slowAfter(finished(9, 5)))
	})

	tests := []struct {
		count int
		want  float64
	}{
		{10, 9},
		{20, 17},
		{100, 85},
	}
	for _, tt := range tests {
		got := slowAfter(finished(tt.count, 3))
		require.NotNil(t, got)
		assert.InDelta(t, tt.want, *got, 0.001, "of %d", tt.count)
	}
}
