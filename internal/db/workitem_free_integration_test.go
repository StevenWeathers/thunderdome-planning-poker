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

func TestFreeProjectItemLookups(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	limited := &workitem.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), SubscriptionsEnabled: true,
	}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	team := thunderdome.ItemScope{TeamID: f.soloTeam}

	custom := newLookup(t, "Chore", 0, "")
	require.NoError(t, items.CreateItemLookup(ctx, team, thunderdome.ItemLookupType, custom))
	blocked := newLookup(t, "Waiting", 5, thunderdome.ItemCategoryInProgress)
	require.NoError(t, items.CreateItemLookup(ctx, team, thunderdome.ItemLookupStatus, blocked))

	options := func(s *workitem.Service) *thunderdome.ItemLookups {
		result, err := s.GetProjectItemLookups(ctx, f.soloProject)
		require.NoError(t, err)
		return result
	}
	task := findLookup(options(items).Types, "task")
	require.NoError(t, items.SetItemLookupHidden(ctx, team, thunderdome.ItemLookupType, task.ID, true))

	input := thunderdome.ItemInput{Title: "kept", TypeID: custom.ID, StatusID: blocked.ID}
	kept, err := items.CreateItem(ctx, f.soloProject, author, input)
	require.NoError(t, err)

	t.Run("only the defaults are offered, hidden ones included", func(t *testing.T) {
		lookups := options(limited)
		assert.True(t, findLookup(lookups.Types, custom.Key).Hidden)
		assert.True(t, findLookup(lookups.Statuses, blocked.Key).Hidden)
		assert.False(t, findLookup(lookups.Types, "task").Hidden)

		_, err := limited.CreateItem(ctx, f.soloProject, author,
			thunderdome.ItemInput{Title: "new", TypeID: custom.ID})
		assert.ErrorIs(t, err, thunderdome.ErrItemTypeUnavailable)
		_, err = limited.CreateItem(ctx, f.soloProject, author,
			thunderdome.ItemInput{Title: "new", TypeID: task.ID, StatusID: blocked.ID})
		assert.ErrorIs(t, err, thunderdome.ErrItemStatusUnavailable)
	})

	t.Run("an item keeps the custom entries it has", func(t *testing.T) {
		input.Title = "renamed"
		item, err := limited.UpdateItem(ctx, f.soloProject, kept.ID, input)
		require.NoError(t, err)
		assert.Equal(t, custom.ID, item.TypeID)
		assert.Equal(t, blocked.ID, item.StatusID)
	})

	t.Run("a subscription brings the custom entries back", func(t *testing.T) {
		insert(`INSERT INTO thunderdome.subscription (user_id, team_id, customer_id, subscription_id, expires, type)
			VALUES ($1, $2, 'c', 's', NOW() + INTERVAL '1 day', 'team') RETURNING id`, author, f.soloTeam)

		lookups := options(limited)
		assert.False(t, findLookup(lookups.Types, custom.Key).Hidden)
		assert.True(t, findLookup(lookups.Types, "task").Hidden)
	})
}
