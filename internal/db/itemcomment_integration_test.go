package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestItemComments(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	author, other := insertUser(t, d), insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(projectID string) string {
		item, err := items.CreateItem(ctx, projectID, author,
			thunderdome.ItemInput{Title: "item", TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)

		return item.ID
	}
	itemID := newItem(f.teamProject)
	comment := func(userID string, parentID string, content string) *thunderdome.ItemComment {
		c, err := items.CreateItemComment(ctx, f.teamProject, itemID, userID, parentID, content)
		require.NoError(t, err)

		return c
	}
	list := func() []*thunderdome.ItemComment {
		comments, err := items.ListItemComments(ctx, f.teamProject, itemID)
		require.NoError(t, err)

		return comments
	}
	clear := func() { exec(`DELETE FROM thunderdome.project_item_comment`) }

	t.Run("comments are sanitized and hold their replies in order", func(t *testing.T) {
		first := comment(author, "", `<p>first</p><script>alert(1)</script>`)
		second := comment(other, "", "<p>second</p>")
		comment(other, first.ID, "<p>reply one</p>")
		comment(author, first.ID, "<p>reply two</p>")

		got := list()
		require.Len(t, got, 2)
		assert.Equal(t, "<p>first</p>", got[0].Content)
		assert.Equal(t, author, got[0].Author.ID)
		assert.Equal(t, "integration", got[0].Author.Name)
		assert.False(t, got[0].IsEdited)
		require.Len(t, got[0].Replies, 2)
		assert.Equal(t, "<p>reply one</p>", got[0].Replies[0].Content)
		assert.Equal(t, first.ID, *got[0].Replies[1].ParentID)
		assert.Equal(t, second.ID, got[1].ID)
		assert.Empty(t, got[1].Replies)
		clear()
	})

	t.Run("a comment must say or show something", func(t *testing.T) {
		for _, content := range []string{"", "<p><br></p>", "<p> &nbsp; </p>", "<script>alert(1)</script>"} {
			_, err := items.CreateItemComment(ctx, f.teamProject, itemID, author, "", content)
			assert.ErrorIs(t, err, thunderdome.ErrCommentEmpty, content)
		}
		comment(author, "", `<p><img src="/api/projects/x/images/y" alt=""></p>`)
		clear()
	})

	t.Run("replies are one level deep and stay with their item", func(t *testing.T) {
		parent := comment(author, "", "<p>parent</p>")
		reply := comment(author, parent.ID, "<p>reply</p>")
		_, err := items.CreateItemComment(ctx, f.teamProject, itemID, author, reply.ID, "<p>deeper</p>")
		assert.ErrorIs(t, err, thunderdome.ErrCommentReplyInvalid)

		elsewhere := newItem(f.teamProject)
		_, err = items.CreateItemComment(ctx, f.teamProject, elsewhere, author, parent.ID, "<p>wrong item</p>")
		assert.ErrorIs(t, err, thunderdome.ErrCommentReplyInvalid)
		clear()
	})

	t.Run("only the author edits", func(t *testing.T) {
		c := comment(author, "", "<p>mine</p>")
		_, err := items.UpdateItemComment(ctx, f.teamProject, itemID, c.ID, other, "<p>theirs</p>")
		assert.ErrorIs(t, err, thunderdome.ErrCommentForbidden)
		_, err = items.UpdateItemComment(ctx, f.teamProject, itemID, c.ID, author, "<p></p>")
		assert.ErrorIs(t, err, thunderdome.ErrCommentEmpty)
		updated, err := items.UpdateItemComment(ctx, f.teamProject, itemID, c.ID, author, "<p>changed</p>")
		require.NoError(t, err)
		assert.Equal(t, "<p>changed</p>", updated.Content)
		assert.True(t, updated.IsEdited)
		clear()
	})

	t.Run("deleting keeps replies under an emptied comment until the last goes", func(t *testing.T) {
		parent := comment(author, "", "<p>parent</p>")
		one := comment(other, parent.ID, "<p>one</p>")
		two := comment(other, parent.ID, "<p>two</p>")

		assert.ErrorIs(t, items.DeleteItemComment(ctx, f.teamProject, itemID, parent.ID, other, false),
			thunderdome.ErrCommentForbidden)
		require.NoError(t, items.DeleteItemComment(ctx, f.teamProject, itemID, parent.ID, author, false))

		got := list()
		require.Len(t, got, 1)
		assert.True(t, got[0].IsDeleted)
		assert.False(t, got[0].IsEdited)
		assert.Empty(t, got[0].Content)
		assert.Nil(t, got[0].Author)
		assert.Len(t, got[0].Replies, 2)

		_, err := items.UpdateItemComment(ctx, f.teamProject, itemID, parent.ID, author, "<p>back</p>")
		assert.ErrorIs(t, err, thunderdome.ErrCommentNotFound)

		require.NoError(t, items.DeleteItemComment(ctx, f.teamProject, itemID, one.ID, other, false))
		assert.Len(t, list(), 1)
		// someone else, as a project admin
		require.NoError(t, items.DeleteItemComment(ctx, f.teamProject, itemID, two.ID, author, true))
		assert.Empty(t, list())
	})

	t.Run("comments are reached only through their item and project", func(t *testing.T) {
		c := comment(author, "", "<p>here</p>")
		solo := newItem(f.soloProject)

		_, err := items.ListItemComments(ctx, f.soloProject, itemID)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		_, err = items.CreateItemComment(ctx, f.soloProject, itemID, author, "", "<p>x</p>")
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		_, err = items.UpdateItemComment(ctx, f.soloProject, solo, c.ID, author, "<p>x</p>")
		assert.ErrorIs(t, err, thunderdome.ErrCommentNotFound)
		assert.ErrorIs(t, items.DeleteItemComment(ctx, f.soloProject, itemID, c.ID, author, true),
			thunderdome.ErrCommentNotFound)
		assert.ErrorIs(t, items.DeleteItemComment(ctx, f.teamProject, newItem(f.teamProject), c.ID, author, true),
			thunderdome.ErrCommentNotFound)
		clear()
	})

	t.Run("images in comments survive the cleanup until the comment goes", func(t *testing.T) {
		image, err := items.CreateImage(ctx, f.teamProject, author,
			thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}, thunderdome.ProjectImagesMaxTotalBytes)
		require.NoError(t, err)
		c := comment(author, "", `<p><img src="/api/projects/x/images/`+image+`" alt="a"></p>`)
		exec(`UPDATE thunderdome.project_image SET created_at = NOW() - INTERVAL '2 days'`)

		other := comment(author, "", "<p>another</p>")
		require.NoError(t, items.DeleteItemComment(ctx, f.teamProject, itemID, other.ID, author, false))
		_, err = items.GetImage(ctx, f.teamProject, image)
		assert.NoError(t, err)

		require.NoError(t, items.DeleteItemComment(ctx, f.teamProject, itemID, c.ID, author, false))
		_, err = items.GetImage(ctx, f.teamProject, image)
		assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
	})

	t.Run("reactions are one of each emoji by a person, oldest first, and only their own come back", func(t *testing.T) {
		parent := comment(author, "", "<p>parent</p>")
		reply := comment(other, parent.ID, "<p>reply</p>")

		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, parent.ID, author, "👍"))
		// the same again, and with spaces round it, adds nothing
		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, parent.ID, author, " 👍 "))
		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, parent.ID, other, "👍"))
		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, parent.ID, author, "🎉"))
		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, reply.ID, author, "👀"))

		got := list()
		require.Len(t, got, 1)
		require.Len(t, got[0].Reactions, 3)
		assert.Equal(t, "👍", got[0].Reactions[0].Reaction)
		assert.Equal(t, author, got[0].Reactions[0].UserID)
		assert.Equal(t, "integration", got[0].Reactions[0].UserName)
		assert.Equal(t, "👍", got[0].Reactions[1].Reaction)
		assert.Equal(t, other, got[0].Reactions[1].UserID)
		assert.Equal(t, "🎉", got[0].Reactions[2].Reaction)
		require.Len(t, got[0].Replies[0].Reactions, 1)
		assert.Equal(t, "👀", got[0].Replies[0].Reactions[0].Reaction)

		// a comment nobody reacted to has an empty list, not null
		bare := comment(author, "", "<p>bare</p>")
		assert.NotNil(t, bare.Reactions)
		assert.Empty(t, bare.Reactions)

		// taking back is for one's own reaction only, in its own comment, item and project
		mine := got[0].Reactions[0].ID
		theirs := got[0].Reactions[1].ID
		assert.ErrorIs(t, items.RemoveItemCommentReaction(ctx, f.teamProject, itemID, parent.ID, author, theirs),
			thunderdome.ErrCommentReactionNotFound)
		assert.ErrorIs(t, items.RemoveItemCommentReaction(ctx, f.teamProject, itemID, reply.ID, author, mine),
			thunderdome.ErrCommentReactionNotFound)
		assert.ErrorIs(t, items.RemoveItemCommentReaction(ctx, f.teamProject, newItem(f.teamProject), parent.ID, author,
			mine), thunderdome.ErrCommentReactionNotFound)
		assert.ErrorIs(t, items.RemoveItemCommentReaction(ctx, f.soloProject, itemID, parent.ID, author, mine),
			thunderdome.ErrItemNotFound)
		require.NoError(t, items.RemoveItemCommentReaction(ctx, f.teamProject, itemID, parent.ID, author, mine))
		assert.ErrorIs(t, items.RemoveItemCommentReaction(ctx, f.teamProject, itemID, parent.ID, author, mine),
			thunderdome.ErrCommentReactionNotFound)
		assert.Len(t, list()[0].Reactions, 2)

		// a reaction can be made again once taken back
		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, parent.ID, author, "👍"))
		assert.Len(t, list()[0].Reactions, 3)
		clear()
	})

	t.Run("a reaction needs an emoji, and a comment of the item that can still be reacted to", func(t *testing.T) {
		c := comment(author, "", "<p>here</p>")
		for _, reaction := range []string{"", "   ", strings.Repeat("a", thunderdome.CommentReactionMaxLength+1)} {
			assert.ErrorIs(t, items.ReactToItemComment(ctx, f.teamProject, itemID, c.ID, author, reaction),
				thunderdome.ErrCommentReactionInvalid, reaction)
		}
		assert.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, c.ID, author,
			strings.Repeat("a", thunderdome.CommentReactionMaxLength)))

		assert.ErrorIs(t, items.ReactToItemComment(ctx, f.teamProject, itemID, uuid.NewString(), author, "👍"),
			thunderdome.ErrCommentNotFound)
		assert.ErrorIs(t, items.ReactToItemComment(ctx, f.teamProject, newItem(f.teamProject), c.ID, author, "👍"),
			thunderdome.ErrCommentNotFound)
		assert.ErrorIs(t, items.ReactToItemComment(ctx, f.soloProject, itemID, c.ID, author, "👍"),
			thunderdome.ErrItemNotFound)

		// imported comments take reactions too
		exec(`UPDATE thunderdome.project_item_comment SET user_id = NULL, imported_author = 'Someone' WHERE id = $1`, c.ID)
		assert.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, c.ID, author, "👍"))

		// an archived item's comments are read only
		require.NoError(t, items.ArchiveItem(ctx, f.teamProject, itemID, author))
		assert.ErrorIs(t, items.ReactToItemComment(ctx, f.teamProject, itemID, c.ID, author, "🎉"),
			thunderdome.ErrItemArchived)
		got := list()[0].Reactions
		require.Len(t, got, 2)
		assert.ErrorIs(t, items.RemoveItemCommentReaction(ctx, f.teamProject, itemID, c.ID, author, got[1].ID),
			thunderdome.ErrItemArchived)
		require.NoError(t, items.RestoreItem(ctx, f.teamProject, itemID, author))
		clear()
	})

	t.Run("an emptied comment loses its reactions, and a deleted one and a leaving person's go too", func(t *testing.T) {
		count := func() (n int) {
			require.NoError(t, d.DB.QueryRow(
				`SELECT COUNT(*) FROM thunderdome.project_item_comment_reaction`).Scan(&n))
			return n
		}
		parent := comment(author, "", "<p>parent</p>")
		reply := comment(other, parent.ID, "<p>reply</p>")
		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, parent.ID, other, "👍"))
		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, reply.ID, author, "👍"))
		assert.Equal(t, 2, count())

		// emptied to hold its reply, it can't be reacted to and keeps none
		require.NoError(t, items.DeleteItemComment(ctx, f.teamProject, itemID, parent.ID, author, false))
		got := list()
		require.Len(t, got, 1)
		assert.True(t, got[0].IsDeleted)
		assert.Empty(t, got[0].Reactions)
		assert.Len(t, got[0].Replies[0].Reactions, 1)
		assert.ErrorIs(t, items.ReactToItemComment(ctx, f.teamProject, itemID, parent.ID, author, "🎉"),
			thunderdome.ErrCommentNotFound)
		assert.Equal(t, 1, count())

		// the last reply takes the comment and the reactions with it
		require.NoError(t, items.DeleteItemComment(ctx, f.teamProject, itemID, reply.ID, other, false))
		assert.Zero(t, count())

		// someone who leaves takes their reactions
		leaving := insertUser(t, d)
		c := comment(author, "", "<p>stays</p>")
		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, c.ID, leaving, "👍"))
		require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, itemID, c.ID, author, "👍"))
		exec(`DELETE FROM thunderdome.users WHERE id = $1`, leaving)
		assert.Equal(t, 1, count())
		clear()
	})

	t.Run("comments go with their item, and outlive their author", func(t *testing.T) {
		leaving := insertUser(t, d)
		parent := comment(leaving, "", "<p>parent</p>")
		comment(author, parent.ID, "<p>reply</p>")
		exec(`DELETE FROM thunderdome.users WHERE id = $1`, leaving)
		got := list()
		require.Len(t, got, 1)
		assert.Nil(t, got[0].Author)
		assert.Equal(t, "<p>parent</p>", got[0].Content)

		require.NoError(t, items.DeleteItem(ctx, f.teamProject, itemID, author, false))
		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item_comment`).Scan(&count))
		assert.Zero(t, count)
	})
}
