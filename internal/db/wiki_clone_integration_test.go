package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiPageClone(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, cloner := insertUser(t, d), insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	elsewhere, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.soloProject})
	require.NoError(t, err)

	create := func(parent *string, title string, body string) string {
		id, err := svc.CreatePage(ctx, wikiID, author, parent,
			thunderdome.WikiPageInput{Title: title, BodyHTML: body})
		require.NoError(t, err)
		return id
	}
	// the pages as paths, read as a tree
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

	plan := create(nil, "Plan", "<p>the plan</p>")
	create(nil, "Notes", "")
	first := create(&plan, "One", "<p>one</p>")
	create(&plan, "Two", "<p>two</p>")
	deep := create(&first, "Deep", "<p>deep</p>")
	trashed := create(&plan, "Gone", "<p>gone</p>")
	require.NoError(t, svc.DeletePage(ctx, wikiID, trashed, author, true))
	require.NoError(t, svc.SetPageLook(ctx, wikiID, plan, thunderdome.WikiPageLook{Icon: "🚀", Cover: "color:blue"}))
	require.NoError(t, svc.UpdatePage(ctx, wikiID, plan, author, 1,
		thunderdome.WikiPageInput{Title: "Plan", BodyHTML: "<p>the plan, saved again</p>"}))
	_, err = svc.CreatePageShare(ctx, wikiID, plan, false)
	require.NoError(t, err)
	require.NoError(t, svc.AddComment(ctx, wikiID, plan, author, "<p>hm</p>", ""))
	require.NoError(t, svc.SetPageFavorite(ctx, author, "", plan, true))

	t.Run("a copy follows the page, under the same parent, with what it holds and nothing it gathered", func(t *testing.T) {
		id, err := svc.ClonePage(ctx, wikiID, plan, cloner, "", false)
		require.NoError(t, err)

		assert.Equal(t, []string{"Plan", "Plan/One", "Plan/One/Deep", "Plan/Two", "Copy of Plan", "Notes"}, tree())
		page, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Equal(t, "Copy of Plan", page.Title)
		assert.Equal(t, "<p>the plan, saved again</p>", page.BodyHTML)
		assert.Equal(t, "🚀", page.Icon)
		assert.Equal(t, "color:blue", page.Cover)
		assert.Equal(t, 1, page.Version)
		assert.Equal(t, cloner, page.CreatedByID)
		assert.False(t, page.Shared, "the public link stays with the page")
		comments, err := svc.ListComments(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Empty(t, comments)
		var versions int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.wiki_page_version WHERE page_id = $1`, id).Scan(&versions))
		assert.Equal(t, 1, versions)
		favorites, err := svc.ListFavoritePages(ctx, author, "")
		require.NoError(t, err)
		require.Len(t, favorites, 1)
		assert.Equal(t, plan, favorites[0].ID)

		original, err := svc.GetPage(ctx, wikiID, plan)
		require.NoError(t, err)
		assert.True(t, original.Shared)
		assert.Equal(t, 2, original.Version)
		require.NoError(t, svc.DeletePage(ctx, wikiID, id, cloner, true))
	})

	t.Run("a title can be given, and is kept to the longest", func(t *testing.T) {
		id, err := svc.ClonePage(ctx, wikiID, plan, cloner, "  Plan v2 ", false)
		require.NoError(t, err)
		page, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Equal(t, "Plan v2", page.Title)

		long, err := svc.ClonePage(ctx, wikiID, plan, cloner, strings.Repeat("é", thunderdome.WikiPageTitleMaxLength+5), false)
		require.NoError(t, err)
		page, err = svc.GetPage(ctx, wikiID, long)
		require.NoError(t, err)
		assert.Len(t, []rune(page.Title), thunderdome.WikiPageTitleMaxLength)
		require.NoError(t, svc.DeletePage(ctx, wikiID, id, cloner, true))
		require.NoError(t, svc.DeletePage(ctx, wikiID, long, cloner, true))
	})

	t.Run("those below it come too when asked, in their order, but not the trash", func(t *testing.T) {
		id, err := svc.ClonePage(ctx, wikiID, plan, cloner, "", true)
		require.NoError(t, err)

		assert.Equal(t, []string{
			"Plan", "Plan/One", "Plan/One/Deep", "Plan/Two",
			"Copy of Plan", "Copy of Plan/One", "Copy of Plan/One/Deep", "Copy of Plan/Two",
			"Notes",
		}, tree())
		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		for _, page := range pages {
			if page.ID == deep {
				assert.Equal(t, first, *page.ParentID, "the originals stay as they were")
			}
		}
		copies, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Equal(t, "Copy of Plan", copies.Title)
		require.NoError(t, svc.DeletePage(ctx, wikiID, id, cloner, true))
	})

	t.Run("a page below another is copied beside it", func(t *testing.T) {
		id, err := svc.ClonePage(ctx, wikiID, first, cloner, "", false)
		require.NoError(t, err)

		assert.Equal(t, []string{
			"Plan", "Plan/One", "Plan/One/Deep", "Plan/Copy of One", "Plan/Two", "Notes",
		}, tree())
		// those below it stay with it
		copies, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		require.NotNil(t, copies.ParentID)
		assert.Equal(t, plan, *copies.ParentID)
		require.NoError(t, svc.DeletePage(ctx, wikiID, id, cloner, true))
	})

	t.Run("a Markdown page stays Markdown", func(t *testing.T) {
		input := thunderdome.WikiPageInput{Title: "Source", Format: thunderdome.WikiFormatMarkdown, Markdown: "# Hi"}
		require.NoError(t, input.Normalize())
		source, err := svc.CreatePage(ctx, wikiID, author, nil, input)
		require.NoError(t, err)

		id, err := svc.ClonePage(ctx, wikiID, source, cloner, "", false)
		require.NoError(t, err)
		page, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Equal(t, "markdown", page.Format)
		assert.Equal(t, "# Hi", page.Markdown)
		assert.Contains(t, page.BodyHTML, "Hi")
		require.NoError(t, svc.DeletePage(ctx, wikiID, id, cloner, true))
		require.NoError(t, svc.DeletePage(ctx, wikiID, source, author, true))
	})

	t.Run("the copy keeps the images of the page, which pruning leaves once the page is gone", func(t *testing.T) {
		scope := thunderdome.WikiScope{ProjectID: f.teamProject}
		picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}
		image, err := svc.CreateImage(ctx, scope, wikiID, author, picture, 1000)
		require.NoError(t, err)
		body := `<p><img src="/api/projects/` + f.teamProject + `/wiki/files/` + image + `" alt="a"></p>`
		source := create(nil, "Pictures", body)
		id, err := svc.ClonePage(ctx, wikiID, source, cloner, "", false)
		require.NoError(t, err)

		require.NoError(t, svc.DeletePage(ctx, wikiID, source, author, true))
		require.NoError(t, svc.PurgePage(ctx, wikiID, source))
		_, err = d.DB.Exec(`UPDATE thunderdome.wiki_file SET created_at = NOW() - INTERVAL '2 days'`)
		require.NoError(t, err)
		// an upload tidies up the images nothing shows
		_, err = svc.CreateImage(ctx, scope, wikiID, author, picture, 1000)
		require.NoError(t, err)

		_, err = svc.GetImage(ctx, wikiID, image)
		assert.NoError(t, err, "the copy still shows it")
		require.NoError(t, svc.DeletePage(ctx, wikiID, id, cloner, true))
	})

	t.Run("only a page of the wiki that isn't in the trash is copied", func(t *testing.T) {
		before := tree()
		_, err := svc.ClonePage(ctx, elsewhere, plan, cloner, "", false)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		_, err = svc.ClonePage(ctx, wikiID, trashed, cloner, "", true)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		assert.Equal(t, before, tree())
	})

	t.Run("a wiki without room for the copy and all of those below it is left as it was", func(t *testing.T) {
		var count int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID).Scan(&count))
		_, err := d.DB.Exec(
			`INSERT INTO thunderdome.wiki_page (wiki_id, title) SELECT $1, 'filler' FROM generate_series(1, $2::int)`,
			wikiID, thunderdome.WikiPagesMax-count-2)
		require.NoError(t, err)

		// Plan has three pages below it, so the copy needs four and there are two places
		_, err = svc.ClonePage(ctx, wikiID, plan, cloner, "", true)
		assert.ErrorIs(t, err, thunderdome.ErrWikiFull)
		var after int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID).Scan(&after))
		assert.Equal(t, thunderdome.WikiPagesMax-2, after)

		id, err := svc.ClonePage(ctx, wikiID, deep, cloner, "", false)
		require.NoError(t, err)
		assert.NotEmpty(t, id)
	})
}

func TestWikiPageMoveAcrossTheTree(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	create := func(parent *string, title string) string {
		id, err := svc.CreatePage(ctx, wikiID, author, parent, thunderdome.WikiPageInput{Title: title})
		require.NoError(t, err)
		return id
	}
	parentOf := func(id string) string {
		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		for _, page := range pages {
			if page.ID == id && page.ParentID != nil {
				return *page.ParentID
			}
		}
		return ""
	}

	top := create(nil, "Top")
	a := create(&top, "A")
	b := create(&a, "B")
	c := create(&b, "C")
	other := create(nil, "Other")
	create(&other, "Existing")

	t.Run("a page deep in the tree goes under one far from it, with those below it", func(t *testing.T) {
		require.NoError(t, svc.MovePage(ctx, wikiID, b, "", &other, 99))

		assert.Equal(t, other, parentOf(b))
		assert.Equal(t, b, parentOf(c), "those below it go along")
		assert.Equal(t, top, parentOf(a))
		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		var positions []string
		for _, page := range pages {
			if page.ParentID != nil && *page.ParentID == other {
				positions = append(positions, page.Title)
			}
		}
		assert.Equal(t, []string{"Existing", "B"}, positions, "last among its new siblings")
	})

	t.Run("it can go to the top, and never under what is below it", func(t *testing.T) {
		require.NoError(t, svc.MovePage(ctx, wikiID, b, "", nil, 0))
		assert.Empty(t, parentOf(b))
		assert.Equal(t, b, parentOf(c))

		assert.ErrorIs(t, svc.MovePage(ctx, wikiID, b, "", &c, 0), thunderdome.ErrWikiParentInvalid)
	})
}
