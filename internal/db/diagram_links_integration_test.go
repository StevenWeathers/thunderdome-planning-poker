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

func TestDiagramImagesFollowDiagrams(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	user := insert(`INSERT INTO thunderdome.users (name, email, type, verified)
		VALUES ('mine', 'mine@example.com', 'REGISTERED', true) RETURNING id`)
	image := insert(`INSERT INTO thunderdome.project_image (project_id, created_by, content_type, size, data)
		VALUES ($1, $2, 'image/png', 1, '\x00') RETURNING id`, f.teamProject, user)
	source, err := diagrams.CreateDiagram(ctx, f.teamProject, user, "Source", thunderdome.DiagramData{
		Nodes: []thunderdome.DiagramNode{{ID: "a", Type: "image", W: 10, H: 10, Color: "default", Image: image}},
	})
	require.NoError(t, err)
	imageProject := func(id string) (project string) {
		require.NoError(t, d.DB.QueryRow(
			`SELECT project_id FROM thunderdome.project_image WHERE id = $1`, id).Scan(&project))
		return project
	}

	cloned, err := diagrams.CloneDiagram(ctx, f.teamProject, source.ID, user, f.soloProject, "Copy", 0)
	require.NoError(t, err)
	copied := cloned.Data.Nodes[0].Image
	assert.NotEqual(t, image, copied)
	assert.Equal(t, f.soloProject, imageProject(copied))

	require.NoError(t, diagrams.MoveDiagram(ctx, f.teamProject, source.ID, f.soloProject))
	moved, err := diagrams.GetDiagram(ctx, f.soloProject, source.ID)
	require.NoError(t, err)
	assert.NotEqual(t, image, moved.Data.Nodes[0].Image)
	assert.Equal(t, f.soloProject, imageProject(moved.Data.Nodes[0].Image))

	data := thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{{Image: copied}, {Image: image}}}
	require.NoError(t, diagrams.DropForeignDiagramLinks(ctx, f.soloProject, &data))
	assert.Equal(t, copied, data.Nodes[0].Image)
	assert.Empty(t, data.Nodes[1].Image, "of another project")
}
