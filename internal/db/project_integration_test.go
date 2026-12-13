package db_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/subscription"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectFixture struct {
	org, dept, team, soloTeam string
	orgProject, deptProject   string
	teamProject, soloProject  string
}

func newProjectFixture(insert func(query string, args ...any) string) projectFixture {
	var f projectFixture
	f.org = insert(`INSERT INTO thunderdome.organization (name) VALUES ('integration') RETURNING id`)
	f.dept = insert(`INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'integration') RETURNING id`, f.org)
	f.team = insert(`INSERT INTO thunderdome.team (name, department_id) VALUES ('integration', $1) RETURNING id`, f.dept)
	f.soloTeam = insert(`INSERT INTO thunderdome.team (name) VALUES ('solo') RETURNING id`)
	f.orgProject = insert(`INSERT INTO thunderdome.project (project_key, name, organization_id)
		VALUES ('ORG', 'org', $1) RETURNING id`, f.org)
	f.deptProject = insert(`INSERT INTO thunderdome.project (project_key, name, department_id)
		VALUES ('DEPT', 'dept', $1) RETURNING id`, f.dept)
	f.teamProject = insert(`INSERT INTO thunderdome.project (project_key, name, team_id)
		VALUES ('TEAM', 'team', $1) RETURNING id`, f.team)
	f.soloProject = insert(`INSERT INTO thunderdome.project (project_key, name, team_id)
		VALUES ('SOLO', 'solo', $1) RETURNING id`, f.soloTeam)

	return f
}

func TestProjectData(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	subscriptions := &subscription.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	member := func(table string, column string, id string, role string) string {
		userID := insertUser(t, d)
		exec(`INSERT INTO thunderdome.`+table+` (`+column+`, user_id, role) VALUES ($1, $2, $3)`, id, userID, role)

		return userID
	}

	t.Run("access", func(t *testing.T) {
		orgAdmin := member("organization_user", "organization_id", f.org, "ADMIN")
		orgMember := member("organization_user", "organization_id", f.org, "MEMBER")
		deptAdmin := member("department_user", "department_id", f.dept, "ADMIN")
		deptMember := member("department_user", "department_id", f.dept, "MEMBER")
		teamMember := member("team_user", "team_id", f.team, "MEMBER")
		outsider := insertUser(t, d)
		invited := member("project_user", "project_id", f.teamProject, "MEMBER")
		promoted := member("team_user", "team_id", f.team, "MEMBER")
		require.NoError(t, projects.ProjectAddUser(ctx, f.teamProject, promoted, "ADMIN"))

		tests := []struct {
			name    string
			userID  string
			project string
			role    string
		}{
			{"organization admin on a team project", orgAdmin, f.teamProject, "ADMIN"},
			{"organization admin on a department project", orgAdmin, f.deptProject, "ADMIN"},
			{"organization member on a private organization project", orgMember, f.orgProject, ""},
			{"organization member on a team project", orgMember, f.teamProject, ""},
			{"organization member on a department project", orgMember, f.deptProject, ""},
			{"department admin on a team project", deptAdmin, f.teamProject, "ADMIN"},
			{"department admin on an organization project", deptAdmin, f.orgProject, ""},
			{"department member on a private department project", deptMember, f.deptProject, ""},
			{"department member on a team project", deptMember, f.teamProject, ""},
			{"team member on a team project", teamMember, f.teamProject, "MEMBER"},
			{"project role overrides team membership", promoted, f.teamProject, "ADMIN"},
			{"invited user", invited, f.teamProject, "MEMBER"},
			{"invited user on another project", invited, f.orgProject, ""},
			{"outsider", outsider, f.teamProject, ""},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				isMember, role, err := projects.IsUserProjectMember(ctx, tt.userID, tt.project)
				require.NoError(t, err)
				assert.Equal(t, tt.role != "", isMember)
				assert.Equal(t, tt.role, role)
			})
		}

		t.Run("public projects open to their organization or department", func(t *testing.T) {
			exec(`UPDATE thunderdome.project SET is_public = TRUE WHERE id IN ($1, $2, $3)`,
				f.orgProject, f.deptProject, f.teamProject)
			defer exec(`UPDATE thunderdome.project SET is_public = FALSE`)

			for _, c := range []struct {
				userID, project string
				want            bool
			}{
				{orgMember, f.orgProject, true},
				{orgMember, f.deptProject, false},
				{deptMember, f.deptProject, true},
				{orgMember, f.teamProject, false},
				{outsider, f.orgProject, false},
			} {
				isMember, _, err := projects.IsUserProjectMember(ctx, c.userID, c.project)
				require.NoError(t, err)
				assert.Equal(t, c.want, isMember)
			}
		})

		// listings must agree with the access check for every user and project
		for _, public := range []bool{false, true} {
			exec(`UPDATE thunderdome.project SET is_public = $1`, public)
			users := []string{orgAdmin, orgMember, deptAdmin, deptMember, teamMember, outsider, invited, promoted}
			for _, userID := range users {
				listed := map[string]bool{}
				for _, list := range []func() ([]*thunderdome.Project, int, error){
					func() ([]*thunderdome.Project, int, error) {
						return projects.GetProjectsByOrganization(ctx, f.org, userID, 50, 0, thunderdome.ProjectListOptions{})
					},
					func() ([]*thunderdome.Project, int, error) {
						return projects.GetProjectsByDepartment(ctx, f.dept, userID, 50, 0, thunderdome.ProjectListOptions{})
					},
					func() ([]*thunderdome.Project, int, error) {
						return projects.GetProjectsByTeam(ctx, f.team, userID, 50, 0, thunderdome.ProjectListOptions{})
					},
				} {
					found, count, err := list()
					require.NoError(t, err)
					assert.Equal(t, len(found), count)
					for _, p := range found {
						listed[p.ID] = true
					}
				}
				mine, count, err := projects.GetUserProjects(ctx, userID, 50, 0, thunderdome.ProjectListOptions{})
				require.NoError(t, err)
				assert.Equal(t, len(mine), count)
				inMine := map[string]bool{}
				for _, p := range mine {
					inMine[p.ID] = true
				}
				for _, projectID := range []string{f.orgProject, f.deptProject, f.teamProject, f.soloProject} {
					isMember, _, err := projects.IsUserProjectMember(ctx, userID, projectID)
					require.NoError(t, err)
					assert.Equal(t, isMember, inMine[projectID], "my projects: public %v user %s project %s",
						public, userID, projectID)
				}
				for _, projectID := range []string{f.orgProject, f.deptProject, f.teamProject} {
					isMember, _, err := projects.IsUserProjectMember(ctx, userID, projectID)
					require.NoError(t, err)
					assert.Equal(t, isMember, listed[projectID], "public %v user %s project %s", public, userID, projectID)
				}
			}
		}
		exec(`UPDATE thunderdome.project SET is_public = FALSE`)
	})

	t.Run("teams", func(t *testing.T) {
		orgTeam := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('direct', $1) RETURNING id`, f.org)
		member := insertUser(t, d)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, orgTeam, member)

		available := func(projectID string) []string {
			teams, err := projects.GetAvailableProjectTeams(ctx, projectID)
			require.NoError(t, err)
			ids := make([]string, 0, len(teams))
			for _, team := range teams {
				ids = append(ids, team.ID)
			}

			return ids
		}
		assert.ElementsMatch(t, []string{f.team, orgTeam}, available(f.orgProject))
		assert.ElementsMatch(t, []string{f.team}, available(f.deptProject))
		assert.Empty(t, available(f.teamProject))

		assert.ErrorIs(t, projects.ProjectAddTeam(ctx, f.deptProject, orgTeam), thunderdome.ErrProjectTeamNotEligible)
		assert.ErrorIs(t, projects.ProjectAddTeam(ctx, f.orgProject, f.soloTeam), thunderdome.ErrProjectTeamNotEligible)
		require.NoError(t, projects.ProjectAddTeam(ctx, f.orgProject, orgTeam))
		require.NoError(t, projects.ProjectAddTeam(ctx, f.orgProject, orgTeam), "adding twice is fine")
		assert.ElementsMatch(t, []string{f.team}, available(f.orgProject))

		teams, err := projects.GetProjectTeams(ctx, f.orgProject, member)
		require.NoError(t, err)
		require.Len(t, teams, 1)
		assert.True(t, teams[0].CanUse)

		// the member has no organization row, so only the team gives them access
		isMember, role, err := projects.IsUserProjectMember(ctx, member, f.orgProject)
		require.NoError(t, err)
		assert.True(t, isMember)
		assert.Equal(t, "MEMBER", role)

		list, count, err := projects.GetProjectsByTeam(ctx, orgTeam, member, 10, 0, thunderdome.ProjectListOptions{})
		require.NoError(t, err)
		assert.Equal(t, 1, count)
		require.Len(t, list, 1)
		assert.Equal(t, f.orgProject, list[0].ID)

		require.NoError(t, projects.ProjectRemoveTeam(ctx, f.orgProject, orgTeam))
		assert.ErrorIs(t, projects.ProjectRemoveTeam(ctx, f.orgProject, orgTeam), thunderdome.ErrProjectTeamNotFound)
		isMember, _, err = projects.IsUserProjectMember(ctx, member, f.orgProject)
		require.NoError(t, err)
		assert.False(t, isMember)
	})

	t.Run("users who need no invite", func(t *testing.T) {
		orgUser := insertUser(t, d)
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.org, orgUser)
		ids := func(projectID string) []string {
			users, err := projects.GetProjectAvailableUsers(ctx, projectID)
			require.NoError(t, err)
			result := make([]string, 0, len(users))
			for _, user := range users {
				result = append(result, user.ID)
			}

			return result
		}

		assert.Contains(t, ids(f.teamProject), orgUser)
		assert.NotContains(t, ids(f.soloProject), orgUser)
		require.NoError(t, projects.ProjectAddUser(ctx, f.teamProject, orgUser, "MEMBER"))
		assert.NotContains(t, ids(f.teamProject), orgUser)
	})

	t.Run("expired invites can be seen and renewed", func(t *testing.T) {
		email := "late@thunderdome.dev"
		first, err := projects.ProjectInviteUser(ctx, f.orgProject, email, "MEMBER")
		require.NoError(t, err)
		inviteID, err := projects.ProjectInviteUser(ctx, f.orgProject, strings.ToUpper(email), "MEMBER")
		require.NoError(t, err)
		assert.NotEqual(t, first, inviteID)
		exec(`UPDATE thunderdome.project_user_invite SET expire_date = NOW() - INTERVAL '1 day'`)

		// creating another invite must not prune it
		other, err := projects.ProjectInviteUser(ctx, f.orgProject, "other@thunderdome.dev", "MEMBER")
		require.NoError(t, err)

		list, err := projects.ProjectGetUserInvites(ctx, f.orgProject)
		require.NoError(t, err)
		expired := map[string]bool{}
		for _, invite := range list {
			expired[invite.InviteID] = invite.Expired
		}
		assert.Equal(t, map[string]bool{inviteID: true, other: false}, expired)

		pending, err := projects.ProjectGetUserPendingInvites(ctx, email)
		require.NoError(t, err)
		assert.Empty(t, pending)
		_, err = projects.ProjectUserGetInviteByID(ctx, inviteID)
		assert.Error(t, err)

		_, err = projects.ProjectRenewUserInvite(ctx, f.deptProject, inviteID)
		assert.ErrorIs(t, err, thunderdome.ErrProjectInviteNotFound)
		renewed, err := projects.ProjectRenewUserInvite(ctx, f.orgProject, inviteID)
		require.NoError(t, err)
		assert.True(t, renewed.ExpireDate.After(time.Now()))
		_, err = projects.ProjectUserGetInviteByID(ctx, inviteID)
		assert.NoError(t, err)

		exec(`DELETE FROM thunderdome.project_user_invite`)
	})

	t.Run("context and owners", func(t *testing.T) {
		deptAdmin := member("department_user", "department_id", f.dept, "ADMIN")
		teamAdmin := member("team_user", "team_id", f.team, "ADMIN")

		details, err := projects.GetProjectContext(ctx, f.teamProject, teamAdmin)
		require.NoError(t, err)
		assert.True(t, details.CanManage)
		assert.False(t, details.IsDirectMember)
		require.NotNil(t, details.Team)
		assert.True(t, details.Team.CanView)
		require.NotNil(t, details.Organization)
		assert.False(t, details.Organization.CanView)

		for projectID, canManage := range map[string]bool{f.orgProject: false, f.deptProject: true, f.teamProject: true} {
			details, err := projects.GetProjectContext(ctx, projectID, deptAdmin)
			require.NoError(t, err)
			assert.Equal(t, canManage, details.CanManage, projectID)
		}

		all, _, err := projects.ListProjects(ctx, 50, 0)
		require.NoError(t, err)
		owners := map[string]string{}
		for _, p := range all {
			owners[p.ID] = p.OwnerName + "|" + p.OwnerOrganizationName
		}
		assert.Equal(t, "integration|integration", owners[f.teamProject])
	})

	t.Run("linkable sessions", func(t *testing.T) {
		facilitator := insertUser(t, d)
		session := func(table string, name string, userID string) string {
			id := insert(`INSERT INTO thunderdome.`+table+` (name, owner_id) VALUES ($1, $2) RETURNING id`, name, userID)
			exec(`INSERT INTO thunderdome.`+table+`_facilitator (`+table+`_id, user_id) VALUES ($1, $2)`, id, userID)

			return id
		}
		names := func(kind thunderdome.ProjectSessionKind, search string, limit int, offset int) ([]string, int) {
			list, count, err := projects.GetLinkableSessions(ctx, kind, f.orgProject, facilitator, search, limit, offset)
			require.NoError(t, err)
			result := make([]string, 0, len(list))
			for _, s := range list {
				result = append(result, s.Name)
			}

			return result, count
		}

		session("retro", "Other person's retro", insertUser(t, d))
		linked := session("retro", "Already linked", facilitator)
		require.NoError(t, projects.AssociateRetro(ctx, f.orgProject, linked))
		session("retro", "Sprint 1 100%", facilitator)
		session("retro", "Sprint 2", facilitator)
		session("storyboard", "Roadmap", facilitator)

		found, count := names(thunderdome.ProjectSessionRetro, "", 10, 0)
		assert.ElementsMatch(t, []string{"Sprint 1 100%", "Sprint 2"}, found)
		assert.Equal(t, 2, count)

		found, count = names(thunderdome.ProjectSessionRetro, "", 1, 1)
		assert.Len(t, found, 1)
		assert.Equal(t, 2, count)

		// search is case insensitive and has no wildcards
		found, _ = names(thunderdome.ProjectSessionRetro, "SPRINT 2", 10, 0)
		assert.Equal(t, []string{"Sprint 2"}, found)
		found, _ = names(thunderdome.ProjectSessionRetro, "%", 10, 0)
		assert.Equal(t, []string{"Sprint 1 100%"}, found)

		found, _ = names(thunderdome.ProjectSessionStoryboard, "", 10, 0)
		assert.Equal(t, []string{"Roadmap"}, found)
		found, _ = names(thunderdome.ProjectSessionPoker, "", 10, 0)
		assert.Empty(t, found)

		_, _, err := projects.GetLinkableSessions(ctx, "users", f.orgProject, facilitator, "", 10, 0)
		assert.Error(t, err)
	})

	t.Run("removal from an entity revokes direct access to its projects", func(t *testing.T) {
		teams := &team.Service{DB: d.DB, Logger: d.Logger}
		orgs := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
		all := []string{f.orgProject, f.deptProject, f.teamProject, f.soloProject}

		tests := []struct {
			name   string
			remove func(userID string) error
			kept   []string
		}{
			{
				"organization",
				func(userID string) error { return orgs.OrganizationRemoveUser(ctx, f.org, userID) },
				[]string{f.soloProject},
			},
			{
				"department",
				func(userID string) error { return orgs.DepartmentRemoveUser(ctx, f.dept, userID) },
				[]string{f.orgProject, f.soloProject},
			},
			{
				"team",
				func(userID string) error { return teams.TeamRemoveUser(ctx, f.team, userID) },
				[]string{f.orgProject, f.deptProject, f.soloProject},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				userID := insertUser(t, d)
				bystander := insertUser(t, d)
				email := userID + "@thunderdome.dev"
				exec(`UPDATE thunderdome.users SET email = $2 WHERE id = $1`, userID, email)
				exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
					VALUES ($1, $2, 'MEMBER')`, f.org, userID)
				exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role)
					VALUES ($1, $2, 'MEMBER')`, f.dept, userID)
				exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
					f.team, userID)
				for _, projectID := range all {
					require.NoError(t, projects.ProjectAddUser(ctx, projectID, userID, "ADMIN"))
					require.NoError(t, projects.ProjectAddUser(ctx, projectID, bystander, "MEMBER"))
					_, err := projects.ProjectInviteUser(ctx, projectID, strings.ToUpper(email), "MEMBER")
					require.NoError(t, err)
				}

				require.NoError(t, tt.remove(userID))

				mine, _, err := projects.GetUserProjects(ctx, userID, 50, 0, thunderdome.ProjectListOptions{})
				require.NoError(t, err)
				remaining := make([]string, 0, len(mine))
				for _, p := range mine {
					remaining = append(remaining, p.ID)
				}
				assert.ElementsMatch(t, tt.kept, remaining)

				pending, err := projects.ProjectGetUserPendingInvites(ctx, email)
				require.NoError(t, err)
				assert.Len(t, pending, len(tt.kept))

				_, count, err := projects.GetUserProjects(ctx, bystander, 50, 0, thunderdome.ProjectListOptions{})
				require.NoError(t, err)
				assert.Equal(t, len(all), count)

				exec(`DELETE FROM thunderdome.users WHERE id IN ($1, $2)`, userID, bystander)
				exec(`DELETE FROM thunderdome.project_user_invite`)
			})
		}
	})

	t.Run("scope follows the parents of the owner", func(t *testing.T) {
		scope, err := projects.GetProjectScope(ctx, f.teamProject)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ProjectScope{TeamID: f.team, DepartmentID: f.dept, OrganizationID: f.org}, *scope)

		scope, err = projects.GetProjectScope(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ProjectScope{TeamID: f.soloTeam}, *scope)
	})

	t.Run("an organization subscription covers its team projects", func(t *testing.T) {
		exec(`INSERT INTO thunderdome.subscription (user_id, organization_id, customer_id, subscription_id, type,
			active, expires) VALUES ($1, $2, 'c', 's', 'organization', TRUE, NOW() + INTERVAL '1 day')`,
			insertUser(t, d), f.org)

		want := map[string]bool{f.orgProject: true, f.deptProject: true, f.teamProject: true, f.soloProject: false}
		for id, subscribed := range want {
			got, err := subscriptions.ProjectIsSubscribed(ctx, id)
			require.NoError(t, err)
			assert.Equal(t, subscribed, got, id)
		}
	})

	t.Run("writes", func(t *testing.T) {
		p := &thunderdome.Project{ProjectKey: "NEW", Name: "new", TeamID: &f.team}
		require.NoError(t, projects.CreateProject(ctx, p))
		assert.NotEmpty(t, p.ID)
		assert.False(t, p.CreatedAt.IsZero())
		assert.Nil(t, p.OrganizationID)

		duplicate := &thunderdome.Project{ProjectKey: "NEW", Name: "again", TeamID: &f.team}
		assert.ErrorIs(t, projects.CreateProject(ctx, duplicate), thunderdome.ErrProjectKeyExists)

		// the key can be repeated or left out, never changed
		renamed := &thunderdome.Project{ID: p.ID, Name: "renamed", TeamID: &f.team}
		require.NoError(t, projects.UpdateTeamProject(ctx, renamed))
		assert.Equal(t, "NEW", renamed.ProjectKey)
		changed := &thunderdome.Project{ID: p.ID, ProjectKey: "OTHER", Name: "changed", TeamID: &f.team}
		assert.ErrorIs(t, projects.UpdateTeamProject(ctx, changed), thunderdome.ErrProjectKeyImmutable)
		assert.ErrorIs(t, projects.UpdateProject(ctx, changed), thunderdome.ErrProjectKeyImmutable)
		require.NoError(t, projects.UpdateProject(ctx, &thunderdome.Project{ID: p.ID, Name: "new", TeamID: &f.team}))
		// someone else's project is not found, whatever key is named
		probe := &thunderdome.Project{ID: p.ID, ProjectKey: "OTHER", Name: "probe", TeamID: &f.soloTeam}
		assert.ErrorIs(t, projects.UpdateTeamProject(ctx, probe), thunderdome.ErrProjectNotFound)

		other := &thunderdome.Project{ID: p.ID, ProjectKey: "NEW", Name: "stolen", TeamID: &f.soloTeam}
		assert.ErrorIs(t, projects.UpdateTeamProject(ctx, other), thunderdome.ErrProjectNotFound)
		assert.ErrorIs(t, projects.DeleteTeamProject(ctx, f.soloTeam, p.ID), thunderdome.ErrProjectNotFound)

		exec(`UPDATE thunderdome.project SET description = NULL WHERE id = $1`, p.ID)
		// newest first, which moments alone don't settle where the database clock steps back
		exec(`UPDATE thunderdome.project SET created_at = created_at - INTERVAL '1 hour' WHERE id <> $1`, p.ID)
		list, count, err := projects.GetProjectsByTeam(ctx, f.team, "", 1, 0, thunderdome.ProjectListOptions{})
		require.NoError(t, err)
		assert.Equal(t, 2, count)
		require.Len(t, list, 1)
		assert.Equal(t, p.ID, list[0].ID)

		require.NoError(t, projects.DeleteTeamProject(ctx, f.team, p.ID))
	})

	t.Run("invites and direct members", func(t *testing.T) {
		userID := insertUser(t, d)
		inviteID, err := projects.ProjectInviteUser(ctx, f.soloProject, "Invitee@thunderdome.dev", "MEMBER")
		require.NoError(t, err)

		pending, err := projects.ProjectGetUserPendingInvites(ctx, "invitee@thunderdome.dev")
		require.NoError(t, err)
		require.Len(t, pending, 1)
		assert.Equal(t, "solo", pending[0].ProjectName)

		require.NoError(t, projects.ProjectDeleteUserInvite(ctx, f.soloProject, inviteID))
		_, err = projects.ProjectUserGetInviteByID(ctx, inviteID)
		assert.Error(t, err)

		require.NoError(t, projects.ProjectAddUser(ctx, f.soloProject, userID, "MEMBER"))
		require.NoError(t, projects.ProjectUpdateUser(ctx, f.soloProject, userID, "ADMIN"))

		users, count, err := projects.GetProjectUsers(ctx, f.soloProject, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, count)
		require.Len(t, users, 1)
		assert.Equal(t, "ADMIN", users[0].Role)

		mine, count, err := projects.GetUserProjects(ctx, userID, 10, 0, thunderdome.ProjectListOptions{})
		require.NoError(t, err)
		assert.Equal(t, 1, count)
		require.Len(t, mine, 1)
		assert.Equal(t, f.soloProject, mine[0].ID)

		require.NoError(t, projects.ProjectRemoveUser(ctx, f.soloProject, userID))
		assert.ErrorIs(t, projects.ProjectRemoveUser(ctx, f.soloProject, userID), thunderdome.ErrProjectUserNotFound)
	})

	t.Run("archiving", func(t *testing.T) {
		userID := insertUser(t, d)
		owner := thunderdome.ProjectOwnerFilter{TeamID: f.soloTeam}
		before, _, err := projects.GetProjectsByTeam(ctx, f.soloTeam, "", 50, 0, thunderdome.ProjectListOptions{})
		require.NoError(t, err)

		// another owner's project is not found, and stays as it was
		assert.ErrorIs(t, projects.ArchiveProject(ctx, thunderdome.ProjectOwnerFilter{TeamID: f.team}, f.soloProject, userID),
			thunderdome.ErrProjectNotFound)
		archived, err := projects.IsProjectArchived(ctx, f.soloProject)
		require.NoError(t, err)
		assert.False(t, archived)

		require.NoError(t, projects.ArchiveProject(ctx, owner, f.soloProject, userID))
		archived, err = projects.IsProjectArchived(ctx, f.soloProject)
		require.NoError(t, err)
		assert.True(t, archived)

		// archiving again keeps who archived it and when
		first, err := projects.GetProjectByID(ctx, f.soloProject)
		require.NoError(t, err)
		require.NotNil(t, first.ArchivedAt)
		require.NoError(t, projects.ArchiveProject(ctx, owner, f.soloProject, insertUser(t, d)))
		again, err := projects.GetProjectByID(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Equal(t, first.ArchivedBy, again.ArchivedBy)
		assert.True(t, first.ArchivedAt.Equal(*again.ArchivedAt))

		// lists leave it out unless asked, and the admin list shows it
		list, _, err := projects.GetProjectsByTeam(ctx, f.soloTeam, "", 50, 0, thunderdome.ProjectListOptions{})
		require.NoError(t, err)
		assert.Len(t, list, len(before)-1)
		list, _, err = projects.GetProjectsByTeam(ctx, f.soloTeam, "", 50, 0, thunderdome.ProjectListOptions{IncludeArchived: true})
		require.NoError(t, err)
		assert.Len(t, list, len(before))
		all, _, err := projects.ListProjects(ctx, 500, 0)
		require.NoError(t, err)
		var shown bool
		for _, p := range all {
			shown = shown || (p.ID == f.soloProject && p.ArchivedAt != nil)
		}
		assert.True(t, shown)

		// it is read only until restored
		edit := &thunderdome.Project{ID: f.soloProject, ProjectKey: "SOLO", Name: "renamed", TeamID: &f.soloTeam}
		assert.ErrorIs(t, projects.UpdateTeamProject(ctx, edit), thunderdome.ErrProjectArchived)

		assert.ErrorIs(t, projects.RestoreProject(ctx, thunderdome.ProjectOwnerFilter{TeamID: f.team}, f.soloProject),
			thunderdome.ErrProjectNotFound)
		require.NoError(t, projects.RestoreProject(ctx, owner, f.soloProject))
		restored, err := projects.GetProjectByID(ctx, f.soloProject)
		require.NoError(t, err)
		assert.Nil(t, restored.ArchivedAt)
		list, _, err = projects.GetProjectsByTeam(ctx, f.soloTeam, "", 50, 0, thunderdome.ProjectListOptions{})
		require.NoError(t, err)
		assert.Len(t, list, len(before))
	})

	t.Run("item rows", func(t *testing.T) {
		typeID := insert(`INSERT INTO thunderdome.item_type (name, type_key, team_id)
			VALUES ('solo', 'solo', $1) RETURNING id`, f.soloTeam)
		_, err := d.DB.Exec(`INSERT INTO thunderdome.item_type (name, type_key, team_id) VALUES ('solo', 'solo', $1)`,
			f.soloTeam)
		assert.Error(t, err, "a type key is unique within a scope with NULL columns")

		author := insertUser(t, d)
		itemID := insert(`INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank,
			created_by) SELECT $1, 'SOLO-1', 'item', $2, id, 'a', $3 FROM thunderdome.item_status LIMIT 1 RETURNING id`,
			f.soloProject, typeID, author)

		exec(`DELETE FROM thunderdome.users WHERE id = $1`, author)
		var createdBy sql.NullString
		require.NoError(t, d.DB.QueryRow(`SELECT created_by FROM thunderdome.project_item WHERE id = $1`, itemID).
			Scan(&createdBy))
		assert.False(t, createdBy.Valid)

		// the team's project, item and item type go with it
		exec(`DELETE FROM thunderdome.team WHERE id = $1`, f.soloTeam)
	})

	t.Run("migrations roll back and reapply", func(t *testing.T) {
		require.NoError(t, goose.DownTo(d.DB, "migrations", 20250813030532))
		require.NoError(t, goose.Up(d.DB, "migrations"))
	})
}
