package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCheckinReminders(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	checkins := &team.CheckinService{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })

	// Monday 2 March 2026
	const day = "2026-03-02"
	member := func(role string) string {
		id := insertUser(t, d)
		exec(`UPDATE thunderdome.users SET email = id||'@example.dev', type = 'REGISTERED', verified = TRUE WHERE id = $1`, id)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`, f.team, id, role)
		return id
	}
	due, unverified := member("MEMBER"), member("ADMIN")
	viewer, checkedIn, away := member("VIEWER"), member("MEMBER"), member("MEMBER")
	optedOut, partTime, disabled := member("MEMBER"), member("MEMBER"), member("MEMBER")
	exec(`UPDATE thunderdome.users SET verified = FALSE WHERE id = $1`, unverified)
	require.NoError(t, checkins.CheckinCreate(ctx, f.team, checkedIn, day, "y", "t", "", "", true, nil))
	exec(`INSERT INTO thunderdome.user_time_off (user_id, start_date, end_date) VALUES ($1, $2, $2)`, away, day)
	require.NoError(t, checkins.CheckinReminderPreferenceSave(ctx, optedOut,
		thunderdome.CheckinReminderPreference{Reminders: false}))
	// Tuesdays only
	exec(`INSERT INTO thunderdome.user_availability (user_id, working_days) VALUES ($1, 4)`, partTime)
	exec(`UPDATE thunderdome.users SET disabled = TRUE WHERE id = $1`, disabled)
	_ = viewer

	ids := func(date string) map[string]string {
		recipients, err := checkins.CheckinReminderRecipients(ctx, f.team, date)
		require.NoError(t, err)
		got := map[string]string{}
		for _, r := range recipients {
			got[r.UserID] = r.Email
		}
		return got
	}

	t.Run("those who work that day and haven't checked in, with an email once verified", func(t *testing.T) {
		assert.Equal(t, map[string]string{due: due + "@example.dev", unverified: ""}, ids(day))
		assert.Contains(t, ids("2026-03-03"), partTime)
		assert.Empty(t, ids("2026-03-07"), "a Saturday")
	})

	t.Run("no one on a holiday of the team's", func(t *testing.T) {
		exec(`INSERT INTO thunderdome.calendar_holiday (team_id, name, holiday_date) VALUES ($1, 'Off', '2026-03-04')`, f.team)

		assert.Empty(t, ids("2026-03-04"))
	})

	t.Run("in the app, without queuing an email of its own", func(t *testing.T) {
		require.NoError(t, checkins.CheckinReminderNotify(ctx, f.team, []string{due}))

		var pending bool
		require.NoError(t, d.DB.QueryRow(
			`SELECT email_pending FROM thunderdome.notification WHERE user_id = $1 AND type = 'CHECKIN_REMINDER'`, due,
		).Scan(&pending))
		assert.False(t, pending)
	})

	at := func(clock string) time.Time {
		parsed, err := time.Parse(time.RFC3339, day+"T"+clock+":00Z")
		require.NoError(t, err)
		return parsed
	}
	claimed := func(now time.Time) []string {
		teams, err := checkins.CheckinReminderClaimDue(ctx, now)
		require.NoError(t, err)
		dates := []string{}
		for _, c := range teams {
			if c.ID == f.team {
				dates = append(dates, c.Date)
			}
		}
		return dates
	}

	t.Run("is due from its time, once a day, in the team's zone", func(t *testing.T) {
		setting, err := checkins.CheckinReminderGet(ctx, f.team)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.CheckinReminderSetting{SendTime: "09:00", TimeZone: "UTC"}, *setting)

		exec(`UPDATE thunderdome.team SET checkin_timezone = 'America/New_York' WHERE id = $1`, f.team)
		_, err = checkins.CheckinReminderSave(ctx, f.team, true, "09:00", at("12:00"))
		require.NoError(t, err)

		assert.Empty(t, claimed(at("13:59")), "08:59 there")
		assert.Equal(t, []string{day}, claimed(at("14:00")))
		assert.Empty(t, claimed(at("15:00")), "sent already")
		assert.Equal(t, []string{"2026-03-03"}, claimed(at("14:00").Add(24*time.Hour)))
	})

	t.Run("a time saved after it has passed waits for the next day", func(t *testing.T) {
		exec(`UPDATE thunderdome.team_checkin_reminder SET last_sent_date = NULL WHERE team_id = $1`, f.team)
		_, err := checkins.CheckinReminderSave(ctx, f.team, true, "09:00", at("18:00"))
		require.NoError(t, err)

		assert.Empty(t, claimed(at("18:05")))
		assert.NotEmpty(t, claimed(at("18:05").Add(24*time.Hour)))
	})

	t.Run("not where check-ins are hidden, or it is off", func(t *testing.T) {
		exec(`UPDATE thunderdome.team_checkin_reminder SET last_sent_date = NULL WHERE team_id = $1`, f.team)
		exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, 'checkin')`, f.team)
		assert.Empty(t, claimed(at("20:00")))
		assert.Empty(t, ids(day), "nor is a reminder queued before they were hidden sent again")
		exec(`DELETE FROM thunderdome.team_hidden_feature WHERE team_id = $1`, f.team)

		_, err := checkins.CheckinReminderSave(ctx, f.team, false, "09:00", at("08:00"))
		require.NoError(t, err)
		assert.Empty(t, claimed(at("20:00")))
	})
}
