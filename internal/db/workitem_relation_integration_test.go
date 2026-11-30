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

func TestWorkItemRelations(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })

	join := func(userID string, teamID string) {
		_, err := d.DB.Exec(
			`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, userID)
		require.NoError(t, err)
	}
	// one user works in both projects, the other only in the team's
	both := thunderdome.ItemViewer{UserID: insertUser(t, d)}
	join(both.UserID, f.team)
	join(both.UserID, f.soloTeam)
	one := thunderdome.ItemViewer{UserID: insertUser(t, d)}
	join(one.UserID, f.team)
	admin := thunderdome.ItemViewer{UserID: insertUser(t, d), IsAdmin: true}

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	create := func(projectID string, title string) *thunderdome.Item {
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "story").ID}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, projectID, both.UserID, in)
		require.NoError(t, err)

		return item
	}
	relations := func(item *thunderdome.Item, viewer thunderdome.ItemViewer) []*thunderdome.ItemRelation {
		found, err := items.ListItemRelations(ctx, item.ProjectID, item.ID, viewer)
		require.NoError(t, err)

		return found
	}
	add := func(item *thunderdome.Item, viewer thunderdome.ItemViewer, relation string, other *thunderdome.Item) error {
		return items.AddItemRelation(ctx, item.ProjectID, item.ID, viewer, relation, other.ID)
	}
	history := func(item *thunderdome.Item) []*thunderdome.ItemHistoryEntry {
		entries, count, err := items.ListItemHistory(ctx, item.ProjectID, item.ID, 100, 0)
		require.NoError(t, err)
		assert.Len(t, entries, count)
		var links []*thunderdome.ItemHistoryEntry
		for _, entry := range entries {
			if entry.Field == thunderdome.ItemHistoryLinks {
				links = append(links, entry)
			}
		}

		return links
	}
	blocked := func(projectID string) []string {
		ids, err := items.ListBlockedItems(ctx, projectID)
		require.NoError(t, err)

		return ids
	}
	candidates := func(item *thunderdome.Item, viewer thunderdome.ItemViewer, search string) []string {
		found, err := items.SearchItemRelationCandidates(ctx, item.ProjectID, item.ID, viewer, search)
		require.NoError(t, err)
		titles := make([]string, 0, len(found))
		for _, candidate := range found {
			titles = append(titles, candidate.Title)
		}

		return titles
	}

	first := create(f.teamProject, "link first")
	second := create(f.teamProject, "link second")
	far := create(f.soloProject, "link far")

	t.Run("searches only the projects the viewer can open", func(t *testing.T) {
		assert.Equal(t, []string{"link second", "link far"}, candidates(first, both, "link"),
			"its own project comes first")
		assert.Equal(t, []string{"link second"}, candidates(first, one, "link"))
		assert.Contains(t, candidates(first, admin, "link"), "link far")
		assert.Equal(t, []string{"link far"}, candidates(first, both, far.ItemKey))
	})

	t.Run("refuses what can't be linked", func(t *testing.T) {
		assert.ErrorIs(t, add(first, one, thunderdome.ItemRelationBlocks, far), thunderdome.ErrItemRelationInvalid)
		assert.ErrorIs(t, add(first, both, thunderdome.ItemRelationBlocks, first), thunderdome.ErrItemRelationInvalid)
		assert.ErrorIs(t, add(first, both, "clones", second), thunderdome.ErrItemRelationInvalid)
		assert.ErrorIs(t, items.AddItemRelation(ctx, f.soloProject, first.ID, both,
			thunderdome.ItemRelationBlocks, second.ID), thunderdome.ErrItemNotFound)
		assert.Empty(t, relations(first, admin))
	})

	require.NoError(t, add(first, both, thunderdome.ItemRelationBlockedBy, far))
	require.NoError(t, add(first, both, thunderdome.ItemRelationRelatesTo, second))

	t.Run("reads from both ends", func(t *testing.T) {
		found := relations(first, both)
		require.Len(t, found, 2)
		assert.Equal(t, thunderdome.ItemRelationBlockedBy, found[0].Relation)
		assert.Equal(t, far.ItemKey, found[0].Item.ItemKey)
		assert.Equal(t, "solo", found[0].Item.ProjectName)
		assert.Equal(t, "todo", found[0].Item.Status.Category)

		back := relations(far, both)
		require.Len(t, back, 1)
		assert.Equal(t, thunderdome.ItemRelationBlocks, back[0].Relation)
		assert.Equal(t, found[0].ID, back[0].ID)

		assert.ErrorIs(t, add(far, both, thunderdome.ItemRelationRelatesTo, first), thunderdome.ErrItemRelationExists)
		assert.Equal(t, []string{}, candidates(first, both, "link"))
	})

	t.Run("gives only the key to those who can't open the other end", func(t *testing.T) {
		found := relations(first, one)
		require.Len(t, found, 2)
		assert.Equal(t, thunderdome.LinkedItem{ItemKey: far.ItemKey, Restricted: true}, found[0].Item)
		assert.Equal(t, thunderdome.ItemRelationBlockedBy, found[0].Relation)
		assert.Equal(t, second.ID, found[1].Item.ID)
		assert.False(t, found[1].Item.Restricted)
		assert.False(t, relations(first, admin)[0].Item.Restricted)

		entries := history(first)
		require.Len(t, entries, 2)
		assert.Equal(t, []thunderdome.ItemHistoryValue{
			{Name: far.ItemKey, Key: thunderdome.ItemRelationBlockedBy},
		}, entries[1].To)

		assert.ErrorIs(t, items.RemoveItemRelation(ctx, f.teamProject, first.ID, one, found[0].ID),
			thunderdome.ErrItemRelationNotFound)
	})

	t.Run("records the link on both items", func(t *testing.T) {
		entries := history(far)
		require.Len(t, entries, 1)
		assert.Equal(t, both.UserID, entries[0].User.ID)
		assert.Empty(t, entries[0].From)
		require.Len(t, entries[0].To, 1)
		assert.Equal(t, first.ItemKey, entries[0].To[0].Name)
		assert.Equal(t, thunderdome.ItemRelationBlocks, entries[0].To[0].Key)
	})

	t.Run("is blocked only while the blocker is unfinished and active", func(t *testing.T) {
		assert.Equal(t, []string{first.ID}, blocked(f.teamProject))
		done := findLookup(lookups.Statuses, "done").ID
		todo := findLookup(lookups.Statuses, "to-do").ID
		require.NoError(t, items.MoveItem(ctx, f.soloProject, far.ID, both.UserID, done, "", ""))
		assert.Empty(t, blocked(f.teamProject))
		require.NoError(t, items.MoveItem(ctx, f.soloProject, far.ID, both.UserID, todo, "", ""))
		assert.NotEmpty(t, blocked(f.teamProject))

		require.NoError(t, items.ArchiveItem(ctx, f.soloProject, far.ID, both.UserID))
		assert.Empty(t, blocked(f.teamProject))
		assert.True(t, relations(first, both)[0].Item.Archived)
	})

	t.Run("an archived item's links can't be changed from it", func(t *testing.T) {
		third := create(f.teamProject, "link third")
		assert.ErrorIs(t, add(far, both, thunderdome.ItemRelationBlocks, third), thunderdome.ErrItemArchived)
		assert.ErrorIs(t, add(third, both, thunderdome.ItemRelationBlocks, far), thunderdome.ErrItemRelationInvalid)
		assert.ErrorIs(t, items.RemoveItemRelation(ctx, f.soloProject, far.ID, both, relations(far, both)[0].ID),
			thunderdome.ErrItemArchived)
	})

	t.Run("removes from either end", func(t *testing.T) {
		id := relations(first, both)[0].ID
		assert.ErrorIs(t, items.RemoveItemRelation(ctx, f.teamProject, second.ID, both, id),
			thunderdome.ErrItemRelationNotFound)
		require.NoError(t, items.RemoveItemRelation(ctx, f.teamProject, first.ID, both, id))
		assert.Len(t, relations(first, both), 1)
		assert.Empty(t, relations(far, both))

		entry := history(far)[0]
		assert.Empty(t, entry.To)
		require.Len(t, entry.From, 1)
		assert.Equal(t, first.ItemKey, entry.From[0].Name)
		assert.Equal(t, thunderdome.ItemRelationBlocks, entry.From[0].Key)
	})

	t.Run("deleting an item records that on what it was linked to", func(t *testing.T) {
		blocker := create(f.teamProject, "link blocker")
		require.NoError(t, add(second, both, thunderdome.ItemRelationBlockedBy, blocker))
		require.NoError(t, items.DeleteItem(ctx, f.teamProject, blocker.ID, both.UserID, false))

		assert.Len(t, relations(second, both), 1)
		entry := history(second)[0]
		require.Len(t, entry.From, 1)
		assert.Equal(t, blocker.ItemKey, entry.From[0].Name)
		assert.Equal(t, thunderdome.ItemRelationBlockedBy, entry.From[0].Key)
	})
}
