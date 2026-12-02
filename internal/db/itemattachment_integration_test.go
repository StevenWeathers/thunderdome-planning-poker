package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestItemAttachments(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	inDatabase := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author, other := insertUser(t, d), insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	item, err := items.CreateItem(ctx, f.teamProject, author,
		thunderdome.ItemInput{Title: "item", TypeID: findLookup(lookups.Types, "task").ID})
	require.NoError(t, err)
	file := thunderdome.ItemAttachmentFile{Name: "notes.txt", ContentType: "text/plain", Data: []byte("some notes")}
	const room = int64(1 << 20)

	t.Run("a file is kept outside the database and read back", func(t *testing.T) {
		created, err := items.CreateItemAttachment(ctx, f.teamProject, item.ID, author, file, room)
		require.NoError(t, err)
		assert.Equal(t, "notes.txt", created.Name)
		assert.Equal(t, int64(len(file.Data)), created.Size)
		assert.Equal(t, author, created.CreatedBy.ID)

		var place, key string
		require.NoError(t, d.DB.QueryRow(
			`SELECT storage, storage_key FROM thunderdome.project_item_attachment WHERE id = $1`, created.ID,
		).Scan(&place, &key))
		assert.Equal(t, "filesystem", place)
		assert.Regexp(t, `^item-attachments/[0-9a-f]{2}/[0-9a-f]{32}$`, key)
		onDisk, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(key)))
		require.NoError(t, err)
		assert.Equal(t, file.Data, onDisk)

		got, data, err := items.GetItemAttachment(ctx, f.teamProject, item.ID, created.ID)
		require.NoError(t, err)
		assert.Equal(t, file.Data, data)
		assert.Equal(t, "text/plain", got.ContentType)

		list, used, err := items.ListItemAttachments(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, int64(len(file.Data)), used)

		// it is in the item's history, by name
		var field, name string
		require.NoError(t, d.DB.QueryRow(
			`SELECT field, new_value->0->>'name' FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = 'attachments'`, item.ID).Scan(&field, &name))
		assert.Equal(t, "notes.txt", name)

		t.Run("the item's other project can't read it", func(t *testing.T) {
			_, _, err := items.GetItemAttachment(ctx, f.orgProject, item.ID, created.ID)
			assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)
		})

		t.Run("a site with files in the database can't attach, and says why", func(t *testing.T) {
			_, err := inDatabase.CreateItemAttachment(ctx, f.teamProject, item.ID, author, file, room)
			assert.ErrorIs(t, err, thunderdome.ErrAttachmentsUnavailable)
			assert.False(t, inDatabase.AttachmentsAvailable())
			assert.True(t, items.AttachmentsAvailable())
		})

		t.Run("one that is gone from storage is not found", func(t *testing.T) {
			require.NoError(t, os.Remove(filepath.Join(dir, filepath.FromSlash(key))))
			_, _, err := items.GetItemAttachment(ctx, f.teamProject, item.ID, created.ID)
			assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)
		})

		t.Run("only who attached it and admins remove it", func(t *testing.T) {
			again, err := items.CreateItemAttachment(ctx, f.teamProject, item.ID, author, file, room)
			require.NoError(t, err)

			err = items.DeleteItemAttachment(ctx, f.teamProject, item.ID, again.ID, other, false)
			assert.ErrorIs(t, err, thunderdome.ErrAttachmentForbidden)

			require.NoError(t, items.DeleteItemAttachment(ctx, f.teamProject, item.ID, again.ID, other, true))
			_, _, err = items.GetItemAttachment(ctx, f.teamProject, item.ID, again.ID)
			assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)
			err = items.DeleteItemAttachment(ctx, f.teamProject, item.ID, again.ID, other, true)
			assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)

			// the removal is in the history too, and the file went with it
			var removed int
			require.NoError(t, d.DB.QueryRow(
				`SELECT COUNT(*) FROM thunderdome.project_item_history
				WHERE item_id = $1 AND field = 'attachments' AND new_value = '[]'::jsonb`, item.ID).Scan(&removed))
			assert.Equal(t, 1, removed)
		})
	})

	t.Run("a file over the project's room leaves no file behind", func(t *testing.T) {
		before := filesIn(t, dir)
		_, err := items.CreateItemAttachment(ctx, f.teamProject, item.ID, author, file, 3)

		assert.ErrorIs(t, err, thunderdome.ErrAttachmentQuotaReached)
		assert.Equal(t, before, filesIn(t, dir))
	})

	t.Run("an item that isn't there, or is archived, takes none", func(t *testing.T) {
		before := filesIn(t, dir)
		_, err := items.CreateItemAttachment(ctx, f.teamProject, "00000000-0000-0000-0000-000000000000", author, file, room)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)

		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, item.ID)
		require.NoError(t, err)
		_, err = items.CreateItemAttachment(ctx, f.teamProject, item.ID, author, file, room)
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		assert.Equal(t, before, filesIn(t, dir))
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NULL WHERE id = $1`, item.ID)
		require.NoError(t, err)
	})

	t.Run("deleting the item leaves a file that the sweep removes", func(t *testing.T) {
		doomed, err := items.CreateItem(ctx, f.teamProject, author,
			thunderdome.ItemInput{Title: "doomed", TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		kept, err := items.CreateItemAttachment(ctx, f.teamProject, doomed.ID, author, file, room)
		require.NoError(t, err)
		before := filesIn(t, dir)

		_, err = d.DB.Exec(`DELETE FROM thunderdome.project_item WHERE id = $1`, doomed.ID)
		require.NoError(t, err)
		var rows int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_attachment WHERE id = $1`, kept.ID).Scan(&rows))
		assert.Zero(t, rows, "the row goes with the item")
		assert.Equal(t, before, filesIn(t, dir))

		// files are only removed once they are old enough that a row would have been saved
		sweeper := &storage.Sweeper{DB: d.DB, Store: store, Logger: d.Logger, Grace: time.Nanosecond}
		time.Sleep(10 * time.Millisecond)
		removed, err := sweeper.Sweep(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, removed)
		assert.Equal(t, before-1, filesIn(t, dir))
	})
}

func TestItemAttachmentsAreMoved(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	files, bucket := newPlace(storage.Filesystem), newPlace(storage.S3)
	store := storage.NewWithBackends(storage.Filesystem, files, bucket)
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	item, err := items.CreateItem(ctx, f.teamProject, author,
		thunderdome.ItemInput{Title: "item", TypeID: findLookup(lookups.Types, "task").ID})
	require.NoError(t, err)
	attached, err := items.CreateItemAttachment(ctx, f.teamProject, item.ID, author,
		thunderdome.ItemAttachmentFile{Name: "notes.txt", ContentType: "text/plain", Data: []byte("some notes")}, 1<<20)
	require.NoError(t, err)
	require.Equal(t, 1, files.count())

	mover := &storage.Mover{DB: d.DB, Store: store, Logger: d.Logger}
	report, err := mover.Move(ctx, storage.MoveOptions{To: storage.S3})
	require.NoError(t, err)

	// it is the only thing there is to move, as the other tables are empty
	assert.GreaterOrEqual(t, report.Moved, 1)
	assert.Zero(t, report.Failed)
	assert.Equal(t, 0, files.count())
	assert.Equal(t, 1, bucket.count())

	var place string
	require.NoError(t, d.DB.QueryRow(
		`SELECT storage FROM thunderdome.project_item_attachment WHERE id = $1`, attached.ID).Scan(&place))
	assert.Equal(t, storage.S3, place)

	_, data, err := items.GetItemAttachment(ctx, f.teamProject, item.ID, attached.ID)
	require.NoError(t, err)
	assert.Equal(t, "some notes", string(data))
}
