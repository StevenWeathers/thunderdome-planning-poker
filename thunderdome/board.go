package thunderdome

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	// BoardNameMaxLength is the longest board name
	BoardNameMaxLength = 100
	// BoardFiltersMaxLength is the most bytes the filters of a board can take
	BoardFiltersMaxLength = 4096
	// BoardsMax is the most boards a project can have
	BoardsMax = 50
)

// BoardFilterNames are the filters a board can have, named as the work item list's query is
var BoardFilterNames = []string{"typeId", "priorityId", "assigneeId", "reporterId", "label", "releaseId", "flagged", "techDebt"}

var (
	// ErrBoardNotFound is returned when the project has no such board
	ErrBoardNotFound = errors.New("BOARD_NOT_FOUND")
	// ErrBoardExists is returned when the project already has a board of that name
	ErrBoardExists = errors.New("BOARD_EXISTS")
	// ErrBoardInvalid is returned when a board's name or filters are missing, too long or not usable, or its team
	// isn't one of the project's
	ErrBoardInvalid = errors.New("BOARD_INVALID")
	// ErrBoardDefault is returned when deleting the default board, another has to be made the default first
	ErrBoardDefault = errors.New("BOARD_DEFAULT")
	// ErrBoardLimitReached is returned when the project already has BoardsMax boards
	ErrBoardLimitReached = errors.New("BOARD_LIMIT_REACHED")
)

// Board is one of a project's boards. Its settings are those of BoardSettings and its limits those of BoardLimits.
type Board struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Name      string `json:"name"`
	// IsDefault is whether it is the board the project opens, and the one the board-settings and board-limits
	// endpoints read and write
	IsDefault bool `json:"isDefault"`
	// TeamID is the project's team the board is for, it shows that team's running sprint. Nil for a board of the whole
	// project.
	TeamID   *string `json:"teamId"`
	TeamName string  `json:"teamName"`
	// Filters narrow what the board shows, by the names in BoardFilterNames. Nil for none.
	Filters           json.RawMessage `json:"filters" swaggertype:"object"`
	ColumnMode        string          `json:"columnMode"`
	HideDoneAfterDays int             `json:"hideDoneAfterDays"`
	BlockFullColumns  bool            `json:"blockFullColumns"`
	CreatedAt         time.Time       `json:"createdAt"`
	UpdatedAt         time.Time       `json:"updatedAt"`
}

// BoardInput holds the values a board is created or updated with
type BoardInput struct {
	Name string
	// TeamID is a team of the project, empty for none
	TeamID string
	// Filters is a JSON object, empty for none
	Filters json.RawMessage
}

// Normalize tidies and validates the values that don't depend on the database
func (b *BoardInput) Normalize() error {
	b.Name = strings.Join(strings.Fields(strings.ToValidUTF8(b.Name, "")), " ")
	if b.Name == "" || utf8.RuneCountInString(b.Name) > BoardNameMaxLength {
		return ErrBoardInvalid
	}
	if b.TeamID != "" && uuid.Validate(b.TeamID) != nil {
		return ErrBoardInvalid
	}

	b.Filters = bytes.TrimSpace(b.Filters)
	if string(b.Filters) == "null" {
		b.Filters = nil
	}
	if len(b.Filters) > 0 {
		var object map[string]string
		if len(b.Filters) > BoardFiltersMaxLength || json.Unmarshal(b.Filters, &object) != nil || object == nil {
			return ErrBoardInvalid
		}
		for name, value := range object {
			if !slices.Contains(BoardFilterNames, name) || strings.TrimSpace(value) == "" || len(value) > 255 {
				return ErrBoardInvalid
			}
		}
		if len(object) == 0 {
			b.Filters = nil
		}
	}

	return nil
}
