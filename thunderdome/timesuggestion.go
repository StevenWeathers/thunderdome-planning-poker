package thunderdome

import (
	"errors"
	"strings"
	"time"
)

const (
	// TimeSourcePoker marks time suggested from a Planning Poker game linked to the project
	TimeSourcePoker = "POKER"
	// TimeSourceRetro marks time suggested from a retro linked to the project
	TimeSourceRetro = "RETRO"
	// TimeSourceStoryboard marks time suggested from a storyboard linked to the project
	TimeSourceStoryboard = "STORYBOARD"

	// TimeSuggestionDays is how far back a finished game, retro or storyboard is still suggested. Older time is
	// logged by hand.
	TimeSuggestionDays = 14
	// TimeSuggestionMaxMinutes caps the minutes suggested, as a game left open overnight isn't a day of work
	TimeSuggestionMaxMinutes = 480
)

// ErrTimeSuggestionNotFound is returned when the person has no such suggestion: it isn't theirs, it is older than
// TimeSuggestionDays, or they already confirmed or dismissed it
var ErrTimeSuggestionNotFound = errors.New("TIME_SUGGESTION_NOT_FOUND")

// TimeSuggestion is time a person may have spent, worked out from a game, retro or storyboard of the project. Nothing
// is logged until they confirm it.
type TimeSuggestion struct {
	SourceType string `json:"sourceType"`
	SourceID   string `json:"sourceId"`
	// Name is what the game, retro or storyboard is called
	Name string `json:"name"`
	// CategoryID is the category that fits it best, empty when the project has none that does
	CategoryID string `json:"categoryId"`
	// Minutes is nil when it can't be worked out, and then the person has to say
	Minutes   *int      `json:"minutes"`
	StartedAt time.Time `json:"startedAt"`
	EndedAt   time.Time `json:"endedAt"`
	// CeremonyID and OccurrenceDate name the scheduled ceremony it was held in, when there is one. Confirming it
	// answers that occurrence too, so the time is logged once.
	CeremonyID     string `json:"ceremonyId"`
	CeremonyTitle  string `json:"ceremonyTitle"`
	OccurrenceDate string `json:"occurrenceDate"`
}

// Span is when the time was spent, as far as it is known: the minutes before it ended, or the moment it ended
func (s *TimeSuggestion) Span() (time.Time, time.Time) {
	if s.Minutes == nil {
		return s.EndedAt, s.EndedAt
	}

	return s.EndedAt.Add(-time.Duration(*s.Minutes) * time.Minute), s.EndedAt
}

// IsTimeSource says whether the type is one of the sources of suggestions
func IsTimeSource(sourceType string) bool {
	switch sourceType {
	case TimeSourcePoker, TimeSourceRetro, TimeSourceStoryboard:
		return true
	}

	return false
}

// SuggestedMinutes is the length of the span in whole minutes, at least one and at most TimeSuggestionMaxMinutes.
// It is nil when the span is empty or backwards, as there is nothing to suggest.
func SuggestedMinutes(span time.Duration) *int {
	if span <= 0 {
		return nil
	}
	minutes := min(max(int((span+time.Minute/2)/time.Minute), 1), TimeSuggestionMaxMinutes)

	return &minutes
}

// SuggestedCategoryID picks the category named for the source, such as Planning for a game, ignoring case, or
// returns an empty ID. Archived categories are not offered.
func SuggestedCategoryID(categories []*TimeCategory, sourceType string) string {
	name := map[string]string{
		TimeSourcePoker:      "planning",
		TimeSourceRetro:      "retrospective",
		TimeSourceStoryboard: "refinement",
	}[sourceType]
	for _, category := range categories {
		if !category.Archived && strings.EqualFold(category.Name, name) {
			return category.ID
		}
	}

	return ""
}

// TimeSuggestionConfirmation is what a person says about a suggestion when they confirm it
type TimeSuggestionConfirmation struct {
	CategoryID  string
	Minutes     int
	Description string
}
