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

// TestCheckinComments checks who is told of a check-in comment, and how. TestCommentThreads checks the rest.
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

	day := "2027-02-08"
	checkin := func(t *testing.T) string {
		t.Helper()
		exec(`DELETE FROM thunderdome.notification WHERE user_id = ANY($1::text[]::uuid[])`,
			[]string{author, reader, viewer, outsider, guest})
		exec(`DELETE FROM thunderdome.team_checkin WHERE team_id = $1`, teamID)

		return insert(`INSERT INTO thunderdome.team_checkin (team_id, user_id, today, checkin_date)
			VALUES ($1, $2, 'work', $3) RETURNING id`, teamID, author, day)
	}
	listed := func(id string) []*thunderdome.Notification {
		result, err := notifications.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)

		return result
	}
	mention := func(id string) string {
		return fmt.Sprintf(`<p>hello <span data-mention="%s">@someone</span></p>`, id)
	}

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
}
