package db_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/risk"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type riskFixture struct {
	projectFixture
	risks *risk.Service
	db    *db.Service
	exec  func(query string, args ...any)
	// member adds a new user to what the table names, with the role
	member func(table string, column string, id string, role string) string
}

func newRiskFixture(t *testing.T) riskFixture {
	d := testDB(t)
	f := riskFixture{
		projectFixture: newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) }),
		risks:          &risk.Service{DB: d.DB, Logger: d.Logger},
		db:             d,
	}
	f.exec = func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f.member = func(table string, column string, id string, role string) string {
		userID := insertUser(t, d)
		f.exec(`INSERT INTO thunderdome.`+table+` (`+column+`, user_id, role) VALUES ($1, $2, $3)`, id, userID, role)

		return userID
	}

	return f
}

func riskInput(title string, likelihood int, impact int) thunderdome.RiskInput {
	return thunderdome.RiskInput{Title: title, Likelihood: likelihood, Impact: impact}
}

func riskWriter(userID string) thunderdome.RiskActor {
	return thunderdome.RiskActor{UserID: userID, Writer: true}
}

func riskAdmin(userID string) thunderdome.RiskActor {
	return thunderdome.RiskActor{UserID: userID, Writer: true, Admin: true}
}

// own is the risks of a list registered in the scope listed, without those rolled up into it
func own(list *thunderdome.RiskList) []*thunderdome.Risk {
	return slices.DeleteFunc(slices.Clone(list.Risks), func(r *thunderdome.Risk) bool { return r.RolledUp })
}

func TestRiskRegister(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	teamMember := f.member("team_user", "team_id", f.team, "MEMBER")
	scope := thunderdome.RiskScope{TeamID: f.team}

	t.Run("each kind of owner keeps its own risks", func(t *testing.T) {
		scopes := []thunderdome.RiskScope{
			{OrganizationID: f.org}, {DepartmentID: f.dept}, {TeamID: f.soloTeam}, {ProjectID: f.teamProject},
		}
		made := make([]*thunderdome.Risk, len(scopes))
		for i, s := range scopes {
			r, err := f.risks.CreateRisk(ctx, s, riskAdmin(teamMember), riskInput("Outage", 2, 3))
			require.NoError(t, err)
			made[i] = r
		}
		for i, s := range scopes {
			list, err := f.risks.ListRisks(ctx, s, riskAdmin(teamMember), openRisks)
			require.NoError(t, err)
			held := own(list)
			require.Len(t, held, 1)
			assert.Equal(t, made[i].ID, held[0].ID)

			other := made[(i+1)%len(made)].ID
			_, err = f.risks.GetRisk(ctx, s, riskAdmin(teamMember), other)
			assert.ErrorIs(t, err, thunderdome.ErrRiskNotFound)
			_, err = f.risks.UpdateRisk(ctx, s, riskAdmin(teamMember), other, riskInput("Mine", 1, 1))
			assert.ErrorIs(t, err, thunderdome.ErrRiskNotFound)
			assert.ErrorIs(t, f.risks.DeleteRisk(ctx, s, riskAdmin(teamMember), other), thunderdome.ErrRiskNotFound)
		}
	})

	t.Run("risks are listed by score, banded, and closed ones left out until asked for", func(t *testing.T) {
		low, err := f.risks.CreateRisk(ctx, scope, riskWriter(teamMember), riskInput("Low", 1, 4))
		require.NoError(t, err)
		high, err := f.risks.CreateRisk(ctx, scope, riskWriter(teamMember), thunderdome.RiskInput{
			Title: "High", Likelihood: 3, Impact: 5, Description: "why", Response: thunderdome.RiskResponseMitigate,
			MitigationPlan: "plan", ReviewDate: "2027-01-02",
		})
		require.NoError(t, err)
		medium, err := f.risks.CreateRisk(ctx, scope, riskWriter(teamMember), riskInput("Medium", 5, 1))
		require.NoError(t, err)

		list, err := f.risks.ListRisks(ctx, scope, riskWriter(teamMember), openRisks)
		require.NoError(t, err)
		list.Risks = own(list)
		require.Len(t, list.Risks, 3)
		assert.True(t, list.CanAdd)
		assert.Equal(t, []string{high.ID, medium.ID, low.ID},
			[]string{list.Risks[0].ID, list.Risks[1].ID, list.Risks[2].ID})
		assert.Equal(t, 15, list.Risks[0].Score)
		assert.Equal(t, thunderdome.RiskBandHigh, list.Risks[0].Band)
		assert.Equal(t, thunderdome.RiskBandMedium, list.Risks[1].Band)
		assert.Equal(t, thunderdome.RiskBandLow, list.Risks[2].Band)
		assert.Equal(t, "2027-01-02", list.Risks[0].ReviewDate)
		assert.Equal(t, "plan", list.Risks[0].MitigationPlan)

		closed, err := f.risks.SetRiskClosed(ctx, scope, riskWriter(teamMember), high.ID, true)
		require.NoError(t, err)
		require.NotNil(t, closed.ClosedAt)
		assert.Equal(t, "integration", closed.ClosedByName)

		open, err := f.risks.ListRisks(ctx, scope, riskWriter(teamMember), openRisks)
		require.NoError(t, err)
		assert.Len(t, own(open), 2)
		done, err := f.risks.ListRisks(ctx, scope, riskWriter(teamMember), thunderdome.RiskFilter{State: thunderdome.RiskStateClosed})
		require.NoError(t, err)
		require.Len(t, own(done), 1)
		assert.Equal(t, high.ID, own(done)[0].ID)
		all, err := f.risks.ListRisks(ctx, scope, riskWriter(teamMember), thunderdome.RiskFilter{State: thunderdome.RiskStateAll})
		require.NoError(t, err)
		assert.Len(t, own(all), 3)

		reopened, err := f.risks.SetRiskClosed(ctx, scope, riskWriter(teamMember), high.ID, false)
		require.NoError(t, err)
		assert.Nil(t, reopened.ClosedAt)
		assert.Empty(t, reopened.ClosedByName)
	})
}

func TestRiskPermissions(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	orgAdmin := f.member("organization_user", "organization_id", f.org, "ADMIN")
	orgMember := f.member("organization_user", "organization_id", f.org, "MEMBER")
	other := f.member("organization_user", "organization_id", f.org, "MEMBER")
	org := thunderdome.RiskScope{OrganizationID: f.org}
	team := thunderdome.RiskScope{TeamID: f.team}

	t.Run("only admins add at organization scope, and an owner edits and closes theirs", func(t *testing.T) {
		_, err := f.risks.CreateRisk(ctx, org, riskWriter(orgMember), riskInput("Nope", 1, 1))
		assert.ErrorIs(t, err, thunderdome.ErrRiskForbidden)

		input := riskInput("Audit", 2, 2)
		input.OwnerID = orgMember
		made, err := f.risks.CreateRisk(ctx, org, riskAdmin(orgAdmin), input)
		require.NoError(t, err)

		input.Title = "Audit slips"
		_, err = f.risks.UpdateRisk(ctx, org, riskWriter(other), made.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrRiskForbidden)
		_, err = f.risks.SetRiskClosed(ctx, org, riskWriter(other), made.ID, true)
		assert.ErrorIs(t, err, thunderdome.ErrRiskForbidden)

		mine, err := f.risks.UpdateRisk(ctx, org, riskWriter(orgMember), made.ID, input)
		require.NoError(t, err)
		assert.Equal(t, "Audit slips", mine.Title)
		assert.True(t, mine.CanEdit)
		assert.False(t, mine.CanReopen)
		assert.False(t, mine.CanDelete)
		_, err = f.risks.UpdateRisk(ctx, org,
			thunderdome.RiskActor{UserID: orgMember}, made.ID, input)
		assert.ErrorIs(t, err, thunderdome.ErrRiskForbidden, "a viewer changes nothing")

		_, err = f.risks.SetRiskClosed(ctx, org, riskWriter(orgMember), made.ID, true)
		require.NoError(t, err)
		_, err = f.risks.SetRiskClosed(ctx, org, riskWriter(orgMember), made.ID, false)
		assert.ErrorIs(t, err, thunderdome.ErrRiskForbidden)
		assert.ErrorIs(t, f.risks.DeleteRisk(ctx, org, riskWriter(orgMember), made.ID), thunderdome.ErrRiskForbidden)
		require.NoError(t, f.risks.DeleteRisk(ctx, org, riskAdmin(orgAdmin), made.ID))
	})

	t.Run("the creator of a risk may delete it", func(t *testing.T) {
		made, err := f.risks.CreateRisk(ctx, team, riskWriter(orgMember), riskInput("Mine", 1, 1))
		require.NoError(t, err)
		assert.True(t, made.CanDelete)
		assert.ErrorIs(t, f.risks.DeleteRisk(ctx, team, riskWriter(other), made.ID), thunderdome.ErrRiskForbidden)
		require.NoError(t, f.risks.DeleteRisk(ctx, team, riskWriter(orgMember), made.ID))
	})
}

func TestRiskOwners(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	orgAdmin := f.member("organization_user", "organization_id", f.org, "ADMIN")
	orgMember := f.member("organization_user", "organization_id", f.org, "MEMBER")
	orgViewer := f.member("organization_user", "organization_id", f.org, "VIEWER")
	deptAdmin := f.member("department_user", "department_id", f.dept, "ADMIN")
	deptMember := f.member("department_user", "department_id", f.dept, "MEMBER")
	teamMember := f.member("team_user", "team_id", f.team, "MEMBER")
	teamViewer := f.member("team_user", "team_id", f.team, "VIEWER")
	projectMember := f.member("project_user", "project_id", f.teamProject, "MEMBER")
	projectViewer := f.member("project_user", "project_id", f.teamProject, "VIEWER")
	everyone := []string{
		orgAdmin, orgMember, orgViewer, deptAdmin, deptMember, teamMember, teamViewer, projectMember, projectViewer,
	}

	tests := []struct {
		name     string
		scope    thunderdome.RiskScope
		eligible []string
	}{
		{"organization", thunderdome.RiskScope{OrganizationID: f.org}, []string{orgAdmin, orgMember}},
		{"department", thunderdome.RiskScope{DepartmentID: f.dept}, []string{orgAdmin, deptAdmin, deptMember}},
		{"team", thunderdome.RiskScope{TeamID: f.team}, []string{orgAdmin, deptAdmin, teamMember}},
		{"project", thunderdome.RiskScope{ProjectID: f.teamProject},
			[]string{orgAdmin, deptAdmin, teamMember, projectMember}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owners, err := f.risks.ListRiskOwners(ctx, tt.scope)
			require.NoError(t, err)
			ids := make([]string, 0, len(owners))
			for _, o := range owners {
				ids = append(ids, o.ID)
			}
			assert.ElementsMatch(t, tt.eligible, ids)

			for _, user := range everyone {
				input := riskInput("Owned", 1, 1)
				input.OwnerID = user
				_, err := f.risks.CreateRisk(ctx, tt.scope, riskAdmin(orgAdmin), input)
				if assert.ObjectsAreEqual(true, holds(tt.eligible, user)) {
					assert.NoError(t, err)
				} else {
					assert.ErrorIs(t, err, thunderdome.ErrRiskOwnerInvalid)
				}
			}
		})
	}

	t.Run("an owner who leaves stays, marked, and other edits still save", func(t *testing.T) {
		scope := thunderdome.RiskScope{TeamID: f.team}
		leaver := f.member("team_user", "team_id", f.team, "MEMBER")
		input := riskInput("Left behind", 4, 4)
		input.OwnerID = leaver
		made, err := f.risks.CreateRisk(ctx, scope, riskAdmin(orgAdmin), input)
		require.NoError(t, err)
		assert.True(t, made.OwnerHasAccess)

		f.exec(`UPDATE thunderdome.team_user SET disabled_date = NOW() WHERE team_id = $1 AND user_id = $2`,
			f.team, leaver)
		input.Title = "Still theirs"
		saved, err := f.risks.UpdateRisk(ctx, scope, riskAdmin(orgAdmin), made.ID, input)
		require.NoError(t, err)
		assert.Equal(t, leaver, saved.OwnerID)
		assert.False(t, saved.OwnerHasAccess)

		f.exec(`DELETE FROM thunderdome.users WHERE id = $1`, leaver)
		cleared, err := f.risks.GetRisk(ctx, scope, riskAdmin(orgAdmin), made.ID)
		require.NoError(t, err)
		assert.Empty(t, cleared.OwnerID)
	})

	t.Run("deleting what registers risks deletes them", func(t *testing.T) {
		_, err := f.risks.CreateRisk(ctx, thunderdome.RiskScope{TeamID: f.soloTeam}, riskAdmin(orgAdmin),
			riskInput("Gone", 1, 1))
		require.NoError(t, err)
		f.exec(`DELETE FROM thunderdome.team WHERE id = $1`, f.soloTeam)
		list, err := f.risks.ListRisks(ctx, thunderdome.RiskScope{TeamID: f.soloTeam}, riskAdmin(orgAdmin),
			thunderdome.RiskFilter{State: thunderdome.RiskStateAll})
		require.NoError(t, err)
		assert.Empty(t, list.Risks)
	})
}

func holds(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}

	return false
}

func TestArchivedProjectRisksAreReadOnly(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	orgAdmin := f.member("organization_user", "organization_id", f.org, "ADMIN")
	scope := thunderdome.RiskScope{ProjectID: f.teamProject}
	made, err := f.risks.CreateRisk(ctx, scope, riskAdmin(orgAdmin), riskInput("Frozen", 1, 1))
	require.NoError(t, err)

	f.exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, f.teamProject)

	list, err := f.risks.ListRisks(ctx, scope, riskAdmin(orgAdmin), openRisks)
	require.NoError(t, err)
	assert.False(t, list.CanAdd)
	require.Len(t, list.Risks, 1)
	assert.False(t, list.Risks[0].CanEdit)
	assert.False(t, list.Risks[0].CanReopen)
	assert.False(t, list.Risks[0].CanDelete)
	_, err = f.risks.SetRiskClosed(ctx, scope, riskAdmin(orgAdmin), made.ID, true)
	assert.ErrorIs(t, err, thunderdome.ErrRiskForbidden)
}
