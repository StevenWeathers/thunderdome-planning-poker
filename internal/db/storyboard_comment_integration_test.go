package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardComments checks the replies, reactions and mentions of storyboard story comments.
func TestStoryboardComments(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	user := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ($1, 'REGISTERED', $2, true)
			RETURNING id`, name, name+"@example.com")
	}
	author, reader, outsider := user("author"), user("reader"), user("outsider")
	guest := insertUser(t, d)
	team := insert(`INSERT INTO thunderdome.team (name) VALUES ('comments') RETURNING id`)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, team, outsider)

	board := func(t *testing.T, joinCode string) (boardID, storyID string) {
		t.Helper()
		exec(`DELETE FROM thunderdome.notification WHERE user_id = ANY($1::text[]::uuid[])`, []string{author, reader, outsider, guest})
		boardID = insert(`INSERT INTO thunderdome.storyboard (owner_id, name, join_code, team_id)
			VALUES ($1, 'comments', $2, $3) RETURNING id`, author, joinCode, team)
		goal := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'Goal', 'a0') RETURNING id`, boardID)
		column := insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'Column', 'a0') RETURNING id`, boardID, goal)
		storyID = insert(`INSERT INTO thunderdome.storyboard_story
			(storyboard_id, goal_id, column_id, name, content, display_order, author_id)
			VALUES ($1, $2, $3, 'Story', '', 'a0', $4) RETURNING id`, boardID, goal, column, author)
		exec(`INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2), ($1, $3)`,
			boardID, author, reader)

		return boardID, storyID
	}
	comments := func(boardID string) []*thunderdome.StoryComment {
		for _, g := range svc.GetStoryboardGoals(boardID) {
			for _, c := range g.Columns {
				for _, s := range c.Stories {
					return s.Comments
				}
			}
		}

		return nil
	}
	listed := func(id string) []*thunderdome.Notification {
		result, err := notifications.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)

		return result
	}
	mention := func(id string) string {
		return fmt.Sprintf(`<p>hello <span data-mention="%s">@someone</span></p>`, id)
	}

	t.Run("comments are sanitized and an empty one is refused", func(t *testing.T) {
		boardID, storyID := board(t, "")

		_, err := svc.AddStoryComment(boardID, author, storyID, `<p>hi</p><script>alert(1)</script>`, "")
		require.NoError(t, err)
		_, err = svc.AddStoryComment(boardID, author, storyID, `<p></p>`, "")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCommentInvalid)
		_, err = svc.AddStoryComment(boardID, author, storyID, `<script>x</script>`, "")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCommentInvalid)
		_, err = svc.AddStoryComment(boardID, author, "7e1d4a30-0000-4000-8000-000000000000", `<p>hi</p>`, "")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCommentInvalid)

		got := comments(boardID)
		require.Len(t, got, 1)
		assert.Equal(t, "<p>hi</p>", got[0].Comment)
		assert.Nil(t, got[0].ParentID)
		assert.NotNil(t, got[0].Reactions)
	})

	t.Run("replies go one level deep, under a comment of the same story", func(t *testing.T) {
		boardID, storyID := board(t, "")
		_, otherStory := board(t, "")
		_, err := svc.AddStoryComment(boardID, author, storyID, `<p>root</p>`, "")
		require.NoError(t, err)
		root := comments(boardID)[0].ID

		_, err = svc.AddStoryComment(boardID, reader, storyID, `<p>reply</p>`, root)
		require.NoError(t, err)
		replyID := comments(boardID)[1].ID
		require.NotNil(t, comments(boardID)[1].ParentID)
		assert.Equal(t, root, *comments(boardID)[1].ParentID)

		_, err = svc.AddStoryComment(boardID, reader, storyID, `<p>deeper</p>`, replyID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCommentParentInvalid)
		_, err = svc.AddStoryComment(boardID, reader, storyID, `<p>nowhere</p>`, "7e1d4a30-0000-4000-8000-000000000000")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCommentParentInvalid)
		_, err = svc.AddStoryComment(boardID, reader, storyID, `<p>junk</p>`, "nope")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCommentParentInvalid)
		_, err = svc.AddStoryComment(boardID, reader, otherStory, `<p>elsewhere</p>`, root)
		assert.Error(t, err)

		// deleting the comment that started a thread takes its replies along
		_, err = svc.DeleteStoryComment(boardID, author, root)
		require.NoError(t, err)
		assert.Empty(t, comments(boardID))
	})

	t.Run("reactions are added once, removed by their owner, and go with the comment", func(t *testing.T) {
		boardID, storyID := board(t, "")
		otherBoard, _ := board(t, "")
		_, err := svc.AddStoryComment(boardID, author, storyID, `<p>react</p>`, "")
		require.NoError(t, err)
		commentID := comments(boardID)[0].ID

		_, err = svc.StoryCommentReactionAdd(boardID, commentID, reader, "👍")
		require.NoError(t, err)
		_, err = svc.StoryCommentReactionAdd(boardID, commentID, reader, "👍")
		require.NoError(t, err)
		_, err = svc.StoryCommentReactionAdd(boardID, commentID, author, "👍")
		require.NoError(t, err)
		reactions := comments(boardID)[0].Reactions
		require.Len(t, reactions, 2)

		_, err = svc.StoryCommentReactionAdd(otherBoard, commentID, reader, "🎉")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCommentNotFound)
		_, err = svc.StoryCommentReactionAdd(boardID, commentID, reader, "")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCommentInvalid)

		var readers string
		for _, r := range reactions {
			if r.UserID == reader {
				readers = r.ID
			}
		}
		_, err = svc.StoryCommentReactionDelete(boardID, author, readers)
		assert.Error(t, err)
		_, err = svc.StoryCommentReactionDelete(boardID, reader, readers)
		require.NoError(t, err)
		assert.Len(t, comments(boardID)[0].Reactions, 1)
	})

	t.Run("a mention notifies those who can open the board, not the writer or a guest", func(t *testing.T) {
		boardID, storyID := board(t, "")
		exec(`UPDATE thunderdome.storyboard SET name = 'Roadmap board' WHERE id = $1`, boardID)

		_, err := svc.AddStoryComment(boardID, author, storyID, fmt.Sprintf(
			`<p><span data-mention="%s">@a</span> <span data-mention="%s">@r</span> <span data-mention="%s">@g</span></p>`,
			author, reader, guest), "")
		require.NoError(t, err)

		told := listed(reader)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeStoryboardMentioned, told[0].Type)
		assert.Equal(t, boardID, *told[0].ReferenceID)
		assert.Equal(t, "Roadmap board", told[0].Data["name"])
		assert.Equal(t, storyID, told[0].Data["storyId"])
		assert.Equal(t, "author", told[0].Data["actor"])
		assert.Empty(t, listed(author))
		assert.Empty(t, listed(guest))

		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 500)
		require.NoError(t, err)
		var found bool
		for _, q := range queued {
			if q.StoryboardID == boardID {
				found = true
				assert.Equal(t, thunderdome.NotificationTypeStoryboardMentioned, q.Type)
				assert.Equal(t, "Story", q.StoryName)
				assert.Equal(t, storyID, q.StoryID)
				assert.Equal(t, "reader@example.com", q.UserEmail)
			}
		}
		assert.True(t, found, "the mention is queued to be emailed")
	})

	t.Run("a mention on each story is its own notice", func(t *testing.T) {
		boardID, first := board(t, "")
		second := insert(`INSERT INTO thunderdome.storyboard_story
			(storyboard_id, goal_id, column_id, name, content, display_order, author_id)
			SELECT storyboard_id, goal_id, column_id, 'Second', '', 'a1', author_id
			FROM thunderdome.storyboard_story WHERE id = $1 RETURNING id`, first)

		for _, storyID := range []string{first, second, second} {
			_, err := svc.AddStoryComment(boardID, author, storyID, mention(reader), "")
			require.NoError(t, err)
		}

		stories := make([]string, 0)
		for _, notice := range listed(reader) {
			stories = append(stories, fmt.Sprint(notice.Data["storyId"]))
		}
		assert.ElementsMatch(t, []string{first, second}, stories)
	})

	t.Run("a board with a join code notifies only those who joined it", func(t *testing.T) {
		boardID, storyID := board(t, "secret")

		_, err := svc.AddStoryComment(boardID, author, storyID, mention(outsider), "")
		require.NoError(t, err)
		_, err = svc.AddStoryComment(boardID, author, storyID, mention(reader), "")
		require.NoError(t, err)

		assert.Empty(t, listed(outsider))
		assert.Len(t, listed(reader), 1)
	})

	t.Run("a reply notifies the one replied to, once, and a mention wins over a reply", func(t *testing.T) {
		boardID, storyID := board(t, "")
		_, err := svc.AddStoryComment(boardID, reader, storyID, `<p>root</p>`, "")
		require.NoError(t, err)
		root := comments(boardID)[0].ID

		_, err = svc.AddStoryComment(boardID, author, storyID, `<p>reply</p>`, root)
		require.NoError(t, err)
		told := listed(reader)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeStoryboardReply, told[0].Type)

		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, reader)
		_, err = svc.AddStoryComment(boardID, author, storyID, mention(reader), root)
		require.NoError(t, err)
		told = listed(reader)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeStoryboardMentioned, told[0].Type)

		// replying to oneself tells nobody
		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, reader)
		_, err = svc.AddStoryComment(boardID, reader, storyID, `<p>me again</p>`, root)
		require.NoError(t, err)
		assert.Empty(t, listed(reader))
	})

	t.Run("an edit notifies only those newly mentioned", func(t *testing.T) {
		boardID, storyID := board(t, "")
		_, err := svc.AddStoryComment(boardID, author, storyID, mention(reader), "")
		require.NoError(t, err)
		commentID := comments(boardID)[0].ID
		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, reader)

		_, err = svc.EditStoryComment(boardID, author, commentID, mention(reader)+" again")
		require.NoError(t, err)
		assert.Empty(t, listed(reader), "still mentioned, not newly")

		_, err = svc.EditStoryComment(boardID, author, commentID, mention(reader)+mention(outsider))
		require.NoError(t, err)
		assert.Len(t, listed(outsider), 1)
		assert.Empty(t, listed(reader))
	})

	t.Run("those who can be mentioned are the joined, and the team of an open board", func(t *testing.T) {
		boardID, _ := board(t, "")
		closedID, _ := board(t, "secret")

		open, err := svc.GetStoryboardMentionable(ctx, boardID)
		require.NoError(t, err)
		ids := make([]string, 0)
		for _, p := range open {
			ids = append(ids, p.ID)
		}
		assert.ElementsMatch(t, []string{author, reader, outsider}, ids)

		closed, err := svc.GetStoryboardMentionable(ctx, closedID)
		require.NoError(t, err)
		assert.Len(t, closed, 2)
	})
}
