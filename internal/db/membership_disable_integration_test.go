package db_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDisablingCoversWhatIsBelow(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(t *testing.T, query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	f := newProjectFixture(insert)
	orgTeam := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('direct', $1) RETURNING id`, f.org)
	orgTeamProject := insert(`INSERT INTO thunderdome.project (project_key, name, team_id)
		VALUES ('ORGT', 'org team', $1) RETURNING id`, orgTeam)
	exec(t, `UPDATE thunderdome.project SET is_public = TRUE WHERE id = ANY($1::text[]::uuid[])`,
		[]string{f.orgProject, f.deptProject})

	userID := insertUser(t, d)
	memberships := []struct{ table, column, id string }{
		{"organization_user", "organization_id", f.org},
		{"department_user", "department_id", f.dept},
		{"team_user", "team_id", f.team},
		{"team_user", "team_id", orgTeam},
		{"team_user", "team_id", f.soloTeam},
	}
	for _, m := range memberships {
		exec(t, `INSERT INTO thunderdome.`+m.table+` (`+m.column+`, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			m.id, userID)
	}

	// a role of their own on every project, which is kept whatever is disabled
	all := []string{f.orgProject, f.deptProject, f.teamProject, orgTeamProject, f.soloProject}
	for _, id := range all {
		exec(t, `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, id, userID)
	}

	set := func(t *testing.T, table, column, id string, disabled bool) {
		t.Helper()
		exec(t, `UPDATE thunderdome.`+table+` SET disabled_date = CASE WHEN $3 THEN NOW() END
			WHERE `+column+` = $1 AND user_id = $2`, id, userID, disabled)
	}
	// the teams and projects they can use, and whether the project listing agrees
	check := func(t *testing.T, teams []string, open []string) {
		t.Helper()

		var active []string
		for _, id := range []string{f.team, orgTeam, f.soloTeam} {
			var found bool
			require.NoError(t, d.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM thunderdome.active_team_user
				WHERE team_id = $1 AND user_id = $2)`, id, userID).Scan(&found))
			if found {
				active = append(active, id)
			}
		}
		assert.ElementsMatch(t, teams, active, "teams")

		listed, _, err := projects.GetUserProjects(ctx, userID, 20, 0, thunderdome.ProjectListOptions{})
		require.NoError(t, err)
		ids := make([]string, 0, len(listed))
		for _, p := range listed {
			ids = append(ids, p.ID)
		}
		assert.ElementsMatch(t, open, ids, "project list")

		for _, id := range all {
			member, role, err := projects.IsUserProjectMember(ctx, userID, id)
			require.NoError(t, err)
			assert.Equal(t, slices.Contains(open, id), member, "member of %s", id)
			if !member {
				assert.Empty(t, role)
			}
			details, err := projects.GetProjectContext(ctx, id, userID)
			require.NoError(t, err)
			assert.Equal(t, slices.Contains(open, id), details.IsDirectMember, "direct role on %s", id)
		}
	}
	everyTeam := []string{f.team, orgTeam, f.soloTeam}

	check(t, everyTeam, all)

	t.Run("organization", func(t *testing.T) {
		set(t, "organization_user", "organization_id", f.org, true)
		check(t, []string{f.soloTeam}, []string{f.soloProject})
		set(t, "organization_user", "organization_id", f.org, false)
		check(t, everyTeam, all)
	})

	t.Run("department", func(t *testing.T) {
		set(t, "department_user", "department_id", f.dept, true)
		check(t, []string{orgTeam, f.soloTeam}, []string{f.orgProject, orgTeamProject, f.soloProject})
		set(t, "department_user", "department_id", f.dept, false)
		check(t, everyTeam, all)
	})

	t.Run("team", func(t *testing.T) {
		set(t, "team_user", "team_id", f.team, true)
		check(t, []string{orgTeam, f.soloTeam}, []string{f.orgProject, f.deptProject, orgTeamProject, f.soloProject})
		set(t, "team_user", "team_id", f.team, false)
		check(t, everyTeam, all)
	})

	t.Run("team outside an organization", func(t *testing.T) {
		set(t, "team_user", "team_id", f.soloTeam, true)
		check(t, []string{f.team, orgTeam}, []string{f.orgProject, f.deptProject, f.teamProject, orgTeamProject})
		set(t, "team_user", "team_id", f.soloTeam, false)
		check(t, everyTeam, all)
	})

	t.Run("lower levels stay disabled", func(t *testing.T) {
		set(t, "team_user", "team_id", orgTeam, true)
		set(t, "department_user", "department_id", f.dept, true)
		set(t, "organization_user", "organization_id", f.org, true)
		set(t, "organization_user", "organization_id", f.org, false)
		check(t, []string{f.soloTeam}, []string{f.orgProject, f.soloProject})
		set(t, "department_user", "department_id", f.dept, false)
		check(t, []string{f.team, f.soloTeam}, []string{f.orgProject, f.deptProject, f.teamProject, f.soloProject})
		set(t, "team_user", "team_id", orgTeam, false)
		check(t, everyTeam, all)
	})

	t.Run("nothing is removed", func(t *testing.T) {
		var kept int
		require.NoError(t, d.DB.QueryRow(`SELECT
			(SELECT count(*) FROM thunderdome.team_user WHERE user_id = $1)
			+ (SELECT count(*) FROM thunderdome.project_user WHERE user_id = $1)`, userID).Scan(&kept))
		assert.Equal(t, 8, kept)
	})
}

func TestDisabledMembersDoNotTakePart(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(t *testing.T, query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	f := newProjectFixture(insert)
	userID := insertUser(t, d)
	exec(t, `INSERT INTO thunderdome.organization_user (organization_id, user_id) VALUES ($1, $2)`, f.org, userID)
	exec(t, `INSERT INTO thunderdome.department_user (department_id, user_id) VALUES ($1, $2)`, f.dept, userID)
	exec(t, `INSERT INTO thunderdome.team_user (team_id, user_id) VALUES ($1, $2)`, f.team, userID)
	exec(t, `INSERT INTO thunderdome.onboarding (team_id, user_id, title) VALUES ($1, $2, 'welcome')`, f.team, userID)

	cycle := func(scope, departmentID, teamID string) string {
		return insert(`INSERT INTO thunderdome.review_cycle (organization_id, department_id, team_id, scope, name,
				period_kind, start_date, end_date, due_dates, content)
			VALUES ($1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid, $4, 'integration', 'custom', CURRENT_DATE, CURRENT_DATE,
				'{}', '{}') RETURNING id`, f.org, departmentID, teamID, scope)
	}
	orgCycle := cycle("organization", "", "")
	deptCycle := cycle("department", f.dept, "")
	teamCycle := cycle("team", "", f.team)

	allows := func(t *testing.T, condition func(string, string) string, cycleID string) bool {
		t.Helper()
		var allowed bool
		require.NoError(t, d.DB.QueryRow(`SELECT `+condition("c", "$2::uuid")+`
			FROM thunderdome.review_cycle c WHERE c.id = $1`, cycleID, userID).Scan(&allowed))
		return allowed
	}
	check := func(t *testing.T, onboarding int, org, dept, team bool) {
		t.Helper()
		list, err := teams.OnboardingListForUser(ctx, userID)
		require.NoError(t, err)
		assert.Len(t, list, onboarding, "onboarding checklists")
		for name, condition := range map[string]func(string, string) string{"belongs": db.ReviewMember, "writes": db.ReviewWriterCurrent} {
			assert.Equal(t, []bool{org, dept, team}, []bool{
				allows(t, condition, orgCycle), allows(t, condition, deptCycle), allows(t, condition, teamCycle),
			}, "%s in the reviews of the organization, department and team", name)
		}
	}
	whileDisabled := func(t *testing.T, table string, assertions func()) {
		t.Helper()
		exec(t, `UPDATE thunderdome.`+table+` SET disabled_date = NOW() WHERE user_id = $1`, userID)
		assertions()
		exec(t, `UPDATE thunderdome.`+table+` SET disabled_date = NULL WHERE user_id = $1`, userID)
	}

	check(t, 1, true, true, true)
	whileDisabled(t, "team_user", func() { check(t, 0, true, true, false) })
	whileDisabled(t, "department_user", func() { check(t, 0, true, false, false) })
	whileDisabled(t, "organization_user", func() { check(t, 0, false, false, false) })
	check(t, 1, true, true, true)
}
