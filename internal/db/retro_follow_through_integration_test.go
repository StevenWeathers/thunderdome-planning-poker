package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestGetTeamRetroFollowThrough(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	otherTeam := insert(`INSERT INTO thunderdome.team (name) VALUES ('other') RETURNING id`)
	member, other := insertUser(t, d), insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, member)
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.org, member)
	require.NoError(t, err)

	newRetro := func(team, name, phase string, daysAgo int) string {
		return insert(`INSERT INTO thunderdome.retro (name, team_id, phase, created_date)
			VALUES ($1, $2, $3, NOW() - $4 * INTERVAL '1 day') RETURNING id`, name, team, phase, daysAgo)
	}
	newAction := func(retroID, content string, done bool, due string, daysAgo int) string {
		return insert(`INSERT INTO thunderdome.retro_action (retro_id, content, completed, due_date, created_date)
			VALUES ($1, $2, $3, NULLIF($4, '')::date, NOW() - $5 * INTERVAL '1 day') RETURNING id`,
			retroID, content, done, due, daysAgo)
	}

	first := newRetro(f.team, "first", "completed", 30)
	second := newRetro(f.team, "second", "completed", 14)
	running := newRetro(f.team, "running", "brainstorm", 0)
	elsewhere := newRetro(otherTeam, "elsewhere", "completed", 5)
	newAction(first, "done", true, "", 30)
	late := newAction(first, "late", false, "2000-01-01", 30)
	linked := newAction(first, "linked", false, "", 30)
	newAction(second, "plain", false, "2999-01-01", 14)
	newAction(running, "new", false, "", 0)
	newAction(elsewhere, "not ours", false, "2000-01-01", 5)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.retro_action_assignee (action_id, user_id) VALUES ($1, $2), ($3, $4)`,
		late, member, linked, other)
	require.NoError(t, err)

	got, err := retros.GetTeamRetroFollowThrough(ctx, f.team, thunderdome.RetroFollowThroughQuery{})
	require.NoError(t, err)

	t.Run("counts what became of the actions of each completed retro, oldest first", func(t *testing.T) {
		require.Len(t, got.Retros, 2)
		assert.Equal(t, first, got.Retros[0].RetroID)
		assert.Equal(t, 3, got.Retros[0].Created)
		assert.Equal(t, 1, got.Retros[0].Completed)
		assert.Equal(t, 2, got.Retros[0].CarriedOver)
		assert.Equal(t, 1, got.Retros[0].Overdue)
		assert.Equal(t, 1, got.Retros[1].Created)
		assert.Equal(t, 1, got.Retros[1].CarriedOver, "the running retro came after it")
		assert.Zero(t, got.Retros[1].Overdue, "a due date in the future is not overdue")
	})
	t.Run("summarizes the report and leaves out other teams", func(t *testing.T) {
		assert.Equal(t, thunderdome.RetroFollowThroughSummary{Created: 4, Completed: 1, Open: 4, CarriedOver: 3, Overdue: 1},
			got.Summary)
	})
	t.Run("lists open actions oldest first with age and assignees", func(t *testing.T) {
		require.Len(t, got.Open, 4)
		assert.Equal(t, 4, got.OpenTotal)
		assert.Equal(t, "late", got.Open[0].Content)
		assert.True(t, got.Open[0].Overdue)
		assert.Equal(t, 30, got.Open[0].AgeDays)
		assert.True(t, got.Open[0].CarriedOver)
		require.Len(t, got.Open[0].Assignees, 1)
		assert.Equal(t, member, got.Open[0].Assignees[0].ID)
		assert.Equal(t, "new", got.Open[3].Content)
		assert.False(t, got.Open[3].CarriedOver)
	})
	t.Run("offers the people and retros to narrow by", func(t *testing.T) {
		assert.Len(t, got.People, 2)
		assert.Len(t, got.OpenRetros, 3)
	})
	t.Run("narrows the list by assignee and by retro, keeping the options", func(t *testing.T) {
		byPerson, err := retros.GetTeamRetroFollowThrough(ctx, f.team, thunderdome.RetroFollowThroughQuery{AssigneeID: other})
		require.NoError(t, err)
		require.Len(t, byPerson.Open, 1)
		assert.Equal(t, "linked", byPerson.Open[0].Content)
		assert.Len(t, byPerson.People, 2)

		byRetro, err := retros.GetTeamRetroFollowThrough(ctx, f.team, thunderdome.RetroFollowThroughQuery{RetroID: second})
		require.NoError(t, err)
		require.Len(t, byRetro.Open, 1)
		assert.Equal(t, "plain", byRetro.Open[0].Content)
		assert.Equal(t, 4, byRetro.Summary.Open)
	})
	t.Run("leaves out a retro, such as the one being run", func(t *testing.T) {
		before, err := retros.GetTeamRetroFollowThrough(ctx, f.team, thunderdome.RetroFollowThroughQuery{ExcludeRetroID: running})
		require.NoError(t, err)
		assert.Equal(t, 3, before.Summary.Open)
		assert.Equal(t, 1, before.Summary.Overdue)
	})
	t.Run("keeps the latest retros when limited", func(t *testing.T) {
		limited, err := retros.GetTeamRetroFollowThrough(ctx, f.team, thunderdome.RetroFollowThroughQuery{Limit: 1})
		require.NoError(t, err)
		require.Len(t, limited.Retros, 1)
		assert.Equal(t, second, limited.Retros[0].RetroID)
	})
	t.Run("counts an action as done when its work item is, only if asked", func(t *testing.T) {
		made, err := items.CreateSessionWorkItem(ctx, f.teamProject, member, thunderdome.IssueTarget{
			Kind: thunderdome.IssueTargetRetroAction, SessionID: first, RecordID: linked}, "")
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET status_id = (
			SELECT id FROM thunderdome.item_status WHERE category = 'done' AND NOT not_delivered LIMIT 1) WHERE id = $1`,
			made.Item.ID)
		require.NoError(t, err)

		off, err := retros.GetTeamRetroFollowThrough(ctx, f.team, thunderdome.RetroFollowThroughQuery{})
		require.NoError(t, err)
		assert.Equal(t, 4, off.Summary.Open)

		on, err := retros.GetTeamRetroFollowThrough(ctx, f.team, thunderdome.RetroFollowThroughQuery{CountWorkItems: true})
		require.NoError(t, err)
		assert.Equal(t, 3, on.Summary.Open)
		assert.Equal(t, 2, on.Retros[0].Completed)
	})
}
