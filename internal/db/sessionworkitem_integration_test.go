package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSessionWorkItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	member, outsider := insertUser(t, d), insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, member)
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.org, member)
	require.NoError(t, err)

	retroID := insert(`INSERT INTO thunderdome.retro (name) VALUES ('Sprint <12>') RETURNING id`)
	otherRetro := insert(`INSERT INTO thunderdome.retro (name) VALUES ('Other') RETURNING id`)
	action := insert(`INSERT INTO thunderdome.retro_action (retro_id, content)
		VALUES ($1, E'Write the runbook\nand <b>review</b> it') RETURNING id`, retroID)
	boardID := insert(`INSERT INTO thunderdome.storyboard (name) VALUES ('Map') RETURNING id`)
	story := insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, name, content)
		VALUES ($1, 'Sign in', '<p>As a <strong>user</strong> I sign in</p>') RETURNING id`, boardID)

	retroTarget := thunderdome.IssueTarget{Kind: thunderdome.IssueTargetRetroAction, SessionID: retroID, RecordID: action}
	storyTarget := thunderdome.IssueTarget{Kind: thunderdome.IssueTargetStoryboardStory, SessionID: boardID, RecordID: story}
	viewer := func(id string) thunderdome.ItemViewer { return thunderdome.ItemViewer{UserID: id} }

	t.Run("a retro action item becomes a task that names the retro", func(t *testing.T) {
		made, err := items.CreateSessionWorkItem(ctx, f.teamProject, member, retroTarget, "/base")
		require.NoError(t, err)
		assert.Equal(t, action, made.RecordID)
		assert.Equal(t, "Write the runbook", made.Item.Title)
		assert.Equal(t, f.teamProject, made.Item.ProjectID)
		assert.Equal(t, "todo", made.Item.Status.Category)

		item, err := items.GetItem(ctx, f.teamProject, made.Item.ID)
		require.NoError(t, err)
		assert.Contains(t, item.Description, "<p>Write the runbook<br>and &lt;b&gt;review&lt;/b&gt; it</p>")
		assert.Contains(t, item.Description, `Retro: <a href="/base/retro/`+retroID+`" rel="nofollow">Sprint &lt;12&gt;</a>`)
		require.NotNil(t, item.Reporter)
		assert.Equal(t, member, item.Reporter.ID)

		var typeKey string
		require.NoError(t, d.DB.QueryRow(
			`SELECT t.type_key FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id WHERE i.id = $1`,
			item.ID).Scan(&typeKey))
		assert.Equal(t, "task", typeKey)
	})

	t.Run("a story becomes a story with its own formatting", func(t *testing.T) {
		made, err := items.CreateSessionWorkItem(ctx, f.teamProject, member, storyTarget, "")
		require.NoError(t, err)
		assert.Equal(t, "Sign in", made.Item.Title)

		item, err := items.GetItem(ctx, f.teamProject, made.Item.ID)
		require.NoError(t, err)
		assert.Contains(t, item.Description, "<p>As a <strong>user</strong> I sign in</p>")
		assert.Contains(t, item.Description, `Storyboard: <a href="/storyboard/`+boardID+`"`)

		var typeKey string
		require.NoError(t, d.DB.QueryRow(
			`SELECT t.type_key FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id WHERE i.id = $1`,
			item.ID).Scan(&typeKey))
		assert.Equal(t, "story", typeKey)
	})

	t.Run("a record has one work item, and no second is left behind", func(t *testing.T) {
		var before int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item WHERE project_id = $1`,
			f.teamProject).Scan(&before))

		_, err := items.CreateSessionWorkItem(ctx, f.teamProject, member, retroTarget, "")
		assert.ErrorIs(t, err, thunderdome.ErrSessionWorkItemExists)

		var after int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item WHERE project_id = $1`,
			f.teamProject).Scan(&after))
		assert.Equal(t, before, after)
	})

	t.Run("a record is only found through its own session", func(t *testing.T) {
		elsewhere := retroTarget
		elsewhere.SessionID = otherRetro
		_, err := items.CreateSessionWorkItem(ctx, f.teamProject, member, elsewhere, "")
		assert.ErrorIs(t, err, thunderdome.ErrSessionRecordNotFound)
		assert.ErrorIs(t, items.UnlinkSessionWorkItem(ctx, elsewhere), thunderdome.ErrSessionWorkItemNotFound)

		links, err := items.SessionWorkItems(ctx, thunderdome.IssueTargetRetroAction, otherRetro, viewer(member))
		require.NoError(t, err)
		assert.Empty(t, links)
	})

	t.Run("those with access to the project see the item, the others only its key", func(t *testing.T) {
		links, err := items.SessionWorkItems(ctx, thunderdome.IssueTargetRetroAction, retroID, viewer(member))
		require.NoError(t, err)
		require.Len(t, links, 1)
		assert.Equal(t, action, links[0].RecordID)
		assert.Equal(t, "Write the runbook", links[0].Item.Title)
		assert.False(t, links[0].Item.Restricted)

		links, err = items.SessionWorkItems(ctx, thunderdome.IssueTargetRetroAction, retroID, viewer(outsider))
		require.NoError(t, err)
		require.Len(t, links, 1)
		assert.True(t, links[0].Item.Restricted)
		assert.Equal(t, thunderdome.LinkedItem{ItemKey: links[0].Item.ItemKey, Restricted: true}, links[0].Item)
		assert.True(t, strings.HasPrefix(links[0].Item.ItemKey, "TEAM-"))

		links, err = items.SessionWorkItems(ctx, thunderdome.IssueTargetRetroAction, retroID,
			thunderdome.ItemViewer{UserID: outsider, IsAdmin: true})
		require.NoError(t, err)
		assert.False(t, links[0].Item.Restricted, "a global admin sees everything")
	})

	t.Run("the status follows the item", func(t *testing.T) {
		links, err := items.SessionWorkItems(ctx, thunderdome.IssueTargetRetroAction, retroID, viewer(member))
		require.NoError(t, err)
		_, err = d.DB.Exec(
			`UPDATE thunderdome.project_item SET status_id = (SELECT id FROM thunderdome.item_status WHERE category = 'done' LIMIT 1)
			WHERE id = $1`, links[0].Item.ID)
		require.NoError(t, err)

		links, err = items.SessionWorkItems(ctx, thunderdome.IssueTargetRetroAction, retroID, viewer(member))
		require.NoError(t, err)
		assert.Equal(t, "done", links[0].Item.Status.Category)
	})

	t.Run("unlinking leaves the item, and allows another to be made", func(t *testing.T) {
		require.NoError(t, items.UnlinkSessionWorkItem(ctx, retroTarget))
		assert.ErrorIs(t, items.UnlinkSessionWorkItem(ctx, retroTarget), thunderdome.ErrSessionWorkItemNotFound)

		var kept int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item WHERE title = 'Write the runbook'`).Scan(&kept))
		assert.Equal(t, 1, kept)

		again, err := items.CreateSessionWorkItem(ctx, f.teamProject, member, retroTarget, "")
		require.NoError(t, err)
		assert.NotEmpty(t, again.Item.ID)
	})

	t.Run("deleting the item, or the record, removes the link", func(t *testing.T) {
		links, err := items.SessionWorkItems(ctx, thunderdome.IssueTargetRetroAction, retroID, viewer(member))
		require.NoError(t, err)
		require.Len(t, links, 1)
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, links[0].Item.ID, member, true))
		links, err = items.SessionWorkItems(ctx, thunderdome.IssueTargetRetroAction, retroID, viewer(member))
		require.NoError(t, err)
		assert.Empty(t, links)

		_, err = d.DB.Exec(`DELETE FROM thunderdome.storyboard_story WHERE id = $1`, story)
		require.NoError(t, err)
		links, err = items.SessionWorkItems(ctx, thunderdome.IssueTargetStoryboardStory, boardID, viewer(member))
		require.NoError(t, err)
		assert.Empty(t, links)
	})

	t.Run("a long first line is cut to a title, and an empty record takes the session's name", func(t *testing.T) {
		long := insert(`INSERT INTO thunderdome.retro_action (retro_id, content) VALUES ($1, $2) RETURNING id`,
			retroID, strings.Repeat("a", thunderdome.ItemTitleMaxLength+50))
		made, err := items.CreateSessionWorkItem(ctx, f.teamProject, member,
			thunderdome.IssueTarget{Kind: thunderdome.IssueTargetRetroAction, SessionID: retroID, RecordID: long}, "")
		require.NoError(t, err)
		assert.Len(t, made.Item.Title, thunderdome.ItemTitleMaxLength)

		empty := insert(`INSERT INTO thunderdome.retro_action (retro_id, content) VALUES ($1, '  ') RETURNING id`, retroID)
		made, err = items.CreateSessionWorkItem(ctx, f.teamProject, member,
			thunderdome.IssueTarget{Kind: thunderdome.IssueTargetRetroAction, SessionID: retroID, RecordID: empty}, "")
		require.NoError(t, err)
		assert.Equal(t, "Sprint <12>", made.Item.Title)
	})
}

func TestGetLinkedItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	member, outsider := insertUser(t, d), insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, member)
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.org, member)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	item, err := items.CreateItem(ctx, f.teamProject, member,
		thunderdome.ItemInput{Title: "Found", TypeID: findLookup(lookups.Types, "task").ID})
	require.NoError(t, err)

	none, err := items.GetLinkedItems(ctx, thunderdome.ItemViewer{UserID: member}, nil)
	require.NoError(t, err)
	assert.Empty(t, none)

	missing := "00000000-0000-0000-0000-000000000000"
	found, err := items.GetLinkedItems(ctx, thunderdome.ItemViewer{UserID: member}, []string{item.ID, missing})
	require.NoError(t, err)
	require.Len(t, found, 1, "an item that is gone is left out")
	assert.Equal(t, "Found", found[item.ID].Title)
	assert.False(t, found[item.ID].Restricted)

	found, err = items.GetLinkedItems(ctx, thunderdome.ItemViewer{UserID: outsider}, []string{item.ID})
	require.NoError(t, err)
	assert.Equal(t, &thunderdome.LinkedItem{ItemKey: item.ItemKey, Restricted: true}, found[item.ID])
}
