package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/objective"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/roadmap"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRiskAtRiskUpdates(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	admin := f.member("team_user", "team_id", f.team, "ADMIN")
	member := f.member("team_user", "team_id", f.team, "MEMBER")
	view := func(id string) thunderdome.ItemViewer { return thunderdome.ItemViewer{UserID: id} }
	teamScope := thunderdome.RiskScope{TeamID: f.team}
	create := func(scope thunderdome.RiskScope, title string) *thunderdome.Risk {
		r, err := f.risks.CreateRisk(ctx, scope, thunderdome.RiskActor{UserID: admin, Writer: true, Admin: true, Global: true}, riskInput(title, 4, 4))
		require.NoError(t, err)

		return r
	}
	teamRisk := create(teamScope, "Team risk")
	outside := create(thunderdome.RiskScope{TeamID: f.soloTeam}, "Outside risk")
	closed := create(teamScope, "Closed risk")
	_, err := f.risks.SetRiskClosed(ctx, teamScope, riskAdmin(admin), closed.ID, true)
	require.NoError(t, err)

	t.Run("an objective check-in at risk names the open risks behind it", func(t *testing.T) {
		objectives := &objective.Service{DB: f.db.DB, Logger: f.db.Logger}
		scope := thunderdome.ObjectiveScope{TeamID: f.team}
		input := thunderdome.ObjectiveInput{Title: "Ship", PeriodStart: "2027-01-01", PeriodEnd: "2027-03-31"}
		require.NoError(t, input.Normalize())
		o, err := objectives.CreateObjective(ctx, scope, view(admin), input)
		require.NoError(t, err)
		check := func(status string, riskIDs ...string) (*thunderdome.ObjectiveUpdate, error) {
			in := thunderdome.ObjectiveCheckIn{Status: status, RiskIDs: riskIDs}
			require.NoError(t, in.Normalize())

			return objectives.CheckIn(ctx, scope, view(admin), o.ID, in)
		}

		update, err := check(thunderdome.ObjectiveStatusAtRisk, teamRisk.ID, teamRisk.ID)
		require.NoError(t, err)
		assert.Equal(t, []string{"Team risk"}, refTitles(update.Risks))

		for _, bad := range []string{outside.ID, closed.ID} {
			_, err = check(thunderdome.ObjectiveStatusAtRisk, bad)
			assert.ErrorIs(t, err, thunderdome.ErrRiskLinkInvalid)
		}
		// only an At risk update names risks
		update, err = check(thunderdome.ObjectiveStatusOnTrack, teamRisk.ID)
		require.NoError(t, err)
		assert.Empty(t, update.Risks)

		detail, err := objectives.GetObjective(ctx, scope, view(member), o.ID)
		require.NoError(t, err)
		require.Len(t, detail.Updates, 2)
		assert.Equal(t, []string{"Team risk"}, refTitles(detail.Updates[1].Risks))

		off := &objective.Service{DB: f.db.DB, Logger: f.db.Logger, RisksOff: true}
		detail, err = off.GetObjective(ctx, scope, view(member), o.ID)
		require.NoError(t, err)
		assert.Empty(t, detail.Updates[1].Risks)
	})

	t.Run("a roadmap update at risk names them, shown to those who can view them", func(t *testing.T) {
		orgAdminID := f.member("organization_user", "organization_id", f.org, "ADMIN")
		orgMember := f.member("organization_user", "organization_id", f.org, "MEMBER")
		roadmaps := &roadmap.Service{DB: f.db.DB, Logger: f.db.Logger}
		scope := thunderdome.RoadmapScope{OrganizationID: f.org}
		r, err := roadmaps.CreateRoadmap(ctx, scope, orgAdminID, thunderdome.RoadmapInput{Name: "Plan"})
		require.NoError(t, err)

		posted, err := roadmaps.CreateRoadmapUpdate(ctx, scope, r.ID, view(orgAdminID), thunderdome.RoadmapUpdateInput{
			Health: thunderdome.RoadmapHealthAtRisk, RiskIDs: []string{teamRisk.ID},
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"Team risk"}, refTitles(posted.Risks))

		_, err = roadmaps.CreateRoadmapUpdate(ctx, scope, r.ID, view(orgAdminID), thunderdome.RoadmapUpdateInput{
			Health: thunderdome.RoadmapHealthAtRisk, RiskIDs: []string{outside.ID},
		})
		assert.ErrorIs(t, err, thunderdome.ErrRiskLinkInvalid)

		updates, err := roadmaps.ListRoadmapUpdates(ctx, scope, r.ID, view(orgMember))
		require.NoError(t, err)
		require.Len(t, updates, 1, "a refused update isn't posted")
		assert.Empty(t, updates[0].Risks, "not on the team")

		updates, err = roadmaps.ListRoadmapUpdates(ctx, scope, r.ID, view(orgAdminID))
		require.NoError(t, err)
		assert.Equal(t, []string{"Team risk"}, refTitles(updates[0].Risks))
	})
}
