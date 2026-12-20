package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// TimeEntryMaxMinutes is the most time one entry logs, a day
	TimeEntryMaxMinutes = 1440
	// TimeEntryMaxDescriptionLength is the longest description accepted, in characters. It is plain text.
	TimeEntryMaxDescriptionLength = 1000
	// TimeEntryMaxDays is the most days one list of entries covers
	TimeEntryMaxDays = 366
	// TimeCategoryMaxNameLength is the longest category name accepted, in characters
	TimeCategoryMaxNameLength = 50
	// TimeCategoriesMax is the most categories a project has, archived ones included
	TimeCategoriesMax = 50
)

var (
	// ErrTimeCategoryNotFound is returned when the project has no such time category
	ErrTimeCategoryNotFound = errors.New("TIME_CATEGORY_NOT_FOUND")
	// ErrTimeCategoryInvalid is returned when the name, color or order of a time category can't be used
	ErrTimeCategoryInvalid = errors.New("TIME_CATEGORY_INVALID")
	// ErrTimeCategoryDuplicate is returned when the project already has a time category of that name
	ErrTimeCategoryDuplicate = errors.New("TIME_CATEGORY_DUPLICATE")
	// ErrTimeCategoryLimitReached is returned when the project has as many time categories as it may
	ErrTimeCategoryLimitReached = errors.New("TIME_CATEGORY_LIMIT_REACHED")
	// ErrTimeCategoryArchived is returned when logging time against a category that was archived
	ErrTimeCategoryArchived = errors.New("TIME_CATEGORY_ARCHIVED")
	// ErrTimeCategoryInUse is returned when deleting a category that has time logged against it, which is archived instead
	ErrTimeCategoryInUse = errors.New("TIME_CATEGORY_IN_USE")
	// ErrTimeEntryNotFound is returned when the project has no such time entry
	ErrTimeEntryNotFound = errors.New("TIME_ENTRY_NOT_FOUND")
	// ErrTimeEntryInvalid is returned when the time, a date or the description of an entry can't be used
	ErrTimeEntryInvalid = errors.New("TIME_ENTRY_INVALID")
	// ErrTimeEntryForbidden is returned when changing someone else's time entry
	ErrTimeEntryForbidden = errors.New("TIME_ENTRY_FORBIDDEN")
)

// TimeCategoryDefault is a time category every new project starts with
type TimeCategoryDefault struct {
	Name  string
	Color string
}

// DefaultTimeCategories are the categories of a new project, the usual ceremonies and meetings
var DefaultTimeCategories = []TimeCategoryDefault{
	{Name: "Standup", Color: "blue"},
	{Name: "Planning", Color: "green"},
	{Name: "Refinement", Color: "teal"},
	{Name: "Review", Color: "purple"},
	{Name: "Retrospective", Color: "orange"},
	{Name: "Meeting", Color: "gray"},
	{Name: "Other", Color: "gray"},
}

// TimeCategory is what time that isn't on a work item is logged against
type TimeCategory struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	SortOrder int    `json:"sortOrder"`
	// Archived categories keep their time but take no more
	Archived bool `json:"archived"`
	// EntryCount is how many entries are logged against it
	EntryCount int `json:"entryCount"`
}

// TimeCategoryInput is what is needed to make or change a time category
type TimeCategoryInput struct {
	Name      string
	Color     string
	SortOrder int
	Archived  bool
}

// NewTimeCategoryInput trims and checks the name and color of a time category. A category without a color is gray.
func NewTimeCategoryInput(name string, color string, sortOrder int, archived bool) (TimeCategoryInput, error) {
	name = strings.TrimSpace(name)
	color = strings.TrimSpace(color)
	if color == "" {
		color = EntityDefaultColor
	}
	if name == "" || utf8.RuneCountInString(name) > TimeCategoryMaxNameLength ||
		!slices.Contains(ProjectLabelColors, color) || sortOrder < 0 || sortOrder > TimeCategoriesMax*1000 {
		return TimeCategoryInput{}, ErrTimeCategoryInvalid
	}

	return TimeCategoryInput{Name: name, Color: color, SortOrder: sortOrder, Archived: archived}, nil
}

// TimeEntry is time someone spent on a project that isn't on a work item, such as a standup
type TimeEntry struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	// Author is nil when their account is gone
	Author        *ItemAssignee `json:"author"`
	CategoryID    string        `json:"categoryId"`
	CategoryName  string        `json:"categoryName"`
	CategoryColor string        `json:"categoryColor"`
	// SprintID is the sprint the time belongs to, nil when it has none
	SprintID *string `json:"sprintId"`
	Minutes  int     `json:"minutes"`
	// StartedAt is when the time began
	StartedAt time.Time `json:"startedAt"`
	// Description is plain text, empty when it says nothing
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

// TimeEntryInput is what is needed to log time on a project
type TimeEntryInput struct {
	CategoryID  string
	SprintID    string
	Minutes     int
	StartedAt   time.Time
	Description string
}

// NewTimeEntryInput checks the time, the start and the description of an entry. The start is RFC 3339, and time
// without one began now.
func NewTimeEntryInput(categoryID string, sprintID string, minutes int, startedAt string, description string,
	now time.Time,
) (TimeEntryInput, error) {
	description = strings.TrimSpace(description)
	if categoryID == "" || minutes < 1 || minutes > TimeEntryMaxMinutes ||
		utf8.RuneCountInString(description) > TimeEntryMaxDescriptionLength {
		return TimeEntryInput{}, ErrTimeEntryInvalid
	}

	started := now.UTC().Truncate(time.Second)
	if startedAt != "" {
		var err error
		if started, err = time.Parse(time.RFC3339, startedAt); err != nil || started.Year() < 1 {
			return TimeEntryInput{}, ErrTimeEntryInvalid
		}
		started = started.UTC()
	}

	return TimeEntryInput{
		CategoryID: categoryID, SprintID: sprintID, Minutes: minutes, StartedAt: started, Description: description,
	}, nil
}

// TimeEntryFilter limits the entries listed. From and To are the first and last day, YYYY-MM-DD, in the viewer's time
// zone, OffsetMinutes ahead of UTC. All of them are optional, and without days the latest entries are listed.
type TimeEntryFilter struct {
	UserID        string
	CategoryID    string
	From          time.Time
	To            time.Time
	OffsetMinutes int
}

// TimeEntryListMax is the most entries one list returns
const TimeEntryListMax = 500
