package thunderdome

import (
	"errors"
	"slices"
)

// BoardLimitMax is the largest work in progress limit a board column can have
const BoardLimitMax = 999

// ErrBoardLimitInvalid is returned when a limit is for an unknown column or is not between 1 and BoardLimitMax
var ErrBoardLimitInvalid = errors.New("BOARD_LIMIT_INVALID")

// BoardColumns are the columns of a project's board, by the category of the statuses they hold
var BoardColumns = []string{"todo", "in_progress", "done"}

// BoardLimits are a project's work in progress limits by board column. A column without one has no limit. A limit
// is a warning on the board, it never stops a card from being moved.
type BoardLimits map[string]int

// Normalize checks the columns and limits
func (b BoardLimits) Normalize() error {
	for column, limit := range b {
		if !slices.Contains(BoardColumns, column) || limit < 1 || limit > BoardLimitMax {
			return ErrBoardLimitInvalid
		}
	}

	return nil
}
