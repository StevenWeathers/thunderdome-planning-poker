package workitem

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// 2027-03-01 is a Monday
func at(day int, hour int) time.Time { return time.Date(2027, 3, day, hour, 0, 0, 0, time.UTC) }

func values(value thunderdome.ItemHistoryValue) []thunderdome.ItemHistoryValue {
	return []thunderdome.ItemHistoryValue{value}
}

func points(value float64) *float64 { return &value }

func amount(items float64, points float64) *thunderdome.Amount {
	return &thunderdome.Amount{Items: items, Points: points}
}

func TestBurndown(t *testing.T) {
	in := func(state replayState) replayState {
		if state.sprintID == "" {
			state.sprintID = "s"
		}
		if state.category == "" {
			state.category = "todo"
		}

		return state
	}
	change := func(id int64, when time.Time, field string, from thunderdome.ItemHistoryValue) replayChange {
		changed := replayChange{id: id, at: when, field: field}
		if from != (thunderdome.ItemHistoryValue{}) {
			changed.from = values(from)
		}

		return changed
	}
	items := map[string]replayItem{
		// finished on the Tuesday
		"done": {createdAt: at(1, 0), now: in(replayState{category: "done", points: points(5)}),
			changes: []replayChange{
				change(1, at(2, 12), thunderdome.ItemHistoryStatus, thunderdome.ItemHistoryValue{Category: "todo"}),
			}},
		// re-estimated from 2 to 8 on the Wednesday, moved out when the sprint completed
		"open": {createdAt: at(1, 0), now: replayState{category: "todo", points: points(8)},
			changes: []replayChange{
				change(2, at(3, 12), thunderdome.ItemHistoryStoryPoints, thunderdome.ItemHistoryValue{Name: "2"}),
				change(9, at(8, 17), thunderdome.ItemHistorySprint, thunderdome.ItemHistoryValue{ID: "s"}),
			}},
		// added on the Wednesday
		"added": {createdAt: at(1, 0), now: in(replayState{points: points(1)}),
			changes: []replayChange{change(3, at(3, 9), thunderdome.ItemHistorySprint, thunderdome.ItemHistoryValue{})}},
		// created in the sprint on the Thursday
		"new": {createdAt: at(4, 9), now: in(replayState{})},
		// archived on the Thursday
		"archived": {createdAt: at(1, 0), now: in(replayState{points: points(100), archived: true}),
			changes: []replayChange{change(4, at(4, 10), thunderdome.ItemHistoryArchived, thunderdome.ItemHistoryValue{})}},
	}
	completed := at(8, 17)
	sprint := sprintPeriod{id: "s", startDate: "2027-03-01", endDate: "2027-03-09", startedAt: at(1, 9),
		completedAt: &completed}

	result := burndown(items, sprint, at(20, 0), time.UTC)

	assert.Equal(t, *amount(3, 107), result.Start, "done, open and archived were there at the start")
	byDate := make(map[string]*thunderdome.BurndownDay, len(result.Days))
	for _, day := range result.Days {
		byDate[day.Date] = day
	}
	require.Len(t, result.Days, 9)

	t.Run("follows changes day by day", func(t *testing.T) {
		assert.Equal(t, amount(3, 107), byDate["2027-03-01"].Remaining)
		assert.Equal(t, amount(2, 102), byDate["2027-03-02"].Remaining)
		assert.Equal(t, amount(3, 109), byDate["2027-03-03"].Remaining)
		assert.Equal(t, amount(4, 114), byDate["2027-03-03"].Total)
		// the new item joined and the archived one left
		assert.Equal(t, amount(3, 9), byDate["2027-03-04"].Remaining)
	})

	t.Run("takes the completion day just before completion", func(t *testing.T) {
		assert.Equal(t, amount(3, 9), byDate["2027-03-08"].Remaining)
		assert.Equal(t, amount(4, 14), byDate["2027-03-08"].Total)
		assert.Nil(t, byDate["2027-03-09"].Remaining, "after completion")
	})

	t.Run("draws the ideal over working days only", func(t *testing.T) {
		// Monday to the following Tuesday has seven working days
		assert.InDelta(t, 107*6.0/7, byDate["2027-03-01"].Ideal.Points, 0.001)
		assert.Equal(t, byDate["2027-03-05"].Ideal, byDate["2027-03-06"].Ideal, "Saturday")
		assert.Equal(t, byDate["2027-03-05"].Ideal, byDate["2027-03-07"].Ideal, "Sunday")
		assert.InDelta(t, 0, byDate["2027-03-09"].Ideal.Items, 0.001)
	})

	t.Run("splits days where the viewer is", func(t *testing.T) {
		// 14 hours ahead, Tuesday noon UTC is already Wednesday
		ahead := burndown(items, sprint, at(20, 0), time.FixedZone("ahead", 14*60*60))
		for _, day := range ahead.Days {
			if day.Date == "2027-03-02" {
				assert.Equal(t, amount(3, 107), day.Remaining)
			}
			if day.Date == "2027-03-03" {
				// the item added late on Wednesday is in by then, 23:00 where the viewer is
				assert.Equal(t, amount(3, 103), day.Remaining)
			}
		}
	})

	t.Run("stops a running sprint at now", func(t *testing.T) {
		running := sprint
		running.completedAt = nil
		result := burndown(items, running, at(2, 8), time.UTC)

		assert.Equal(t, amount(3, 107), result.Days[1].Remaining, "not yet finished at eight")
		assert.Nil(t, result.Days[2].Remaining)
		assert.NotNil(t, result.Days[2].Ideal)
	})

	t.Run("runs past the end date while overdue", func(t *testing.T) {
		overdue := sprint
		overdue.completedAt, overdue.endDate = nil, "2027-03-02"
		result := burndown(items, overdue, at(4, 23), time.UTC)

		require.Len(t, result.Days, 4)
		assert.Nil(t, result.Days[3].Ideal)
		assert.NotNil(t, result.Days[3].Remaining)
	})
}

func TestSprintWorkCountsPointsOnce(t *testing.T) {
	item := func(parentID string, value *float64, sprintID string) replayItem {
		return replayItem{createdAt: at(1, 0), now: replayState{
			sprintID: sprintID, category: "todo", parentID: parentID, points: value,
		}}
	}
	items := map[string]replayItem{
		"epic":  item("", points(100), "s"),
		"story": item("epic", points(8), ""),
		"sub":   item("story", points(3), "s"),
	}

	// the story isn't in the sprint, the sub-task under it still covers the epic
	total, _ := sprintWorkAt(items, "s", at(2, 0))
	assert.Equal(t, *amount(2, 3), total)

	// until the sub-task was moved under it, the epic counted its own
	sub := items["sub"]
	sub.changes = []replayChange{{id: 1, at: at(5, 0), field: thunderdome.ItemHistoryParent}}
	items["sub"] = sub
	total, _ = sprintWorkAt(items, "s", at(2, 0))
	assert.Equal(t, *amount(2, 103), total)
}
