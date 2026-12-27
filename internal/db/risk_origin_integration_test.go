package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRiskOrigins(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	writer := f.person("team_user", "team_id", f.team, "MEMBER")
	teammate := f.person("team_user", "team_id", f.team, "MEMBER")
	f.exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
		f.org, writer)
	insert := func(query string, args ...any) string { return insertID(t, f.db, query, args...) }
	scope := thunderdome.RiskScope{TeamID: f.team}

	retro := insert(`INSERT INTO thunderdome.retro (name, owner_id, join_code) VALUES ('Sprint 4', $1, 'secret')
		RETURNING id`, writer)
	group := insert(`INSERT INTO thunderdome.retro_group (retro_id) VALUES ($1) RETURNING id`, retro)
	item := insert(`INSERT INTO thunderdome.retro_item (retro_id, group_id, type, content, user_id)
		VALUES ($1, $2, 'improve', 'Flaky builds', $3) RETURNING id`, retro, group, writer)

	board := insert(`INSERT INTO thunderdome.storyboard (name, owner_id) VALUES ('Checkout', $1) RETURNING id`, writer)
	goal := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
		VALUES ($1, 'g', 'a') RETURNING id`, board)
	column := insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
		VALUES ($1, $2, 'c', 'a') RETURNING id`, board, goal)
	story := insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, display_order)
		VALUES ($1, $2, $3, 'a0') RETURNING id`, board, goal, column)

	create := func(userID string, origin *thunderdome.RiskOriginInput) (*thunderdome.Risk, error) {
		input := riskInput("From a session", 3, 3)
		input.Origin = origin

		return f.risks.CreateRisk(ctx, scope, riskWriter(userID), input)
	}
	fromRetro := &thunderdome.RiskOriginInput{Type: "retro", SessionID: retro, ItemID: item}

	t.Run("a risk keeps where it came from, shown to those who can open it", func(t *testing.T) {
		risk, err := create(writer, fromRetro)
		require.NoError(t, err)

		origin, err := f.risks.GetRiskOrigin(ctx, scope, riskWriter(writer), risk.ID)
		require.NoError(t, err)
		require.NotNil(t, origin)
		assert.Equal(t, "Sprint 4", origin.Name)
		assert.Equal(t, "retro", origin.Type)
		assert.Equal(t, "/retro/"+retro, origin.Path)

		// the retro has a join code the teammate is let past only as its team's, and it has no team
		hidden, err := f.risks.GetRiskOrigin(ctx, scope, riskWriter(teammate), risk.ID)
		require.NoError(t, err)
		assert.Nil(t, hidden)
	})

	t.Run("a teammate who hasn't entered the join code can't open it", func(t *testing.T) {
		f.exec(`UPDATE thunderdome.retro SET team_id = $2 WHERE id = $1`, retro, f.team)
		risk, err := create(writer, fromRetro)
		require.NoError(t, err)

		hidden, err := f.risks.GetRiskOrigin(ctx, scope, riskWriter(teammate), risk.ID)
		require.NoError(t, err)
		assert.Nil(t, hidden)
		_, err = create(teammate, fromRetro)
		assert.ErrorIs(t, err, thunderdome.ErrRiskOriginInvalid)

		f.exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2)`, retro, teammate)
		joined, err := f.risks.GetRiskOrigin(ctx, scope, riskWriter(teammate), risk.ID)
		require.NoError(t, err)
		assert.NotNil(t, joined)
		f.exec(`DELETE FROM thunderdome.retro_user WHERE retro_id = $1 AND user_id = $2`, retro, teammate)
	})

	t.Run("a story's link opens the story", func(t *testing.T) {
		risk, err := create(writer, &thunderdome.RiskOriginInput{Type: "storyboard", SessionID: board, ItemID: story})
		require.NoError(t, err)

		origin, err := f.risks.GetRiskOrigin(ctx, scope, riskWriter(teammate), risk.ID)
		require.NoError(t, err)
		require.NotNil(t, origin)
		assert.Equal(t, "/storyboard/"+board+"?story="+story, origin.Path)

		f.exec(`DELETE FROM thunderdome.storyboard WHERE id = $1`, board)
		gone, err := f.risks.GetRiskOrigin(ctx, scope, riskWriter(writer), risk.ID)
		require.NoError(t, err)
		assert.Nil(t, gone, "the risk outlives its storyboard")
	})

	t.Run("only from a session the person can open, and what is in it", func(t *testing.T) {
		_, err := create(teammate, fromRetro)
		assert.ErrorIs(t, err, thunderdome.ErrRiskOriginInvalid)
		_, err = create(writer, &thunderdome.RiskOriginInput{Type: "retro", SessionID: retro, ItemID: story})
		assert.ErrorIs(t, err, thunderdome.ErrRiskOriginInvalid)
		_, err = create(writer, &thunderdome.RiskOriginInput{Type: "poker", SessionID: retro, ItemID: item})
		assert.ErrorIs(t, err, thunderdome.ErrRiskOriginInvalid)
	})

	t.Run("a person is offered the registers they may add to", func(t *testing.T) {
		ids := func(userID string, projects bool) []string {
			places, err := f.risks.ListRiskRegisters(ctx, userID, projects)
			require.NoError(t, err)
			found := make([]string, 0, len(places))
			for _, p := range places {
				found = append(found, p.ID)
			}

			return found
		}
		assert.Equal(t, []string{f.team}, ids(teammate, false))
		assert.Contains(t, ids(teammate, true), f.teamProject)
		admin := ids(writer, true)
		assert.Subset(t, admin, []string{f.org, f.dept, f.team, f.orgProject, f.deptProject, f.teamProject})
		assert.NotContains(t, admin, f.soloTeam)

		// a team outside any organization
		solo := f.person("team_user", "team_id", f.soloTeam, "MEMBER")
		assert.Equal(t, []string{f.soloTeam}, ids(solo, false))

		viewer := f.person("team_user", "team_id", f.team, "VIEWER")
		assert.Empty(t, ids(viewer, true))

		f.exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, 'risks')`, f.team)
		assert.Empty(t, ids(teammate, false))
	})
}
