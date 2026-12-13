package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiPages(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author, other := insertUser(t, d), insertUser(t, d)

	empty, err := svc.ProjectWikiID(ctx, f.teamProject)
	require.NoError(t, err)
	assert.Empty(t, empty, "reading makes no wiki")
	wikiID, err := svc.EnsureProjectWiki(ctx, f.teamProject)
	require.NoError(t, err)
	again, err := svc.EnsureProjectWiki(ctx, f.teamProject)
	require.NoError(t, err)
	assert.Equal(t, wikiID, again)
	elsewhere, err := svc.EnsureProjectWiki(ctx, f.soloProject)
	require.NoError(t, err)

	create := func(wikiID string, userID string, parent *string, title string) string {
		id, err := svc.CreatePage(ctx, wikiID, userID, parent, thunderdome.WikiPageInput{Title: title})
		require.NoError(t, err)
		return id
	}
	// the pages as paths, read as a tree, as the list is only in order among siblings
	tree := func() []string {
		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		paths := make([]string, 0, len(pages))
		var walk func(parent string, prefix string)
		walk = func(parent string, prefix string) {
			for _, page := range pages {
				under := ""
				if page.ParentID != nil {
					under = *page.ParentID
				}
				if under == parent {
					paths = append(paths, prefix+page.Title)
					walk(page.ID, prefix+page.Title+"/")
				}
			}
		}
		walk("", "")
		return paths
	}

	first := create(wikiID, author, nil, "First")
	second := create(wikiID, author, nil, "Second")
	child := create(wikiID, other, &first, "Child")

	t.Run("a save is sanitized, kept as a version and refused when the page changed", func(t *testing.T) {
		require.NoError(t, svc.UpdatePage(ctx, wikiID, first, author, 1, thunderdome.WikiPageInput{
			Title: "First", BodyHTML: `<p>one</p><script>alert(1)</script>`,
		}))
		page, err := svc.GetPage(ctx, wikiID, first)
		require.NoError(t, err)
		assert.Equal(t, "<p>one</p>", page.BodyHTML)
		assert.Equal(t, 2, page.Version)
		assert.Equal(t, author, page.CreatedByID)
		assert.Equal(t, "integration", page.UpdatedByName)

		err = svc.UpdatePage(ctx, wikiID, first, other, 1, thunderdome.WikiPageInput{Title: "Mine"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageChanged)
		page, err = svc.GetPage(ctx, wikiID, first)
		require.NoError(t, err)
		assert.Equal(t, "First", page.Title)

		var versions int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.wiki_page_version WHERE page_id = $1`, first).Scan(&versions))
		assert.Equal(t, 2, versions)
	})

	t.Run("a page is only reached through its own wiki", func(t *testing.T) {
		_, err := svc.GetPage(ctx, elsewhere, first)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		err = svc.UpdatePage(ctx, elsewhere, first, author, 2, thunderdome.WikiPageInput{Title: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.MovePage(ctx, elsewhere, first, nil, 0), thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.DeletePage(ctx, elsewhere, first, author, true), thunderdome.ErrWikiPageNotFound)
		_, err = svc.CreatePage(ctx, elsewhere, author, &first, thunderdome.WikiPageInput{Title: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiParentInvalid)
	})

	t.Run("pages move among and under each other, never under themselves", func(t *testing.T) {
		assert.Equal(t, []string{"First", "First/Child", "Second"}, tree())

		require.NoError(t, svc.MovePage(ctx, wikiID, second, nil, 0))
		assert.Equal(t, []string{"Second", "First", "First/Child"}, tree())

		require.NoError(t, svc.MovePage(ctx, wikiID, second, &first, 99))
		assert.Equal(t, []string{"First", "First/Child", "First/Second"}, tree())

		assert.ErrorIs(t, svc.MovePage(ctx, wikiID, first, &first, 0), thunderdome.ErrWikiParentInvalid)
		assert.ErrorIs(t, svc.MovePage(ctx, wikiID, first, &child, 0), thunderdome.ErrWikiParentInvalid)
	})

	t.Run("deleting takes the pages below, which only an admin may when others made them", func(t *testing.T) {
		assert.ErrorIs(t, svc.DeletePage(ctx, wikiID, first, author, false), thunderdome.ErrWikiPageForbidden)
		assert.Len(t, tree(), 3)
		require.NoError(t, svc.DeletePage(ctx, wikiID, second, author, false))
		require.NoError(t, svc.DeletePage(ctx, wikiID, first, author, true))
		assert.Empty(t, tree())
		_, err := svc.GetPage(ctx, wikiID, child)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
	})

	t.Run("the wiki goes with its project", func(t *testing.T) {
		_, err := d.DB.Exec(`DELETE FROM thunderdome.project WHERE id = $1`, f.teamProject)
		require.NoError(t, err)

		var pages int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID).Scan(&pages))
		assert.Zero(t, pages)
	})
}
