package thunderdome

import (
	"errors"
	"slices"
	"strconv"

	"github.com/google/uuid"
)

// BoardLimitMax is the largest work in progress limit a board column can have
const BoardLimitMax = 999

// ErrBoardLimitInvalid is returned when a limit is for an unknown column or is not between 1 and BoardLimitMax
var ErrBoardLimitInvalid = errors.New("BOARD_LIMIT_INVALID")

// ErrBoardColumnFull is returned when a card would go over the limit of a column whose board doesn't let it
var ErrBoardColumnFull = errors.New("BOARD_COLUMN_FULL")

// BoardColumnFullError is ErrBoardColumnFull with the board that refuses the card and the limit of the column
type BoardColumnFullError struct {
	Board string
	Limit int
}

// Error is BOARD_COLUMN_FULL:limit:board, for the person to be told which board it is
func (e *BoardColumnFullError) Error() string {
	return ErrBoardColumnFull.Error() + ":" + strconv.Itoa(e.Limit) + ":" + e.Board
}

// Is makes the error match ErrBoardColumnFull
func (e *BoardColumnFullError) Is(target error) bool {
	return target == ErrBoardColumnFull
}

// ErrBoardColumnModeInvalid is returned when a board's columns are to be by something other than category or status
var ErrBoardColumnModeInvalid = errors.New("BOARD_COLUMN_MODE_INVALID")

// How long done work stays on a board
const (
	// BoardHideDoneDefaultDays is how long for a project that never set it
	BoardHideDoneDefaultDays = 14
	// BoardHideDoneMaxDays is the longest it can be set to
	BoardHideDoneMaxDays = 365
)

// ErrBoardHideDoneInvalid is returned when the days done work stays on a board are not 0 to BoardHideDoneMaxDays
var ErrBoardHideDoneInvalid = errors.New("BOARD_HIDE_DONE_INVALID")

// BoardBacklogStatusMax is the most statuses a project can keep in its backlog
const BoardBacklogStatusMax = 100

// ErrBoardBacklogStatusInvalid is returned when a backlog status isn't a To do status the project offers, or when none
// would be left for work that is ready to start
var ErrBoardBacklogStatusInvalid = errors.New("BOARD_BACKLOG_STATUS_INVALID")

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
	// HideDoneAfterDays is how many days a done card stays on the board, 0 for always. Cards of a running sprint stay
	// until it is completed, and those of a completed sprint are always hidden. Nil leaves it as it is when saving.
	HideDoneAfterDays *int `json:"hideDoneAfterDays,omitempty"`
	// BacklogStatusIDs are the To do statuses of work not yet committed to, which the board leaves out unless it is in
	// the sprint shown. Nil leaves them as they are when saving, empty has none.
	BacklogStatusIDs []string `json:"backlogStatusIds,omitzero"`
	// BlockFullColumns is whether a card can't be moved into a column that is at its limit. The limits are those of
	// the columns of ColumnMode. Nil leaves it as it is when saving.
	BlockFullColumns *bool `json:"blockFullColumns,omitempty"`
}

// Normalize checks the settings, the column mode being by category when not given
func (b *BoardSettings) Normalize() error {
	if b.ColumnMode == "" {
		b.ColumnMode = BoardColumnModeCategory
	}
	if b.ColumnMode != BoardColumnModeCategory && b.ColumnMode != BoardColumnModeStatus {
		return ErrBoardColumnModeInvalid
	}
	if days := b.HideDoneAfterDays; days != nil && (*days < 0 || *days > BoardHideDoneMaxDays) {
		return ErrBoardHideDoneInvalid
	}
	if len(b.BacklogStatusIDs) > BoardBacklogStatusMax {
		return ErrBoardBacklogStatusInvalid
	}
	for _, id := range b.BacklogStatusIDs {
		if uuid.Validate(id) != nil {
			return ErrBoardBacklogStatusInvalid
		}
	}
	slices.Sort(b.BacklogStatusIDs)
	b.BacklogStatusIDs = slices.Compact(b.BacklogStatusIDs)

	return nil
}

// BoardLimits are a project's work in progress limits by board column. A column is named by its category (todo,
// in_progress or done) or, on a board with a column for each status, by the status's ID. A column without a limit has
// none. A limit is a warning on the board, and stops cards from being moved only with BoardSettings.BlockFullColumns.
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
