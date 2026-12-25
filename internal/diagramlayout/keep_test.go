package diagramlayout

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestBuildKeepsPositions(t *testing.T) {
	at := func(v float64) *float64 { return &v }
	data, err := Build(thunderdome.DiagramSpec{
		Nodes: []thunderdome.DiagramSpecNode{
			{ID: "g", Type: "group", Text: "Back end"},
			{ID: "a", Type: "server", Parent: "g", X: at(500), Y: at(300)},
			{ID: "b", Type: "database", Parent: "g", X: at(800), Y: at(300), W: at(140)},
		},
		Edges: []thunderdome.DiagramSpecEdge{{From: "a", To: "b"}},
	})
	require.NoError(t, err)

	nodes := map[string]thunderdome.DiagramNode{}
	for _, n := range data.Nodes {
		nodes[n.ID] = n
	}
	assert.Equal(t, []float64{500, 300}, []float64{nodes["a"].X, nodes["a"].Y})
	assert.Equal(t, 140.0, nodes["b"].W)
	group := nodes["g"]
	for _, id := range []string{"a", "b"} {
		n := nodes[id]
		assert.True(t, group.X < n.X && group.Y < n.Y && group.X+group.W > n.X+n.W && group.Y+group.H > n.Y+n.H,
			"the group holds %s", id)
	}

	_, err = Build(thunderdome.DiagramSpec{
		Nodes: []thunderdome.DiagramSpecNode{{ID: "a", Type: "server", X: at(1e12), Y: at(0)}},
	})
	assert.ErrorIs(t, err, thunderdome.ErrDiagramInvalid)
}
