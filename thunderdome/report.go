package thunderdome

import "time"

const (
	// VelocitySprints is how many completed sprints velocity looks back over
	VelocitySprints = 10
	// ReportMaxOffsetMinutes is the furthest a time zone is from UTC
	ReportMaxOffsetMinutes = 14 * 60
	// CardAgeHistoryDays is how far back finished items say how long work usually takes
	CardAgeHistoryDays = 90
	// CardAgeSlowPercent is the share of those that a slow item has been going longer than
	CardAgeSlowPercent = 85
	// CardAgeMinFinished is the fewest of them that can say what is slow
	CardAgeMinFinished = 10
)

// CycleTimePeriods are the numbers of days cycle time can look back over
var CycleTimePeriods = []int{30, 90, 180}

// Amount is a quantity of work, counted both as items and as the story points that are numbers
type Amount struct {
	Items  float64 `json:"items"`
	Points float64 `json:"points"`
}

// BurndownDay is where a sprint stood at the end of a day
type BurndownDay struct {
	// Date is YYYY-MM-DD in the viewer's time zone
	Date string `json:"date"`
	// Remaining is the work not done and Total all of it, nil for days that haven't happened
	Remaining *Amount `json:"remaining"`
	Total     *Amount `json:"total"`
	// Ideal is what would remain if the work at the start were done evenly over the working days
	Ideal *Amount `json:"ideal"`
}

// SprintBurndown follows the work left in a sprint
type SprintBurndown struct {
	// Start is the work in the sprint when it started
	Start Amount         `json:"start"`
	Days  []*BurndownDay `json:"days"`
}

// SprintVelocity is what a completed sprint committed to and finished, as recorded then
type SprintVelocity struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	CompletedAt time.Time `json:"completedAt"`
	Committed   Amount    `json:"committed"`
	Completed   Amount    `json:"completed"`
}

// CycleTimeItem is how long a finished work item took
type CycleTimeItem struct {
	ID         string    `json:"id"`
	ItemKey    string    `json:"itemKey"`
	Title      string    `json:"title"`
	FinishedAt time.Time `json:"finishedAt"`
	// LeadDays is from creation until finished
	LeadDays float64 `json:"leadDays"`
	// CycleDays is from first being in progress until finished, nil when it never was
	CycleDays *float64 `json:"cycleDays"`
	// Points are its story points, 0 when they aren't a number or items under it have their own
	Points float64 `json:"points"`
}

// CardAges is how long the work in progress has been going
type CardAges struct {
	// AgeDays is the days since each item in progress first started, by item ID
	AgeDays map[string]float64 `json:"ageDays"`
	// SlowAfterDays is the age past which an item is slow, nil until enough items have finished to say
	SlowAfterDays *float64 `json:"slowAfterDays"`
}
