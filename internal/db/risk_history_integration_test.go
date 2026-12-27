package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRiskRatings(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	writer := f.member("team_user", "team_id", f.team, "MEMBER")
	f.exec(`UPDATE thunderdome.users SET name = 'Freya Stone' WHERE id = $1`, writer)
	viewer := f.member("team_user", "team_id", f.team, "VIEWER")
	scope := thunderdome.RiskScope{TeamID: f.team}

	made, err := f.risks.CreateRisk(ctx, scope, riskWriter(writer), riskInput("Outage", 2, 3))
	require.NoError(t, err)
	// only a change of rating is history
	_, err = f.risks.UpdateRisk(ctx, scope, riskWriter(writer), made.ID, riskInput("Outage renamed", 2, 3))
	require.NoError(t, err)
	_, err = f.risks.UpdateRisk(ctx, scope, riskWriter(writer), made.ID, riskInput("Outage", 4, 3))
	require.NoError(t, err)

	ratings, err := f.risks.ListRiskRatings(ctx, scope, thunderdome.RiskActor{UserID: viewer}, made.ID)
	require.NoError(t, err)
	require.Len(t, ratings, 2)
	assert.Equal(t, []int{12, 6}, []int{ratings[0].Score, ratings[1].Score})
	assert.Equal(t, thunderdome.RiskBandMedium, ratings[0].Band)
	assert.Equal(t, 4, ratings[0].Likelihood)
	assert.Equal(t, "Freya Stone", ratings[0].UserName)
	assert.False(t, ratings[0].CreatedAt.IsZero())

	_, err = f.risks.ListRiskRatings(ctx, thunderdome.RiskScope{TeamID: f.soloTeam}, riskAdmin(writer), made.ID)
	assert.ErrorIs(t, err, thunderdome.ErrRiskNotFound)
}
