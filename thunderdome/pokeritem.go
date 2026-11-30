package thunderdome

import "errors"

// GameMaxItems is the most work items one request brings into a Poker Planning game
const GameMaxItems = 100

// ErrGameItemInvalid is returned when a work item to bring into a game is missing, archived or out of the user's reach
var ErrGameItemInvalid = errors.New("GAME_ITEM_INVALID")

// NonEstimates are the points a story can be given that say nothing about the size of the work
var NonEstimates = []string{"", "?", "☕️", "☕"}
