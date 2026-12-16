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

func TestItemAcceptanceCriteria(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, author)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	story := findLookup(lookups.Types, "story").ID
	doing := findLookup(lookups.Statuses, "in-progress").ID
	done := findLookup(lookups.Statuses, "done").ID

	newItem := func(title string) *thunderdome.Item {
		in := thunderdome.ItemInput{Title: title, TypeID: story, StatusID: doing, ActorID: author}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)
		return item
	}
	add := func(item *thunderdome.Item, text string) *thunderdome.ItemAcceptanceCriterion {
		in := thunderdome.ItemAcceptanceCriterionInput{Text: text}
		require.NoError(t, in.Normalize())
		c, err := items.AddItemAcceptanceCriterion(ctx, f.teamProject, item.ID, author, in)
		require.NoError(t, err)
		return c
	}
	texts := func(item *thunderdome.Item) []string {
		list, err := items.ListItemAcceptanceCriteria(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		out := make([]string, 0, len(list))
		for _, c := range list {
			out = append(out, c.Text)
		}
		return out
	}
	counts := func(item *thunderdome.Item) (int, int) {
		got, err := items.GetItem(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		return got.AcceptanceTotal, got.AcceptanceMet
	}
	historyCount := func(item *thunderdome.Item, field string) int {
		var n int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = $2`,
			item.ID, field).Scan(&n))
		return n
	}
	setMet := func(item *thunderdome.Item, id string, met bool) {
		_, err := items.UpdateItemAcceptanceCriterion(ctx, f.teamProject, item.ID, id, author,
			thunderdome.ItemAcceptanceCriterionPatch{Met: &met})
		require.NoError(t, err)
	}

	item := newItem("item")

	t.Run("criteria are added in order with their steps, counted and written to the history", func(t *testing.T) {
		in := thunderdome.ItemAcceptanceCriterionInput{
			Text: "Sign in", Given: " a registered user ", When: "they send the form", Then: "they see their dashboard",
		}
		require.NoError(t, in.Normalize())
		first, err := items.AddItemAcceptanceCriterion(ctx, f.teamProject, item.ID, author, in)
		require.NoError(t, err)
		add(item, "Sign out")
		add(item, "Reset password")

		assert.Equal(t, []string{"Sign in", "Sign out", "Reset password"}, texts(item))
		assert.Equal(t, "a registered user", first.Given)
		assert.Equal(t, "they see their dashboard", first.Then)
		assert.False(t, first.Met)
		total, met := counts(item)
		assert.Equal(t, 3, total)
		assert.Equal(t, 0, met)
		assert.Equal(t, 3, historyCount(item, thunderdome.ItemHistoryAcceptance))
	})

	t.Run("meeting a criterion records who and when, and setting it back clears them", func(t *testing.T) {
		list, err := items.ListItemAcceptanceCriteria(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		yes := true

		updated, err := items.UpdateItemAcceptanceCriterion(ctx, f.teamProject, item.ID, list[0].ID, author,
			thunderdome.ItemAcceptanceCriterionPatch{Met: &yes})
		require.NoError(t, err)
		assert.True(t, updated.Met)
		require.NotNil(t, updated.MetBy)
		assert.Equal(t, author, *updated.MetBy)
		assert.NotEmpty(t, updated.MetByName)
		assert.NotNil(t, updated.MetAt)
		_, met := counts(item)
		assert.Equal(t, 1, met)

		// meeting it again changes and records nothing
		setMet(item, list[0].ID, true)
		assert.Equal(t, 1, historyCount(item, thunderdome.ItemHistoryAcceptanceMet))

		setMet(item, list[0].ID, false)
		again, err := items.ListItemAcceptanceCriteria(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		assert.False(t, again[0].Met)
		assert.Nil(t, again[0].MetBy)
		assert.Nil(t, again[0].MetAt)
		_, met = counts(item)
		assert.Equal(t, 0, met)
		assert.Equal(t, 2, historyCount(item, thunderdome.ItemHistoryAcceptanceMet))
	})

	t.Run("the text and steps change, and a criterion moves", func(t *testing.T) {
		list, err := items.ListItemAcceptanceCriteria(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		text, given, first := "Reset the password", "an email", 0

		updated, err := items.UpdateItemAcceptanceCriterion(ctx, f.teamProject, item.ID, list[2].ID, author,
			thunderdome.ItemAcceptanceCriterionPatch{Text: &text, Given: &given, Position: &first})
		require.NoError(t, err)
		assert.Equal(t, "an email", updated.Given)
		assert.Equal(t, []string{"Reset the password", "Sign in", "Sign out"}, texts(item))

		last := 99
		_, err = items.UpdateItemAcceptanceCriterion(ctx, f.teamProject, item.ID, list[2].ID, author,
			thunderdome.ItemAcceptanceCriterionPatch{Position: &last})
		require.NoError(t, err)
		assert.Equal(t, []string{"Sign in", "Sign out", "Reset the password"}, texts(item))
	})

	t.Run("a criterion is removed only through its own item and project", func(t *testing.T) {
		list, err := items.ListItemAcceptanceCriteria(ctx, f.teamProject, item.ID)
		require.NoError(t, err)
		other := newItem("other")

		assert.ErrorIs(t, items.DeleteItemAcceptanceCriterion(ctx, f.teamProject, other.ID, list[0].ID, author),
			thunderdome.ErrAcceptanceCriterionNotFound)
		assert.ErrorIs(t, items.DeleteItemAcceptanceCriterion(ctx, f.orgProject, item.ID, list[0].ID, author),
			thunderdome.ErrItemNotFound)

		require.NoError(t, items.DeleteItemAcceptanceCriterion(ctx, f.teamProject, item.ID, list[2].ID, author))
		assert.Equal(t, []string{"Sign in", "Sign out"}, texts(item))
		total, _ := counts(item)
		assert.Equal(t, 2, total)
		assert.ErrorIs(t, items.DeleteItemAcceptanceCriterion(ctx, f.teamProject, item.ID, list[2].ID, author),
			thunderdome.ErrAcceptanceCriterionNotFound)
	})

	t.Run("an item has at most the limit", func(t *testing.T) {
		full := newItem("full")
		for i := range thunderdome.ItemAcceptanceMaxPerItem {
			add(full, strings.Repeat("a", 1+i%20)+string(rune('a'+i%26)))
		}
		in := thunderdome.ItemAcceptanceCriterionInput{Text: "one too many"}
		_, err := items.AddItemAcceptanceCriterion(ctx, f.teamProject, full.ID, author, in)
		assert.ErrorIs(t, err, thunderdome.ErrAcceptanceLimitReached)
	})

	t.Run("an archived item's criteria stay as they are", func(t *testing.T) {
		archived := newItem("archived")
		c := add(archived, "kept")
		err := items.ArchiveItem(ctx, f.teamProject, archived.ID, author)
		require.NoError(t, err)

		in := thunderdome.ItemAcceptanceCriterionInput{Text: "late"}
		_, err = items.AddItemAcceptanceCriterion(ctx, f.teamProject, archived.ID, author, in)
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
		met := true
		_, err = items.UpdateItemAcceptanceCriterion(ctx, f.teamProject, archived.ID, c.ID, author,
			thunderdome.ItemAcceptanceCriterionPatch{Met: &met})
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
	})

	t.Run("the list is narrowed to items with criteria not met", func(t *testing.T) {
		unmet := newItem("unmet")
		add(unmet, "one")
		metItem := newItem("met")
		setMet(metItem, add(metItem, "one").ID, true)
		newItem("none")

		listed, _, err := items.ListItems(ctx, f.teamProject, thunderdome.ItemFilter{UnmetAcceptance: true}, 100, 0)
		require.NoError(t, err)
		titles := make([]string, 0, len(listed))
		for _, i := range listed {
			titles = append(titles, i.Title)
		}
		assert.Contains(t, titles, "unmet")
		assert.Contains(t, titles, "item")
		assert.NotContains(t, titles, "met")
		assert.NotContains(t, titles, "none")
	})

	t.Run("a clone has the criteria, none of them met", func(t *testing.T) {
		source := newItem("source")
		in := thunderdome.ItemAcceptanceCriterionInput{Text: "works", Given: "g", When: "w", Then: "t"}
		require.NoError(t, in.Normalize())
		c, err := items.AddItemAcceptanceCriterion(ctx, f.teamProject, source.ID, author, in)
		require.NoError(t, err)
		setMet(source, c.ID, true)

		clone, err := items.CloneItem(ctx, f.teamProject, source.ID, author, "")
		require.NoError(t, err)
		assert.Equal(t, 1, clone.AcceptanceTotal)
		assert.Equal(t, 0, clone.AcceptanceMet)
		copied, err := items.ListItemAcceptanceCriteria(ctx, f.teamProject, clone.ID)
		require.NoError(t, err)
		require.Len(t, copied, 1)
		assert.Equal(t, "works", copied[0].Text)
		assert.Equal(t, "t", copied[0].Then)
		assert.False(t, copied[0].Met)
	})

	t.Run("an item made from a template starts with its criteria", func(t *testing.T) {
		input := thunderdome.ItemTemplateInput{
			Name: "Story", TypeID: story, Labels: []string{}, SubItems: []string{},
			AcceptanceCriteria: []thunderdome.ItemAcceptanceCriterionInput{
				{Text: "Tested", Given: "code", When: "it runs", Then: "it passes"}, {Text: " "}, {Text: "Documented"},
			},
		}
		require.NoError(t, input.Normalize())
		require.Len(t, input.AcceptanceCriteria, 2)
		template, err := items.CreateItemTemplate(ctx, f.teamProject, input)
		require.NoError(t, err)
		require.Len(t, template.AcceptanceCriteria, 2)
		assert.Equal(t, "it passes", template.AcceptanceCriteria[0].Then)

		in := thunderdome.ItemInput{Title: "From template", TypeID: story, TemplateID: template.ID, ActorID: author}
		require.NoError(t, in.Normalize())
		made, err := items.CreateItem(ctx, f.teamProject, author, in)
		require.NoError(t, err)
		assert.Equal(t, 2, made.AcceptanceTotal)
		assert.Equal(t, []string{"Tested", "Documented"}, texts(made))
	})

	t.Run("a workflow can hold an item back until every criterion is met", func(t *testing.T) {
		w := thunderdome.ItemWorkflow{
			TypeID: story,
			Requirements: []*thunderdome.ItemWorkflowRequirement{
				{StatusID: done, Fields: []string{thunderdome.ItemFieldAcceptanceCriteria}},
			},
		}
		require.NoError(t, w.Normalize())
		require.NoError(t, items.SetItemWorkflow(ctx, thunderdome.ItemScope{OrganizationID: f.org}, w))

		held := newItem("held")
		first, second := add(held, "first"), add(held, "second")
		setMet(held, first.ID, true)

		err := items.MoveItem(ctx, f.teamProject, held.ID, author, done, "", "")
		var required *thunderdome.ItemFieldsRequiredError
		require.ErrorAs(t, err, &required)
		assert.Equal(t, []string{thunderdome.ItemFieldAcceptanceCriteria}, required.Fields)

		setMet(held, second.ID, true)
		require.NoError(t, items.MoveItem(ctx, f.teamProject, held.ID, author, done, "", ""))

		// an item with no criteria has none to be unmet
		bare := newItem("bare")
		require.NoError(t, items.MoveItem(ctx, f.teamProject, bare.ID, author, done, "", ""))
	})

	t.Run("an export lists the criteria", func(t *testing.T) {
		exported, err := items.ExportItems(ctx, f.teamProject, []string{item.ID})
		require.NoError(t, err)
		require.Len(t, exported, 1)
		require.Len(t, exported[0].AcceptanceCriteria, 2)
		assert.Equal(t, "Sign in", exported[0].AcceptanceCriteria[0].Text)
		assert.Equal(t, "a registered user", exported[0].AcceptanceCriteria[0].Given)
	})
}
