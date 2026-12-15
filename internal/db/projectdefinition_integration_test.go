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

func TestProjectDefinition(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	task, bug := findLookup(lookups.Types, "task").ID, findLookup(lookups.Types, "bug").ID
	var done, todo *thunderdome.ItemLookup
	for _, s := range lookups.Statuses {
		if s.Category == thunderdome.ItemCategoryDone && done == nil {
			done = s
		}
		if s.Category == thunderdome.ItemCategoryToDo && todo == nil {
			todo = s
		}
	}
	require.NotNil(t, done)
	require.NotNil(t, todo)

	newItem := func(title string, typeID string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{Title: title, TypeID: typeID})
		require.NoError(t, err)
		return item
	}
	entries := func(item *thunderdome.Item) []*thunderdome.ItemChecklistEntry {
		list, err := items.ListItemChecklist(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		return list
	}
	criterion := func(kind, typeID, text string) *thunderdome.DefinitionCriterion {
		c, err := items.CreateDefinitionCriterion(ctx, f.teamProject, author,
			thunderdome.DefinitionCriterionInput{Kind: kind, TypeID: typeID, Text: text})
		require.NoError(t, err)
		return c
	}
	tick := func(item *thunderdome.Item) {
		yes := true
		for _, e := range entries(item) {
			_, err := items.UpdateItemChecklistEntry(ctx, f.teamProject, item.ID, e.ID, author,
				thunderdome.ItemChecklistEntryPatch{Checked: &yes})
			require.NoError(t, err)
		}
	}

	existing := newItem("existing", task)
	existingBug := newItem("bug", bug)
	finished := newItem("finished", task)
	require.NoError(t, items.MoveItem(ctx, f.teamProject, finished.ID, author, done.ID, "", ""))

	t.Run("a criterion reaches the open items of its type, and new ones", func(t *testing.T) {
		all := criterion(thunderdome.DefinitionDone, "", "tests pass")
		criterion(thunderdome.DefinitionDone, task, "docs updated")
		assert.NotEmpty(t, all.ID)

		assert.Len(t, entries(existing), 2)
		assert.Len(t, entries(existingBug), 1)
		assert.Empty(t, entries(finished))

		fresh := newItem("fresh", task)
		got := entries(fresh)
		require.Len(t, got, 2)
		assert.Equal(t, []string{"tests pass", "docs updated"}, []string{got[0].Text, got[1].Text})
		item, err := items.GetItem(ctx, f.teamProject, fresh.ID)
		require.NoError(t, err)
		assert.Equal(t, 2, item.ChecklistTotal)

		var history int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = 'checklist'`,
			existing.ID).Scan(&history))
		assert.Equal(t, 2, history)

	})

	t.Run("entries from a criterion can't be edited or removed on the item", func(t *testing.T) {
		e := entries(existing)[0]
		text := "other"
		_, err := items.UpdateItemChecklistEntry(ctx, f.teamProject, existing.ID, e.ID, author,
			thunderdome.ItemChecklistEntryPatch{Text: &text})
		assert.ErrorIs(t, err, thunderdome.ErrChecklistEntryFromDefinition)
		assert.ErrorIs(t, items.DeleteItemChecklistEntry(ctx, f.teamProject, existing.ID, e.ID, author),
			thunderdome.ErrChecklistEntryFromDefinition)
	})

	t.Run("a criterion changed or removed does so on open items only", func(t *testing.T) {
		c := criterion(thunderdome.DefinitionDone, "", "temporary")
		require.NoError(t, items.MoveItem(ctx, f.teamProject, finished.ID, author, todo.ID, "", ""))
		require.NoError(t, items.MoveItem(ctx, f.teamProject, finished.ID, author, done.ID, "", ""))
		_, err := items.UpdateDefinitionCriterion(ctx, f.teamProject, c.ID, author, "renamed")
		require.NoError(t, err)
		assert.Contains(t, texts(entries(existing)), "renamed")

		require.NoError(t, items.DeleteDefinitionCriterion(ctx, f.teamProject, c.ID, author))
		assert.NotContains(t, texts(entries(existing)), "renamed")
		assert.ErrorIs(t, items.DeleteDefinitionCriterion(ctx, f.teamProject, c.ID, author),
			thunderdome.ErrDefinitionCriterionNotFound)
	})

	t.Run("a blocking rule refuses a move with criteria unticked, an administrator can override", func(t *testing.T) {
		require.NoError(t, items.SetDefinitionRules(ctx, f.teamProject, []*thunderdome.DefinitionRule{
			{Kind: thunderdome.DefinitionDone, StatusID: done.ID, Mode: thunderdome.DefinitionModeBlock},
		}))
		item := newItem("blocked", task)

		err := items.MoveItem(ctx, f.teamProject, item.ID, author, done.ID, "", "")
		var unmet *thunderdome.DefinitionUnmetError
		require.ErrorAs(t, err, &unmet)
		assert.Equal(t, 2, unmet.Unticked)
		assert.Equal(t, thunderdome.DefinitionModeBlock, unmet.Mode)

		asPerson := thunderdome.WithDefinitionOverride(ctx, thunderdome.DefinitionOverride{Acknowledged: true})
		assert.ErrorIs(t, items.MoveItem(asPerson, f.teamProject, item.ID, author, done.ID, "", ""),
			thunderdome.ErrDefinitionUnmet)

		asAdmin := thunderdome.WithDefinitionOverride(ctx, thunderdome.DefinitionOverride{Acknowledged: true, Admin: true})
		assert.NoError(t, items.MoveItem(asAdmin, f.teamProject, item.ID, author, done.ID, "", ""))

		ticked := newItem("ticked", task)
		tick(ticked)
		assert.NoError(t, items.MoveItem(ctx, f.teamProject, ticked.ID, author, done.ID, "", ""))
	})

	t.Run("a warning is gone past once acknowledged", func(t *testing.T) {
		require.NoError(t, items.SetDefinitionRules(ctx, f.teamProject, []*thunderdome.DefinitionRule{
			{Kind: thunderdome.DefinitionDone, StatusID: done.ID, Mode: thunderdome.DefinitionModeWarn},
		}))
		item := newItem("warned", task)
		assert.ErrorIs(t, items.MoveItem(ctx, f.teamProject, item.ID, author, done.ID, "", ""),
			thunderdome.ErrDefinitionUnmet)
		acknowledged := thunderdome.WithDefinitionOverride(ctx, thunderdome.DefinitionOverride{Acknowledged: true})
		assert.NoError(t, items.MoveItem(acknowledged, f.teamProject, item.ID, author, done.ID, "", ""))
	})

	t.Run("a definition of ready holds items back from a sprint", func(t *testing.T) {
		criterion(thunderdome.DefinitionReady, "", "estimated")
		require.NoError(t, items.SetDefinitionRules(ctx, f.teamProject, []*thunderdome.DefinitionRule{
			{Kind: thunderdome.DefinitionReady, Mode: thunderdome.DefinitionModeBlock},
		}))
		sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "one"})
		require.NoError(t, err)
		item := newItem("planned", task)

		assert.ErrorIs(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{item.ID}, sprint.ID, false, "", ""),
			thunderdome.ErrDefinitionUnmet)

		for _, e := range entries(item) {
			if e.Text != "estimated" {
				continue
			}
			yes := true
			_, err := items.UpdateItemChecklistEntry(ctx, f.teamProject, item.ID, e.ID, author,
				thunderdome.ItemChecklistEntryPatch{Checked: &yes})
			require.NoError(t, err)
		}
		assert.NoError(t, items.SetItemsSprint(ctx, f.teamProject, author, []string{item.ID}, sprint.ID, false, "", ""))
	})

	t.Run("the definition is read back, and a project template carries it", func(t *testing.T) {
		definition, err := items.GetProjectDefinition(ctx, f.teamProject)
		require.NoError(t, err)
		assert.NotEmpty(t, definition.Criteria)
		require.Len(t, definition.Rules, 1)

		assert.ErrorIs(t, items.SetDefinitionRules(ctx, f.teamProject, []*thunderdome.DefinitionRule{
			{Kind: thunderdome.DefinitionDone, StatusID: "00000000-0000-0000-0000-000000000000", Mode: "warn"},
		}), thunderdome.ErrDefinitionInvalid)
	})
}

func texts(entries []*thunderdome.ItemChecklistEntry) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Text)
	}

	return out
}
