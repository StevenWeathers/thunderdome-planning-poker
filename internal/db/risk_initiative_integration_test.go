package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/objective"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func refTitles(refs []*thunderdome.RiskRef) []string {
	titles := make([]string, 0, len(refs))
	for _, r := range refs {
		titles = append(titles, r.Title)
	}

	return titles
}

func TestRiskInitiatives(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	admin := f.member("organization_user", "organization_id", f.org, "ADMIN")
	orgMember := f.member("organization_user", "organization_id", f.org, "MEMBER")
	teamWriter := f.member("team_user", "team_id", f.team, "MEMBER")
	objectives := &objective.Service{DB: f.db.DB, Logger: f.db.Logger}
	viewerOf := func(id string) thunderdome.ItemViewer { return thunderdome.ItemViewer{UserID: id} }

	org := thunderdome.InitiativeScope{OrganizationID: f.org}
	initiative, err := objectives.CreateInitiative(ctx, org, viewerOf(admin), thunderdome.InitiativeInput{
		Title: "Replace billing", StartDate: "2027-01-01", EndDate: "2027-03-01",
		Status: thunderdome.InitiativeStatusOnTrack,
	})
	require.NoError(t, err)

	create := func(scope thunderdome.RiskScope, title string) *thunderdome.Risk {
		r, err := f.risks.CreateRisk(ctx, scope, riskAdmin(admin), riskInput(title, 4, 4))
		require.NoError(t, err)

		return r
	}
	teamScope := thunderdome.RiskScope{TeamID: f.team}
	teamRisk := create(teamScope, "Team risk")
	orgRisk := create(thunderdome.RiskScope{OrganizationID: f.org}, "Org risk")
	outside := create(thunderdome.RiskScope{TeamID: f.soloTeam}, "Outside risk")

	t.Run("an initiative links the risks below its owner that the person can view", func(t *testing.T) {
		require.NoError(t, objectives.LinkInitiativeRisk(ctx, org, viewerOf(admin), initiative.ID, teamRisk.ID))
		require.NoError(t, objectives.LinkInitiativeRisk(ctx, org, viewerOf(admin), initiative.ID, orgRisk.ID))
		require.NoError(t, objectives.LinkInitiativeRisk(ctx, org, viewerOf(admin), initiative.ID, orgRisk.ID))
		assert.ErrorIs(t, objectives.LinkInitiativeRisk(ctx, org, viewerOf(admin), initiative.ID, outside.ID),
			thunderdome.ErrRiskLinkInvalid)

		all, err := objectives.ListInitiativeRisks(ctx, org, viewerOf(admin), initiative.ID)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"Team risk", "Org risk"}, refTitles(all))

		// an organization member who isn't on the team sees only the organization's
		some, err := objectives.ListInitiativeRisks(ctx, org, viewerOf(orgMember), initiative.ID)
		require.NoError(t, err)
		require.Equal(t, []string{"Org risk"}, refTitles(some))
		assert.Equal(t, "organization", some[0].Source.Kind)
		assert.Equal(t, 16, some[0].Score)
	})

	t.Run("a risk shows the initiatives the person can view", func(t *testing.T) {
		seen, err := f.risks.ListRiskInitiatives(ctx, teamScope, riskWriter(teamWriter), teamRisk.ID)
		require.NoError(t, err)
		require.Len(t, seen.Items, 1)
		assert.Equal(t, "Replace billing", seen.Items[0].Title)
		assert.Equal(t, f.org, seen.Items[0].OrganizationID)
		assert.True(t, seen.CanLink)

		// the team writer isn't in the organization, so can't open its initiative
		f.exec(`DELETE FROM thunderdome.organization_user WHERE user_id = $1`, teamWriter)
	})

	t.Run("linked and unlinked from the risk by those who may edit it", func(t *testing.T) {
		member := f.member("organization_user", "organization_id", f.org, "MEMBER")
		f.exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, member)
		viewer := f.member("team_user", "team_id", f.team, "VIEWER")

		assert.ErrorIs(t, f.risks.UnlinkRiskInitiative(ctx, teamScope, thunderdome.RiskActor{UserID: viewer},
			teamRisk.ID, initiative.ID), thunderdome.ErrRiskForbidden)
		require.NoError(t, f.risks.UnlinkRiskInitiative(ctx, teamScope, riskWriter(member), teamRisk.ID, initiative.ID))

		found, err := f.risks.ListRiskInitiativeCandidates(ctx, teamScope, riskWriter(member), teamRisk.ID, "bill")
		require.NoError(t, err)
		require.Len(t, found, 1)
		require.NoError(t, f.risks.LinkRiskInitiative(ctx, teamScope, riskWriter(member), teamRisk.ID, initiative.ID))

		found, err = f.risks.ListRiskInitiativeCandidates(ctx, teamScope, riskWriter(member), teamRisk.ID, "")
		require.NoError(t, err)
		assert.Empty(t, found)
	})

	t.Run("a move drops the links of initiatives that no longer hold the risk", func(t *testing.T) {
		department, err := objectives.CreateInitiative(ctx, thunderdome.InitiativeScope{DepartmentID: f.dept},
			viewerOf(admin), thunderdome.InitiativeInput{
				Title: "Department effort", StartDate: "2027-01-01", EndDate: "2027-03-01",
				Status: thunderdome.InitiativeStatusOnTrack,
			})
		require.NoError(t, err)
		require.NoError(t, objectives.LinkInitiativeRisk(ctx, thunderdome.InitiativeScope{DepartmentID: f.dept},
			viewerOf(admin), department.ID, teamRisk.ID))

		targets, err := f.risks.ListRiskMoveTargets(ctx, teamScope, riskAdmin(admin), teamRisk.ID, true)
		require.NoError(t, err)
		for _, target := range targets {
			if target.ID == f.org {
				assert.Equal(t, 1, target.InitiativesRemoved)
			}
		}
		require.NoError(t, f.risks.MoveRisk(ctx, teamScope, riskAdmin(admin), teamRisk.ID,
			thunderdome.RiskScope{OrganizationID: f.org}))

		left, err := objectives.ListInitiativeRisks(ctx, thunderdome.InitiativeScope{DepartmentID: f.dept},
			viewerOf(admin), department.ID)
		require.NoError(t, err)
		assert.Empty(t, left)
	})
}
