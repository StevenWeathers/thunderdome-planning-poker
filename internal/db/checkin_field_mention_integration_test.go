package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestCheckinFieldRichText checks that a check-in's fields keep what the rich text editor writes and that the people
// they mention are told once.
func TestCheckinFieldRichText(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &team.CheckinService{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	user := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type, email, verified)
			VALUES ($1, 'REGISTERED', $2, true) RETURNING id`, name, name+"@example.com")
	}
	author, reader := user("fieldauthor"), user("fieldreader")
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('Field crew') RETURNING id`)
	_, err := d.DB.ExecContext(ctx, `INSERT INTO thunderdome.team_user (team_id, user_id, role)
		VALUES ($1, $2, 'MEMBER'), ($1, $3, 'MEMBER')`, teamID, author, reader)
	require.NoError(t, err)

	mention := fmt.Sprintf(`<p>ask <span data-mention="%s">@reader</span></p>`, reader)
	require.NoError(t, svc.CheckinCreate(ctx, teamID, author, "2027-02-09", mention, "<p>x</p>", "", "", true, nil))

	var stored string
	require.NoError(t, d.DB.QueryRowContext(ctx,
		`SELECT yesterday FROM thunderdome.team_checkin WHERE team_id = $1 AND user_id = $2`, teamID, author).Scan(&stored))
	assert.Contains(t, stored, `data-mention="`+reader+`"`, "the mention is kept")

	told := func() int {
		list, err := notifications.GetUserNotifications(ctx, reader, true, true)
		require.NoError(t, err)
		count := 0
		for _, n := range list {
			if n.Type == thunderdome.NotificationTypeCheckinMentioned {
				count++
			}
		}

		return count
	}
	assert.Equal(t, 1, told(), "the mentioned person is told")

	var id string
	require.NoError(t, d.DB.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.team_checkin WHERE team_id = $1 AND user_id = $2`, teamID, author).Scan(&id))
	_, err = d.DB.ExecContext(ctx, `DELETE FROM thunderdome.notification WHERE user_id = $1`, reader)
	require.NoError(t, err)
	require.NoError(t, svc.CheckinUpdate(ctx, teamID, author, id, mention, "<p>y</p>", "", "", true, nil))
	assert.Equal(t, 0, told(), "someone already mentioned isn't told again")
}
