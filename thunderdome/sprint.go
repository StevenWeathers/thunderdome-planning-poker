package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrCooldownInvalid is returned for a cooldown an item can't be put in: the project has none, the sprint has no end
// date or its cooldown is over, or the item is a pitch
var ErrCooldownInvalid = errors.New("COOLDOWN_INVALID")

const (
	// SprintNameMaxLength is the longest sprint name
	SprintNameMaxLength = 100
	// SprintGoalMaxLength is the longest sprint goal
	SprintGoalMaxLength = 2000
)

// The states of a sprint
const (
	SprintPlanned   = "planned"
	SprintActive    = "active"
	SprintCompleted = "completed"
)

// What happens to the unfinished work items of a sprint when it is completed
const (
	SprintUnfinishedMove    = "move"
	SprintUnfinishedBacklog = "backlog"
	// SprintUnfinishedDrop closes them without delivering them
	SprintUnfinishedDrop = "drop"
)

// ItemFilterNoSprint lists the work items that are in no sprint
const ItemFilterNoSprint = "none"

// SprintFilterNoTeam lists the sprints that belong to no team
const SprintFilterNoTeam = "none"

var (
	// ErrSprintNotFound is returned when the project has no such sprint
	ErrSprintNotFound = errors.New("SPRINT_NOT_FOUND")
	// ErrSprintExists is returned when the project already has a sprint of that name
	ErrSprintExists = errors.New("SPRINT_EXISTS")
	// ErrSprintInvalid is returned when a sprint field is missing, too long or out of order, or an item or unfinished
	// work is given a sprint that can't take it
	ErrSprintInvalid = errors.New("SPRINT_INVALID")
	// ErrSprintCompleted is returned when adding to or changing a completed sprint
	ErrSprintCompleted = errors.New("SPRINT_COMPLETED")
	// ErrSprintActive is returned when starting a sprint while the project already has one running
	ErrSprintActive = errors.New("SPRINT_ACTIVE")
	// ErrSprintNotActive is returned when completing a sprint that isn't running
	ErrSprintNotActive = errors.New("SPRINT_NOT_ACTIVE")
	// ErrSprintNotCompleted is returned when reopening a sprint that isn't completed
	ErrSprintNotCompleted = errors.New("SPRINT_NOT_COMPLETED")
)

// Sprint is a period of work on some of a project's items. Its points never count a piece of work twice: an item's
// own are skipped when items under it in the same sprint have points.
type Sprint struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Name      string `json:"name"`
	Goal      string `json:"goal"`
	// TeamID is the project's team the sprint belongs to, nil for one of the whole project. One sprint runs at a time
	// for each team, and one for those without.
	TeamID   *string `json:"teamId"`
	TeamName string  `json:"teamName"`
	// StartDate and EndDate are YYYY-MM-DD, empty when not set
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	// CooldownEndDate is the last day of the cooldown after the sprint, empty without an end date
	CooldownEndDate string `json:"cooldownEndDate"`
	// State is planned, active or completed
	State       string     `json:"state"`
	StartedAt   *time.Time `json:"startedAt"`
	CompletedAt *time.Time `json:"completedAt"`
	// Progress counts the items in the sprint, or for a completed one those recorded when it was completed
	Progress  ItemProgress `json:"progress"`
	CreatedAt time.Time    `json:"createdAt"`
	UpdatedAt time.Time    `json:"updatedAt"`
}

// SprintDropItem is a work item dropping a sprint's unfinished work reached
type SprintDropItem struct {
	ID      string `json:"id"`
	ItemKey string `json:"itemKey"`
	Title   string `json:"title"`
}

// SprintExtension carries an unfinished bet on into a planned sprint of the same team, rather than dropping it
type SprintExtension struct {
	ItemID         string `json:"itemId" validate:"required,uuid"`
	TargetSprintID string `json:"targetSprintId" validate:"required,uuid"`
} //	@name	thunderdome.SprintExtension

// SprintDropPreview is what dropping a sprint's unfinished work would reach beyond the sprint
type SprintDropPreview struct {
	// SubItems is how many unfinished items under those of the sprint, but not in it, would be dropped too
	SubItems int `json:"subItems"`
	// Bets are the pitches bet in the sprint that aren't done, which are dropped unless extended
	Bets []*SprintDropItem `json:"bets"`
}

// SprintReportItem is what was recorded of a work item in a completed sprint
type SprintReportItem struct {
	ID string `json:"id"`
	// ItemKey and Title are the item's current ones
	ItemKey string `json:"itemKey"`
	Title   string `json:"title"`
	// AtStart and AtEnd are whether it was in the sprint when it started and when it was completed
	AtStart bool `json:"atStart"`
	AtEnd   bool `json:"atEnd"`
	// Done is whether it was finished when the sprint was completed
	Done bool `json:"done"`
	// Dropped is whether it had been closed without being delivered then, in which case it isn't Done
	Dropped bool `json:"dropped"`
	// StartPoints and EndPoints are the points counted then, nil when it had none to count
	StartPoints *float64 `json:"startPoints"`
	EndPoints   *float64 `json:"endPoints"`
}

// SprintInput holds the values a sprint is created or updated with
type SprintInput struct {
	Name string
	Goal string
	// TeamID is a team of the project, empty for none
	TeamID    string
	StartDate string
	EndDate   string
}

// validDates confirms two optional YYYY-MM-DD dates can be read and aren't the wrong way round
func validDates(start string, end string) bool {
	var dates [2]time.Time
	for index, value := range []string{start, end} {
		if value == "" {
			continue
		}
		date, err := time.Parse(time.DateOnly, value)
		if err != nil || date.Year() < 1 {
			return false
		}
		dates[index] = date
	}

	return start == "" || end == "" || !dates[1].Before(dates[0])
}

// Normalize tidies and validates the values that don't depend on the database
func (s *SprintInput) Normalize() error {
	s.Name = strings.Join(strings.Fields(strings.ToValidUTF8(s.Name, "")), " ")
	s.Goal = strings.TrimSpace(strings.ToValidUTF8(s.Goal, ""))
	if s.Name == "" || utf8.RuneCountInString(s.Name) > SprintNameMaxLength ||
		utf8.RuneCountInString(s.Goal) > SprintGoalMaxLength || !validDates(s.StartDate, s.EndDate) {
		return ErrSprintInvalid
	}

	return nil
}

// ValidSprintPeriod reports whether a sprint can start with these dates: both set and in order
func ValidSprintPeriod(start string, end string) bool {
	return start != "" && end != "" && validDates(start, end)
}
