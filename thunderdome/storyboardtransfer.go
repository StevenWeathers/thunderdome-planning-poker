package thunderdome

import "errors"

// StoryboardNameMaxLength is the most characters the name of a duplicated storyboard can have
const StoryboardNameMaxLength = 256

// ErrStoryboardTransferInvalid is returned when stories can't be copied or moved as asked: none or too many are
// chosen, one isn't on the board it is taken from, the target goal and column don't match, or a move stays on its board
var ErrStoryboardTransferInvalid = errors.New("STORYBOARD_TRANSFER_INVALID")

// ErrStoryboardTransferLabelLimit is returned when the labels of the stories wouldn't fit the palette of the target
var ErrStoryboardTransferLabelLimit = errors.New("STORYBOARD_TRANSFER_LABEL_LIMIT")

// StoryboardTransferResult says how many stories a copy or move put on the target storyboard
type StoryboardTransferResult struct {
	Stories int `json:"stories"`
}

// StoryboardTransferTarget is a storyboard stories can be copied or moved to, with the places in it
type StoryboardTransferTarget struct {
	ID    string                    `json:"id"`
	Name  string                    `json:"name"`
	Goals []*StoryboardTransferGoal `json:"goals"`
}

// StoryboardTransferGoal is a goal of a target storyboard
type StoryboardTransferGoal struct {
	ID      string                      `json:"id"`
	Name    string                      `json:"name"`
	Columns []*StoryboardTransferColumn `json:"columns"`
}

// StoryboardTransferColumn is a column of a goal of a target storyboard
type StoryboardTransferColumn struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Activity is the name of the activity the column is in, empty when it is in none
	Activity string `json:"activity,omitempty"`
}

// StoryboardTransferTargetsLimit is the most storyboards offered to copy or move stories to
const StoryboardTransferTargetsLimit = 100
