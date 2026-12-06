package thunderdome

import "errors"

// StoryboardPokerMaxStories is the most stories one request sends from a storyboard to a Poker Planning game
const StoryboardPokerMaxStories = GameMaxItems

// StoryboardPokerNameMaxLength is the most characters the name of a game made from a storyboard can have
const StoryboardPokerNameMaxLength = 256

// ErrStoryboardPokerStoriesInvalid is returned when stories to send to a game aren't all stories of the storyboard
// that everyone can read
var ErrStoryboardPokerStoriesInvalid = errors.New("STORYBOARD_POKER_STORIES_INVALID")

// ErrStoryboardPokerGameInvalid is returned when the game to send stories to isn't one the person facilitates
var ErrStoryboardPokerGameInvalid = errors.New("STORYBOARD_POKER_GAME_INVALID")

// StoryboardPokerResult is what sending stories to a Poker Planning game did
type StoryboardPokerResult struct {
	GameID string `json:"gameId"`
	Name   string `json:"name"`
	// Added is how many stories the game gained, those it already had from the storyboard are not added again
	Added int `json:"added"`
}
