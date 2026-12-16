package workitem

import (
	"cmp"
	"slices"
	"strconv"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// replayState is what about a work item decides how it counts toward a sprint
type replayState struct {
	sprintID  string
	releaseID string
	category  string
	parentID  string
	points    *float64
	archived  bool
	// dropped is set while it is closed without being delivered, which takes it out of the sprint's work
	dropped bool
}

// replayChange is a change history recorded to one of those, holding the value from before it
type replayChange struct {
	id    int64
	at    time.Time
	field string
	from  []thunderdome.ItemHistoryValue
	// fromDropped is whether a status change came from a status that drops work
	fromDropped bool
}

// replayItem is a work item as it is now, with what led to it
type replayItem struct {
	createdAt time.Time
	now       replayState
	changes   []replayChange
}

// numericPoints reads story points that are a number, which are the only ones added up
func numericPoints(value string) *float64 {
	if !pointsPattern.MatchString(value) {
		return nil
	}
	points, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil
	}

	return &points
}

func firstValue(values []thunderdome.ItemHistoryValue) thunderdome.ItemHistoryValue {
	if len(values) == 0 {
		return thunderdome.ItemHistoryValue{}
	}

	return values[0]
}

// sortChanges puts the newest first, the order they are undone in
func sortChanges(changes []replayChange) {
	slices.SortFunc(changes, func(a, b replayChange) int {
		return cmp.Or(b.at.Compare(a.at), cmp.Compare(b.id, a.id))
	})
}

// stateAt undoes the changes made after a moment, telling whether the item existed then
func (item replayItem) stateAt(moment time.Time) (replayState, bool) {
	state := item.now
	if item.createdAt.After(moment) {
		return state, false
	}
	for _, change := range item.changes {
		if !change.at.After(moment) {
			break
		}
		switch change.field {
		case thunderdome.ItemHistorySprint:
			state.sprintID = firstValue(change.from).ID
		case thunderdome.ItemHistoryRelease:
			state.releaseID = firstValue(change.from).ID
		case thunderdome.ItemHistoryStatus:
			state.category = firstValue(change.from).Category
			state.dropped = change.fromDropped
		case thunderdome.ItemHistoryParent:
			state.parentID = firstValue(change.from).ID
		case thunderdome.ItemHistoryStoryPoints:
			state.points = numericPoints(firstValue(change.from).Name)
		case thunderdome.ItemHistoryArchived:
			state.archived = false
		case thunderdome.ItemHistoryRestored:
			state.archived = true
		}
	}

	return state, true
}

// sprintWorkAt adds up a sprint as it was at a moment, counting points the way sprintMembers does: an item's own are
// skipped when items under it in the sprint have some. Dropped work is no longer part of it, rather than burned down.
func sprintWorkAt(items map[string]replayItem, sprintID string, moment time.Time) (total, remaining thunderdome.Amount) {
	return workAt(items, func(state replayState) bool { return state.sprintID == sprintID }, moment)
}

// workAt adds up the work of those in a group, as it was at a moment. Archived and dropped work isn't part of it.
func workAt(items map[string]replayItem, inGroup func(replayState) bool, moment time.Time,
) (total, remaining thunderdome.Amount) {
	states := make(map[string]replayState, len(items))
	for id, item := range items {
		if state, existed := item.stateAt(moment); existed {
			states[id] = state
		}
	}
	member := func(state replayState) bool { return inGroup(state) && !state.archived && !state.dropped }

	covered := make(map[string]bool)
	for _, state := range states {
		if !member(state) || state.points == nil {
			continue
		}
		for parent := state.parentID; parent != "" && !covered[parent]; parent = states[parent].parentID {
			covered[parent] = true
		}
	}

	for id, state := range states {
		if !member(state) {
			continue
		}
		work := thunderdome.Amount{Items: 1}
		if state.points != nil && !covered[id] {
			work.Points = *state.points
		}
		total.Items += work.Items
		total.Points += work.Points
		if state.category != thunderdome.ItemCategoryDone {
			remaining.Items += work.Items
			remaining.Points += work.Points
		}
	}

	return total, remaining
}

// sprintPeriod is when a sprint was meant to run and when it did
type sprintPeriod struct {
	id string
	// startDate and endDate are YYYY-MM-DD
	startDate   string
	endDate     string
	startedAt   time.Time
	completedAt *time.Time
}

func isWorkingDay(day time.Time) bool {
	return day.Weekday() != time.Saturday && day.Weekday() != time.Sunday
}

// burndown follows a sprint day by day, in days of the viewer's time zone. Each day shows how the sprint stood when it
// ended, the day it was completed how it stood just before that.
func burndown(items map[string]replayItem, sprint sprintPeriod, now time.Time, zone *time.Location,
) *thunderdome.SprintBurndown {
	for _, item := range items {
		sortChanges(item.changes)
	}
	dayOf := func(moment time.Time) time.Time {
		year, month, day := moment.In(zone).Date()

		return time.Date(year, month, day, 0, 0, 0, 0, zone)
	}
	dateOf := func(value string, fallback time.Time) time.Time {
		date, err := time.ParseInLocation(time.DateOnly, value, zone)
		if err != nil {
			return fallback
		}

		return date
	}

	// what has happened runs from the start until now, or until just before completion, which moved the unfinished out
	last := now
	if sprint.completedAt != nil {
		last = sprint.completedAt.Add(-time.Microsecond)
	}
	startDay, lastDay := dayOf(sprint.startedAt), dayOf(last)
	planStart := dateOf(sprint.startDate, startDay)
	planEnd := dateOf(sprint.endDate, planStart)

	start, _ := sprintWorkAt(items, sprint.id, sprint.startedAt)
	result := &thunderdome.SprintBurndown{Start: start, Days: make([]*thunderdome.BurndownDay, 0)}

	workingDays := 0
	for day := planStart; !day.After(planEnd); day = day.AddDate(0, 0, 1) {
		if isWorkingDay(day) {
			workingDays++
		}
	}

	from, to := planStart, planEnd
	if startDay.Before(from) {
		from = startDay
	}
	if lastDay.After(to) {
		to = lastDay
	}

	worked := 0
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		entry := &thunderdome.BurndownDay{Date: day.Format(time.DateOnly)}
		planned := !day.Before(planStart) && !day.After(planEnd)
		if planned && isWorkingDay(day) {
			worked++
		}
		if planned && workingDays > 0 {
			left := float64(workingDays-worked) / float64(workingDays)
			entry.Ideal = &thunderdome.Amount{Items: start.Items * left, Points: start.Points * left}
		}
		if !day.Before(startDay) && !day.After(lastDay) {
			moment := day.AddDate(0, 0, 1).Add(-time.Microsecond)
			if moment.After(last) {
				moment = last
			}
			total, remaining := sprintWorkAt(items, sprint.id, moment)
			entry.Total, entry.Remaining = &total, &remaining
		}
		result.Days = append(result.Days, entry)
	}

	return result
}
