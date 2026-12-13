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

func TestPersonMultiSelectAndURLCustomFields(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	ada := insertUser(t, d)
	bob := insertUser(t, d)
	outsider := insertUser(t, d)
	for id, name := range map[string]string{ada: "Ada", bob: "bob"} {
		_, err := d.DB.Exec(`UPDATE thunderdome.users SET name = $2 WHERE id = $1`, id, name)
		require.NoError(t, err)
		insert(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER') RETURNING team_id`,
			f.team, id)
	}

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	task := findLookup(lookups.Types, "task").ID
	field := func(name string, kind thunderdome.CustomFieldType, options ...string) *thunderdome.CustomField {
		created, err := items.CreateOrganizationCustomField(ctx, f.org,
			thunderdome.CustomFieldInput{Name: name, Type: kind, Options: options})
		require.NoError(t, err)
		return created
	}
	owner := field("Owner", thunderdome.CustomFieldPerson)
	areas := field("Areas", thunderdome.CustomFieldMultiSelect, "Web", "API", "Docs")
	spec := field("Spec", thunderdome.CustomFieldURL)

	newItem := func(title string, values map[string]any) *thunderdome.Item {
		item, err := items.CreateItem(ctx, f.teamProject, author,
			thunderdome.ItemInput{Title: title, TypeID: task, CustomFields: values})
		require.NoError(t, err)
		return item
	}
	a := newItem("A", map[string]any{owner.ID: bob, areas.ID: []any{"Docs", "Web"}, spec.ID: "https://example.com/spec"})
	newItem("B", map[string]any{owner.ID: ada, areas.ID: []any{"API"}})
	newItem("C", nil)

	t.Run("a person has to be someone the project can assign", func(t *testing.T) {
		_, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
			Title: "X", TypeID: task, CustomFields: map[string]any{owner.ID: outsider}})
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
	})

	t.Run("several choices are kept in the field's order", func(t *testing.T) {
		got, err := items.GetItem(ctx, f.teamProject, a.ID)
		require.NoError(t, err)
		assert.Equal(t, []any{"Web", "Docs"}, got.CustomFields[areas.ID])
	})

	list := func(t *testing.T, filter thunderdome.ItemFilter) []string {
		t.Helper()
		listed, _, err := items.ListItems(ctx, f.teamProject, filter, 50, 0)
		require.NoError(t, err)
		titles := make([]string, 0, len(listed))
		for _, item := range listed {
			titles = append(titles, item.Title)
		}
		return titles
	}
	byField := func(id string, value string) thunderdome.ItemFilter {
		return thunderdome.ItemFilter{CustomFields: map[string]string{thunderdome.CustomFieldRef(id): value}}
	}

	t.Run("lists filter by person, by one of several choices and by a word of an address", func(t *testing.T) {
		assert.Equal(t, []string{"A"}, list(t, byField(owner.ID, bob)))
		assert.Equal(t, []string{"A"}, list(t, byField(areas.ID, "Docs")))
		assert.Equal(t, []string{"B"}, list(t, byField(areas.ID, "API")))
		assert.Equal(t, []string{"A"}, list(t, byField(spec.ID, "EXAMPLE.com")))
	})

	t.Run("a list sorts by a person's name, but not by several choices", func(t *testing.T) {
		assert.Equal(t, []string{"B", "A", "C"}, list(t, thunderdome.ItemFilter{Sort: thunderdome.CustomFieldRef(owner.ID)}))
		_, _, err := items.ListItems(ctx, f.teamProject,
			thunderdome.ItemFilter{Sort: thunderdome.CustomFieldRef(areas.ID)}, 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
	})

	t.Run("history names the person and each choice, and an export tells names", func(t *testing.T) {
		_, err := items.SetItemCustomFields(ctx, f.teamProject, a.ID, author, map[string]any{owner.ID: ada})
		require.NoError(t, err)
		var to string
		require.NoError(t, d.DB.QueryRow(`SELECT new_value::text FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field = $2 ORDER BY id DESC LIMIT 1`, a.ID, thunderdome.CustomFieldRef(owner.ID)).Scan(&to))
		assert.Contains(t, to, "Ada")
		assert.Contains(t, to, ada)

		exported, err := items.ExportItems(ctx, f.teamProject, []string{a.ID})
		require.NoError(t, err)
		values := map[string]string{}
		for _, field := range exported[0].CustomFields {
			values[field.Name] = field.Value
		}
		assert.Equal(t, "Ada", values["Owner"])
		assert.Equal(t, "Web, Docs", values["Areas"])
		assert.Equal(t, "https://example.com/spec", values["Spec"])
	})
}
