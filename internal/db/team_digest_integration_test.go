package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestTeamDigest(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	member := func(name string, email string, verified bool) string {
		id := insertID(t, d,
			`INSERT INTO thunderdome.users (name, email, type, verified) VALUES ($1, NULLIF($2, ''), 'REGISTERED', $3)
			RETURNING id`, name, email, verified)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)

		return id
	}
	author := member("Author", "author@example.com", true)
	reader := member("Reader", "reader@example.com", true)
	outsider := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type, verified)
		VALUES ('Outsider', 'out@example.com', 'REGISTERED', TRUE) RETURNING id`)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	create := func(projectID string, title string) string {
		t.Helper()
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "story").ID, ActorID: author}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, projectID, author, in)
		require.NoError(t, err)

		return item.ID
	}
	move := func(projectID string, itemID string, statusKey string) {
		t.Helper()
		item, err := items.GetItem(ctx, projectID, itemID)
		require.NoError(t, err)
		in := thunderdome.ItemInput{Title: item.Title, TypeID: item.TypeID, ActorID: author,
			StatusID: findLookup(lookups.Statuses, statusKey).ID}
		require.NoError(t, in.Normalize())
		_, err = items.UpdateItem(ctx, projectID, itemID, in)
		require.NoError(t, err)
	}

	finished := create(f.teamProject, "Finished story")
	move(f.teamProject, finished, "done")
	started := create(f.teamProject, "Started story")
	move(f.teamProject, started, "in-progress")
	blocked := create(f.teamProject, "Blocked story")
	move(f.teamProject, blocked, "blocked")
	create(f.teamProject, "Added story")
	create(f.soloProject, "Another team's story")

	// a project of another department, shared with the team, is not one its members can open
	otherDept := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'other') RETURNING id`, f.org)
	closed := insertID(t, d, `INSERT INTO thunderdome.project (project_key, name, department_id)
		VALUES ('CLOSED', 'closed', $1) RETURNING id`, otherDept)
	exec(`INSERT INTO thunderdome.project_team (project_id, team_id) VALUES ($1, $2)`, closed, f.team)
	create(closed, "Closed story")

	exec(`INSERT INTO thunderdome.team_checkin (team_id, user_id, yesterday, today, blockers, goals_met, checkin_date)
		VALUES ($1, $2, 'Did a thing', 'Doing more', 'Waiting on review', TRUE, CURRENT_DATE)`, f.team, author)

	// blocked only by a work item, with nothing written under blockers
	onlyItem := insertID(t, d, `INSERT INTO thunderdome.team_checkin
		(team_id, user_id, yesterday, today, blockers, goals_met, checkin_date)
		VALUES ($1, $2, '', '', '', TRUE, CURRENT_DATE) RETURNING id`, f.team, reader)
	exec(`INSERT INTO thunderdome.team_checkin_work_item (checkin_id, field, item_id) VALUES ($1, 'blockers', $2)`,
		onlyItem, blocked)

	since, until := time.Now().Add(-time.Hour), time.Now().Add(time.Minute)

	t.Run("holds the team's check-ins and the work its reader can open", func(t *testing.T) {
		digest, err := teams.DigestBuild(ctx, f.team, reader, since, until, true)
		require.NoError(t, err)

		assert.Equal(t, "integration", digest.TeamName)
		assert.Equal(t, 2, digest.CheckinTotal)
		assert.Equal(t, 2, digest.GoalsMetTotal)
		assert.Equal(t, 2, digest.BlockerTotal, "written blockers and a named work item both count")
		require.Len(t, digest.Checkins, 2)
		require.Len(t, digest.ItemsCompleted.Items, 1)
		assert.Equal(t, "Finished story", digest.ItemsCompleted.Items[0].Title)
		require.Len(t, digest.ItemsStarted.Items, 1)
		assert.Equal(t, "Started story", digest.ItemsStarted.Items[0].Title)
		require.Len(t, digest.ItemsBlocked.Items, 1)
		assert.Equal(t, "Blocked story", digest.ItemsBlocked.Items[0].Title)
		assert.Equal(t, 4, digest.ItemsAdded.Total, "the team's own four, not another team's or one the reader can't open")
		assert.False(t, digest.IsEmpty())
	})

	t.Run("leaves out work when projects are off", func(t *testing.T) {
		digest, err := teams.DigestBuild(ctx, f.team, reader, since, until, false)
		require.NoError(t, err)

		assert.Equal(t, 2, digest.CheckinTotal)
		assert.Equal(t, 1, digest.BlockerTotal, "named work items aren't shown when projects are off")
		assert.Zero(t, digest.ItemsAdded.Total)
	})

	t.Run("leaves out the work of a project a person can't open", func(t *testing.T) {
		digest, err := teams.DigestBuild(ctx, f.team, outsider, since, until, true)
		require.NoError(t, err)

		assert.Zero(t, digest.ItemsAdded.Total)
		assert.Zero(t, digest.ItemsCompleted.Total)
	})

	t.Run("leaves out archived projects", func(t *testing.T) {
		exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, f.teamProject)
		defer exec(`UPDATE thunderdome.project SET archived_at = NULL WHERE id = $1`, f.teamProject)

		digest, err := teams.DigestBuild(ctx, f.team, reader, since, until, true)
		require.NoError(t, err)
		assert.Zero(t, digest.ItemsAdded.Total)
	})

	t.Run("is empty when nothing happened in the window", func(t *testing.T) {
		digest, err := teams.DigestBuild(ctx, f.team, reader, until, until.Add(time.Hour), true)
		require.NoError(t, err)

		assert.True(t, digest.IsEmpty())
	})

	t.Run("counts a flagged item as blocked", func(t *testing.T) {
		flagged := create(f.teamProject, "Flagged story")
		_, err := items.SetItemFlag(ctx, f.teamProject, flagged, author, "Needs a decision")
		require.NoError(t, err)

		digest, err := teams.DigestBuild(ctx, f.team, reader, since, until, true)
		require.NoError(t, err)
		assert.Equal(t, 2, digest.ItemsBlocked.Total)
	})

	t.Run("schedule defaults to off and is saved", func(t *testing.T) {
		setting, err := teams.DigestSettingGet(ctx, f.team)
		require.NoError(t, err)
		assert.False(t, setting.Enabled)
		assert.Equal(t, 62, setting.Weekdays)

		saved := &thunderdome.DigestSetting{Enabled: true, Weekdays: 2, SendHour: 9, Timezone: "Asia/Tokyo"}
		require.NoError(t, teams.DigestSettingSave(ctx, f.team, saved))
		setting, err = teams.DigestSettingGet(ctx, f.team)
		require.NoError(t, err)
		assert.Equal(t, saved, setting)
	})

	t.Run("a team is due once on a chosen weekday from its hour in its zone", func(t *testing.T) {
		// Monday 2027-01-04 at 09:30 in Tokyo is 00:30 UTC
		due := time.Date(2027, 1, 4, 0, 30, 0, 0, time.UTC)
		early := due.Add(-time.Hour) // 08:30 in Tokyo
		wrongDay := due.AddDate(0, 0, 1)

		claimed, err := teams.DigestClaimDue(ctx, early)
		require.NoError(t, err)
		assert.Empty(t, claimed, "before the hour")
		claimed, err = teams.DigestClaimDue(ctx, wrongDay)
		require.NoError(t, err)
		assert.Empty(t, claimed, "not a chosen weekday")

		claimed, err = teams.DigestClaimDue(ctx, due)
		require.NoError(t, err)
		assert.Equal(t, []string{f.team}, claimed)
		claimed, err = teams.DigestClaimDue(ctx, due.Add(time.Hour))
		require.NoError(t, err)
		assert.Empty(t, claimed, "only once for the day")
	})

	t.Run("recipients are verified members who haven't opted out", func(t *testing.T) {
		now := time.Now()
		unverified := member("Unverified", "u@example.com", false)
		member("NoEmail", "", true)
		optedOutAll := member("OptedOutAll", "all@example.com", true)
		require.NoError(t, notifications.SetItemEmailPreferences(ctx, optedOutAll,
			thunderdome.ItemEmailPreferences{Digests: false}))
		optedOutTeam := member("OptedOutTeam", "team@example.com", true)
		require.NoError(t, teams.DigestMemberSave(ctx, f.team, optedOutTeam, thunderdome.DigestFrequencyOff))
		weekly := member("Weekly", "weekly@example.com", true)
		require.NoError(t, teams.DigestMemberSave(ctx, f.team, weekly, thunderdome.DigestFrequencyWeekly))

		ids := func() []string {
			recipients, err := teams.DigestRecipients(ctx, f.team, now)
			require.NoError(t, err)
			out := make([]string, 0, len(recipients))
			for _, r := range recipients {
				out = append(out, r.UserID)
			}

			return out
		}
		got := ids()
		assert.ElementsMatch(t, []string{author, reader, weekly}, got)
		assert.NotContains(t, got, unverified)
		assert.NotContains(t, got, outsider)

		require.NoError(t, teams.DigestMarkSent(ctx, f.team, weekly, now.Add(-2*24*time.Hour)))
		assert.NotContains(t, ids(), weekly, "a weekly digest waits out the week")
		require.NoError(t, teams.DigestMarkSent(ctx, f.team, weekly, now.Add(-7*24*time.Hour)))
		assert.Contains(t, ids(), weekly)

		recipients, err := teams.DigestRecipients(ctx, f.team, now)
		require.NoError(t, err)
		for _, r := range recipients {
			if r.UserID == weekly {
				assert.WithinDuration(t, now.Add(-7*24*time.Hour), r.Since, time.Second)
			}
		}
	})

	t.Run("a member's choice defaults to every digest", func(t *testing.T) {
		choice, err := teams.DigestMemberGet(ctx, f.team, reader)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.DigestFrequencyEvery, choice.Frequency)

		require.NoError(t, teams.DigestMemberSave(ctx, f.team, reader, thunderdome.DigestFrequencyWeekly))
		choice, err = teams.DigestMemberGet(ctx, f.team, reader)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.DigestFrequencyWeekly, choice.Frequency)
	})
}
