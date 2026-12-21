package thunderdome

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// StoryboardActivityNameMaxLength is the number of characters a storyboard activity name can hold
const StoryboardActivityNameMaxLength = 500

var (
	// ErrStoryboardActivityInvalid is returned when an activity has no name or too long a one, or its columns aren't
	// neighbouring columns of one goal that are in no activity
	ErrStoryboardActivityInvalid = errors.New("STORYBOARD_ACTIVITY_INVALID")
	// ErrStoryboardActivityNotFound is returned when an activity or column doesn't exist on the storyboard
	ErrStoryboardActivityNotFound = errors.New("STORYBOARD_ACTIVITY_NOT_FOUND")
)

// StoryboardActivity is a user activity, a heading over neighbouring columns of a goal
type StoryboardActivity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// NormalizeStoryboardActivityName trims and validates the name of an activity
func NormalizeStoryboardActivityName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > StoryboardActivityNameMaxLength {
		return "", ErrStoryboardActivityInvalid
	}

	return name, nil
}
