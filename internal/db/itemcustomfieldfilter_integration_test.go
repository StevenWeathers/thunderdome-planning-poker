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

func TestListItemsByCustomFields(t *testing.T) {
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
	field := func(name string, kind thunderdome.CustomFieldType, options ...string) *thunderdome.CustomField {
		created, err := items.CreateOrganizationCustomField(ctx, f.org,
			thunderdome.CustomFieldInput{Name: name, Type: kind, Options: options})
		require.NoError(t, err)
		return created
	}
	customer := field("Customer", thunderdome.CustomFieldText)
	risk := field("Risk", thunderdome.CustomFieldSelect, "Low", "Medium", "High")
	cost := field("Cost", thunderdome.CustomFieldNumber)
	due := field("Due", thunderdome.CustomFieldDate)
	signed := field("Signed", thunderdome.CustomFieldCheckbox)

	newItem := func(title string, values map[string]any) {
		item, err := items.CreateItem(ctx, f.teamProject, author,
			thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID})
		require.NoError(t, err)
		if values != nil {
			_, err = items.SetItemCustomFields(ctx, f.teamProject, item.ID, author, values)
			require.NoError(t, err)
		}
	}
	newItem("A", map[string]any{customer.ID: "Acme Corp", risk.ID: "High", cost.ID: 9.0, due.ID: "2027-03-01", signed.ID: true})
	newItem("B", map[string]any{customer.ID: "Globex", risk.ID: "Low", cost.ID: 100.0, due.ID: "2027-01-15"})
	newItem("C", map[string]any{customer.ID: "acme labs", risk.ID: "Medium", cost.ID: 25.5, due.ID: "2027-02-10", signed.ID: true})
	newItem("D", nil)

	list := func(t *testing.T, filter thunderdome.ItemFilter) []string {
		t.Helper()
		listed, count, err := items.ListItems(ctx, f.teamProject, filter, 50, 0)
		require.NoError(t, err)
		assert.Equal(t, len(listed), count)
		titles := make([]string, 0, len(listed))
		for _, item := range listed {
			titles = append(titles, item.Title)
		}
		return titles
	}
	byField := func(id string, value string) thunderdome.ItemFilter {
		return thunderdome.ItemFilter{CustomFields: map[string]string{thunderdome.CustomFieldRef(id): value}}
	}

	t.Run("text matches a word whatever its case", func(t *testing.T) {
		assert.ElementsMatch(t, []string{"A", "C"}, list(t, byField(customer.ID, "ACME")))
		assert.Equal(t, []string{"B"}, list(t, byField(customer.ID, "globex")))
	})

	t.Run("a text with wildcards matches only itself", func(t *testing.T) {
		assert.Empty(t, list(t, byField(customer.ID, "%")))
	})

	t.Run("a choice is matched exactly", func(t *testing.T) {
		assert.Equal(t, []string{"A"}, list(t, byField(risk.ID, "High")))
	})

	t.Run("a number is matched exactly and by range, as a number", func(t *testing.T) {
		assert.Equal(t, []string{"C"}, list(t, byField(cost.ID, "25.5")))
		assert.ElementsMatch(t, []string{"A", "C"}, list(t, byField(cost.ID, "..30")))
		assert.Equal(t, []string{"B"}, list(t, byField(cost.ID, "50..")))
		assert.ElementsMatch(t, []string{"A", "C"}, list(t, byField(cost.ID, "9..30")))
	})

	t.Run("a date is matched exactly and by range", func(t *testing.T) {
		assert.Equal(t, []string{"B"}, list(t, byField(due.ID, "2027-01-15")))
		assert.ElementsMatch(t, []string{"C", "A"}, list(t, byField(due.ID, "2027-02-01..")))
		assert.Equal(t, []string{"B"}, list(t, byField(due.ID, "..2027-01-31")))
	})

	t.Run("a checkbox that is off includes items that never had it", func(t *testing.T) {
		assert.ElementsMatch(t, []string{"A", "C"}, list(t, byField(signed.ID, "true")))
		assert.ElementsMatch(t, []string{"B", "D"}, list(t, byField(signed.ID, "false")))
	})

	t.Run("filters narrow each other", func(t *testing.T) {
		filter := byField(customer.ID, "acme")
		filter.CustomFields[thunderdome.CustomFieldRef(signed.ID)] = "true"
		filter.CustomFields[thunderdome.CustomFieldRef(risk.ID)] = "Medium"
		assert.Equal(t, []string{"C"}, list(t, filter))
	})

	t.Run("they work with the built in filters and the count", func(t *testing.T) {
		filter := byField(signed.ID, "true")
		filter.TypeID = findLookup(lookups.Types, "task").ID
		assert.ElementsMatch(t, []string{"A", "C"}, list(t, filter))
		filter.TypeID = findLookup(lookups.Types, "epic").ID
		assert.Empty(t, list(t, filter))
	})

	t.Run("a number sorts as a number, with empty values last either way", func(t *testing.T) {
		asc := thunderdome.ItemFilter{Sort: thunderdome.CustomFieldRef(cost.ID)}
		assert.Equal(t, []string{"A", "C", "B", "D"}, list(t, asc))
		desc := asc
		desc.Descending = true
		assert.Equal(t, []string{"B", "C", "A", "D"}, list(t, desc))
	})

	t.Run("a date sorts by day, and a choice as its choices are listed", func(t *testing.T) {
		assert.Equal(t, []string{"B", "C", "A", "D"}, list(t, thunderdome.ItemFilter{Sort: thunderdome.CustomFieldRef(due.ID)}))
		assert.Equal(t, []string{"B", "C", "A", "D"}, list(t, thunderdome.ItemFilter{Sort: thunderdome.CustomFieldRef(risk.ID)}))
	})

	t.Run("text sorts ignoring case", func(t *testing.T) {
		assert.Equal(t, []string{"A", "C", "B", "D"},
			list(t, thunderdome.ItemFilter{Sort: thunderdome.CustomFieldRef(customer.ID)}))
	})

	t.Run("choices and checkboxes group, first by group then by the sort", func(t *testing.T) {
		assert.Equal(t, []string{"B", "C", "A", "D"},
			list(t, thunderdome.ItemFilter{GroupBy: thunderdome.CustomFieldRef(risk.ID)}))
		grouped := thunderdome.ItemFilter{GroupBy: thunderdome.CustomFieldRef(signed.ID), Sort: "title", Descending: true}
		assert.Equal(t, []string{"D", "B", "C", "A"}, list(t, grouped))
	})

	t.Run("text, number and date fields don't group", func(t *testing.T) {
		_, _, err := items.ListItems(ctx, f.teamProject,
			thunderdome.ItemFilter{GroupBy: thunderdome.CustomFieldRef(cost.ID)}, 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
	})

	t.Run("a field the project doesn't have, or a value that doesn't suit it, is refused", func(t *testing.T) {
		_, _, err := items.ListItems(ctx, f.teamProject, byField("00000000-0000-0000-0000-000000000000", "x"), 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
		_, _, err = items.ListItems(ctx, f.teamProject, byField(risk.ID, "Extreme"), 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
		_, _, err = items.ListItems(ctx, f.teamProject, byField(cost.ID, "lots"), 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
		_, _, err = items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{Sort: thunderdome.CustomFieldRef("nope")}, 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
	})

	t.Run("without a subscription the project has no fields to filter by", func(t *testing.T) {
		_, _, err := limited.ListItems(ctx, f.teamProject, byField(customer.ID, "acme"), 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
	})

	t.Run("there is a limit to the fields a list is filtered by", func(t *testing.T) {
		filter := thunderdome.ItemFilter{CustomFields: map[string]string{}}
		for i := 0; i <= thunderdome.CustomFieldFilterMax; i++ {
			filter.CustomFields[thunderdome.CustomFieldRef(customer.ID)+string(rune('a'+i))] = "x"
		}
		_, _, err := items.ListItems(ctx, f.teamProject, filter, 50, 0)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldInvalid)
	})
}
