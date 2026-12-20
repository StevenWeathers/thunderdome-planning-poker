package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestCheckinHelpOffers checks who may offer to help with a blocker, that the author is told once, and that an offer
// can be withdrawn.
func TestCheckinHelpOffers(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &team.CheckinService{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	user := func(name string) string {
		return insertID(t, d, `INSERT INTO thunderdome.users (name, type, email, verified)
			VALUES ($1, 'REGISTERED', $2, true) RETURNING id`, name, name+"@example.com")
	}

	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('Help crew') RETURNING id`)
	author, helper, second, viewer, outsider := user("author"), user("helper"), user("second"), user("viewer"),
		user("outsider")
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER'), ($1, $3, 'MEMBER'),
		($1, $4, 'MEMBER'), ($1, $5, 'VIEWER')`, teamID, author, helper, second, viewer)
	blocked := insertID(t, d, `INSERT INTO thunderdome.team_checkin (team_id, user_id, blockers, checkin_date)
		VALUES ($1, $2, '<p>Waiting on the API keys</p>', '2027-02-08') RETURNING id`, teamID, author)
	clear := insertID(t, d, `INSERT INTO thunderdome.team_checkin (team_id, user_id, blockers, checkin_date)
		VALUES ($1, $2, '<p> </p>', '2027-02-09') RETURNING id`, teamID, author)

	offers := func(id string) []*thunderdome.CheckinHelpOffer {
		list, err := svc.CheckinList(ctx, teamID, "2027-02-08")
		require.NoError(t, err)
		for _, c := range list {
			if c.ID == id {
				return c.HelpOffers
			}
		}
		t.Fatalf("check-in %s not listed", id)

		return nil
	}
	told := func(id string) []*thunderdome.Notification {
		result, err := notifications.GetUserNotifications(ctx, id, true, true)
		require.NoError(t, err)

		return result
	}

	t.Run("a teammate offers help, which tells the author", func(t *testing.T) {
		require.NoError(t, svc.CheckinHelpOffer(ctx, teamID, blocked, helper))

		got := offers(blocked)
		require.Len(t, got, 1)
		assert.Equal(t, helper, got[0].UserID)
		assert.Equal(t, "helper", got[0].UserName)

		notices := told(author)
		require.Len(t, notices, 1)
		assert.Equal(t, thunderdome.NotificationTypeCheckinHelpOffered, notices[0].Type)
		assert.Equal(t, teamID, *notices[0].ReferenceID)
		assert.Equal(t, helper, notices[0].Data["actorId"])
		assert.Equal(t, blocked, notices[0].Data["checkinId"])
		assert.Equal(t, "2027-02-08", notices[0].Data["checkinDate"])
		assert.Empty(t, told(helper))
	})

	t.Run("offering again changes nothing and doesn't tell the author again", func(t *testing.T) {
		exec(`UPDATE thunderdome.notification SET read_date = NOW()`)

		require.NoError(t, svc.CheckinHelpOffer(ctx, teamID, blocked, helper))

		assert.Len(t, offers(blocked), 1)
		assert.True(t, told(author)[0].Read)
	})

	t.Run("more than one teammate can offer, the first first", func(t *testing.T) {
		require.NoError(t, svc.CheckinHelpOffer(ctx, teamID, blocked, second))

		got := offers(blocked)
		require.Len(t, got, 2)
		assert.Equal(t, []string{helper, second}, []string{got[0].UserID, got[1].UserID})
	})

	t.Run("the author, viewers and those outside the team can't offer", func(t *testing.T) {
		assert.ErrorIs(t, svc.CheckinHelpOffer(ctx, teamID, blocked, author), thunderdome.ErrCheckinHelpInvalid)
		assert.EqualError(t, svc.CheckinHelpOffer(ctx, teamID, blocked, viewer), "REQUIRES_TEAM_USER")
		assert.EqualError(t, svc.CheckinHelpOffer(ctx, teamID, blocked, outsider), "REQUIRES_TEAM_USER")
		assert.Len(t, offers(blocked), 2)
	})

	t.Run("a check-in without a blocker, or of another team, can't be offered help", func(t *testing.T) {
		assert.ErrorIs(t, svc.CheckinHelpOffer(ctx, teamID, clear, helper), thunderdome.ErrCheckinHelpInvalid)

		otherTeam := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('Other crew') RETURNING id`)
		assert.Error(t, svc.CheckinHelpOffer(ctx, otherTeam, blocked, helper))
		assert.Len(t, offers(blocked), 2)
	})

	t.Run("an offer is withdrawn by who made it only", func(t *testing.T) {
		require.NoError(t, svc.CheckinHelpWithdraw(ctx, teamID, blocked, outsider))
		require.NoError(t, svc.CheckinHelpWithdraw(ctx, teamID, blocked, author))
		assert.Len(t, offers(blocked), 2)

		require.NoError(t, svc.CheckinHelpWithdraw(ctx, teamID, blocked, helper))
		got := offers(blocked)
		require.Len(t, got, 1)
		assert.Equal(t, second, got[0].UserID)

		require.NoError(t, svc.CheckinHelpWithdraw(ctx, teamID, blocked, helper), "withdrawing twice is fine")
	})
}
