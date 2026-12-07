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

func TestWorkItemPatch(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, author)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{Name: "One"})
	require.NoError(t, err)
	input := thunderdome.ItemInput{
		Title: "Sign in", Description: "<p>By link</p>", TypeID: findLookup(lookups.Types, "story").ID,
		PriorityID: findLookup(lookups.Priorities, "high").ID, StoryPoints: "5", StartDate: "2026-01-02",
		ExternalReferenceID: "EXT-1", AssigneeIDs: []string{author}, Labels: []string{"auth"}, SprintID: &sprint.ID,
		ActorID: author,
	}
	require.NoError(t, input.Normalize())
	item, err := items.CreateItem(ctx, f.teamProject, author, input)
	require.NoError(t, err)

	patch := func(change thunderdome.ItemPatch) (*thunderdome.Item, error) {
		change.ActorID = author

		return items.PatchItem(ctx, f.teamProject, item.ID, change)
	}
	text := func(value string) *string { return &value }
	changes := func() int {
		_, count, err := items.ListItemHistory(ctx, f.teamProject, item.ID, 100, 0)
		require.NoError(t, err)

		return count
	}

	t.Run("only what is sent changes", func(t *testing.T) {
		before := changes()
		patched, err := patch(thunderdome.ItemPatch{StatusID: text(findLookup(lookups.Statuses, "done").ID)})
		require.NoError(t, err)

		expected := *item
		expected.StatusID = findLookup(lookups.Statuses, "done").ID
		expected.UpdatedAt = patched.UpdatedAt
		assert.Equal(t, &expected, patched)
		assert.Equal(t, before+1, changes(), "one field, one history entry")
	})

	t.Run("fields can be emptied", func(t *testing.T) {
		patched, err := patch(thunderdome.ItemPatch{
			PriorityID: text(""), StoryPoints: text(""), SprintID: text(""), Description: text(""),
			AssigneeIDs: &[]string{}, Labels: &[]string{},
		})
		require.NoError(t, err)
		assert.Nil(t, patched.PriorityID)
		assert.Nil(t, patched.SprintID)
		assert.Empty(t, patched.StoryPoints)
		assert.Empty(t, patched.Description)
		assert.Empty(t, patched.Assignees)
		assert.Empty(t, patched.Labels)
		assert.Equal(t, "Sign in", patched.Title)
		assert.Equal(t, "2026-01-02", patched.StartDate)
		assert.NotNil(t, patched.Reporter)
	})

	t.Run("the original estimate is saved, recorded and cleared", func(t *testing.T) {
		before := changes()
		hours := 6.5
		patched, err := patch(thunderdome.ItemPatch{OriginalEstimateHours: &hours})
		require.NoError(t, err)
		assert.InDelta(t, 6.5, patched.OriginalEstimateHours, 0.001)
		assert.Equal(t, before+1, changes())

		other, err := patch(thunderdome.ItemPatch{Title: text("Sign in again")})
		require.NoError(t, err)
		assert.InDelta(t, 6.5, other.OriginalEstimateHours, 0.001, "kept when not sent")

		zero := 0.0
		cleared, err := patch(thunderdome.ItemPatch{OriginalEstimateHours: &zero})
		require.NoError(t, err)
		assert.Zero(t, cleared.OriginalEstimateHours)

		tooMany := 1001.0
		_, err = patch(thunderdome.ItemPatch{OriginalEstimateHours: &tooMany})
		assert.ErrorIs(t, err, thunderdome.ErrItemInvalid)
	})

	t.Run("the result is validated as a whole", func(t *testing.T) {
		_, err := patch(thunderdome.ItemPatch{EndDate: text("2025-12-31")})
		assert.ErrorIs(t, err, thunderdome.ErrItemDatesInvalid, "before the stored start")
		_, err = patch(thunderdome.ItemPatch{Title: text("")})
		assert.ErrorIs(t, err, thunderdome.ErrItemInvalid)
		described, err := patch(thunderdome.ItemPatch{Description: text(`<p onclick="x()">Hi</p>`)})
		require.NoError(t, err)
		assert.Equal(t, "<p>Hi</p>", described.Description)
	})

	t.Run("another project's item and archived ones are refused", func(t *testing.T) {
		_, err := items.PatchItem(ctx, f.orgProject, item.ID, thunderdome.ItemPatch{Title: text("x")})
		assert.ErrorIs(t, err, thunderdome.ErrItemNotFound)
		require.NoError(t, items.ArchiveItem(ctx, f.teamProject, item.ID, author))
		_, err = patch(thunderdome.ItemPatch{Title: text("x")})
		assert.ErrorIs(t, err, thunderdome.ErrItemArchived)
	})
}
