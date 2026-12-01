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

func TestWorkItemExport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertID(t, d,
		`INSERT INTO thunderdome.users (name, type) VALUES ('exporter', 'REGISTERED') RETURNING id`)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, user)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	create := func(projectID string, in thunderdome.ItemInput) *thunderdome.Item {
		in.TypeID, in.ActorID = findLookup(lookups.Types, "story").ID, user
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, projectID, user, in)
		require.NoError(t, err)

		return item
	}

	first := create(f.teamProject, thunderdome.ItemInput{
		Title:       "Sign in",
		Description: `<p>Before<img src="/api/projects/p/images/i" alt="screen">after</p>`,
		StoryPoints: "3", Labels: []string{"api"}, AssigneeIDs: []string{user},
		PriorityID: findLookup(lookups.Priorities, "high").ID,
	})
	archived := create(f.teamProject, thunderdome.ItemInput{Title: "Old"})
	require.NoError(t, items.ArchiveItem(ctx, f.teamProject, archived.ID, user))
	elsewhere := create(f.soloProject, thunderdome.ItemInput{Title: "Another project's"})

	t.Run("names values, leaves out images and takes archived items", func(t *testing.T) {
		exported, err := items.ExportItems(ctx, f.teamProject, []string{archived.ID, first.ID, first.ID})
		require.NoError(t, err)
		require.Len(t, exported, 2)

		got := exported[0]
		assert.Equal(t, first.ItemKey, got.Key)
		assert.Equal(t, "<p>Beforeafter</p>", got.Description)
		assert.Equal(t, findLookup(lookups.Types, "story").Name, got.Type)
		assert.Equal(t, thunderdome.ItemCategoryToDo, got.StatusCategory)
		assert.NotEmpty(t, got.Status)
		assert.Equal(t, findLookup(lookups.Priorities, "high").Name, got.Priority)
		assert.Equal(t, "3", got.StoryPoints)
		assert.Equal(t, []string{"api"}, got.Labels)
		assert.Equal(t, []string{"exporter"}, got.Assignees)
		assert.Equal(t, "exporter", got.Reporter)
		assert.Nil(t, got.ArchivedAt)
		assert.NotNil(t, exported[1].ArchivedAt)
		assert.NotNil(t, exported[1].Assignees)
	})

	t.Run("refuses items of other projects and none", func(t *testing.T) {
		_, err := items.ExportItems(ctx, f.teamProject, []string{first.ID, elsewhere.ID})
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)

		_, err = items.ExportItems(ctx, f.teamProject, nil)
		assert.ErrorIs(t, err, thunderdome.ErrItemExportInvalid)
	})
}
