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

func TestWikiShareWithSubpages(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	page := func(title string, parent *string) string {
		id, err := svc.CreatePage(ctx, wikiID, author, parent,
			thunderdome.WikiPageInput{Title: title, BodyHTML: "<p>" + title + " body</p>"})
		require.NoError(t, err)
		return id
	}
	// Home has Guide and Setup, Guide has Tips, and Other is beside Home
	home := page("Home", nil)
	guide := page("Guide", &home)
	setup := page("Setup", &home)
	tips := page("Tips", &guide)
	other := page("Other", nil)
	titles := func(shared *thunderdome.SharedWikiPage) []string {
		var out []string
		for _, p := range shared.Tree {
			out = append(out, p.Title)
		}
		return out
	}

	t.Run("a link to one page covers only it", func(t *testing.T) {
		token, err := svc.CreatePageShare(ctx, wikiID, home, false)
		require.NoError(t, err)
		shared, err := svc.GetSharedPage(ctx, token, "")
		require.NoError(t, err)
		assert.Equal(t, home, shared.ID)
		assert.Empty(t, shared.Tree)
		_, err = svc.GetSharedPage(ctx, token, guide)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		_, err = svc.GetSharedPage(ctx, token, home)
		assert.NoError(t, err, "its own page by ID is it")
		share, err := svc.GetPageShare(ctx, wikiID, home)
		require.NoError(t, err)
		assert.Equal(t, token, share.Token)
		assert.False(t, share.Subpages)
	})

	token, err := svc.CreatePageShare(ctx, wikiID, home, true)
	require.NoError(t, err)

	t.Run("a link with sub pages shows the tree below the page and nothing above or beside it", func(t *testing.T) {
		shared, err := svc.GetSharedPage(ctx, token, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"Home", "Guide", "Setup", "Tips"}, titles(shared))
		assert.Nil(t, shared.Tree[0].ParentID, "the page of the link is the top whatever is above it")
		assert.Equal(t, home, *shared.Tree[1].ParentID)
		assert.Equal(t, guide, *shared.Tree[3].ParentID)
		assert.Equal(t, home, shared.RootID)

		for _, id := range []string{guide, setup, tips} {
			sub, err := svc.GetSharedPage(ctx, token, id)
			require.NoError(t, err)
			assert.Equal(t, id, sub.ID)
			assert.Equal(t, home, sub.RootID)
			assert.Len(t, sub.Tree, 4)
		}
		sub, err := svc.GetSharedPage(ctx, token, tips)
		require.NoError(t, err)
		assert.Contains(t, sub.BodyHTML, "Tips body")

		_, err = svc.GetSharedPage(ctx, token, other)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "a page beside it")
		_, err = svc.GetSharedPage(ctx, token, "not-an-id")
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
	})

	t.Run("a page of the link's own isn't shared by the link above it", func(t *testing.T) {
		below, err := svc.CreatePageShare(ctx, wikiID, guide, true)
		require.NoError(t, err)
		shared, err := svc.GetSharedPage(ctx, below, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"Guide", "Tips"}, titles(shared))
		_, err = svc.GetSharedPage(ctx, below, setup)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		require.NoError(t, svc.DeletePageShare(ctx, wikiID, guide))
		_, err = svc.GetSharedPage(ctx, below, "")
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
	})

	t.Run("pages added later are included, those moved out or deleted stop being served", func(t *testing.T) {
		later := page("Later", &setup)
		shared, err := svc.GetSharedPage(ctx, token, later)
		require.NoError(t, err)
		assert.Equal(t, later, shared.ID)

		require.NoError(t, svc.MovePage(ctx, wikiID, later, author, &other, 0))
		_, err = svc.GetSharedPage(ctx, token, later)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "moved out")

		require.NoError(t, svc.DeletePage(ctx, wikiID, guide, author, true))
		_, err = svc.GetSharedPage(ctx, token, guide)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "deleted")
		_, err = svc.GetSharedPage(ctx, token, tips)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "below one deleted")
		shared, err = svc.GetSharedPage(ctx, token, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"Home", "Setup"}, titles(shared))
		require.NoError(t, svc.RestorePage(ctx, wikiID, guide, author, true))
	})

	t.Run("taking the link away ends all of it", func(t *testing.T) {
		require.NoError(t, svc.DeletePageShare(ctx, wikiID, home))
		for _, id := range []string{"", home, setup} {
			_, err := svc.GetSharedPage(ctx, token, id)
			assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		}
		share, err := svc.GetPageShare(ctx, wikiID, home)
		require.NoError(t, err)
		assert.Empty(t, share.Token)
		assert.False(t, share.Subpages)

		again, err := svc.CreatePageShare(ctx, wikiID, home, false)
		require.NoError(t, err)
		shared, err := svc.GetSharedPage(ctx, again, "")
		require.NoError(t, err)
		assert.Empty(t, shared.Tree, "a new link doesn't keep the old choice")
	})
}
