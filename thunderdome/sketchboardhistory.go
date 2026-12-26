package thunderdome

import (
	"errors"
	"time"
)

const (
	// SketchboardHistoryMax is the most entries of history kept for a sketchboard, the oldest being dropped
	SketchboardHistoryMax = 100
	// SketchboardHistoryQuiet and SketchboardHistorySpan are how close together one person's changes are kept as one
	// entry: after a pause, or once an entry covers this long, the next change starts another
	SketchboardHistoryQuiet = 5 * time.Minute
	SketchboardHistorySpan  = 30 * time.Minute
	// SketchboardVersionsMax is the most versions of a sketchboard that can be published
	SketchboardVersionsMax = 100
	// SketchboardNoteMaxLength is the longest note of a version, in characters
	SketchboardNoteMaxLength = 500
)

// The kinds of entry in a sketchboard's history
const (
	SketchboardHistoryCreated  = "created"
	SketchboardHistoryEdited   = "edited"
	SketchboardHistoryRestored = "restored"
)

var (
	ErrSketchboardHistoryNotFound = errors.New("SKETCHBOARD_HISTORY_NOT_FOUND")
	ErrSketchboardVersionNotFound = errors.New("SKETCHBOARD_VERSION_NOT_FOUND")
	ErrSketchboardVersionsReached = errors.New("SKETCHBOARD_VERSION_LIMIT_REACHED")
	// ErrSketchboardChanged is returned when what is to be published isn't what is saved any more
	ErrSketchboardChanged = errors.New("SKETCHBOARD_CHANGED")
)

// SketchboardChanges counts what an entry of history did
type SketchboardChanges struct {
	Added   int `json:"added"`
	Removed int `json:"removed"`
	// Changed is what looks or says something else, Moved only where, how large or how stacked it is
	Changed    int  `json:"changed"`
	Moved      int  `json:"moved"`
	Background bool `json:"background"`
}

// SketchboardHistoryEntry is one person's changes made close together
type SketchboardHistoryEntry struct {
	ID        string             `json:"id"`
	Kind      string             `json:"kind" enums:"created,edited,restored"`
	CreatedBy string             `json:"createdBy"`
	StartedAt time.Time          `json:"startedAt"`
	UpdatedAt time.Time          `json:"updatedAt"`
	Changes   SketchboardChanges `json:"changes"`
	// Content is the board as the entry left it, only sent with a single entry
	Content *SketchboardContent `json:"content,omitempty"`
}

// SketchboardVersion is a published copy of a sketchboard, which never changes
type SketchboardVersion struct {
	Version   int       `json:"version"`
	Name      string    `json:"name"`
	Note      string    `json:"note"`
	CreatedBy string    `json:"createdBy"`
	CreatedAt time.Time `json:"createdAt"`
	// ApprovalStatus is where its sign off stands, left out when no one was asked
	ApprovalStatus string `json:"approvalStatus,omitempty"`
	// Content is only sent with a single version
	Content *SketchboardContent `json:"content,omitempty"`
}

// SketchboardRestored is what going back to an earlier state did to a board
type SketchboardRestored struct {
	// Revision is the board's after it, left as it was when nothing differed
	Revision int
	Change   SketchboardChange
	// Background is the color the canvas now has, nil when it didn't change
	Background *string
}
