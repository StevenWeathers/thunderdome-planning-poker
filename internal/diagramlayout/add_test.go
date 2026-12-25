package diagramlayout

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestAdd(t *testing.T) {
	data := thunderdome.DiagramData{
		Nodes: []thunderdome.DiagramNode{
			{ID: "a", Type: "server", X: 100, Y: 50, W: 160, H: 80, Text: "API", Color: "blue"},
			{ID: "d", Type: "database", X: 100, Y: 200, W: 120, H: 100, Text: "Orders", Color: "default"},
		},
		Edges: []thunderdome.DiagramEdge{{ID: "e", From: "a", To: "d", Route: "elbow", Arrows: "end"}},
	}
	spec := thunderdome.DiagramSpec{
		Nodes: []thunderdome.DiagramSpecNode{
			{ID: "1", Type: "rectangle", Text: "api"}, {ID: "2", Type: "database", Text: "Orders"},
			{ID: "3", Type: "rectangle", Text: "Queue"}, {ID: "4", Type: "table", Text: "API\nid int"},
		},
		Edges: []thunderdome.DiagramSpecEdge{{From: "2", To: "1"}, {From: "1", To: "3", Text: "jobs"}},
	}

	added, err := Add(data, spec)
	require.NoError(t, err)

	assert.Equal(t, 2, added.Kept, "known by their first line, whatever their shape")
	assert.Equal(t, 2, added.Shapes, "one shape drawn stands for one described")
	assert.Equal(t, 1, added.Connectors, "the two already joined are left")
	require.Len(t, added.Ops, 3)
	for _, op := range added.Ops[:2] {
		assert.GreaterOrEqual(t, op.Node.X, 380.0, "beside what is drawn")
	}
	assert.Equal(t, "a", added.Ops[2].Edge.From)

	_, err = data.Apply("name", added.Ops)
	require.NoError(t, err)
	require.NoError(t, data.Validate())

	full := thunderdome.DiagramData{Nodes: make([]thunderdome.DiagramNode, thunderdome.DiagramMaxNodes)}
	_, err = Add(full, spec)
	assert.ErrorIs(t, err, ErrFull)
}
