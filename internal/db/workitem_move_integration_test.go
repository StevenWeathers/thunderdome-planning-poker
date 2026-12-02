package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestMoveItemToProject(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	author := insertUser(t, d)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, author)
	// the target belongs to a team the author isn't in
	other := insertUser(t, d)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.soloTeam, other)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	typeID := func(key string) string { return findLookup(lookups.Types, key).ID }

	custom := newLookup(t, "Research Zeta", 0, "")
	require.NoError(t, items.CreateItemLookup(ctx, thunderdome.ItemScope{TeamID: f.team}, thunderdome.ItemLookupType, custom))

	epic, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
		Title: "Epic", TypeID: typeID("epic"), Labels: []string{"Backend"}, AssigneeIDs: []string{author},
	})
	require.NoError(t, err)
	child, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
		Title: "Child", TypeID: typeID("task"), ParentID: epic.ID,
	})
	require.NoError(t, err)
	stay, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{Title: "Stay", TypeID: typeID("task")})
	require.NoError(t, err)

	t.Run("the target must offer what the items use", func(t *testing.T) {
		own, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{Title: "Own", TypeID: custom.ID})
		require.NoError(t, err)

		preview, err := items.PreviewItemMove(ctx, f.teamProject, own.ID, f.soloProject)
		require.NoError(t, err)
		require.Len(t, preview.Types, 1)
		assert.Empty(t, preview.Types[0].SuggestedID)

		_, err = items.MoveItemToProject(ctx, f.teamProject, own.ID, author, f.soloProject, thunderdome.ItemMoveMapping{}, false)
		assert.ErrorIs(t, err, thunderdome.ErrItemMoveMappingRequired)

		_, err = items.MoveItemToProject(ctx, f.teamProject, own.ID, author, f.soloProject, thunderdome.ItemMoveMapping{
			Types: map[string]thunderdome.ItemMoveChoice{custom.ID: {Create: true}},
		}, false)
		assert.ErrorIs(t, err, thunderdome.ErrItemMoveInvalid, "creating needs permission")

		moved, err := items.MoveItemToProject(ctx, f.teamProject, own.ID, author, f.soloProject, thunderdome.ItemMoveMapping{
			Types: map[string]thunderdome.ItemMoveChoice{custom.ID: {ID: findLookup(lookups.Types, "task").ID}},
		}, false)
		require.NoError(t, err)
		assert.Equal(t, f.soloProject, moved.ProjectID)
	})

	t.Run("an item takes its sub-items and gets new keys", func(t *testing.T) {
		moved, err := items.MoveItemToProject(ctx, f.teamProject, epic.ID, author, f.soloProject,
			thunderdome.ItemMoveMapping{}, false)
		require.NoError(t, err)

		assert.Equal(t, f.soloProject, moved.ProjectID)
		assert.NotEqual(t, epic.ItemKey, moved.ItemKey)
		assert.Regexp(t, `^SOLO-\d+$`, moved.ItemKey)
		assert.Empty(t, moved.Assignees, "the author can't open the target")
		assert.Equal(t, []string{"Backend"}, moved.Labels)

		movedChild, err := items.GetItem(ctx, f.soloProject, child.ID)
		require.NoError(t, err)
		require.NotNil(t, movedChild.ParentID)
		assert.Equal(t, epic.ID, *movedChild.ParentID)
		assert.Regexp(t, `^SOLO-\d+$`, movedChild.ItemKey)

		_, err = items.GetItem(ctx, f.teamProject, epic.ID)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		_, err = items.GetItem(ctx, f.teamProject, stay.ID)
		assert.NoError(t, err, "other items stay")

		entries, _, err := items.ListItemHistory(ctx, f.soloProject, epic.ID, 50, 0)
		require.NoError(t, err)
		fields := make([]string, 0)
		for _, entry := range entries {
			fields = append(fields, entry.Field)
		}
		assert.Contains(t, fields, thunderdome.ItemHistoryProject)
	})

	t.Run("old keys and ids lead to the item", func(t *testing.T) {
		viewer := thunderdome.ItemViewer{UserID: other}

		location, err := items.FindItemByKey(ctx, viewer, f.teamProject, epic.ItemKey)
		require.NoError(t, err)
		assert.Equal(t, f.soloProject, location.ProjectID)
		assert.Equal(t, epic.ID, location.ItemID)

		location, err = items.GetItemLocation(ctx, viewer, child.ID)
		require.NoError(t, err)
		assert.Equal(t, f.soloProject, location.ProjectID)

		_, err = items.GetItemLocation(ctx, thunderdome.ItemViewer{UserID: insertUser(t, d)}, child.ID)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound, "projects the viewer can't open stay hidden")
	})

	t.Run("an entry can be copied into the target and images follow the item", func(t *testing.T) {
		imageID := insert(`INSERT INTO thunderdome.project_image (project_id, content_type, size, data)
			VALUES ($1, 'image/png', 1, '\x00') RETURNING id`, f.teamProject)
		own, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
			Title: "With image", TypeID: custom.ID,
			Description: `<p><img src="/api/projects/` + f.teamProject + `/images/` + imageID + `"></p>`,
		})
		require.NoError(t, err)

		moved, err := items.MoveItemToProject(ctx, f.teamProject, own.ID, author, f.soloProject, thunderdome.ItemMoveMapping{
			Types: map[string]thunderdome.ItemMoveChoice{custom.ID: {Create: true}},
		}, true)
		require.NoError(t, err)
		assert.NotEqual(t, custom.ID, moved.TypeID)

		var copies int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_image WHERE project_id = $1`,
			f.soloProject).Scan(&copies))
		assert.Equal(t, 1, copies)
		assert.NotContains(t, moved.Description, "/api/projects/"+f.teamProject+"/images/")
		assert.Contains(t, moved.Description, "/api/projects/"+f.soloProject+"/images/")
	})

	t.Run("an item can't move to its own project", func(t *testing.T) {
		_, err := items.MoveItemToProject(ctx, f.teamProject, stay.ID, author, f.teamProject,
			thunderdome.ItemMoveMapping{}, false)
		assert.ErrorIs(t, err, thunderdome.ErrItemMoveInvalid)
	})
}
