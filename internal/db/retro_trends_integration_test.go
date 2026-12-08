package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestGetTeamRetroTrends(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('trends') RETURNING id`)
	otherTeamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('other') RETURNING id`)
	userA := insertUser(t, d)
	userB := insertUser(t, d)
	templateID := insertID(t, d, `SELECT id FROM thunderdome.retro_template LIMIT 1`)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER'), ($1, $3, 'MEMBER')`,
		teamID, userA, userB)
	require.NoError(t, err)

	newRetro := func(team, phase string) string {
		r, err := retros.CreateRetro(ctx, userA, team, "r", "", "", 3, "visible", false, false, false, true, templateID,
			thunderdome.RetroFlowSettings{})
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.retro SET phase = $2 WHERE id = $1`, r.ID, phase)
		require.NoError(t, err)
		return r.ID
	}

	t.Run("is empty without completed retros", func(t *testing.T) {
		newRetro(teamID, "brainstorm")

		got, err := retros.GetTeamRetroTrends(ctx, teamID, 12)

		require.NoError(t, err)
		assert.Empty(t, got.Retros)
		assert.Empty(t, got.Tags)
		assert.Equal(t, 2, got.TeamMembers)
	})

	first := newRetro(teamID, "completed")
	second := newRetro(teamID, "completed")
	newRetro(otherTeamID, "completed")
	for _, id := range []string{first, second} {
		_, err = d.DB.Exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, userA)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.retro_item (retro_id, type, content, user_id, tags)
			VALUES ($1, 'worked', 'x', $2, '{ci,docs}')`, id, userA)
		require.NoError(t, err)
	}
	_, err = d.DB.Exec(`INSERT INTO thunderdome.retro_item (retro_id, type, content, user_id, tags)
		VALUES ($1, 'improve', 'y', $2, '{once}')`, first, userB)
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.retro_action (retro_id, content, completed) VALUES ($1, 'a', true), ($1, 'b', false)`, first)
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.retro_roti (retro_id, user_id, score) VALUES ($1, $2, 4), ($1, $3, 5)`, first, userA, userB)
	require.NoError(t, err)

	got, err := retros.GetTeamRetroTrends(ctx, teamID, 12)
	require.NoError(t, err)

	t.Run("covers only completed retros of the team, oldest first", func(t *testing.T) {
		require.Len(t, got.Retros, 2)
		assert.Equal(t, first, got.Retros[0].RetroID)
		assert.Equal(t, second, got.Retros[1].RetroID)
	})
	t.Run("counts contributors, items, actions and ROTI", func(t *testing.T) {
		p := got.Retros[0]
		assert.Equal(t, 2, p.Participants)
		assert.Equal(t, map[string]int{"worked": 1, "improve": 1}, p.ItemsByColumn)
		assert.Equal(t, 2, p.ActionsTotal)
		assert.Equal(t, 1, p.ActionsDone)
		assert.InDelta(t, 4.5, p.RotiAverage, 0.001)
		assert.Equal(t, 2, p.RotiCount)
		assert.Equal(t, 1, got.Retros[1].Participants)
		assert.Zero(t, got.Retros[1].RotiAverage)
	})
	t.Run("lists tags used in several retros only", func(t *testing.T) {
		require.Len(t, got.Tags, 2)
		assert.Equal(t, "ci", got.Tags[0].Tag)
		assert.Equal(t, 2, got.Tags[0].Retros)
		assert.Equal(t, 2, got.Tags[0].Items)
	})
	t.Run("keeps the latest retros when limited", func(t *testing.T) {
		limited, err := retros.GetTeamRetroTrends(ctx, teamID, 1)

		require.NoError(t, err)
		require.Len(t, limited.Retros, 1)
		assert.Empty(t, limited.Tags)
	})
}
