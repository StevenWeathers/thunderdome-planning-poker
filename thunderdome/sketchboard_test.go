package thunderdome

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSketchboardInputNormalize(t *testing.T) {
	input := SketchboardInput{Name: "  Login \n flow ", Description: " ideas "}
	assert.NoError(t, input.Normalize())
	assert.Equal(t, SketchboardInput{Name: "Login flow", Description: "ideas"}, input)

	for _, bad := range []SketchboardInput{
		{Name: " "},
		{Name: strings.Repeat("a", SketchboardNameMaxLength+1)},
		{Name: "a", Description: strings.Repeat("a", SketchboardDescriptionMaxLength+1)},
	} {
		assert.ErrorIs(t, bad.Normalize(), ErrSketchboardInvalid)
	}
}

func TestSketchboardChangeValidate(t *testing.T) {
	rect := func(change ...func(*SketchElement)) *SketchElement {
		e := &SketchElement{ID: "a1", Type: "rect", W: 10, H: 10, Style: "clean"}
		for _, c := range change {
			c(e)
		}
		return e
	}
	tests := []struct {
		name   string
		change SketchboardChange
		valid  bool
	}{
		{"a shape", SketchboardChange{Upsert: []*SketchElement{rect()}}, true},
		{"a removal", SketchboardChange{Remove: []string{"a1"}}, true},
		{"a stroke", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.Points, e.Pressures = "draw", []float64{0, 0, 1, 1}, []float64{0.5, 0.5}
		})}}, true},
		{"a colored, locked ellipse sent to the back", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.Color, e.Fill, e.Locked, e.Z = "ellipse", "red", "blue", true, -3
		})}}, true},
		{"unknown color", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Color = "#fff" })}}, false},
		{"unknown fill", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Fill = "mauve" })}}, false},
		{"every look and a link", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Style, e.StrokeWidth, e.Round, e.Opacity, e.Link = "cartoon", 3, true, 40, "https://example.com/a"
		})}}, true},
		{"a dotted line", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Type, e.Dash = "line", "dotted" })}}, true},
		{"unknown dash", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Dash = "wavy" })}}, false},
		{"a note written another way", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.Font, e.FontSize, e.Align, e.VAlign = "note", "mono", 28, "end", "bottom"
		})}}, true},
		{"handwritten centered text", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Type, e.Font, e.Align = "text", "hand", "center" })}}, true},
		{"unknown font", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Font = "wingdings" })}}, false},
		{"huge writing", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.FontSize = 500 })}}, false},
		{"a mail link", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Link = "mailto:a@example.com" })}}, true},
		{"a script link", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Link = "javascript:alert(1)" })}}, false},
		{"a link to nowhere", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Link = "https://" })}}, false},
		{"too wide", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.StrokeWidth = 9 })}}, false},
		{"more than solid", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Opacity = 101 })}}, false},
		{"a curved arrow through points with two heads", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.ArrowType, e.Points, e.StartHead, e.EndHead = "arrow", "curved", []float64{1, 2}, "bar", "none"
		})}}, true},
		{"an elbow arrow", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.ArrowType = "arrow", "elbow"
		})}}, true},
		{"a curved line with points", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.ArrowType, e.Points = "line", "curved", []float64{1, 2}
		})}}, true},
		{"an elbow line", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.ArrowType = "line", "elbow"
		})}}, false},
		{"a rectangle with an arrow type", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.ArrowType = "curved"
		})}}, false},
		{"unknown arrow type", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.ArrowType = "arrow", "wiggly"
		})}}, false},
		{"unknown head", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.EndHead = "arrow", "star"
		})}}, false},
		{"a start head of none", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.StartHead = "arrow", "none"
		})}}, false},
		{"a head on a line", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.EndHead = "line", "arrow"
		})}}, false},
		{"points on a rectangle", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Points = []float64{1, 2}
		})}}, false},
		{"an arrow with too many points", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.Points = "arrow", make([]float64, 2*SketchboardMaxArrowPoints+2)
		})}}, false},
		{"an arrow with pressures", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.Points, e.Pressures = "arrow", []float64{1, 2}, []float64{0.5}
		})}}, false},
		{"nothing", SketchboardChange{}, false},
		{"unknown type", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Type = "video" })}}, false},
		{"unknown style", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Style = "" })}}, false},
		{"id with other characters", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.ID = "A/1" })}}, false},
		{"far away", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.X = math.MaxFloat64 })}}, false},
		{"stroke without points", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) { e.Type = "draw" })}}, false},
		{"too many points", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Type, e.Points = "draw", make([]float64, 2*SketchboardMaxPoints+2)
		})}}, false},
		{"too much text", SketchboardChange{Upsert: []*SketchElement{rect(func(e *SketchElement) {
			e.Text = strings.Repeat("a", SketchboardTextMaxLength+1)
		})}}, false},
		{"named twice", SketchboardChange{Upsert: []*SketchElement{rect(), rect()}}, false},
		{"both saved and removed", SketchboardChange{Upsert: []*SketchElement{rect()}, Remove: []string{"a1"}}, false},
		{"null element", SketchboardChange{Upsert: []*SketchElement{nil}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.change.Validate()
			if tt.valid {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, ErrSketchboardInvalid)
			}
		})
	}
}
