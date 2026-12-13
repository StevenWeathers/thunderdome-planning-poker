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

func TestItemWorkflowCustomFields(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	story := findLookup(lookups.Types, "story").ID
	todo := findLookup(lookups.Statuses, "to-do").ID
	done := findLookup(lookups.Statuses, "done").ID

	area, err := items.CreateOrganizationCustomField(ctx, f.org, thunderdome.CustomFieldInput{
		Name: "Area", Type: thunderdome.CustomFieldSelect, Options: []string{"Backend", "Frontend"},
	})
	require.NoError(t, err)
	urgent, err := items.CreateOrganizationCustomField(ctx, f.org,
		thunderdome.CustomFieldInput{Name: "Urgent", Type: thunderdome.CustomFieldCheckbox, SortOrder: 1})
	require.NoError(t, err)

	save := func(w thunderdome.ItemWorkflow) error {
		require.NoError(t, w.Normalize())
		return items.SetItemWorkflow(ctx, thunderdome.ItemScope{OrganizationID: f.org}, w)
	}
	create := func(statusID string, values map[string]any, templateID string) (*thunderdome.Item, error) {
		in := thunderdome.ItemInput{
			Title: "Item", TypeID: story, StatusID: statusID, ActorID: user, CustomFields: values, TemplateID: templateID,
		}
		require.NoError(t, in.Normalize())
		return items.CreateItem(ctx, f.teamProject, user, in)
	}
	areaRef, urgentRef := thunderdome.CustomFieldRef(area.ID), thunderdome.CustomFieldRef(urgent.ID)

	t.Run("a workflow can only require fields its scope has", func(t *testing.T) {
		err := save(thunderdome.ItemWorkflow{TypeID: story, Requirements: []*thunderdome.ItemWorkflowRequirement{
			{StatusID: done, Fields: []string{"cf.11111111-1111-1111-1111-111111111111"}},
		}})
		assert.ErrorIs(t, err, thunderdome.ErrItemWorkflowInvalid)
	})

	require.NoError(t, save(thunderdome.ItemWorkflow{TypeID: story, Requirements: []*thunderdome.ItemWorkflowRequirement{
		{StatusID: done, Fields: []string{"description", areaRef, urgentRef}},
	}}))

	t.Run("entering a status needs the custom field, an unchecked box not counting", func(t *testing.T) {
		_, err := create(done, nil, "")
		var required *thunderdome.ItemFieldsRequiredError
		require.ErrorAs(t, err, &required)
		assert.Equal(t, "description", required.Fields[0])
		assert.ElementsMatch(t, []string{areaRef, urgentRef}, required.Fields[1:])

		_, err = create(done, map[string]any{area.ID: "Backend", urgent.ID: false}, "")
		require.ErrorAs(t, err, &required)
		assert.Equal(t, []string{"description", urgentRef}, required.Fields)

		_, err = create(done, map[string]any{area.ID: "Backend", urgent.ID: true}, "")
		require.ErrorAs(t, err, &required)
		assert.Equal(t, []string{"description"}, required.Fields)
	})

	t.Run("a move is allowed once the item holds the values", func(t *testing.T) {
		item, err := create(todo, nil, "")
		require.NoError(t, err)

		err = items.MoveItem(ctx, f.teamProject, item.ID, user, done, "", "")
		require.ErrorIs(t, err, thunderdome.ErrItemFieldsRequired)

		_, err = items.SetItemCustomFields(ctx, f.teamProject, item.ID, user,
			map[string]any{area.ID: "Frontend", urgent.ID: true})
		require.NoError(t, err)
		// the description is the one still missing
		err = items.MoveItem(ctx, f.teamProject, item.ID, user, done, "", "")
		var required *thunderdome.ItemFieldsRequiredError
		require.ErrorAs(t, err, &required)
		assert.Equal(t, []string{"description"}, required.Fields)

		description := "<p>Done</p>"
		_, err = items.PatchItem(ctx, f.teamProject, item.ID,
			thunderdome.ItemPatch{StatusID: &done, Description: &description, ActorID: user})
		require.NoError(t, err)
	})

	t.Run("a full save can't stand in for the values", func(t *testing.T) {
		item, err := create(todo, nil, "")
		require.NoError(t, err)

		in := thunderdome.ItemInput{
			Title: "Item", TypeID: story, StatusID: done, Description: "<p>x</p>", ActorID: user,
			CustomFields: map[string]any{area.ID: "Backend", urgent.ID: true},
		}
		require.NoError(t, in.Normalize())
		_, err = items.UpdateItem(ctx, f.teamProject, item.ID, in)
		assert.ErrorIs(t, err, thunderdome.ErrItemFieldsRequired)
	})

	t.Run("a bulk change can give the values with the status", func(t *testing.T) {
		item, err := create(todo, nil, "")
		require.NoError(t, err)

		err = items.ChangeItems(ctx, f.teamProject, []string{item.ID}, thunderdome.ItemBulkChange{
			StatusID: &done, ActorID: user, CustomFields: map[string]any{area.ID: "Backend", urgent.ID: true},
		})
		require.ErrorIs(t, err, thunderdome.ErrItemFieldsRequired, "the description is still missing")
	})

	t.Run("values a template presets count", func(t *testing.T) {
		in := thunderdome.ItemTemplateInput{
			Name: "Finished", Description: "<p>Preset</p>",
			CustomFields: map[string]any{area.ID: "Backend", urgent.ID: true},
		}
		require.NoError(t, in.Normalize())
		template, err := items.CreateItemTemplate(ctx, f.teamProject, in)
		require.NoError(t, err)

		in2 := thunderdome.ItemInput{
			Title: "Item", TypeID: story, StatusID: done, ActorID: user, Description: "<p>x</p>", TemplateID: template.ID,
		}
		require.NoError(t, in2.Normalize())
		_, err = items.CreateItem(ctx, f.teamProject, user, in2)
		require.NoError(t, err)
	})

	t.Run("a field since deleted is no longer required", func(t *testing.T) {
		require.NoError(t, items.DeleteOrganizationCustomField(ctx, f.org, urgent.ID))
		require.NoError(t, items.DeleteOrganizationCustomField(ctx, f.org, area.ID))

		item, err := create(todo, nil, "")
		require.NoError(t, err)
		description := "<p>Done</p>"
		_, err = items.PatchItem(ctx, f.teamProject, item.ID,
			thunderdome.ItemPatch{StatusID: &done, Description: &description, ActorID: user})
		require.NoError(t, err)
	})
}
