package thunderdome

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	// WorkloadUnitHours measures work by the original estimate in hours
	WorkloadUnitHours = "hours"
	// WorkloadUnitPoints measures work by story points
	WorkloadUnitPoints = "points"
	// WorkloadUnitCount measures work by the number of open items
	WorkloadUnitCount = "count"

	// WorkloadDay, WorkloadWeek and WorkloadMonth are the sizes of the periods a workload is shown in
	WorkloadDay   = "day"
	WorkloadWeek  = "week"
	WorkloadMonth = "month"

	// WorkloadMaxPeriods is the most columns a workload can have
	WorkloadMaxPeriods = 104
	// WorkloadDefaultWeeks is how long a workload runs when no end is asked for
	WorkloadDefaultWeeks = 4
)

// ErrWorkloadInvalid is returned when the unit, period size or date range of a workload isn't one it can show
var ErrWorkloadInvalid = errors.New("WORKLOAD_INVALID")

var workloadPointsPattern = regexp.MustCompile(`^([0-9]+([.][0-9]+)?|[.][0-9]+)$`)

// WorkloadPeriod is a column of a workload, from its first day to its last, both YYYY-MM-DD
type WorkloadPeriod struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// WorkloadCell is the work of one project in one period
type WorkloadCell struct {
	// Load is the work planned in the period, in the unit asked for
	Load float64 `json:"load"`
	// Unestimated counts the items planned in the period that have no estimate in the unit
	Unestimated int `json:"unestimated"`
	// Over is whether the load is more than the capacity, which is only known where sprints give some
	Over bool `json:"over"`
}

// WorkloadRow is a project's work across the periods
type WorkloadRow struct {
	ProjectID   string         `json:"projectId,omitempty"`
	ProjectKey  string         `json:"projectKey,omitempty"`
	ProjectName string         `json:"projectName,omitempty"`
	Cells       []WorkloadCell `json:"cells"`
	// Unscheduled is the work with no dates, which belongs to no period
	Unscheduled WorkloadCell `json:"unscheduled"`
	// Capacity is what the project's sprints can give in each period, null for a project that has no sprint in the
	// range, which has no capacity to compare with
	Capacity []float64 `json:"capacity"`
}

// Workload is the work planned across projects, a row for each and the total of them
type Workload struct {
	Unit        string           `json:"unit"`
	Granularity string           `json:"granularity"`
	Periods     []WorkloadPeriod `json:"periods"`
	Projects    []*WorkloadRow   `json:"projects"`
	Total       *WorkloadRow     `json:"total"`
}

// WorkloadItem is the part of an open work item that decides how much it weighs on its project
type WorkloadItem struct {
	// StartDate and EndDate are YYYY-MM-DD, empty when not set
	StartDate   string
	EndDate     string
	Hours       float64
	StoryPoints string
}

// WorkloadSprint is what a sprint with dates can give in the unit's terms, once its members' time off and allocation
// are taken from it
type WorkloadSprint struct {
	StartDate string
	EndDate   string
	Points    float64
	Hours     float64
}

// WorkloadProject is what a workload is made of for one project
type WorkloadProject struct {
	ID      string
	Key     string
	Name    string
	Items   []WorkloadItem
	Sprints []WorkloadSprint
	// NoCapacity leaves the capacity line out, as for a project that has turned its sprints off
	NoCapacity bool
}

// WorkloadRange is the periods a workload is shown in
type WorkloadRange struct {
	Unit        string
	Granularity string
	Periods     []WorkloadPeriod
}

func dayOf(value string) (time.Time, bool) {
	day, err := time.Parse(time.DateOnly, value)
	return day, err == nil
}

// periodStart is the first day of the period holding the day
func periodStart(day time.Time, granularity string) time.Time {
	switch granularity {
	case WorkloadWeek:
		return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
	case WorkloadMonth:
		return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	default:
		return day
	}
}

func nextPeriod(start time.Time, granularity string) time.Time {
	switch granularity {
	case WorkloadWeek:
		return start.AddDate(0, 0, 7)
	case WorkloadMonth:
		return start.AddDate(0, 1, 0)
	default:
		return start.AddDate(0, 0, 1)
	}
}

// NewWorkloadRange makes the periods from the first day to the last, which fill out to whole weeks or months when the
// size is one of those. It defaults to the next four weeks by week, hours, from the day given as now.
func NewWorkloadRange(from string, to string, unit string, granularity string, now time.Time) (*WorkloadRange, error) {
	if unit == "" {
		unit = WorkloadUnitHours
	}
	if granularity == "" {
		granularity = WorkloadWeek
	}
	if !contains([]string{WorkloadUnitHours, WorkloadUnitPoints, WorkloadUnitCount}, unit) ||
		!contains([]string{WorkloadDay, WorkloadWeek, WorkloadMonth}, granularity) {
		return nil, ErrWorkloadInvalid
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	start := periodStart(today, WorkloadWeek)
	if granularity == WorkloadMonth {
		start = periodStart(today, WorkloadMonth)
	}
	end := start.AddDate(0, 0, 7*WorkloadDefaultWeeks-1)
	if from != "" {
		day, ok := dayOf(from)
		if !ok {
			return nil, ErrWorkloadInvalid
		}
		start = day
		end = start.AddDate(0, 0, 7*WorkloadDefaultWeeks-1)
	}
	if to != "" {
		day, ok := dayOf(to)
		if !ok {
			return nil, ErrWorkloadInvalid
		}
		end = day
	}
	if end.Before(start) {
		return nil, ErrWorkloadInvalid
	}

	r := &WorkloadRange{Unit: unit, Granularity: granularity, Periods: make([]WorkloadPeriod, 0)}
	for first := periodStart(start, granularity); !first.After(end); first = nextPeriod(first, granularity) {
		if len(r.Periods) == WorkloadMaxPeriods {
			return nil, ErrWorkloadInvalid
		}
		r.Periods = append(r.Periods, WorkloadPeriod{
			Start: first.Format(time.DateOnly),
			End:   nextPeriod(first, granularity).AddDate(0, 0, -1).Format(time.DateOnly),
		})
	}

	return r, nil
}

func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}

	return false
}

// First and Last are the first and last day the periods cover
func (r *WorkloadRange) First() string { return r.Periods[0].Start }
func (r *WorkloadRange) Last() string  { return r.Periods[len(r.Periods)-1].End }

// weekdaysIn counts the Monday to Friday days from a to b inclusive
func weekdaysIn(a time.Time, b time.Time) int {
	if b.Before(a) {
		return 0
	}
	days := int(b.Sub(a).Hours()/24) + 1
	count := days / 7 * 5
	for i := 0; i < days%7; i++ {
		if wd := a.AddDate(0, 0, i).Weekday(); wd != time.Saturday && wd != time.Sunday {
			count++
		}
	}

	return count
}

// daysIn counts the days from a to b inclusive
func daysIn(a time.Time, b time.Time) int {
	if b.Before(a) {
		return 0
	}

	return int(b.Sub(a).Hours()/24) + 1
}

// shareIn is the part of an item's span that falls in a period, over its working days, or over all of its days when it
// has none. The two are 0 when the span and the period don't meet.
func shareIn(start time.Time, end time.Time, from time.Time, to time.Time) float64 {
	lo, hi := start, end
	if from.After(lo) {
		lo = from
	}
	if to.Before(hi) {
		hi = to
	}
	if hi.Before(lo) {
		return 0
	}
	if total := weekdaysIn(start, end); total > 0 {
		return float64(weekdaysIn(lo, hi)) / float64(total)
	}

	return float64(daysIn(lo, hi)) / float64(daysIn(start, end))
}

// workloadValue is what an item weighs in the unit, and whether it has an estimate to weigh it by
func workloadValue(item WorkloadItem, unit string) (float64, bool) {
	switch unit {
	case WorkloadUnitHours:
		return item.Hours, item.Hours > 0
	case WorkloadUnitPoints:
		points := strings.TrimSpace(item.StoryPoints)
		if !workloadPointsPattern.MatchString(points) {
			return 0, false
		}
		value, err := strconv.ParseFloat(points, 64)

		return value, err == nil
	default:
		return 1, true
	}
}

func round2Workload(v float64) float64 { return math.Round(v*100) / 100 }

// BuildWorkload spreads the open items of each project over the periods and sets them against what its sprints give.
// An item's weight goes evenly over its working days, so that only the part of it in a period counts there. An item
// with one date sits on that day, and one with none is unscheduled.
func BuildWorkload(r *WorkloadRange, projects []WorkloadProject) *Workload {
	w := &Workload{
		Unit: r.Unit, Granularity: r.Granularity, Periods: r.Periods,
		Projects: make([]*WorkloadRow, 0, len(projects)),
		Total:    &WorkloadRow{Cells: make([]WorkloadCell, len(r.Periods))},
	}
	starts := make([]time.Time, len(r.Periods))
	ends := make([]time.Time, len(r.Periods))
	for i, p := range r.Periods {
		starts[i], _ = dayOf(p.Start)
		ends[i], _ = dayOf(p.End)
	}
	var totalCapacity []float64

	for _, project := range projects {
		row := &WorkloadRow{
			ProjectID: project.ID, ProjectKey: project.Key, ProjectName: project.Name,
			Cells: make([]WorkloadCell, len(r.Periods)),
		}
		for _, item := range project.Items {
			value, estimated := workloadValue(item, r.Unit)
			if !estimated {
				value = 0
			}
			first, hasFirst := dayOf(item.StartDate)
			last, hasLast := dayOf(item.EndDate)
			switch {
			case !hasFirst && !hasLast:
				row.Unscheduled.Load += value
				if !estimated {
					row.Unscheduled.Unestimated++
				}
				continue
			case !hasFirst:
				first = last
			case !hasLast || last.Before(first):
				last = first
			}
			for i := range row.Cells {
				share := shareIn(first, last, starts[i], ends[i])
				if share == 0 {
					continue
				}
				row.Cells[i].Load += value * share
				if !estimated {
					row.Cells[i].Unestimated++
				}
			}
		}

		if r.Unit != WorkloadUnitCount && !project.NoCapacity {
			for _, sprint := range project.Sprints {
				first, ok := dayOf(sprint.StartDate)
				last, okEnd := dayOf(sprint.EndDate)
				working := weekdaysIn(first, last)
				if !ok || !okEnd || working == 0 {
					continue
				}
				amount := sprint.Hours
				if r.Unit == WorkloadUnitPoints {
					amount = sprint.Points
				}
				for i := range starts {
					lo, hi := first, last
					if starts[i].After(lo) {
						lo = starts[i]
					}
					if ends[i].Before(hi) {
						hi = ends[i]
					}
					if hi.Before(lo) {
						continue
					}
					overlap := weekdaysIn(lo, hi)
					if row.Capacity == nil {
						row.Capacity = make([]float64, len(r.Periods))
					}
					row.Capacity[i] += amount * float64(overlap) / float64(working)
				}
			}
		}

		finishRow(row)
		w.Projects = append(w.Projects, row)
		for i, cell := range row.Cells {
			w.Total.Cells[i].Load += cell.Load
			w.Total.Cells[i].Unestimated += cell.Unestimated
		}
		w.Total.Unscheduled.Load += row.Unscheduled.Load
		w.Total.Unscheduled.Unestimated += row.Unscheduled.Unestimated
		if row.Capacity != nil {
			if totalCapacity == nil {
				totalCapacity = make([]float64, len(r.Periods))
			}
			for i, c := range row.Capacity {
				totalCapacity[i] += c
			}
		}
	}

	w.Total.Capacity = totalCapacity
	finishRow(w.Total)

	return w
}

// finishRow rounds a row's figures and flags the cells whose load is more than the capacity there
func finishRow(row *WorkloadRow) {
	for i := range row.Cells {
		row.Cells[i].Load = round2Workload(row.Cells[i].Load)
		if row.Capacity != nil {
			row.Capacity[i] = round2Workload(row.Capacity[i])
			row.Cells[i].Over = row.Capacity[i] > 0 && row.Cells[i].Load > row.Capacity[i]
		}
	}
	row.Unscheduled.Load = round2Workload(row.Unscheduled.Load)
}
