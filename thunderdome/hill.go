package thunderdome

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// HillEnd is the far end of a hill, where done work sits
	HillEnd = 100
	// MaxHillNoteLength is the most characters the note of a move can have
	MaxHillNoteLength = 500
)

var (
	// ErrHillChartsOff is returned when a dot is moved in a project without hill charts
	ErrHillChartsOff = errors.New("HILL_CHARTS_OFF")
	// ErrItemNotOnHill is returned for an item that has no dot, one that isn't a standard item
	ErrItemNotOnHill = errors.New("ITEM_NOT_ON_HILL")
	// ErrItemDone is returned when a done item is moved, which stays at the far end
	ErrItemDone = errors.New("ITEM_DONE")
	// ErrHillMoveInvalid is returned for a position off the hill or a note that is too long
	ErrHillMoveInvalid = errors.New("HILL_MOVE_INVALID")
)

// HillMoveInput is where an item's dot is moved to
type HillMoveInput struct {
	// Position runs from 0, where nothing is figured out, over the top at 50 to 100, done
	Position *int   `json:"position"`
	Note     string `json:"note"`
} //	@name	thunderdome.HillMoveInput

// Normalize tidies the note and checks the move
func (m *HillMoveInput) Normalize() error {
	m.Note = strings.TrimSpace(m.Note)
	if m.Position == nil || *m.Position < 0 || *m.Position > HillEnd ||
		utf8.RuneCountInString(m.Note) > MaxHillNoteLength {
		return ErrHillMoveInvalid
	}

	return nil
}

// HillMove is one move of an item's dot
type HillMove struct {
	ID       string `json:"id"`
	Position int    `json:"position"`
	Note     string `json:"note"`
	// UserName is who moved it, empty once they are gone
	UserName  string    `json:"userName"`
	CreatedAt time.Time `json:"createdAt"`
} //	@name	thunderdome.HillMove
