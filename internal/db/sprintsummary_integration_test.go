package db_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestTeamSprintSummaries(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger}
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	id := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(id)

	member := insertUser(t, d)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, member)
	projectOfTeam := id(`INSERT INTO thunderdome.project (name, project_key, team_id)
		VALUES ('Bifrost', 'BIF', $1) RETURNING id`, f.team)
	sprint := id(`INSERT INTO thunderdome.project_sprint (project_id, name, goal, started_at)
		VALUES ($1, 'Sprint 1', 'Mend the bridge', NOW()) RETURNING id`, projectOfTeam)
	status := func(category string) string {
		return id(`SELECT id FROM thunderdome.item_status
			WHERE organization_id IS NULL AND team_id IS NULL AND category = $1 AND NOT not_delivered LIMIT 1`, category)
	}
	itemType := id(`SELECT id FROM thunderdome.item_type WHERE organization_id IS NULL AND team_id IS NULL LIMIT 1`)
	number := 0
	item := func(title string, category string, age string) string {
		number++
		return id(`INSERT INTO thunderdome.project_item
			(project_id, item_key, rank, title, type_id, status_id, sprint_id, created_at)
			VALUES ($1, 'BIF-' || $2::varchar, $2::text, $3, $4, $5, $6, NOW() - $7::interval) RETURNING id`,
			projectOfTeam, strconv.Itoa(number), title, itemType, status(category), sprint, age)
	}
	stale := item("stale", "in_progress", "9 days")
	item("moving", "in_progress", "4 days")
	item("waiting a long time to start", "todo", "30 days")
	flagged := item("flagged", "todo", "0 days")
	exec(`UPDATE thunderdome.project_item SET flag_reason = 'No parts', flagged_at = NOW() WHERE id = $1`, flagged)
	blocked := item("blocked", "todo", "0 days")
	blocker := item("blocker", "todo", "0 days")
	exec(`INSERT INTO thunderdome.project_item_link (source_item_id, target_item_id, link_type)
		VALUES ($1, $2, 'blocks')`, blocker, blocked)
	finished := item("finished", "done", "30 days")
	exec(`UPDATE thunderdome.project_item SET flag_reason = '', flagged_at = NOW() WHERE id = $1`, finished)

	summaries := func(userID string) []*thunderdome.TeamSprintSummary {
		got, err := items.TeamSprintSummaries(ctx, thunderdome.ItemViewer{UserID: userID}, f.team)
		require.NoError(t, err)
		return got
	}

	got := summaries(member)
	require.Len(t, got, 1)
	assert.Equal(t, "Bifrost", got[0].ProjectName)
	assert.Equal(t, "Mend the bridge", got[0].Sprint.Goal)
	assert.Equal(t, 1, got[0].Sprint.Progress.Done)
	require.Len(t, got[0].Items, 3)
	assert.Equal(t, blocked, got[0].Items[0].Item.ID)
	assert.True(t, got[0].Items[0].Blocked)
	assert.Equal(t, "blocked", got[0].Items[0].Item.Title)
	assert.Equal(t, flagged, got[0].Items[1].Item.ID)
	assert.Equal(t, "No parts", got[0].Items[1].FlagReason)
	assert.Equal(t, stale, got[0].Items[2].Item.ID)
	assert.Equal(t, 9, got[0].Items[2].StaleDays)

	assert.Empty(t, summaries(insertUser(t, d)), "someone who can't open the project")

	exec(`UPDATE thunderdome.project_item SET status_id = $2 WHERE id = $1`, blocker, status("done"))
	assert.Len(t, summaries(member)[0].Items, 2, "a finished item blocks nothing")

	exec(`UPDATE thunderdome.project_sprint SET completed_at = NOW() WHERE id = $1`, sprint)
	assert.Empty(t, summaries(member))
}
