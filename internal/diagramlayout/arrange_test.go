package diagramlayout

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestArrange(t *testing.T) {
	node := func(id string, x float64, y float64) thunderdome.DiagramNode {
		return thunderdome.DiagramNode{ID: id, Type: "server", X: x, Y: y, W: 160, H: 80, Color: "default"}
	}
	edge := func(id string, from string, to string) thunderdome.DiagramEdge {
		return thunderdome.DiagramEdge{ID: id, From: from, To: to, Route: "elbow", Arrows: "end"}
	}
	arranged := func(t *testing.T, data thunderdome.DiagramData, ids ...string) map[string]thunderdome.DiagramNode {
		t.Helper()
		ops := Arrange(data, ids)
		if len(ops) > 0 {
			_, err := data.Apply("d", ops)
			require.NoError(t, err)
		}
		found := make(map[string]thunderdome.DiagramNode)
		for _, n := range data.Nodes {
			found[n.ID] = n
		}

		return found
	}

	t.Run("sets connected shapes in columns, and is then still", func(t *testing.T) {
		data := thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{node("c", 0, 13), node("a", 500, 300), node("b", 90, 600)},
			Edges: []thunderdome.DiagramEdge{edge("1", "a", "b"), edge("2", "b", "c")},
		}
		data.Edges[0].Points = []thunderdome.DiagramPoint{{X: 1, Y: 2}}
		data.Edges[0].FromSide = "top"
		n := arranged(t, data)

		assert.Less(t, n["a"].X, n["b"].X)
		assert.Less(t, n["b"].X, n["c"].X)
		assert.Equal(t, n["a"].Y, n["c"].Y)
		assert.Equal(t, 0.0, n["a"].X)
		assert.Equal(t, 160.0, n["a"].W)
		data.Nodes = []thunderdome.DiagramNode{n["c"], n["a"], n["b"]}
		assert.Empty(t, Arrange(data, nil))
	})

	t.Run("clears bends and sides", func(t *testing.T) {
		data := thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{node("a", 500, 0), node("b", 0, 0)},
			Edges: []thunderdome.DiagramEdge{edge("1", "a", "b")},
		}
		data.Edges[0].Points = []thunderdome.DiagramPoint{{X: 1, Y: 2}}
		data.Edges[0].ToSide = "top"
		_, err := data.Apply("d", Arrange(data, nil))
		require.NoError(t, err)

		assert.Empty(t, data.Edges[0].Points)
		assert.Empty(t, data.Edges[0].ToSide)
	})

	t.Run("moves only those named", func(t *testing.T) {
		data := thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{node("a", 500, 500), node("b", 100, 500), node("other", 900, 900)},
			Edges: []thunderdome.DiagramEdge{edge("1", "a", "b")},
		}
		n := arranged(t, data, "a", "b")

		assert.Equal(t, 100.0, n["a"].X)
		assert.Greater(t, n["b"].X, n["a"].X)
		assert.Equal(t, 900.0, n["other"].X)
	})

	t.Run("leaves locked shapes, clear of the others", func(t *testing.T) {
		locked := node("l", 0, 0)
		locked.Locked = true
		data := thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{locked, node("a", 0, 0), node("b", 300, 40)},
		}
		n := arranged(t, data)

		assert.Equal(t, 0.0, n["l"].Y)
		assert.GreaterOrEqual(t, n["a"].Y, 80.0)
		assert.GreaterOrEqual(t, n["b"].Y, 80.0)
	})

	t.Run("keeps what is in a boundary inside it, growing it when it must", func(t *testing.T) {
		group := node("g", 0, 0)
		group.Type, group.W, group.H = "group", 250, 400
		data := thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{group, node("a", 20, 50), node("b", 20, 200), node("out", 600, 0)},
			Edges: []thunderdome.DiagramEdge{edge("1", "a", "b"), edge("2", "b", "out")},
		}
		n := arranged(t, data)

		for _, id := range []string{"a", "b"} {
			assert.GreaterOrEqual(t, n[id].X, n["g"].X)
			assert.LessOrEqual(t, n[id].X+n[id].W, n["g"].X+n["g"].W)
			assert.LessOrEqual(t, n[id].Y+n[id].H, n["g"].Y+n["g"].H)
		}
		assert.Greater(t, n["g"].W, 250.0)
		assert.Equal(t, 400.0, n["g"].H)
		assert.GreaterOrEqual(t, n["out"].X, n["g"].X+n["g"].W)
	})

	t.Run("moves grouped shapes as one", func(t *testing.T) {
		a, b := node("a", 500, 0), node("b", 500, 100)
		a.Group, b.Group = "g", "g"
		data := thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{a, b, node("c", 0, 0)},
			Edges: []thunderdome.DiagramEdge{edge("1", "a", "c")},
		}
		n := arranged(t, data)

		assert.Equal(t, n["a"].X, n["b"].X)
		assert.Equal(t, 100.0, n["b"].Y-n["a"].Y)
		assert.Less(t, n["a"].X, n["c"].X)
	})

	t.Run("leaves lanes and what is in them", func(t *testing.T) {
		lane := node("lane", 0, 0)
		lane.Type, lane.W, lane.H = "lane", 800, 200
		data := thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{lane, node("a", 500, 40), node("b", 40, 40)},
			Edges: []thunderdome.DiagramEdge{edge("1", "a", "b")},
		}

		assert.Empty(t, Arrange(data, nil))
	})
}
