package thunderdome

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiagramDataApply(t *testing.T) {
	node := func(id string) DiagramNode {
		return DiagramNode{ID: id, Type: "rectangle", W: 10, H: 10, Color: "default"}
	}
	start := func() DiagramData {
		return DiagramData{
			Nodes: []DiagramNode{node("a"), node("b"), node("c")},
			Edges: []DiagramEdge{{ID: "e", From: "a", To: "b", Route: "elbow", Arrows: "end"}},
		}
	}
	ops := func(t *testing.T, raw string) []DiagramOp {
		var parsed []DiagramOp
		require.NoError(t, json.Unmarshal([]byte(raw), &parsed))

		return parsed
	}
	ids := func(d DiagramData) []string {
		out := make([]string, 0)
		for _, n := range d.Nodes {
			out = append(out, n.ID)
		}

		return out
	}

	t.Run("locks and unlocks shapes and connectors", func(t *testing.T) {
		d := start()
		_, err := d.Apply("n", ops(t, `[{"op":"set","id":"a","fields":{"locked":true}},
			{"op":"set","id":"e","fields":{"locked":true}}]`))
		require.NoError(t, err)
		assert.True(t, d.Nodes[0].Locked)
		assert.True(t, d.Edges[0].Locked)

		_, err = d.Apply("n", ops(t, `[{"op":"set","id":"a","fields":{"locked":null}}]`))
		require.NoError(t, err)
		assert.False(t, d.Nodes[0].Locked)
		assert.True(t, d.Edges[0].Locked)
	})

	t.Run("sets fields on their own and clears null ones", func(t *testing.T) {
		d := start()
		_, err := d.Apply("n", ops(t, `[{"op":"set","id":"a","fields":{"x":5,"group":"g"}},
			{"op":"set","id":"a","fields":{"color":"red"}}]`))
		require.NoError(t, err)
		assert.Equal(t, 5.0, d.Nodes[0].X)
		assert.Equal(t, "red", d.Nodes[0].Color)
		assert.Equal(t, "g", d.Nodes[0].Group)

		_, err = d.Apply("n", ops(t, `[{"op":"set","id":"a","fields":{"group":null}}]`))
		require.NoError(t, err)
		assert.Empty(t, d.Nodes[0].Group)
		assert.Equal(t, "red", d.Nodes[0].Color)
	})

	t.Run("passes over what was removed and drops its connectors", func(t *testing.T) {
		d := start()
		_, err := d.Apply("n", ops(t, `[{"op":"remove","id":"a"},{"op":"set","id":"a","fields":{"x":5}}]`))
		require.NoError(t, err)
		assert.Equal(t, []string{"b", "c"}, ids(d))
		assert.Empty(t, d.Edges)
	})

	t.Run("adds where asked, orders and renames", func(t *testing.T) {
		d := start()
		name, err := d.Apply("n", ops(t, `[{"op":"add","at":0,"node":{"id":"z","type":"table","w":10,"h":10,"color":"default"}},
			{"op":"order","ids":["c","z"]},{"op":"name","name":"  New  "}]`))
		require.NoError(t, err)
		assert.Equal(t, []string{"c", "a", "b", "z"}, ids(d))
		assert.Equal(t, "New", name)
	})

	for label, raw := range map[string]string{
		"no changes":     `[]`,
		"unknown change": `[{"op":"other"}]`,
		"a change of id": `[{"op":"set","id":"a","fields":{"id":"b"}}]`,
		"a bad value":    `[{"op":"set","id":"a","fields":{"color":"plaid"}}]`,
		"a wrong type":   `[{"op":"set","id":"a","fields":{"x":"left"}}]`,
		"a bad head":     `[{"op":"set","id":"e","fields":{"endHead":"star"}}]`,
		"a bad link":     `[{"op":"set","id":"a","fields":{"link":{"type":"url","id":"x","label":""}}}]`,
		"an empty name":  `[{"op":"name","name":" "}]`,
	} {
		t.Run("refuses "+label, func(t *testing.T) {
			d := start()
			_, err := d.Apply("n", ops(t, raw))
			assert.ErrorIs(t, err, ErrDiagramInvalid)
		})
	}
}

func TestDiagramCanvasOp(t *testing.T) {
	data := DiagramData{}
	set := func(field, value string) error {
		_, err := data.Apply("name", []DiagramOp{{Op: DiagramOpCanvas,
			Fields: map[string]json.RawMessage{field: json.RawMessage(value)}}})

		return err
	}

	require.NoError(t, set("background", `"blue"`))
	assert.Equal(t, "blue", data.Background)
	require.NoError(t, set("background", `""`))
	assert.Empty(t, data.Background)
	require.NoError(t, set("grid", `"lines"`))
	require.NoError(t, set("gridColor", `"green"`))
	assert.Equal(t, DiagramData{Nodes: []DiagramNode{}, Edges: []DiagramEdge{}, Grid: "lines", GridColor: "green"}, data)
	for field, value := range map[string]string{
		"background": `"plaid"`, "grid": `"hex"`, "gridColor": `"plaid"`, "nodes": `"blue"`,
	} {
		assert.ErrorIs(t, set(field, value), ErrDiagramInvalid)
		data = DiagramData{}
	}
	assert.ErrorIs(t, set("background", `3`), ErrDiagramInvalid)

	changes := CompareDiagrams("a", DiagramData{}, "a", DiagramData{Background: "gray"})
	assert.True(t, changes.Canvas)
}
