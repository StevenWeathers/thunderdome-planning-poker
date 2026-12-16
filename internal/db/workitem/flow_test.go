package workitem

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCumulativeFlow(t *testing.T) {
	status := func(id int64, when time.Time, from string) replayChange {
		return replayChange{id: id, at: when, field: thunderdome.ItemHistoryStatus,
			from: values(thunderdome.ItemHistoryValue{Category: from})}
	}
	items := map[string]replayItem{
		// started on the Tuesday and finished on the Wednesday
		"finished": {createdAt: at(1, 9), now: replayState{category: "done"}, changes: []replayChange{
			status(1, at(2, 10), "todo"), status(2, at(3, 10), "in_progress"),
		}},
		// created on the Tuesday, not started
		"waiting": {createdAt: at(2, 9), now: replayState{category: "todo"}},
		// archived on the Wednesday
		"archived": {createdAt: at(1, 9), now: replayState{category: "todo", archived: true}, changes: []replayChange{
			{id: 3, at: at(3, 12), field: thunderdome.ItemHistoryArchived},
		}},
		// closed without being delivered
		"dropped": {createdAt: at(1, 9), now: replayState{category: "done", dropped: true}},
	}

	days := []time.Time{at(1, 0), at(2, 0), at(3, 0)}
	flow := cumulativeFlow(items, days, at(3, 18))

	assert.Equal(t, []*thunderdome.FlowDay{
		{Date: "2027-03-01", ToDo: 2},
		{Date: "2027-03-02", ToDo: 2, InProgress: 1},
		{Date: "2027-03-03", ToDo: 1, Done: 1},
	}, flow)
}

func TestCumulativeFlowDoesNotLookPastNow(t *testing.T) {
	items := map[string]replayItem{
		"later": {createdAt: at(3, 20), now: replayState{category: "todo"}},
	}

	flow := cumulativeFlow(items, []time.Time{at(3, 0)}, at(3, 12))

	assert.Equal(t, 0, flow[0].ToDo)
}

func TestCreatedResolved(t *testing.T) {
	days := []time.Time{at(1, 0), at(2, 0)}
	created := []time.Time{at(1, 3), at(1, 20), at(2, 1), at(9, 1)}
	resolved := []time.Time{at(2, 5)}

	got := createdResolved(days, created, resolved, time.UTC)

	assert.Equal(t, []*thunderdome.CreatedResolvedDay{
		{Date: "2027-03-01", Created: 2},
		{Date: "2027-03-02", Created: 1, Resolved: 1},
	}, got)
}

func TestCreatedResolvedUsesViewerDays(t *testing.T) {
	zone := time.FixedZone("east", 5*3600)
	// 20:00 UTC is already the next day five hours east
	days := []time.Time{time.Date(2027, 3, 1, 0, 0, 0, 0, zone), time.Date(2027, 3, 2, 0, 0, 0, 0, zone)}

	got := createdResolved(days, []time.Time{at(1, 20)}, nil, zone)

	assert.Equal(t, 0, got[0].Created)
	assert.Equal(t, 1, got[1].Created)
}

func TestReleaseBurnup(t *testing.T) {
	release := func(state replayState) replayState {
		state.releaseID = "r"
		return state
	}
	items := map[string]replayItem{
		"done": {createdAt: at(1, 0), now: release(replayState{category: "done", points: points(3)}),
			changes: []replayChange{{id: 1, at: at(2, 12), field: thunderdome.ItemHistoryStatus,
				from: values(thunderdome.ItemHistoryValue{Category: "todo"})}}},
		// added to the release on the Wednesday
		"added": {createdAt: at(1, 0), now: release(replayState{category: "todo", points: points(2)}),
			changes: []replayChange{{id: 2, at: at(3, 9), field: thunderdome.ItemHistoryRelease}}},
	}

	got := releaseBurnup(items, "r", at(1, 0), at(4, 0), at(3, 18), time.UTC)

	assert.Equal(t, []*thunderdome.ReleaseBurnupDay{
		{Date: "2027-03-01", Scope: amount(1, 3), Done: amount(0, 0)},
		{Date: "2027-03-02", Scope: amount(1, 3), Done: amount(1, 3)},
		{Date: "2027-03-03", Scope: amount(2, 5), Done: amount(1, 3)},
		{Date: "2027-03-04"},
	}, got)
}
