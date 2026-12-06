package thunderdome

import (
	"errors"
	"slices"
	"time"
)

// Limits and states of a storyboard workshop
const (
	// StoryboardTimerMinSeconds and StoryboardTimerMaxSeconds bound a workshop countdown
	StoryboardTimerMinSeconds = 10
	StoryboardTimerMaxSeconds = 4 * 60 * 60
	// StoryboardDotsMin and StoryboardDotsMax bound the dots each person has in a round of dot voting
	StoryboardDotsMin     = 1
	StoryboardDotsMax     = 20
	StoryboardDotsDefault = 5

	// the states of a round of dot voting
	StoryboardDotStateOff      = "off"
	StoryboardDotStateVoting   = "voting"
	StoryboardDotStateRevealed = "revealed"
)

var (
	// ErrStoryboardTimerInvalid is returned when a countdown is too short or too long
	ErrStoryboardTimerInvalid = errors.New("STORYBOARD_TIMER_INVALID")
	// ErrStoryboardDotsInvalid is returned when a round of dot voting gives an invalid number of dots
	ErrStoryboardDotsInvalid = errors.New("STORYBOARD_DOTS_INVALID")
	// ErrStoryboardDotVotingClosed is returned when a dot is cast or taken back while voting isn't open
	ErrStoryboardDotVotingClosed = errors.New("STORYBOARD_DOT_VOTING_CLOSED")
	// ErrStoryboardNoDotsLeft is returned when someone has used all their dots
	ErrStoryboardNoDotsLeft = errors.New("STORYBOARD_NO_DOTS_LEFT")
	// ErrStoryboardEditingPaused is returned when the facilitator has paused editing
	ErrStoryboardEditingPaused = errors.New("STORYBOARD_EDITING_PAUSED")
)

// StoryboardWorkshop is the state of a storyboard workshop, which the facilitator controls for everyone
type StoryboardWorkshop struct {
	// TimerEndsAt is when the countdown ends, nil while there is none
	TimerEndsAt *time.Time `json:"timerEndsAt"`
	// TimerSeconds is how long the countdown was set for
	TimerSeconds int `json:"timerSeconds"`
	// ServerTime lets a browser with a wrong clock count down to the same moment
	ServerTime time.Time `json:"serverTime"`
	// EditingPaused stops everyone but the facilitators changing the board
	EditingPaused bool `json:"editingPaused"`
	// Brainstorm hides the stories people add from everyone else until they are revealed
	Brainstorm bool `json:"brainstorm"`
	// HiddenCount is how many stories are still hidden
	HiddenCount int `json:"hiddenCount"`
	// DotState is off, voting or revealed
	DotState    string `json:"dotState"`
	DotsPerUser int    `json:"dotsPerUser"`
	// MyDots is how many dots the viewer has put on each story
	MyDots map[string]int `json:"myDots"`
	// Counts is how many dots each story got, only once they are revealed
	Counts map[string]int `json:"counts"`
}

// NewStoryboardWorkshop is the state of a storyboard that nobody has started a workshop in
func NewStoryboardWorkshop() *StoryboardWorkshop {
	return &StoryboardWorkshop{
		ServerTime:  time.Now().UTC(),
		DotState:    StoryboardDotStateOff,
		DotsPerUser: StoryboardDotsDefault,
		MyDots:      make(map[string]int),
		Counts:      make(map[string]int),
	}
}

// IsStoryboardDotState reports whether state is a known state of dot voting
func IsStoryboardDotState(state string) bool {
	return slices.Contains([]string{StoryboardDotStateOff, StoryboardDotStateVoting, StoryboardDotStateRevealed}, state)
}

// ValidStoryboardTimerSeconds reports whether a countdown can be set to the number of seconds
func ValidStoryboardTimerSeconds(seconds int) bool {
	return seconds >= StoryboardTimerMinSeconds && seconds <= StoryboardTimerMaxSeconds
}

// ValidStoryboardDots reports whether a round of dot voting can give each person the number of dots
func ValidStoryboardDots(dots int) bool {
	return dots >= StoryboardDotsMin && dots <= StoryboardDotsMax
}

// MaskHiddenStories blanks what the viewer may not see of the stories that are hidden from them, which are those
// added during a brainstorm by someone else. The story stays, so the board shows that a card is there.
func (b *Storyboard) MaskHiddenStories(viewerID string) {
	for _, goal := range b.Goals {
		for _, column := range goal.Columns {
			for _, story := range column.Stories {
				story.MaskFor(viewerID)
			}
		}
	}
}

// MaskFor blanks the story if it is hidden from the viewer
func (s *StoryboardStory) MaskFor(viewerID string) {
	if !s.Hidden || (s.AuthorID != nil && *s.AuthorID == viewerID) {
		return
	}

	s.Masked = true
	s.AuthorID = nil
	s.Name = ""
	s.Content = ""
	s.Points = ""
	s.Link = ""
	s.Comments = make([]*StoryComment, 0)
	s.Notes = make([]*StoryboardStoryNote, 0)
	s.AssigneeID = nil
	s.DueDate = nil
	s.LabelIDs = make([]string, 0)
	s.Criteria = make([]*StoryboardCriterion, 0)
	s.DependsOn = make([]string, 0)
	s.AttachmentCount = 0
}
