package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// StoryboardLabelNameMaxLength is the longest a label name is, in characters
	StoryboardLabelNameMaxLength = 32
	// StoryboardLabelMaxPerBoard is the most labels a storyboard's palette holds
	StoryboardLabelMaxPerBoard = 50
	// StoryboardStoryMaxLabels is the most labels one story has
	StoryboardStoryMaxLabels = 10
	// StoryboardLabelColorMaxLength is the longest a label color is, which is a legend color name or a hex color
	StoryboardLabelColorMaxLength = 32
	// StoryboardCriterionMaxLength is the longest an acceptance criterion is, in characters
	StoryboardCriterionMaxLength = 300
	// StoryboardStoryMaxCriteria is the most acceptance criteria one story has
	StoryboardStoryMaxCriteria = 50
	// StoryboardNoteMaxLength is the longest a note is, in characters
	StoryboardNoteMaxLength = 1000
	// StoryboardStoryMaxNotes is the most notes one story has
	StoryboardStoryMaxNotes = 50
	// StoryboardStoryMaxDependencies is the most stories one story waits on
	StoryboardStoryMaxDependencies = 20
	// StoryboardDueDateLayout is how a due date is written
	StoryboardDueDateLayout = "2006-01-02"
)

var (
	// ErrStoryboardStoryNotFound is returned when a story doesn't exist on the storyboard
	ErrStoryboardStoryNotFound = errors.New("STORYBOARD_STORY_NOT_FOUND")
	// ErrStoryboardAssigneeInvalid is returned when who a story is assigned to isn't on the storyboard or its project
	ErrStoryboardAssigneeInvalid = errors.New("STORYBOARD_ASSIGNEE_INVALID")
	// ErrStoryboardDueDateInvalid is returned when a due date isn't a YYYY-MM-DD date
	ErrStoryboardDueDateInvalid = errors.New("STORYBOARD_DUE_DATE_INVALID")
	// ErrStoryboardLabelInvalid is returned when a label has no name, or a name, color or count that is not allowed
	ErrStoryboardLabelInvalid = errors.New("STORYBOARD_LABEL_INVALID")
	// ErrStoryboardLabelExists is returned when a storyboard already has a label of the name
	ErrStoryboardLabelExists = errors.New("STORYBOARD_LABEL_EXISTS")
	// ErrStoryboardLabelNotFound is returned when a label doesn't exist on the storyboard
	ErrStoryboardLabelNotFound = errors.New("STORYBOARD_LABEL_NOT_FOUND")
	// ErrStoryboardCriterionInvalid is returned when a criterion is empty, too long or one too many
	ErrStoryboardCriterionInvalid = errors.New("STORYBOARD_CRITERION_INVALID")
	// ErrStoryboardCriterionNotFound is returned when a criterion doesn't exist on the storyboard
	ErrStoryboardCriterionNotFound = errors.New("STORYBOARD_CRITERION_NOT_FOUND")
	// ErrStoryboardNoteInvalid is returned when a note has an unknown kind, no text, a text that is too long or is one too many
	ErrStoryboardNoteInvalid = errors.New("STORYBOARD_NOTE_INVALID")
	// ErrStoryboardNoteNotFound is returned when a note doesn't exist on the storyboard
	ErrStoryboardNoteNotFound = errors.New("STORYBOARD_NOTE_NOT_FOUND")
	// ErrStoryboardNoteForbidden is returned when someone other than its author or a facilitator removes a note
	ErrStoryboardNoteForbidden = errors.New("STORYBOARD_NOTE_FORBIDDEN")
	// ErrStoryboardDependencyInvalid is returned when a story would wait on itself, on a story of another storyboard,
	// on one that waits on it, or on one too many
	ErrStoryboardDependencyInvalid = errors.New("STORYBOARD_DEPENDENCY_INVALID")
)

// StoryboardLabel A label of a storyboard's palette, which stories are given
type StoryboardLabel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// StoryboardCriterion An acceptance criterion of a story, which is done or not yet
type StoryboardCriterion struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// NormalizeStoryboardLabel trims and validates the fields of a label
func NormalizeStoryboardLabel(name string, color string) (string, string, error) {
	name, color = strings.TrimSpace(name), strings.TrimSpace(color)
	if name == "" || utf8.RuneCountInString(name) > StoryboardLabelNameMaxLength || color == "" ||
		len(color) > StoryboardLabelColorMaxLength {
		return "", "", ErrStoryboardLabelInvalid
	}

	return name, color, nil
}

// NormalizeStoryboardCriterion trims and validates the text of an acceptance criterion
func NormalizeStoryboardCriterion(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > StoryboardCriterionMaxLength {
		return "", ErrStoryboardCriterionInvalid
	}

	return text, nil
}

// NormalizeStoryboardNote trims and validates the kind and text of a note
func NormalizeStoryboardNote(kind string, text string) (string, string, error) {
	text = strings.TrimSpace(text)
	if !IsStoryboardStoryNoteKind(kind) || text == "" || utf8.RuneCountInString(text) > StoryboardNoteMaxLength {
		return "", "", ErrStoryboardNoteInvalid
	}

	return kind, text, nil
}

// NormalizeStoryboardDueDate trims and validates a due date, which is empty for none
func NormalizeStoryboardDueDate(dueDate string) (string, error) {
	dueDate = strings.TrimSpace(dueDate)
	if dueDate != "" {
		if _, err := time.Parse(StoryboardDueDateLayout, dueDate); err != nil {
			return "", ErrStoryboardDueDateInvalid
		}
	}

	return dueDate, nil
}
