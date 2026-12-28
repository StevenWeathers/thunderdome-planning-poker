package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCustomColors(t *testing.T) {
	values := []struct {
		color string
		valid bool
	}{
		{"red", true},
		{"#1a2b3c", true},
		{"#A1B2C3", true},
		{"#abc", false},
		{"#1a2b3c80", false},
		{"#1a2b3g", false},
		{"1a2b3c", false},
		{"url(#a)", false},
		{`#000000" onload="x`, false},
		{"#000000\n", false},
		{"rgb(0,0,0)", false},
	}

	places := map[string]func(color string) error{
		"shape color": func(color string) error {
			return (&DiagramData{Nodes: []DiagramNode{{ID: "a", Type: "rectangle", W: 1, H: 1, Color: color}}}).Validate()
		},
		"shape text color": func(color string) error {
			return (&DiagramData{Nodes: []DiagramNode{
				{ID: "a", Type: "rectangle", W: 1, H: 1, Color: "default", TextColor: color},
			}}).Validate()
		},
		"shape border color": func(color string) error {
			return (&DiagramData{Nodes: []DiagramNode{
				{ID: "a", Type: "rectangle", W: 1, H: 1, Color: "default", StrokeColor: color},
			}}).Validate()
		},
		"connector color and text color": func(color string) error {
			node := func(id string) DiagramNode {
				return DiagramNode{ID: id, Type: "rectangle", W: 1, H: 1, Color: "default"}
			}

			return (&DiagramData{Nodes: []DiagramNode{node("a"), node("b")}, Edges: []DiagramEdge{
				{ID: "e", From: "a", To: "b", Route: "elbow", Arrows: "end", Color: color, TextColor: color},
			}}).Validate()
		},
		"described shape and connector": func(color string) error {
			return DiagramSpec{
				Nodes: []DiagramSpecNode{{ID: "a", Type: "rectangle", Color: color}, {ID: "b", Type: "rectangle"}},
				Edges: []DiagramSpecEdge{{From: "a", To: "b", Color: color}},
			}.Validate()
		},
		"described border": func(color string) error {
			return DiagramSpec{Nodes: []DiagramSpecNode{{ID: "a", Type: "rectangle", StrokeColor: color}}}.Validate()
		},
		"sketch element": func(color string) error {
			return (&SketchElement{ID: "a", Type: "rect", Style: "clean", Color: color, Fill: color}).Validate()
		},
	}

	for place, validate := range places {
		for _, v := range values {
			t.Run(place+" "+v.color, func(t *testing.T) {
				if v.valid {
					assert.NoError(t, validate(v.color))
				} else {
					assert.Error(t, validate(v.color))
				}
			})
		}
	}
}
