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

// DepartmentUserRole gets a users role in department (and organization)
func (d *OrganizationService) DepartmentUserRole(ctx context.Context, userID string, orgID string, departmentID string) (string, string, error) {
	var orgRole string
	var departmentRole string

	err := d.DB.QueryRowContext(ctx,
		`SELECT ou.role AS orgRole, COALESCE(du.role, '') AS departmentRole
        FROM thunderdome.active_organization_user ou
        LEFT JOIN thunderdome.active_department_user du ON du.user_id = $1 AND du.department_id = $3
        WHERE ou.organization_id = $2 AND ou.user_id = $1;`,
		userID,
		orgID,
		departmentID,
	).Scan(
		&orgRole,
		&departmentRole,
	)
	if err != nil {
		return "", "", fmt.Errorf("error getting department users role: %v", err)
	}

	return orgRole, departmentRole, nil
}

// DepartmentGetByID gets a department by ID
func (d *OrganizationService) DepartmentGetByID(ctx context.Context, departmentID string) (*thunderdome.Department, error) {
	var org = &thunderdome.Department{}

	err := d.DB.QueryRowContext(ctx,
		`SELECT od.id, od.name, od.color, od.logo_version, od.organization_id, od.created_date, od.updated_date
        FROM thunderdome.organization_department od
        WHERE od.id = $1;`,
		departmentID,
	).Scan(
		&org.ID,
		&org.Name,
		&org.Color,
		&org.LogoVersion,
		&org.OrganizationID,
		&org.CreatedDate,
		&org.UpdatedDate,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting department: %v", err)
	}

	return org, nil
}

// OrganizationDepartmentList gets a list of organization departments
func (d *OrganizationService) OrganizationDepartmentList(ctx context.Context, orgID string, limit int, offset int) []*thunderdome.Department {
	var departments = make([]*thunderdome.Department, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT d.id, d.name, d.color, d.logo_version, d.organization_id, d.created_date, d.updated_date
        FROM thunderdome.organization_department d
        WHERE d.organization_id = $1
        ORDER BY d.created_date
		LIMIT $2
		OFFSET $3;`,
		orgID,
		limit,
		offset,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var department thunderdome.Department

			if err := rows.Scan(
				&department.ID,
				&department.Name,
				&department.Color,
				&department.LogoVersion,
				&department.OrganizationID,
				&department.CreatedDate,
				&department.UpdatedDate,
			); err != nil {
				d.Logger.Ctx(ctx).Error("department_list query scan error", zap.Error(err))
			} else {
				departments = append(departments, &department)
			}
		}
	} else {
		d.Logger.Ctx(ctx).Error("department_list query error", zap.Error(err))
	}

	return departments
}

// OrganizationDepartmentListByUser gets a list of the organization departments the user is a member of
func (d *OrganizationService) OrganizationDepartmentListByUser(ctx context.Context, orgID string, userID string, limit int, offset int) []*thunderdome.Department {
	var departments = make([]*thunderdome.Department, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT d.id, d.name, d.color, d.logo_version, d.organization_id, d.created_date, d.updated_date
        FROM thunderdome.organization_department d
        JOIN thunderdome.active_department_user du ON du.department_id = d.id AND du.user_id = $2
        WHERE d.organization_id = $1
        ORDER BY d.created_date
		LIMIT $3
		OFFSET $4;`,
		orgID,
		userID,
		limit,
		offset,
	)
	if err != nil {
		d.Logger.Ctx(ctx).Error("OrganizationDepartmentListByUser query error", zap.Error(err))
		return departments
	}
	defer rows.Close()

	for rows.Next() {
		var department thunderdome.Department

		if err := rows.Scan(
			&department.ID,
			&department.Name,
			&department.Color,
			&department.LogoVersion,
			&department.OrganizationID,
			&department.CreatedDate,
			&department.UpdatedDate,
		); err != nil {
			d.Logger.Ctx(ctx).Error("OrganizationDepartmentListByUser query scan error", zap.Error(err))
		} else {
			departments = append(departments, &department)
		}
	}
	if err := rows.Err(); err != nil {
		d.Logger.Ctx(ctx).Error("OrganizationDepartmentListByUser rows error", zap.Error(err))
	}

	return departments
}

// DepartmentCreate creates an organization department
func (d *OrganizationService) DepartmentCreate(ctx context.Context, orgID string, orgName string, color string) (*thunderdome.Department, error) {
	od := &thunderdome.Department{}

	err := d.DB.QueryRowContext(ctx, `
		INSERT INTO thunderdome.organization_department (name, organization_id, color)
		 VALUES ($1, $2, $3) RETURNING id, name, color, logo_version, created_date, updated_date;`,
		orgName,
		orgID,
		thunderdome.EntityColorOrDefault(color),
	).Scan(&od.ID, &od.Name, &od.Color, &od.LogoVersion, &od.CreatedDate, &od.UpdatedDate)

	if err != nil {
		return nil, fmt.Errorf("department create query error: %v", err)
	}

	return od, nil
}

// DepartmentUpdate updates an organization department
func (d *OrganizationService) DepartmentUpdate(ctx context.Context, deptID string, deptName string, color string) (*thunderdome.Department, error) {
	od := &thunderdome.Department{}

	err := d.DB.QueryRowContext(ctx, `
		UPDATE thunderdome.organization_department
		SET name = $1, color = COALESCE(NULLIF($3, ''), color), updated_date = NOW()
		WHERE id = $2
		RETURNING id, name, color, logo_version, organization_id, created_date, updated_date;`,
		deptName,
		deptID,
		color,
	).Scan(&od.ID, &od.Name, &od.Color, &od.LogoVersion, &od.OrganizationID, &od.CreatedDate, &od.UpdatedDate)

	if err != nil {
		return nil, fmt.Errorf("department update query error: %v", err)
	}

	return od, nil
}

// DepartmentTeamList gets a list of department teams
func (d *OrganizationService) DepartmentTeamList(ctx context.Context, departmentID string, limit int, offset int) []*thunderdome.Team {
	var teams = make([]*thunderdome.Team, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT t.id, t.name, t.color, t.logo_version, t.created_date, t.updated_date
        FROM thunderdome.team t
        WHERE t.department_id = $1
        ORDER BY t.created_date
		LIMIT $2
		OFFSET $3;`,
		departmentID,
		limit,
		offset,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var team thunderdome.Team

			if err := rows.Scan(
				&team.ID,
				&team.Name,
				&team.Color,
				&team.LogoVersion,
				&team.CreatedDate,
				&team.UpdatedDate,
			); err != nil {
				d.Logger.Ctx(ctx).Error("department_team_list query scan error", zap.Error(err))
			} else {
				teams = append(teams, &team)
			}
		}
	} else {
		d.Logger.Ctx(ctx).Error("department_team_list query error", zap.Error(err))
	}

	return teams
}

// DepartmentTeamListByUser gets a list of the department teams the user is a member of
func (d *OrganizationService) DepartmentTeamListByUser(ctx context.Context, departmentID string, userID string, limit int, offset int) []*thunderdome.Team {
	return d.queryTeams(ctx, "DepartmentTeamListByUser",
		`SELECT t.id, t.name, t.color, t.logo_version, t.created_date, t.updated_date
        FROM thunderdome.team t
        JOIN thunderdome.active_team_user tu ON tu.team_id = t.id AND tu.user_id = $2
        WHERE t.department_id = $1
        ORDER BY t.created_date
		LIMIT $3
		OFFSET $4;`,
		departmentID,
		userID,
		limit,
		offset,
	)
}

// DepartmentTeamCreate creates a department team
func (d *OrganizationService) DepartmentTeamCreate(ctx context.Context, departmentID string, teamName string, color string) (*thunderdome.Team, error) {
	t := &thunderdome.Team{}

	err := d.DB.QueryRowContext(ctx, `
		INSERT INTO thunderdome.team (name, department_id, color)
		VALUES ($1, $2, $3) RETURNING id, name, color, logo_version, created_date, updated_date;`,
		teamName,
		departmentID,
		thunderdome.EntityColorOrDefault(color),
	).Scan(&t.ID, &t.Name, &t.Color, &t.LogoVersion, &t.CreatedDate, &t.UpdatedDate)

	if err != nil {
		return nil, fmt.Errorf("department team create query error: %v", err)
	}

	return t, nil
}

// DepartmentUserList gets a list of department users
func (d *OrganizationService) DepartmentUserList(ctx context.Context, departmentID string, limit int, offset int) []*thunderdome.DepartmentUser {
	var users = make([]*thunderdome.DepartmentUser, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name, COALESCE(u.email, ''), du.role, u.avatar, COALESCE(u.picture, ''), du.title, du.notes,
			COALESCE(ou.title, ''),
			CASE WHEN ou.title <> '' THEN 'organization' ELSE '' END,
			NOT EXISTS (SELECT 1 FROM thunderdome.active_department_user a
				WHERE a.department_id = du.department_id AND a.user_id = du.user_id), du.disabled_date IS NOT NULL
        FROM thunderdome.department_user du
        LEFT JOIN thunderdome.users u ON du.user_id = u.id
        LEFT JOIN thunderdome.organization_department od ON od.id = du.department_id
        LEFT JOIN thunderdome.organization_user ou
            ON ou.organization_id = od.organization_id AND ou.user_id = du.user_id
        WHERE du.department_id = $1
        ORDER BY du.created_date
		LIMIT $2
		OFFSET $3;`,
		departmentID,
		limit,
		offset,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var usr thunderdome.DepartmentUser

			if err := rows.Scan(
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
				d.Logger.Ctx(ctx).Error("department_user_list query scan error", zap.Error(err))
			} else {
				usr.GravatarHash = db.CreateGravatarHash(usr.Email)
				users = append(users, &usr)
			}
		}
	} else {
		d.Logger.Ctx(ctx).Error("department_user_list query error", zap.Error(err))
	}

	return users
}

// DepartmentAddUser adds a member of the department's organization to the department
func (d *OrganizationService) DepartmentAddUser(ctx context.Context, departmentID string, userID string, role string) (string, error) {
	if err := d.refuseDisabledInDepartment(ctx, departmentID, personByID, userID); err != nil {
		return "", err
	}

	result, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.department_user (department_id, user_id, role)
		SELECT od.id, ou.user_id, $3::text
		FROM thunderdome.organization_department od
		JOIN thunderdome.active_organization_user ou ON ou.organization_id = od.organization_id AND ou.user_id = $2
		WHERE od.id = $1;`,
		departmentID,
		userID,
		role,
	)

	if err != nil {
		return "", fmt.Errorf("department add user query error: %v", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("department add user rows affected error: %v", err)
	}
	if rows == 0 {
		return "", errors.New("department add user error: user is not a member of the organization")
	}

	return departmentID, nil
}

// DepartmentUpsertUser adds a user to an organization department if not existing otherwise does nothing
func (d *OrganizationService) DepartmentUpsertUser(ctx context.Context, departmentID string, userID string, role string) (string, error) {
	_, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;`,
		departmentID,
		userID,
		role,
	)

	if err != nil {
		return "", fmt.Errorf("department add user query error: %v", err)
	}

	return departmentID, nil
}

// DepartmentUpdateUser updates an organization department user, a nil title or notes leaves the existing value unchanged
func (d *OrganizationService) DepartmentUpdateUser(ctx context.Context, departmentID string, userID string, role string, title *string, notes *string) (string, error) {
	_, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.department_user
		SET role = $3, title = COALESCE($4, title), notes = COALESCE($5, notes)
		WHERE department_id = $1 AND user_id = $2;`,
		departmentID,
		userID,
		role,
		title,
		notes,
	)

	if err != nil {
		return "", fmt.Errorf("department update user query error: %v", err)
	}

	return departmentID, nil
}

// DepartmentRemoveUser removes a user from a department (and department teams)
func (d *OrganizationService) DepartmentRemoveUser(ctx context.Context, departmentID string, userID string) error {
	if err := revokeProjectAccess(ctx, d.DB, departmentProjects, departmentID, userID); err != nil {
		return fmt.Errorf("department remove user: %w", err)
	}

	_, err := d.DB.ExecContext(ctx,
		`CALL thunderdome.department_user_remove($1, $2);`,
		departmentID,
		userID,
	)

	if err != nil {
		return fmt.Errorf("department remove user query error: %v", err)
	}

	// the procedure commits as it goes, so what follows has its own transaction
	return endDepartmentRolesIn(ctx, d.DB, departmentID, userID, func(*sql.Tx) error { return nil })
}

// DepartmentTeamUserRole gets a users role in organization department team
func (d *OrganizationService) DepartmentTeamUserRole(ctx context.Context, userID string, orgID string, departmentID string, teamID string) (string, string, string, error) {
	var orgRole string
	var departmentRole string
	var teamRole string

	err := d.DB.QueryRowContext(ctx,
		`SELECT ou.role AS orgRole, COALESCE(du.role, '') AS departmentRole, COALESCE(tu.role, '') AS teamRole
        FROM thunderdome.active_organization_user ou
        LEFT JOIN thunderdome.active_department_user du ON du.user_id = $1 AND du.department_id = $3
        LEFT JOIN thunderdome.active_team_user tu ON tu.user_id = $1 AND tu.team_id = $4
        WHERE ou.organization_id = $2 AND ou.user_id = $1;`,
		userID,
		orgID,
		departmentID,
		teamID,
	).Scan(
		&orgRole,
		&departmentRole,
		&teamRole,
	)
	if err != nil {
		return "", "", "", fmt.Errorf("error getting department team users role: %v", err)
	}

	return orgRole, departmentRole, teamRole, nil
}

// DepartmentDelete deletes a department
func (d *OrganizationService) DepartmentDelete(ctx context.Context, departmentID string) error {
	return endDepartmentRolesIn(ctx, d.DB, departmentID, "", func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.organization_department WHERE id = $1;`, departmentID,
		); err != nil {
			return fmt.Errorf("department delete query error: %v", err)
		}

		return nil
	})
}

// DepartmentInviteUser invites a user to an organization
func (d *OrganizationService) DepartmentInviteUser(ctx context.Context, deptID string, email string, role string) (string, error) {
	if err := d.refuseDisabledInDepartment(ctx, deptID, personByEmail, email); err != nil {
		return "", err
	}

	var inviteID string
	// a new invite replaces any earlier one to the same address, expired or not
	err := d.DB.QueryRowContext(ctx,
		`WITH replaced AS (
			DELETE FROM thunderdome.department_user_invite WHERE department_id = $1 AND LOWER(email) = LOWER($2)
		), invite AS (
			INSERT INTO thunderdome.department_user_invite (department_id, email, role) VALUES ($1, $2, $3)
			RETURNING invite_id, department_id, email, role, expire_date
		), notified AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data, expire_date)
			SELECT u.id, $4::text, i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.expire_date
			FROM invite i
			JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
			JOIN thunderdome.organization_department p ON p.id = i.department_id
		)
		SELECT invite_id FROM invite`,
		deptID,
		email,
		role,
		thunderdome.NotificationTypeDepartmentInvite,
	).Scan(&inviteID)

	if err != nil {
		return "", fmt.Errorf("department invite user query error: %v", err)
	}

	return inviteID, nil
}

// DepartmentUserGetInviteByID gets a departments user invite
func (d *OrganizationService) DepartmentUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.DepartmentUserInvite, error) {
	inv := thunderdome.DepartmentUserInvite{}
	err := d.DB.QueryRowContext(ctx,
		`SELECT invite_id, department_id, email, role, created_date, expire_date
 				FROM thunderdome.department_user_invite WHERE invite_id = $1 AND expire_date > CURRENT_TIMESTAMP;`,
		inviteID,
	).Scan(&inv.InviteID, &inv.DepartmentID, &inv.Email, &inv.Role, &inv.CreatedDate, &inv.ExpireDate)

	if err != nil {
		return inv, fmt.Errorf("department get user invite query error: %w", err)
	}

	return inv, nil
}

// DepartmentDeleteUserInvite deletes a user department invite
func (d *OrganizationService) DepartmentDeleteUserInvite(ctx context.Context, departmentID string, inviteID string) error {
	_, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.department_user_invite WHERE department_id = $1 AND invite_id = $2;`,
		departmentID,
		inviteID,
	)

	if err != nil {
		return fmt.Errorf("department delete user invite query error: %v", err)
	}

	return nil
}

// DepartmentGetUserInvites gets the department's invites, including those that expired in the last 30 days
func (d *OrganizationService) DepartmentGetUserInvites(ctx context.Context, deptID string) ([]thunderdome.DepartmentUserInvite, error) {
	var invites = make([]thunderdome.DepartmentUserInvite, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT invite_id, department_id, email, role, created_date, expire_date, expire_date <= CURRENT_TIMESTAMP
				FROM thunderdome.department_user_invite
				WHERE department_id = $1 AND expire_date > NOW() - INTERVAL '30 days'
				ORDER BY created_date DESC;`,
		deptID,
	)
	if err != nil {
		return nil, fmt.Errorf("department get user invites query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var invite thunderdome.DepartmentUserInvite
		if err := rows.Scan(
			&invite.InviteID,
			&invite.DepartmentID,
			&invite.Email,
			&invite.Role,
			&invite.CreatedDate,
			&invite.ExpireDate,
			&invite.Expired,
		); err != nil {
			return nil, fmt.Errorf("department get user invites scan error: %w", err)
		}
		invites = append(invites, invite)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("department get user invites query error: %w", err)
	}

	return invites, nil
}

// DepartmentRenewUserInvite gives a department's invite, expired or not, another 30 days and returns it
func (d *OrganizationService) DepartmentRenewUserInvite(
	ctx context.Context, deptID string, inviteID string,
) (thunderdome.DepartmentUserInvite, error) {
	var invite thunderdome.DepartmentUserInvite
	if err := d.refuseDisabledInDepartment(ctx, deptID,
		`LOWER(u.email) = (SELECT LOWER(i.email) FROM thunderdome.department_user_invite i
		WHERE i.department_id = $1 AND i.invite_id = $2)`, inviteID); err != nil {
		return invite, err
	}
	err := d.DB.QueryRowContext(ctx,
		`WITH invite AS (
			UPDATE thunderdome.department_user_invite SET expire_date = NOW() + INTERVAL '30 days'
			WHERE department_id = $1 AND invite_id = $2
			RETURNING invite_id, department_id, email, role, created_date, expire_date
		), notified AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data, expire_date)
			SELECT u.id, $3::text, i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.expire_date
			FROM invite i
			JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
			JOIN thunderdome.organization_department p ON p.id = i.department_id
			-- a resend replaces an earlier notification, read or dismissed, with a new one
			ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
				expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL
		)
		SELECT i.invite_id, i.department_id, p.name, i.email, i.role, i.created_date, i.expire_date
		FROM invite i
		JOIN thunderdome.organization_department p ON p.id = i.department_id`,
		deptID, inviteID, thunderdome.NotificationTypeDepartmentInvite,
	).Scan(&invite.InviteID, &invite.DepartmentID, &invite.DepartmentName, &invite.Email, &invite.Role,
		&invite.CreatedDate, &invite.ExpireDate)
	if errors.Is(err, sql.ErrNoRows) {
		return invite, thunderdome.ErrInviteNotFound
	}
	if err != nil {
		return invite, fmt.Errorf("department renew user invite query error: %w", err)
	}

	return invite, nil
}

// DepartmentGetUserPendingInvites gets pending department invites for a user by email
func (d *OrganizationService) DepartmentGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.DepartmentUserInvite, error) {
	var invites = make([]thunderdome.DepartmentUserInvite, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT dui.invite_id, dui.department_id, od.name, dui.email, dui.role, dui.created_date, dui.expire_date
				FROM thunderdome.department_user_invite dui
				LEFT JOIN thunderdome.organization_department od ON dui.department_id = od.id
				WHERE LOWER(dui.email) = LOWER($1)
					AND dui.expire_date > CURRENT_TIMESTAMP
				ORDER BY dui.created_date DESC;`,
		email,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var invite thunderdome.DepartmentUserInvite

			if err := rows.Scan(
				&invite.InviteID,
				&invite.DepartmentID,
				&invite.DepartmentName,
				&invite.Email,
				&invite.Role,
				&invite.CreatedDate,
				&invite.ExpireDate,
			); err != nil {
				d.Logger.Ctx(ctx).Error("DepartmentGetUserPendingInvites query scan error", zap.Error(err))
			} else {
				invites = append(invites, invite)
			}
		}
	} else {
		if !errors.Is(err, sql.ErrNoRows) {
			d.Logger.Ctx(ctx).Error("DepartmentGetUserPendingInvites query error", zap.Error(err))
		}
	}

	return invites, nil
}
