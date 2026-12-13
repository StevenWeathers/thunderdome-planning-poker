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

func TestItemTemplateCustomFields(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	taskType := findLookup(lookups.Types, "task").ID

	area, err := items.CreateOrganizationCustomField(ctx, f.org, thunderdome.CustomFieldInput{
		Name: "Area", Type: thunderdome.CustomFieldSelect, Options: []string{"Backend", "Frontend"},
	})
	require.NoError(t, err)
	points, err := items.CreateOrganizationCustomField(ctx, f.org,
		thunderdome.CustomFieldInput{Name: "Effort", Type: thunderdome.CustomFieldNumber, SortOrder: 1})
	require.NoError(t, err)

	save := func(input thunderdome.ItemTemplateInput) (*thunderdome.ItemTemplate, error) {
		require.NoError(t, input.Normalize())
		return items.CreateItemTemplate(ctx, project, input)
	}

	t.Run("a template presets values, checked against the project's fields", func(t *testing.T) {
		template, err := save(thunderdome.ItemTemplateInput{
			Name: "Backend work", CustomFields: map[string]any{area.ID: "Backend", points.ID: float64(3)},
		})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{area.ID: "Backend", points.ID: float64(3)}, template.CustomFields)

		_, err = save(thunderdome.ItemTemplateInput{Name: "bad choice", CustomFields: map[string]any{area.ID: "Mobile"}})
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateInvalid)
		_, err = save(thunderdome.ItemTemplateInput{
			Name: "unknown field", CustomFields: map[string]any{"11111111-1111-1111-1111-111111111111": "x"},
		})
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateInvalid)
		_, err = save(thunderdome.ItemTemplateInput{
			Name: "asks for an unknown field", IsForm: true, TypeID: taskType,
			FormFields: []string{"cf.11111111-1111-1111-1111-111111111111"},
		})
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateInvalid)
	})

	t.Run("an item made from the template starts with them, unless it is given its own", func(t *testing.T) {
		template, err := save(thunderdome.ItemTemplateInput{
			Name: "Preset", CustomFields: map[string]any{area.ID: "Backend", points.ID: float64(3)},
		})
		require.NoError(t, err)

		item, err := items.CreateItem(ctx, project, author, thunderdome.ItemInput{
			Title: "from template", TypeID: taskType, TemplateID: template.ID,
			CustomFields: map[string]any{area.ID: "Frontend"},
		})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{area.ID: "Frontend", points.ID: float64(3)}, item.CustomFields)
	})

	t.Run("a field taken away, or a choice since removed, leaves the template usable", func(t *testing.T) {
		template, err := save(thunderdome.ItemTemplateInput{
			Name: "Ages", CustomFields: map[string]any{area.ID: "Frontend", points.ID: float64(1)},
		})
		require.NoError(t, err)
		_, err = items.UpdateOrganizationCustomField(ctx, f.org, area.ID, thunderdome.CustomFieldInput{
			Name: "Area", Type: thunderdome.CustomFieldSelect, Options: []string{"Backend"},
		})
		require.NoError(t, err)
		require.NoError(t, items.DeleteOrganizationCustomField(ctx, f.org, points.ID))

		item, err := items.CreateItem(ctx, project, author,
			thunderdome.ItemInput{Title: "still works", TypeID: taskType, TemplateID: template.ID})
		require.NoError(t, err)
		assert.Empty(t, item.CustomFields)
	})
}

func TestItemFormCustomFields(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	sender := insertUser(t, d)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	taskType := findLookup(lookups.Types, "task").ID
	asked, err := items.CreateOrganizationCustomField(ctx, f.org,
		thunderdome.CustomFieldInput{Name: "Customer", Type: thunderdome.CustomFieldText})
	require.NoError(t, err)
	unasked, err := items.CreateOrganizationCustomField(ctx, f.org,
		thunderdome.CustomFieldInput{Name: "Internal", Type: thunderdome.CustomFieldText, SortOrder: 1})
	require.NoError(t, err)

	input := thunderdome.ItemTemplateInput{
		Name: "Ask", TypeID: taskType, IsForm: true, FormFields: []string{thunderdome.CustomFieldRef(asked.ID)},
		CustomFields: map[string]any{unasked.ID: "preset"},
	}
	require.NoError(t, input.Normalize())
	form, err := items.CreateItemTemplate(ctx, project, input)
	require.NoError(t, err)
	assert.Equal(t, []string{thunderdome.CustomFieldRef(asked.ID)}, form.FormFields)

	t.Run("the form's custom fields are filled in by the sender, the others come from the template", func(t *testing.T) {
		item, err := items.SubmitItemForm(ctx, project, form.ID, sender, thunderdome.ItemFormSubmission{
			Title: "Request", CustomFields: map[string]any{asked.ID: "Acme", unasked.ID: "sneaky"},
		})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{asked.ID: "Acme", unasked.ID: "preset"}, item.CustomFields)
	})
}
