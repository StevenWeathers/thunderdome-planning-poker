package thunderdome

import (
	"errors"
	"time"
	"unicode/utf8"
)

const (
	// ItemWorklogMaxPerItem is the most work log entries a work item has
	ItemWorklogMaxPerItem = 1000
	// ItemWorklogMaxMinutes is the most time one entry logs or an item has remaining, 1000 hours
	ItemWorklogMaxMinutes = 60000
	// ItemWorklogMaxDescriptionLength is the longest work description accepted, in characters of HTML
	ItemWorklogMaxDescriptionLength = 20000
)

var (
	// ErrWorklogNotFound is returned when the item has no such work log entry
	ErrWorklogNotFound = errors.New("WORKLOG_NOT_FOUND")
	// ErrWorklogInvalid is returned when the time, a date or the description of an entry can't be used
	ErrWorklogInvalid = errors.New("WORKLOG_INVALID")
	// ErrWorklogForbidden is returned when changing someone else's work log entry
	ErrWorklogForbidden = errors.New("WORKLOG_FORBIDDEN")
	// ErrWorklogLimitReached is returned when the item has as many work log entries as it may
	ErrWorklogLimitReached = errors.New("WORKLOG_LIMIT_REACHED")
)

// ItemWorklogEntry is time someone spent working on a work item
type ItemWorklogEntry struct {
	ID     string `json:"id"`
	ItemID string `json:"itemId"`
	// Author is nil when their account is gone
	Author           *ItemAssignee `json:"author"`
	TimeSpentMinutes int           `json:"timeSpentMinutes"`
	// RemainingMinutes is what the author estimated was left on the item after this work, nil when they gave none
	RemainingMinutes *int `json:"remainingMinutes"`
	// StartedAt is when the work began
	StartedAt time.Time `json:"startedAt"`
	// Description is sanitized HTML saying what was done, empty when it says nothing
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

// ItemWorklog is the work logged against a work item
type ItemWorklog struct {
	Entries []*ItemWorklogEntry `json:"entries"`
	// TotalMinutes is all the time logged
	TotalMinutes int `json:"totalMinutes"`
	// RemainingMinutes is the latest estimate of what is left, nil when none was ever given
	RemainingMinutes *int `json:"remainingMinutes"`
}

// ItemWorklogInput is what is needed to log work on a work item
type ItemWorklogInput struct {
	TimeSpentMinutes int
	RemainingMinutes *int
	StartedAt        time.Time
	Description      string
}

// NewItemWorklogInput checks the time, the start and the description of a work log entry. The start is RFC 3339, and
// work without one began now.
func NewItemWorklogInput(timeSpentMinutes int, remainingMinutes *int, startedAt string, description string,
	now time.Time,
) (ItemWorklogInput, error) {
	if timeSpentMinutes < 1 || timeSpentMinutes > ItemWorklogMaxMinutes ||
		(remainingMinutes != nil && (*remainingMinutes < 0 || *remainingMinutes > ItemWorklogMaxMinutes)) ||
		utf8.RuneCountInString(description) > ItemWorklogMaxDescriptionLength {
		return ItemWorklogInput{}, ErrWorklogInvalid
	}

	started := now.UTC().Truncate(time.Second)
	if startedAt != "" {
		var err error
		if started, err = time.Parse(time.RFC3339, startedAt); err != nil || started.Year() < 1 {
			return ItemWorklogInput{}, ErrWorklogInvalid
		}
		started = started.UTC()
	}

	return ItemWorklogInput{
		TimeSpentMinutes: timeSpentMinutes,
		RemainingMinutes: remainingMinutes,
		StartedAt:        started,
		Description:      description,
	}, nil
}
