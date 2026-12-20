package thunderdome

import "errors"

// MaxStandupTimerSeconds is the longest a person's turn may be timed for
const MaxStandupTimerSeconds = 3600

var (
	// ErrStandupNotFound is when the team has no stand-up running
	ErrStandupNotFound = errors.New("STANDUP_NOT_FOUND")
	// ErrStandupInvalid is when a stand-up names people who don't check in with the team, or a turn it doesn't have
	ErrStandupInvalid = errors.New("STANDUP_INVALID")
)

// Standup is the guided stand-up a team is stepping through
type Standup struct {
	// Date is the day of the check-ins, YYYY-MM-DD
	Date string `json:"date"`
	// UserIDs are the people in the order of their turns
	UserIDs []string `json:"userIds"`
	// Position is whose turn it is, one past the last person being the parking lot
	Position int `json:"position"`
	// TimerSeconds is how long each turn is meant to take, zero when turns aren't timed
	TimerSeconds int `json:"timerSeconds"`
	// ElapsedSeconds is how long the turn had been going when this was read, so that clocks needn't agree
	ElapsedSeconds int `json:"elapsedSeconds"`
}
