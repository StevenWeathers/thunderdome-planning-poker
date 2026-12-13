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

func TestItemChecklist(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(title string, typeKey string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, typeKey).ID})
		require.NoError(t, err)
		return item
	}
	add := func(item *thunderdome.Item, texts ...string) []*thunderdome.ItemChecklistEntry {
		entries, err := items.AddItemChecklistEntries(ctx, f.teamProject, item.ID, author, texts)
		require.NoError(t, err)
		return entries
	}
	texts := func(item *thunderdome.Item) []string {
		list, err := items.ListItemChecklist(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		out := make([]string, 0, len(list))
		for _, e := range list {
			out = append(out, e.Text)
		}
		return out
	}
	counts := func(item *thunderdome.Item) (int, int) {
		got, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		return got.ChecklistTotal, got.ChecklistDone
	}
	historyCount := func(item *thunderdome.Item, field string) int {
		var n int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = $2`,
			item.ID, field).Scan(&n))
		return n
	}

	item := newItem("item", "task")

	t.Run("entries are added in order, counted and written to the history", func(t *testing.T) {
		entries := add(item, "write", "review", "ship")
		require.Len(t, entries, 3)
		assert.Equal(t, []string{"write", "review", "ship"}, texts(item))
		assert.False(t, entries[0].Checked)
		total, done := counts(item)
		assert.Equal(t, 3, total)
		assert.Equal(t, 0, done)
		assert.Equal(t, 3, historyCount(item, "checklist"))
	})

	t.Run("checking counts, records, and unchecking undoes it", func(t *testing.T) {
		list, err := items.ListItemChecklist(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		yes, no := true, false

		updated, err := items.UpdateItemChecklistEntry(ctx, f.teamProject, item.ID, list[0].ID, author,
			thunderdome.ItemChecklistEntryPatch{Checked: &yes})
		require.NoError(t, err)
		assert.True(t, updated.Checked)
		_, done := counts(item)
		assert.Equal(t, 1, done)

		// checking it again changes and records nothing
		_, err = items.UpdateItemChecklistEntry(ctx, f.teamProject, item.ID, list[0].ID, author,
			thunderdome.ItemChecklistEntryPatch{Checked: &yes})
		require.NoError(t, err)
		assert.Equal(t, 1, historyCount(item, "checklistChecked"))

		_, err = items.UpdateItemChecklistEntry(ctx, f.teamProject, item.ID, list[0].ID, author,
			thunderdome.ItemChecklistEntryPatch{Checked: &no})
		require.NoError(t, err)
		_, done = counts(item)
		assert.Equal(t, 0, done)
		assert.Equal(t, 2, historyCount(item, "checklistChecked"))
	})

	t.Run("text is changed and an entry is moved", func(t *testing.T) {
		list, err := items.ListItemChecklist(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		text, first := "ship it", 0

		_, err = items.UpdateItemChecklistEntry(ctx, f.teamProject, item.ID, list[2].ID, author,
			thunderdome.ItemChecklistEntryPatch{Text: &text, Position: &first})
		require.NoError(t, err)
		assert.Equal(t, []string{"ship it", "write", "review"}, texts(item))

		last := 99
		_, err = items.UpdateItemChecklistEntry(ctx, f.teamProject, item.ID, list[2].ID, author,
			thunderdome.ItemChecklistEntryPatch{Position: &last})
		require.NoError(t, err)
		assert.Equal(t, []string{"write", "review", "ship it"}, texts(item))
	})

	t.Run("an entry is removed only through its own item and project", func(t *testing.T) {
		list, err := items.ListItemChecklist(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		other := newItem("other", "task")

		assert.ErrorIs(t, items.DeleteItemChecklistEntry(ctx, f.teamProject, other.ID, list[0].ID, author),
			thunderdome.ErrChecklistEntryNotFound)
		assert.ErrorIs(t, items.DeleteItemChecklistEntry(ctx, f.orgProject, item.ID, list[0].ID, author),
			thunderdome.ErrItemNotFound)

		require.NoError(t, items.DeleteItemChecklistEntry(ctx, f.teamProject, item.ID, list[0].ID, author))
		assert.Equal(t, []string{"review", "ship it"}, texts(item))
		total, _ := counts(item)
		assert.Equal(t, 2, total)
		assert.ErrorIs(t, items.DeleteItemChecklistEntry(ctx, f.teamProject, item.ID, list[0].ID, author),
			thunderdome.ErrChecklistEntryNotFound)
	})

	t.Run("an item has at most the limit", func(t *testing.T) {
		full := newItem("full", "task")
		many := make([]string, thunderdome.ItemChecklistMaxPerItem)
		for i := range many {
			many[i] = strings.Repeat("a", 1+i%20) + string(rune('a'+i%26))
		}
		add(full, many...)
		_, err := items.AddItemChecklistEntries(ctx, f.teamProject, full.ID, author, []string{"one more"})
		assert.ErrorIs(t, err, thunderdome.ErrChecklistLimitReached)
	})

	t.Run("an archived item keeps its checklist as it is", func(t *testing.T) {
		archived := newItem("archived", "task")
		entries := add(archived, "step")
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, archived.ID)
		require.NoError(t, err)
		yes := true

		_, err = items.AddItemChecklistEntries(ctx, f.teamProject, archived.ID, author, []string{"more"})
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		_, err = items.UpdateItemChecklistEntry(ctx, f.teamProject, archived.ID, entries[0].ID, author,
			thunderdome.ItemChecklistEntryPatch{Checked: &yes})
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		assert.ErrorIs(t, items.DeleteItemChecklistEntry(ctx, f.teamProject, archived.ID, entries[0].ID, author),
			thunderdome.ErrItemArchived)
		assert.Equal(t, []string{"step"}, texts(archived))
	})

	t.Run("an entry becomes a sub-item", func(t *testing.T) {
		parent := newItem("parent", "story")
		entries := add(parent, "split me", "keep me")

		child, err := items.ConvertItemChecklistEntry(ctx, f.teamProject, parent.ID, entries[0].ID, author)
		require.NoError(t, err)
		assert.Equal(t, "split me", child.Title)
		require.NotNil(t, child.ParentID)
		assert.Equal(t, parent.ID, *child.ParentID)
		assert.Equal(t, []string{"keep me"}, texts(parent))
		total, _ := counts(parent)
		assert.Equal(t, 1, total)
	})

	t.Run("an item of the lowest level has no sub-item to make", func(t *testing.T) {
		sub := newItem("sub", "sub-task")
		entries := add(sub, "tiny")

		_, err := items.ConvertItemChecklistEntry(ctx, f.teamProject, sub.ID, entries[0].ID, author)
		assert.ErrorIs(t, err, thunderdome.ErrChecklistNoSubItemType)
		assert.Equal(t, []string{"tiny"}, texts(sub))
	})

	t.Run("a clone has the entries, none checked", func(t *testing.T) {
		source := newItem("source", "task")
		entries := add(source, "one", "two")
		yes := true
		_, err := items.UpdateItemChecklistEntry(ctx, f.teamProject, source.ID, entries[0].ID, author,
			thunderdome.ItemChecklistEntryPatch{Checked: &yes})
		require.NoError(t, err)

		clone, err := items.CloneItem(ctx, f.teamProject, source.ID, author, "")
		require.NoError(t, err)
		assert.Equal(t, 2, clone.ChecklistTotal)
		assert.Equal(t, 0, clone.ChecklistDone)
		assert.Equal(t, []string{"one", "two"}, texts(clone))
	})

	t.Run("the entries are in the project export", func(t *testing.T) {
		var n int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_checklist_entry WHERE project_id = $1`,
			f.teamProject).Scan(&n))
		assert.Positive(t, n)
	})
}
