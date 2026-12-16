package thunderdome

import (
	"errors"
	"time"
)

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
	// ReleaseBurnupMaxDays is the most days a release burnup shows
	ReleaseBurnupMaxDays = 366
	// ForecastMinFinished is the fewest finished items a forecast can be made from
	ForecastMinFinished = 5
	// ForecastMaxItems is the most items a forecast can be asked for
	ForecastMaxItems = 10000
	// ForecastMaxDays is how far ahead a forecast looks
	ForecastMaxDays = 730
	// ForecastTrials is how many futures a forecast plays out
	ForecastTrials = 10000
)

// ForecastConfidences are the percentages of the futures played out that a forecast is given for
var ForecastConfidences = []int{50, 70, 85, 95}

// ErrForecastInvalid is returned when a forecast is for a day that isn't after today or is too far ahead
var ErrForecastInvalid = errors.New("FORECAST_INVALID")

// CycleTimePeriods are the numbers of days cycle time can look back over
var CycleTimePeriods = []int{30, 90, 180}

// ReportFilter is the work a report covers
type ReportFilter struct {
	// Days is how many days back the report goes, one of CycleTimePeriods
	Days int
	// TypeID limits it to items of one type, and Label to those with a label, ignoring case. Empty for all.
	TypeID string
	Label  string
}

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

// ForecastInput is what to forecast: how many items finish by Date, or else when a number of items are finished
type ForecastInput struct {
	// ReportFilter is the finished work to go by, its type and label also narrow the open items
	ReportFilter
	// Date is the day to finish by, YYYY-MM-DD, empty to ask when
	Date string
	// Items is how many items to finish, 0 for those that are open
	Items int
	// ReleaseID limits the open items to those of a release, empty for all
	ReleaseID string
	// OffsetMinutes is how far the viewer's days are ahead of UTC
	OffsetMinutes int
}

// ForecastLevel is what a share of the futures played out reached
type ForecastLevel struct {
	// Confidence is that share, a percentage
	Confidence int `json:"confidence"`
	// Date is the day the items are finished by, YYYY-MM-DD, empty when it is more than ForecastMaxDays ahead
	Date string `json:"date"`
	// Items is at least how many are finished
	Items int `json:"items"`
}

// Forecast says how likely work is to be finished, from how many items were finished on each past day
type Forecast struct {
	// Finished is how many items were finished in the SampleDays it goes by
	Finished   int `json:"finished"`
	SampleDays int `json:"sampleDays"`
	// Date is the day asked about, empty when asking when
	Date string `json:"date"`
	// Items is how many items are to be finished, 0 when asking about a date
	Items int `json:"items"`
	// Levels has one of each of ForecastConfidences, empty when fewer than ForecastMinFinished items were finished or
	// there are none to finish
	Levels []*ForecastLevel `json:"levels"`
}

// FlowDay is how many work items were in each status category at the end of a day
type FlowDay struct {
	// Date is YYYY-MM-DD in the viewer's time zone
	Date       string `json:"date"`
	ToDo       int    `json:"todo"`
	InProgress int    `json:"inProgress"`
	Done       int    `json:"done"`
}

// CumulativeFlow follows how the work of a project was spread over its statuses
type CumulativeFlow struct {
	Days []*FlowDay `json:"days"`
}

// CreatedResolvedDay is how many work items were created and how many were resolved on a day
type CreatedResolvedDay struct {
	// Date is YYYY-MM-DD in the viewer's time zone
	Date     string `json:"date"`
	Created  int    `json:"created"`
	Resolved int    `json:"resolved"`
}

// CreatedResolved compares the work coming in to the work being finished
type CreatedResolved struct {
	Days []*CreatedResolvedDay `json:"days"`
}

// ReleaseBurnupDay is where a release stood at the end of a day
type ReleaseBurnupDay struct {
	// Date is YYYY-MM-DD in the viewer's time zone
	Date string `json:"date"`
	// Scope is all the work in the release and Done what of it is finished, nil for days that haven't happened
	Scope *Amount `json:"scope"`
	Done  *Amount `json:"done"`
}

// ReleaseBurnup follows the work of a release being finished against the work in it
type ReleaseBurnup struct {
	// TargetDate is YYYY-MM-DD, empty when the release has none
	TargetDate string              `json:"targetDate"`
	Days       []*ReleaseBurnupDay `json:"days"`
}
