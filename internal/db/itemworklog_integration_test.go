package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestItemWorklog(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	other := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(title string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		return item
	}
	item := newItem("item")
	minutes := func(n int) *int { return &n }
	at := func(value string) time.Time {
		parsed, err := time.Parse(time.RFC3339, value)
		require.NoError(t, err)
		return parsed
	}
	input := func(spent int, remaining *int, startedOn string) thunderdome.ItemWorklogInput {
		return thunderdome.ItemWorklogInput{TimeSpentMinutes: spent, RemainingMinutes: remaining, StartedAt: at(startedOn + "T09:00:00Z")}
	}

	t.Run("an item without work has nothing logged or remaining", func(t *testing.T) {
		worklog, err := items.ListItemWorklog(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.Empty(t, worklog.Entries)
		assert.Zero(t, worklog.TotalMinutes)
		assert.Nil(t, worklog.RemainingMinutes)
	})

	t.Run("work is logged with its dates and added up, the latest first", func(t *testing.T) {
		first, err := items.CreateItemWorklog(ctx, f.teamProject, item.ID, author, thunderdome.ItemWorklogInput{
			TimeSpentMinutes: 90, RemainingMinutes: minutes(300), StartedAt: at("2026-11-30T09:30:00Z"),
			Description: "spike\nand notes",
		})
		require.NoError(t, err)
		assert.Equal(t, author, first.Author.ID)
		assert.True(t, at("2026-11-30T09:30:00Z").Equal(first.StartedAt))
		assert.Equal(t, "spike\nand notes", first.Description)

		_, err = items.CreateItemWorklog(ctx, f.teamProject, item.ID, other, input(30, nil, "2026-12-02"))
		require.NoError(t, err)

		worklog, err := items.ListItemWorklog(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		require.Len(t, worklog.Entries, 2)
		assert.Equal(t, 120, worklog.TotalMinutes)
		assert.True(t, at("2026-12-02T09:00:00Z").Equal(worklog.Entries[0].StartedAt))
		assert.Equal(t, first.ID, worklog.Entries[1].ID)
		require.NotNil(t, worklog.RemainingMinutes, "an entry that gave none keeps the estimate before it")
		assert.Equal(t, 300, *worklog.RemainingMinutes)
	})

	t.Run("the description is sanitized, and one that says nothing is none", func(t *testing.T) {
		formatted := newItem("formatted")
		in := input(5, nil, "2026-12-01")

		in.Description = `<p>Fixed <strong>it</strong></p><script>alert(1)</script>`
		entry, err := items.CreateItemWorklog(ctx, f.teamProject, formatted.ID, author, in)
		require.NoError(t, err)
		assert.Equal(t, "<p>Fixed <strong>it</strong></p>", entry.Description)

		in.Description = "<p><br></p>"
		blank, err := items.UpdateItemWorklog(ctx, f.teamProject, formatted.ID, entry.ID, author, in)
		require.NoError(t, err)
		assert.Equal(t, "", blank.Description)
	})

	t.Run("the latest estimate is what remains, even at nothing", func(t *testing.T) {
		_, err := items.CreateItemWorklog(ctx, f.teamProject, item.ID, author, input(60, minutes(0), "2026-12-01"))
		require.NoError(t, err)

		worklog, err := items.ListItemWorklog(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		require.NotNil(t, worklog.RemainingMinutes)
		assert.Equal(t, 0, *worklog.RemainingMinutes)
	})

	t.Run("logging work marks the item changed", func(t *testing.T) {
		fresh := newItem("fresh")
		var before, after string
		require.NoError(t, d.DB.QueryRow(
			`SELECT updated_at::text FROM thunderdome.project_item WHERE id = $1`, fresh.ID).Scan(&before))

		_, err := items.CreateItemWorklog(ctx, f.teamProject, fresh.ID, author, input(5, nil, "2026-12-01"))
		require.NoError(t, err)

		require.NoError(t, d.DB.QueryRow(
			`SELECT updated_at::text FROM thunderdome.project_item WHERE id = $1`, fresh.ID).Scan(&after))
		assert.NotEqual(t, before, after)
	})

	t.Run("only the author changes an entry", func(t *testing.T) {
		own := newItem("own")
		created, err := items.CreateItemWorklog(ctx, f.teamProject, own.ID, author, input(10, nil, "2026-12-01"))
		require.NoError(t, err)

		_, err = items.UpdateItemWorklog(ctx, f.teamProject, own.ID, created.ID, other, input(20, nil, "2026-12-01"))
		assert.ErrorIs(t, err, thunderdome.ErrWorklogForbidden)

		updated, err := items.UpdateItemWorklog(ctx, f.teamProject, own.ID, created.ID, author,
			thunderdome.ItemWorklogInput{TimeSpentMinutes: 20, RemainingMinutes: minutes(15), StartedAt: at("2026-12-03T09:00:00Z"),
				Description: "more"})
		require.NoError(t, err)
		assert.Equal(t, 20, updated.TimeSpentMinutes)
		assert.True(t, at("2026-12-03T09:00:00Z").Equal(updated.StartedAt))
		assert.Equal(t, "more", updated.Description)
		require.NotNil(t, updated.RemainingMinutes)
		assert.Equal(t, 15, *updated.RemainingMinutes)

		cleared, err := items.UpdateItemWorklog(ctx, f.teamProject, own.ID, created.ID, author, input(20, nil, "2026-12-03"))
		require.NoError(t, err)
		assert.Nil(t, cleared.RemainingMinutes)
	})

	t.Run("the author and admins delete an entry, others can't", func(t *testing.T) {
		removable := newItem("removable")
		created, err := items.CreateItemWorklog(ctx, f.teamProject, removable.ID, author, input(10, nil, "2026-12-01"))
		require.NoError(t, err)

		assert.ErrorIs(t, items.DeleteItemWorklog(ctx, f.teamProject, removable.ID, created.ID, other, false),
			thunderdome.ErrWorklogForbidden)
		require.NoError(t, items.DeleteItemWorklog(ctx, f.teamProject, removable.ID, created.ID, other, true))
		assert.ErrorIs(t, items.DeleteItemWorklog(ctx, f.teamProject, removable.ID, created.ID, author, false),
			thunderdome.ErrWorklogNotFound)

		again, err := items.CreateItemWorklog(ctx, f.teamProject, removable.ID, author, input(10, nil, "2026-12-01"))
		require.NoError(t, err)
		require.NoError(t, items.DeleteItemWorklog(ctx, f.teamProject, removable.ID, again.ID, author, false))
	})

	t.Run("an entry is only reached through its own item and project", func(t *testing.T) {
		mine := newItem("mine")
		created, err := items.CreateItemWorklog(ctx, f.teamProject, mine.ID, author, input(10, nil, "2026-12-01"))
		require.NoError(t, err)
		elsewhere := newItem("elsewhere")

		_, err = items.ListItemWorklog(ctx, f.orgProject, mine.ID)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		_, err = items.CreateItemWorklog(ctx, f.orgProject, mine.ID, author, input(10, nil, "2026-12-01"))
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		_, err = items.UpdateItemWorklog(ctx, f.teamProject, elsewhere.ID, created.ID, author, input(5, nil, "2026-12-01"))
		assert.ErrorIs(t, err, thunderdome.ErrWorklogNotFound)
		assert.ErrorIs(t, items.DeleteItemWorklog(ctx, f.teamProject, elsewhere.ID, created.ID, author, true),
			thunderdome.ErrWorklogNotFound)
	})

	t.Run("an item has at most the limit", func(t *testing.T) {
		full := newItem("full")
		_, err := d.DB.Exec(
			`INSERT INTO thunderdome.project_item_worklog (project_id, item_id, user_id, time_spent_minutes, started_at)
			SELECT $1, $2, $3, 1, '2026-12-01T09:00:00Z' FROM generate_series(1, $4)`,
			f.teamProject, full.ID, author, thunderdome.ItemWorklogMaxPerItem)
		require.NoError(t, err)

		_, err = items.CreateItemWorklog(ctx, f.teamProject, full.ID, author, input(1, nil, "2026-12-01"))
		assert.ErrorIs(t, err, thunderdome.ErrWorklogLimitReached)
	})

	t.Run("an archived item keeps its work as it is", func(t *testing.T) {
		archived := newItem("archived")
		created, err := items.CreateItemWorklog(ctx, f.teamProject, archived.ID, author, input(10, nil, "2026-12-01"))
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, archived.ID)
		require.NoError(t, err)

		_, err = items.CreateItemWorklog(ctx, f.teamProject, archived.ID, author, input(5, nil, "2026-12-01"))
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		_, err = items.UpdateItemWorklog(ctx, f.teamProject, archived.ID, created.ID, author, input(5, nil, "2026-12-01"))
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		assert.ErrorIs(t, items.DeleteItemWorklog(ctx, f.teamProject, archived.ID, created.ID, author, true),
			thunderdome.ErrItemArchived)
		worklog, err := items.ListItemWorklog(ctx, f.teamProject, archived.ID)
		require.NoError(t, err)
		assert.Len(t, worklog.Entries, 1)
	})

	t.Run("work goes along with its item to another project", func(t *testing.T) {
		moving := newItem("moving")
		_, err := items.CreateItemWorklog(ctx, f.teamProject, moving.ID, author, input(45, nil, "2026-12-01"))
		require.NoError(t, err)

		moved, err := items.MoveItemToProject(ctx, f.teamProject, moving.ID, author, f.soloProject,
			thunderdome.ItemMoveMapping{}, false)
		require.NoError(t, err)

		worklog, err := items.ListItemWorklog(ctx, f.soloProject, moved.ID)
		require.NoError(t, err)
		assert.Equal(t, 45, worklog.TotalMinutes)
		var projectID string
		require.NoError(t, d.DB.QueryRow(
			`SELECT project_id FROM thunderdome.project_item_worklog WHERE item_id = $1`, moved.ID).Scan(&projectID))
		assert.Equal(t, f.soloProject, projectID)
	})

	t.Run("a deleted account leaves the entry without an author", func(t *testing.T) {
		gone := insertUser(t, d)
		leftBehind := newItem("left behind")
		_, err := items.CreateItemWorklog(ctx, f.teamProject, leftBehind.ID, gone, input(10, nil, "2026-12-01"))
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.users WHERE id = $1`, gone)
		require.NoError(t, err)

		worklog, err := items.ListItemWorklog(ctx, f.teamProject, leftBehind.ID)
		require.NoError(t, err)
		require.Len(t, worklog.Entries, 1)
		assert.Nil(t, worklog.Entries[0].Author)
		assert.Equal(t, 10, worklog.TotalMinutes)
	})
}
