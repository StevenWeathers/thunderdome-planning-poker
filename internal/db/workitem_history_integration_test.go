package db_test

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemHistory(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	person := func(name string) string {
		id := insertUser(t, d)
		exec(`UPDATE thunderdome.users SET name = $2::text WHERE id = $1`, id, name)
		exec(`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.teamProject, id)

		return id
	}
	author := person("Author")
	helper := person("Helper")

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	typeID := func(key string) string { return findLookup(lookups.Types, key).ID }
	statusID := func(key string) string { return findLookup(lookups.Statuses, key).ID }
	normalized := func(in thunderdome.ItemInput) thunderdome.ItemInput {
		require.NoError(t, in.Normalize())

		return in
	}
	history := func(itemID string) []*thunderdome.ItemHistoryEntry {
		entries, count, err := items.ListItemHistory(ctx, f.teamProject, itemID, 100, 0)
		require.NoError(t, err)
		assert.Len(t, entries, count)

		return entries
	}
	byField := func(entries []*thunderdome.ItemHistoryEntry) map[string]*thunderdome.ItemHistoryEntry {
		result := make(map[string]*thunderdome.ItemHistoryEntry)
		for _, entry := range entries {
			result[entry.Field] = entry
		}

		return result
	}
	names := func(values []thunderdome.ItemHistoryValue) []string {
		result := make([]string, 0, len(values))
		for _, value := range values {
			result = append(result, value.Name)
		}

		return result
	}

	epic, err := items.CreateItem(ctx, f.teamProject, author,
		normalized(thunderdome.ItemInput{Title: "Epic", TypeID: typeID("epic")}))
	require.NoError(t, err)

	input := thunderdome.ItemInput{
		Title: "Story", TypeID: typeID("story"), StatusID: statusID("to-do"), Description: "<p>first</p>",
		ParentID: epic.ID, ActorID: author,
	}
	item, err := items.CreateItem(ctx, f.teamProject, author, normalized(input))
	require.NoError(t, err)

	t.Run("creation is recorded with the first status", func(t *testing.T) {
		entries := history(item.ID)
		require.Len(t, entries, 1)
		assert.Equal(t, thunderdome.ItemHistoryCreated, entries[0].Field)
		assert.Empty(t, entries[0].From)
		require.Len(t, entries[0].To, 1)
		assert.Equal(t, statusID("to-do"), entries[0].To[0].ID)
		assert.Equal(t, thunderdome.ItemCategoryToDo, entries[0].To[0].Category)
		assert.True(t, entries[0].To[0].IsGlobal)
		assert.Equal(t, "to-do", entries[0].To[0].Key)
		assert.Equal(t, "Author", entries[0].User.Name)
	})

	t.Run("saving without changes records nothing", func(t *testing.T) {
		_, err := items.UpdateItem(ctx, f.teamProject, item.ID, normalized(input))
		require.NoError(t, err)
		assert.Len(t, history(item.ID), 1)
	})

	t.Run("each changed field gets an entry", func(t *testing.T) {
		changed := input
		changed.ActorID = helper
		changed.Title = "Renamed"
		changed.Description = "<p>second</p>"
		changed.StatusID = statusID("in-progress")
		changed.PriorityID = findLookup(lookups.Priorities, "high").ID
		changed.ParentID = ""
		changed.StoryPoints = "5"
		changed.StartDate = "2026-12-01"
		changed.EndDate = "2026-12-24"
		changed.AssigneeIDs = []string{author, helper}
		changed.ReporterID = helper
		changed.Labels = []string{"b", "a"}
		changed.ExternalReferenceID = "EXT-1"
		changed.ExternalReferenceLink = "https://example.com/1"
		_, err := items.UpdateItem(ctx, f.teamProject, item.ID, normalized(changed))
		require.NoError(t, err)

		entries := history(item.ID)
		require.Len(t, entries, 14)
		fields := byField(entries[:13])
		assert.Len(t, fields, 13, "the type didn't change")
		for _, entry := range fields {
			assert.Equal(t, helper, entry.User.ID, entry.Field)
			assert.Equal(t, entries[0].CreatedAt, entry.CreatedAt, entry.Field)
		}
		assert.Equal(t, []string{"Story"}, names(fields["title"].From))
		assert.Equal(t, []string{"Renamed"}, names(fields["title"].To))
		assert.Empty(t, fields["description"].From, "descriptions are not kept")
		assert.Empty(t, fields["description"].To)
		assert.Equal(t, []string{"to_do"}, names(fields["status"].From))
		assert.Equal(t, thunderdome.ItemCategoryInProgress, fields["status"].To[0].Category)
		assert.Empty(t, fields["priority"].From)
		assert.Equal(t, []string{epic.ItemKey}, names(fields["parent"].From))
		assert.Empty(t, fields["parent"].To)
		assert.ElementsMatch(t, []string{"Author", "Helper"}, names(fields["assignees"].To))
		assert.Equal(t, []string{"Author"}, names(fields["reporter"].From))
		assert.Equal(t, []string{"Helper"}, names(fields["reporter"].To))
		assert.Equal(t, []string{"a", "b"}, names(fields["labels"].To))
		assert.Equal(t, []string{"2026-12-24"}, names(fields["endDate"].To))

		// the same labels in another order are not a change
		changed.Labels = []string{"a", "b"}
		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, normalized(changed))
		require.NoError(t, err)
		assert.Len(t, history(item.ID), 14)
	})

	t.Run("moving on the board records the status, ranking records nothing", func(t *testing.T) {
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author, statusID("done"), "", ""))
		require.NoError(t, items.MoveItem(ctx, f.teamProject, item.ID, author, "", "", epic.ID))
		require.NoError(t, items.RankItem(ctx, f.teamProject, item.ID, epic.ID, ""))

		entries := history(item.ID)
		require.Len(t, entries, 15)
		assert.Equal(t, thunderdome.ItemHistoryStatus, entries[0].Field)
		assert.Equal(t, thunderdome.ItemCategoryDone, entries[0].To[0].Category)
		assert.Equal(t, author, entries[0].User.ID)
	})

	t.Run("pages newest first", func(t *testing.T) {
		page, count, err := items.ListItemHistory(ctx, f.teamProject, item.ID, 2, 13)
		require.NoError(t, err)
		assert.Equal(t, 15, count)
		require.Len(t, page, 2)
		assert.Equal(t, thunderdome.ItemHistoryCreated, page[1].Field)
	})

	t.Run("another project can't read it", func(t *testing.T) {
		_, _, err := items.ListItemHistory(ctx, f.soloProject, item.ID, 10, 0)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
	})

	t.Run("deleting a parent is recorded on its children", func(t *testing.T) {
		child, err := items.CreateItem(ctx, f.teamProject, author,
			normalized(thunderdome.ItemInput{Title: "Child", TypeID: typeID("story"), ParentID: epic.ID}))
		require.NoError(t, err)
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, epic.ID, author, false))

		entries := history(child.ID)
		require.Len(t, entries, 2)
		assert.Equal(t, thunderdome.ItemHistoryParent, entries[0].Field)
		assert.Equal(t, []string{epic.ItemKey}, names(entries[0].From), "the key outlives the item")
		assert.Empty(t, entries[0].To)
	})

	t.Run("a deleted account leaves no name behind", func(t *testing.T) {
		exec(`DELETE FROM thunderdome.users WHERE id = $1`, helper)

		var titled, assigned *thunderdome.ItemHistoryEntry
		for _, entry := range history(item.ID) {
			switch entry.Field {
			case thunderdome.ItemHistoryTitle:
				titled = entry
			case thunderdome.ItemHistoryAssignees:
				assigned = entry
			}
		}
		require.NotNil(t, titled)
		require.NotNil(t, assigned)
		assert.Nil(t, titled.User)
		assert.ElementsMatch(t, []string{"Author", ""}, names(assigned.To))
	})

	t.Run("existing items get an entry for their creation", func(t *testing.T) {
		require.NoError(t, goose.DownTo(d.DB, "migrations", 20261129200000))
		require.NoError(t, goose.Up(d.DB, "migrations"))

		entries := history(item.ID)
		require.Len(t, entries, 1)
		assert.Equal(t, thunderdome.ItemHistoryCreated, entries[0].Field)
		assert.Equal(t, author, entries[0].User.ID)
		assert.Equal(t, item.CreatedAt, entries[0].CreatedAt)
		assert.Empty(t, entries[0].To)
	})
}
