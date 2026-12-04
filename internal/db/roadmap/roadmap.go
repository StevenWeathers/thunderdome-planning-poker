// Package roadmap holds the roadmaps of projects, teams, departments and organizations, and the work items and
// releases on them.
package roadmap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service represents the PostgreSQL implementation of the roadmap data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// scopeColumn is the roadmap column holding the owner, and the owner's ID
func scopeColumn(scope thunderdome.RoadmapScope) (string, string, error) {
	switch {
	case scope.ProjectID != "":
		return "project_id", scope.ProjectID, nil
	case scope.TeamID != "":
		return "team_id", scope.TeamID, nil
	case scope.DepartmentID != "":
		return "department_id", scope.DepartmentID, nil
	case scope.OrganizationID != "":
		return "organization_id", scope.OrganizationID, nil
	}

	return "", "", thunderdome.ErrRoadmapNotFound
}

// scopeProjects is the condition over thunderdome.project that it is owned by, or takes part in, the owner of the
// roadmap, the owner's ID being the SQL expression
func scopeProjects(column string, owner string) string {
	switch column {
	case "project_id":
		return `project.id = ` + owner
	case "team_id":
		return project.TeamProjects(owner)
	case "department_id":
		return `(project.department_id = ` + owner + ` OR project.team_id IN (
			SELECT id FROM thunderdome.team WHERE department_id = ` + owner + `))`
	default:
		return `(project.organization_id = ` + owner + `
			OR project.department_id IN (
				SELECT id FROM thunderdome.organization_department WHERE organization_id = ` + owner + `)
			OR project.team_id IN (SELECT id FROM thunderdome.team
				WHERE organization_id = ` + owner + ` OR department_id IN (
					SELECT id FROM thunderdome.organization_department WHERE organization_id = ` + owner + `)))`
	}
}

// viewerParam is the viewer ID for the access conditions, empty for a global admin who can open every project
func viewerParam(viewer thunderdome.ItemViewer) string {
	if viewer.IsAdmin {
		return ""
	}

	return viewer.UserID
}

const roadmapColumns = `r.id, r.name, r.description, COALESCE(r.project_id::text, ''), COALESCE(r.team_id::text, ''),
	COALESCE(r.department_id::text, ''), COALESCE(r.organization_id::text, ''),
	COALESCE((SELECT u.health FROM thunderdome.roadmap_update u WHERE u.roadmap_id = r.id
		ORDER BY u.created_at DESC, u.id LIMIT 1), ''),
	(SELECT COUNT(*) FROM thunderdome.roadmap_item ri WHERE ri.roadmap_id = r.id), r.created_at, r.updated_at`

func scanRoadmap(row interface{ Scan(dest ...any) error }) (*thunderdome.Roadmap, error) {
	r := &thunderdome.Roadmap{}
	if err := row.Scan(&r.ID, &r.Name, &r.Description, &r.ProjectID, &r.TeamID, &r.DepartmentID, &r.OrganizationID,
		&r.Health, &r.ItemCount, &r.CreatedAt, &r.UpdatedAt); err != nil {
		return nil, err
	}

	return r, nil
}

// ListRoadmaps gets the roadmaps of an owner by name
func (s *Service) ListRoadmaps(ctx context.Context, scope thunderdome.RoadmapScope) ([]*thunderdome.Roadmap, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+roadmapColumns+` FROM thunderdome.roadmap r WHERE r.`+column+` = $1 ORDER BY LOWER(r.name), r.id`,
		ownerID,
	)
	if err != nil {
		return nil, fmt.Errorf("list roadmaps error: %w", err)
	}
	defer rows.Close()

	roadmaps := make([]*thunderdome.Roadmap, 0)
	for rows.Next() {
		roadmap, err := scanRoadmap(rows)
		if err != nil {
			return nil, fmt.Errorf("scan roadmap error: %w", err)
		}
		roadmaps = append(roadmaps, roadmap)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list roadmaps error: %w", err)
	}

	return roadmaps, nil
}

// GetRoadmap gets one of an owner's roadmaps
func (s *Service) GetRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
) (*thunderdome.Roadmap, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	roadmap, err := scanRoadmap(s.DB.QueryRowContext(ctx,
		`SELECT `+roadmapColumns+` FROM thunderdome.roadmap r WHERE r.`+column+` = $1 AND r.id = $2`,
		ownerID, roadmapID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrRoadmapNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get roadmap error: %w", err)
	}

	return roadmap, nil
}

func roadmapWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return thunderdome.ErrRoadmapExists
	}

	return fmt.Errorf("%s roadmap error: %w", action, err)
}

// CreateRoadmap adds a roadmap to an owner. The input must be normalized.
func (s *Service) CreateRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, userID string,
	input thunderdome.RoadmapInput,
) (*thunderdome.Roadmap, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	var id string
	if err := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.roadmap (`+column+`, name, description, created_by)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		ownerID, input.Name, input.Description, userID,
	).Scan(&id); err != nil {
		return nil, roadmapWriteError("create", err)
	}

	return s.GetRoadmap(ctx, scope, id)
}

// UpdateRoadmap replaces the name and description of a roadmap. The input must be normalized.
func (s *Service) UpdateRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string,
	input thunderdome.RoadmapInput,
) (*thunderdome.Roadmap, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.roadmap SET name = $3, description = $4, updated_at = NOW()
		WHERE `+column+` = $1 AND id = $2`,
		ownerID, roadmapID, input.Name, input.Description,
	)
	if err != nil {
		return nil, roadmapWriteError("update", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return nil, errors.Join(thunderdome.ErrRoadmapNotFound, err)
	}

	return s.GetRoadmap(ctx, scope, roadmapID)
}

// DeleteRoadmap removes a roadmap and what is on it, not the work items and releases themselves
func (s *Service) DeleteRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.roadmap WHERE `+column+` = $1 AND id = $2`, ownerID, roadmapID)
	if err != nil {
		return fmt.Errorf("delete roadmap error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrRoadmapNotFound, err)
	}

	return nil
}
