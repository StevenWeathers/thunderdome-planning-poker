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

// TestTeamParkingLot checks who may park, change, resolve and delete a team's parking lot items, how the open ones are
// ordered, and who is told when one is assigned.
func TestTeamParkingLot(t *testing.T) {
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

	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('Parking crew') RETURNING id`)
	otherTeamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('Other crew') RETURNING id`)
	reporter, owner, bystander, admin, outsider := user("reporter"), user("owner"), user("bystander"), user("admin"),
		user("outsider")
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER'), ($1, $3, 'MEMBER'),
		($1, $4, 'MEMBER'), ($1, $5, 'ADMIN')`, teamID, reporter, owner, bystander, admin)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, otherTeamID, outsider)
	checkinID := insertID(t, d, `INSERT INTO thunderdome.team_checkin (team_id, user_id, today, checkin_date)
		VALUES ($1, $2, 'work', '2027-02-08') RETURNING id`, teamID, reporter)
	otherCheckinID := insertID(t, d, `INSERT INTO thunderdome.team_checkin (team_id, user_id, today, checkin_date)
		VALUES ($1, $2, 'work', '2027-02-08') RETURNING id`, otherTeamID, outsider)

	reset := func(t *testing.T) {
		t.Helper()
		exec(`DELETE FROM thunderdome.team_parking_lot_item`)
		exec(`DELETE FROM thunderdome.notification`)
	}
	park := func(t *testing.T, title string, severity string) *thunderdome.ParkingLotItem {
		t.Helper()
		item, err := svc.ParkingLotCreate(ctx, teamID, reporter,
			thunderdome.ParkingLotItemInput{Title: title, Severity: severity})
		require.NoError(t, err)

		return item
	}

	t.Run("a member parks an item they report, which starts open and defaults to medium severity", func(t *testing.T) {
		reset(t)
		someone := owner
		item, err := svc.ParkingLotCreate(ctx, teamID, reporter, thunderdome.ParkingLotItemInput{
			Title: "  Flaky deploys  ", Description: `<p>see <script>alert(1)</script>logs</p>`, OwnerID: someone,
			CheckinID: checkinID,
		})

		require.NoError(t, err)
		assert.Equal(t, "Flaky deploys", item.Title)
		assert.NotContains(t, item.Description, "<script>")
		assert.Equal(t, reporter, item.Reporter.ID)
		assert.Equal(t, owner, item.Owner.ID)
		assert.Equal(t, thunderdome.ParkingLotSeverityMedium, item.Severity)
		assert.Equal(t, thunderdome.ParkingLotStatusOpen, item.Status)
		assert.Equal(t, checkinID, *item.CheckinID)
		assert.Equal(t, "2027-02-08", *item.CheckinDate)
		assert.Equal(t, 0, item.DaysParked)
		assert.Nil(t, item.ResolvedBy)
	})

	t.Run("an item has to be valid, and named people and check-ins the team's", func(t *testing.T) {
		reset(t)
		tests := []struct {
			name string
			user string
			in   thunderdome.ParkingLotItemInput
			want error
		}{
			{"no title", reporter, thunderdome.ParkingLotItemInput{Title: "  "}, thunderdome.ErrParkingLotItemInvalid},
			{"a long title", reporter, thunderdome.ParkingLotItemInput{Title: string(make([]rune, 201))},
				thunderdome.ErrParkingLotItemInvalid},
			{"a made up severity", reporter, thunderdome.ParkingLotItemInput{Title: "x", Severity: "urgent"},
				thunderdome.ErrParkingLotItemInvalid},
			{"an owner of another team", reporter, thunderdome.ParkingLotItemInput{Title: "x", OwnerID: outsider},
				thunderdome.ErrParkingLotItemInvalid},
			{"a check-in of another team", reporter, thunderdome.ParkingLotItemInput{Title: "x", CheckinID: otherCheckinID},
				thunderdome.ErrParkingLotItemInvalid},
			{"someone who isn't on the team", outsider, thunderdome.ParkingLotItemInput{Title: "x"}, nil},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := svc.ParkingLotCreate(ctx, teamID, tt.user, tt.in)

				require.Error(t, err)
				if tt.want != nil {
					assert.ErrorIs(t, err, tt.want)
				} else {
					assert.EqualError(t, err, "REQUIRES_TEAM_USER")
				}
			})
		}
	})

	t.Run("open items are sorted by severity, then age, and say how long they have been parked", func(t *testing.T) {
		reset(t)
		oldMedium := park(t, "old medium", "medium")
		low := park(t, "low", "low")
		critical := park(t, "critical", "critical")
		newMedium := park(t, "new medium", "medium")
		high := park(t, "high", "high")
		exec(`UPDATE thunderdome.team_parking_lot_item SET created_date = NOW() - INTERVAL '5 days' WHERE id = $1`,
			oldMedium.ID)
		exec(`UPDATE thunderdome.team_parking_lot_item SET created_date = NOW() - INTERVAL '2 days' WHERE id = $1`,
			newMedium.ID)
		dropped := park(t, "dropped", "critical")
		_, err := svc.ParkingLotSetStatus(ctx, teamID, reporter, dropped.ID, thunderdome.ParkingLotStatusDropped, "")
		require.NoError(t, err)

		items, total, err := svc.ParkingLotList(ctx, teamID, false, 100, 0)

		require.NoError(t, err)
		assert.Equal(t, 5, total)
		var ids []string
		for _, item := range items {
			ids = append(ids, item.ID)
		}
		assert.Equal(t, []string{critical.ID, high.ID, oldMedium.ID, newMedium.ID, low.ID}, ids)
		assert.Equal(t, 5, items[2].DaysParked)
		assert.Equal(t, 2, items[3].DaysParked)

		summary, err := svc.ParkingLotSummary(ctx, teamID)
		require.NoError(t, err)
		assert.Equal(t, &thunderdome.ParkingLotSummary{OpenCount: 5, HighestSeverity: "critical"}, summary)
	})

	t.Run("the summary of a team with none open is empty", func(t *testing.T) {
		reset(t)

		summary, err := svc.ParkingLotSummary(ctx, teamID)

		require.NoError(t, err)
		assert.Equal(t, &thunderdome.ParkingLotSummary{}, summary)
	})

	t.Run("items are the team's own", func(t *testing.T) {
		reset(t)
		item := park(t, "ours", "low")

		_, err := svc.ParkingLotGet(ctx, otherTeamID, item.ID)
		assert.ErrorIs(t, err, thunderdome.ErrParkingLotItemNotFound)
		items, _, err := svc.ParkingLotList(ctx, otherTeamID, false, 100, 0)
		require.NoError(t, err)
		assert.Empty(t, items)
		_, err = svc.ParkingLotUpdate(ctx, otherTeamID, outsider, item.ID, thunderdome.ParkingLotItemInput{Title: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrParkingLotItemNotFound)
	})

	t.Run("the reporter, the owner and a team admin change an item, and no one else", func(t *testing.T) {
		reset(t)
		item, err := svc.ParkingLotCreate(ctx, teamID, reporter,
			thunderdome.ParkingLotItemInput{Title: "topic", OwnerID: owner})
		require.NoError(t, err)

		for _, who := range []string{reporter, owner, admin} {
			changed, err := svc.ParkingLotUpdate(ctx, teamID, who, item.ID, thunderdome.ParkingLotItemInput{
				Title: "topic by " + who, Severity: "high", OwnerID: owner,
			})
			require.NoError(t, err)
			assert.Equal(t, "topic by "+who, changed.Title)
			assert.Equal(t, "high", changed.Severity)
			assert.Equal(t, reporter, changed.Reporter.ID, "the reporter doesn't change")
		}

		_, err = svc.ParkingLotUpdate(ctx, teamID, bystander, item.ID, thunderdome.ParkingLotItemInput{Title: "no"})
		assert.ErrorIs(t, err, thunderdome.ErrParkingLotItemNotAllowed)
		_, err = svc.ParkingLotSetStatus(ctx, teamID, bystander, item.ID, thunderdome.ParkingLotStatusResolved, "")
		assert.ErrorIs(t, err, thunderdome.ErrParkingLotItemNotAllowed)
		err = svc.ParkingLotDelete(ctx, teamID, bystander, item.ID)
		assert.ErrorIs(t, err, thunderdome.ErrParkingLotItemNotAllowed)
		// the reporter and owner can't delete either
		for _, who := range []string{reporter, owner} {
			assert.ErrorIs(t, svc.ParkingLotDelete(ctx, teamID, who, item.ID), thunderdome.ErrParkingLotItemNotAllowed)
		}
	})

	t.Run("resolving or dropping keeps the note, who did it and when, and moves the item to the history", func(t *testing.T) {
		reset(t)
		resolved := park(t, "to resolve", "low")
		dropped := park(t, "to drop", "low")
		stays := park(t, "stays", "low")

		item, err := svc.ParkingLotSetStatus(ctx, teamID, admin, resolved.ID, thunderdome.ParkingLotStatusResolved,
			"  fixed in v2  ")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ParkingLotStatusResolved, item.Status)
		assert.Equal(t, "fixed in v2", item.Resolution)
		assert.Equal(t, admin, item.ResolvedBy.ID)
		require.NotNil(t, item.ResolvedDate)
		_, err = svc.ParkingLotSetStatus(ctx, teamID, reporter, dropped.ID, thunderdome.ParkingLotStatusDropped, "not needed")
		require.NoError(t, err)

		open, total, err := svc.ParkingLotList(ctx, teamID, false, 100, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, total)
		assert.Equal(t, stays.ID, open[0].ID)

		history, total, err := svc.ParkingLotList(ctx, teamID, true, 1, 0)
		require.NoError(t, err)
		assert.Equal(t, 2, total, "the total is of all the history, not the page")
		require.Len(t, history, 1)
		assert.Equal(t, dropped.ID, history[0].ID, "the latest first")
		next, _, err := svc.ParkingLotList(ctx, teamID, true, 1, 1)
		require.NoError(t, err)
		require.Len(t, next, 1)
		assert.Equal(t, resolved.ID, next[0].ID)

		reopened, err := svc.ParkingLotSetStatus(ctx, teamID, reporter, resolved.ID, thunderdome.ParkingLotStatusOpen, "ignored")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ParkingLotStatusOpen, reopened.Status)
		assert.Empty(t, reopened.Resolution)
		assert.Nil(t, reopened.ResolvedBy)
		assert.Nil(t, reopened.ResolvedDate)

		_, err = svc.ParkingLotSetStatus(ctx, teamID, reporter, resolved.ID, "done", "")
		assert.ErrorIs(t, err, thunderdome.ErrParkingLotItemInvalid)
	})

	t.Run("a team admin deletes an item", func(t *testing.T) {
		reset(t)
		item := park(t, "to delete", "low")

		require.NoError(t, svc.ParkingLotDelete(ctx, teamID, admin, item.ID))

		_, err := svc.ParkingLotGet(ctx, teamID, item.ID)
		assert.ErrorIs(t, err, thunderdome.ErrParkingLotItemNotFound)
		assert.ErrorIs(t, svc.ParkingLotDelete(ctx, teamID, admin, item.ID), thunderdome.ErrParkingLotItemNotFound)
	})

	t.Run("the owner is told when an item is assigned to them, not when they assign it to themselves", func(t *testing.T) {
		reset(t)
		listed := func(id string) []*thunderdome.Notification {
			result, err := notifications.GetUserNotifications(ctx, id, true, true)
			require.NoError(t, err)

			return result
		}

		item, err := svc.ParkingLotCreate(ctx, teamID, reporter,
			thunderdome.ParkingLotItemInput{Title: "assigned", OwnerID: owner})
		require.NoError(t, err)
		_, err = svc.ParkingLotCreate(ctx, teamID, reporter,
			thunderdome.ParkingLotItemInput{Title: "mine", OwnerID: reporter})
		require.NoError(t, err)

		got := listed(owner)
		require.Len(t, got, 1)
		assert.Equal(t, thunderdome.NotificationTypeCheckinParkingAssigned, got[0].Type)
		assert.Equal(t, teamID, *got[0].ReferenceID)
		assert.Equal(t, "assigned", got[0].Data["title"])
		assert.Equal(t, reporter, got[0].Data["actorId"])
		assert.Empty(t, listed(reporter))

		// a change that keeps the owner doesn't tell them again, one that moves it to someone else tells them
		exec(`UPDATE thunderdome.notification SET read_date = NOW()`)
		_, err = svc.ParkingLotUpdate(ctx, teamID, reporter, item.ID,
			thunderdome.ParkingLotItemInput{Title: "assigned", Severity: "high", OwnerID: owner})
		require.NoError(t, err)
		assert.Empty(t, listed(bystander))
		assert.True(t, listed(owner)[0].Read, "an unchanged owner isn't told again")
		_, err = svc.ParkingLotUpdate(ctx, teamID, reporter, item.ID,
			thunderdome.ParkingLotItemInput{Title: "assigned", OwnerID: bystander})
		require.NoError(t, err)
		assert.Len(t, listed(bystander), 1)
	})

	t.Run("a deleted account leaves the item in place", func(t *testing.T) {
		reset(t)
		item, err := svc.ParkingLotCreate(ctx, teamID, reporter,
			thunderdome.ParkingLotItemInput{Title: "orphan", OwnerID: owner})
		require.NoError(t, err)
		exec(`DELETE FROM thunderdome.team_user WHERE user_id = $1`, reporter)
		exec(`DELETE FROM thunderdome.users WHERE id = $1`, reporter)

		got, err := svc.ParkingLotGet(ctx, teamID, item.ID)

		require.NoError(t, err)
		assert.Nil(t, got.Reporter)
		assert.Equal(t, owner, got.Owner.ID)
	})
}
