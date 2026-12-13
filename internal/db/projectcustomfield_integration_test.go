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

func TestProjectCustomFields(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	project := f.orgProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	story := findLookup(lookups.Types, "story").ID
	bug := findLookup(lookups.Types, "bug").ID

	inherited, err := items.CreateOrganizationCustomField(ctx, f.org, thunderdome.CustomFieldInput{
		Name: "Customer", Type: thunderdome.CustomFieldText, SortOrder: 10,
	})
	require.NoError(t, err)
	own, err := items.CreateProjectCustomField(ctx, project, thunderdome.CustomFieldInput{
		Name: "Severity", Type: thunderdome.CustomFieldSelect, Options: []string{"Minor", "Major"}, SortOrder: 5,
		TypeIDs: []string{strings.ToUpper(bug)},
	})
	require.NoError(t, err)

	newItem := func(typeID string, values map[string]any) (*thunderdome.Item, error) {
		return items.CreateItem(ctx, project, author,
			thunderdome.ItemInput{Title: "Item", TypeID: typeID, CustomFields: values})
	}

	t.Run("a project has its own fields besides those it inherits, in order", func(t *testing.T) {
		fields, err := items.GetProjectCustomFields(ctx, project)
		require.NoError(t, err)
		require.Len(t, fields, 2)
		assert.Equal(t, own.ID, fields[0].ID)
		assert.Equal(t, project, fields[0].ProjectID)
		assert.Equal(t, []string{bug}, fields[0].TypeIDs)
		assert.Equal(t, inherited.ID, fields[1].ID)
		assert.Empty(t, fields[1].ProjectID)
		assert.Equal(t, []string{}, fields[1].TypeIDs)

		mine, err := items.ListProjectCustomFields(ctx, project)
		require.NoError(t, err)
		require.Len(t, mine, 1)

		// another project of the organization doesn't have it
		others, err := items.GetProjectCustomFields(ctx, f.deptProject)
		require.NoError(t, err)
		require.Len(t, others, 1)
		assert.Equal(t, inherited.ID, others[0].ID)
	})

	t.Run("the name can't be one the project already has, or a type its scope doesn't offer", func(t *testing.T) {
		_, err := items.CreateProjectCustomField(ctx, project,
			thunderdome.CustomFieldInput{Name: "customer", Type: thunderdome.CustomFieldNumber})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldExists)
		_, err = items.CreateProjectCustomField(ctx, project,
			thunderdome.CustomFieldInput{Name: "SEVERITY", Type: thunderdome.CustomFieldNumber})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldExists)
		_, err = items.CreateProjectCustomField(ctx, project, thunderdome.CustomFieldInput{
			Name: "Typed", Type: thunderdome.CustomFieldNumber, TypeIDs: []string{"11111111-1111-1111-1111-111111111111"},
		})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
		_, err = items.UpdateProjectCustomField(ctx, project, own.ID, thunderdome.CustomFieldInput{
			Name: "Customer", Options: []string{"Minor"},
		})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldExists)
	})

	t.Run("only items of its types take the field", func(t *testing.T) {
		item, err := newItem(bug, map[string]any{own.ID: "Major", inherited.ID: "Acme"})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{own.ID: "Major", inherited.ID: "Acme"}, item.CustomFields)

		_, err = newItem(story, map[string]any{own.ID: "Major"})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)

		storyItem, err := newItem(story, nil)
		require.NoError(t, err)
		_, err = items.SetItemCustomFields(ctx, project, storyItem.ID, author, map[string]any{own.ID: "Minor"})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
		_, err = items.SetItemCustomFields(ctx, project, storyItem.ID, author, map[string]any{inherited.ID: "Acme"})
		require.NoError(t, err)
	})

	t.Run("a bulk change leaves the field to the items that have it", func(t *testing.T) {
		bugItem, err := newItem(bug, nil)
		require.NoError(t, err)
		storyItem, err := newItem(story, nil)
		require.NoError(t, err)

		require.NoError(t, items.ChangeItems(ctx, project, []string{bugItem.ID, storyItem.ID}, thunderdome.ItemBulkChange{
			ActorID: author, CustomFields: map[string]any{own.ID: "Minor", inherited.ID: "Initech"},
		}))
		got, err := items.GetItem(ctx, project, bugItem.ID)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{own.ID: "Minor", inherited.ID: "Initech"}, got.CustomFields)
		got, err = items.GetItem(ctx, project, storyItem.ID)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{inherited.ID: "Initech"}, got.CustomFields)
	})

	t.Run("a workflow can require the project's field, only of items that have it", func(t *testing.T) {
		done := findLookup(lookups.Statuses, "done").ID
		workflow := thunderdome.ItemWorkflow{TypeID: story, Requirements: []*thunderdome.ItemWorkflowRequirement{
			{StatusID: done, Fields: []string{thunderdome.CustomFieldRef(own.ID)}},
		}}
		require.NoError(t, workflow.Normalize())
		// the organization's scope can't name a field of a project
		assert.ErrorIs(t, items.SetItemWorkflow(ctx, thunderdome.ItemScope{OrganizationID: f.org}, workflow),
			thunderdome.ErrItemWorkflowInvalid)
		require.NoError(t, items.SetItemWorkflow(ctx, thunderdome.ItemScope{ProjectID: project}, workflow))

		// stories don't have the field, so there is nothing to fill in
		_, err := items.CreateItem(ctx, project, author,
			thunderdome.ItemInput{Title: "Story", TypeID: story, StatusID: done})
		require.NoError(t, err)

		bugWorkflow := thunderdome.ItemWorkflow{TypeID: bug, Requirements: []*thunderdome.ItemWorkflowRequirement{
			{StatusID: done, Fields: []string{thunderdome.CustomFieldRef(own.ID)}},
		}}
		require.NoError(t, bugWorkflow.Normalize())
		require.NoError(t, items.SetItemWorkflow(ctx, thunderdome.ItemScope{ProjectID: project}, bugWorkflow))
		_, err = items.CreateItem(ctx, project, author, thunderdome.ItemInput{Title: "Bug", TypeID: bug, StatusID: done})
		assert.ErrorIs(t, err, thunderdome.ErrItemFieldsRequired)
	})

	t.Run("fields are changed and removed, and go with the project", func(t *testing.T) {
		updated, err := items.UpdateProjectCustomField(ctx, project, own.ID, thunderdome.CustomFieldInput{
			Name: "Impact", Options: []string{"Minor", "Major", "Critical"}, SortOrder: 1,
		})
		require.NoError(t, err)
		assert.Equal(t, "Impact", updated.Name)
		assert.Equal(t, []string{}, updated.TypeIDs, "no types means all of them")

		_, err = items.UpdateProjectCustomField(ctx, f.deptProject, own.ID, thunderdome.CustomFieldInput{Name: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldNotFound, "another project's field")
		assert.ErrorIs(t, items.DeleteProjectCustomField(ctx, f.deptProject, own.ID), thunderdome.ErrCustomFieldNotFound)

		require.NoError(t, items.DeleteProjectCustomField(ctx, project, own.ID))
		fields, err := items.GetProjectCustomFields(ctx, project)
		require.NoError(t, err)
		require.Len(t, fields, 1)

		kept, err := items.CreateProjectCustomField(ctx, project,
			thunderdome.CustomFieldInput{Name: "Gone with the project", Type: thunderdome.CustomFieldCheckbox})
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.project WHERE id = $1`, project)
		require.NoError(t, err)
		var left int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.item_custom_field WHERE id = $1`, kept.ID).Scan(&left))
		assert.Zero(t, left)
	})
}
