package workitem

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestFinishedPerDay(t *testing.T) {
	days := []time.Time{at(1, 0), at(2, 0), at(3, 0)}

	counts := finishedPerDay(days, []time.Time{at(1, 9), at(3, 8), at(3, 23), at(4, 1)}, time.UTC)

	assert.Equal(t, []int{1, 0, 2}, counts)
}

func TestForecastLevels(t *testing.T) {
	today := at(1, 0)
	dates := func(levels []*thunderdome.ForecastLevel) []string {
		result := make([]string, 0, len(levels))
		for _, level := range levels {
			result = append(result, level.Date)
		}
		return result
	}
	items := func(levels []*thunderdome.ForecastLevel) []int {
		result := make([]int, 0, len(levels))
		for _, level := range levels {
			result = append(result, level.Items)
		}
		return result
	}

	t.Run("a steady pace leaves no doubt", func(t *testing.T) {
		assert.Equal(t, []int{10, 10, 10, 10}, items(forecastLevels([]int{2, 2, 2}, 5, 0, today)))
		// 9 items at 2 a day take 5 days, the first being tomorrow
		assert.Equal(t, []string{"2027-03-06", "2027-03-06", "2027-03-06", "2027-03-06"},
			dates(forecastLevels([]int{2, 2, 2}, 0, 9, today)))
	})

	t.Run("more confidence is fewer items, or a later date", func(t *testing.T) {
		uneven := []int{0, 0, 3, 0, 1, 0, 5}

		byDate := forecastLevels(uneven, 14, 0, today)
		require.Len(t, byDate, len(thunderdome.ForecastConfidences))
		// the average is 18 in 14 days
		assert.InDelta(t, 18, byDate[0].Items, 2)
		for i := 1; i < len(byDate); i++ {
			assert.Less(t, byDate[i].Items, byDate[i-1].Items)
			assert.Equal(t, "2027-03-15", byDate[i].Date)
		}

		when := forecastLevels(uneven, 0, 18, today)
		for i := 1; i < len(when); i++ {
			assert.Greater(t, when[i].Date, when[i-1].Date)
			assert.Equal(t, 18, when[i].Items)
		}
	})

	t.Run("the same history gives the same forecast", func(t *testing.T) {
		assert.Equal(t, forecastLevels([]int{0, 1, 4}, 0, 30, today), forecastLevels([]int{0, 1, 4}, 0, 30, today))
	})

	t.Run("too far ahead to say has no date", func(t *testing.T) {
		assert.Equal(t, []string{"", "", "", ""}, dates(forecastLevels([]int{1}, 0, thunderdome.ForecastMaxDays+1, today)))
		last := today.AddDate(0, 0, thunderdome.ForecastMaxDays).Format(time.DateOnly)
		assert.Equal(t, last, forecastLevels([]int{1}, 0, thunderdome.ForecastMaxDays, today)[0].Date)
	})
}
