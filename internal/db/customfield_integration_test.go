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

func TestItemCustomFields(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	limited := &workitem.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), SubscriptionsEnabled: true,
	}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	newItem := func(projectID string, title string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, projectID, author,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		return item
	}

	customer, err := items.CreateOrganizationCustomField(ctx, f.org,
		thunderdome.CustomFieldInput{Name: " Customer ", Type: thunderdome.CustomFieldText})
	require.NoError(t, err)
	risk, err := items.CreateOrganizationCustomField(ctx, f.org, thunderdome.CustomFieldInput{
		Name: "Risk", Type: thunderdome.CustomFieldSelect, Options: []string{"Low", "High"}, SortOrder: 5,
	})
	require.NoError(t, err)

	t.Run("fields are listed in order, with their choices", func(t *testing.T) {
		fields, err := items.ListOrganizationCustomFields(ctx, f.org)
		require.NoError(t, err)
		require.Len(t, fields, 2)
		assert.Equal(t, "Customer", fields[0].Name)
		assert.Equal(t, []string{}, fields[0].Options)
		assert.Equal(t, []string{"Low", "High"}, fields[1].Options)
	})

	t.Run("a name is taken whatever its case, and a field is refused when invalid", func(t *testing.T) {
		_, err := items.CreateOrganizationCustomField(ctx, f.org,
			thunderdome.CustomFieldInput{Name: "CUSTOMER", Type: thunderdome.CustomFieldNumber})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldExists)
		_, err = items.CreateOrganizationCustomField(ctx, f.org,
			thunderdome.CustomFieldInput{Name: "Pick", Type: thunderdome.CustomFieldSelect})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
	})

	t.Run("an organization has a limited number", func(t *testing.T) {
		other := insert(`INSERT INTO thunderdome.organization (name) VALUES ('crowded') RETURNING id`)
		for i := range thunderdome.CustomFieldsMaxPerOrganization {
			_, err := items.CreateOrganizationCustomField(ctx, other, thunderdome.CustomFieldInput{
				Name: "Field " + string(rune('A'+i/26)) + string(rune('a'+i%26)), Type: thunderdome.CustomFieldText,
			})
			require.NoError(t, err)
		}
		_, err := items.CreateOrganizationCustomField(ctx, other,
			thunderdome.CustomFieldInput{Name: "One more", Type: thunderdome.CustomFieldText})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldLimitReached)
	})

	t.Run("projects of the organization, below it too, have its fields, others none", func(t *testing.T) {
		for _, project := range []string{f.orgProject, f.deptProject, f.teamProject} {
			fields, err := items.GetProjectCustomFields(ctx, project)
			require.NoError(t, err)
			assert.Len(t, fields, 2)
		}
		fields, err := items.GetProjectCustomFields(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Empty(t, fields)
	})

	t.Run("values are set, kept, changed and cleared", func(t *testing.T) {
		item := newItem(f.teamProject, "has values")
		got, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{}, got.CustomFields)

		values, err := items.SetItemCustomFields(ctx, f.teamProject, item.ID,
			map[string]any{customer.ID: " Acme ", risk.ID: "High"})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{customer.ID: "Acme", risk.ID: "High"}, values)

		// fields left out are kept, and null clears
		values, err = items.SetItemCustomFields(ctx, f.teamProject, item.ID, map[string]any{risk.ID: nil})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{customer.ID: "Acme"}, values)

		got, err = items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{customer.ID: "Acme"}, got.CustomFields)
	})

	t.Run("a value must suit a field the project has", func(t *testing.T) {
		item := newItem(f.teamProject, "refuses values")
		_, err := items.SetItemCustomFields(ctx, f.teamProject, item.ID, map[string]any{risk.ID: "Medium"})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
		_, err = items.SetItemCustomFields(ctx, f.teamProject, item.ID,
			map[string]any{"11111111-1111-4111-8111-111111111111": "x"})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)

		solo := newItem(f.soloProject, "no fields")
		_, err = items.SetItemCustomFields(ctx, f.soloProject, solo.ID, map[string]any{customer.ID: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
		_, err = items.SetItemCustomFields(ctx, f.teamProject, solo.ID, map[string]any{customer.ID: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
	})

	t.Run("a field's type stays, its name and choices change", func(t *testing.T) {
		updated, err := items.UpdateOrganizationCustomField(ctx, f.org, risk.ID, thunderdome.CustomFieldInput{
			Name: "Exposure", Type: thunderdome.CustomFieldNumber, Options: []string{"None", "Some"}, SortOrder: 1,
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.CustomFieldSelect, updated.Type)
		assert.Equal(t, "Exposure", updated.Name)
		assert.Equal(t, []string{"None", "Some"}, updated.Options)

		_, err = items.UpdateOrganizationCustomField(ctx, f.org, risk.ID, thunderdome.CustomFieldInput{Name: "Customer", Options: []string{"a"}})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldExists)
		_, err = items.UpdateOrganizationCustomField(ctx, f.soloTeam, risk.ID,
			thunderdome.CustomFieldInput{Name: "x", Options: []string{"a"}})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldNotFound)
	})

	t.Run("a deleted field is no longer shown on items", func(t *testing.T) {
		item := newItem(f.teamProject, "loses a field")
		_, err := items.SetItemCustomFields(ctx, f.teamProject, item.ID, map[string]any{customer.ID: "Acme"})
		require.NoError(t, err)

		require.NoError(t, items.DeleteOrganizationCustomField(ctx, f.org, customer.ID))
		assert.ErrorIs(t, items.DeleteOrganizationCustomField(ctx, f.org, customer.ID), thunderdome.ErrCustomFieldNotFound)

		fields, err := items.GetProjectCustomFields(ctx, f.teamProject)
		require.NoError(t, err)
		require.Len(t, fields, 1)
		assert.Equal(t, risk.ID, fields[0].ID)
	})

	t.Run("without a subscription, where one is required, a project has no fields until it subscribes", func(t *testing.T) {
		fields, err := limited.GetProjectCustomFields(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Empty(t, fields)

		insert(`INSERT INTO thunderdome.subscription (user_id, organization_id, customer_id, subscription_id, expires, type)
			VALUES ($1, $2, 'c', 's', NOW() + INTERVAL '1 day', 'organization') RETURNING id`, author, f.org)
		fields, err = limited.GetProjectCustomFields(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Len(t, fields, 1)
	})
}
