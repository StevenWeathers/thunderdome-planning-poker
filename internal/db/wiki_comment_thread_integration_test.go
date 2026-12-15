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

func TestWikiCommentResolveAndAnchor(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, other := insertUser(t, d), insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	elsewhere, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.orgProject})
	require.NoError(t, err)
	pageID, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Plan"})
	require.NoError(t, err)

	anchor := &thunderdome.WikiCommentAnchor{Quote: "  the launch date ", Prefix: "move ", Suffix: " to May"}
	require.NoError(t, svc.AddAnchoredComment(ctx, wikiID, pageID, author, "<p>Why?</p>", "", anchor))
	require.NoError(t, svc.AddComment(ctx, wikiID, pageID, author, "<p>Whole page</p>", ""))
	comments, err := svc.ListComments(ctx, wikiID, pageID)
	require.NoError(t, err)
	require.Len(t, comments, 2)
	require.NotNil(t, comments[0].Anchor)
	assert.Equal(t, "  the launch date ", comments[0].Anchor.Quote)
	assert.Equal(t, "move ", comments[0].Anchor.Prefix)
	assert.Nil(t, comments[1].Anchor)
	assert.Nil(t, comments[0].ResolvedAt)

	t.Run("a reply or an oversized quote isn't anchored", func(t *testing.T) {
		assert.ErrorIs(t, svc.AddAnchoredComment(ctx, wikiID, pageID, other, "<p>Re</p>", comments[0].ID, anchor),
			thunderdome.ErrWikiCommentInvalid)
		tooLong := &thunderdome.WikiCommentAnchor{Quote: strings.Repeat("x", thunderdome.WikiCommentAnchorQuoteMax+1)}
		assert.ErrorIs(t, svc.AddAnchoredComment(ctx, wikiID, pageID, other, "<p>Hi</p>", "", tooLong),
			thunderdome.ErrWikiCommentInvalid)
	})

	t.Run("a blank quote is a comment on the page", func(t *testing.T) {
		require.NoError(t, svc.AddAnchoredComment(ctx, wikiID, pageID, other, "<p>Blank</p>", "",
			&thunderdome.WikiCommentAnchor{Quote: "   "}))
		listed, err := svc.ListComments(ctx, wikiID, pageID)
		require.NoError(t, err)
		require.Len(t, listed, 3)
		assert.Nil(t, listed[2].Anchor)
	})

	t.Run("a thread is resolved and reopened, showing who and when", func(t *testing.T) {
		require.NoError(t, svc.ResolveComment(ctx, wikiID, other, comments[0].ID, true))
		listed, err := svc.ListComments(ctx, wikiID, pageID)
		require.NoError(t, err)
		require.NotNil(t, listed[0].ResolvedAt)
		assert.NotEmpty(t, listed[0].ResolvedByName)
		assert.Nil(t, listed[1].ResolvedAt)

		require.NoError(t, svc.ResolveComment(ctx, wikiID, other, comments[0].ID, true), "again is no harm")
		require.NoError(t, svc.ResolveComment(ctx, wikiID, other, comments[0].ID, false))
		listed, err = svc.ListComments(ctx, wikiID, pageID)
		require.NoError(t, err)
		assert.Nil(t, listed[0].ResolvedAt)
		assert.Empty(t, listed[0].ResolvedByName)
	})

	t.Run("only a thread of the wiki's own is", func(t *testing.T) {
		assert.ErrorIs(t, svc.ResolveComment(ctx, elsewhere, other, comments[0].ID, true),
			thunderdome.ErrWikiCommentNotFound)
		assert.ErrorIs(t, svc.ResolveComment(ctx, wikiID, other, "not-an-id", true), thunderdome.ErrWikiCommentNotFound)
		require.NoError(t, svc.AddComment(ctx, wikiID, pageID, other, "<p>Reply</p>", comments[0].ID))
		listed, err := svc.ListComments(ctx, wikiID, pageID)
		require.NoError(t, err)
		var reply string
		for _, c := range listed {
			if c.ParentID != nil {
				reply = c.ID
			}
		}
		assert.ErrorIs(t, svc.ResolveComment(ctx, wikiID, other, reply, true), thunderdome.ErrWikiCommentNotFound,
			"a reply isn't a thread")
	})
}
