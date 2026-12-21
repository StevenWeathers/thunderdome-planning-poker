package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.uber.org/zap"
)

// OrganizationService represents the database service for organizations
type OrganizationService struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// OrganizationGetByID gets an organization by ID
func (d *OrganizationService) OrganizationGetByID(ctx context.Context, orgID string) (*thunderdome.Organization, error) {
	var org = &thunderdome.Organization{}

	err := d.DB.QueryRowContext(ctx,
		`SELECT o.id, o.name, o.color, o.logo_version, o.created_date, o.updated_date,
 		CASE WHEN s.id IS NOT NULL AND s.expires > NOW() AND s.active = true THEN true ELSE false END AS is_subscribed
        FROM thunderdome.organization o
        LEFT JOIN thunderdome.subscription s ON o.id = s.organization_id
        WHERE o.id = $1;`,
		orgID,
	).Scan(
		&org.ID,
		&org.Name,
		&org.Color,
		&org.LogoVersion,
		&org.CreatedDate,
		&org.UpdatedDate,
		&org.Subscribed,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("error getting organization: %v", err)
	} else if err != nil && errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("ORGANIZATION_NOT_FOUND")
	}

	return org, nil
}

// OrganizationUserRole gets a user's role in organization
func (d *OrganizationService) OrganizationUserRole(ctx context.Context, UserID string, orgID string) (string, error) {
	var role string

	err := d.DB.QueryRowContext(ctx,
		`SELECT ou.role
    FROM thunderdome.active_organization_user ou
    WHERE ou.organization_id = $2 AND ou.user_id = $1;`,
		UserID,
		orgID,
	).Scan(
		&role,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("error getting organization users role: %v", err)
	} else if err != nil && errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("USER_ROLE_NOT_FOUND")
	}

	return role, nil
}

// OrganizationPathExists checks that the team, or the department when teamID is empty, belongs to the organization.
// When both departmentID and teamID are given the team must also belong to the department.
func (d *OrganizationService) OrganizationPathExists(ctx context.Context, orgID string, departmentID string, teamID string) (bool, error) {
	var exists bool
	var row *sql.Row

	if teamID == "" {
		row = d.DB.QueryRowContext(ctx,
			`SELECT EXISTS (
				SELECT 1 FROM thunderdome.organization_department
				WHERE organization_id = $1 AND id = $2
			);`,
			orgID,
			departmentID,
		)
	} else {
		row = d.DB.QueryRowContext(ctx,
			`SELECT EXISTS (
				SELECT 1 FROM thunderdome.team t
				LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
				WHERE COALESCE(t.organization_id, od.organization_id) = $1
					AND t.id = $3
					AND ($2 = '' OR t.department_id = NULLIF($2, '')::uuid)
			);`,
			orgID,
			departmentID,
			teamID,
		)
	}

	if err := row.Scan(&exists); err != nil {
		return false, fmt.Errorf("organization path exists query error: %v", err)
	}

	return exists, nil
}

// OrganizationListByUser gets a list of organizations the user is apart of
func (d *OrganizationService) OrganizationListByUser(ctx context.Context, userID string, limit int, offset int) []*thunderdome.UserOrganization {
	var organizations = make([]*thunderdome.UserOrganization, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT o.id, o.name, o.color, o.logo_version, o.created_date, o.updated_date, ou.role
        FROM thunderdome.active_organization_user ou
        LEFT JOIN thunderdome.organization o ON ou.organization_id = o.id
        WHERE ou.user_id = $1
        ORDER BY created_date
		LIMIT $2
		OFFSET $3;`,
		userID,
		limit,
		offset,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var org thunderdome.UserOrganization

			if err := rows.Scan(
				&org.ID,
				&org.Name,
				&org.Color,
				&org.LogoVersion,
				&org.CreatedDate,
				&org.UpdatedDate,
				&org.Role,
			); err != nil {
				d.Logger.Ctx(ctx).Error("organization_list_by_user query scan error", zap.Error(err))
			} else {
				organizations = append(organizations, &org)
			}
		}
	} else {
		d.Logger.Ctx(ctx).Error("organization_list_by_user query error", zap.Error(err))
	}

	return organizations
}

// OrganizationCreate creates an organization
func (d *OrganizationService) OrganizationCreate(ctx context.Context, userID string, orgName string, color string) (*thunderdome.Organization, error) {
	o := &thunderdome.Organization{}

	err := inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `
			SELECT id, name, created_date, updated_date FROM thunderdome.organization_create($1, $2);`,
			userID,
			orgName,
		).Scan(&o.ID, &o.Name, &o.CreatedDate, &o.UpdatedDate); err != nil {
			return err
		}

		o.Color = thunderdome.EntityColorOrDefault(color)
		if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.organization SET color = $2 WHERE id = $1;`, o.ID, o.Color); err != nil {
			return err
		}

		if err := seedContactFields(ctx, tx, o.ID); err != nil {
			return err
		}
		return seedOrganizationRoles(ctx, tx, o.ID)
	})

	if err != nil {
		return nil, fmt.Errorf("organization create query error :%v", err)
	}

	return o, nil
}

// OrganizationUpdate updates an organization
func (d *OrganizationService) OrganizationUpdate(ctx context.Context, orgID string, orgName string, color string) (*thunderdome.Organization, error) {
	o := &thunderdome.Organization{}

	err := d.DB.QueryRowContext(ctx, `
		UPDATE thunderdome.organization
		SET name = $1, color = COALESCE(NULLIF($3, ''), color), updated_date = NOW()
		WHERE id = $2
		RETURNING id, name, color, logo_version, created_date, updated_date;`,
		orgName, orgID, color,
	).Scan(&o.ID, &o.Name, &o.Color, &o.LogoVersion, &o.CreatedDate, &o.UpdatedDate)
	if err != nil {
		return nil, fmt.Errorf("organization update query error :%v", err)
	}

	return o, nil
}

// OrganizationUserList gets a list of organization users
func (d *OrganizationService) OrganizationUserList(ctx context.Context, orgID string, limit int, offset int) []*thunderdome.OrganizationUser {
	var users = make([]*thunderdome.OrganizationUser, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT u.id, u.name, COALESCE(u.email, ''), ou.role, u.avatar, COALESCE(u.picture, ''), ou.title, ou.notes,
			ou.disabled_date IS NOT NULL
        FROM thunderdome.organization_user ou
        LEFT JOIN thunderdome.users u ON ou.user_id = u.id
        WHERE ou.organization_id = $1
        ORDER BY ou.created_date
		LIMIT $2
		OFFSET $3;`,
		orgID,
		limit,
		offset,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var usr thunderdome.OrganizationUser

			if err := rows.Scan(
				&usr.ID,
				&usr.Name,
				&usr.Email,
				&usr.Role,
				&usr.Avatar,
				&usr.PictureURL,
				&usr.Title,
				&usr.Notes,
				&usr.Disabled,
			); err != nil {
				d.Logger.Ctx(ctx).Error("organization_user_list query scan error", zap.Error(err))
			} else {
				usr.DisabledHere = usr.Disabled
				usr.GravatarHash = db.CreateGravatarHash(usr.Email)
				users = append(users, &usr)
			}
		}
	} else {
		d.Logger.Ctx(ctx).Error("organization_user_list query error", zap.Error(err))
	}

	return users
}

// OrganizationAddUser adds a user to an organization
func (d *OrganizationService) OrganizationAddUser(ctx context.Context, orgID string, userID string, role string) (string, error) {
	if err := d.refuseDisabledInOrganization(ctx, orgID, personByID, userID); err != nil {
		return "", err
	}

	_, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3);`,
		orgID,
		userID,
		role,
	)

	if err != nil {
		return "", fmt.Errorf("organization add user query error: %v", err)
	}

	return orgID, nil
}

// OrganizationUpsertUser adds a user to an organization if not existing otherwise does nothing
func (d *OrganizationService) OrganizationUpsertUser(ctx context.Context, orgID string, userID string, role string) (string, error) {
	_, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;`,
		orgID,
		userID,
		role,
	)

	if err != nil {
		return "", fmt.Errorf("organization upsert user query error: %v", err)
	}

	return orgID, nil
}

// OrganizationUpdateUser updates an organization user, a nil title or notes leaves the existing value unchanged
func (d *OrganizationService) OrganizationUpdateUser(ctx context.Context, orgID string, userID string, role string, title *string, notes *string) (string, error) {
	_, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.organization_user
		SET role = $3, title = COALESCE($4, title), notes = COALESCE($5, notes)
		WHERE organization_id = $1 AND user_id = $2;`,
		orgID,
		userID,
		role,
		title,
		notes,
	)

	if err != nil {
		return "", fmt.Errorf("organization update user query error: %v", err)
	}

	return orgID, nil
}

// OrganizationRemoveUser removes a user from an organization
func (d *OrganizationService) OrganizationRemoveUser(ctx context.Context, orgID string, userID string) error {
	if err := revokeProjectAccess(ctx, d.DB, organizationProjects, orgID, userID); err != nil {
		return fmt.Errorf("organization remove user: %w", err)
	}

	// the procedure commits as it goes, so it can't be part of the transaction below
	if _, err := d.DB.ExecContext(ctx, `CALL thunderdome.organization_user_remove($1, $2);`, orgID, userID); err != nil {
		return fmt.Errorf("organization remove user query error: %v", err)
	}

	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, orgID, "FOR UPDATE"); err != nil {
			return fmt.Errorf("organization remove user: %w", err)
		}

		return endMemberLinks(ctx, tx, orgID, userID)
	})
}

// OrganizationInviteUser invites a user to an organization
func (d *OrganizationService) OrganizationInviteUser(ctx context.Context, orgID string, email string, role string) (string, error) {
	if err := d.refuseDisabledInOrganization(ctx, orgID, personByEmail, email); err != nil {
		return "", err
	}

	var inviteID string
	// a new invite replaces any earlier one to the same address, expired or not
	err := d.DB.QueryRowContext(ctx,
		`WITH replaced AS (
			DELETE FROM thunderdome.organization_user_invite WHERE organization_id = $1 AND LOWER(email) = LOWER($2)
		), invite AS (
			INSERT INTO thunderdome.organization_user_invite (organization_id, email, role) VALUES ($1, $2, $3)
			RETURNING invite_id, organization_id, email, role, expire_date
		), notified AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data, expire_date)
			SELECT u.id, $4::text, i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.expire_date
			FROM invite i
			JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
			JOIN thunderdome.organization p ON p.id = i.organization_id
		)
		SELECT invite_id FROM invite`,
		orgID,
		email,
		role,
		thunderdome.NotificationTypeOrganizationInvite,
	).Scan(&inviteID)

	if err != nil {
		return "", fmt.Errorf("organization invite user query error: %v", err)
	}

	return inviteID, nil
}

// OrganizationUserGetInviteByID gets an organization user invite
func (d *OrganizationService) OrganizationUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.OrganizationUserInvite, error) {
	oui := thunderdome.OrganizationUserInvite{}
	err := d.DB.QueryRowContext(ctx,
		`SELECT invite_id, organization_id, email, role, created_date, expire_date
 				FROM thunderdome.organization_user_invite WHERE invite_id = $1 AND expire_date > CURRENT_TIMESTAMP;`,
		inviteID,
	).Scan(&oui.InviteID, &oui.OrganizationID, &oui.Email, &oui.Role, &oui.CreatedDate, &oui.ExpireDate)

	if err != nil {
		d.Logger.Ctx(ctx).Error("OrganizationUserGetInviteByID query error	", zap.Error(err),
			zap.String("invite_id", inviteID))
		return oui, fmt.Errorf("organization get user invite query error: %w", err)
	}

	return oui, nil
}

// OrganizationDeleteUserInvite deletes a user organization invite
func (d *OrganizationService) OrganizationDeleteUserInvite(ctx context.Context, orgID string, inviteID string) error {
	_, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.organization_user_invite WHERE organization_id = $1 AND invite_id = $2;`,
		orgID,
		inviteID,
	)

	if err != nil {
		return fmt.Errorf("organization delete user invite query error: %v", err)
	}

	return nil
}

// OrganizationGetUserInvites gets the organization's invites, including those that expired in the last 30 days
func (d *OrganizationService) OrganizationGetUserInvites(ctx context.Context, orgID string) ([]thunderdome.OrganizationUserInvite, error) {
	var invites = make([]thunderdome.OrganizationUserInvite, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT invite_id, organization_id, email, role, created_date, expire_date, expire_date <= CURRENT_TIMESTAMP
				FROM thunderdome.organization_user_invite
				WHERE organization_id = $1 AND expire_date > NOW() - INTERVAL '30 days'
				ORDER BY created_date DESC;`,
		orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization get user invites query error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var invite thunderdome.OrganizationUserInvite
		if err := rows.Scan(
			&invite.InviteID,
			&invite.OrganizationID,
			&invite.Email,
			&invite.Role,
			&invite.CreatedDate,
			&invite.ExpireDate,
			&invite.Expired,
		); err != nil {
			return nil, fmt.Errorf("organization get user invites scan error: %w", err)
		}
		invites = append(invites, invite)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization get user invites query error: %w", err)
	}

	return invites, nil
}

// OrganizationRenewUserInvite gives an organization's invite, expired or not, another 30 days and returns it
func (d *OrganizationService) OrganizationRenewUserInvite(
	ctx context.Context, orgID string, inviteID string,
) (thunderdome.OrganizationUserInvite, error) {
	var invite thunderdome.OrganizationUserInvite
	if err := d.refuseDisabledInOrganization(ctx, orgID,
		`LOWER(u.email) = (SELECT LOWER(i.email) FROM thunderdome.organization_user_invite i
		WHERE i.organization_id = $1 AND i.invite_id = $2)`, inviteID); err != nil {
		return invite, err
	}
	err := d.DB.QueryRowContext(ctx,
		`WITH invite AS (
			UPDATE thunderdome.organization_user_invite SET expire_date = NOW() + INTERVAL '30 days'
			WHERE organization_id = $1 AND invite_id = $2
			RETURNING invite_id, organization_id, email, role, created_date, expire_date
		), notified AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data, expire_date)
			SELECT u.id, $3::text, i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.expire_date
			FROM invite i
			JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
			JOIN thunderdome.organization p ON p.id = i.organization_id
			-- a resend replaces an earlier notification, read or dismissed, with a new one
			ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
				expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL
		)
		SELECT i.invite_id, i.organization_id, p.name, i.email, i.role, i.created_date, i.expire_date
		FROM invite i
		JOIN thunderdome.organization p ON p.id = i.organization_id`,
		orgID, inviteID, thunderdome.NotificationTypeOrganizationInvite,
	).Scan(&invite.InviteID, &invite.OrganizationID, &invite.OrganizationName, &invite.Email, &invite.Role,
		&invite.CreatedDate, &invite.ExpireDate)
	if errors.Is(err, sql.ErrNoRows) {
		return invite, thunderdome.ErrInviteNotFound
	}
	if err != nil {
		return invite, fmt.Errorf("organization renew user invite query error: %w", err)
	}

	return invite, nil
}

// OrganizationGetUserPendingInvites gets pending organization invites for a user by email
func (d *OrganizationService) OrganizationGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.OrganizationUserInvite, error) {
	var invites = make([]thunderdome.OrganizationUserInvite, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT oui.invite_id, oui.organization_id, o.name, oui.email, oui.role, oui.created_date, oui.expire_date
				FROM thunderdome.organization_user_invite oui
				LEFT JOIN thunderdome.organization o ON oui.organization_id = o.id
				WHERE LOWER(oui.email) = LOWER($1)
					AND oui.expire_date > CURRENT_TIMESTAMP
				ORDER BY oui.created_date DESC;`,
		email,
	)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var invite thunderdome.OrganizationUserInvite

			if err := rows.Scan(
				&invite.InviteID,
				&invite.OrganizationID,
				&invite.OrganizationName,
				&invite.Email,
				&invite.Role,
				&invite.CreatedDate,
				&invite.ExpireDate,
			); err != nil {
				d.Logger.Ctx(ctx).Error("OrganizationGetUserPendingInvites query scan error", zap.Error(err))
			} else {
				invites = append(invites, invite)
			}
		}
	} else {
		if !errors.Is(err, sql.ErrNoRows) {
			d.Logger.Ctx(ctx).Error("OrganizationGetUserPendingInvites query error", zap.Error(err))
		}
	}

	return invites, nil
}

// OrganizationTeamList gets a list of organization teams
func (d *OrganizationService) OrganizationTeamList(ctx context.Context, orgID string, limit int, offset int) []*thunderdome.Team {
	var teams = make([]*thunderdome.Team, 0)
	rows, err := d.DB.QueryContext(ctx,
		`SELECT t.id, t.name, t.color, t.logo_version, t.created_date, t.updated_date
        FROM thunderdome.team t
        WHERE t.organization_id = $1
        ORDER BY t.created_date
		LIMIT $2
		OFFSET $3;`,
		orgID,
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
				d.Logger.Ctx(ctx).Error("organization_team_list query scan error", zap.Error(err))
			} else {
				teams = append(teams, &team)
			}
		}
	} else {
		d.Logger.Ctx(ctx).Error("organization_team_list query error", zap.Error(err))
	}

	return teams
}

// OrganizationTeamListByUser gets a list of the organization teams the user is a member of
func (d *OrganizationService) OrganizationTeamListByUser(ctx context.Context, orgID string, userID string, limit int, offset int) []*thunderdome.Team {
	return d.queryTeams(ctx, "OrganizationTeamListByUser",
		`SELECT t.id, t.name, t.color, t.logo_version, t.created_date, t.updated_date
        FROM thunderdome.team t
        JOIN thunderdome.active_team_user tu ON tu.team_id = t.id AND tu.user_id = $2
        WHERE t.organization_id = $1
        ORDER BY t.created_date
		LIMIT $3
		OFFSET $4;`,
		orgID,
		userID,
		limit,
		offset,
	)
}

// queryTeams runs a query selecting team id, name, created_date and updated_date
func (d *OrganizationService) queryTeams(ctx context.Context, action string, query string, args ...any) []*thunderdome.Team {
	var teams = make([]*thunderdome.Team, 0)
	rows, err := d.DB.QueryContext(ctx, query, args...)
	if err != nil {
		d.Logger.Ctx(ctx).Error(action+" query error", zap.Error(err))
		return teams
	}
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
			d.Logger.Ctx(ctx).Error(action+" query scan error", zap.Error(err))
		} else {
			teams = append(teams, &team)
		}
	}
	if err := rows.Err(); err != nil {
		d.Logger.Ctx(ctx).Error(action+" rows error", zap.Error(err))
	}

	return teams
}

// OrganizationTeamCreate creates an organization team
func (d *OrganizationService) OrganizationTeamCreate(ctx context.Context, orgID string, teamName string, color string) (*thunderdome.Team, error) {
	t := &thunderdome.Team{}

	err := d.DB.QueryRowContext(ctx, `
		INSERT INTO thunderdome.team (name, organization_id, color)
		VALUES ($1, $2, $3) RETURNING id, name, color, logo_version, created_date, updated_date;`,
		teamName,
		orgID,
		thunderdome.EntityColorOrDefault(color),
	).Scan(&t.ID, &t.Name, &t.Color, &t.LogoVersion, &t.CreatedDate, &t.UpdatedDate)

	if err != nil {
		return nil, fmt.Errorf("organization create team query error: %v", err)
	}

	return t, nil
}

// OrganizationTeamUserRole gets a user's role in organization team
func (d *OrganizationService) OrganizationTeamUserRole(ctx context.Context, userID string, orgID string, teamID string) (string, string, error) {
	var orgRole string
	var teamRole string

	err := d.DB.QueryRowContext(ctx,
		`SELECT ou.role AS orgRole, COALESCE(tu.role, '') AS teamRole
        FROM thunderdome.active_organization_user ou
        LEFT JOIN thunderdome.active_team_user tu ON tu.user_id = $1 AND tu.team_id = $3
        WHERE ou.organization_id = $2 AND ou.user_id = $1;`,
		userID,
		orgID,
		teamID,
	).Scan(
		&orgRole,
		&teamRole,
	)
	if err != nil {
		return "", "", fmt.Errorf("error getting organization team users role: %v", err)
	}

	return orgRole, teamRole, nil
}

// OrganizationDelete deletes an organization
func (d *OrganizationService) OrganizationDelete(ctx context.Context, orgID string) error {
	_, err := d.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.organization WHERE id = $1;`,
		orgID,
	)

	if err != nil {
		return fmt.Errorf("organization delete query error: %v", err)
	}

	return nil
}

// OrganizationList gets a page of the organizations with search in their name, and how many have it in all
func (d *OrganizationService) OrganizationList(ctx context.Context, search string, limit int, offset int) ([]*thunderdome.Organization, int, error) {
	var organizations = make([]*thunderdome.Organization, 0)
	var count int
	const filter = `
		FROM thunderdome.organization o
		WHERE $1::text = '' OR o.name ILIKE '%' || $1 || '%' ESCAPE '\'`
	pattern := db.EscapeLike(search)

	if err := d.DB.QueryRowContext(ctx, `SELECT COUNT(*)`+filter, pattern).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("organization list count query error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT o.id, o.name, o.color, o.logo_version, o.created_date, o.updated_date`+filter+`
		ORDER BY o.created_date, o.id
		LIMIT $2
		OFFSET $3;`,
		pattern,
		limit,
		offset,
	)
	if err != nil {
		return nil, count, fmt.Errorf("organization list query error: %w", err)
	}

	defer rows.Close()
	for rows.Next() {
		var org thunderdome.Organization

		if err := rows.Scan(
			&org.ID,
			&org.Name,
			&org.Color,
			&org.LogoVersion,
			&org.CreatedDate,
			&org.UpdatedDate,
		); err != nil {
			d.Logger.Ctx(ctx).Error("organization_list scan error", zap.Error(err))
		} else {
			organizations = append(organizations, &org)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, count, fmt.Errorf("organization list rows error: %w", err)
	}

	return organizations, count, nil
}

// OrganizationIsSubscribed checks if an organization is subscribed
func (d *OrganizationService) OrganizationIsSubscribed(ctx context.Context, orgID string) (bool, error) {
	var subscribed bool

	err := d.DB.QueryRowContext(ctx,
		`SELECT
    COALESCE(
        (SELECT TRUE
         FROM thunderdome.subscription
         WHERE organization_id = $1
           AND active = TRUE
           AND expires > CURRENT_TIMESTAMP
         LIMIT 1),
        FALSE
    ) AS is_subscribed;`,
		orgID,
	).Scan(
		&subscribed,
	)
	if err != nil {
		return false, fmt.Errorf("error getting organization subscription: %v", err)
	}

	return subscribed, nil
}
