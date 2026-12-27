package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var openRisks = thunderdome.RiskFilter{State: thunderdome.RiskStateOpen, Projects: true}

func TestRiskRollUp(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	orgAdmin := f.member("organization_user", "organization_id", f.org, "ADMIN")
	orgMember := f.member("organization_user", "organization_id", f.org, "MEMBER")
	deptMember := f.member("department_user", "department_id", f.dept, "MEMBER")
	teamMember := f.member("team_user", "team_id", f.team, "MEMBER")

	scopes := map[string]thunderdome.RiskScope{
		"org":          {OrganizationID: f.org},
		"dept":         {DepartmentID: f.dept},
		"team":         {TeamID: f.team},
		"org project":  {ProjectID: f.orgProject},
		"dept project": {ProjectID: f.deptProject},
		"team project": {ProjectID: f.teamProject},
		"solo project": {ProjectID: f.soloProject},
	}
	for title, scope := range scopes {
		_, err := f.risks.CreateRisk(ctx, scope, riskAdmin(orgAdmin), riskInput(title, 1, 1))
		require.NoError(t, err)
	}

	titles := func(t *testing.T, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
		filter thunderdome.RiskFilter) []string {
		list, err := f.risks.ListRisks(ctx, scope, actor, filter)
		require.NoError(t, err)
		found := make([]string, 0, len(list.Risks))
		for _, r := range list.Risks {
			found = append(found, r.Title)
			assert.Equal(t, r.Title != scopeTitle(scope, scopes), r.RolledUp, r.Title)
		}

		return found
	}

	tests := []struct {
		name  string
		scope string
		actor thunderdome.RiskActor
		want  []string
	}{
		{"organization admin sees all below", "org", riskAdmin(orgAdmin),
			[]string{"org", "dept", "team", "org project", "dept project", "team project"}},
		{"organization member sees only what they can read", "org", riskWriter(orgMember), []string{"org"}},
		{"department member", "dept", riskWriter(deptMember), []string{"dept"}},
		{"department from its admin", "dept", riskAdmin(orgAdmin),
			[]string{"dept", "team", "dept project", "team project"}},
		{"team member", "team", riskWriter(teamMember), []string{"team", "team project"}},
		{"application admin", "org",
			thunderdome.RiskActor{UserID: addSoloTeamMember(f), Writer: true, Admin: true, Global: true},
			[]string{"org", "dept", "team", "org project", "dept project", "team project"}},
		{"a project rolls nothing up", "team project", riskWriter(teamMember), []string{"team project"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ElementsMatch(t, tt.want, titles(t, scopes[tt.scope], tt.actor, openRisks))
		})
	}

	t.Run("without Projects no project risks roll up", func(t *testing.T) {
		filter := openRisks
		filter.Projects = false
		assert.ElementsMatch(t, []string{"org", "dept", "team"},
			titles(t, scopes["org"], riskAdmin(orgAdmin), filter))
	})

	t.Run("rolled up rows say where they come from and are changed there", func(t *testing.T) {
		list, err := f.risks.ListRisks(ctx, scopes["org"], riskAdmin(orgAdmin), openRisks)
		require.NoError(t, err)
		for _, r := range list.Risks {
			if r.Title == "dept" {
				assert.Equal(t, thunderdome.RiskSource{
					Kind: "department", ID: f.dept, Name: "integration", OrganizationID: f.org,
				}, r.Source)
				assert.False(t, r.CanEdit || r.CanReopen || r.CanDelete || r.CanMove)
			}
			if r.Title == "org" {
				assert.True(t, r.CanEdit && r.CanMove)
			}
		}
	})
}

func scopeTitle(scope thunderdome.RiskScope, scopes map[string]thunderdome.RiskScope) string {
	for title, s := range scopes {
		if s == scope {
			return title
		}
	}

	return ""
}

func addSoloTeamMember(f riskFixture) string {
	return f.member("team_user", "team_id", f.soloTeam, "MEMBER")
}

func TestRiskMove(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	orgAdmin := f.member("organization_user", "organization_id", f.org, "ADMIN")
	teamAdmin := f.member("team_user", "team_id", f.team, "ADMIN")
	teamMember := f.member("team_user", "team_id", f.team, "MEMBER")
	team := thunderdome.RiskScope{TeamID: f.team}
	org := thunderdome.RiskScope{OrganizationID: f.org}

	create := func(t *testing.T, scope thunderdome.RiskScope, owner string) string {
		input := riskInput("Move me", 2, 2)
		input.OwnerID = owner
		r, err := f.risks.CreateRisk(ctx, scope, riskAdmin(orgAdmin), input)
		require.NoError(t, err)

		return r.ID
	}

	t.Run("an admin of both moves it, keeping an owner who is eligible there", func(t *testing.T) {
		for _, target := range []thunderdome.RiskScope{
			org, {DepartmentID: f.dept}, {ProjectID: f.teamProject}, {ProjectID: f.orgProject},
		} {
			id := create(t, team, orgAdmin)
			require.NoError(t, f.risks.MoveRisk(ctx, team, riskAdmin(orgAdmin), id, target))
			moved, err := f.risks.GetRisk(ctx, target, riskAdmin(orgAdmin), id)
			require.NoError(t, err)
			assert.Equal(t, orgAdmin, moved.OwnerID)
			_, err = f.risks.GetRisk(ctx, team, riskAdmin(orgAdmin), id)
			assert.ErrorIs(t, err, thunderdome.ErrRiskNotFound)
		}
	})

	t.Run("an owner not eligible at the destination is cleared", func(t *testing.T) {
		id := create(t, team, teamMember)
		require.NoError(t, f.risks.MoveRisk(ctx, team, riskAdmin(orgAdmin), id, org))
		moved, err := f.risks.GetRisk(ctx, org, riskAdmin(orgAdmin), id)
		require.NoError(t, err)
		assert.Empty(t, moved.OwnerID)
	})

	t.Run("it needs admin rights on both ends", func(t *testing.T) {
		id := create(t, team, "")
		assert.ErrorIs(t, f.risks.MoveRisk(ctx, team, riskWriter(teamMember), id, org), thunderdome.ErrRiskForbidden)
		assert.ErrorIs(t, f.risks.MoveRisk(ctx, team, riskAdmin(teamAdmin), id, org), thunderdome.ErrRiskForbidden)
		require.NoError(t,
			f.risks.MoveRisk(ctx, team, riskAdmin(teamAdmin), id, thunderdome.RiskScope{ProjectID: f.teamProject}))
	})

	t.Run("only within one organization", func(t *testing.T) {
		otherOrg := insertID(t, f.db, `INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)
		id := create(t, team, "")
		global := thunderdome.RiskActor{UserID: orgAdmin, Writer: true, Admin: true, Global: true}
		for _, target := range []thunderdome.RiskScope{
			{OrganizationID: otherOrg}, {TeamID: f.soloTeam}, {ProjectID: f.soloProject}, team, {},
		} {
			assert.ErrorIs(t, f.risks.MoveRisk(ctx, team, global, id, target), thunderdome.ErrRiskMoveInvalid)
		}
	})

	t.Run("an archived project takes none", func(t *testing.T) {
		f.exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, f.deptProject)
		id := create(t, team, "")
		assert.ErrorIs(t, f.risks.MoveRisk(ctx, team, riskAdmin(orgAdmin), id,
			thunderdome.RiskScope{ProjectID: f.deptProject}), thunderdome.ErrRiskMoveInvalid)
	})

	t.Run("the destinations offered are those the person administers", func(t *testing.T) {
		id := create(t, team, "")
		targets, err := f.risks.ListRiskMoveTargets(ctx, team, riskAdmin(teamAdmin), id, true)
		require.NoError(t, err)
		ids := make([]string, 0, len(targets))
		for _, target := range targets {
			ids = append(ids, target.ID)
		}
		assert.ElementsMatch(t, []string{f.teamProject}, ids)

		targets, err = f.risks.ListRiskMoveTargets(ctx, team, riskAdmin(orgAdmin), id, false)
		require.NoError(t, err)
		kinds := make([]string, 0, len(targets))
		for _, target := range targets {
			kinds = append(kinds, target.Kind)
		}
		assert.ElementsMatch(t, []string{"organization", "department"}, kinds)
	})
}
