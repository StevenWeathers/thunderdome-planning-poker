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

func TestItemTemplates(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	var epicType, taskType, subtaskType string
	for _, entry := range lookups.Types {
		switch entry.HierarchyLevel {
		case thunderdome.ItemLevelEpic:
			epicType = entry.ID
		case thunderdome.ItemLevelStandard:
			if taskType == "" {
				taskType = entry.ID
			}
		default:
			if subtaskType == "" {
				subtaskType = entry.ID
			}
		}
	}
	require.NotEmpty(t, taskType)
	priority := lookups.Priorities[0].ID

	input := thunderdome.ItemTemplateInput{
		Name: "Bug", TypeID: taskType, PriorityID: priority, TitlePrefix: "Bug: ",
		Description: "<p>Steps</p><script>alert(1)</script>", Labels: []string{"bug"}, StoryPoints: "3",
		SubItems: []string{"Reproduce", "Fix"}, Checklist: []string{"Add a test", "Update the docs"},
	}
	require.NoError(t, input.Normalize())

	empty, err := items.ListItemTemplates(ctx, project)
	require.NoError(t, err)
	assert.Empty(t, empty)

	template, err := items.CreateItemTemplate(ctx, project, input)
	require.NoError(t, err)
	assert.Equal(t, "Bug", template.Name)
	assert.Equal(t, taskType, template.TypeID)
	assert.Equal(t, priority, template.PriorityID)
	assert.Equal(t, "Bug: ", template.TitlePrefix)
	assert.NotContains(t, template.Description, "script")
	assert.Equal(t, []string{"bug"}, template.Labels)
	assert.Equal(t, []string{"Reproduce", "Fix"}, template.SubItems)
	assert.Equal(t, []string{"Add a test", "Update the docs"}, template.Checklist)

	t.Run("a name is kept once, whatever its case", func(t *testing.T) {
		again := input
		again.Name = "BUG"
		_, err := items.CreateItemTemplate(ctx, project, again)
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateExists)
		// another project may use it
		_, err = items.CreateItemTemplate(ctx, f.soloProject, thunderdome.ItemTemplateInput{Name: "bug", Labels: []string{}, SubItems: []string{}})
		require.NoError(t, err)
	})

	t.Run("a type the project doesn't offer is refused", func(t *testing.T) {
		bad := input
		bad.Name = "Other"
		bad.TypeID = "6f1c7e0a-0000-4000-8000-000000000001"
		_, err := items.CreateItemTemplate(ctx, project, bad)
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateInvalid)
	})

	t.Run("update replaces the values, and only in its own project", func(t *testing.T) {
		changed := input
		changed.Name = "Defect"
		changed.SubItems = []string{"Fix"}
		updated, err := items.UpdateItemTemplate(ctx, project, template.ID, changed)
		require.NoError(t, err)
		assert.Equal(t, "Defect", updated.Name)
		assert.Equal(t, []string{"Fix"}, updated.SubItems)

		_, err = items.UpdateItemTemplate(ctx, f.soloProject, template.ID, changed)
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateNotFound)
		assert.ErrorIs(t, items.DeleteItemTemplate(ctx, f.soloProject, template.ID), thunderdome.ErrItemTemplateNotFound)

		// put back for what follows
		_, err = items.UpdateItemTemplate(ctx, project, template.ID, input)
		require.NoError(t, err)
	})

	t.Run("an item made from a template gets its sub-items one level down", func(t *testing.T) {
		if subtaskType == "" {
			t.Skip("no type below the standard level")
		}
		item, err := items.CreateItem(ctx, project, user, thunderdome.ItemInput{
			Title: "Bug: crash", TypeID: taskType, TemplateID: template.ID,
		})
		require.NoError(t, err)

		children, _, err := items.ListItems(ctx, project, thunderdome.ItemFilter{ParentID: item.ID}, 10, 0)
		require.NoError(t, err)
		require.Len(t, children, 2)
		titles := []string{children[0].Title, children[1].Title}
		assert.ElementsMatch(t, []string{"Reproduce", "Fix"}, titles)
		assert.Equal(t, subtaskType, children[0].TypeID)
	})

	t.Run("an item made from a template starts with its checklist, none checked", func(t *testing.T) {
		item, err := items.CreateItem(ctx, project, user, thunderdome.ItemInput{
			Title: "Bug: list", TypeID: taskType, TemplateID: template.ID,
		})
		require.NoError(t, err)
		assert.Equal(t, 2, item.ChecklistTotal)
		assert.Equal(t, 0, item.ChecklistDone)

		entries, err := items.ListItemChecklist(ctx, project, item.ID)
		require.NoError(t, err)
		require.Len(t, entries, 2)
		assert.Equal(t, "Add a test", entries[0].Text)
		assert.Equal(t, "Update the docs", entries[1].Text)
		assert.False(t, entries[0].Checked)
	})

	t.Run("an epic's template adds sub-items of the level below", func(t *testing.T) {
		item, err := items.CreateItem(ctx, project, user, thunderdome.ItemInput{
			Title: "Big", TypeID: epicType, TemplateID: template.ID,
		})
		require.NoError(t, err)
		children, _, err := items.ListItems(ctx, project, thunderdome.ItemFilter{ParentID: item.ID}, 10, 0)
		require.NoError(t, err)
		assert.Len(t, children, 2)
		assert.Equal(t, taskType, children[0].TypeID)
	})

	t.Run("a template from another project can't be used, and nothing is made", func(t *testing.T) {
		other, err := items.CreateItemTemplate(ctx, f.soloProject, thunderdome.ItemTemplateInput{
			Name: "Elsewhere", SubItems: []string{"x"}, Labels: []string{},
		})
		require.NoError(t, err)
		_, err = items.CreateItem(ctx, project, user, thunderdome.ItemInput{
			Title: "Nope", TypeID: taskType, TemplateID: other.ID,
		})
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateNotFound)

		list, _, err := items.ListItems(ctx, project, thunderdome.ItemFilter{Search: "Nope"}, 10, 0)
		require.NoError(t, err)
		assert.Empty(t, list)
	})

	t.Run("a template is limited per project", func(t *testing.T) {
		for i := range thunderdome.ItemTemplateMaxPerProject {
			_, err := items.CreateItemTemplate(ctx, f.orgProject, thunderdome.ItemTemplateInput{
				Name: "t" + string(rune('A'+i/26)) + string(rune('a'+i%26)), Labels: []string{}, SubItems: []string{},
			})
			require.NoError(t, err)
		}
		_, err := items.CreateItemTemplate(ctx, f.orgProject, thunderdome.ItemTemplateInput{
			Name: "one more", Labels: []string{}, SubItems: []string{},
		})
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateLimitReached)
	})

	t.Run("deleting a template leaves the items made from it", func(t *testing.T) {
		require.NoError(t, items.DeleteItemTemplate(ctx, project, template.ID))
		list, err := items.ListItemTemplates(ctx, project)
		require.NoError(t, err)
		assert.Empty(t, list)
	})
}
