package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// TeamUserRoleByUserID gets a user's role in team
func (d *Service) TeamUserRoleByUserID(ctx context.Context, userID string, teamID string) (string, error) {
	var teamRole string

	err := d.DB.QueryRowContext(ctx,
		`SELECT tu.role
        FROM thunderdome.active_team_user tu
        WHERE tu.team_id = $2 AND tu.user_id = $1;`,
		userID,
		teamID,
	).Scan(
		&teamRole,
	)
	if err != nil {
		return "", fmt.Errorf("error getting team users role: %v", err)
	}

	return teamRole, nil
}

// TeamUserRolesByUserID gets a user's set of roles in relation to the team if any, and if application the department and organization
func (d *Service) TeamUserRolesByUserID(ctx context.Context, userID string, teamID string) (*thunderdome.UserTeamRoleInfo, error) {
	tr := thunderdome.UserTeamRoleInfo{}

	err := d.DB.QueryRowContext(ctx,
		`WITH team_info AS (
    SELECT
        t.id AS team_id,
        t.department_id,
        COALESCE(t.organization_id, od.organization_id) AS organization_id
    FROM
        thunderdome.team t
    LEFT JOIN
        thunderdome.organization_department od ON t.department_id = od.id
    WHERE
        t.id = $2
),
user_roles AS (
    SELECT
        ti.*,
        $1 AS user_id,
        tu.role AS team_role,
        du.role AS department_role,
        ou.role AS organization_role
    FROM
        team_info ti
    LEFT JOIN
        thunderdome.active_team_user tu ON ti.team_id = tu.team_id AND tu.user_id = $1
    LEFT JOIN
        thunderdome.active_department_user du ON ti.department_id = du.department_id AND du.user_id = $1
    LEFT JOIN
        thunderdome.active_organization_user ou ON ti.organization_id = ou.organization_id AND ou.user_id = $1
)
SELECT
    user_id,
    team_id,
    team_role,
    department_id,
    department_role,
    organization_id,
    organization_role,
    CASE
        WHEN team_role IS NOT NULL THEN 'TEAM'
        WHEN department_role IS NOT NULL THEN 'DEPARTMENT'
        WHEN organization_role IS NOT NULL THEN 'ORGANIZATION'
        ELSE 'NONE'
    END AS association_level
FROM
    user_roles;`,
		userID,
		teamID,
	).Scan(
		&tr.UserID,
		&tr.TeamID,
		&tr.TeamRole,
		&tr.DepartmentID,
		&tr.DepartmentRole,
		&tr.OrganizationID,
		&tr.OrganizationRole,
		&tr.AssociationLevel,
	)
	if err != nil && errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("TEAM_NOT_FOUND")
	} else if err != nil {
		return nil, fmt.Errorf("error getting team users roles: %v", err)
	}

	return &tr, nil
}

// TeamUserList gets a list of team users
func (d *Service) TeamUserList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.TeamUser, int, error) {
	var users = make([]*thunderdome.TeamUser, 0)
	var userCount int

	err := d.DB.QueryRowContext(ctx,
		`SELECT count(user_id) FROM thunderdome.team_user WHERE team_id = $1;`,
		teamID,
	).Scan(&userCount)
	if err != nil {
		return nil, 0, fmt.Errorf("team user list user count query error: %v", err)
	}

	if userCount == 0 {
		return users, userCount, nil
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name, COALESCE(u.email, ''), tu.role, u.avatar, COALESCE(u.picture, ''), tu.title, tu.notes,
			COALESCE(NULLIF(du.title, ''), NULLIF(ou.title, ''), ''),
			CASE WHEN du.title <> '' THEN 'department' WHEN ou.title <> '' THEN 'organization' ELSE '' END,
			NOT EXISTS (SELECT 1 FROM thunderdome.active_team_user a
				WHERE a.team_id = tu.team_id AND a.user_id = tu.user_id), tu.disabled_date IS NOT NULL
        FROM thunderdome.team_user tu
        LEFT JOIN thunderdome.users u ON tu.user_id = u.id
        LEFT JOIN thunderdome.team t ON t.id = tu.team_id
        LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
        LEFT JOIN thunderdome.department_user du ON du.department_id = t.department_id AND du.user_id = tu.user_id
        LEFT JOIN thunderdome.organization_user ou
            ON ou.organization_id = COALESCE(t.organization_id, od.organization_id) AND ou.user_id = tu.user_id
        WHERE tu.team_id = $1
        ORDER BY tu.created_date
		LIMIT $2
		OFFSET $3;`,
		teamID,
		limit,
		offset,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var usr thunderdome.TeamUser

			if err = rows.Scan(
				&usr.ID,
				&usr.Name,
				&usr.Email,
				&usr.Role,
				&usr.Avatar,
				&usr.PictureURL,
				&usr.Title,
				&usr.Notes,
				&usr.InheritedTitle,
				&usr.InheritedTitleSource,
				&usr.Disabled,
				&usr.DisabledHere,
			); err != nil {
				d.Logger.Ctx(ctx).Error("team_user_list query scan error", zap.Error(err))
			} else {
				usr.GravatarHash = db.CreateGravatarHash(usr.Email)
				users = append(users, &usr)
			}
		}
	} else {
		return nil, 0, fmt.Errorf("team user list query error: %v", err)
	}

	return users, userCount, nil
}

// TeamActiveUserList gets the names and emails of the team's active members, those added first coming first
func (d *Service) TeamActiveUserList(ctx context.Context, teamID string, limit int) ([]*thunderdome.TeamUser, error) {
	users := make([]*thunderdome.TeamUser, 0)

	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name, COALESCE(u.email, '')
		FROM thunderdome.active_team_user tu
		JOIN thunderdome.users u ON u.id = tu.user_id
		WHERE tu.team_id = $1
		ORDER BY tu.created_date
		LIMIT $2;`,
		teamID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("team active user list query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		user := &thunderdome.TeamUser{}
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return nil, fmt.Errorf("team active user list scan error: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("team active user list rows error: %w", err)
	}

	return users, nil
}

// TeamAddUser adds a user to a team
func (d *Service) TeamAddUser(ctx context.Context, teamID string, userID string, role string) (string, error) {
	if err := d.refuseDisabledInTeam(ctx, teamID, personByID, userID); err != nil {
		return "", err
	}

	_, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3);`,
		teamID,
		userID,
		role,
	)

	if err != nil {
		return "", fmt.Errorf("team add user query error: %v", err)
	}

	d.onboardingAutoStart(ctx, teamID, userID)

	return teamID, nil
}

// TeamUpdateUser updates a team user, a nil title or notes leaves the existing value unchanged
func (d *Service) TeamUpdateUser(ctx context.Context, teamID string, userID string, role string, title *string, notes *string) (string, error) {
	_, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.team_user
		SET role = $3, title = COALESCE($4, title), notes = COALESCE($5, notes)
		WHERE team_id = $1 AND user_id = $2;`,
		teamID,
		userID,
		role,
		title,
		notes,
	)

	if err != nil {
		return "", fmt.Errorf("team update user query error: %v", err)
	}

	return teamID, nil
}

// TeamRemoveUser removes a user from a team
func (d *Service) TeamRemoveUser(ctx context.Context, teamID string, userID string) error {
	if err := revokeProjectAccess(ctx, d.DB, teamProjects, teamID, userID); err != nil {
		return fmt.Errorf("team remove user: %w", err)
	}

	if _, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.onboarding WHERE team_id = $1 AND user_id = $2 AND completed_at IS NULL`,
		teamID, userID); err != nil {
		return fmt.Errorf("team remove user onboarding query error: %w", err)
	}

	_, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.team_user WHERE team_id = $1 AND user_id = $2;`,
		teamID,
		userID,
	)

	if err != nil {
		return fmt.Errorf("team remove user query error: %v", err)
	}

	return nil
}
