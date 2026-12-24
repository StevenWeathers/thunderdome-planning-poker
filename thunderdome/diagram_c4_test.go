package thunderdome

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiagramC4(t *testing.T) {
	data := DiagramData{
		Nodes: []DiagramNode{
			{ID: "v", Type: "c4Boundary", W: 440, H: 320, Color: "default", Text: "Shop", Tech: "Software System"},
			{ID: "a", Type: "c4Person", W: 180, H: 170, Color: "default", Text: "Customer"},
			{ID: "b", Type: "c4Database", W: 200, H: 140, Color: "default", Text: "Orders", Tech: "PostgreSQL"},
		},
		Edges: []DiagramEdge{{ID: "e", From: "a", To: "b", Route: "elbow", Arrows: "end", Tech: "HTTPS"}},
	}
	require.NoError(t, data.Validate())
	assert.True(t, IsDiagramContainer("c4Boundary"))

	// what is changed together keeps the technology
	_, err := data.Apply("C4", []DiagramOp{
		{Op: DiagramOpSet, ID: "b", Fields: map[string]json.RawMessage{"tech": json.RawMessage(`"MySQL"`)}},
		{Op: DiagramOpSet, ID: "e", Fields: map[string]json.RawMessage{"tech": json.RawMessage(`null`)}},
	})
	require.NoError(t, err)
	assert.Equal(t, "MySQL", data.Nodes[2].Tech)
	assert.Empty(t, data.Edges[0].Tech)

	data.Nodes[0].Tech = strings.Repeat("x", DiagramNameMaxLength+1)
	assert.ErrorIs(t, data.Validate(), ErrDiagramInvalid)
}
