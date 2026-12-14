package project

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// teamEligible is the condition for team t to take part in project p: an organization project takes any team of the
// organization, with or without a department, and a department project takes the department's teams.
func teamEligible(p string, t string) string {
	return fmt.Sprintf(`(%[1]s.team_id IS NULL AND (
		(%[1]s.department_id IS NOT NULL AND %[2]s.department_id = %[1]s.department_id)
		OR (%[1]s.department_id IS NULL AND %[1]s.organization_id = COALESCE(%[2]s.organization_id,
			(SELECT organization_id FROM thunderdome.organization_department WHERE id = %[2]s.department_id)))
	))`, p, t)
}

// listTeams scans the teams returned by a query selecting id, name, color, logo version, department ID, department name and can use
func (s *Service) listTeams(ctx context.Context, query string, args ...any) ([]*thunderdome.ProjectTeam, error) {
	teams := make([]*thunderdome.ProjectTeam, 0)

	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list project teams error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		team := &thunderdome.ProjectTeam{}
		if err := rows.Scan(&team.ID, &team.Name, &team.Color, &team.LogoVersion, &team.DepartmentID, &team.DepartmentName, &team.CanUse); err != nil {
			return nil, fmt.Errorf("scan project team error: %w", err)
		}
		teams = append(teams, team)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list project teams error: %w", err)
	}

	return teams, nil
}

// GetProjectTeams gets the teams taking part in the project. CanUse is set on those the user may create sessions
// for, as a member (not a viewer) of the team or an admin of its department or organization.
func (s *Service) GetProjectTeams(ctx context.Context, projectID string, userID string) ([]*thunderdome.ProjectTeam, error) {
	return s.listTeams(ctx,
		`SELECT t.id, t.name, t.color, t.logo_version, d.id, COALESCE(d.name, ''),
			EXISTS (SELECT 1 FROM thunderdome.team_user tu
				WHERE tu.team_id = t.id AND tu.user_id = $2 AND tu.role <> 'VIEWER')
			OR EXISTS (SELECT 1 FROM thunderdome.department_user du
				WHERE du.department_id = t.department_id AND du.user_id = $2 AND du.role = 'ADMIN')
			OR EXISTS (SELECT 1 FROM thunderdome.organization_user ou
				WHERE ou.organization_id = COALESCE(t.organization_id, d.organization_id)
				AND ou.user_id = $2 AND ou.role = 'ADMIN')
		FROM thunderdome.project p
		JOIN thunderdome.project_team pt ON pt.project_id = p.id
		JOIN thunderdome.team t ON t.id = pt.team_id AND `+teamEligible("p", "t")+`
		LEFT JOIN thunderdome.organization_department d ON d.id = t.department_id
		WHERE p.id = $1
		ORDER BY t.name, t.id`,
		projectID, userID)
}

// GetAvailableProjectTeams gets the teams that could be added to the project
func (s *Service) GetAvailableProjectTeams(ctx context.Context, projectID string) ([]*thunderdome.ProjectTeam, error) {
	return s.listTeams(ctx,
		`SELECT t.id, t.name, t.color, t.logo_version, d.id, COALESCE(d.name, ''), FALSE
		FROM thunderdome.project p
		JOIN thunderdome.team t ON `+teamEligible("p", "t")+`
		LEFT JOIN thunderdome.organization_department d ON d.id = t.department_id
		WHERE p.id = $1
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_team pt WHERE pt.project_id = p.id AND pt.team_id = t.id)
		ORDER BY d.name NULLS FIRST, t.name, t.id`,
		projectID)
}

// ProjectAddTeam adds an eligible team to the project
func (s *Service) ProjectAddTeam(ctx context.Context, projectID string, teamID string) error {
	result, err := s.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_team (project_id, team_id)
		SELECT p.id, t.id FROM thunderdome.project p
		JOIN thunderdome.team t ON `+teamEligible("p", "t")+`
		WHERE p.id = $1 AND t.id = $2
		ON CONFLICT (project_id, team_id) DO UPDATE SET team_id = EXCLUDED.team_id`,
		projectID, teamID)
	if err != nil {
		return fmt.Errorf("add project team error: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("add project team rows affected error: %w", err)
	}
	if affected == 0 {
		return thunderdome.ErrProjectTeamNotEligible
	}

	return nil
}

// ProjectRemoveTeam removes a team from the project
func (s *Service) ProjectRemoveTeam(ctx context.Context, projectID string, teamID string) error {
	return s.deleteOne(ctx, thunderdome.ErrProjectTeamNotFound,
		`DELETE FROM thunderdome.project_team WHERE project_id = $1 AND team_id = $2`, projectID, teamID)
}

// GetProjectAvailableUsers gets the users who can be added to the project without an invite: those of its
// organization, or of its team when it has none, who aren't on the project yet
func (s *Service) GetProjectAvailableUsers(ctx context.Context, projectID string) ([]*thunderdome.ProjectUser, error) {
	users := make([]*thunderdome.ProjectUser, 0)

	rows, err := s.DB.QueryContext(ctx,
		`WITH scope AS (
			SELECT p.id, p.team_id, COALESCE(p.organization_id, t.organization_id, od.organization_id) AS organization_id
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			WHERE p.id = $1
		)
		SELECT u.id, u.name, COALESCE(u.email, '')
		FROM scope s
		JOIN thunderdome.users u ON u.id IN (
			SELECT ou.user_id FROM thunderdome.organization_user ou WHERE ou.organization_id = s.organization_id
			UNION
			SELECT tu.user_id FROM thunderdome.team_user tu
			WHERE s.organization_id IS NULL AND tu.team_id = s.team_id
		)
		WHERE NOT EXISTS (SELECT 1 FROM thunderdome.project_user pu WHERE pu.project_id = s.id AND pu.user_id = u.id)
		ORDER BY u.name, u.id`,
		projectID)
	if err != nil {
		return nil, fmt.Errorf("list available project users error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		u := &thunderdome.ProjectUser{}
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, fmt.Errorf("scan available project user error: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list available project users error: %w", err)
	}

	return users, nil
}
