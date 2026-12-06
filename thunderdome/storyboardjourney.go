package thunderdome

import "errors"

// Rows of a storyboard's journey, from the top down
const (
	StoryboardJourneyRowActivity    = "activity"
	StoryboardJourneyRowStep        = "step"
	StoryboardJourneyRowEmotion     = "emotion"
	StoryboardJourneyRowPainPoint   = "pain_point"
	StoryboardJourneyRowOpportunity = "opportunity"
)

// StoryboardJourneyRows are the rows of a journey in the order they are shown
var StoryboardJourneyRows = []string{
	StoryboardJourneyRowActivity,
	StoryboardJourneyRowStep,
	StoryboardJourneyRowEmotion,
	StoryboardJourneyRowPainPoint,
	StoryboardJourneyRowOpportunity,
}

// StoryboardJourneyTextMaxLength is the most characters the text of a journey cell can have
const StoryboardJourneyTextMaxLength = 500

// Lowest and highest emotion of a journey cell, from unhappy to happy
const (
	StoryboardJourneyEmotionMin = 1
	StoryboardJourneyEmotionMax = 5
)

// ErrStoryboardJourneyCellInvalid is returned when a journey cell isn't a row of a column of the storyboard, or
// has text, an emotion or a persona that isn't allowed
var ErrStoryboardJourneyCellInvalid = errors.New("STORYBOARD_JOURNEY_CELL_INVALID")

// StoryboardJourneyCell is what is written about a column in one row of the journey
type StoryboardJourneyCell struct {
	ColumnID string `json:"columnId"`
	Row      string `json:"row"`
	Text     string `json:"text"`
	// Emotion is 1 to 5, or zero when none is set
	Emotion   int    `json:"emotion"`
	PersonaID string `json:"personaId,omitempty"`
}

// StoryboardJourney is the journey rows of a storyboard
type StoryboardJourney struct {
	Enabled bool                     `json:"enabled"`
	Cells   []*StoryboardJourneyCell `json:"cells"`
}

// NewStoryboardJourney is a journey that is off and empty
func NewStoryboardJourney() *StoryboardJourney {
	return &StoryboardJourney{Cells: make([]*StoryboardJourneyCell, 0)}
}

// IsStoryboardJourneyRow reports whether the row is one of the journey's
func IsStoryboardJourneyRow(row string) bool {
	for _, r := range StoryboardJourneyRows {
		if r == row {
			return true
		}
	}

	return false
}
