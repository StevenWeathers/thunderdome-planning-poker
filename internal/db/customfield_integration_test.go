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

	t.Run("changes to values are in the item's history", func(t *testing.T) {
		item := newItem(f.teamProject, "has history")
		_, err := items.SetItemCustomFields(ctx, f.teamProject, item.ID, author,
			map[string]any{customer.ID: "Acme", risk.ID: "High"})
		require.NoError(t, err)
		// the same value again, and clearing one that was never set, change nothing
		_, err = items.SetItemCustomFields(ctx, f.teamProject, item.ID, author,
			map[string]any{customer.ID: "Acme", risk.ID: "Low"})
		require.NoError(t, err)

		entries, _, err := items.ListItemHistory(ctx, f.teamProject, item.ID, 100, 0)
		require.NoError(t, err)
		type change struct{ from, to string }
		got := map[string][]change{}
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Field, thunderdome.CustomFieldRefPrefix) {
				continue
			}
			c := change{}
			if len(entry.From) > 0 {
				c.from = entry.From[0].Name
			}
			if len(entry.To) > 0 {
				c.to = entry.To[0].Name
			}
			got[entry.Field] = append(got[entry.Field], c)
		}
		assert.Equal(t, []change{{"", "Acme"}}, got[thunderdome.CustomFieldRef(customer.ID)])
		// newest first
		assert.Equal(t, []change{{"High", "Low"}, {"", "High"}}, got[thunderdome.CustomFieldRef(risk.ID)])
	})

	t.Run("a new item is given values, without a history of changes, and an export has them", func(t *testing.T) {
		item, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
			Title: "born with values", TypeID: findLookup(lookups.Types, "task").ID,
			CustomFields: map[string]any{customer.ID: " Globex ", risk.ID: "Low"},
		})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{customer.ID: "Globex", risk.ID: "Low"}, item.CustomFields)

		entries, _, err := items.ListItemHistory(ctx, f.teamProject, item.ID, 100, 0)
		require.NoError(t, err)
		for _, entry := range entries {
			assert.False(t, strings.HasPrefix(entry.Field, thunderdome.CustomFieldRefPrefix), entry.Field)
		}

		_, err = items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
			Title: "bad value", TypeID: findLookup(lookups.Types, "task").ID,
			CustomFields: map[string]any{risk.ID: "Nope"},
		})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)

		exported, err := items.ExportItems(ctx, f.teamProject, []string{item.ID})
		require.NoError(t, err)
		require.Len(t, exported, 1)
		assert.Equal(t, []thunderdome.ExportedCustomField{
			{Name: "Customer", Type: thunderdome.CustomFieldText, Value: "Globex"},
			{Name: "Risk", Type: thunderdome.CustomFieldSelect, Value: "Low"},
		}, exported[0].CustomFields)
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
		for i := range thunderdome.CustomFieldsMaxPerOwner {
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

		values, err := items.SetItemCustomFields(ctx, f.teamProject, item.ID, author,
			map[string]any{customer.ID: " Acme ", risk.ID: "High"})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{customer.ID: "Acme", risk.ID: "High"}, values)

		// fields left out are kept, and null clears
		values, err = items.SetItemCustomFields(ctx, f.teamProject, item.ID, author, map[string]any{risk.ID: nil})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{customer.ID: "Acme"}, values)

		got, err = items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{customer.ID: "Acme"}, got.CustomFields)
	})

	t.Run("a value must suit a field the project has", func(t *testing.T) {
		item := newItem(f.teamProject, "refuses values")
		_, err := items.SetItemCustomFields(ctx, f.teamProject, item.ID, author, map[string]any{risk.ID: "Medium"})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
		_, err = items.SetItemCustomFields(ctx, f.teamProject, item.ID, author,
			map[string]any{"11111111-1111-4111-8111-111111111111": "x"})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)

		solo := newItem(f.soloProject, "no fields")
		_, err = items.SetItemCustomFields(ctx, f.soloProject, solo.ID, author, map[string]any{customer.ID: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
		_, err = items.SetItemCustomFields(ctx, f.teamProject, solo.ID, author, map[string]any{customer.ID: "x"})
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
		_, err := items.SetItemCustomFields(ctx, f.teamProject, item.ID, author, map[string]any{customer.ID: "Acme"})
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

// A team that isn't in an organization defines the fields of its projects, a team of an organization uses the
// organization's
func TestTeamCustomFields(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	limited := &workitem.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), SubscriptionsEnabled: true,
	}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.soloProject)
	require.NoError(t, err)
	task := findLookup(lookups.Types, "task").ID

	customer, err := items.CreateTeamCustomField(ctx, f.soloTeam,
		thunderdome.CustomFieldInput{Name: " Customer ", Type: thunderdome.CustomFieldText})
	require.NoError(t, err)

	t.Run("the team lists its fields, and its projects have them", func(t *testing.T) {
		listed, err := items.ListTeamCustomFields(ctx, f.soloTeam)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Equal(t, "Customer", listed[0].Name)

		fields, err := items.GetProjectCustomFields(ctx, f.soloProject)
		require.NoError(t, err)
		require.Len(t, fields, 1)
		assert.Equal(t, customer.ID, fields[0].ID)
	})

	t.Run("a value is kept on an item of the team's project", func(t *testing.T) {
		item, err := items.CreateItem(ctx, f.soloProject, author, thunderdome.ItemInput{Title: "t", TypeID: task})
		require.NoError(t, err)
		held, err := items.SetItemCustomFields(ctx, f.soloProject, item.ID, author, map[string]any{customer.ID: "Acme"})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{customer.ID: "Acme"}, held)
	})

	t.Run("organization projects don't see the team's fields, nor do other teams", func(t *testing.T) {
		fields, err := items.GetProjectCustomFields(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Empty(t, fields)
		other, err := items.ListTeamCustomFields(ctx, f.team)
		require.NoError(t, err)
		assert.Empty(t, other)
	})

	t.Run("a team of an organization can't define its own", func(t *testing.T) {
		_, err := items.CreateTeamCustomField(ctx, f.team,
			thunderdome.CustomFieldInput{Name: "Nope", Type: thunderdome.CustomFieldText})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldTeamInOrganization)
	})

	t.Run("names are unique within the team, but may match the organization's", func(t *testing.T) {
		_, err := items.CreateTeamCustomField(ctx, f.soloTeam,
			thunderdome.CustomFieldInput{Name: "customer", Type: thunderdome.CustomFieldNumber})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldExists)
		_, err = items.CreateOrganizationCustomField(ctx, f.org,
			thunderdome.CustomFieldInput{Name: "Customer", Type: thunderdome.CustomFieldText})
		assert.NoError(t, err)
	})

	t.Run("a team has a limited number", func(t *testing.T) {
		crowded := insert(`INSERT INTO thunderdome.team (name) VALUES ('crowded') RETURNING id`)
		for i := range thunderdome.CustomFieldsMaxPerOwner {
			_, err := items.CreateTeamCustomField(ctx, crowded, thunderdome.CustomFieldInput{
				Name: "Field " + string(rune('A'+i/26)) + string(rune('a'+i%26)), Type: thunderdome.CustomFieldText,
			})
			require.NoError(t, err)
		}
		_, err := items.CreateTeamCustomField(ctx, crowded,
			thunderdome.CustomFieldInput{Name: "One more", Type: thunderdome.CustomFieldText})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldLimitReached)
	})

	t.Run("a field's name changes but not its type, and another team's can't be touched", func(t *testing.T) {
		updated, err := items.UpdateTeamCustomField(ctx, f.soloTeam, customer.ID,
			thunderdome.CustomFieldInput{Name: "Client", Type: thunderdome.CustomFieldNumber})
		require.NoError(t, err)
		assert.Equal(t, "Client", updated.Name)
		assert.Equal(t, thunderdome.CustomFieldText, updated.Type)

		_, err = items.UpdateTeamCustomField(ctx, f.team, customer.ID,
			thunderdome.CustomFieldInput{Name: "Hijack", Type: thunderdome.CustomFieldText})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldNotFound)
		assert.ErrorIs(t, items.DeleteTeamCustomField(ctx, f.team, customer.ID), thunderdome.ErrCustomFieldNotFound)
	})

	t.Run("without a subscription, where one is required, the project has no fields", func(t *testing.T) {
		fields, err := limited.GetProjectCustomFields(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Empty(t, fields)

		insert(`INSERT INTO thunderdome.subscription (user_id, team_id, customer_id, subscription_id, expires, type)
			VALUES ($1, $2, 'c', 's2', NOW() + INTERVAL '1 day', 'team') RETURNING id`, author, f.soloTeam)
		fields, err = limited.GetProjectCustomFields(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Len(t, fields, 1)
	})

	t.Run("a deleted field leaves the values held, and deleting the team deletes its fields", func(t *testing.T) {
		require.NoError(t, items.DeleteTeamCustomField(ctx, f.soloTeam, customer.ID))
		fields, err := items.GetProjectCustomFields(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Empty(t, fields)

		gone := insert(`INSERT INTO thunderdome.team (name) VALUES ('gone') RETURNING id`)
		_, err = items.CreateTeamCustomField(ctx, gone, thunderdome.CustomFieldInput{Name: "A", Type: thunderdome.CustomFieldText})
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.team WHERE id = $1`, gone)
		require.NoError(t, err)
		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.item_custom_field WHERE team_id = $1`, gone).Scan(&count))
		assert.Zero(t, count)
	})
}
