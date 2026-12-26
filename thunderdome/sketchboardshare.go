package thunderdome

import (
	"errors"
	"time"
)

// SketchboardShareTokenLength is the length of the token of a sketchboard's public link
const SketchboardShareTokenLength = 43

// ErrSketchboardUnpublished is returned for making a public link of a board with no published version to show
var ErrSketchboardUnpublished = errors.New("SKETCHBOARD_UNPUBLISHED")

// SketchboardShare is a sketchboard's public link
type SketchboardShare struct {
	// Token is empty when the board has no public link
	Token string
	// Version is the published version the link shows, 0 for the newest one
	Version int
	// Lock is set while an admin has locked public sharing of the board
	Lock *ShareLock
}

// SharedSketchboard is what anyone with a board's public link reads of it: a published version, with nothing of who
// made it or what of the app its elements link to
type SharedSketchboard struct {
	Name        string              `json:"name"`
	Version     int                 `json:"version"`
	PublishedAt time.Time           `json:"publishedAt"`
	Content     *SketchboardContent `json:"content"`
	// Scope says where the board's pictures are, which readers aren't told
	Scope SketchboardScope `json:"-"`
}
