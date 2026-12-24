package thunderdome

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiagramDataValidate(t *testing.T) {
	node := func(id string) DiagramNode {
		return DiagramNode{ID: id, Type: "database", W: 100, H: 60, Color: "default"}
	}
	edge := func(from string, to string) DiagramEdge {
		return DiagramEdge{ID: "e", From: from, To: to, Route: "elbow", Arrows: "end"}
	}
	changed := func(change func(n *DiagramNode)) DiagramData {
		n := node("a")
		change(&n)
		return DiagramData{Nodes: []DiagramNode{n}}
	}

	tests := []struct {
		name  string
		data  DiagramData
		valid bool
	}{
		{"empty", DiagramData{}, true},
		{"connected", DiagramData{Nodes: []DiagramNode{node("a"), node("b")}, Edges: []DiagramEdge{edge("a", "b")}}, true},
		{"unknown shape", changed(func(n *DiagramNode) { n.Type = "iframe" }), false},
		{"unknown color", changed(func(n *DiagramNode) { n.Color = `red" onload="x` }), false},
		{"no id", changed(func(n *DiagramNode) { n.ID = "" }), false},
		{"no size", changed(func(n *DiagramNode) { n.W = 0 }), false},
		{"off the canvas", changed(func(n *DiagramNode) { n.X = math.Inf(1) }), false},
		{"long label", changed(func(n *DiagramNode) { n.Text = strings.Repeat("é", DiagramTextMaxLength+1) }), false},
		{"repeated id", DiagramData{Nodes: []DiagramNode{node("a"), node("a")}}, false},
		{"connector to nothing", DiagramData{Nodes: []DiagramNode{node("a")}, Edges: []DiagramEdge{edge("a", "z")}}, false},
		{"connector to itself", DiagramData{Nodes: []DiagramNode{node("a")}, Edges: []DiagramEdge{edge("a", "a")}}, false},
		{"too many shapes", DiagramData{Nodes: make([]DiagramNode, DiagramMaxNodes+1)}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.data.Validate()
			if !tt.valid {
				assert.ErrorIs(t, err, ErrDiagramInvalid)
				return
			}
			assert.NoError(t, err)
			assert.NotNil(t, tt.data.Nodes)
			assert.NotNil(t, tt.data.Edges)
		})
	}
}

func TestNormalizeDiagramName(t *testing.T) {
	name, err := NormalizeDiagramName("  Checkout  ")
	assert.NoError(t, err)
	assert.Equal(t, "Checkout", name)

	for _, invalid := range []string{"   ", strings.Repeat("a", DiagramNameMaxLength+1)} {
		_, err := NormalizeDiagramName(invalid)
		assert.ErrorIs(t, err, ErrDiagramInvalid)
	}
}
