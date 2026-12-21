package admin

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListUserMemberships returns everything a user belongs to, disabled memberships included, for app admins
// helping them. Disabled is read from the active_ views, so it says whether the membership grants anything.
func (d *Service) ListUserMemberships(ctx context.Context, userID string) (*thunderdome.AdminUserMemberships, error) {
	if err := d.requireUser(ctx, userID); err != nil {
		return nil, err
	}

	// each selects id, name, role, disabled and then the id and name of the organization, department and team above
	const (
		organizations = `SELECT o.id, o.name, m.role,
				NOT EXISTS (SELECT 1 FROM thunderdome.active_organization_user a
					WHERE a.organization_id = m.organization_id AND a.user_id = m.user_id),
				'', '', '', '', '', ''
			FROM thunderdome.organization_user m
			JOIN thunderdome.organization o ON o.id = m.organization_id
			WHERE m.user_id = $1
			ORDER BY o.name, o.id`
		departments = `SELECT d.id, d.name, m.role,
				NOT EXISTS (SELECT 1 FROM thunderdome.active_department_user a
					WHERE a.department_id = m.department_id AND a.user_id = m.user_id),
				COALESCE(o.id::text, ''), COALESCE(o.name, ''), '', '', '', ''
			FROM thunderdome.department_user m
			JOIN thunderdome.organization_department d ON d.id = m.department_id
			LEFT JOIN thunderdome.organization o ON o.id = d.organization_id
			WHERE m.user_id = $1
			ORDER BY o.name, d.name, d.id`
		teams = `SELECT t.id, t.name, m.role,
				NOT EXISTS (SELECT 1 FROM thunderdome.active_team_user a
					WHERE a.team_id = m.team_id AND a.user_id = m.user_id),
				COALESCE(o.id::text, ''), COALESCE(o.name, ''), COALESCE(d.id::text, ''), COALESCE(d.name, ''), '', ''
			FROM thunderdome.team_user m
			JOIN thunderdome.team t ON t.id = m.team_id
			LEFT JOIN thunderdome.organization_department d ON d.id = t.department_id
			LEFT JOIN thunderdome.organization o ON o.id = COALESCE(t.organization_id, d.organization_id)
			WHERE m.user_id = $1
			ORDER BY o.name NULLS LAST, d.name NULLS FIRST, t.name, t.id`
		projects = `SELECT p.id, p.name, m.role,
				NOT EXISTS (SELECT 1 FROM thunderdome.active_project_user a
					WHERE a.project_id = m.project_id AND a.user_id = m.user_id),
				COALESCE(o.id::text, ''), COALESCE(o.name, ''), COALESCE(d.id::text, ''), COALESCE(d.name, ''),
				COALESCE(t.id::text, ''), COALESCE(t.name, '')
			FROM thunderdome.project_user m
			JOIN thunderdome.project p ON p.id = m.project_id
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department d ON d.id = COALESCE(p.department_id, t.department_id)
			LEFT JOIN thunderdome.organization o
				ON o.id = COALESCE(p.organization_id, t.organization_id, d.organization_id)
			WHERE m.user_id = $1
			ORDER BY p.name, p.id`
	)

	result := &thunderdome.AdminUserMemberships{}
	for _, list := range []struct {
		into  *[]*thunderdome.AdminUserMembership
		query string
	}{
		{&result.Organizations, organizations},
		{&result.Departments, departments},
		{&result.Teams, teams},
		{&result.Projects, projects},
	} {
		memberships, err := d.listMemberships(ctx, list.query, userID)
		if err != nil {
			return nil, err
		}
		*list.into = memberships
	}

	return result, nil
}

func (d *Service) listMemberships(
	ctx context.Context, query string, userID string,
) ([]*thunderdome.AdminUserMembership, error) {
	rows, err := d.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list user memberships error: %w", err)
	}
	defer rows.Close()

	memberships := make([]*thunderdome.AdminUserMembership, 0)
	for rows.Next() {
		m := &thunderdome.AdminUserMembership{}
		if err := rows.Scan(&m.ID, &m.Name, &m.Role, &m.Disabled, &m.OrganizationID, &m.OrganizationName,
			&m.DepartmentID, &m.DepartmentName, &m.TeamID, &m.TeamName); err != nil {
			return nil, fmt.Errorf("scan user membership error: %w", err)
		}
		memberships = append(memberships, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list user memberships error: %w", err)
	}

	return memberships, nil
}

// ListUserSupportTickets returns a user's support tickets, newest first, and how many they have
func (d *Service) ListUserSupportTickets(
	ctx context.Context, userID string, limit, offset int,
) ([]*thunderdome.AdminUserSupportTicket, int, error) {
	if err := d.requireUser(ctx, userID); err != nil {
		return nil, 0, err
	}

	count := 0
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.support_ticket WHERE user_id = $1`, userID,
	).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count user support tickets error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT t.id, t.created_at, t.assigned_to, COALESCE(u.name, ''), t.resolved_at
		FROM thunderdome.support_ticket t
		LEFT JOIN thunderdome.users u ON u.id = t.assigned_to
		WHERE t.user_id = $1
		ORDER BY t.created_at DESC, t.id DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list user support tickets error: %w", err)
	}
	defer rows.Close()

	tickets := make([]*thunderdome.AdminUserSupportTicket, 0)
	for rows.Next() {
		t := &thunderdome.AdminUserSupportTicket{}
		if err := rows.Scan(&t.ID, &t.CreatedAt, &t.AssignedTo, &t.AssignedToName, &t.ResolvedAt); err != nil {
			return nil, 0, fmt.Errorf("scan user support ticket error: %w", err)
		}
		tickets = append(tickets, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list user support tickets error: %w", err)
	}

	return tickets, count, nil
}

func (d *Service) requireUser(ctx context.Context, userID string) error {
	var exists bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.users WHERE id = $1)`, userID,
	).Scan(&exists); err != nil {
		return fmt.Errorf("find user error: %w", err)
	}
	if !exists {
		return thunderdome.ErrUserNotFound
	}

	return nil
}
