package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ListProjectUpdates gets the latest status updates of a project, newest first
func (s *Service) ListProjectUpdates(ctx context.Context, projectID string) ([]*thunderdome.ProjectUpdate, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, u.health, u.body, COALESCE(author.name, ''), u.created_at
		FROM thunderdome.project_update u
		LEFT JOIN thunderdome.users author ON author.id = u.created_by
		WHERE u.project_id = $1
		ORDER BY u.created_at DESC, u.id LIMIT $2`, projectID, thunderdome.ProjectUpdatesLimit)
	if err != nil {
		return nil, fmt.Errorf("list project updates error: %w", err)
	}
	defer rows.Close()

	updates := make([]*thunderdome.ProjectUpdate, 0)
	for rows.Next() {
		update := &thunderdome.ProjectUpdate{}
		if err := rows.Scan(&update.ID, &update.Health, &update.Body, &update.AuthorName, &update.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan project update error: %w", err)
		}
		updates = append(updates, update)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list project updates error: %w", err)
	}

	return updates, nil
}

// GetOrganizationProjectsInTrouble gets the active projects of an organization, its departments and teams, that the
// viewer can open and whose latest status update is at risk or off track, the worst first and then the newest.
// An empty viewer can open them all.
func (s *Service) GetOrganizationProjectsInTrouble(ctx context.Context, organizationID string, viewerID string) ([]*thunderdome.TroubledProject, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH org_department AS (
			SELECT id FROM thunderdome.organization_department WHERE organization_id = $1
		)
		SELECT project.id, project.project_key, project.name, project.color, project.logo_version,
			latest.health, latest.created_at
		FROM thunderdome.project
		CROSS JOIN LATERAL (
			SELECT pu.health, pu.created_at FROM thunderdome.project_update pu WHERE pu.project_id = project.id
			ORDER BY pu.created_at DESC, pu.id LIMIT 1
		) latest
		WHERE latest.health IN ($3, $4)
			AND (project.organization_id = $1
				OR project.department_id IN (SELECT id FROM org_department)
				OR project.team_id IN (SELECT id FROM thunderdome.team
					WHERE organization_id = $1 OR department_id IN (SELECT id FROM org_department)))
			AND `+Active+` AND `+visibleTo("$2")+`
		ORDER BY latest.health = $4 DESC, latest.created_at DESC, project.id
		LIMIT $5`,
		organizationID, viewerID, thunderdome.RoadmapHealthAtRisk, thunderdome.RoadmapHealthOffTrack,
		thunderdome.TroubledProjectsLimit)
	if err != nil {
		return nil, fmt.Errorf("list projects in trouble error: %w", err)
	}
	defer rows.Close()

	projects := make([]*thunderdome.TroubledProject, 0)
	for rows.Next() {
		p := &thunderdome.TroubledProject{}
		if err := rows.Scan(&p.ID, &p.ProjectKey, &p.Name, &p.Color, &p.LogoVersion, &p.Health, &p.HealthDate); err != nil {
			return nil, fmt.Errorf("scan project in trouble error: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list projects in trouble error: %w", err)
	}

	return projects, nil
}

// CreateProjectUpdate posts a status update on a project. The input must be normalized.
func (s *Service) CreateProjectUpdate(ctx context.Context, projectID string, userID string,
	input thunderdome.ProjectUpdateInput,
) (*thunderdome.ProjectUpdate, error) {
	update := &thunderdome.ProjectUpdate{}
	err := s.DB.QueryRowContext(ctx,
		`WITH posted AS (
			INSERT INTO thunderdome.project_update (project_id, health, body, created_by)
			SELECT id, $2, $3, NULLIF($4, '')::uuid FROM thunderdome.project WHERE id = $1
			RETURNING id, health, body, created_at
		)
		SELECT posted.id, posted.health, posted.body,
			COALESCE((SELECT name FROM thunderdome.users WHERE id = NULLIF($4, '')::uuid), ''), posted.created_at
		FROM posted`,
		projectID, input.Health, input.Body, userID,
	).Scan(&update.ID, &update.Health, &update.Body, &update.AuthorName, &update.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("create project update error: %w", err)
	}

	return update, nil
}

// DeleteProjectUpdate removes a status update of a project, which leaves the one before it as the project's health
func (s *Service) DeleteProjectUpdate(ctx context.Context, projectID string, updateID string) error {
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.project_update WHERE project_id = $1 AND id = $2`, projectID, updateID)
	if err != nil {
		return fmt.Errorf("delete project update error: %w", err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return thunderdome.ErrProjectUpdateNotFound
	}

	return nil
}

// IsProjectWatched gets whether the user follows the status updates of a project
func (s *Service) IsProjectWatched(ctx context.Context, projectID string, userID string) (bool, error) {
	var watching bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project_watcher WHERE project_id = $1 AND user_id = $2)`,
		projectID, userID,
	).Scan(&watching); err != nil {
		return false, fmt.Errorf("get project watch error: %w", err)
	}

	return watching, nil
}

// SetProjectWatch starts or stops the user following the status updates of a project
func (s *Service) SetProjectWatch(ctx context.Context, projectID string, userID string, watching bool) error {
	query := `DELETE FROM thunderdome.project_watcher WHERE project_id = $1 AND user_id = $2`
	if watching {
		query = `INSERT INTO thunderdome.project_watcher (project_id, user_id) VALUES ($1, $2)
			ON CONFLICT (project_id, user_id) DO NOTHING`
	}
	if _, err := s.DB.ExecContext(ctx, query, projectID, userID); err != nil {
		return fmt.Errorf("set project watch error: %w", err)
	}

	return nil
}

// ProjectUpdateAudience gets who is to be told of a status update on a project: those who follow it, and with admins
// those who administer it, which is its direct admins and the admins of its owner and of those above it.
// The audience check on each notice leaves out those who can't open the project.
func (s *Service) ProjectUpdateAudience(ctx context.Context, projectID string, admins bool) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`WITH owner AS (
			SELECT p.team_id, COALESCE(p.department_id, t.department_id) AS department_id,
				COALESCE(p.organization_id, t.organization_id, od.organization_id) AS organization_id
			FROM thunderdome.project p
			LEFT JOIN thunderdome.team t ON t.id = p.team_id
			LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
			WHERE p.id = $1
		)
		SELECT w.user_id::text FROM thunderdome.project_watcher w WHERE w.project_id = $1
		UNION SELECT pu.user_id::text FROM thunderdome.active_project_user pu
			WHERE $2::boolean AND pu.project_id = $1 AND pu.role = 'ADMIN'
		UNION SELECT tu.user_id::text FROM owner JOIN thunderdome.active_team_user tu ON tu.team_id = owner.team_id
			WHERE $2::boolean AND tu.role = 'ADMIN'
		UNION SELECT du.user_id::text FROM owner JOIN thunderdome.active_department_user du ON du.department_id = owner.department_id
			WHERE $2::boolean AND du.role = 'ADMIN'
		UNION SELECT ou.user_id::text FROM owner JOIN thunderdome.active_organization_user ou ON ou.organization_id = owner.organization_id
			WHERE $2::boolean AND ou.role = 'ADMIN'`, projectID, admins)
	if err != nil {
		return nil, fmt.Errorf("get project update audience error: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan project update audience error: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get project update audience error: %w", err)
	}

	return ids, nil
}
