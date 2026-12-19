package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestMemberDisableAndEnable(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	organizations := &team.OrganizationService{DB: d.DB, Logger: d.Logger}
	teams := &team.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(t *testing.T, query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)

	levels := map[string]struct {
		id, table, column string
		set               func(context.Context, string, string, string, bool) error
		add               func(id string, userID string) error
		invite            func(id string, email string) error
		organization      string
		name              string
	}{
		"organization": {f.org, "organization_user", "organization_id", organizations.OrganizationSetUserDisabled,
			func(id, userID string) error {
				_, err := organizations.OrganizationAddUser(ctx, id, userID, "MEMBER")
				return err
			},
			func(id, email string) error {
				_, err := organizations.OrganizationInviteUser(ctx, id, email, "MEMBER")
				return err
			}, f.org, ""},
		"department": {f.dept, "department_user", "department_id", organizations.DepartmentSetUserDisabled,
			func(id, userID string) error {
				_, err := organizations.DepartmentAddUser(ctx, id, userID, "MEMBER")
				return err
			},
			func(id, email string) error {
				_, err := organizations.DepartmentInviteUser(ctx, id, email, "MEMBER")
				return err
			}, f.org, "integration"},
		"team": {f.team, "team_user", "team_id", teams.TeamSetUserDisabled,
			func(id, userID string) error {
				_, err := teams.TeamAddUser(ctx, id, userID, "MEMBER")
				return err
			},
			func(id, email string) error {
				_, err := teams.TeamInviteUser(ctx, id, email, "MEMBER")
				return err
			}, f.org, "integration"},
		"team outside an organization": {f.soloTeam, "team_user", "team_id", teams.TeamSetUserDisabled,
			func(id, userID string) error {
				_, err := teams.TeamAddUser(ctx, id, userID, "MEMBER")
				return err
			},
			func(id, email string) error {
				_, err := teams.TeamInviteUser(ctx, id, email, "MEMBER")
				return err
			}, "", ""},
	}

	for name, level := range levels {
		t.Run(name, func(t *testing.T) {
			admin, other, member := insertUser(t, d), insertUser(t, d), insertUser(t, d)
			email := member + "@example.com"
			exec(t, `UPDATE thunderdome.users SET email = $2 WHERE id = $1`, member, email)
			for userID, role := range map[string]string{admin: "ADMIN", member: "MEMBER"} {
				exec(t, `INSERT INTO thunderdome.`+level.table+` (`+level.column+`, user_id, role) VALUES ($1, $2, $3)`,
					level.id, userID, role)
			}
			// only this subtest's admins count
			exec(t, `UPDATE thunderdome.`+level.table+` SET role = 'MEMBER' WHERE `+level.column+` = $1
				AND user_id NOT IN ($2, $3)`, level.id, admin, member)
			disabled := func(t *testing.T) bool {
				t.Helper()
				var found bool
				require.NoError(t, d.DB.QueryRow(`SELECT disabled_date IS NOT NULL FROM thunderdome.`+level.table+
					` WHERE `+level.column+` = $1 AND user_id = $2`, level.id, member).Scan(&found))
				return found
			}
			logged := func(t *testing.T) []string {
				t.Helper()
				rows, err := d.DB.Query(`SELECT action || ' ' || role_name FROM thunderdome.organization_structure_log
					WHERE user_id = $1 ORDER BY created_at`, member)
				require.NoError(t, err)
				defer rows.Close()
				var actions []string
				for rows.Next() {
					var action string
					require.NoError(t, rows.Scan(&action))
					actions = append(actions, action)
				}
				require.NoError(t, rows.Err())
				return actions
			}

			assert.ErrorIs(t, level.set(ctx, admin, level.id, admin, true), thunderdome.ErrMemberDisableSelf)
			assert.ErrorIs(t, level.set(ctx, other, level.id, admin, true), thunderdome.ErrMemberDisableLastAdmin)
			assert.ErrorIs(t, level.set(ctx, admin, level.id, other, true), thunderdome.ErrMemberNotFound)

			require.NoError(t, level.set(ctx, admin, level.id, member, true))
			require.NoError(t, level.set(ctx, admin, level.id, member, true), "again changes nothing")
			assert.True(t, disabled(t))
			assert.ErrorIs(t, level.add(level.id, member), thunderdome.ErrMemberDisabled)
			assert.ErrorIs(t, level.invite(level.id, email), thunderdome.ErrMemberDisabled)

			require.NoError(t, level.set(ctx, admin, level.id, member, false))
			assert.False(t, disabled(t))
			assert.NoError(t, level.invite(level.id, email))

			if level.organization == "" {
				assert.Empty(t, logged(t))
			} else {
				assert.Equal(t, []string{"MEMBER_DISABLED " + level.name, "MEMBER_ENABLED " + level.name}, logged(t))
			}
		})
	}

	t.Run("disabled above", func(t *testing.T) {
		admin, member := insertUser(t, d), insertUser(t, d)
		email := member + "@example.com"
		exec(t, `UPDATE thunderdome.users SET email = $2 WHERE id = $1`, member, email)
		exec(t, `INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
			VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`, f.org, admin, member)
		require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, member, true))

		for name, level := range levels {
			if level.organization == "" {
				continue
			}
			_, err := d.DB.Exec(`DELETE FROM thunderdome.`+level.table+` WHERE user_id = $1 AND `+level.column+
				` <> $2`, member, f.org)
			if level.table != "organization_user" {
				require.NoError(t, err)
			}
			assert.ErrorIs(t, level.invite(level.id, email), thunderdome.ErrMemberDisabled, name)
			assert.ErrorIs(t, level.add(level.id, member), thunderdome.ErrMemberDisabled, name)
		}
	})

	t.Run("projects, resends and admins from above", func(t *testing.T) {
		projects := &project.Service{DB: d.DB, Logger: d.Logger}
		admin, member := insertUser(t, d), insertUser(t, d)
		email := member + "@example.com"
		exec(t, `UPDATE thunderdome.users SET email = $2 WHERE id = $1`, member, email)
		exec(t, `INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
			VALUES ($1, $2, 'ADMIN'), ($1, $3, 'ADMIN')`, f.org, admin, member)
		exec(t, `INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			f.dept, member)
		inviteID, err := organizations.DepartmentInviteUser(ctx, f.dept, email, "MEMBER")
		require.NoError(t, err)

		require.NoError(t, organizations.DepartmentSetUserDisabled(ctx, admin, f.dept, member, true))
		_, err = organizations.DepartmentInviteUser(ctx, f.dept, email, "MEMBER")
		assert.ErrorIs(t, err, thunderdome.ErrMemberDisabled, "an organization admin disabled in the department")
		_, err = organizations.DepartmentRenewUserInvite(ctx, f.dept, inviteID)
		assert.ErrorIs(t, err, thunderdome.ErrMemberDisabled, "resend")
		assert.NoError(t, projects.ProjectRefuseDisabled(ctx, f.teamProject, member, ""), "admins above keep theirs")

		exec(t, `UPDATE thunderdome.organization_user SET role = 'MEMBER' WHERE organization_id = $1 AND user_id = $2`,
			f.org, member)
		assert.ErrorIs(t, projects.ProjectRefuseDisabled(ctx, f.teamProject, member, ""), thunderdome.ErrMemberDisabled)
		assert.ErrorIs(t, projects.ProjectRefuseDisabled(ctx, f.teamProject, "", email), thunderdome.ErrMemberDisabled)
		assert.NoError(t, projects.ProjectRefuseDisabled(ctx, f.teamProject, "", "someone@example.com"))
	})

	t.Run("lists say where someone is disabled", func(t *testing.T) {
		admin, member := insertUser(t, d), insertUser(t, d)
		exec(t, `INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
			VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`, f.org, admin, member)
		exec(t, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, member)
		listed := func() *thunderdome.TeamUser {
			users, _, err := teams.TeamUserList(ctx, f.team, 100, 0)
			require.NoError(t, err)
			for _, u := range users {
				if u.ID == member {
					return u
				}
			}
			return &thunderdome.TeamUser{}
		}

		require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, member, true))
		assert.True(t, listed().Disabled)
		assert.False(t, listed().DisabledHere)

		require.NoError(t, teams.TeamSetUserDisabled(ctx, admin, f.team, member, true))
		assert.True(t, listed().DisabledHere)

		require.NoError(t, organizations.OrganizationSetUserDisabled(ctx, admin, f.org, member, false))
		assert.True(t, listed().Disabled, "what is set lower down stays")
	})
}
