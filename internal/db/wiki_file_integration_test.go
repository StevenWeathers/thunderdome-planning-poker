package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiImages(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	otherWiki, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.soloProject})
	require.NoError(t, err)

	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}
	size := int64(len(picture.Data))
	upload := func(maxTotal int64) (string, error) {
		return svc.CreateImage(ctx, thunderdome.WikiScope{ProjectID: f.teamProject}, wikiID, author, picture, maxTotal)
	}
	itemUpload := func(maxTotal int64) (string, error) {
		return items.CreateImage(ctx, f.teamProject, author, picture, maxTotal)
	}
	exists := func(id string) bool {
		_, err := svc.GetImage(ctx, wikiID, id)
		if err != nil {
			require.ErrorIs(t, err, thunderdome.ErrImageNotFound)
		}
		return err == nil
	}
	itemImageExists := func(id string) bool {
		_, err := items.GetImage(ctx, f.teamProject, id)
		return err == nil
	}
	age := func() {
		for _, table := range []string{"wiki_file", "project_image"} {
			_, err := d.DB.Exec(`UPDATE thunderdome.` + table + ` SET created_at = NOW() - INTERVAL '2 days'`)
			require.NoError(t, err)
		}
	}

	shown, err := upload(1000)
	require.NoError(t, err)
	image, err := svc.GetImage(ctx, wikiID, shown)
	require.NoError(t, err)
	assert.Equal(t, picture, *image)
	assert.Equal(t, 1, filesIn(t, dir))
	_, err = svc.GetImage(ctx, otherWiki, shown)
	assert.ErrorIs(t, err, thunderdome.ErrImageNotFound, "an image is reached only through its wiki")

	t.Run("work item and wiki images share the project's total", func(t *testing.T) {
		_, err := itemUpload(2*size - 1)
		assert.ErrorIs(t, err, thunderdome.ErrImageQuotaReached)
		_, err = itemUpload(2 * size)
		require.NoError(t, err)
		_, err = upload(3*size - 1)
		assert.ErrorIs(t, err, thunderdome.ErrImageQuotaReached)
		assert.Equal(t, 1, filesIn(t, dir), "a refused image leaves no file behind")
		_, err = svc.CreateImage(ctx, thunderdome.WikiScope{ProjectID: f.soloProject}, otherWiki, author, picture, size)
		assert.NoError(t, err, "another project has its own total")
	})

	// an image each way between a page and an item, one a page no longer shows and one nothing ever did
	former, err := upload(1000)
	require.NoError(t, err)
	inItem, err := upload(1000)
	require.NoError(t, err)
	unused, err := upload(1000)
	require.NoError(t, err)
	itemImage, err := itemUpload(1000)
	require.NoError(t, err)

	img := func(kind string, id string) string {
		return `<p><img src="/api/projects/` + f.teamProject + `/` + kind + `/` + id + `" alt="a"></p>`
	}
	pageID, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{
		Title: "Pictures", BodyHTML: img("wiki/files", shown) + img("wiki/files", former) + img("images", itemImage),
	})
	require.NoError(t, err)
	require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, 1, thunderdome.WikiPageInput{
		Title: "Pictures", BodyHTML: img("wiki/files", shown),
	}))
	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	_, err = items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
		Title: "pasted", TypeID: findLookup(lookups.Types, "task").ID, Description: img("wiki/files", inItem),
	})
	require.NoError(t, err)

	t.Run("images are kept while a page, its history or a work item shows them", func(t *testing.T) {
		assert.True(t, exists(unused), "a fresh upload may be on a page not saved yet")
		age()
		// an upload of either kind tidies up both
		_, err := itemUpload(1000)
		require.NoError(t, err)

		assert.True(t, exists(shown))
		assert.True(t, exists(former), "an earlier save shows it")
		assert.True(t, exists(inItem), "a work item shows it")
		assert.False(t, exists(unused))
		assert.True(t, itemImageExists(itemImage), "an earlier save of a page shows the work item image")
	})

	t.Run("the sweep keeps the files of rows, and removes those of purged pages", func(t *testing.T) {
		sweeper := &storage.Sweeper{DB: d.DB, Store: store, Logger: d.Logger, Grace: time.Nanosecond}
		kept := filesIn(t, dir)
		require.NotZero(t, kept)
		_, err := sweeper.Sweep(ctx)
		require.NoError(t, err)
		assert.True(t, exists(shown))

		require.NoError(t, svc.DeletePage(ctx, wikiID, pageID, author, true))
		require.NoError(t, svc.PurgePage(ctx, wikiID, pageID))
		age()
		_, err = upload(1000)
		require.NoError(t, err)

		assert.False(t, exists(shown))
		assert.False(t, exists(former))
		assert.True(t, exists(inItem))
		_, err = sweeper.Sweep(ctx)
		require.NoError(t, err)
		assert.Less(t, filesIn(t, dir), kept+1)
		assert.True(t, exists(inItem))
	})

	t.Run("an archived project takes no images", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, f.teamProject)
		require.NoError(t, err)

		_, err = upload(1000)
		assert.ErrorIs(t, err, thunderdome.ErrProjectArchived)
	})
}
