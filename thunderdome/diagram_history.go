package thunderdome

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DiagramHistoryMax is the most entries of history kept for a diagram, the oldest being dropped
	DiagramHistoryMax = 100
	// DiagramHistoryQuiet and DiagramHistorySpan are how close together one person's changes are kept as one entry:
	// after a pause, or once an entry covers this long, the next change starts another
	DiagramHistoryQuiet = 5 * time.Minute
	DiagramHistorySpan  = 30 * time.Minute

	// DiagramDescriptionMaxLength is the longest a diagram's description is, in characters
	DiagramDescriptionMaxLength = 2000
	// DiagramLabelNameMaxLength is the longest name of a diagram label, in characters
	DiagramLabelNameMaxLength = 50
	// DiagramLabelsMax is the most labels a project has for its diagrams, and DiagramLabelsPerDiagram the most one has
	DiagramLabelsMax        = 100
	DiagramLabelsPerDiagram = 20
)

// The kinds of entry in a diagram's history
const (
	DiagramHistoryCreated  = "created"
	DiagramHistoryEdited   = "edited"
	DiagramHistoryRestored = "restored"
	// DiagramHistoryBaseline is the drawing as it was before history of it was kept
	DiagramHistoryBaseline = "baseline"
)

var (
	ErrDiagramHistoryNotFound   = errors.New("DIAGRAM_HISTORY_NOT_FOUND")
	ErrDiagramLabelNotFound     = errors.New("DIAGRAM_LABEL_NOT_FOUND")
	ErrDiagramLabelExists       = errors.New("DIAGRAM_LABEL_EXISTS")
	ErrDiagramTargetInvalid     = errors.New("DIAGRAM_TARGET_INVALID")
	ErrDiagramLabelLimitReached = errors.New("DIAGRAM_LABEL_LIMIT_REACHED")
)

// DiagramChanges counts what differs between two drawings, shapes and connectors together
type DiagramChanges struct {
	Added   int `json:"added"`
	Removed int `json:"removed"`
	// Changed is what says or connects something else, Moved only where or how large it is
	Changed int  `json:"changed"`
	Moved   int  `json:"moved"`
	Renamed bool `json:"renamed"`
	// Canvas is whether how the canvas looks changed
	Canvas bool `json:"canvas,omitempty"`
}

// DiagramHistoryEntry is one person's changes made close together
type DiagramHistoryEntry struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind" enums:"created,edited,restored,baseline"`
	CreatedBy string         `json:"createdBy"`
	StartedAt time.Time      `json:"startedAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	Changes   DiagramChanges `json:"changes"`
	// Name and Data are the diagram as the entry left it, only sent with a single entry
	Name string       `json:"name"`
	Data *DiagramData `json:"data,omitempty"`
}

// DiagramLabel groups a project's diagrams
type DiagramLabel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// NormalizeDiagramLabel trims a label and confirms it has a name that fits and a color there is
func NormalizeDiagramLabel(name string, color string) (string, string, error) {
	name = strings.TrimSpace(name)
	if color == "" {
		color = ProjectLabelDefaultColor
	}
	if name == "" || utf8.RuneCountInString(name) > DiagramLabelNameMaxLength ||
		!slices.Contains(ProjectLabelColors, color) {
		return "", "", ErrDiagramInvalid
	}

	return name, color, nil
}

// same is whether two values are written the same, which takes a list left empty as one left out
func sameDiagramValue(a any, b any) bool {
	first, firstErr := json.Marshal(a)
	second, secondErr := json.Marshal(b)

	return firstErr == nil && secondErr == nil && bytes.Equal(first, second)
}

// CompareDiagrams counts what differs from one drawing to another
func CompareDiagrams(beforeName string, before DiagramData, afterName string, after DiagramData) DiagramChanges {
	changes := DiagramChanges{Renamed: beforeName != afterName, Canvas: before.Background != after.Background ||
		before.Grid != after.Grid || before.GridColor != after.GridColor}

	nodes := make(map[string]DiagramNode, len(before.Nodes))
	for _, n := range before.Nodes {
		nodes[n.ID] = n
	}
	for _, n := range after.Nodes {
		old, ok := nodes[n.ID]
		if !ok {
			changes.Added++
			continue
		}
		delete(nodes, n.ID)
		if sameDiagramValue(old, n) {
			continue
		}
		old.X, old.Y, old.W, old.H = n.X, n.Y, n.W, n.H
		if sameDiagramValue(old, n) {
			changes.Moved++
		} else {
			changes.Changed++
		}
	}

	edges := make(map[string]DiagramEdge, len(before.Edges))
	for _, e := range before.Edges {
		edges[e.ID] = e
	}
	for _, e := range after.Edges {
		old, ok := edges[e.ID]
		if !ok {
			changes.Added++
			continue
		}
		delete(edges, e.ID)
		if sameDiagramValue(old, e) {
			continue
		}
		old.Points = e.Points
		if sameDiagramValue(old, e) {
			changes.Moved++
		} else {
			changes.Changed++
		}
	}
	changes.Removed = len(nodes) + len(edges)

	return changes
}

// DiagramLocation is the project a diagram is in now
type DiagramLocation struct {
	ProjectID string `json:"projectId,omitempty"`
	TeamID    string `json:"teamId,omitempty"`
	// DepartmentID and OrganizationID are the owner's, or those above a team
	DepartmentID   string `json:"departmentId,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
}

// Unlink removes the links of the shapes, which name things of the project the drawing is in, giving how many
func (d *DiagramData) Unlink() int {
	removed := 0
	for i := range d.Nodes {
		if d.Nodes[i].Link != nil {
			d.Nodes[i].Link = nil
			removed++
		}
	}

	return removed
}
