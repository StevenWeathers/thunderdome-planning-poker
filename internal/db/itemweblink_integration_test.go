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

func TestItemWebLinks(t *testing.T) {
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
	item := newItem("item")
	input := thunderdome.ItemWebLinkInput{URL: "https://example.com/design", Title: "Design"}

	t.Run("a web link is added, listed and written to the history", func(t *testing.T) {
		created, err := items.CreateItemWebLink(ctx, f.teamProject, item.ID, author, input)
		require.NoError(t, err)
		assert.Equal(t, "https://example.com/design", created.URL)
		assert.Equal(t, "Design", created.Title)
		assert.Equal(t, author, created.CreatedBy.ID)

		list, err := items.ListItemWebLinks(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, created.ID, list[0].ID)

		var title string
		require.NoError(t, d.DB.QueryRow(
			`SELECT new_value->0->>'name' FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = 'webLinks'`, item.ID).Scan(&title))
		assert.Equal(t, "Design", title)
	})

	t.Run("the same address isn't added twice", func(t *testing.T) {
		_, err := items.CreateItemWebLink(ctx, f.teamProject, item.ID, author, input)
		assert.ErrorIs(t, err, thunderdome.ErrWebLinkExists)
	})

	t.Run("another item can have the address", func(t *testing.T) {
		_, err := items.CreateItemWebLink(ctx, f.teamProject, newItem("other").ID, author, input)
		assert.NoError(t, err)
	})

	t.Run("an item that isn't in the project has none", func(t *testing.T) {
		_, err := items.ListItemWebLinks(ctx, f.orgProject, item.ID)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		_, err = items.CreateItemWebLink(ctx, f.orgProject, item.ID, author, input)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
	})

	t.Run("a web link is removed only through its own item and project", func(t *testing.T) {
		list, err := items.ListItemWebLinks(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		require.Len(t, list, 1)

		assert.ErrorIs(t, items.DeleteItemWebLink(ctx, f.teamProject, newItem("third").ID, list[0].ID, author),
			thunderdome.ErrWebLinkNotFound)
		assert.ErrorIs(t, items.DeleteItemWebLink(ctx, f.orgProject, item.ID, list[0].ID, author),
			thunderdome.ErrItemNotFound)

		removedID := list[0].ID
		require.NoError(t, items.DeleteItemWebLink(ctx, f.teamProject, item.ID, list[0].ID, author))
		list, err = items.ListItemWebLinks(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.Empty(t, list)
		assert.ErrorIs(t, items.DeleteItemWebLink(ctx, f.teamProject, item.ID, removedID, author),
			thunderdome.ErrWebLinkNotFound)

		var removed int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = 'webLinks' AND old_value->0->>'name' = 'Design'`, item.ID).Scan(&removed))
		assert.Equal(t, 1, removed)
	})

	t.Run("an item has at most the limit", func(t *testing.T) {
		full := newItem("full")
		for i := 0; i < thunderdome.ItemWebLinkMaxPerItem; i++ {
			_, err := items.CreateItemWebLink(ctx, f.teamProject, full.ID, author,
				thunderdome.ItemWebLinkInput{URL: "https://example.com/" + string(rune('a'+i%26)) + string(rune('a'+i/26)), Title: "t"})
			require.NoError(t, err)
		}
		_, err := items.CreateItemWebLink(ctx, f.teamProject, full.ID, author, input)
		assert.ErrorIs(t, err, thunderdome.ErrWebLinkLimitReached)
	})

	t.Run("an archived item keeps its web links as they are", func(t *testing.T) {
		archived := newItem("archived")
		created, err := items.CreateItemWebLink(ctx, f.teamProject, archived.ID, author, input)
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, archived.ID)
		require.NoError(t, err)

		_, err = items.CreateItemWebLink(ctx, f.teamProject, archived.ID, author,
			thunderdome.ItemWebLinkInput{URL: "https://example.com/new", Title: "new"})
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		assert.ErrorIs(t, items.DeleteItemWebLink(ctx, f.teamProject, archived.ID, created.ID, author),
			thunderdome.ErrItemArchived)
		list, err := items.ListItemWebLinks(ctx, f.teamProject, archived.ID)
		require.NoError(t, err)
		assert.Len(t, list, 1)
	})

	t.Run("a deleted account leaves the web link without an author", func(t *testing.T) {
		gone := insertUser(t, d)
		other := newItem("gone")
		_, err := items.CreateItemWebLink(ctx, f.teamProject, other.ID, gone, input)
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, gone)
		require.NoError(t, err)

		list, err := items.ListItemWebLinks(ctx, f.teamProject, other.ID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Nil(t, list[0].CreatedBy)
	})
}
