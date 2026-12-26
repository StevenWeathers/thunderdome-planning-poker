package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/publiclink"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sketchboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSketchboardConnections(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	boards := &sketchboard.Service{DB: d.DB, Logger: d.Logger}
	wikis := &wiki.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	author := insert(`INSERT INTO thunderdome.users (name, type) VALUES ('person', 'REGISTERED') RETURNING id`)
	outsider := insert(`INSERT INTO thunderdome.users (name, type) VALUES ('other', 'REGISTERED') RETURNING id`)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, f.team, author)
	item := insert(`INSERT INTO thunderdome.project_item (project_id, item_key, rank, status_id, title, type_id, created_by)
		VALUES ($1, 'TEAM-1', '1', (SELECT id FROM thunderdome.item_status LIMIT 1), 'Checkout flow',
		(SELECT id FROM thunderdome.item_type WHERE type_key = 'bug' AND organization_id IS NULL), $2) RETURNING id`,
		f.teamProject, author)
	service := insert(`INSERT INTO thunderdome.catalog_service (name, team_id) VALUES ('Checkout', $1) RETURNING id`,
		f.team)
	exec(`INSERT INTO thunderdome.catalog_service_project (service_id, project_id) VALUES ($1, $2)`,
		service, f.teamProject)

	team := thunderdome.SketchboardScope{TeamID: f.team}
	project := thunderdome.SketchboardScope{ProjectID: f.teamProject}
	itemPath := "/projects/" + f.teamProject + "/items/" + item
	drawn := thunderdome.SketchboardContent{Elements: []*thunderdome.SketchElement{
		{ID: "a", Type: "rect", W: 10, H: 10, Link: itemPath, LinkLabel: "TEAM-1"},
		{ID: "b", Type: "rect", W: 10, H: 10, Link: "https://example.com"},
	}}
	teamBoard, err := boards.CreateSketchboard(ctx, team, author, thunderdome.SketchboardInput{Name: "Team"}, drawn)
	require.NoError(t, err)
	projectBoard, err := boards.CreateSketchboard(ctx, project, author,
		thunderdome.SketchboardInput{Name: "Project"}, drawn)
	require.NoError(t, err)

	t.Run("link targets", func(t *testing.T) {
		for kind, want := range map[string]string{
			thunderdome.SketchboardLinkWorkItem: itemPath,
			thunderdome.SketchboardLinkService:  "/team/" + f.team + "/services/" + service,
			thunderdome.SketchboardLinkBoard:    "/sketchboards/" + projectBoard.ID,
		} {
			found, err := boards.SketchboardLinkTargets(ctx, team, teamBoard.ID, author, kind, "")
			require.NoError(t, err)
			require.Len(t, found, 1, kind)
			assert.Equal(t, want, found[0].Path)
			assert.True(t, thunderdome.SketchboardAppLink(found[0].Path), found[0].Path)

			hidden, err := boards.SketchboardLinkTargets(ctx, team, teamBoard.ID, outsider, kind, "")
			require.NoError(t, err)
			assert.Empty(t, hidden, kind)
		}
		_, err := boards.SketchboardLinkTargets(ctx, team, teamBoard.ID, author,
			thunderdome.SketchboardLinkDiagram, "nothing")
		require.NoError(t, err)

		found, err := boards.FindSketchboard(ctx, projectBoard.ID, author)
		require.NoError(t, err)
		assert.Equal(t, "/api/projects/"+f.teamProject+"/sketchboards/"+projectBoard.ID, found.APIPath)
		_, err = boards.FindSketchboard(ctx, projectBoard.ID, outsider)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardNotFound)
	})

	t.Run("work items", func(t *testing.T) {
		listed, err := boards.ListItemSketchboards(ctx, f.teamProject, item)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.True(t, listed[0].OnShape)
		assert.False(t, listed[0].Attached)

		require.NoError(t, boards.AttachSketchboard(ctx, f.teamProject, item, projectBoard.ID, author))
		require.NoError(t, boards.AttachSketchboard(ctx, f.teamProject, item, projectBoard.ID, author))
		assert.ErrorIs(t, boards.AttachSketchboard(ctx, f.teamProject, item, teamBoard.ID, author),
			thunderdome.ErrSketchboardNotFound)
		listed, err = boards.ListItemSketchboards(ctx, f.teamProject, item)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.True(t, listed[0].Attached)
		require.NoError(t, boards.DetachSketchboard(ctx, f.teamProject, item, projectBoard.ID))
	})

	t.Run("wiki embeds", func(t *testing.T) {
		wikiID := insert(`INSERT INTO thunderdome.wiki (team_id) VALUES ($1) RETURNING id`, f.team)
		listed, err := wikis.Sketchboards(ctx, wikiID, author)
		require.NoError(t, err)
		require.Len(t, listed, 2)
		listed, err = wikis.Sketchboards(ctx, wikiID, outsider)
		require.NoError(t, err)
		assert.Empty(t, listed)
	})

	t.Run("public links", func(t *testing.T) {
		_, err := boards.CreateSketchboardShare(ctx, team, teamBoard.ID, 0)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardUnpublished)
		_, err = boards.PublishSketchboard(ctx, team, teamBoard.ID, author, "", teamBoard.Revision)
		require.NoError(t, err)
		_, err = boards.CreateSketchboardShare(ctx, team, teamBoard.ID, 9)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardVersionNotFound)
		token, err := boards.CreateSketchboardShare(ctx, team, teamBoard.ID, 0)
		require.NoError(t, err)

		shared, err := boards.GetSharedSketchboard(ctx, token)
		require.NoError(t, err)
		require.Len(t, shared.Content.Elements, 2)
		assert.Empty(t, shared.Content.Elements[0].Link)
		assert.Empty(t, shared.Content.Elements[0].LinkLabel)
		assert.Equal(t, "https://example.com", shared.Content.Elements[1].Link)

		links := &publiclink.Service{DB: d.DB}
		found, count, err := links.ListPublicLinks(ctx,
			thunderdome.PublicLinkFilter{Type: thunderdome.PublicLinkSketchboard}, 10, 0)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		assert.Equal(t, "Team", found[0].Name)
		require.NoError(t, links.LockPublicLink(ctx, thunderdome.PublicLinkSketchboard, teamBoard.ID, author, "no"))
		_, err = boards.GetSharedSketchboard(ctx, token)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardNotFound)
		_, err = boards.CreateSketchboardShare(ctx, team, teamBoard.ID, 0)
		assert.ErrorIs(t, err, thunderdome.ErrPublicLinkLocked)
		require.NoError(t, links.UnlockPublicLink(ctx, thunderdome.PublicLinkSketchboard, teamBoard.ID))
		require.NoError(t, boards.DeleteSketchboardShare(ctx, team, teamBoard.ID))
		_, err = boards.GetSharedSketchboard(ctx, token)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardNotFound)
	})
}
