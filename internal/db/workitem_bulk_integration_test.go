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

func TestWorkItemBulkChange(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, author)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	done := findLookup(lookups.Statuses, "done").ID
	create := func(title string, typeKey string, parentID string, labels ...string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, typeKey).ID, ParentID: parentID, Labels: labels,
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)

		return item
	}
	get := func(item *thunderdome.Item) *thunderdome.Item {
		found, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)

		return found
	}
	change := func(c thunderdome.ItemBulkChange, changed ...*thunderdome.Item) error {
		ids := make([]string, 0, len(changed))
		for _, item := range changed {
			ids = append(ids, item.ID)
		}
		c.ActorID = author

		return items.ChangeItems(ctx, f.teamProject, ids, c)
	}

	sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "One"})
	require.NoError(t, err)

	t.Run("changes each item, keeping what isn't named", func(t *testing.T) {
		first := create("first", "story", "", "keep", "drop")
		second := create("second", "task", "", "API")
		assignees := []string{author}

		require.NoError(t, change(thunderdome.ItemBulkChange{
			StatusID: &done, SprintID: &sprint.ID, AssigneeIDs: &assignees,
			AddLabels: []string{"api"}, RemoveLabels: []string{"DROP"},
		}, first, second))

		for _, item := range []*thunderdome.Item{get(first), get(second)} {
			assert.Equal(t, done, item.StatusID, item.Title)
			assert.Equal(t, sprint.ID, *item.SprintID, item.Title)
			require.Len(t, item.Assignees, 1, item.Title)
			assert.Equal(t, author, item.Assignees[0].ID)
		}
		// written as the project already does
		assert.Equal(t, []string{"keep", "API"}, get(first).Labels)
		assert.Equal(t, []string{"API"}, get(second).Labels)

		before := get(first).UpdatedAt
		require.NoError(t, change(thunderdome.ItemBulkChange{StatusID: &done, SprintID: &sprint.ID}, first))
		assert.Equal(t, before, get(first).UpdatedAt, "an item already so is left untouched")

		empty, none := "", []string{}
		require.NoError(t, change(thunderdome.ItemBulkChange{SprintID: &empty, AssigneeIDs: &none}, first))
		assert.Nil(t, get(first).SprintID)
		assert.Empty(t, get(first).Assignees)
		assert.Equal(t, done, get(first).StatusID)
	})

	t.Run("changes nothing when any item can't be changed", func(t *testing.T) {
		fine := create("fine", "story", "")
		full := create("full", "story", "", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10")

		err := change(thunderdome.ItemBulkChange{AddLabels: []string{"one more"}}, fine, full)

		assert.ErrorIs(t, err, thunderdome.ErrItemLabelInvalid)
		assert.Empty(t, get(fine).Labels)
	})

	t.Run("sets priority, type, parent, dates, estimate and custom fields", func(t *testing.T) {
		epic := create("an epic", "epic", "")
		first := create("one", "story", "")
		second := create("two", "story", "", "x")
		high := findLookup(lookups.Priorities, "high").ID
		bug := findLookup(lookups.Types, "bug").ID
		start, end, hours := "2026-03-01", "2026-03-09", 4.5
		field, err := items.CreateOrganizationCustomField(ctx, f.org,
			thunderdome.CustomFieldInput{Name: "Customer", Type: thunderdome.CustomFieldText})
		require.NoError(t, err)

		require.NoError(t, change(thunderdome.ItemBulkChange{
			PriorityID: &high, TypeID: &bug, ParentID: &epic.ID, StartDate: &start, EndDate: &end,
			OriginalEstimateHours: &hours, CustomFields: map[string]any{field.ID: " Acme "},
		}, first, second))

		for _, item := range []*thunderdome.Item{get(first), get(second)} {
			assert.Equal(t, high, *item.PriorityID, item.Title)
			assert.Equal(t, bug, item.TypeID, item.Title)
			assert.Equal(t, epic.ID, *item.ParentID, item.Title)
			assert.Equal(t, "2026-03-01", item.StartDate, item.Title)
			assert.Equal(t, "2026-03-09", item.EndDate, item.Title)
			assert.InDelta(t, 4.5, item.OriginalEstimateHours, 0.001, item.Title)
			assert.Equal(t, "Acme", item.CustomFields[field.ID], item.Title)
		}
		assert.Equal(t, []string{"x"}, get(second).Labels, "what isn't named is kept")
		_, history, err := items.ListItemHistory(ctx, f.teamProject, first.ID, 100, 0)
		require.NoError(t, err)
		assert.Greater(t, history, 1)

		empty, zero := "", 0.0
		require.NoError(t, change(thunderdome.ItemBulkChange{
			PriorityID: &empty, ParentID: &empty, StartDate: &empty, EndDate: &empty, OriginalEstimateHours: &zero,
			CustomFields: map[string]any{field.ID: nil},
		}, first, second))
		for _, item := range []*thunderdome.Item{get(first), get(second)} {
			assert.Nil(t, item.PriorityID, item.Title)
			assert.Nil(t, item.ParentID, item.Title)
			assert.Empty(t, item.StartDate, item.Title)
			assert.Empty(t, item.EndDate, item.Title)
			assert.Zero(t, item.OriginalEstimateHours, item.Title)
			assert.NotContains(t, item.CustomFields, field.ID, item.Title)
		}
	})

	t.Run("custom field values are checked before any item changes", func(t *testing.T) {
		one := create("checked", "story", "")
		number, err := items.CreateOrganizationCustomField(ctx, f.org,
			thunderdome.CustomFieldInput{Name: "Score", Type: thunderdome.CustomFieldNumber})
		require.NoError(t, err)

		err = change(thunderdome.ItemBulkChange{CustomFields: map[string]any{number.ID: "not a number"}}, one)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
		err = change(thunderdome.ItemBulkChange{
			CustomFields: map[string]any{"00000000-0000-0000-0000-000000000000": "x"},
		}, one)
		assert.ErrorIs(t, err, thunderdome.ErrCustomFieldValueInvalid)
		assert.Empty(t, get(one).CustomFields)
	})

	t.Run("changes nothing when a date or estimate is refused for any item", func(t *testing.T) {
		fine := create("fine dates", "story", "")
		late := create("late", "story", "")
		later, earlier := "2026-05-01", "2026-04-01"
		require.NoError(t, change(thunderdome.ItemBulkChange{StartDate: &later}, late))

		err := change(thunderdome.ItemBulkChange{EndDate: &earlier}, fine, late)
		assert.ErrorIs(t, err, thunderdome.ErrItemDatesInvalid)
		assert.Empty(t, get(fine).EndDate)

		tooMany := 1001.0
		assert.ErrorIs(t, change(thunderdome.ItemBulkChange{OriginalEstimateHours: &tooMany}, fine),
			thunderdome.ErrItemInvalid)
	})

	t.Run("a type that doesn't fit where an item sits is refused for all", func(t *testing.T) {
		epic := create("parent epic", "epic", "")
		story := create("child story", "story", epic.ID)
		other := create("loose story", "story", "")
		sub := findLookup(lookups.Types, "sub-task").ID

		err := change(thunderdome.ItemBulkChange{TypeID: &sub}, other, story)
		assert.Error(t, err)
		assert.NotEqual(t, sub, get(other).TypeID)
	})

	t.Run("archives items with those under them, after changing them", func(t *testing.T) {
		epic := create("epic", "epic", "")
		story := create("story", "story", epic.ID)
		below := create("below", "sub-task", story.ID)

		require.NoError(t, change(thunderdome.ItemBulkChange{StatusID: &done, Archive: true}, epic, story))

		for _, item := range []*thunderdome.Item{epic, story, below} {
			assert.NotNil(t, get(item).ArchivedAt, item.Title)
		}
		assert.Equal(t, done, get(story).StatusID)
		assert.NotEqual(t, done, get(below).StatusID)
		assert.ErrorIs(t, change(thunderdome.ItemBulkChange{StatusID: &done}, epic), thunderdome.ErrItemArchived)
	})

	t.Run("only reaches items of the project", func(t *testing.T) {
		item := create("mine", "story", "")

		err := items.ChangeItems(ctx, f.soloProject, []string{item.ID},
			thunderdome.ItemBulkChange{Archive: true, ActorID: author})

		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		assert.Nil(t, get(item).ArchivedAt)
	})
}
