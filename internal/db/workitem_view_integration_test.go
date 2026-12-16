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
		view, err := items.CreateItemView(ctx, f.teamProject, alice, false, input)
		require.NoError(t, err)
		assert.Equal(t, input.Filters, view.Filters)

		_, err = items.CreateItemView(ctx, f.teamProject, alice, false, thunderdome.ItemViewInput{
			Name: "MINE", Filters: map[string]string{"label": "x"},
		})
		assert.ErrorIs(t, err, thunderdome.ErrItemViewExists, "a name taken in another case is taken")

		_, err = items.CreateItemView(ctx, f.teamProject, bob, false, input)
		assert.NoError(t, err, "another person may use the same name")

		views, err := items.ListItemViews(ctx, f.teamProject, alice)
		require.NoError(t, err)
		require.Len(t, views, 1)
		assert.Equal(t, view.ID, views[0].ID)

		other, err := items.ListItemViews(ctx, f.teamProject, insertUser(t, d))
		require.NoError(t, err)
		assert.Empty(t, other)

		renamed, err := items.UpdateItemView(ctx, f.teamProject, alice, false, view.ID, thunderdome.ItemViewInput{
			Name: "Mine, flagged", Filters: map[string]string{"flagged": "true"},
		})
		require.NoError(t, err)
		assert.Equal(t, "Mine, flagged", renamed.Name)
		assert.Equal(t, map[string]string{"flagged": "true"}, renamed.Filters)

		_, err = items.UpdateItemView(ctx, f.teamProject, bob, false, view.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrItemViewNotFound, "not theirs")
		assert.ErrorIs(t, items.DeleteItemView(ctx, f.teamProject, bob, false, view.ID), thunderdome.ErrItemViewNotFound)
		assert.ErrorIs(t, items.DeleteItemView(ctx, f.soloProject, alice, false, view.ID), thunderdome.ErrItemViewNotFound,
			"not of that project")

		require.NoError(t, items.DeleteItemView(ctx, f.teamProject, alice, false, view.ID))
		views, err = items.ListItemViews(ctx, f.teamProject, alice)
		require.NoError(t, err)
		assert.Empty(t, views)
	})

	t.Run("a person saves a limited number", func(t *testing.T) {
		person := insertUser(t, d)
		for i := range thunderdome.ItemViewMaxPerUser {
			_, err := items.CreateItemView(ctx, f.teamProject, person, false, thunderdome.ItemViewInput{
				Name: "view " + string(rune('a'+i%26)) + string(rune('a'+i/26)), Filters: map[string]string{"label": "x"},
			})
			require.NoError(t, err)
		}

		_, err := items.CreateItemView(ctx, f.teamProject, person, false, thunderdome.ItemViewInput{
			Name: "one too many", Filters: map[string]string{"label": "x"},
		})
		assert.ErrorIs(t, err, thunderdome.ErrItemViewLimitReached)

		_, err = items.CreateItemView(ctx, f.soloProject, person, false, thunderdome.ItemViewInput{
			Name: "elsewhere", Filters: map[string]string{"label": "x"},
		})
		assert.NoError(t, err, "the limit is per project")
	})

	t.Run("an admin shares a view with the project", func(t *testing.T) {
		admin, member, other := insertUser(t, d), insertUser(t, d), insertUser(t, d)
		share := thunderdome.ItemViewInput{Name: "Release bugs", Shared: true, Filters: map[string]string{"label": "bug"}}

		_, err := items.CreateItemView(ctx, f.teamProject, member, false, share)
		assert.ErrorIs(t, err, thunderdome.ErrItemViewForbidden, "only admins share")

		shared, err := items.CreateItemView(ctx, f.teamProject, admin, true, share)
		require.NoError(t, err)
		assert.True(t, shared.Shared)

		_, err = items.CreateItemView(ctx, f.teamProject, other, true, share)
		assert.ErrorIs(t, err, thunderdome.ErrItemViewExists, "a project shares a name once")
		_, err = items.CreateItemView(ctx, f.teamProject, member, false, thunderdome.ItemViewInput{
			Name: "Release bugs", Filters: map[string]string{"label": "bug"},
		})
		assert.NoError(t, err, "a personal view may share a shared one's name")

		mine, err := items.ListItemViews(ctx, f.teamProject, member)
		require.NoError(t, err)
		require.Len(t, mine, 2)
		assert.True(t, mine[0].Shared, "shared views come first")
		assert.Equal(t, shared.ID, mine[0].ID)
		stranger, err := items.ListItemViews(ctx, f.soloProject, member)
		require.NoError(t, err)
		assert.Empty(t, stranger, "shared with the project it belongs to")

		edit := thunderdome.ItemViewInput{Name: "Release bugs", Shared: true, Filters: map[string]string{"label": "regression"}}
		_, err = items.UpdateItemView(ctx, f.teamProject, member, false, shared.ID, edit)
		assert.ErrorIs(t, err, thunderdome.ErrItemViewForbidden)
		assert.ErrorIs(t, items.DeleteItemView(ctx, f.teamProject, member, false, shared.ID), thunderdome.ErrItemViewNotFound)

		updated, err := items.UpdateItemView(ctx, f.teamProject, other, true, shared.ID, edit)
		require.NoError(t, err, "any admin keeps the shared views")
		assert.Equal(t, "regression", updated.Filters["label"])

		unshared, err := items.UpdateItemView(ctx, f.teamProject, other, true, shared.ID,
			thunderdome.ItemViewInput{Name: "Release bugs again", Filters: edit.Filters})
		require.NoError(t, err)
		assert.False(t, unshared.Shared)
		views, err := items.ListItemViews(ctx, f.teamProject, member)
		require.NoError(t, err)
		assert.Len(t, views, 1, "an unshared view is private again")

		repeat, err := items.UpdateItemView(ctx, f.teamProject, other, true, shared.ID, thunderdome.ItemViewInput{
			Name: "Release bugs again", Shared: true, Filters: edit.Filters})
		require.NoError(t, err)
		require.NoError(t, items.DeleteItemView(ctx, f.teamProject, admin, true, repeat.ID), "admins delete shared views")
	})

	t.Run("a project shares a limited number", func(t *testing.T) {
		admin := insertUser(t, d)
		for i := range thunderdome.ItemViewMaxShared {
			_, err := items.CreateItemView(ctx, f.orgProject, admin, true, thunderdome.ItemViewInput{
				Name: "shared " + string(rune('a'+i%26)) + string(rune('a'+i/26)), Shared: true,
				Filters: map[string]string{"label": "x"},
			})
			require.NoError(t, err)
		}

		input := thunderdome.ItemViewInput{Name: "one too many", Shared: true, Filters: map[string]string{"label": "x"}}
		_, err := items.CreateItemView(ctx, f.orgProject, admin, true, input)
		assert.ErrorIs(t, err, thunderdome.ErrItemViewSharedLimitReached)

		input.Shared = false
		_, err = items.CreateItemView(ctx, f.orgProject, admin, true, input)
		assert.NoError(t, err, "the limit is apart from the person's own")
	})
}
