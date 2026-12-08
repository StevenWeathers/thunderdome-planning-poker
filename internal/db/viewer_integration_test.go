package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/healthcheck"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestViewerRole(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	orgUser := func(role string) string {
		id := insertUser(t, d)
		exec(`UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = $1`, id)
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
			orgID, id, role)
		return id
	}
	newTeam := func() string {
		return insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('integration', $1)
			RETURNING id`, orgID)
	}
	addToTeam := func(teamID string, userID string, role string) {
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`, teamID, userID, role)
	}

	teamID := newTeam()
	viewerID, memberID := orgUser("MEMBER"), orgUser("MEMBER")
	addToTeam(teamID, viewerID, "VIEWER")
	addToTeam(teamID, memberID, "MEMBER")

	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	role := func(userID string, projectID string) string {
		t.Helper()
		_, role, err := projects.IsUserProjectMember(ctx, userID, projectID)
		require.NoError(t, err)
		return role
	}
	orgProject := func(public bool) string {
		return insertID(t, d, `INSERT INTO thunderdome.project (organization_id, project_key, name, is_public)
			VALUES ($1, 'V' || upper(substr(md5(random()::text), 1, 7)), 'integration', $2) RETURNING id`, orgID, public)
	}

	t.Run("project roles allow viewers", func(t *testing.T) {
		projectID := orgProject(false)
		require.NoError(t, projects.ProjectAddUser(ctx, projectID, viewerID, "VIEWER"))
		_, err := projects.ProjectInviteUser(ctx, projectID, "viewer@example.com", "VIEWER")
		require.NoError(t, err)

		assert.Equal(t, "VIEWER", role(viewerID, projectID))
	})

	t.Run("team viewers view the team's project", func(t *testing.T) {
		projectID := insertID(t, d, `INSERT INTO thunderdome.project (team_id, project_key, name)
			VALUES ($1, 'V' || upper(substr(md5(random()::text), 1, 7)), 'integration') RETURNING id`, teamID)

		assert.Equal(t, "VIEWER", role(viewerID, projectID))
		assert.Equal(t, "MEMBER", role(memberID, projectID))
	})

	t.Run("the most specific role wins in a public project", func(t *testing.T) {
		projectID := orgProject(true)
		orgViewerID := orgUser("VIEWER")
		assert.Equal(t, "VIEWER", role(orgViewerID, projectID))

		takingPart := newTeam()
		exec(`INSERT INTO thunderdome.project_team (project_id, team_id) VALUES ($1, $2)`, projectID, takingPart)
		addToTeam(takingPart, orgViewerID, "MEMBER")
		assert.Equal(t, "MEMBER", role(orgViewerID, projectID))

		require.NoError(t, projects.ProjectAddUser(ctx, projectID, orgViewerID, "VIEWER"))
		assert.Equal(t, "VIEWER", role(orgViewerID, projectID), "a role on the project itself is the most specific")
	})

	t.Run("viewers of a team taking part view a private project", func(t *testing.T) {
		projectID := orgProject(false)
		takingPart, userID := newTeam(), orgUser("MEMBER")
		exec(`INSERT INTO thunderdome.project_team (project_id, team_id) VALUES ($1, $2)`, projectID, takingPart)
		addToTeam(takingPart, userID, "VIEWER")

		assert.Equal(t, "VIEWER", role(userID, projectID))
		teams, err := projects.GetProjectTeams(ctx, projectID, userID)
		require.NoError(t, err)
		require.Len(t, teams, 1)
		assert.False(t, teams[0].CanUse)
	})

	t.Run("session scope", func(t *testing.T) {
		teams := &team.Service{DB: d.DB, Logger: d.Logger}
		gameID := insertID(t, d, `INSERT INTO thunderdome.poker (name, owner_id, team_id) VALUES ('integration', $1, $2)
			RETURNING id`, viewerID, teamID)
		projectID := orgProject(false)
		exec(`INSERT INTO thunderdome.project_poker (poker_id, project_id) VALUES ($1, $2)`, gameID, projectID)

		scope, err := teams.ViewerSessionScope(ctx, thunderdome.SessionTypePoker, gameID, viewerID)
		require.NoError(t, err)
		assert.Equal(t, &thunderdome.SessionScope{
			TeamID: teamID, ProjectIDs: []string{projectID}, OwnsSession: true,
		}, scope)

		scope, err = teams.ViewerSessionScope(ctx, thunderdome.SessionTypePoker, gameID, memberID)
		require.NoError(t, err)
		assert.Nil(t, scope, "without a viewer role")

		for _, sessionType := range []thunderdome.SessionType{
			thunderdome.SessionTypeRetro, thunderdome.SessionTypeStoryboard,
		} {
			scope, err = teams.ViewerSessionScope(ctx, sessionType, gameID, viewerID)
			require.NoError(t, err)
			assert.Nil(t, scope, "%s that doesn't exist", sessionType)
		}
	})

	t.Run("sessions aren't moved into a viewed team", func(t *testing.T) {
		games := &poker.Service{DB: d.DB, Logger: d.Logger}
		gameID := insertID(t, d, `INSERT INTO thunderdome.poker (name, owner_id) VALUES ('integration', $1)
			RETURNING id`, viewerID)

		assert.Error(t, games.ConfirmTeamChange(gameID, viewerID, teamID))
		assert.NoError(t, games.ConfirmTeamChange(gameID, memberID, teamID))
	})

	t.Run("viewers don't check in or answer health checks", func(t *testing.T) {
		checkins := &team.CheckinService{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
		err := checkins.CheckinCreate(ctx, teamID, viewerID, "", "y", "t", "b", "d", true, nil)
		assert.EqualError(t, err, "REQUIRES_TEAM_USER")
		require.NoError(t, checkins.CheckinCreate(ctx, teamID, memberID, "", "y", "t", "b", "d", true, nil))
		checkinID := insertID(t, d, `SELECT id FROM thunderdome.team_checkin WHERE team_id = $1`, teamID)
		assert.EqualError(t, checkins.CheckinComment(ctx, teamID, checkinID, viewerID, "hi", ""), "REQUIRES_TEAM_USER")

		healthChecks := &healthcheck.Service{DB: d.DB}
		healthCheckID := insertID(t, d, `INSERT INTO thunderdome.health_check (team_id, name, areas, deadline)
			VALUES ($1, 'integration', '[]', $2) RETURNING id`, teamID, time.Now().Add(time.Hour))

		pending, err := healthChecks.HealthCheckPendingUsers(ctx, teamID, healthCheckID)
		require.NoError(t, err)
		require.Len(t, pending, 1)
		assert.Equal(t, memberID, pending[0].ID)
		assert.Error(t, healthChecks.HealthCheckResponseSubmit(ctx, teamID, healthCheckID, viewerID,
			[]*thunderdome.HealthCheckAnswer{}))
	})
}
