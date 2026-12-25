package thunderdome

import (
	"errors"
	"time"
)

// DiagramShareTokenLength is the length of the token of a diagram's public link
const DiagramShareTokenLength = 43

// ErrDiagramUnpublished is returned for making a public link of a diagram with no published version to show
var ErrDiagramUnpublished = errors.New("DIAGRAM_UNPUBLISHED")

// DiagramShare is a diagram's public link
type DiagramShare struct {
	// Token is empty when the diagram has no public link
	Token string
	// Version is the published version the link shows, 0 for the newest one
	Version int
	// Lock is set while an admin has locked public sharing of the diagram
	Lock *ShareLock
}

// SharedDiagram is what anyone with a diagram's public link reads of it: the drawing of a published version, with
// nothing of who made it or what its shapes are tied to
type SharedDiagram struct {
	Name        string      `json:"name"`
	Version     int         `json:"version"`
	PublishedAt time.Time   `json:"publishedAt"`
	Data        DiagramData `json:"data"`
	// ProjectID says where the drawing's images are, which readers aren't told
	ProjectID string `json:"-"`
}
