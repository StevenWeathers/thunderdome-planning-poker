package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sketchboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSketchboardOrganizing(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	boards := &sketchboard.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	org, team, project := thunderdome.SketchboardScope{OrganizationID: f.org},
		thunderdome.SketchboardScope{TeamID: f.team}, thunderdome.SketchboardScope{ProjectID: f.teamProject}
	create := func(t *testing.T, scope thunderdome.SketchboardScope, name string, text string) string {
		b, err := boards.CreateSketchboard(ctx, scope, author, thunderdome.SketchboardInput{Name: name},
			thunderdome.SketchboardContent{Background: "blue", Elements: []*thunderdome.SketchElement{
				{ID: "a", Type: "text", Style: "clean", Text: text},
			}})
		require.NoError(t, err)
		return b.ID
	}
	names := func(list []*thunderdome.Sketchboard) []string {
		found := make([]string, len(list))
		for i, b := range list {
			found[i] = b.Name
		}
		return found
	}

	t.Run("searches names, descriptions and writing as they are written", func(t *testing.T) {
		create(t, team, "Checkout flow", "pay by card")
		create(t, team, "Other", "100% done")

		for search, want := range map[string][]string{
			"checkout": {"Checkout flow"}, "BY CARD": {"Checkout flow"}, "0%": {"Other"}, "_": {}, "nothing": {},
		} {
			found, err := boards.ListSketchboards(ctx, team, author, search)
			require.NoError(t, err)
			assert.Equal(t, want, names(found), search)
		}
	})

	t.Run("favorites are each person's own", func(t *testing.T) {
		id := create(t, team, "Liked", "")
		require.NoError(t, boards.SetSketchboardFavorite(ctx, team, id, author, true))
		require.NoError(t, boards.SetSketchboardFavorite(ctx, team, id, author, true))

		mine, err := boards.ListSketchboards(ctx, team, author, "Liked")
		require.NoError(t, err)
		assert.True(t, mine[0].Favorite)
		marked, err := boards.IsSketchboardFavorite(ctx, team, id, author)
		require.NoError(t, err)
		assert.True(t, marked)
		theirs, err := boards.ListSketchboards(ctx, team, insertUser(t, d), "Liked")
		require.NoError(t, err)
		assert.False(t, theirs[0].Favorite)
		assert.ErrorIs(t, boards.SetSketchboardFavorite(ctx, org, id, author, true), thunderdome.ErrSketchboardNotFound)
	})

	t.Run("labels and templates are seen by those under their owner", func(t *testing.T) {
		above, err := boards.CreateSketchboardLabel(ctx, org, "Wireframe", "blue")
		require.NoError(t, err)
		own, err := boards.CreateSketchboardLabel(ctx, project, "Draft", "gray")
		require.NoError(t, err)
		_, err = boards.CreateSketchboardLabel(ctx, project, "draft", "gray")
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardLabelExists)

		seen, err := boards.ListSketchboardLabels(ctx, project)
		require.NoError(t, err)
		require.Len(t, seen, 2)
		assert.False(t, seen[0].Inherited)
		assert.True(t, seen[1].Inherited)
		fromAbove, err := boards.ListSketchboardLabels(ctx, org)
		require.NoError(t, err)
		assert.Len(t, fromAbove, 1)
		assert.ErrorIs(t, boards.UpdateSketchboardLabel(ctx, project, above.ID, "Mine", "red"),
			thunderdome.ErrSketchboardLabelNotFound)
		assert.ErrorIs(t, boards.DeleteSketchboardLabel(ctx, org, own.ID), thunderdome.ErrSketchboardLabelNotFound)

		id := create(t, project, "Labelled", "")
		require.NoError(t, boards.SetSketchboardLabels(ctx, project, id, []string{above.ID, own.ID}))
		// an organization board can't carry a project's label
		orgBoard := create(t, org, "Org board", "")
		require.NoError(t, boards.SetSketchboardLabels(ctx, org, orgBoard, []string{own.ID}))
		found, err := boards.ListSketchboards(ctx, org, author, "Org board")
		require.NoError(t, err)
		assert.Empty(t, found[0].Labels)

		template, err := boards.CreateSketchboardTemplate(ctx, org, author, "Screen", orgBoard)
		require.NoError(t, err)
		_, err = boards.CreateSketchboardTemplate(ctx, org, author, "screen", orgBoard)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardTemplateExists)
		content, owner, err := boards.GetSketchboardTemplate(ctx, project, template.ID)
		require.NoError(t, err)
		assert.Equal(t, org, owner)
		assert.Equal(t, "blue", content.Background)
		assert.Len(t, content.Elements, 1)
		assert.ErrorIs(t, boards.DeleteSketchboardTemplate(ctx, project, template.ID),
			thunderdome.ErrSketchboardTemplateNotFound)

		// moved to where the project's label isn't seen, only the organization's stays
		require.NoError(t, boards.MoveSketchboard(ctx, project, id, org, author, nil))
		moved, err := boards.ListSketchboards(ctx, org, author, "Labelled")
		require.NoError(t, err)
		require.Len(t, moved, 1)
		assert.Equal(t, []string{above.ID}, moved[0].Labels)
		_, err = boards.GetSketchboard(ctx, project, id, 0)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardNotFound)
	})

	t.Run("a move names pictures by their copies", func(t *testing.T) {
		from, to := "0f8fad5b-d9cb-469f-a165-70867728950e", "7c9e6679-7425-40de-944b-e07fc1f90ae7"
		b, err := boards.CreateSketchboard(ctx, team, author, thunderdome.SketchboardInput{Name: "Pictured"},
			thunderdome.SketchboardContent{Elements: []*thunderdome.SketchElement{
				{ID: "i", Type: "image", Style: "clean", Image: from},
			}})
		require.NoError(t, err)
		require.NoError(t, boards.MoveSketchboard(ctx, team, b.ID, org, author, map[string]string{from: to}))

		moved, err := boards.GetSketchboard(ctx, org, b.ID, 0)
		require.NoError(t, err)
		assert.Equal(t, to, moved.Elements[0].Image)
	})

	t.Run("targets are what the person belongs to or admins", func(t *testing.T) {
		person := insertUser(t, d)
		targets, err := boards.SketchboardTargets(ctx, person)
		require.NoError(t, err)
		assert.Empty(t, targets)

		insertID(t, d, `INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
			VALUES ($1, $2, 'ADMIN') RETURNING user_id`, f.org, person)
		targets, err = boards.SketchboardTargets(ctx, person)
		require.NoError(t, err)
		found := make(map[string]bool)
		for _, target := range targets {
			found[target.Kind+" "+target.ID] = true
		}
		for _, want := range []string{
			"organization " + f.org, "department " + f.dept, "team " + f.team, "project " + f.teamProject,
		} {
			assert.True(t, found[want], want)
		}
	})
}
