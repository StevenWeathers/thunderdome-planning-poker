package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsUserProjectMember returns whether the user has access to the project and their role in it.
// Admins of the owning team, department or organization, including the owner's parents, are project admins.
// Otherwise a direct project role applies, then membership of the owner itself, then of a team taking part.
// Membership of an organization or department only opens its public projects.
// Being a plain member of a parent grants nothing.
// A viewer of a public organization or department project who takes part through a team is a member.
func (s *Service) IsUserProjectMember(ctx context.Context, userID, projectID string) (bool, string, error) {
	var (
		ownerIsTeam, ownerIsDepartment, isPublic       bool
		projectRole, teamRole, departmentRole, orgRole sql.NullString
		// unset when in no team taking part, false when only ever as a viewer
		projectTeamParticipant sql.NullBool
	)

	err := s.DB.QueryRowContext(ctx,
		`SELECT p.team_id IS NOT NULL, p.department_id IS NOT NULL, p.is_public, pu.role, tu.role, du.role, ou.role,
			(
				SELECT BOOL_OR(atu.role <> 'VIEWER') FROM thunderdome.project_team pt
				JOIN thunderdome.team at ON at.id = pt.team_id
				JOIN thunderdome.active_team_user atu ON atu.team_id = pt.team_id AND atu.user_id = $1
				WHERE pt.project_id = p.id AND `+teamEligible("p", "at")+`
			)
		FROM thunderdome.project p
		LEFT JOIN thunderdome.team t ON t.id = p.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
		LEFT JOIN thunderdome.active_project_user pu ON pu.project_id = p.id AND pu.user_id = $1
		LEFT JOIN thunderdome.active_team_user tu ON tu.team_id = p.team_id AND tu.user_id = $1
		LEFT JOIN thunderdome.active_department_user du
			ON du.department_id = COALESCE(p.department_id, t.department_id) AND du.user_id = $1
		LEFT JOIN thunderdome.active_organization_user ou
			ON ou.organization_id = COALESCE(p.organization_id, t.organization_id, od.organization_id)
			AND ou.user_id = $1
		WHERE p.id = $2`,
		userID, projectID,
	).Scan(&ownerIsTeam, &ownerIsDepartment, &isPublic, &projectRole, &teamRole, &departmentRole, &orgRole, &projectTeamParticipant)
	if err != nil {
		return false, "", fmt.Errorf("check project membership error: %w", err)
	}

	for _, role := range []sql.NullString{teamRole, departmentRole, orgRole} {
		if role.String == thunderdome.AdminUserType {
			return true, thunderdome.AdminUserType, nil
		}
	}

	if projectRole.Valid {
		return true, projectRole.String, nil
	}

	ownerRole := orgRole
	if ownerIsTeam {
		ownerRole = teamRole
	} else if ownerIsDepartment {
		ownerRole = departmentRole
	}

	if ownerRole.Valid && (ownerIsTeam || isPublic) {
		if ownerRole.String == thunderdome.EntityViewerUserType && projectTeamParticipant.Bool {
			return true, thunderdome.EntityMemberUserType, nil
		}
		return true, ownerRole.String, nil
	}
	if projectTeamParticipant.Valid {
		if !projectTeamParticipant.Bool {
			return true, thunderdome.EntityViewerUserType, nil
		}
		return true, thunderdome.EntityMemberUserType, nil
	}

	return false, "", nil
}

// nearUser narrows to the projects a user has anything to do with, before the access rules are applied to each
func nearUser(user string) string {
	return strings.ReplaceAll(`project.id IN (
			SELECT pu.project_id FROM thunderdome.active_project_user pu WHERE pu.user_id = ?
			UNION SELECT pt.project_id FROM thunderdome.project_team pt
				JOIN thunderdome.active_team_user tu ON tu.team_id = pt.team_id AND tu.user_id = ?
			UNION SELECT p.id FROM thunderdome.project p
				WHERE p.team_id IN (SELECT team_id FROM thunderdome.active_team_user WHERE user_id = ?)
					OR p.department_id IN (SELECT department_id FROM thunderdome.active_department_user WHERE user_id = ?)
					OR p.organization_id IN (SELECT organization_id FROM thunderdome.active_organization_user WHERE user_id = ?)
					OR p.department_id IN (SELECT od.id FROM thunderdome.organization_department od
						JOIN thunderdome.active_organization_user ou
							ON ou.organization_id = od.organization_id AND ou.user_id = ?)
					OR p.team_id IN (SELECT t.id FROM thunderdome.team t
						LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
						WHERE t.department_id IN (SELECT department_id FROM thunderdome.active_department_user WHERE user_id = ?)
							OR COALESCE(t.organization_id, od.organization_id)
								IN (SELECT organization_id FROM thunderdome.active_organization_user WHERE user_id = ?))
		)`, "?", user)
}

// GetUserProjects retrieves a paginated list of every project the user can open, however they have access, without the
// archived ones unless they are asked for. Their favorites come first, or are all there is when they are asked for.
func (s *Service) GetUserProjects(ctx context.Context, userID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.UserProject, int, error) {
	projects := make([]*thunderdome.UserProject, 0)
	var count int

	from := `FROM thunderdome.project WHERE ` + nearUser("$1") + ` AND ` + visibleTo("$1") + archivedFilter(opts.IncludeArchived)
	if opts.FavoritesOnly {
		from += ` AND ` + isFavorite("$1")
	}

	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) `+from, userID).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count user projects error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+projectColumns+`, COALESCE((SELECT pu.role FROM thunderdome.active_project_user pu
			WHERE pu.project_id = project.id AND pu.user_id = $1), ''), `+isFavorite("$1")+` AS is_favorite
		`+from+` ORDER BY is_favorite DESC, project.name, project.id LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list user projects error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		p := &thunderdome.UserProject{}
		if err := scanProject(rows, &p.Project, &p.Role, &p.IsFavorite); err != nil {
			return nil, 0, fmt.Errorf("scan user project error: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list user projects error: %w", err)
	}

	return projects, count, nil
}

// GetProjectUsers retrieves a paginated list of the project's direct members
func (s *Service) GetProjectUsers(ctx context.Context, projectID string, limit int, offset int) ([]*thunderdome.ProjectUser, int, error) {
	users := make([]*thunderdome.ProjectUser, 0)
	var count int

	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_user WHERE project_id = $1`, projectID,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count project users error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, u.name, COALESCE(u.email, ''), pu.role, u.avatar, COALESCE(u.picture, ''),
			NOT EXISTS (SELECT 1 FROM thunderdome.active_project_user a
				WHERE a.project_id = pu.project_id AND a.user_id = pu.user_id)
		FROM thunderdome.project_user pu
		JOIN thunderdome.users u ON u.id = pu.user_id
		WHERE pu.project_id = $1
		ORDER BY pu.created_at, u.id
		LIMIT $2 OFFSET $3`,
		projectID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list project users error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		u := &thunderdome.ProjectUser{}
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Avatar, &u.PictureURL, &u.Disabled); err != nil {
			return nil, 0, fmt.Errorf("scan project user error: %w", err)
		}
		u.GravatarHash = db.CreateGravatarHash(u.Email)
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list project users error: %w", err)
	}

	return users, count, nil
}

// ProjectAddUser adds a user to the project, replacing the role of an existing member
func (s *Service) ProjectAddUser(ctx context.Context, projectID string, userID string, role string) error {
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (project_id, user_id) DO UPDATE SET role = EXCLUDED.role, updated_at = NOW()`,
		projectID, userID, role,
	); err != nil {
		return fmt.Errorf("add project user error: %w", err)
	}

	return nil
}

// ProjectUpdateUser changes the role of a direct project member
func (s *Service) ProjectUpdateUser(ctx context.Context, projectID string, userID string, role string) error {
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.project_user SET role = $3, updated_at = NOW() WHERE project_id = $1 AND user_id = $2`,
		projectID, userID, role,
	)
	if err != nil {
		return fmt.Errorf("update project user error: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update project user rows affected error: %w", err)
	}
	if affected == 0 {
		return thunderdome.ErrProjectUserNotFound
	}

	return nil
}

// ProjectRemoveUser removes a direct project member
func (s *Service) ProjectRemoveUser(ctx context.Context, projectID string, userID string) error {
	return s.deleteOne(ctx, thunderdome.ErrProjectUserNotFound,
		`DELETE FROM thunderdome.project_user WHERE project_id = $1 AND user_id = $2`, projectID, userID)
}

// ProjectRefuseDisabled returns ErrMemberDisabled when the person, known by ID or email, is disabled in what owns the
// project, where adding or inviting them would give them nothing
func (s *Service) ProjectRefuseDisabled(ctx context.Context, projectID string, userID string, email string) error {
	var found bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.users u
		WHERE (u.id = NULLIF($2, '')::uuid OR LOWER(u.email) = NULLIF(LOWER($3), ''))
		AND `+db.DisabledInProject("$1::uuid", "u.id")+`);`,
		projectID, userID, email,
	).Scan(&found); err != nil {
		return fmt.Errorf("disabled project member query error: %w", err)
	}
	if found {
		return thunderdome.ErrMemberDisabled
	}

	return nil
}

// ProjectInviteUser creates an invite to join the project
func (s *Service) ProjectInviteUser(ctx context.Context, projectID string, email string, role string) (string, error) {
	var inviteID string

	// a new invite replaces any earlier one, expired or not
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_user_invite WHERE project_id = $1 AND LOWER(email) = LOWER($2)`,
		projectID, email,
	); err != nil {
		return "", fmt.Errorf("replace project invite error: %w", err)
	}

	if err := s.DB.QueryRowContext(ctx,
		`WITH invite AS (
			INSERT INTO thunderdome.project_user_invite (project_id, email, role) VALUES ($1, $2, $3)
			RETURNING invite_id, project_id, email, role, expire_date
		), notified AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data, expire_date)
			SELECT u.id, $4::text, i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.expire_date
			FROM invite i
			JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
			JOIN thunderdome.project p ON p.id = i.project_id
		)
		SELECT invite_id FROM invite`,
		projectID, email, role, thunderdome.NotificationTypeProjectInvite,
	).Scan(&inviteID); err != nil {
		return "", fmt.Errorf("project invite user error: %w", err)
	}

	return inviteID, nil
}

// listInvites returns the project invites matching the condition
func (s *Service) listInvites(ctx context.Context, where string, arg string) ([]thunderdome.ProjectUserInvite, error) {
	invites := make([]thunderdome.ProjectUserInvite, 0)

	rows, err := s.DB.QueryContext(ctx,
		`SELECT i.invite_id, i.project_id, p.name, i.email, i.role, i.created_date, i.expire_date,
			i.expire_date <= CURRENT_TIMESTAMP
		FROM thunderdome.project_user_invite i
		JOIN thunderdome.project p ON p.id = i.project_id
		WHERE `+where+`
		ORDER BY i.created_date DESC`,
		arg,
	)
	if err != nil {
		return nil, fmt.Errorf("list project invites error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var i thunderdome.ProjectUserInvite
		if err := rows.Scan(
			&i.InviteID, &i.ProjectID, &i.ProjectName, &i.Email, &i.Role, &i.CreatedDate, &i.ExpireDate,
			&i.Expired,
		); err != nil {
			return nil, fmt.Errorf("scan project invite error: %w", err)
		}
		invites = append(invites, i)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list project invites error: %w", err)
	}

	return invites, nil
}

// ProjectGetUserInvites gets the project's invites, including those that expired in the last 30 days
func (s *Service) ProjectGetUserInvites(ctx context.Context, projectID string) ([]thunderdome.ProjectUserInvite, error) {
	return s.listInvites(ctx, "i.project_id = $1 AND i.expire_date > NOW() - INTERVAL '30 days'", projectID)
}

// ProjectGetUserPendingInvites gets the pending project invites sent to an email address
func (s *Service) ProjectGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.ProjectUserInvite, error) {
	return s.listInvites(ctx, "i.expire_date > CURRENT_TIMESTAMP AND LOWER(i.email) = LOWER($1)", email)
}

// ProjectUserGetInviteByID gets an unexpired project invite
func (s *Service) ProjectUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.ProjectUserInvite, error) {
	invites, err := s.listInvites(ctx, "i.expire_date > CURRENT_TIMESTAMP AND i.invite_id = $1", inviteID)
	if err != nil {
		return thunderdome.ProjectUserInvite{}, err
	}
	if len(invites) == 0 {
		return thunderdome.ProjectUserInvite{}, thunderdome.ErrProjectInviteNotFound
	}

	return invites[0], nil
}

// ProjectDeleteUserInvite deletes a project invite
func (s *Service) ProjectDeleteUserInvite(ctx context.Context, projectID string, inviteID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_user_invite WHERE project_id = $1 AND invite_id = $2`,
		projectID, inviteID,
	); err != nil {
		return fmt.Errorf("delete project invite error: %w", err)
	}

	return nil
}

// ProjectRenewUserInvite gives a project's invite, expired or not, another 30 days and returns it
func (s *Service) ProjectRenewUserInvite(ctx context.Context, projectID string, inviteID string) (thunderdome.ProjectUserInvite, error) {
	var i thunderdome.ProjectUserInvite

	err := s.DB.QueryRowContext(ctx,
		`WITH invite AS (
			UPDATE thunderdome.project_user_invite SET expire_date = NOW() + INTERVAL '30 days'
			WHERE project_id = $1 AND invite_id = $2
			RETURNING invite_id, project_id, email, role, created_date, expire_date
		), notified AS (
			INSERT INTO thunderdome.notification (user_id, type, reference_id, data, expire_date)
			SELECT u.id, $3::text, i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.expire_date
			FROM invite i
			JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
			JOIN thunderdome.project p ON p.id = i.project_id
			-- a resend replaces an earlier notification, read or dismissed, with a new one
			ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
				expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL
		)
		SELECT i.invite_id, i.project_id, p.name, i.email, i.role, i.created_date, i.expire_date
		FROM invite i
		JOIN thunderdome.project p ON p.id = i.project_id`,
		projectID, inviteID, thunderdome.NotificationTypeProjectInvite,
	).Scan(&i.InviteID, &i.ProjectID, &i.ProjectName, &i.Email, &i.Role, &i.CreatedDate, &i.ExpireDate)
	if errors.Is(err, sql.ErrNoRows) {
		return i, thunderdome.ErrProjectInviteNotFound
	}
	if err != nil {
		return i, fmt.Errorf("renew project invite error: %w", err)
	}

	return i, nil
}
