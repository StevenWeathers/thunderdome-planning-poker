package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestCheckinComments checks the replies, reactions and mentions of team check-in comments.
func TestCheckinComments(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &team.CheckinService{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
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
	author, reader, viewer, outsider := user("author"), user("reader"), user("viewer"), user("outsider")
	guest := insertUser(t, d)
	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('Check-in crew') RETURNING id`)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER'), ($1, $3, 'MEMBER'), ($1, $4, 'VIEWER')`,
		teamID, author, reader, viewer)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, guest)
	otherTeam := insert(`INSERT INTO thunderdome.team (name) VALUES ('Other crew') RETURNING id`)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, otherTeam, author)

	day := "2027-02-08"
	checkin := func(t *testing.T) string {
		t.Helper()
		exec(`DELETE FROM thunderdome.notification WHERE user_id = ANY($1::text[]::uuid[])`,
			[]string{author, reader, viewer, outsider, guest})
		exec(`DELETE FROM thunderdome.team_checkin WHERE team_id = $1`, teamID)

		return insert(`INSERT INTO thunderdome.team_checkin (team_id, user_id, today, checkin_date)
			VALUES ($1, $2, 'work', $3) RETURNING id`, teamID, author, day)
	}
	comments := func() []*thunderdome.CheckinComment {
		list, err := svc.CheckinList(ctx, teamID, day)
		require.NoError(t, err)
		if len(list) == 0 {
			return nil
		}

		return list[0].Comments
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
		checkinID := checkin(t)

		require.NoError(t, svc.CheckinComment(ctx, teamID, checkinID, author, `<p>hi</p><script>alert(1)</script>`, ""))
		assert.ErrorIs(t, svc.CheckinComment(ctx, teamID, checkinID, author, `<p></p>`, ""),
			thunderdome.ErrCheckinCommentInvalid)
		assert.ErrorIs(t, svc.CheckinComment(ctx, teamID, checkinID, author, `<script>x</script>`, ""),
			thunderdome.ErrCheckinCommentInvalid)
		assert.EqualError(t, svc.CheckinComment(ctx, teamID, checkinID, viewer, `<p>hi</p>`, ""), "REQUIRES_TEAM_USER")
		assert.EqualError(t, svc.CheckinComment(ctx, otherTeam, checkinID, author, `<p>hi</p>`, ""), "CHECKIN_NOT_FOUND")

		got := comments()
		require.Len(t, got, 1)
		assert.Equal(t, "<p>hi</p>", got[0].Comment)
		assert.Nil(t, got[0].ParentID)
		assert.NotNil(t, got[0].Reactions)
		assert.ErrorIs(t, svc.CheckinCommentEdit(ctx, teamID, author, got[0].ID, `<p></p>`),
			thunderdome.ErrCheckinCommentInvalid)
	})

	t.Run("replies go one level deep, under a comment of the same check-in", func(t *testing.T) {
		checkinID := checkin(t)
		otherCheckin := insert(`INSERT INTO thunderdome.team_checkin (team_id, user_id, today, checkin_date)
			VALUES ($1, $2, 'more', $3) RETURNING id`, teamID, reader, day)
		require.NoError(t, svc.CheckinComment(ctx, teamID, checkinID, author, `<p>root</p>`, ""))
		root := comments()[0].ID

		require.NoError(t, svc.CheckinComment(ctx, teamID, checkinID, reader, `<p>reply</p>`, root))
		var replyID string
		for _, c := range comments() {
			if c.ParentID != nil {
				replyID = c.ID
				assert.Equal(t, root, *c.ParentID)
			}
		}
		require.NotEmpty(t, replyID)

		assert.ErrorIs(t, svc.CheckinComment(ctx, teamID, checkinID, reader, `<p>deeper</p>`, replyID),
			thunderdome.ErrCheckinCommentParentInvalid)
		assert.ErrorIs(t, svc.CheckinComment(ctx, teamID, checkinID, reader, `<p>nowhere</p>`,
			"7e1d4a30-0000-4000-8000-000000000000"), thunderdome.ErrCheckinCommentParentInvalid)
		assert.ErrorIs(t, svc.CheckinComment(ctx, teamID, checkinID, reader, `<p>junk</p>`, "nope"),
			thunderdome.ErrCheckinCommentParentInvalid)
		assert.ErrorIs(t, svc.CheckinComment(ctx, teamID, otherCheckin, reader, `<p>elsewhere</p>`, root),
			thunderdome.ErrCheckinCommentParentInvalid)

		// deleting the comment that started a thread takes its replies along
		require.NoError(t, svc.CheckinCommentDelete(ctx, teamID, author, root))
		for _, c := range comments() {
			assert.NotEqual(t, replyID, c.ID)
		}
	})

	t.Run("reactions are added once, removed by their owner, and go with the comment", func(t *testing.T) {
		checkinID := checkin(t)
		require.NoError(t, svc.CheckinComment(ctx, teamID, checkinID, author, `<p>react</p>`, ""))
		commentID := comments()[0].ID

		require.NoError(t, svc.CheckinCommentReactionAdd(ctx, teamID, commentID, reader, "👍"))
		require.NoError(t, svc.CheckinCommentReactionAdd(ctx, teamID, commentID, reader, "👍"))
		require.NoError(t, svc.CheckinCommentReactionAdd(ctx, teamID, commentID, author, "👍"))
		reactions := comments()[0].Reactions
		require.Len(t, reactions, 2)

		assert.EqualError(t, svc.CheckinCommentReactionAdd(ctx, otherTeam, commentID, author, "🎉"), "CHECKIN_COMMENT_NOT_FOUND")
		assert.EqualError(t, svc.CheckinCommentReactionAdd(ctx, teamID, commentID, viewer, "🎉"), "REQUIRES_TEAM_USER")
		assert.ErrorIs(t, svc.CheckinCommentReactionAdd(ctx, teamID, commentID, reader, ""),
			thunderdome.ErrCheckinCommentInvalid)

		var readers string
		for _, r := range reactions {
			if r.UserID == reader {
				readers = r.ID
			}
		}
		assert.Error(t, svc.CheckinCommentReactionDelete(ctx, teamID, author, readers))
		assert.Error(t, svc.CheckinCommentReactionDelete(ctx, otherTeam, reader, readers))
		require.NoError(t, svc.CheckinCommentReactionDelete(ctx, teamID, reader, readers))
		assert.Len(t, comments()[0].Reactions, 1)
	})

	t.Run("a mention on each check-in is its own notice and names the day it was made", func(t *testing.T) {
		first := checkin(t)
		second := insert(`INSERT INTO thunderdome.team_checkin (team_id, user_id, today, checkin_date)
			VALUES ($1, $2, 'more work', $3) RETURNING id`, teamID, reader, day)

		for _, id := range []string{first, second, second} {
			require.NoError(t, svc.CheckinComment(ctx, teamID, id, author,
				fmt.Sprintf(`<p><span data-mention="%s">@r</span></p>`, reader), ""))
		}

		targets := make([]string, 0)
		for _, notice := range listed(reader) {
			targets = append(targets, fmt.Sprint(notice.Data["checkinId"]))
			assert.Equal(t, day, notice.Data["checkinDate"])
		}
		assert.ElementsMatch(t, []string{first, second}, targets)
	})

	t.Run("a mention notifies the team, not the writer, a guest or someone off the team", func(t *testing.T) {
		checkinID := checkin(t)

		require.NoError(t, svc.CheckinComment(ctx, teamID, checkinID, author, fmt.Sprintf(
			`<p><span data-mention="%s">@a</span> <span data-mention="%s">@r</span> <span data-mention="%s">@g</span> <span data-mention="%s">@o</span></p>`,
			author, reader, guest, outsider), ""))

		told := listed(reader)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeCheckinMentioned, told[0].Type)
		assert.Equal(t, teamID, *told[0].ReferenceID)
		assert.Equal(t, "Check-in crew", told[0].Data["name"])
		assert.Equal(t, "author", told[0].Data["actor"])
		assert.Empty(t, listed(author))
		assert.Empty(t, listed(guest))
		assert.Empty(t, listed(outsider))

		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 500)
		require.NoError(t, err)
		var found bool
		for _, q := range queued {
			if q.CheckinTeamID == teamID {
				found = true
				assert.Equal(t, thunderdome.NotificationTypeCheckinMentioned, q.Type)
				assert.Equal(t, "Check-in crew", q.CheckinTeamName)
				assert.Equal(t, checkinID, q.CheckinID, "the email can open the comments of the check-in")
				assert.Equal(t, day, q.CheckinDate)
				assert.Equal(t, "reader@example.com", q.UserEmail)
			}
		}
		assert.True(t, found, "the mention is queued to be emailed")
	})

	t.Run("an admin who leaves the team is no longer emailed, as they are no longer told", func(t *testing.T) {
		checkinID := checkin(t)
		admin := insert(`INSERT INTO thunderdome.users (name, type, email, verified) VALUES ('admin', 'ADMIN', 'admin@example.com', true)
			RETURNING id`)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, admin)
		require.NoError(t, svc.CheckinComment(ctx, teamID, checkinID, author, mention(admin), ""))
		require.Len(t, listed(admin), 1)

		exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, teamID, admin)

		assert.Empty(t, listed(admin))
		queued, err := notifications.ItemEmailClaim(ctx, 5, time.Minute, 500)
		require.NoError(t, err)
		for _, q := range queued {
			assert.NotEqual(t, "admin@example.com", q.UserEmail)
		}
	})

	t.Run("a reply notifies the writer it answers once, and an edit only those it newly mentions", func(t *testing.T) {
		checkinID := checkin(t)
		require.NoError(t, svc.CheckinComment(ctx, teamID, checkinID, author, `<p>root</p>`, ""))
		root := comments()[0].ID

		require.NoError(t, svc.CheckinComment(ctx, teamID, checkinID, reader, `<p>reply</p>`, root))
		told := listed(author)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeCheckinReply, told[0].Type)

		// mentioning the writer of the comment replied to is one notice, of the mention
		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, author)
		require.NoError(t, svc.CheckinComment(ctx, teamID, checkinID, reader, mention(author), root))
		told = listed(author)
		require.Len(t, told, 1)
		assert.Equal(t, thunderdome.NotificationTypeCheckinMentioned, told[0].Type)

		var own string
		for _, c := range comments() {
			if c.UserID == reader && c.Comment == `<p>reply</p>` {
				own = c.ID
			}
		}
		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, author)
		require.NoError(t, svc.CheckinCommentEdit(ctx, teamID, reader, own, mention(author)))
		assert.Len(t, listed(author), 1)
		exec(`DELETE FROM thunderdome.notification WHERE user_id = $1`, author)
		require.NoError(t, svc.CheckinCommentEdit(ctx, teamID, reader, own, mention(author)+`<p>again</p>`))
		assert.Empty(t, listed(author), "a mention that was already there is not told again")
	})
}
