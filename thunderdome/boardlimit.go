package thunderdome

import (
	"errors"
	"slices"

	"github.com/google/uuid"
)

// BoardLimitMax is the largest work in progress limit a board column can have
const BoardLimitMax = 999

// ErrBoardLimitInvalid is returned when a limit is for an unknown column or is not between 1 and BoardLimitMax
var ErrBoardLimitInvalid = errors.New("BOARD_LIMIT_INVALID")

// ErrBoardColumnModeInvalid is returned when a board's columns are to be by something other than category or status
var ErrBoardColumnModeInvalid = errors.New("BOARD_COLUMN_MODE_INVALID")

// BoardColumns are the columns of a project's board, by the category of the statuses they hold
var BoardColumns = []string{"todo", "in_progress", "done"}

// The ways a board can be divided into columns
const (
	// BoardColumnModeCategory has a column for each category of status, as most boards do
	BoardColumnModeCategory = "category"
	// BoardColumnModeStatus has a column for each status
	BoardColumnModeStatus = "status"
)

// BoardSettings are how a project's board is laid out
type BoardSettings struct {
	// ColumnMode is BoardColumnModeCategory or BoardColumnModeStatus
	ColumnMode string `json:"columnMode"`
}

// Normalize checks the column mode, which is by category when not given
func (b *BoardSettings) Normalize() error {
	if b.ColumnMode == "" {
		b.ColumnMode = BoardColumnModeCategory
	}
	if b.ColumnMode != BoardColumnModeCategory && b.ColumnMode != BoardColumnModeStatus {
		return ErrBoardColumnModeInvalid
	}

	return nil
}

// BoardLimits are a project's work in progress limits by board column. A column is named by its category (todo,
// in_progress or done) or, on a board with a column for each status, by the status's ID. A column without a limit has
// none. A limit is a warning on the board, it never stops a card from being moved.
type BoardLimits map[string]int

// IsStatusColumn tells whether a limit's column is a status, rather than a category
func IsStatusColumn(column string) bool {
	return uuid.Validate(column) == nil
}

// Normalize checks the columns and limits, though not that a status is one the project offers
func (b BoardLimits) Normalize() error {
	for column, limit := range b {
		if !slices.Contains(BoardColumns, column) && !IsStatusColumn(column) || limit < 1 || limit > BoardLimitMax {
			return ErrBoardLimitInvalid
		}
	}

	return nil
}
