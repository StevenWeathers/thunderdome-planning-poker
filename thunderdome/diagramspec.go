package thunderdome

import (
	"fmt"
	"slices"
	"unicode/utf8"
)

// DiagramSpec says what is on a diagram and how it is joined, without where. A layout gives it places and sizes.
type DiagramSpec struct {
	Nodes []DiagramSpecNode `json:"nodes"`
	Edges []DiagramSpecEdge `json:"edges"`
}

// DiagramSpecNode is a shape to draw
type DiagramSpecNode struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Text  string `json:"text"`
	Color string `json:"color,omitempty"`
	// StrokeColor is of the border, left out to follow Color
	StrokeColor string `json:"strokeColor,omitempty"`
	Caption     string `json:"caption,omitempty"`
	Tech        string `json:"tech,omitempty"`
	// Parent is the group or lane the shape is inside, empty for one that is in none
	Parent string `json:"parent,omitempty"`
	// X, Y, W and H place and size the shape, each left to the layout when not given
	X *float64 `json:"x,omitempty"`
	Y *float64 `json:"y,omitempty"`
	W *float64 `json:"w,omitempty"`
	H *float64 `json:"h,omitempty"`
	// Table is what of a data model's table its label doesn't list
	Table *DiagramTableDetail `json:"table,omitempty"`
}

// DiagramSpecEdge joins two shapes of a description
type DiagramSpecEdge struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Text      string `json:"text,omitempty"`
	Tech      string `json:"tech,omitempty"`
	Route     string `json:"route,omitempty"`
	Arrows    string `json:"arrows,omitempty"`
	Color     string `json:"color,omitempty"`
	Dashed    bool   `json:"dashed,omitempty"`
	StartHead string `json:"startHead,omitempty"`
	EndHead   string `json:"endHead,omitempty"`
	// Keys are the foreign keys of a data model's connector, on the table it points to
	Keys []DiagramKey `json:"keys,omitempty"`
}

// DiagramSpecError says which shape or connector of a description is wrong, and why
type DiagramSpecError struct {
	Subject string
	Reason  string
}

func (e *DiagramSpecError) Error() string { return e.Subject + ": " + e.Reason }

// Unwrap makes a wrong description an invalid diagram
func (e *DiagramSpecError) Unwrap() error { return ErrDiagramInvalid }

// IsDiagramContainer reports whether other shapes are placed inside shapes of this type
func IsDiagramContainer(kind string) bool {
	return kind == "group" || kind == "swimlane" || kind == "lane" || kind == "c4Boundary"
}

// Validate checks the description can be laid out and drawn
func (s DiagramSpec) Validate() error {
	invalid := func(subject string, reason string, args ...any) error {
		return &DiagramSpecError{Subject: subject, Reason: fmt.Sprintf(reason, args...)}
	}
	if len(s.Nodes) > DiagramMaxNodes {
		return invalid("diagram", "has %d shapes, at most %d fit", len(s.Nodes), DiagramMaxNodes)
	}
	if len(s.Edges) > DiagramMaxEdges {
		return invalid("diagram", "has %d connectors, at most %d fit", len(s.Edges), DiagramMaxEdges)
	}

	nodes := make(map[string]DiagramSpecNode, len(s.Nodes))
	for i, n := range s.Nodes {
		subject := fmt.Sprintf("shape %q", n.ID)
		switch {
		// connectors are given IDs starting with an underscore
		case n.ID == "" || len(n.ID) > 40 || n.ID[0] == '_':
			return invalid(fmt.Sprintf("shape %d", i+1), "needs an ID of 1 to 40 characters not starting with _")
		case nodes[n.ID].ID != "":
			return invalid(subject, "has the same ID as another shape")
		// an image shape shows an uploaded file, which a description has no way to name
		case !slices.Contains(diagramNodeTypes, n.Type) || n.Type == "image":
			return invalid(subject, "has the unknown type %q", n.Type)
		case !diagramColorOrNone(n.Color):
			return invalid(subject, "has the unknown color %q", n.Color)
		case !diagramColorOrNone(n.StrokeColor):
			return invalid(subject, "has the unknown color %q", n.StrokeColor)
		case utf8.RuneCountInString(n.Text) > DiagramTextMaxLength:
			return invalid(subject, "has a label of over %d characters", DiagramTextMaxLength)
		case utf8.RuneCountInString(n.Caption) > DiagramNameMaxLength:
			return invalid(subject, "has a caption of over %d characters", DiagramNameMaxLength)
		case utf8.RuneCountInString(n.Tech) > DiagramNameMaxLength:
			return invalid(subject, "has a technology of over %d characters", DiagramNameMaxLength)
		case !diagramTableDetail(n.Table):
			return invalid(subject, "has table constraints that are too long or unknown")
		}
		nodes[n.ID] = n
	}
	for _, n := range s.Nodes {
		seen := map[string]bool{n.ID: true}
		for parent := n.Parent; parent != ""; parent = nodes[parent].Parent {
			subject := fmt.Sprintf("shape %q", n.ID)
			switch {
			case nodes[parent].ID == "":
				return invalid(subject, "is inside %q, which there is no shape of", parent)
			case !IsDiagramContainer(nodes[parent].Type):
				return invalid(subject, "is inside %q, which is not a group or lane", parent)
			case seen[parent]:
				return invalid(subject, "is inside itself")
			}
			seen[parent] = true
		}
	}
	for i, e := range s.Edges {
		subject := fmt.Sprintf("connector %d from %q to %q", i+1, e.From, e.To)
		switch {
		case nodes[e.From].ID == "" || nodes[e.To].ID == "":
			return invalid(subject, "must join two shapes of the diagram")
		case e.From == e.To:
			return invalid(subject, "joins a shape to itself, which can't be drawn")
		case e.Route != "" && !slices.Contains(diagramRoutes, e.Route):
			return invalid(subject, "has the unknown route %q", e.Route)
		case e.Arrows != "" && !slices.Contains(diagramArrows, e.Arrows):
			return invalid(subject, "has the unknown arrows %q", e.Arrows)
		case !diagramColorOrNone(e.Color):
			return invalid(subject, "has the unknown color %q", e.Color)
		case !slices.Contains(diagramHeads, e.StartHead) || !slices.Contains(diagramHeads, e.EndHead):
			return invalid(subject, "has an unknown arrowhead")
		case utf8.RuneCountInString(e.Text) > DiagramTextMaxLength:
			return invalid(subject, "has a label of over %d characters", DiagramTextMaxLength)
		case utf8.RuneCountInString(e.Tech) > DiagramNameMaxLength:
			return invalid(subject, "has a technology of over %d characters", DiagramNameMaxLength)
		case !diagramKeys(e.Keys):
			return invalid(subject, "has too many keys or one too long")
		}
	}

	return nil
}
