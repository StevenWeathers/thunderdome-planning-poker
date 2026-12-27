package diagramlayout_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type node = thunderdome.DiagramSpecNode
type edge = thunderdome.DiagramSpecEdge

func byID(data thunderdome.DiagramData) map[string]thunderdome.DiagramNode {
	found := make(map[string]thunderdome.DiagramNode, len(data.Nodes))
	for _, n := range data.Nodes {
		found[n.ID] = n
	}

	return found
}

// noOverlap checks that no two shapes cover each other, but for those inside a group
func noOverlap(t *testing.T, data thunderdome.DiagramData, parents map[string]string) {
	t.Helper()
	holds := func(outer string, inner string) bool {
		for id := parents[inner]; id != ""; id = parents[id] {
			if id == outer {
				return true
			}
		}

		return false
	}
	for i, a := range data.Nodes {
		for _, b := range data.Nodes[i+1:] {
			if holds(a.ID, b.ID) || holds(b.ID, a.ID) {
				continue
			}
			apart := a.X+a.W <= b.X || b.X+b.W <= a.X || a.Y+a.H <= b.Y || b.Y+b.H <= a.Y
			assert.True(t, apart, "%s %+v overlaps %s %+v", a.ID, a, b.ID, b)
		}
	}
}

func TestBuild(t *testing.T) {
	t.Run("sets what follows to the right", func(t *testing.T) {
		data, err := diagramlayout.Build(thunderdome.DiagramSpec{
			Nodes: []node{{ID: "a", Type: "browser"}, {ID: "b", Type: "server"}, {ID: "c", Type: "database"},
				{ID: "alone", Type: "note"}},
			Edges: []edge{{From: "a", To: "b"}, {From: "b", To: "c"}},
		})
		require.NoError(t, err)

		found := byID(data)
		assert.Less(t, found["a"].X+found["a"].W, found["b"].X)
		assert.Less(t, found["b"].X+found["b"].W, found["c"].X)
		assert.Equal(t, "elbow", data.Edges[0].Route)
		noOverlap(t, data, nil)
	})

	t.Run("lays out loops", func(t *testing.T) {
		data, err := diagramlayout.Build(thunderdome.DiagramSpec{
			Nodes: []node{{ID: "a", Type: "server"}, {ID: "b", Type: "server"}, {ID: "c", Type: "server"}},
			Edges: []edge{{From: "a", To: "b"}, {From: "b", To: "c"}, {From: "c", To: "a"}, {From: "b", To: "a"}},
		})
		require.NoError(t, err)
		noOverlap(t, data, nil)
	})

	t.Run("draws groups around what is in them, under it", func(t *testing.T) {
		parents := map[string]string{"api": "vpc", "db": "private", "private": "vpc"}
		data, err := diagramlayout.Build(thunderdome.DiagramSpec{
			Nodes: []node{{ID: "api", Type: "server", Parent: "vpc"}, {ID: "db", Type: "database", Parent: "private"},
				{ID: "private", Type: "group", Text: "Private", Parent: "vpc"}, {ID: "vpc", Type: "group", Text: "VPC"},
				{ID: "web", Type: "browser"}},
			Edges: []edge{{From: "web", To: "api"}, {From: "api", To: "db"}},
		})
		require.NoError(t, err)

		assert.Equal(t, "vpc", data.Nodes[0].ID)
		assert.Equal(t, "private", data.Nodes[1].ID)
		found := byID(data)
		for inner, outer := range parents {
			in, out := found[inner], found[outer]
			assert.True(t, in.X > out.X && in.Y > out.Y && in.X+in.W < out.X+out.W && in.Y+in.H < out.Y+out.H,
				"%s is not inside %s", inner, outer)
		}
		assert.Less(t, found["web"].X+found["web"].W, found["vpc"].X)
		noOverlap(t, data, parents)
	})

	t.Run("sizes tables to their columns and splits tall columns", func(t *testing.T) {
		spec := thunderdome.DiagramSpec{Nodes: []node{{ID: "users", Type: "table",
			Text: "users\nid uuid PK\na_column_with_a_rather_long_name timestamptz\nname text\nemail text\nrole text"}}}
		for i := range 60 {
			id := fmt.Sprintf("t%d", i)
			spec.Nodes = append(spec.Nodes, node{ID: id, Type: "table", Text: id + "\nid uuid PK\nuser_id uuid FK"})
			spec.Edges = append(spec.Edges, edge{From: "users", To: id})
		}
		data, err := diagramlayout.Build(spec)
		require.NoError(t, err)

		users := byID(data)["users"]
		assert.Greater(t, users.W, 300.0)
		assert.Greater(t, users.H, 100.0)
		for _, n := range data.Nodes {
			assert.Less(t, n.Y, 3000.0)
		}
		noOverlap(t, data, nil)
	})

	t.Run("lays out C4 elements inside their boundary", func(t *testing.T) {
		data, err := diagramlayout.Build(thunderdome.DiagramSpec{
			Nodes: []node{{ID: "shop", Type: "c4Boundary", Text: "Shop", Tech: "Software System"},
				{ID: "api", Type: "c4Container", Text: "API", Tech: "Go", Parent: "shop",
					Caption: strings.Repeat("Takes orders and payments. ", 6)}},
			Edges: []edge{},
		})
		require.NoError(t, err)

		found := byID(data)
		assert.Equal(t, "Go", found["api"].Tech)
		assert.Greater(t, found["api"].H, 120.0)
		// its title has two lines
		assert.GreaterOrEqual(t, found["api"].Y-found["shop"].Y, 70.0)
	})

	t.Run("says what is wrong", func(t *testing.T) {
		for want, spec := range map[string]thunderdome.DiagramSpec{
			`shape "a": has the unknown type "blob"`: {Nodes: []node{{ID: "a", Type: "blob"}}},
			`shape "a": is inside "b", which is not a group or lane`: {Nodes: []node{
				{ID: "a", Type: "server", Parent: "b"}, {ID: "b", Type: "server"}}},
			`shape "a": is inside itself`: {Nodes: []node{{ID: "a", Type: "group", Parent: "a"}}},
			`connector 1 from "a" to "z": must join two shapes of the diagram`: {
				Nodes: []node{{ID: "a", Type: "server"}}, Edges: []edge{{From: "a", To: "z"}}},
		} {
			_, err := diagramlayout.Build(spec)
			require.ErrorIs(t, err, thunderdome.ErrDiagramInvalid)
			assert.EqualError(t, err, want)
		}
	})
}

func TestBuildDrawsTheStartAndEndOfStatesAsDots(t *testing.T) {
	data, err := diagramlayout.Build(thunderdome.DiagramSpec{Nodes: []thunderdome.DiagramSpecNode{
		{ID: "a", Type: "ellipse", Text: thunderdome.DiagramStartMark},
		{ID: "b", Type: "ellipse", Text: thunderdome.DiagramEndMark},
		{ID: "c", Type: "ellipse", Text: "Done"},
	}})
	require.NoError(t, err)
	sizes := map[string][2]float64{}
	for _, n := range data.Nodes {
		sizes[n.ID] = [2]float64{n.W, n.H}
	}
	assert.Equal(t, map[string][2]float64{"a": {60, 60}, "b": {60, 60}, "c": {160, 80}}, sizes)
}
