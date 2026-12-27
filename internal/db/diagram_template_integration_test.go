package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDiagramTemplates(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	user := insert(`INSERT INTO thunderdome.users (name, email, type, verified)
		VALUES ('t', 't@example.com', 'REGISTERED', true) RETURNING id`)
	source, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, user, "Source", thunderdome.DiagramData{
		Nodes: []thunderdome.DiagramNode{{ID: "a", Type: "rectangle", W: 10, H: 10, Color: "default", Text: "API",
			Link: &thunderdome.DiagramLink{Type: "item", ID: "x", Label: "A-1"}}},
		Edges: []thunderdome.DiagramEdge{},
	})
	require.NoError(t, err)

	assert.ErrorIs(t, diagrams.CreateDiagramTemplate(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, source.ID, user, "Theirs"),
		thunderdome.ErrDiagramNotFound, "only of the project's own diagrams")
	require.NoError(t, diagrams.CreateDiagramTemplate(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, user, "Web"))
	assert.ErrorIs(t, diagrams.CreateDiagramTemplate(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, user, "web"),
		thunderdome.ErrDiagramTemplateExists)

	list, err := diagrams.ListDiagramTemplates(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "API", list[0].Data.Nodes[0].Text)
	assert.Nil(t, list[0].Data.Nodes[0].Link, "links are left out")
	id := list[0].ID

	assert.ErrorIs(t, diagrams.RenameDiagramTemplate(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id, "Mine"),
		thunderdome.ErrDiagramTemplateNotFound)
	require.NoError(t, diagrams.RenameDiagramTemplate(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, "Services"))
	require.NoError(t, diagrams.DeleteDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID))
	list, err = diagrams.ListDiagramTemplates(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	require.Len(t, list, 1, "kept after the diagram is gone")
	assert.Equal(t, "Services", list[0].Name)

	assert.ErrorIs(t, diagrams.DeleteDiagramTemplate(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id), thunderdome.ErrDiagramTemplateNotFound)
	require.NoError(t, diagrams.DeleteDiagramTemplate(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id))
}
