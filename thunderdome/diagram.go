package thunderdome

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DiagramNameMaxLength is the longest name of a diagram, in characters
	DiagramNameMaxLength = 200
	// DiagramTextMaxLength is the longest label of a shape or connector, in characters. A table's columns are its label.
	DiagramTextMaxLength = 2000
	// DiagramNoteMaxLength is the longest note of a version, in characters
	DiagramNoteMaxLength = 500
	// DiagramMaxPoints is the most bends a connector can be given
	DiagramMaxPoints = 20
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
	// DiagramStartMark and DiagramEndMark label the start and end of a state diagram, which are drawn as dots
	DiagramStartMark = "●"
	DiagramEndMark   = "◉"
	// diagramMaxCoordinate keeps shapes on a canvas that can still be drawn
	diagramMaxCoordinate = 100000
)

var (
	ErrDiagramDeleteForbidden = errors.New("DIAGRAM_DELETE_FORBIDDEN")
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
		"rectangle", "rounded", "ellipse", "diamond", "text", "note", "group", "swimlane", "lane", "table", "card",
		"database", "cache", "queue", "storage", "server", "container", "function",
		"gateway", "loadbalancer", "firewall", "cloud", "browser", "mobile", "user", "document",
		"c4Person", "c4System", "c4Container", "c4Component", "c4Database", "c4Queue", "c4External", "c4Boundary",
		"image",
	}
	diagramColors = []string{
		"default", "gray", "red", "orange", "yellow", "green", "teal", "blue", "indigo", "purple", "pink",
	}
	diagramRoutes = []string{"straight", "elbow"}
	diagramArrows = []string{"none", "end", "both"}
	diagramSides  = []string{"", "top", "right", "bottom", "left"}
	diagramHeads  = []string{
		"", "none", "arrow", "open", "triangle", "diamond", "diamondFilled",
		"one", "many", "oneOrMany", "zeroOrOne", "zeroOrMany",
	}
	diagramLinkTypes = []string{"workItem", "service", "diagram"}
)

// DiagramPoint is a place a connector is bent through
type DiagramPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// DiagramLink ties a shape to something else of the project. The label is what it was called when it was tied, so the
// drawing can be shown without reading it.
type DiagramLink struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Label string `json:"label"`
}

// DiagramNode is a shape on a diagram
type DiagramNode struct {
	ID   string  `json:"id"`
	Type string  `json:"type"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	Text string  `json:"text"`
	// Color is a named color or #rrggbb, as TextColor, StrokeColor and the colors of connectors are
	Color string `json:"color"`
	// StrokeColor is of the border, left out to follow Color
	StrokeColor string `json:"strokeColor,omitempty"`
	// FontSize and TextColor are left out for the usual size and color
	FontSize  int    `json:"fontSize,omitempty"`
	TextColor string `json:"textColor,omitempty"`
	// Group is shared by shapes that are selected and moved as one
	Group string       `json:"group,omitempty"`
	Link  *DiagramLink `json:"link,omitempty"`
	// Image is the project image an image shape shows
	Image string `json:"image,omitempty"`
	// Step numbers the shape in the order of what is drawn, none when 0
	Step int `json:"step,omitempty"`
	// Caption is a card's small line below its label, and the description of a C4 element
	Caption string `json:"caption,omitempty"`
	// Tech is the technology of a C4 element, or what kind of thing a C4 boundary is around
	Tech string `json:"tech,omitempty"`
	// Table is what of a data model's table the drawing doesn't show
	Table *DiagramTableDetail `json:"table,omitempty"`
	// Locked guards against moving, resizing, changing or deleting it, until anyone who can edit unlocks it
	Locked bool `json:"locked,omitempty"`
}

// DiagramTableDetail is what a table has beside the columns its label lists
type DiagramTableDetail struct {
	// Defaults are the columns' default values as SQL, by column name
	Defaults map[string]string `json:"defaults,omitempty"`
	Checks   []string          `json:"checks,omitempty"`
	Indexes  []DiagramIndex    `json:"indexes,omitempty"`
	// Keys are the foreign keys to the table itself, which no connector can stand for
	Keys []DiagramKey `json:"keys,omitempty"`
}

// DiagramIndex is an index of a table
type DiagramIndex struct {
	Columns []string `json:"columns"`
	Unique  bool     `json:"unique,omitempty"`
}

// DiagramEdge is a connector between two shapes
type DiagramEdge struct {
	ID   string `json:"id"`
	From string `json:"from"`
	To   string `json:"to"`
	Text string `json:"text"`
	// Tech is how the two talk, shown under the label
	Tech   string `json:"tech,omitempty"`
	Route  string `json:"route"`
	Arrows string `json:"arrows"`
	Dashed bool   `json:"dashed"`
	// Color, FontSize and TextColor are left out for the usual size and colors
	Color     string `json:"color,omitempty"`
	FontSize  int    `json:"fontSize,omitempty"`
	TextColor string `json:"textColor,omitempty"`
	// FromSide and ToSide fix where the connector meets its shapes, left out to choose by where they are
	FromSide string `json:"fromSide,omitempty"`
	ToSide   string `json:"toSide,omitempty"`
	// Points bend the connector
	Points []DiagramPoint `json:"points,omitempty"`
	// StartHead and EndHead are left out to follow Arrows
	StartHead string `json:"startHead,omitempty"`
	EndHead   string `json:"endHead,omitempty"`
	// Keys are the foreign keys a connector of a data model stands for, which the drawing doesn't show
	Keys []DiagramKey `json:"keys,omitempty"`
	// Locked guards against moving, resizing, changing or deleting it, until anyone who can edit unlocks it
	Locked bool `json:"locked,omitempty"`
}

// DiagramKey is a foreign key of the table a connector points to, referring to the table it comes from
type DiagramKey struct {
	Columns []string `json:"columns"`
	// References are the columns referred to, left out for the primary key
	References []string `json:"references,omitempty"`
	// OnDelete and OnUpdate are what becomes of the rows referring, left out for no action
	OnDelete string `json:"onDelete,omitempty"`
	OnUpdate string `json:"onUpdate,omitempty"`
}

var diagramKeyActions = []string{"", "cascade", "restrict", "setNull", "setDefault"}

// the most checks or indexes of a table, and the longest a default or check is
const (
	diagramMaxConstraints      = 32
	DiagramExpressionMaxLength = 500
)

func diagramTableDetail(t *DiagramTableDetail) bool {
	if t == nil {
		return true
	}
	long := func(name string) bool { return diagramLonger(name, DiagramNameMaxLength) }
	longer := func(sql string) bool { return diagramLonger(sql, DiagramExpressionMaxLength) }
	for column, value := range t.Defaults {
		if long(column) || longer(value) {
			return false
		}
	}

	return len(t.Defaults) <= DiagramTextMaxLength && len(t.Checks) <= diagramMaxConstraints &&
		len(t.Indexes) <= diagramMaxConstraints && diagramKeys(t.Keys) && !slices.ContainsFunc(t.Checks, longer) &&
		!slices.ContainsFunc(t.Indexes, func(i DiagramIndex) bool {
			return len(i.Columns) > diagramMaxKeys || slices.ContainsFunc(i.Columns, long)
		})
}

// the most keys a connector stands for, and the most columns of one
const diagramMaxKeys = 32

func diagramKeys(keys []DiagramKey) bool {
	long := func(name string) bool { return diagramLonger(name, DiagramNameMaxLength) }

	return len(keys) <= diagramMaxKeys && !slices.ContainsFunc(keys, func(k DiagramKey) bool {
		return len(k.Columns) > diagramMaxKeys || len(k.References) > diagramMaxKeys ||
			slices.ContainsFunc(k.Columns, long) || slices.ContainsFunc(k.References, long) ||
			!slices.Contains(diagramKeyActions, k.OnDelete) || !slices.Contains(diagramKeyActions, k.OnUpdate)
	})
}

// DiagramData is what is drawn on a diagram, shapes in the order they are stacked
type DiagramData struct {
	Nodes []DiagramNode `json:"nodes"`
	Edges []DiagramEdge `json:"edges"`
	// Background is the color of the canvas, empty for the default
	Background string `json:"background,omitempty" enums:"gray,blue,yellow,pink"`
	// Grid is the grid shown while editing, dots when empty
	Grid string `json:"grid,omitempty" enums:"none,lines"`
	// GridColor is the color of the grid, empty for the default
	GridColor string `json:"gridColor,omitempty" enums:"blue,green,orange,pink"`
}

var diagramImageID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// DiagramDataError says what about a drawing the editor can't draw. It is ErrDiagramInvalid.
type DiagramDataError struct{ Reason string }

func (e *DiagramDataError) Error() string { return ErrDiagramInvalid.Error() + ": " + e.Reason }

// Unwrap makes it an ErrDiagramInvalid
func (e *DiagramDataError) Unwrap() error { return ErrDiagramInvalid }

// Validate checks the drawing is one the editor can draw
func (d *DiagramData) Validate() error {
	if d.Nodes == nil {
		d.Nodes = make([]DiagramNode, 0)
	}
	if d.Edges == nil {
		d.Edges = make([]DiagramEdge, 0)
	}
	if !slices.Contains([]string{"", "gray", "blue", "yellow", "pink"}, d.Background) {
		return &DiagramDataError{"its background isn't one there is"}
	}
	if !slices.Contains([]string{"", "none", "lines"}, d.Grid) {
		return &DiagramDataError{"its grid isn't one there is"}
	}
	if !slices.Contains([]string{"", "blue", "green", "orange", "pink"}, d.GridColor) {
		return &DiagramDataError{"its grid color isn't one there is"}
	}
	if len(d.Nodes) > DiagramMaxNodes {
		return &DiagramDataError{fmt.Sprintf("it has more than %d shapes", DiagramMaxNodes)}
	}
	if len(d.Edges) > DiagramMaxEdges {
		return &DiagramDataError{fmt.Sprintf("it has more than %d connectors", DiagramMaxEdges)}
	}

	ids := make(map[string]bool, len(d.Nodes)+len(d.Edges))
	nodes := make(map[string]bool, len(d.Nodes))
	for i, n := range d.Nodes {
		if problem := n.problem(ids); problem != "" {
			return &DiagramDataError{fmt.Sprintf("shape %d %s", i+1, problem)}
		}
		ids[n.ID], nodes[n.ID] = true, true
	}
	for i, e := range d.Edges {
		if problem := e.problem(ids, nodes); problem != "" {
			return &DiagramDataError{fmt.Sprintf("connector %d %s", i+1, problem)}
		}
		ids[e.ID] = true
	}

	return nil
}

func diagramCoordinate(value float64, from float64) bool {
	return !math.IsNaN(value) && value >= from && value <= diagramMaxCoordinate
}

// a custom color is written into SVG, so nothing but six hex digits is let through
var diagramHexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// empty and zero stand for the usual color and size
func diagramColor(value string) bool { return value == "" || diagramNamedOrHex(value) }

func diagramNamedOrHex(value string) bool {
	return slices.Contains(diagramColors, value) || diagramHexColor.MatchString(value)
}

func diagramFontSize(value int) bool {
	return value == 0 || (value >= DiagramMinFontSize && value <= DiagramMaxFontSize)
}

func diagramLonger(value string, most int) bool { return utf8.RuneCountInString(value) > most }

// problem says what can't be drawn about a shape, empty when it can
func (n *DiagramNode) problem(taken map[string]bool) string {
	switch {
	case n.ID == "" || len(n.ID) > 40 || taken[n.ID]:
		return "needs an ID of its own"
	case !slices.Contains(diagramNodeTypes, n.Type):
		return "is of an unknown type"
	case !diagramNamedOrHex(n.Color) || !diagramColor(n.TextColor) || !diagramColor(n.StrokeColor):
		return "has an unknown color"
	case !diagramCoordinate(n.X, -diagramMaxCoordinate) || !diagramCoordinate(n.Y, -diagramMaxCoordinate) ||
		!diagramCoordinate(n.W, 1) || !diagramCoordinate(n.H, 1):
		return "has a position or size out of range"
	case !diagramFontSize(n.FontSize) || n.Step < 0 || n.Step > 999 || len(n.Group) > 40:
		return "has a font size, step or group out of range"
	case diagramLonger(n.Text, DiagramTextMaxLength) || diagramLonger(n.Caption, DiagramNameMaxLength) ||
		diagramLonger(n.Tech, DiagramNameMaxLength):
		return "has text that is too long"
	case n.Link != nil && (!slices.Contains(diagramLinkTypes, n.Link.Type) || n.Link.ID == "" || len(n.Link.ID) > 40 ||
		diagramLonger(n.Link.Label, DiagramNameMaxLength)):
		return "has an unusable link"
	case n.Image != "" && !diagramImageID.MatchString(n.Image):
		return "has an unusable image"
	case !diagramTableDetail(n.Table):
		return "has table constraints that are too long or unknown"
	}

	return ""
}

// problem says what can't be drawn about a connector, empty when it can
func (e *DiagramEdge) problem(taken map[string]bool, nodes map[string]bool) string {
	switch {
	case e.ID == "" || len(e.ID) > 40 || taken[e.ID]:
		return "needs an ID of its own"
	case !nodes[e.From] || !nodes[e.To] || e.From == e.To:
		return "doesn't join two shapes"
	case !slices.Contains(diagramRoutes, e.Route) || !slices.Contains(diagramArrows, e.Arrows) ||
		!slices.Contains(diagramSides, e.FromSide) || !slices.Contains(diagramSides, e.ToSide) ||
		!slices.Contains(diagramHeads, e.StartHead) || !slices.Contains(diagramHeads, e.EndHead):
		return "has an unknown route, side or arrow"
	case !diagramColor(e.Color) || !diagramColor(e.TextColor) || !diagramFontSize(e.FontSize):
		return "has an unknown color or font size"
	case len(e.Points) > DiagramMaxPoints || slices.ContainsFunc(e.Points, func(p DiagramPoint) bool {
		return !diagramCoordinate(p.X, -diagramMaxCoordinate) || !diagramCoordinate(p.Y, -diagramMaxCoordinate)
	}):
		return "has too many bends or one out of range"
	case diagramLonger(e.Text, DiagramTextMaxLength) || diagramLonger(e.Tech, DiagramNameMaxLength):
		return "has text that is too long"
	case !diagramKeys(e.Keys):
		return "has too many keys or one too long"
	}

	return ""
}

// NormalizeDiagramName trims a diagram's name and confirms it has one that fits
func NormalizeDiagramName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > DiagramNameMaxLength {
		return "", ErrDiagramInvalid
	}

	return name, nil
}

// DiagramScope names what owns a diagram, one of its IDs is set
type DiagramScope struct {
	ProjectID      string
	TeamID         string
	DepartmentID   string
	OrganizationID string
}

// DiagramTarget is an owner diagrams can be put in, which are those sketchboards can
type DiagramTarget = SketchboardTarget

// Diagram is a drawing of a project, team, department or organization as it is being worked on
type Diagram struct {
	ID string `json:"id"`
	// the owner, only the one it has is set
	ProjectID      string `json:"projectId,omitempty"`
	TeamID         string `json:"teamId,omitempty"`
	DepartmentID   string `json:"departmentId,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
	Name           string `json:"name"`
	// CreatedBy is who made it, who with the owner's admins may delete one of a team, department or organization
	CreatedBy string `json:"createdBy"`
	// CanDelete is whether whoever asked may delete and move it
	CanDelete bool `json:"canDelete"`
	// Description and Labels say what the diagram is about, and are not part of its drawing or its versions
	Description string         `json:"description"`
	Labels      []DiagramLabel `json:"labels"`
	// Data is left out of lists only where nothing draws it
	Data DiagramData `json:"data"`
	// Revision goes up with each save, which must say the one it started from
	Revision int `json:"revision"`
	// Version is the newest published version, 0 when none has been
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	// Favorite is whether the person a list is for marked it, and is only set in lists
	Favorite bool `json:"favorite"`
}

// DiagramVersion is a published copy of a diagram, which never changes
type DiagramVersion struct {
	// the owner, sent when a version is read by the diagram's ID alone. DepartmentID and OrganizationID are then those
	// above a team too, as its addresses name them
	ProjectID      string    `json:"projectId,omitempty"`
	TeamID         string    `json:"teamId,omitempty"`
	DepartmentID   string    `json:"departmentId,omitempty"`
	OrganizationID string    `json:"organizationId,omitempty"`
	Version        int       `json:"version"`
	Name           string    `json:"name"`
	Note           string    `json:"note"`
	CreatedBy      string    `json:"createdBy"`
	CreatedAt      time.Time `json:"createdAt"`
	// Approval is where its sign off stands, empty when no one was asked, and only set in lists
	Approval string `json:"approval,omitempty"`
	// Data is only sent with a single version
	Data *DiagramData `json:"data,omitempty"`
}

// ItemDiagram is a diagram a work item has to do with
type ItemDiagram struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Data is what is drawn now, not a published version
	Data DiagramData `json:"data"`
	// Attached is one put on the item, which can be taken off again
	Attached bool `json:"attached"`
	// OnShape has a shape tied to the item, which is changed in the diagram
	OnShape bool `json:"onShape"`
}

// WikiDiagram is a diagram a wiki page can show
type WikiDiagram struct {
	ID string `json:"id"`
	// ProjectID and ProjectName are those of a project's diagram, empty for others
	ProjectID   string `json:"projectId"`
	ProjectName string `json:"projectName"`
	// OwnerName is that of the project, team, department or organization it belongs to
	OwnerName string `json:"ownerName"`
	Name      string `json:"name"`
	// Version is the newest published one, 0 when none has been and there is nothing to show yet
	Version int `json:"version"`
}
