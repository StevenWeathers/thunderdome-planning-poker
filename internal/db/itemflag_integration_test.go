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

func TestItemFlag(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(title string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		return item
	}
	history := func(itemID string) (count int) {
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = 'flag'`, itemID,
		).Scan(&count))
		return count
	}
	item := newItem("flag me")
	other := newItem("not flagged")

	t.Run("an item starts without a flag", func(t *testing.T) {
		got, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.Nil(t, got.Flag)
	})

	t.Run("an item is flagged with a reason, shown in lists and its history", func(t *testing.T) {
		flag, err := items.SetItemFlag(ctx, f.teamProject, item.ID, author, "  Waiting on legal ")
		require.NoError(t, err)
		assert.Equal(t, "Waiting on legal", flag.Reason)
		assert.Equal(t, author, *flag.FlaggedBy)

		got, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		require.NotNil(t, got.Flag)
		assert.Equal(t, "Waiting on legal", got.Flag.Reason)
		assert.NotEmpty(t, got.Flag.FlaggedByName)

		listed, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{}, 100, 0)
		require.NoError(t, err)
		for _, entry := range listed {
			if entry.ID == item.ID {
				require.NotNil(t, entry.Flag)
				assert.Equal(t, "Waiting on legal", entry.Flag.Reason)
			} else {
				assert.Nil(t, entry.Flag)
			}
		}

		var to string
		require.NoError(t, d.DB.QueryRow(
			`SELECT new_value->0->>'name' FROM thunderdome.project_item_history WHERE item_id = $1 AND field = 'flag'`,
			item.ID).Scan(&to))
		assert.Equal(t, "Waiting on legal", to)
	})

	t.Run("flagged items can be listed on their own", func(t *testing.T) {
		listed, count, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Flagged: true}, 100, 0)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		assert.Equal(t, item.ID, listed[0].ID)
	})

	t.Run("flagging again with the same reason leaves no history", func(t *testing.T) {
		before := history(item.ID)
		_, err := items.SetItemFlag(ctx, f.teamProject, item.ID, author, "Waiting on legal")
		require.NoError(t, err)
		assert.Equal(t, before, history(item.ID))
	})

	t.Run("flagging again with another reason changes it, and says from what", func(t *testing.T) {
		_, err := items.SetItemFlag(ctx, f.teamProject, item.ID, author, "Legal said no")
		require.NoError(t, err)

		var from, to string
		require.NoError(t, d.DB.QueryRow(
			`SELECT old_value->0->>'name', new_value->0->>'name' FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = 'flag' ORDER BY created_at DESC, id DESC LIMIT 1`, item.ID).Scan(&from, &to))
		assert.Equal(t, "Waiting on legal", from)
		assert.Equal(t, "Legal said no", to)
	})

	t.Run("a reason may not be too long", func(t *testing.T) {
		long := make([]byte, thunderdome.ItemFlagReasonMaxLength+1)
		for i := range long {
			long[i] = 'a'
		}
		_, err := items.SetItemFlag(ctx, f.teamProject, other.ID, author, string(long))
		assert.ErrorIs(t, err, thunderdome.ErrItemFlagInvalid)
	})

	t.Run("an item is flagged without a reason, shown in lists and its history, and one can be added later", func(t *testing.T) {
		bare := newItem("bare")

		flag, err := items.SetItemFlag(ctx, f.teamProject, bare.ID, author, "   ")
		require.NoError(t, err)
		assert.Equal(t, "", flag.Reason)
		got, err := items.GetItem(ctx, f.teamProject, bare.ID)
		require.NoError(t, err)
		require.NotNil(t, got.Flag)
		assert.Equal(t, "", got.Flag.Reason)

		assert.Equal(t, 1, history(bare.ID))

		// flagging again without one changes nothing
		_, err = items.SetItemFlag(ctx, f.teamProject, bare.ID, author, "")
		require.NoError(t, err)
		assert.Equal(t, 1, history(bare.ID))

		flag, err = items.SetItemFlag(ctx, f.teamProject, bare.ID, author, "Now we know why")
		require.NoError(t, err)
		assert.Equal(t, "Now we know why", flag.Reason)
		assert.Equal(t, 2, history(bare.ID))

		// the reason can be dropped again, leaving the flag
		flag, err = items.SetItemFlag(ctx, f.teamProject, bare.ID, author, "")
		require.NoError(t, err)
		assert.Equal(t, "", flag.Reason)
		assert.Equal(t, 3, history(bare.ID))
		require.NoError(t, items.ClearItemFlag(ctx, f.teamProject, bare.ID, author, ""))
	})

	t.Run("an item of another project can't be flagged or cleared", func(t *testing.T) {
		_, err := items.SetItemFlag(ctx, f.orgProject, item.ID, author, "x")
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		assert.ErrorIs(t, items.ClearItemFlag(ctx, f.orgProject, item.ID, author, ""), thunderdome.ErrItemNotFound)
	})

	cleared := func(itemID string) (count int) {
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = 'flagCleared'`, itemID,
		).Scan(&count))
		return count
	}

	t.Run("the flag is cleared with the reason for it, once", func(t *testing.T) {
		require.NoError(t, items.ClearItemFlag(ctx, f.teamProject, item.ID, author, "  Legal agreed "))
		got, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.Nil(t, got.Flag)

		var from, to string
		require.NoError(t, d.DB.QueryRow(
			`SELECT old_value->0->>'name', new_value->0->>'name' FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = 'flagCleared' ORDER BY created_at DESC, id DESC LIMIT 1`, item.ID,
		).Scan(&from, &to))
		assert.Equal(t, "Legal said no", from, "what the flag said")
		assert.Equal(t, "Legal agreed", to, "why it was cleared")

		before := cleared(item.ID)
		require.NoError(t, items.ClearItemFlag(ctx, f.teamProject, item.ID, author, "again"))
		assert.Equal(t, before, cleared(item.ID))
	})

	t.Run("the flag is cleared without a reason, but not with one that is too long", func(t *testing.T) {
		quiet := newItem("quiet")
		_, err := items.SetItemFlag(ctx, f.teamProject, quiet.ID, author, "stuck")
		require.NoError(t, err)

		long := make([]byte, thunderdome.ItemFlagReasonMaxLength+1)
		for i := range long {
			long[i] = 'a'
		}
		assert.ErrorIs(t, items.ClearItemFlag(ctx, f.teamProject, quiet.ID, author, string(long)),
			thunderdome.ErrItemFlagInvalid)
		got, err := items.GetItem(ctx, f.teamProject, quiet.ID)
		require.NoError(t, err)
		assert.NotNil(t, got.Flag, "a refused reason leaves the flag")

		require.NoError(t, items.ClearItemFlag(ctx, f.teamProject, quiet.ID, author, "  "))
		got, err = items.GetItem(ctx, f.teamProject, quiet.ID)
		require.NoError(t, err)
		assert.Nil(t, got.Flag)
		var to string
		require.NoError(t, d.DB.QueryRow(
			`SELECT COALESCE(new_value->0->>'name', '') FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = 'flagCleared'`, quiet.ID).Scan(&to))
		assert.Equal(t, "", to)
	})

	t.Run("an archived item keeps its flag as it is", func(t *testing.T) {
		archived := newItem("archived")
		_, err := items.SetItemFlag(ctx, f.teamProject, archived.ID, author, "stuck")
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, archived.ID)
		require.NoError(t, err)

		_, err = items.SetItemFlag(ctx, f.teamProject, archived.ID, author, "other")
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		assert.ErrorIs(t, items.ClearItemFlag(ctx, f.teamProject, archived.ID, author, ""), thunderdome.ErrItemArchived)
	})

	t.Run("a deleted account leaves the flag without a person", func(t *testing.T) {
		gone := insertUser(t, d)
		flagged := newItem("flagged by someone who leaves")
		_, err := items.SetItemFlag(ctx, f.teamProject, flagged.ID, gone, "stuck")
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, gone)
		require.NoError(t, err)

		got, err := items.GetItem(ctx, f.teamProject, flagged.ID)
		require.NoError(t, err)
		require.NotNil(t, got.Flag)
		assert.Nil(t, got.Flag.FlaggedBy)
		assert.Empty(t, got.Flag.FlaggedByName)
	})
}
