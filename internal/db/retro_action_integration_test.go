package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRetroActionDueDateAndGroup(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	ownerID := insertUser(t, d)
	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)

	create := func(name string) *thunderdome.Retro {
		r, err := retros.CreateRetro(ctx, ownerID, "", name, "", "", 3, "visible",
			false, false, false, true, templateID, thunderdome.RetroFlowSettings{})
		require.NoError(t, err)

		return r
	}
	withGroup := func(r *thunderdome.Retro) string {
		_, err := retros.CreateRetroItem(r.ID, ownerID, "worked", "feedback")
		require.NoError(t, err)
		groups := retros.GetRetroGroups(r.ID)
		require.Len(t, groups, 1)

		return groups[0].ID
	}
	ptr := func(s string) *string { return &s }

	t.Run("an action has no due date or group unless given", func(t *testing.T) {
		r := create("plain")
		actions, err := retros.CreateRetroAction(r.ID, ownerID, "plain", "", "", nil)
		require.NoError(t, err)

		require.Len(t, actions, 1)
		assert.Equal(t, "", actions[0].DueDate)
		assert.Equal(t, "", actions[0].GroupID)
		assert.Equal(t, "", actions[0].GroupName)
		assert.Equal(t, r.ID, actions[0].RetroID)
	})

	t.Run("an action keeps its due date and the group it came from", func(t *testing.T) {
		r := create("given")
		groupID := withGroup(r)
		actions, err := retros.CreateRetroAction(r.ID, ownerID, "follow up", "2027-03-01", groupID, nil)
		require.NoError(t, err)

		require.Len(t, actions, 1)
		assert.Equal(t, "2027-03-01", actions[0].DueDate)
		assert.Equal(t, groupID, actions[0].GroupID)
		assert.Equal(t, retros.GetRetroGroups(r.ID)[0].Name, actions[0].GroupName)
	})

	t.Run("a bad due date or a group of another retro is refused", func(t *testing.T) {
		r := create("refused")
		other := create("other")
		otherGroup := withGroup(other)

		_, err := retros.CreateRetroAction(r.ID, ownerID, "x", "next week", "", nil)
		assert.ErrorIs(t, err, thunderdome.ErrRetroActionDueDateInvalid)
		_, err = retros.CreateRetroAction(r.ID, ownerID, "x", "", otherGroup, nil)
		assert.ErrorIs(t, err, thunderdome.ErrRetroActionGroupInvalid)
		_, err = retros.CreateRetroAction(r.ID, ownerID, "x", "", "not-a-uuid", nil)
		assert.ErrorIs(t, err, thunderdome.ErrRetroActionGroupInvalid)
		assert.Empty(t, retros.GetRetroActions(r.ID), "nothing was saved")
	})

	t.Run("an action is created with its assignees, who must be able to take part", func(t *testing.T) {
		r := create("assigned")
		joined := insertUser(t, d)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2)`, r.ID, joined)
		require.NoError(t, err)
		outsider := insertUser(t, d)

		actions, err := retros.CreateRetroAction(r.ID, ownerID, "task", "", "",
			[]string{ownerID, joined, joined, outsider, "not-a-uuid"})
		require.NoError(t, err)

		require.Len(t, actions, 1)
		ids := make([]string, 0)
		for _, a := range actions[0].Assignees {
			ids = append(ids, a.ID)
		}
		assert.ElementsMatch(t, []string{ownerID, joined}, ids, "once each, and not the user outside the retro")
	})

	t.Run("an update sets, keeps or clears the due date", func(t *testing.T) {
		r := create("update")
		actions, err := retros.CreateRetroAction(r.ID, ownerID, "task", "2027-03-01", "", nil)
		require.NoError(t, err)
		id := actions[0].ID

		actions, err = retros.UpdateRetroAction(r.ID, id, "task", true, nil)
		require.NoError(t, err)
		assert.Equal(t, "2027-03-01", actions[0].DueDate, "left alone when not given")
		assert.True(t, actions[0].Completed)

		actions, err = retros.UpdateRetroAction(r.ID, id, "task", true, ptr("2027-04-02"))
		require.NoError(t, err)
		assert.Equal(t, "2027-04-02", actions[0].DueDate)

		_, err = retros.UpdateRetroAction(r.ID, id, "task", true, ptr("soon"))
		assert.ErrorIs(t, err, thunderdome.ErrRetroActionDueDateInvalid)

		actions, err = retros.UpdateRetroAction(r.ID, id, "task", true, ptr(""))
		require.NoError(t, err)
		assert.Equal(t, "", actions[0].DueDate, "an empty date clears it")
	})

	t.Run("an update through another retro changes nothing", func(t *testing.T) {
		r := create("scoped")
		other := create("scoped other")
		actions, err := retros.CreateRetroAction(r.ID, ownerID, "task", "2027-03-01", "", nil)
		require.NoError(t, err)

		_, err = retros.UpdateRetroAction(other.ID, actions[0].ID, "hijacked", true, ptr(""))
		require.NoError(t, err)

		got := retros.GetRetroActions(r.ID)
		assert.Equal(t, "task", got[0].Content)
		assert.Equal(t, "2027-03-01", got[0].DueDate)
		assert.False(t, got[0].Completed)
	})

	t.Run("the action stays when its group goes", func(t *testing.T) {
		r := create("group removed")
		groupID := withGroup(r)
		_, err := retros.CreateRetroAction(r.ID, ownerID, "task", "", groupID, nil)
		require.NoError(t, err)

		_, err = d.DB.Exec(`DELETE FROM thunderdome.retro_group WHERE id = $1`, groupID)
		require.NoError(t, err)

		got := retros.GetRetroActions(r.ID)
		require.Len(t, got, 1)
		assert.Equal(t, "", got[0].GroupID)
		assert.Equal(t, "", got[0].GroupName)
	})

	t.Run("comments come with the retro's actions", func(t *testing.T) {
		r := create("comments")
		actions, err := retros.CreateRetroAction(r.ID, ownerID, "task", "", "", nil)
		require.NoError(t, err)
		actions, err = retros.RetroActionCommentAdd(r.ID, actions[0].ID, ownerID, "<p>on it</p>", "")
		require.NoError(t, err)

		require.Len(t, actions[0].Comments, 1)
		assert.Equal(t, "<p>on it</p>", actions[0].Comments[0].Comment)
	})

	t.Run("a team's open actions can leave out one retro", func(t *testing.T) {
		teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('carry') RETURNING id`)
		first, second := create("earlier"), create("current")
		for _, r := range []*thunderdome.Retro{first, second} {
			_, err := d.DB.Exec(`UPDATE thunderdome.retro SET team_id = $1 WHERE id = $2`, teamID, r.ID)
			require.NoError(t, err)
			_, err = retros.CreateRetroAction(r.ID, ownerID, "from "+r.Name, "2027-03-01", "", nil)
			require.NoError(t, err)
		}

		all, count, err := retros.GetTeamRetroActions(teamID, 10, 0, false, "")
		require.NoError(t, err)
		assert.Equal(t, 2, count)
		assert.Len(t, all, 2)

		carried, count, err := retros.GetTeamRetroActions(teamID, 10, 0, false, second.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, count)
		require.Len(t, carried, 1)
		assert.Equal(t, first.ID, carried[0].RetroID)
		assert.Equal(t, "2027-03-01", carried[0].DueDate)
	})
}
