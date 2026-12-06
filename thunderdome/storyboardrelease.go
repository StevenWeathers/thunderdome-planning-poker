package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// StoryboardReleaseNameMaxLength is the number of characters a storyboard release name can hold
	StoryboardReleaseNameMaxLength = 128
	// StoryboardReleaseDescriptionMaxLength is the number of characters a storyboard release description can hold
	StoryboardReleaseDescriptionMaxLength = 500
	// StoryboardReleaseDateLayout is how a release's target date is written
	StoryboardReleaseDateLayout = "2006-01-02"
)

var (
	// ErrStoryboardReleaseInvalid is returned when a release has no name, a name or description that is too long or a bad date
	ErrStoryboardReleaseInvalid = errors.New("STORYBOARD_RELEASE_INVALID")
	// ErrStoryboardReleaseNotFound is returned when a release doesn't exist on the storyboard
	ErrStoryboardReleaseNotFound = errors.New("STORYBOARD_RELEASE_NOT_FOUND")
)

// StoryboardRelease A release stories of a storyboard are scheduled into, across all its goals
type StoryboardRelease struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Description is what the release is meant to achieve
	Description string `json:"description"`
	// TargetDate is a YYYY-MM-DD date, empty when the release has none
	TargetDate string `json:"targetDate"`
	SortOrder  string `json:"sortOrder"`
}

// NormalizeStoryboardRelease trims and validates the fields of a release
func NormalizeStoryboardRelease(name string, description string, targetDate string) (string, string, string, error) {
	name, description, targetDate = strings.TrimSpace(name), strings.TrimSpace(description), strings.TrimSpace(targetDate)
	if name == "" || utf8.RuneCountInString(name) > StoryboardReleaseNameMaxLength ||
		utf8.RuneCountInString(description) > StoryboardReleaseDescriptionMaxLength {
		return "", "", "", ErrStoryboardReleaseInvalid
	}
	if targetDate != "" {
		if _, err := time.Parse(StoryboardReleaseDateLayout, targetDate); err != nil {
			return "", "", "", ErrStoryboardReleaseInvalid
		}
	}

	return name, description, targetDate, nil
}
