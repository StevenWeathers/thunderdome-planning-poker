package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRetroRegrouping(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)

	// a retro where every card starts in a group of its own, as feedback is added
	withCards := func(name string, contents ...string) (*thunderdome.Retro, []string) {
		r, err := retros.CreateRetro(ctx, ownerID, "", name, "", "", 3, "visible",
			false, false, false, true, templateID, thunderdome.RetroFlowSettings{})
		require.NoError(t, err)
		ids := make([]string, 0)
		for _, content := range contents {
			_, err := retros.CreateRetroItem(r.ID, ownerID, "worked", content)
			require.NoError(t, err)
		}
		for _, item := range retros.GetRetroItems(r.ID) {
			ids = append(ids, item.ID)
		}

		return r, ids
	}
	groupOf := func(retroID, itemID string) string {
		for _, item := range retros.GetRetroItems(retroID) {
			if item.ID == itemID {
				return item.GroupID
			}
		}

		return ""
	}
	groupCount := func(retroID string) int {
		return count(t, d, `SELECT count(*) FROM thunderdome.retro_group WHERE retro_id = $1`, retroID)
	}
	name := func(groupID, value string) {
		_, err := d.DB.Exec(`UPDATE thunderdome.retro_group SET name = $2 WHERE id = $1`, groupID, value)
		require.NoError(t, err)
	}

	t.Run("a card moved out of its own group takes that group away", func(t *testing.T) {
		r, ids := withCards("move", "one", "two")
		target := groupOf(r.ID, ids[1])

		move, err := retros.GroupRetroItem(r.ID, ids[0], target)
		require.NoError(t, err)

		assert.True(t, move.GroupsChanged)
		assert.Equal(t, target, move.Item.GroupID)
		assert.Len(t, move.Groups, 1)
		assert.Equal(t, 1, groupCount(r.ID))
		assert.Len(t, retros.GetRetroItems(r.ID), 2, "no card goes with the group")
	})

	t.Run("a move that leaves the groups as they were says so", func(t *testing.T) {
		r, ids := withCards("quiet", "one", "two", "three")
		_, err := retros.GroupRetroItem(r.ID, ids[1], groupOf(r.ID, ids[0]))
		require.NoError(t, err)
		_, err = retros.GroupRetroItem(r.ID, ids[2], groupOf(r.ID, ids[0]))
		require.NoError(t, err)

		// three cards share one group, so taking one to itself is the only change and moving it back needs none
		move, err := retros.GroupRetroItem(r.ID, ids[1], groupOf(r.ID, ids[0]))
		require.NoError(t, err)

		assert.False(t, move.GroupsChanged)
		assert.Nil(t, move.Groups)
	})

	t.Run("a card moved to no group is given a new one", func(t *testing.T) {
		r, ids := withCards("new group", "one", "two")
		shared := groupOf(r.ID, ids[0])
		_, err := retros.GroupRetroItem(r.ID, ids[1], shared)
		require.NoError(t, err)

		move, err := retros.GroupRetroItem(r.ID, ids[1], "")
		require.NoError(t, err)

		assert.True(t, move.GroupsChanged)
		assert.NotEqual(t, shared, move.Item.GroupID)
		assert.NotEqual(t, "", move.Item.GroupID)
		assert.Equal(t, shared, groupOf(r.ID, ids[0]), "the other card stays")
		assert.Equal(t, 2, groupCount(r.ID))
	})

	t.Run("a card alone moved to a new group changes nothing but the group", func(t *testing.T) {
		r, ids := withCards("alone", "one")

		move, err := retros.GroupRetroItem(r.ID, ids[0], "")
		require.NoError(t, err)

		assert.Equal(t, 1, groupCount(r.ID), "the group it left is gone")
		assert.Equal(t, move.Item.GroupID, groupOf(r.ID, ids[0]))
	})

	t.Run("a move to a group of another retro changes nothing", func(t *testing.T) {
		r, ids := withCards("here", "one")
		other, otherIDs := withCards("there", "two")
		before := groupOf(r.ID, ids[0])

		_, err := retros.GroupRetroItem(r.ID, ids[0], groupOf(other.ID, otherIDs[0]))

		assert.Error(t, err)
		assert.Equal(t, before, groupOf(r.ID, ids[0]))
		assert.Equal(t, 1, groupCount(r.ID))
		assert.Equal(t, 1, groupCount(other.ID))
	})

	t.Run("a card of another retro can't be moved", func(t *testing.T) {
		r, _ := withCards("mine", "one")
		other, otherIDs := withCards("theirs", "two")

		_, err := retros.GroupRetroItem(r.ID, otherIDs[0], "")

		assert.Error(t, err)
		assert.Equal(t, 1, groupCount(other.ID))
		assert.Equal(t, 1, groupCount(r.ID), "no group was made for it")
	})

	t.Run("merging moves every card and keeps the name of the group merged into", func(t *testing.T) {
		r, ids := withCards("merge", "one", "two", "three")
		first, second := groupOf(r.ID, ids[0]), groupOf(r.ID, ids[1])
		_, err := retros.GroupRetroItem(r.ID, ids[2], second)
		require.NoError(t, err)
		name(first, "Deploys")
		name(second, "Meetings")

		items, groups, err := retros.RetroMergeGroups(r.ID, second, first)
		require.NoError(t, err)

		assert.Len(t, items, 3, "no card is lost with the group")
		assert.Len(t, groups, 1)
		assert.Equal(t, "Deploys", groups[0].Name)
		for _, item := range items {
			assert.Equal(t, first, item.GroupID)
		}
		assert.Equal(t, 1, groupCount(r.ID))
	})

	t.Run("merging gives an unnamed group the name of the one merged into it", func(t *testing.T) {
		r, ids := withCards("merge name", "one", "two")
		first, second := groupOf(r.ID, ids[0]), groupOf(r.ID, ids[1])
		name(second, "Meetings")

		_, groups, err := retros.RetroMergeGroups(r.ID, second, first)

		require.NoError(t, err)
		require.Len(t, groups, 1)
		assert.Equal(t, "Meetings", groups[0].Name)
	})

	t.Run("a group is only merged into another group of its retro", func(t *testing.T) {
		r, ids := withCards("merge refused", "one")
		other, otherIDs := withCards("merge other", "two")
		own := groupOf(r.ID, ids[0])

		_, _, err := retros.RetroMergeGroups(r.ID, own, own)
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupInvalid)
		_, _, err = retros.RetroMergeGroups(r.ID, own, groupOf(other.ID, otherIDs[0]))
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupInvalid)
		_, _, err = retros.RetroMergeGroups(other.ID, groupOf(other.ID, otherIDs[0]), own)
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupInvalid)

		assert.Equal(t, 1, groupCount(r.ID))
		assert.Equal(t, 1, groupCount(other.ID))
		assert.Len(t, retros.GetRetroItems(other.ID), 1)
	})

	t.Run("ungrouping leaves the first card and gives the others a group each", func(t *testing.T) {
		r, ids := withCards("ungroup", "one", "two", "three")
		shared := groupOf(r.ID, ids[0])
		for _, id := range ids[1:] {
			_, err := retros.GroupRetroItem(r.ID, id, shared)
			require.NoError(t, err)
		}
		name(shared, "Deploys")
		require.Equal(t, 1, groupCount(r.ID))

		items, groups, err := retros.RetroUngroup(r.ID, shared)
		require.NoError(t, err)

		assert.Len(t, items, 3)
		assert.Len(t, groups, 3)
		seen := map[string]bool{}
		for _, item := range items {
			seen[item.GroupID] = true
		}
		assert.Len(t, seen, 3, "each card has its own group")
		assert.Equal(t, shared, groupOf(r.ID, ids[0]), "the first stays where it was")
		for _, g := range groups {
			assert.Equal(t, "", g.Name, "the name belonged to the whole group")
		}
	})

	t.Run("a group of one card can't be ungrouped, nor a group of another retro", func(t *testing.T) {
		r, ids := withCards("ungroup refused", "one")
		other, otherIDs := withCards("ungroup other", "two")

		_, _, err := retros.RetroUngroup(r.ID, groupOf(r.ID, ids[0]))
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupInvalid)
		_, _, err = retros.RetroUngroup(r.ID, groupOf(other.ID, otherIDs[0]))
		assert.ErrorIs(t, err, thunderdome.ErrRetroGroupInvalid)
	})
}
