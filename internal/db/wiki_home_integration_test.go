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

func TestWikiHomePinsRecentAndDisplay(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	author, reader := insertUser(t, d), insertUser(t, d)
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('Acme') RETURNING id`)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{OrganizationID: orgID})
	require.NoError(t, err)
	otherWiki, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{
		TeamID: insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('Core', $1) RETURNING id`, orgID),
	})
	require.NoError(t, err)

	page := func(wikiID, title string, parent *string) string {
		t.Helper()
		id, err := svc.CreatePage(ctx, wikiID, author, parent, thunderdome.WikiPageInput{Title: title, BodyHTML: "<p>x</p>"})
		require.NoError(t, err)
		return id
	}
	welcome, handbook, runbook := page(wikiID, "Welcome", nil), page(wikiID, "Handbook", nil), page(wikiID, "Runbook", nil)
	elsewhere := page(otherWiki, "Elsewhere", nil)

	t.Run("a wiki has no home page and nothing pinned to begin with", func(t *testing.T) {
		home, err := svc.GetHome(ctx, wikiID)
		require.NoError(t, err)
		assert.Equal(t, &thunderdome.WikiHome{PinnedIDs: []string{}}, home)
	})

	t.Run("a page of the wiki is the home page, and no other", func(t *testing.T) {
		require.NoError(t, svc.SetHomePage(ctx, wikiID, welcome))
		home, err := svc.GetHome(ctx, wikiID)
		require.NoError(t, err)
		assert.Equal(t, welcome, home.HomePageID)

		assert.ErrorIs(t, svc.SetHomePage(ctx, wikiID, elsewhere), thunderdome.ErrWikiPageNotFound, "another wiki's page")
		assert.ErrorIs(t, svc.SetHomePage(ctx, wikiID, "00000000-0000-4000-8000-000000000000"),
			thunderdome.ErrWikiPageNotFound)
		home, err = svc.GetHome(ctx, wikiID)
		require.NoError(t, err)
		assert.Equal(t, welcome, home.HomePageID, "a refused choice leaves the home page")

		require.NoError(t, svc.SetHomePage(ctx, wikiID, ""))
		home, err = svc.GetHome(ctx, wikiID)
		require.NoError(t, err)
		assert.Empty(t, home.HomePageID)
	})

	t.Run("a home page in the trash is none, and is the home page again when restored", func(t *testing.T) {
		require.NoError(t, svc.SetHomePage(ctx, wikiID, welcome))
		require.NoError(t, svc.DeletePage(ctx, wikiID, welcome, author, true))
		home, err := svc.GetHome(ctx, wikiID)
		require.NoError(t, err)
		assert.Empty(t, home.HomePageID)

		require.NoError(t, svc.RestorePage(ctx, wikiID, welcome, author, true))
		home, err = svc.GetHome(ctx, wikiID)
		require.NoError(t, err)
		assert.Equal(t, welcome, home.HomePageID)
	})

	t.Run("a home page removed for good goes back to none", func(t *testing.T) {
		gone := page(wikiID, "Gone", nil)
		require.NoError(t, svc.SetHomePage(ctx, wikiID, gone))
		require.NoError(t, svc.DeletePage(ctx, wikiID, gone, author, true))
		require.NoError(t, svc.PurgePage(ctx, wikiID, gone))
		var home *string
		require.NoError(t, d.DB.QueryRow(`SELECT home_page_id::text FROM thunderdome.wiki WHERE id = $1`, wikiID).Scan(&home))
		assert.Nil(t, home)
		require.NoError(t, svc.SetHomePage(ctx, wikiID, welcome))
	})

	t.Run("pages are pinned in the order they were, and unpinned", func(t *testing.T) {
		require.NoError(t, svc.SetPagePinned(ctx, wikiID, runbook, author, true))
		require.NoError(t, svc.SetPagePinned(ctx, wikiID, handbook, author, true))
		require.NoError(t, svc.SetPagePinned(ctx, wikiID, runbook, author, true), "again changes nothing")
		home, err := svc.GetHome(ctx, wikiID)
		require.NoError(t, err)
		assert.Equal(t, []string{runbook, handbook}, home.PinnedIDs)

		assert.ErrorIs(t, svc.SetPagePinned(ctx, wikiID, elsewhere, author, true), thunderdome.ErrWikiPageNotFound)
		require.NoError(t, svc.SetPagePinned(ctx, wikiID, runbook, author, false))
		require.NoError(t, svc.SetPagePinned(ctx, wikiID, runbook, author, false), "unpinning what isn't pinned is fine")
		home, err = svc.GetHome(ctx, wikiID)
		require.NoError(t, err)
		assert.Equal(t, []string{handbook}, home.PinnedIDs)
	})

	t.Run("a page in the trash is not listed as pinned, and a wiki holds only so many", func(t *testing.T) {
		require.NoError(t, svc.DeletePage(ctx, wikiID, handbook, author, true))
		home, err := svc.GetHome(ctx, wikiID)
		require.NoError(t, err)
		assert.Empty(t, home.PinnedIDs)
		require.NoError(t, svc.RestorePage(ctx, wikiID, handbook, author, true))

		for i := 0; i < thunderdome.WikiPinnedMax-1; i++ {
			require.NoError(t, svc.SetPagePinned(ctx, wikiID, page(wikiID, "Pinned", nil), author, true))
		}
		assert.ErrorIs(t, svc.SetPagePinned(ctx, wikiID, runbook, author, true), thunderdome.ErrWikiPinnedFull)
		require.NoError(t, svc.SetPagePinned(ctx, wikiID, handbook, author, true), "one already pinned is no more")
	})

	t.Run("each person's recent pages are their own, newest first, and those of the wiki", func(t *testing.T) {
		require.NoError(t, svc.RecordPageView(ctx, wikiID, handbook, reader))
		require.NoError(t, svc.RecordPageView(ctx, wikiID, runbook, reader))
		require.NoError(t, svc.RecordPageView(ctx, wikiID, handbook, reader), "opening it again brings it forward")
		require.NoError(t, svc.RecordPageView(ctx, wikiID, welcome, author))
		assert.ErrorIs(t, svc.RecordPageView(ctx, wikiID, elsewhere, reader), thunderdome.ErrWikiPageNotFound)

		recent, err := svc.ListRecentPages(ctx, wikiID, reader)
		require.NoError(t, err)
		require.Len(t, recent, 2)
		assert.Equal(t, []string{handbook, runbook}, []string{recent[0].ID, recent[1].ID})
		assert.Equal(t, "Handbook", recent[0].Title)

		mine, err := svc.ListRecentPages(ctx, wikiID, author)
		require.NoError(t, err)
		require.Len(t, mine, 1)
		assert.Equal(t, welcome, mine[0].ID)
		none, err := svc.ListRecentPages(ctx, otherWiki, reader)
		require.NoError(t, err)
		assert.Empty(t, none)

		require.NoError(t, svc.DeletePage(ctx, wikiID, runbook, author, true))
		recent, err = svc.ListRecentPages(ctx, wikiID, reader)
		require.NoError(t, err)
		assert.Len(t, recent, 1, "a page in the trash is left out")
	})

	t.Run("only the last few opened are kept, and only the last few shown", func(t *testing.T) {
		busy := insertUser(t, d)
		var opened []string
		for i := 0; i < thunderdome.WikiRecentKept+5; i++ {
			id := page(wikiID, "Visited", nil)
			opened = append(opened, id)
			require.NoError(t, svc.RecordPageView(ctx, wikiID, id, busy))
		}
		var kept int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.wiki_page_view WHERE user_id = $1`, busy).Scan(&kept))
		assert.Equal(t, thunderdome.WikiRecentKept, kept)
		recent, err := svc.ListRecentPages(ctx, wikiID, busy)
		require.NoError(t, err)
		require.Len(t, recent, thunderdome.WikiRecentShown)
		assert.Equal(t, opened[len(opened)-1], recent[0].ID)
	})

	t.Run("how the subpages show is kept with the page, and is on the list of pages", func(t *testing.T) {
		require.NoError(t, svc.SetPageDisplay(ctx, wikiID, handbook,
			thunderdome.WikiPageDisplay{ChildrenSort: thunderdome.WikiChildrenSortTitle, ShowChildren: true}))
		page, err := svc.GetPage(ctx, wikiID, handbook)
		require.NoError(t, err)
		assert.Equal(t, "title", page.ChildrenSort)
		assert.True(t, page.ShowChildren)
		assert.Equal(t, 1, page.Version, "it isn't a save of the page")

		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		for _, summary := range pages {
			switch summary.ID {
			case handbook:
				assert.Equal(t, "title", summary.ChildrenSort)
				assert.True(t, summary.ShowChildren)
				assert.False(t, summary.UpdatedAt.IsZero())
			case runbook:
			default:
				assert.Equal(t, "manual", summary.ChildrenSort, "by hand to begin with")
				assert.False(t, summary.ShowChildren)
			}
		}
		assert.ErrorIs(t, svc.SetPageDisplay(ctx, otherWiki, handbook, thunderdome.WikiPageDisplay{ChildrenSort: "manual"}),
			thunderdome.ErrWikiPageNotFound, "a page is set through its own wiki")
	})
}
