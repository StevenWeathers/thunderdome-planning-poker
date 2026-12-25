package sqlschema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestMerge(t *testing.T) {
	table := func(id string, x float64, text string) thunderdome.DiagramNode {
		return thunderdome.DiagramNode{ID: id, Type: "table", X: x, Y: 40, W: 200, H: 120, Text: text, Color: "blue"}
	}
	drawing := func() thunderdome.DiagramData {
		return thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{table("u", 0, "Users\nid int PK"), table("old", 300, "legacy\nid int")},
			Edges: []thunderdome.DiagramEdge{{ID: "e", From: "old", To: "u", Route: "elbow", Arrows: "end"}},
		}
	}
	const script = `CREATE TABLE users (id int PRIMARY KEY, email text);
		CREATE TABLE orders (id int PRIMARY KEY, user_id int NOT NULL REFERENCES users(id));`
	apply := func(t *testing.T, data thunderdome.DiagramData, merged Merged) thunderdome.DiagramData {
		t.Helper()
		require.NotEmpty(t, merged.Ops)
		_, err := data.Apply("d", merged.Ops)
		require.NoError(t, err)

		return data
	}

	t.Run("adds new tables beside those drawn, and joins them", func(t *testing.T) {
		merged, err := Parse(script).Merge(drawing(), MergeOptions{})
		require.NoError(t, err)
		data := apply(t, drawing(), merged)

		assert.Equal(t, []string{"orders"}, merged.Added)
		assert.Empty(t, merged.Updated)
		assert.Equal(t, 1, merged.Connectors)
		assert.Equal(t, []string{"legacy"}, merged.MissingTables)
		assert.Empty(t, merged.MissingConnectors)
		require.Len(t, data.Nodes, 3)
		assert.Equal(t, "Users\nid int PK", data.Nodes[0].Text)
		assert.GreaterOrEqual(t, data.Nodes[2].X, 620.0)
		assert.Equal(t, 40.0, data.Nodes[2].Y)
		require.Len(t, data.Edges, 2)
		assert.Equal(t, "u", data.Edges[1].From)
		assert.Equal(t, data.Nodes[2].ID, data.Edges[1].To)
	})

	t.Run("updates columns in place when asked, once", func(t *testing.T) {
		merged, err := Parse(script).Merge(drawing(), MergeOptions{UpdateColumns: true})
		require.NoError(t, err)
		data := apply(t, drawing(), merged)

		assert.Equal(t, []string{"users"}, merged.Updated)
		assert.Equal(t, "Users\nid int PK\nemail text", data.Nodes[0].Text)
		assert.Equal(t, 0.0, data.Nodes[0].X)
		assert.Equal(t, "blue", data.Nodes[0].Color)

		again, err := Parse(script).Merge(data, MergeOptions{UpdateColumns: true})
		require.NoError(t, err)
		assert.Empty(t, again.Ops)
	})

	t.Run("leaves a locked table", func(t *testing.T) {
		data := drawing()
		data.Nodes[0].Locked = true
		merged, err := Parse(script).Merge(data, MergeOptions{UpdateColumns: true})
		require.NoError(t, err)

		assert.Empty(t, merged.Updated)
	})

	t.Run("joins to a table that only the drawing has", func(t *testing.T) {
		merged, err := Parse(`CREATE TABLE public.orders (user_id int REFERENCES public.users(id));`).
			Merge(drawing(), MergeOptions{})
		require.NoError(t, err)
		data := apply(t, drawing(), merged)

		assert.Equal(t, 1, merged.Connectors)
		assert.Equal(t, "orders", title(data.Nodes[2].Text))
		assert.Equal(t, "u", data.Edges[1].From)
	})

	t.Run("lists connectors the script no longer has", func(t *testing.T) {
		data := drawing()
		data.Nodes[1].Text = "orders"
		merged, err := Parse(`CREATE TABLE users (id int); CREATE TABLE orders (id int);`).Merge(data, MergeOptions{})
		require.NoError(t, err)

		assert.Equal(t, []string{"orders → Users"}, merged.MissingConnectors)
		assert.Empty(t, merged.Ops)
	})

	t.Run("stops when the drawing would be too full", func(t *testing.T) {
		data := thunderdome.DiagramData{Nodes: make([]thunderdome.DiagramNode, thunderdome.DiagramMaxNodes)}
		_, err := Parse(script).Merge(data, MergeOptions{})

		assert.ErrorIs(t, err, ErrMergeFull)
	})
}
