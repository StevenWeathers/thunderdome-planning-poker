package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestItemViewsAndReporterFilter(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	alice, bob := insertUser(t, d), insertUser(t, d)
	for _, id := range []string{alice, bob} {
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
	}

	t.Run("items are filtered by who reported them", func(t *testing.T) {
		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		task := findLookup(lookups.Types, "task").ID

		first, err := items.CreateItem(ctx, f.teamProject, alice, thunderdome.ItemInput{Title: "By Alice", TypeID: task})
		require.NoError(t, err)
		_, err = items.CreateItem(ctx, f.teamProject, bob, thunderdome.ItemInput{Title: "By Bob", TypeID: task})
		require.NoError(t, err)

		found, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{ReporterID: alice}, 50, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, count)
		assert.Equal(t, first.ID, found[0].ID)

		_, count, err = items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{}, 50, 0)
		require.NoError(t, err)
		assert.Equal(t, 2, count)
	})

	t.Run("views are kept for the person who saved them", func(t *testing.T) {
		input := thunderdome.ItemViewInput{Name: "Mine", Filters: map[string]string{"assigneeId": alice, "label": "api"}}
		view, err := items.CreateItemView(ctx, f.teamProject, alice, input)
		require.NoError(t, err)
		assert.Equal(t, input.Filters, view.Filters)

		_, err = items.CreateItemView(ctx, f.teamProject, alice, thunderdome.ItemViewInput{
			Name: "MINE", Filters: map[string]string{"label": "x"},
		})
		assert.ErrorIs(t, err, thunderdome.ErrItemViewExists, "a name taken in another case is taken")

		_, err = items.CreateItemView(ctx, f.teamProject, bob, input)
		assert.NoError(t, err, "another person may use the same name")

		views, err := items.ListItemViews(ctx, f.teamProject, alice)
		require.NoError(t, err)
		require.Len(t, views, 1)
		assert.Equal(t, view.ID, views[0].ID)

		other, err := items.ListItemViews(ctx, f.teamProject, insertUser(t, d))
		require.NoError(t, err)
		assert.Empty(t, other)

		renamed, err := items.UpdateItemView(ctx, f.teamProject, alice, view.ID, thunderdome.ItemViewInput{
			Name: "Mine, flagged", Filters: map[string]string{"flagged": "true"},
		})
		require.NoError(t, err)
		assert.Equal(t, "Mine, flagged", renamed.Name)
		assert.Equal(t, map[string]string{"flagged": "true"}, renamed.Filters)

		_, err = items.UpdateItemView(ctx, f.teamProject, bob, view.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrItemViewNotFound, "not theirs")
		assert.ErrorIs(t, items.DeleteItemView(ctx, f.teamProject, bob, view.ID), thunderdome.ErrItemViewNotFound)
		assert.ErrorIs(t, items.DeleteItemView(ctx, f.soloProject, alice, view.ID), thunderdome.ErrItemViewNotFound,
			"not of that project")

		require.NoError(t, items.DeleteItemView(ctx, f.teamProject, alice, view.ID))
		views, err = items.ListItemViews(ctx, f.teamProject, alice)
		require.NoError(t, err)
		assert.Empty(t, views)
	})

	t.Run("a person saves a limited number", func(t *testing.T) {
		person := insertUser(t, d)
		for i := range thunderdome.ItemViewMaxPerUser {
			_, err := items.CreateItemView(ctx, f.teamProject, person, thunderdome.ItemViewInput{
				Name: "view " + string(rune('a'+i%26)) + string(rune('a'+i/26)), Filters: map[string]string{"label": "x"},
			})
			require.NoError(t, err)
		}

		_, err := items.CreateItemView(ctx, f.teamProject, person, thunderdome.ItemViewInput{
			Name: "one too many", Filters: map[string]string{"label": "x"},
		})
		assert.ErrorIs(t, err, thunderdome.ErrItemViewLimitReached)

		_, err = items.CreateItemView(ctx, f.soloProject, person, thunderdome.ItemViewInput{
			Name: "elsewhere", Filters: map[string]string{"label": "x"},
		})
		assert.NoError(t, err, "the limit is per project")
	})
}
