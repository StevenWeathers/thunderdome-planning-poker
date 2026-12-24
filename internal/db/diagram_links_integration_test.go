package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDropForeignDiagramLinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	user := insert(`INSERT INTO thunderdome.users (name, email, type, verified)
		VALUES ('mine', 'mine@example.com', 'REGISTERED', true) RETURNING id`)
	here, err := diagrams.CreateDiagram(ctx, f.teamProject, user, "Here", thunderdome.DiagramData{})
	require.NoError(t, err)
	there, err := diagrams.CreateDiagram(ctx, f.soloProject, user, "There", thunderdome.DiagramData{})
	require.NoError(t, err)

	node := func(kind string, id string) thunderdome.DiagramNode {
		return thunderdome.DiagramNode{Link: &thunderdome.DiagramLink{Type: kind, ID: id}}
	}
	data := thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{
		node("diagram", here.ID), node("diagram", there.ID), node("workItem", here.ID), node("service", "nonsense"),
	}}
	require.NoError(t, diagrams.DropForeignDiagramLinks(ctx, f.teamProject, &data))

	assert.NotNil(t, data.Nodes[0].Link)
	assert.Nil(t, data.Nodes[1].Link, "of another project")
	assert.Nil(t, data.Nodes[2].Link, "not a work item")
	assert.Nil(t, data.Nodes[3].Link)
}
