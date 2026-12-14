package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiAttachments(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	scope := thunderdome.WikiScope{ProjectID: f.teamProject}
	wikiID, err := svc.EnsureWiki(ctx, scope)
	require.NoError(t, err)
	teamScope := thunderdome.WikiScope{TeamID: insert(`INSERT INTO thunderdome.team (name) VALUES ('t') RETURNING id`)}
	teamWiki, err := svc.EnsureWiki(ctx, teamScope)
	require.NoError(t, err)

	file := thunderdome.ItemAttachmentFile{Name: "plan.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.7")}
	size := int64(len(file.Data))
	upload := func(maxTotal int64) (string, error) {
		return svc.CreateAttachment(ctx, scope, wikiID, author, file, maxTotal)
	}
	exists := func(id string) bool {
		_, _, err := svc.GetAttachment(ctx, wikiID, id)
		if err != nil {
			require.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)
		}
		return err == nil
	}
	age := func() {
		_, err := d.DB.Exec(`UPDATE thunderdome.wiki_file SET created_at = NOW() - INTERVAL '2 days'`)
		require.NoError(t, err)
	}
	link := func(id string) string {
		return "/api/projects/" + f.teamProject + "/wiki/attachments/" + id
	}

	shown, err := upload(1000)
	require.NoError(t, err)
	found, data, err := svc.GetAttachment(ctx, wikiID, shown)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.WikiAttachment{ID: shown, Name: "plan.pdf", ContentType: "application/pdf", Size: size}, *found)
	assert.Equal(t, file.Data, data)

	t.Run("a file is reached only through its wiki, and is not an image", func(t *testing.T) {
		_, _, err := svc.GetAttachment(ctx, teamWiki, shown)
		assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)
		_, err = svc.GetImage(ctx, wikiID, shown)
		assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)

		image, err := svc.CreateImage(ctx, scope, wikiID, author,
			thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}, 6)
		require.NoError(t, err, "files don't count as images")
		assert.False(t, exists(image))
	})

	t.Run("a project's wiki and work items share one total", func(t *testing.T) {
		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		item, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
			Title: "files", TypeID: findLookup(lookups.Types, "task").ID,
		})
		require.NoError(t, err)

		_, err = items.CreateItemAttachment(ctx, f.teamProject, item.ID, author, file, 2*size-1)
		assert.ErrorIs(t, err, thunderdome.ErrAttachmentQuotaReached)
		_, err = items.CreateItemAttachment(ctx, f.teamProject, item.ID, author, file, 2*size)
		require.NoError(t, err)
		_, used, err := items.ListItemAttachments(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.Equal(t, 2*size, used)

		stored := filesIn(t, dir)
		_, err = upload(3*size - 1)
		assert.ErrorIs(t, err, thunderdome.ErrAttachmentQuotaReached)
		assert.Equal(t, stored, filesIn(t, dir), "a refused file leaves nothing behind")

		_, err = svc.CreateAttachment(ctx, teamScope, teamWiki, author, file, size)
		assert.NoError(t, err, "a team's wiki has its own total")
		_, err = svc.CreateAttachment(ctx, teamScope, teamWiki, author, file, 2*size-1)
		assert.ErrorIs(t, err, thunderdome.ErrAttachmentQuotaReached)
	})

	t.Run("files are kept while a page or its history links to them", func(t *testing.T) {
		former, err := upload(1000)
		require.NoError(t, err)
		inSource, err := upload(1000)
		require.NoError(t, err)
		unused, err := upload(1000)
		require.NoError(t, err)

		anchor := func(id string) string { return `<p><a href="` + link(id) + `">plan.pdf</a></p>` }
		pageID, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{
			Title: "Files", BodyHTML: anchor(shown) + anchor(former),
		})
		require.NoError(t, err)
		require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, 1, thunderdome.WikiPageInput{
			Title: "Files", BodyHTML: anchor(shown),
		}))
		// what a comment holds shows nowhere, but the source still has it
		_, err = svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{
			Title: "Source", Format: thunderdome.WikiFormatMarkdown, Markdown: "<!-- [plan](" + link(inSource) + ") -->",
		})
		require.NoError(t, err)

		age()
		_, err = upload(1000)
		require.NoError(t, err)

		assert.True(t, exists(shown))
		assert.True(t, exists(former), "an earlier save links to it")
		assert.True(t, exists(inSource))
		assert.False(t, exists(unused))
	})

	t.Run("without a place outside the database there are no files", func(t *testing.T) {
		inDatabase := &wiki.Service{DB: d.DB, Logger: d.Logger, Storage: storage.NewWithBackends(storage.Database)}

		_, err := inDatabase.CreateAttachment(ctx, scope, wikiID, author, file, 1000)

		assert.ErrorIs(t, err, thunderdome.ErrAttachmentsUnavailable)
	})
}
