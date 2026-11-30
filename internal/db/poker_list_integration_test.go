package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestPokerListsIncludeVotingMode(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{DB: d.DB, Logger: d.Logger}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	userID := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('integration') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('INT', 'integration', $1) RETURNING id`,
		teamID)
	scaleID := insertID(t, d, `SELECT id FROM thunderdome.estimation_scale WHERE name = 'Thunderdome Default'`)

	want := map[string]string{}
	for _, mode := range []string{thunderdome.PokerVotingModeSync, thunderdome.PokerVotingModeAsync} {
		game, err := games.TeamCreateGame(ctx, teamID, userID, mode, scaleID, []string{"1"}, nil,
			false, "ceil", "", "", false, mode, thunderdome.PokerVoteTimer{})
		require.NoError(t, err)
		require.NoError(t, projects.AssociatePoker(ctx, projectID, game.ID))
		want[game.ID] = mode
	}
	modes := func(list []*thunderdome.Poker) map[string]string {
		result := map[string]string{}
		for _, game := range list {
			result[game.ID] = game.VotingMode
		}

		return result
	}

	t.Run("a user's games", func(t *testing.T) {
		list, _, err := games.GetGamesByUser(userID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, want, modes(list))
	})

	t.Run("a team's games", func(t *testing.T) {
		list, _ := teams.TeamPokerList(ctx, teamID, 10, 0)
		assert.Equal(t, want, modes(list))
	})

	t.Run("a project's games", func(t *testing.T) {
		list, err := projects.ListPokerGames(ctx, projectID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, want, modes(list))
	})
}
