package thunderdome

import (
	"errors"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DiagramNameMaxLength is the longest name of a diagram, in characters
	DiagramNameMaxLength = 200
	// DiagramTextMaxLength is the longest label of a shape or connector, and note of a version, in characters
	DiagramTextMaxLength = 500
	// DiagramMaxNodes and DiagramMaxEdges are the most shapes and connectors a diagram holds
	DiagramMaxNodes = 500
	DiagramMaxEdges = 1000
	// DiagramsMax is the most diagrams a project holds
	DiagramsMax = 200
	// DiagramVersionsMax is the most versions of a diagram that can be published
	DiagramVersionsMax = 100
	// DiagramMinFontSize and DiagramMaxFontSize bound the size of a label
	DiagramMinFontSize = 8
	DiagramMaxFontSize = 72
	// diagramMaxCoordinate keeps shapes on a canvas that can still be drawn
	diagramMaxCoordinate = 100000
)

var (
	ErrDiagramNotFound        = errors.New("DIAGRAM_NOT_FOUND")
	ErrDiagramVersionNotFound = errors.New("DIAGRAM_VERSION_NOT_FOUND")
	ErrDiagramInvalid         = errors.New("DIAGRAM_INVALID")
	// ErrDiagramChanged is returned when a diagram was saved by someone else since it was read
	ErrDiagramChanged         = errors.New("DIAGRAM_CHANGED")
	ErrDiagramLimitReached    = errors.New("DIAGRAM_LIMIT_REACHED")
	ErrDiagramVersionsReached = errors.New("DIAGRAM_VERSION_LIMIT_REACHED")
)

var (
	diagramNodeTypes = []string{
		"rectangle", "rounded", "ellipse", "diamond", "text", "note", "group",
		"database", "cache", "queue", "storage", "server", "container", "function",
		"gateway", "loadbalancer", "firewall", "cloud", "browser", "mobile", "user", "document",
	}
	diagramColors = []string{
		"default", "gray", "red", "orange", "yellow", "green", "teal", "blue", "indigo", "purple", "pink",
	}
	diagramRoutes = []string{"straight", "elbow"}
	diagramArrows = []string{"none", "end", "both"}
)

// DiagramNode is a shape on a diagram
type DiagramNode struct {
	ID    string  `json:"id"`
	Type  string  `json:"type"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	Text  string  `json:"text"`
	Color string  `json:"color"`
	// FontSize and TextColor are left out for the usual size and color
	FontSize  int    `json:"fontSize,omitempty"`
	TextColor string `json:"textColor,omitempty"`
}

// DiagramEdge is a connector between two shapes
type DiagramEdge struct {
	ID     string `json:"id"`
	From   string `json:"from"`
	To     string `json:"to"`
	Text   string `json:"text"`
	Route  string `json:"route"`
	Arrows string `json:"arrows"`
	Dashed bool   `json:"dashed"`
	// Color, FontSize and TextColor are left out for the usual size and colors
	Color     string `json:"color,omitempty"`
	FontSize  int    `json:"fontSize,omitempty"`
	TextColor string `json:"textColor,omitempty"`
}

// DiagramData is what is drawn on a diagram, shapes in the order they are stacked
type DiagramData struct {
	Nodes []DiagramNode `json:"nodes"`
	Edges []DiagramEdge `json:"edges"`
}

// Validate checks the drawing is one the editor can draw
func (d *DiagramData) Validate() error {
	if d.Nodes == nil {
		d.Nodes = make([]DiagramNode, 0)
	}
	if d.Edges == nil {
		d.Edges = make([]DiagramEdge, 0)
	}
	if len(d.Nodes) > DiagramMaxNodes || len(d.Edges) > DiagramMaxEdges {
		return ErrDiagramInvalid
	}

	ids := make(map[string]bool, len(d.Nodes)+len(d.Edges))
	nodes := make(map[string]bool, len(d.Nodes))
	unique := func(id string) bool {
		if id == "" || len(id) > 40 || ids[id] {
			return false
		}
		ids[id] = true

		return true
	}
	within := func(value float64, from float64) bool {
		return !math.IsNaN(value) && value >= from && value <= diagramMaxCoordinate
	}

	// empty and zero stand for the usual color and size
	color := func(value string) bool { return value == "" || slices.Contains(diagramColors, value) }
	size := func(value int) bool {
		return value == 0 || (value >= DiagramMinFontSize && value <= DiagramMaxFontSize)
	}

	for _, n := range d.Nodes {
		if !unique(n.ID) || !slices.Contains(diagramNodeTypes, n.Type) || !slices.Contains(diagramColors, n.Color) ||
			!within(n.X, -diagramMaxCoordinate) || !within(n.Y, -diagramMaxCoordinate) ||
			!within(n.W, 1) || !within(n.H, 1) || !size(n.FontSize) || !color(n.TextColor) || utf8.RuneCountInString(n.Text) > DiagramTextMaxLength {
			return ErrDiagramInvalid
		}
		nodes[n.ID] = true
	}
	for _, e := range d.Edges {
		if !unique(e.ID) || !nodes[e.From] || !nodes[e.To] || e.From == e.To ||
			!slices.Contains(diagramRoutes, e.Route) || !slices.Contains(diagramArrows, e.Arrows) ||
			!color(e.Color) || !color(e.TextColor) || !size(e.FontSize) ||
			utf8.RuneCountInString(e.Text) > DiagramTextMaxLength {
			return ErrDiagramInvalid
		}
	}

	return nil
}

// NormalizeDiagramName trims a diagram's name and confirms it has one that fits
func NormalizeDiagramName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > DiagramNameMaxLength {
		return "", ErrDiagramInvalid
	}

	return name, nil
}

// Diagram is a project's drawing as it is being worked on
type Diagram struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Name      string `json:"name"`
	// Data is left out of lists only where nothing draws it
	Data DiagramData `json:"data"`
	// Revision goes up with each save, which must say the one it started from
	Revision int `json:"revision"`
	// Version is the newest published version, 0 when none has been
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// DiagramVersion is a published copy of a diagram, which never changes
type DiagramVersion struct {
	Version   int       `json:"version"`
	Name      string    `json:"name"`
	Note      string    `json:"note"`
	CreatedBy string    `json:"createdBy"`
	CreatedAt time.Time `json:"createdAt"`
	// Data is only sent with a single version
	Data *DiagramData `json:"data,omitempty"`
}
