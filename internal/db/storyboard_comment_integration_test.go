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

// TestStoryboardComments checks who can be mentioned in a story comment and who is told. TestCommentThreads checks
// the rest.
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
	listed := func(id string) []*thunderdome.Notification {
		result, err := notifications.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)

		return result
	}
	mention := func(id string) string {
		return fmt.Sprintf(`<p>hello <span data-mention="%s">@someone</span></p>`, id)
	}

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
