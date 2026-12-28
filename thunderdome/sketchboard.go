package thunderdome

import (
	"errors"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// SketchboardNameMaxLength is the longest sketchboard name, in characters
	SketchboardNameMaxLength = 100
	// SketchboardDescriptionMaxLength is the longest sketchboard description, in characters
	SketchboardDescriptionMaxLength = 2000
	// SketchboardsMax is the most sketchboards an owner has
	SketchboardsMax = 200
	// SketchboardMaxElements is the most elements one sketchboard holds
	SketchboardMaxElements = 5000
	// SketchboardMaxPoints is the most points one stroke holds
	SketchboardMaxPoints = 2000
	// SketchboardMaxArrowPoints is the most points a line or arrow goes through between its ends
	SketchboardMaxArrowPoints = 100
	// SketchboardTextMaxLength is the longest text of an element, in characters
	SketchboardLinkMaxLength = 2000
	// sketchboardLinkLabelMaxLength is the longest name kept with a link to something of the app, in characters
	sketchboardLinkLabelMaxLength = 256
	SketchboardTextMaxLength      = 2000
	// SketchboardPreviewElements is the most elements read to draw a sketchboard's thumbnail
	SketchboardPreviewElements = 500

	sketchboardElementIDMaxLength = 32
	sketchboardMaxCoordinate      = 10_000_000
)

var (
	// ErrSketchboardNotFound is returned when the owner has no such sketchboard
	ErrSketchboardNotFound = errors.New("SKETCHBOARD_NOT_FOUND")
	// ErrSketchboardInvalid is returned when a name, description or element is not one that can be kept
	ErrSketchboardInvalid = errors.New("SKETCHBOARD_INVALID")
	// ErrSketchboardLimitReached is returned when the owner has as many sketchboards as it can
	ErrSketchboardLimitReached = errors.New("SKETCHBOARD_LIMIT_REACHED")
	// ErrSketchboardFull is returned when the sketchboard would hold more elements than it can
	ErrSketchboardFull          = errors.New("SKETCHBOARD_FULL")
	ErrSketchboardElementLocked = errors.New("SKETCHBOARD_ELEMENT_LOCKED")
	// ErrSketchboardDeleteForbidden is returned when someone who neither made a sketchboard nor admins its owner
	// deletes it
	ErrSketchboardDeleteForbidden = errors.New("SKETCHBOARD_DELETE_FORBIDDEN")
)

// SketchboardScope names what owns a sketchboard, one of its IDs is set
type SketchboardScope struct {
	ProjectID      string
	TeamID         string
	DepartmentID   string
	OrganizationID string
}

// Sketchboard is a freeform board that a project, team, department or organization draws on
type Sketchboard struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Background is the color of the canvas, left out for the usual one
	Background string `json:"background,omitempty" enums:"gray,blue,yellow,pink"`
	// the owner, only the one it has is set
	ProjectID      string `json:"projectId,omitempty"`
	TeamID         string `json:"teamId,omitempty"`
	DepartmentID   string `json:"departmentId,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
	// Revision goes up each time the elements are saved, so a change by someone else can be noticed
	Revision     int       `json:"revision"`
	ElementCount int       `json:"elementCount"`
	CreatedBy    string    `json:"createdBy"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	// CanDelete is whether the viewer made the sketchboard or admins its owner
	CanDelete bool `json:"canDelete"`
	// Elements are only given when one sketchboard is read, in stacking order
	Elements []*SketchElement `json:"elements,omitempty"`
	// Labels are the IDs of the labels it carries, and Favorite whether the viewer marked it. Only given in lists
	Labels   []string `json:"labels,omitempty"`
	Favorite bool     `json:"favorite,omitempty"`
}

// SketchboardBackgrounds are the colors a canvas may have, the first being the usual one
var SketchboardBackgrounds = []string{"", "gray", "blue", "yellow", "pink"}

// SketchboardInput holds the values a sketchboard is created or updated with
type SketchboardInput struct {
	Name        string
	Description string
}

// Normalize tidies and validates the values
func (s *SketchboardInput) Normalize() error {
	s.Name = strings.Join(strings.Fields(strings.ToValidUTF8(s.Name, "")), " ")
	s.Description = strings.TrimSpace(strings.ToValidUTF8(s.Description, ""))
	if s.Name == "" || utf8.RuneCountInString(s.Name) > SketchboardNameMaxLength ||
		utf8.RuneCountInString(s.Description) > SketchboardDescriptionMaxLength {
		return ErrSketchboardInvalid
	}

	return nil
}

// SketchElement is one thing on a sketchboard: a shape, a frame, a note, text, a pen stroke, a line or an arrow
type SketchElement struct {
	ID   string `json:"id"`
	Type string `json:"type" enums:"rect,ellipse,diamond,frame,note,text,draw,line,arrow,image"`
	// X and Y are the top left before rotation, of an arrow its start
	X float64 `json:"x"`
	Y float64 `json:"y"`
	// W and H are the size, of an arrow the offset of its end from its start
	W float64 `json:"w"`
	H float64 `json:"h"`
	// Angle is in radians, clockwise around the middle
	Angle float64 `json:"angle"`
	// Z orders elements from back to front
	Z     int    `json:"z"`
	Style string `json:"style" enums:"clean,sketchy,cartoon"`
	// Points are x, y offsets from X and Y: of a stroke all of it, and of a line or arrow what it goes through between
	// its ends. Pressures are one per point of a stroke from a pen
	Points    []float64 `json:"points,omitempty"`
	Pressures []float64 `json:"pressures,omitempty"`
	Text      string    `json:"text,omitempty"`
	// ArrowType is how a line or arrow gets from end to end, left out when straight. Only arrows are elbowed
	ArrowType string `json:"arrowType,omitempty" enums:"curved,elbow"`
	// StartHead and EndHead are an arrow's. Left out, the start has none and the end has an arrow
	StartHead string `json:"startHead,omitempty" enums:"arrow,triangle,triangle_outline,circle,circle_outline,diamond,diamond_outline,bar"`
	EndHead   string `json:"endHead,omitempty" enums:"none,arrow,triangle,triangle_outline,circle,circle_outline,diamond,diamond_outline,bar"`
	// From and To are the elements an arrow's ends are attached to
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// Group is shared by elements selected and moved as one
	Group string `json:"group,omitempty"`
	// Color is of the outline, words and pen, and Fill of the inside of a shape. Left out for the usual ones
	Color string `json:"color,omitempty"`
	Fill  string `json:"fill,omitempty"`
	// Locked elements are not moved or changed until unlocked, by anyone who can draw
	Locked bool `json:"locked,omitempty"`
	// StrokeWidth is 2 for bold lines and 3 for extra bold, left out for thin
	StrokeWidth int `json:"strokeWidth,omitempty"`
	// Dash breaks the outline or line into dashes or dots, left out when solid
	Dash string `json:"dash,omitempty" enums:"dashed,dotted"`
	// Font, FontSize, Align and VAlign set how a sticky note or text is written, left out when as usual for its kind
	Font     string `json:"font,omitempty" enums:"hand,sans,serif,mono"`
	FontSize int    `json:"fontSize,omitempty"`
	Align    string `json:"align,omitempty" enums:"start,center,end"`
	VAlign   string `json:"valign,omitempty" enums:"top,bottom"`
	// Round rounds the corners of a rectangle or diamond
	Round bool `json:"round,omitempty"`
	// Opacity is a percentage, left out when solid
	Opacity int `json:"opacity,omitempty"`
	// Link is a web or mail address the element opens, or the path of a page of the app
	Link string `json:"link,omitempty"`
	// LinkLabel is what the thing of the app linked to was called when it was linked
	LinkLabel string `json:"linkLabel,omitempty"`
	// Image is the ID of the picture an image element shows, one of the board owner's
	Image string `json:"image,omitempty"`
}

var sketchImageID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

var sketchElementTypes = []string{
	"rect", "ellipse", "diamond", "frame", "note", "text", "draw", "line", "arrow", "image",
}

var sketchElementStyles = []string{"clean", "sketchy", "cartoon"}

var sketchArrowHeads = []string{
	"arrow", "triangle", "triangle_outline", "circle", "circle_outline", "diamond", "diamond_outline", "bar",
}

// validShape checks the points, type and heads are ones the kind of element has
func (e *SketchElement) validShape() bool {
	points := len(e.Points)
	linear := e.Type == "line" || e.Type == "arrow"
	switch {
	case points%2 != 0 || !withinSketch(e.Points...) || !withinSketch(e.Pressures...):
		return false
	case e.Type == "draw":
		if points == 0 || points > 2*SketchboardMaxPoints || len(e.Pressures) > 0 && len(e.Pressures) != points/2 {
			return false
		}
	case len(e.Pressures) > 0, points > 0 && !linear, points > 2*SketchboardMaxArrowPoints:
		return false
	}
	if e.ArrowType != "" && (e.ArrowType != "curved" || !linear) && (e.ArrowType != "elbow" || e.Type != "arrow") {
		return false
	}
	if e.Type != "arrow" {
		return e.StartHead == "" && e.EndHead == ""
	}

	return (e.StartHead == "" || slices.Contains(sketchArrowHeads, e.StartHead)) &&
		(e.EndHead == "" || e.EndHead == "none" || slices.Contains(sketchArrowHeads, e.EndHead))
}

// validSketchLink allows only addresses that are safe to open, as anyone on the board can follow them
func validSketchLink(link string) bool {
	if link == "" || SketchboardAppLink(link) {
		return true
	}
	if len(link) > SketchboardLinkMaxLength {
		return false
	}
	parsed, err := url.Parse(link)

	return err == nil && (parsed.Scheme == "mailto" && parsed.Opaque != "" ||
		(parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "")
}

// ValidSketchID reports whether the ID could be an element's
func ValidSketchID(id string) bool {
	if id == "" || len(id) > sketchboardElementIDMaxLength {
		return false
	}
	for _, c := range id {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return false
		}
	}

	return true
}

func withinSketch(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.Abs(v) > sketchboardMaxCoordinate {
			return false
		}
	}

	return true
}

// Validate checks the element can be kept
func (e *SketchElement) Validate() error {
	switch {
	case !ValidSketchID(e.ID), !slices.Contains(sketchElementTypes, e.Type),
		!slices.Contains(sketchElementStyles, e.Style),
		e.StrokeWidth < 0 || e.StrokeWidth > 3, e.Opacity < 0 || e.Opacity > 100,
		!validSketchLink(e.Link), utf8.RuneCountInString(e.LinkLabel) > sketchboardLinkLabelMaxLength,
		e.LinkLabel != "" && !SketchboardAppLink(e.Link), !slices.Contains([]string{"", "hand", "sans", "serif", "mono"}, e.Font),
		e.FontSize != 0 && (e.FontSize < 8 || e.FontSize > 96), !slices.Contains([]string{"", "start", "center", "end"}, e.Align),
		!slices.Contains([]string{"", "top", "bottom"}, e.VAlign), e.Dash != "" && e.Dash != "dashed" && e.Dash != "dotted",
		!withinSketch(e.X, e.Y, e.W, e.H, e.Angle), e.Z < math.MinInt32 || e.Z > math.MaxInt32,
		!e.validShape(),
		(e.Type == "image") != (e.Image != ""), e.Image != "" && !sketchImageID.MatchString(e.Image),
		utf8.RuneCountInString(e.Text) > SketchboardTextMaxLength,
		e.From != "" && !ValidSketchID(e.From), e.To != "" && !ValidSketchID(e.To),
		e.Group != "" && !ValidSketchID(e.Group),
		// the colors are those of diagrams
		!diagramColorOrNone(e.Color), !diagramColorOrNone(e.Fill):
		return ErrSketchboardInvalid
	}

	return nil
}

// SketchboardChange is what one save does to a sketchboard's elements
type SketchboardChange struct {
	// Upsert are the elements added or changed, each whole
	Upsert []*SketchElement `json:"upsert"`
	// Remove are the IDs of the elements taken away
	Remove []string `json:"remove"`
	// ClientID names the tab that made the change, so it can tell its own from those of others
	ClientID string `json:"clientId,omitempty"`
}

// Validate checks every element and that none is named twice
func (c *SketchboardChange) Validate() error {
	if len(c.Upsert)+len(c.Remove) == 0 || len(c.Upsert) > SketchboardMaxElements ||
		len(c.Remove) > SketchboardMaxElements || len(c.ClientID) > sketchboardElementIDMaxLength {
		return ErrSketchboardInvalid
	}
	seen := make(map[string]bool, len(c.Upsert)+len(c.Remove))
	for _, element := range c.Upsert {
		if element == nil || element.Validate() != nil || seen[element.ID] {
			return ErrSketchboardInvalid
		}
		element.Text = strings.ReplaceAll(strings.ToValidUTF8(element.Text, ""), "\x00", "")
		seen[element.ID] = true
	}
	for _, id := range c.Remove {
		if !ValidSketchID(id) || seen[id] {
			return ErrSketchboardInvalid
		}
		seen[id] = true
	}

	return nil
}
