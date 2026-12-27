package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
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
	here, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, user, "Here", thunderdome.DiagramData{})
	require.NoError(t, err)
	there, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, user, "There", thunderdome.DiagramData{})
	require.NoError(t, err)

	node := func(kind string, id string) thunderdome.DiagramNode {
		return thunderdome.DiagramNode{Link: &thunderdome.DiagramLink{Type: kind, ID: id}}
	}
	data := thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{
		node("diagram", here.ID), node("diagram", there.ID), node("workItem", here.ID), node("service", "nonsense"),
	}}
	require.NoError(t, diagrams.DropForeignDiagramLinks(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, &data))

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
	source, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, user, "Source", thunderdome.DiagramData{
		Nodes: []thunderdome.DiagramNode{{ID: "a", Type: "image", W: 10, H: 10, Color: "default", Image: image}},
	})
	require.NoError(t, err)
	imageProject := func(id string) (project string) {
		require.NoError(t, d.DB.QueryRow(
			`SELECT project_id FROM thunderdome.project_image WHERE id = $1`, id).Scan(&project))
		return project
	}

	// the images are copied first, as the handlers do
	copies := copyProjectImages(t, d, f.teamProject, f.soloProject, user, image)
	cloned, err := diagrams.CloneDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, user, thunderdome.DiagramScope{ProjectID: f.soloProject}, "Copy", 0, copies)
	require.NoError(t, err)
	copied := cloned.Data.Nodes[0].Image
	assert.NotEqual(t, image, copied)
	assert.Equal(t, f.soloProject, imageProject(copied))

	shown, err := diagrams.DiagramImages(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{image}, shown)
	copies = copyProjectImages(t, d, f.teamProject, f.soloProject, user, shown...)
	require.NoError(t, diagrams.MoveDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, thunderdome.DiagramScope{ProjectID: f.soloProject}, copies))
	moved, err := diagrams.GetDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, source.ID)
	require.NoError(t, err)
	assert.NotEqual(t, image, moved.Data.Nodes[0].Image)
	assert.Equal(t, f.soloProject, imageProject(moved.Data.Nodes[0].Image))

	data := thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{{Image: copied}, {Image: image}}}
	require.NoError(t, diagrams.DropForeignDiagramLinks(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, &data))
	assert.Equal(t, copied, data.Nodes[0].Image)
	assert.Empty(t, data.Nodes[1].Image, "of another project")
}

// copyProjectImages copies images to another project, giving each copy's ID by the original's
func copyProjectImages(t *testing.T, d *db.Service, from string, to string, userID string,
	images ...string) map[string]string {
	t.Helper()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger}
	copies := make(map[string]string)
	for _, id := range images {
		image, err := items.GetImage(context.Background(), from, id)
		require.NoError(t, err)
		copies[id], err = items.CreateImage(context.Background(), to, userID, *image, 1<<20)
		require.NoError(t, err)
	}

	return copies
}
