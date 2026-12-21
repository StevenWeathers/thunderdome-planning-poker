package itemimport

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SprintNameMaxLength is the longest name of a sprint or release an import makes
const SprintNameMaxLength = 100

// Sprint is what an import made, or found, of a sprint of the other tool
type Sprint struct {
	ID string `json:"id"`
	// Reused sprints already were the project's, and are left as they were
	Reused bool `json:"reused"`
	// State is planned, active or completed here, which can differ from the other tool's when a sprint is already running
	State string `json:"state"`
}

// Structures are the sprints and releases an import joins its issues to, by the other tool's ID for each
type Structures struct {
	Sprints  map[string]Sprint `json:"sprints"`
	Releases map[string]string `json:"releases"`
}

// SortedIDs are the other tool's IDs, ordered as numbers where they are, so that what an import makes comes in the
// order it was made there
func SortedIDs[V any](m map[string]V) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b string) int {
		x, errA := strconv.Atoi(a)
		y, errB := strconv.Atoi(b)
		if errA == nil && errB == nil && x != y {
			return x - y
		}

		return strings.Compare(a, b)
	})

	return ids
}

// PickSprint is the sprint a work item is in: the one running, otherwise one planned, otherwise the last completed one
// when the item was finished, as an unfinished item is moved on when a sprint is completed. Nothing for an item that
// was in none.
func PickSprint(item thunderdome.ImportItem, st Structures) string {
	var chosen *thunderdome.ImportSprint
	for _, state := range []string{thunderdome.ImportSprintActive, thunderdome.ImportSprintFuture} {
		for i := range item.Sprints {
			if item.Sprints[i].State != state {
				continue
			}
			// of those running, the one that stayed running here is where the item is
			if chosen == nil || st.Sprints[item.Sprints[i].ID].State == "active" {
				chosen = &item.Sprints[i]
			}
		}
		if chosen != nil {
			break
		}
	}
	if chosen == nil && item.StatusCategory == thunderdome.ItemCategoryDone {
		for i := range item.Sprints {
			if item.Sprints[i].State == thunderdome.ImportSprintClosed &&
				(chosen == nil || item.Sprints[i].CompleteDate.After(chosen.CompleteDate)) {
				chosen = &item.Sprints[i]
			}
		}
	}
	if chosen == nil {
		return ""
	}

	return st.Sprints[chosen.ID].ID
}

// PickRelease is the release a work item is in, which is one: the latest of those it is to be fixed in, and one with no
// date is later than those with
func PickRelease(item thunderdome.ImportItem, st Structures) string {
	var chosen *thunderdome.ImportRelease
	for i := range item.Releases {
		r := &item.Releases[i]
		switch {
		case chosen == nil:
			chosen = r
		case chosen.ReleaseDate.IsZero():
		case r.ReleaseDate.IsZero() || !r.ReleaseDate.Before(chosen.ReleaseDate):
			chosen = r
		}
	}
	if chosen == nil {
		return ""
	}

	return st.Releases[chosen.ID]
}

// ReleasedAt is when a release was released, at noon of its date or now when it has none, nil when it wasn't
func ReleasedAt(release thunderdome.ImportRelease, now time.Time) *time.Time {
	if !release.Released {
		return nil
	}
	at := now.UTC()
	if !release.ReleaseDate.IsZero() {
		at = release.ReleaseDate.UTC().Add(12 * time.Hour)
	}

	return &at
}

// RunningSprint is the sprint that stays running, of those the other tool runs. A project runs one at a time, so there
// is none when the project already has one, and otherwise it is the one that began last.
func RunningSprint(sprints map[string]thunderdome.ImportSprint, alreadyRunning bool) string {
	runningID := ""
	if alreadyRunning {
		return runningID
	}
	for _, id := range SortedIDs(sprints) {
		sp := sprints[id]
		if sp.State == thunderdome.ImportSprintActive &&
			(runningID == "" || !sp.StartDate.Before(sprints[runningID].StartDate)) {
			runningID = id
		}
	}

	return runningID
}

// SprintName is the name a sprint is made with. taken says that another sprint of the other tool has it, as those of
// different boards may, which the tool's ID then tells apart.
func SprintName(name string, id string, taken bool) string {
	name = Cut(name, SprintNameMaxLength)
	if taken {
		name = Cut(name, SprintNameMaxLength-len(id)-3) + " (" + id + ")"
	}

	return name
}

// Schedule is where a sprint stands and when it runs
type Schedule struct {
	// State is planned, active or completed
	State string
	// StartDate and EndDate are YYYY-MM-DD, empty when not set
	StartDate, EndDate     string
	StartedAt, CompletedAt *time.Time
}

// ScheduleSprint dates a sprint of the other tool. staysRunning says it is the one RunningSprint chose.
func ScheduleSprint(sp thunderdome.ImportSprint, staysRunning bool, now time.Time) Schedule {
	s := Schedule{State: "planned", StartDate: Day(sp.StartDate), EndDate: Day(sp.EndDate)}
	switch {
	case sp.State == thunderdome.ImportSprintClosed:
		s.State = "completed"
		started := sp.StartDate
		if started.IsZero() {
			started = sp.CompleteDate
		}
		if started.IsZero() {
			started = now
		}
		completed := sp.CompleteDate
		if completed.IsZero() {
			completed = sp.EndDate
		}
		if completed.IsZero() || completed.Before(started) {
			completed = started
		}
		started, completed = started.UTC(), completed.UTC()
		s.StartedAt, s.CompletedAt = &started, &completed
		s.StartDate = Day(started)
		if sp.EndDate.IsZero() || sp.EndDate.Before(started) {
			s.EndDate = Day(completed)
		}
	case sp.State == thunderdome.ImportSprintActive && staysRunning:
		s.State = "active"
		started := sp.StartDate
		if started.IsZero() {
			started = now
		}
		started = started.UTC()
		s.StartedAt = &started
		s.StartDate = Day(started)
		if sp.EndDate.IsZero() || sp.EndDate.Before(started) {
			s.EndDate = Day(started.AddDate(0, 0, 14))
		}
	default:
		// a planned sprint has its dates only when it has both
		if s.StartDate == "" || s.EndDate == "" || sp.EndDate.Before(sp.StartDate) {
			s.StartDate, s.EndDate = "", ""
		}
	}

	return s
}

// Member is a work item an import made of an issue, as sprint records see it
type Member struct {
	ItemID string
	Item   thunderdome.ImportItem
	// Category is that of the status the item has
	Category string
	// Points are its story points when they are a number
	Points *float64
}

// Record is what was true of an item in a sprint. AtEnd fields are only kept of a completed sprint.
type Record struct {
	ItemID      string
	AtStart     bool
	StartPoints *float64
	EndPoints   *float64
	Unestimated bool
	// Category is where the item stood when the sprint was completed
	Category string
}

// SprintRecords records what was in a sprint an import made, as completing a sprint does, so that the figures of a
// completed sprint and its report are there: who was in it when it started, and when it was completed and whether they
// were done. state is what the sprint is here, and parents the parent of every item of the project. The other tool
// doesn't say who was added after a sprint started, so those created before it started are taken as those in it then,
// which is all there is of a running sprint. An issue is done in a sprint when it was resolved by the time it was
// completed, otherwise in the last completed one it was in when nothing says when.
func SprintRecords(sourceSprintID string, state string, members []Member, parents map[string]string) []Record {
	if state != "active" && state != "completed" {
		return nil
	}

	// those who were in the sprint, with the sprint as the other tool describes it
	var sprint thunderdome.ImportSprint
	var inside []Member
	for _, m := range members {
		for _, sp := range m.Item.Sprints {
			if sp.ID == sourceSprintID {
				sprint = sp
				inside = append(inside, m)
				break
			}
		}
	}

	// an item's points are skipped when items under it in the sprint have some, so that work counts once
	covered := map[string]bool{}
	for _, m := range inside {
		if m.Points == nil {
			continue
		}
		for parent, steps := parents[m.ItemID], 0; parent != "" && !covered[parent] && steps < 1000; parent, steps = parents[parent], steps+1 {
			covered[parent] = true
		}
	}

	records := make([]Record, 0, len(inside))
	for _, m := range inside {
		r := Record{
			ItemID:  m.ItemID,
			AtStart: !sprint.StartDate.IsZero() && !m.Item.CreatedAt.After(sprint.StartDate),
		}
		var points *float64
		unestimated := false
		if !covered[m.ItemID] {
			points, unestimated = m.Points, m.Points == nil
		}
		if r.AtStart {
			r.StartPoints = points
		}
		if state == "active" {
			if r.AtStart {
				records = append(records, r)
			}
			continue
		}

		r.EndPoints, r.Unestimated, r.Category = points, unestimated, m.Category
		if m.Category == thunderdome.ItemCategoryDone && !doneIn(m.Item, sprint) {
			// it was finished later, so it was still being worked on when this sprint was completed
			r.Category = thunderdome.ItemCategoryInProgress
		}
		records = append(records, r)
	}

	return records
}

// doneIn says whether a finished issue was done by the time a sprint was completed
func doneIn(item thunderdome.ImportItem, sprint thunderdome.ImportSprint) bool {
	if !item.ResolvedAt.IsZero() {
		return !item.ResolvedAt.After(sprint.CompleteDate.Add(time.Minute))
	}
	// nothing says when, so it was done in the last sprint it was in
	last := sprint
	for _, sp := range item.Sprints {
		if sp.State == thunderdome.ImportSprintClosed && sp.CompleteDate.After(last.CompleteDate) {
			last = sp
		}
	}

	return last.ID == sprint.ID
}
