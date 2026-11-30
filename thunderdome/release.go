package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ReleaseNameMaxLength is the longest release name
	ReleaseNameMaxLength = 100
	// ReleaseDescriptionMaxLength is the longest release description
	ReleaseDescriptionMaxLength = 2000
	// ReleaseMaxItems is the most work items one request moves into or out of a release
	ReleaseMaxItems = 1000
)

// What happens to the unfinished work items of a release when it is released
const (
	ReleaseUnfinishedMove   = "move"
	ReleaseUnfinishedRemove = "remove"
	ReleaseUnfinishedKeep   = "keep"
)

// ItemFilterNoRelease lists the work items that are in no release
const ItemFilterNoRelease = "none"

var (
	// ErrReleaseNotFound is returned when the project has no such release
	ErrReleaseNotFound = errors.New("RELEASE_NOT_FOUND")
	// ErrReleaseExists is returned when the project already has a release of that name
	ErrReleaseExists = errors.New("RELEASE_EXISTS")
	// ErrReleaseInvalid is returned when a release field is missing, too long or out of order, or an item or
	// unfinished work is given a release that can't take it
	ErrReleaseInvalid = errors.New("RELEASE_INVALID")
	// ErrReleaseReleased is returned when adding to, or releasing, a release that is already released
	ErrReleaseReleased = errors.New("RELEASE_RELEASED")
)

// ReleaseProgress counts the active work items of a release by the category of their status
type ReleaseProgress struct {
	ToDo       int `json:"toDo"`
	InProgress int `json:"inProgress"`
	Done       int `json:"done"`
	// Points adds up the story points that are numbers, DonePoints those of finished items
	Points     float64 `json:"points"`
	DonePoints float64 `json:"donePoints"`
	// Unestimated is how many items have no story points that are a number
	Unestimated int `json:"unestimated"`
}

// Release groups a project's work items toward a version or date
type Release struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// StartDate and TargetDate are YYYY-MM-DD, empty when not set
	StartDate  string `json:"startDate"`
	TargetDate string `json:"targetDate"`
	// ReleasedAt is set once released, until then the release is upcoming
	ReleasedAt *time.Time      `json:"releasedAt"`
	Progress   ReleaseProgress `json:"progress"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}

// ReleaseInput holds the values a release is created or updated with
type ReleaseInput struct {
	Name        string
	Description string
	StartDate   string
	TargetDate  string
}

// Normalize tidies and validates the values that don't depend on the database
func (r *ReleaseInput) Normalize() error {
	r.Name = strings.Join(strings.Fields(strings.ToValidUTF8(r.Name, "")), " ")
	r.Description = strings.TrimSpace(strings.ToValidUTF8(r.Description, ""))
	if r.Name == "" || utf8.RuneCountInString(r.Name) > ReleaseNameMaxLength ||
		utf8.RuneCountInString(r.Description) > ReleaseDescriptionMaxLength {
		return ErrReleaseInvalid
	}

	var dates [2]time.Time
	for index, value := range []string{r.StartDate, r.TargetDate} {
		if value == "" {
			continue
		}
		date, err := time.Parse(time.DateOnly, value)
		if err != nil || date.Year() < 1 {
			return ErrReleaseInvalid
		}
		dates[index] = date
	}
	if r.StartDate != "" && r.TargetDate != "" && dates[1].Before(dates[0]) {
		return ErrReleaseInvalid
	}

	return nil
}
