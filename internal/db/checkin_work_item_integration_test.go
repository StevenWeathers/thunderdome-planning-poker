package db_test

import (
	"context"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCheckinWorkItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	checkins := &team.CheckinService{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	member, colleague, outsider := insertUser(t, d), insertUser(t, d), insertUser(t, d)
	for _, id := range []string{member, colleague, outsider} {
		_, err := d.DB.Exec(`UPDATE thunderdome.users SET email = id||'@example.dev' WHERE id = $1`, id)
		require.NoError(t, err)
	}
	for _, id := range []string{member, colleague} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
		require.NoError(t, err)
	}
	// the member can open the team's project and the organization's, the colleague only the team's
	_, err := d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.org, member)
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.soloProject, outsider)
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.orgProject, member)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(projectID string, title string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, projectID, member,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		return item
	}
	first, second, third := newItem(f.teamProject, "first"), newItem(f.teamProject, "second"), newItem(f.teamProject, "third")
	hidden := newItem(f.soloProject, "somewhere the colleague can't go")

	list := func(date string) []*thunderdome.TeamCheckin {
		got, err := checkins.CheckinList(ctx, f.team, date)
		require.NoError(t, err)
		return got
	}
	named := func(c *thunderdome.TeamCheckin) map[string][]string {
		byField := map[string][]string{}
		for _, entry := range c.WorkItems {
			byField[entry.Field] = append(byField[entry.Field], entry.ItemID)
		}
		return byField
	}

	t.Run("a check-in names work items under yesterday, today and blockers", func(t *testing.T) {
		refs := &thunderdome.CheckinWorkItemRefs{
			Yesterday: []string{first.ID, first.ID}, Today: []string{second.ID, third.ID}, Blockers: []string{third.ID},
		}
		require.NoError(t, checkins.CheckinCreate(ctx, f.team, member, "2026-03-01", "y", "t", "b", "d", true, refs))

		got := list("2026-03-01")
		require.Len(t, got, 1)
		assert.Equal(t, map[string][]string{
			"yesterday": {first.ID}, "today": {second.ID, third.ID}, "blockers": {third.ID},
		}, named(got[0]), "a repeat is named once")
	})

	t.Run("the last check-in before a date comes with what it names", func(t *testing.T) {
		last, err := checkins.CheckinLastByUser(ctx, f.team, member, "2026-03-02")
		require.NoError(t, err)

		assert.Equal(t, map[string][]string{
			"yesterday": {first.ID}, "today": {second.ID, third.ID}, "blockers": {third.ID},
		}, named(last))
	})

	t.Run("a check-in that names none, or that isn't asked, has none", func(t *testing.T) {
		require.NoError(t, checkins.CheckinCreate(ctx, f.team, colleague, "2026-03-01", "y", "t", "b", "d", true, nil))

		for _, c := range list("2026-03-01") {
			if c.User.ID != "" && len(c.WorkItems) == 0 {
				assert.NotNil(t, c.WorkItems, "an empty list, not nothing")
			}
		}
		require.Len(t, list("2026-03-01"), 2)
		assert.Empty(t, list("2026-03-01")[1].WorkItems)
	})

	t.Run("only work items in projects the person can open are named", func(t *testing.T) {
		err := checkins.CheckinCreate(ctx, f.team, colleague, "2026-03-02", "y", "t", "b", "d", true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{hidden.ID}})
		assert.ErrorIs(t, err, thunderdome.ErrCheckinWorkItemInvalid)
		assert.Empty(t, list("2026-03-02"), "nothing is saved without it")

		err = checkins.CheckinCreate(ctx, f.team, colleague, "2026-03-02", "y", "t", "b", "d", true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{"00000000-0000-0000-0000-000000000000"}})
		assert.ErrorIs(t, err, thunderdome.ErrCheckinWorkItemInvalid, "an item that isn't there")

		err = checkins.CheckinCreate(ctx, f.team, colleague, "2026-03-02", "y", "t", "b", "d", true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{"nope"}})
		assert.ErrorIs(t, err, thunderdome.ErrCheckinWorkItemInvalid)
	})

	t.Run("no more than the limit under one field", func(t *testing.T) {
		many := make([]string, 0, thunderdome.CheckinWorkItemMaxPerField+1)
		for i := 0; i <= thunderdome.CheckinWorkItemMaxPerField; i++ {
			many = append(many, newItem(f.teamProject, "many").ID)
		}

		err := checkins.CheckinCreate(ctx, f.team, colleague, "2026-03-03", "y", "t", "b", "d", true,
			&thunderdome.CheckinWorkItemRefs{Blockers: many})
		assert.ErrorIs(t, err, thunderdome.ErrCheckinWorkItemInvalid)
		require.NoError(t, checkins.CheckinCreate(ctx, f.team, colleague, "2026-03-03", "y", "t", "b", "d", true,
			&thunderdome.CheckinWorkItemRefs{Blockers: many[:thunderdome.CheckinWorkItemMaxPerField]}))
	})

	t.Run("an update replaces the work items named, or keeps them when it names no set", func(t *testing.T) {
		checkinID := list("2026-03-01")[0].ID

		require.NoError(t, checkins.CheckinUpdate(ctx, f.team, member, checkinID, "y2", "t2", "b2", "d2", true, nil))
		assert.Len(t, list("2026-03-01")[0].WorkItems, 4, "left as they were")
		assert.Equal(t, "y2", list("2026-03-01")[0].Yesterday)

		require.NoError(t, checkins.CheckinUpdate(ctx, f.team, member, checkinID, "y3", "t3", "b3", "d3", true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{first.ID}}))
		assert.Equal(t, map[string][]string{"today": {first.ID}}, named(list("2026-03-01")[0]))

		require.NoError(t, checkins.CheckinUpdate(ctx, f.team, member, checkinID, "y4", "t4", "b4", "d4", true,
			&thunderdome.CheckinWorkItemRefs{}))
		assert.Empty(t, list("2026-03-01")[0].WorkItems, "an empty set names none")
	})

	t.Run("an update that fails changes nothing", func(t *testing.T) {
		checkinID := list("2026-03-01")[0].ID
		require.NoError(t, checkins.CheckinUpdate(ctx, f.team, member, checkinID, "keep", "keep", "keep", "keep", true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{first.ID}}))

		err := checkins.CheckinUpdate(ctx, f.team, member, checkinID, "lost", "lost", "lost", "lost", true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{"00000000-0000-0000-0000-000000000000"}})
		assert.ErrorIs(t, err, thunderdome.ErrCheckinWorkItemInvalid)
		got := list("2026-03-01")[0]
		assert.Equal(t, "keep", got.Today)
		assert.Equal(t, map[string][]string{"today": {first.ID}}, named(got))

		// nor can another team's check-in be changed through this one
		assert.Error(t, checkins.CheckinUpdate(ctx, f.soloTeam, member, checkinID, "x", "x", "x", "x", true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{second.ID}}))
		assert.Equal(t, map[string][]string{"today": {first.ID}}, named(list("2026-03-01")[0]))
	})

	t.Run("an editor leaves alone what they can't open", func(t *testing.T) {
		// the member names an item of the organization's project, and an admin of the team who can't open it edits
		orgItem := newItem(f.orgProject, "organization only")
		checkinID := list("2026-03-01")[0].ID
		require.NoError(t, checkins.CheckinUpdate(ctx, f.team, member, checkinID, "y", "t", "b", "d", true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{first.ID, orgItem.ID}}))
		_, err := d.DB.Exec(`UPDATE thunderdome.team_user SET role = 'ADMIN' WHERE team_id = $1 AND user_id = $2`,
			f.team, colleague)
		require.NoError(t, err)

		require.NoError(t, checkins.CheckinUpdate(ctx, f.team, colleague, checkinID, "y", "t", "b", "d", true,
			&thunderdome.CheckinWorkItemRefs{Today: []string{second.ID}}))

		assert.ElementsMatch(t, []string{second.ID, orgItem.ID}, named(list("2026-03-01")[0])["today"],
			"what the editor can't open stays, the rest is what they named")
	})

	t.Run("deleting the work item, or the check-in, removes the name", func(t *testing.T) {
		checkinID := list("2026-03-01")[0].ID
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, second.ID, member, true))
		assert.NotContains(t, named(list("2026-03-01")[0])["today"], second.ID)

		require.NoError(t, checkins.CheckinDelete(ctx, f.team, member, checkinID))
		var left int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.team_checkin_work_item WHERE checkin_id = $1`, checkinID).Scan(&left))
		assert.Zero(t, left)
	})
}
