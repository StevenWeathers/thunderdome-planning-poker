package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRiskWatching(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	writer := f.person("team_user", "team_id", f.team, "MEMBER")
	owner := f.person("team_user", "team_id", f.team, "MEMBER")
	viewer := f.person("team_user", "team_id", f.team, "VIEWER")
	leaver := f.person("team_user", "team_id", f.team, "MEMBER")
	scope := thunderdome.RiskScope{TeamID: f.team}
	asViewer := thunderdome.RiskActor{UserID: viewer}
	input := riskInput("Watched", 2, 2)
	input.OwnerID = owner
	risk, err := f.risks.CreateRisk(ctx, scope, riskWriter(writer), input)
	require.NoError(t, err)
	forget := func() { f.exec(`DELETE FROM thunderdome.notification`) }

	t.Run("anyone who can view a risk watches and unwatches it", func(t *testing.T) {
		got, err := f.risks.GetRisk(ctx, scope, asViewer, risk.ID)
		require.NoError(t, err)
		assert.False(t, got.Watching)

		require.NoError(t, f.risks.SetRiskWatch(ctx, scope, asViewer, risk.ID, true))
		require.NoError(t, f.risks.SetRiskWatch(ctx, scope, asViewer, risk.ID, true))
		got, err = f.risks.GetRisk(ctx, scope, asViewer, risk.ID)
		require.NoError(t, err)
		assert.True(t, got.Watching)

		require.NoError(t, f.risks.SetRiskWatch(ctx, scope, asViewer, risk.ID, false))
		got, err = f.risks.GetRisk(ctx, scope, asViewer, risk.ID)
		require.NoError(t, err)
		assert.False(t, got.Watching)

		assert.ErrorIs(t, f.risks.SetRiskWatch(ctx, thunderdome.RiskScope{TeamID: f.soloTeam}, asViewer, risk.ID, true),
			thunderdome.ErrRiskNotFound)
	})

	for _, id := range []string{viewer, leaver, writer, owner} {
		require.NoError(t, f.risks.SetRiskWatch(ctx, scope, riskWriter(id), risk.ID, true))
	}
	f.exec(`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2`, f.team, leaver)

	t.Run("watchers are told of comments, the owner as the owner", func(t *testing.T) {
		forget()
		require.NoError(t, f.risks.AddRiskComment(ctx, scope, riskWriter(writer), risk.ID, "<p>first</p>", ""))

		assert.Equal(t, []string{owner}, f.told(t, thunderdome.NotificationTypeRiskCommented, risk.ID))
		assert.Equal(t, []string{viewer}, f.told(t, thunderdome.NotificationTypeRiskWatchedCommented, risk.ID))
	})

	t.Run("and of rating changes, not of other edits", func(t *testing.T) {
		forget()
		edit := input
		edit.Description = "more"
		_, err := f.risks.UpdateRisk(ctx, scope, riskWriter(writer), risk.ID, edit)
		require.NoError(t, err)
		assert.Empty(t, f.told(t, thunderdome.NotificationTypeRiskRated, risk.ID))

		edit.Impact = 5
		_, err = f.risks.UpdateRisk(ctx, scope, riskWriter(writer), risk.ID, edit)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{viewer, owner}, f.told(t, thunderdome.NotificationTypeRiskRated, risk.ID))
	})

	t.Run("and of closing and reopening, once", func(t *testing.T) {
		forget()
		_, err := f.risks.SetRiskClosed(ctx, scope, riskWriter(owner), risk.ID, true)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{viewer, writer}, f.told(t, thunderdome.NotificationTypeRiskClosed, risk.ID))
		forget()
		_, err = f.risks.SetRiskClosed(ctx, scope, riskWriter(owner), risk.ID, true)
		require.NoError(t, err)
		assert.Empty(t, f.told(t, thunderdome.NotificationTypeRiskClosed, risk.ID))
		_, err = f.risks.SetRiskClosed(ctx, scope, riskWriter(writer), risk.ID, false)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{viewer, owner}, f.told(t, thunderdome.NotificationTypeRiskReopened, risk.ID))
	})
}
